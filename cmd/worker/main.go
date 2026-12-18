package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/samorca/gcirh/internal/audit"
	"github.com/samorca/gcirh/internal/guests"
	"github.com/samorca/gcirh/internal/integrations"
	brevoclient "github.com/samorca/gcirh/internal/integrations/brevo"
	"github.com/samorca/gcirh/internal/notifications"
	"github.com/samorca/gcirh/internal/platform/config"
	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/logging"
	"github.com/samorca/gcirh/internal/reservations"
	"github.com/samorca/gcirh/internal/staffprofiles"
)

const (
	defaultPollInterval = 5 * time.Second

	defaultBatchSize = 50

	defaultShutdownTimeout = 15 * time.Second
)

// workerConfig contains configuration owned specifically by the worker
// executable.
//
// Shared application settings remain in internal/platform/config.
type workerConfig struct {
	PollInterval time.Duration

	BatchSize int

	ShutdownTimeout time.Duration
}

func main() {
	if err := run(); err != nil {
		slog.Error(
			"worker terminated with an error",
			logging.Error(err),
		)

		os.Exit(1)
	}
}

func run() error {
	// ---------------------------------------------------------------------
	// Shared application configuration
	// ---------------------------------------------------------------------

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	workerCfg, err := loadWorkerConfig()
	if err != nil {
		return err
	}

	// ---------------------------------------------------------------------
	// Logging
	// ---------------------------------------------------------------------

	logger := logging.New(cfg)

	logging.SetDefault(logger)

	logger = logging.Component(
		logger,
		"worker",
	)

	logger.Info(
		"starting GCIRH worker",

		slog.String(
			"environment",
			cfg.App.Environment,
		),

		slog.String(
			"version",
			cfg.App.Version,
		),

		slog.Duration(
			"poll_interval",
			workerCfg.PollInterval,
		),

		slog.Int(
			"batch_size",
			workerCfg.BatchSize,
		),
	)

	// ---------------------------------------------------------------------
	// Process lifetime
	// ---------------------------------------------------------------------

	rootCtx, stop :=
		signal.NotifyContext(
			context.Background(),
			os.Interrupt,
			syscall.SIGTERM,
		)
	defer stop()

	// ---------------------------------------------------------------------
	// PostgreSQL
	// ---------------------------------------------------------------------

	db, err := database.NewPostgres(
		rootCtx,
		database.PostgresConfig{
			DSN: cfg.Database.DSN(),

			MaxConnections: int32(
				cfg.Database.MaxOpenConns,
			),

			MinConnections: int32(
				cfg.Database.MaxIdleConns,
			),

			MaxConnectionLifetime: cfg.Database.ConnMaxLifetime,

			MaxConnectionIdleTime: cfg.Database.ConnMaxIdleTime,

			ApplicationName: cfg.App.Name + "-worker",
		},
	)
	if err != nil {
		return err
	}
	defer db.Close()

	logger.Info(
		"PostgreSQL connection established",
	)

	// ---------------------------------------------------------------------
	// Transaction manager
	// ---------------------------------------------------------------------

	txManager, err :=
		database.NewTransactionManager(db)
	if err != nil {
		return err
	}
	reservationExpiry, err := reservations.NewExpiryProcessor(
		reservations.ExpiryProcessorConfig{
			Repository:   reservations.NewPostgresRepository(),
			Database:     db,
			Transactions: txManager,
		},
	)
	if err != nil {
		return err
	}
	auditService, err := audit.NewService(audit.ServiceConfig{
		Repository: audit.NewPostgresRepository(),
		Database:   db,
	})
	if err != nil {
		return err
	}
	identityRetention, err := guests.NewIdentityRetentionWorker(
		guests.IdentityRetentionWorkerConfig{
			Repository:   guests.NewPostgresIdentityRepository(),
			Database:     db,
			Transactions: txManager,
			Audit:        auditService,
		},
	)
	if err != nil {
		return err
	}
	var identityKeyRotation *guests.IdentityKeyRotationWorker
	var staffProfileKeyRotation *staffprofiles.KeyRotationWorker
	if len(cfg.GuestIdentity.Keys) > 0 {
		keyring, err := guests.NewIdentityKeyring(
			cfg.GuestIdentity.ActiveKeyID,
			cfg.GuestIdentity.Keys,
		)
		if err != nil {
			return err
		}
		identityKeyRotation, err = guests.NewIdentityKeyRotationWorker(
			guests.IdentityKeyRotationWorkerConfig{
				Repository:   guests.NewPostgresIdentityRepository(),
				Database:     db,
				Transactions: txManager,
				Keyring:      keyring,
				Audit:        auditService,
			},
		)
		if err != nil {
			return err
		}
		staffProfileKeyRotation, err = staffprofiles.NewKeyRotationWorker(
			staffprofiles.KeyRotationWorkerConfig{
				Repository:   staffprofiles.NewPostgresRepository(),
				Database:     db,
				Transactions: txManager,
				Keyring:      keyring,
				Audit:        auditService,
			},
		)
		if err != nil {
			return err
		}
	}

	// ---------------------------------------------------------------------
	// Notification delivery
	// ---------------------------------------------------------------------

	var emailSenders notifications.EmailSenderResolver = unavailableEmailSenderResolver{}
	if cfg.Brevo.APIKey != "" {
		sender, err := brevoclient.NewClient(
			cfg.Brevo.APIKey,
			cfg.Brevo.SenderEmail,
			cfg.Brevo.SenderName,
		)
		if err != nil {
			return err
		}
		emailSenders, err = integrations.NewEmailSenderResolver(sender)
		if err != nil {
			return err
		}
	}
	notificationService, err := notifications.NewService(
		notifications.ServiceConfig{
			Repository:   notifications.NewPostgresRepository(),
			Database:     db,
			Transactions: txManager,
			Renderer:     notifications.NewGoTemplateRenderer(),
			EmailSenders: emailSenders,
		},
	)
	if err != nil {
		return err
	}

	worker := &worker{
		logger: logger,

		db: db,

		transactions: txManager,

		notifications: notificationService,

		reservationExpiry:       reservationExpiry,
		identityRetention:       identityRetention,
		identityKeyRotation:     identityKeyRotation,
		staffProfileKeyRotation: staffProfileKeyRotation,

		pollInterval: workerCfg.PollInterval,

		batchSize: workerCfg.BatchSize,
	}

	// ---------------------------------------------------------------------
	// Run
	// ---------------------------------------------------------------------

	if err := worker.Run(rootCtx); err != nil {
		if errors.Is(
			err,
			context.Canceled,
		) {
			logger.Info(
				"worker cancellation received",
			)

			return nil
		}

		return err
	}

	logger.Info(
		"GCIRH worker stopped",
	)

	return nil
}

// -------------------------------------------------------------------------
// Worker
// -------------------------------------------------------------------------

// worker coordinates background application jobs.
//
// Individual business-domain processing methods should remain small and be
// backed by their domain service rather than placing SQL or provider logic in
// this executable.
type worker struct {
	logger *slog.Logger

	db *database.Postgres

	transactions database.TransactionManager

	notifications           *notifications.Service
	reservationExpiry       *reservations.ExpiryProcessor
	identityRetention       *guests.IdentityRetentionWorker
	identityKeyRotation     *guests.IdentityKeyRotationWorker
	staffProfileKeyRotation *staffprofiles.KeyRotationWorker

	pollInterval time.Duration

	batchSize int
}

// Run starts the background polling lifecycle.
//
// The first iteration runs immediately so queued work does not need to wait
// one complete PollInterval after process startup.
func (w *worker) Run(
	ctx context.Context,
) error {
	if err := w.validate(); err != nil {
		return err
	}

	w.logger.Info(
		"background worker started",
	)

	if err := w.runCycle(ctx); err != nil {
		w.logger.ErrorContext(
			ctx,
			"initial worker cycle failed",
			logging.Error(err),
		)
	}

	ticker := time.NewTicker(
		w.pollInterval,
	)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.logger.Info(
				"background worker stopping",
			)

			return nil

		case <-ticker.C:
			if err := w.runCycle(ctx); err != nil {
				// A failed cycle is logged but does not terminate the whole
				// process. A later cycle can continue servicing independent
				// work.
				w.logger.ErrorContext(
					ctx,
					"worker cycle failed",
					logging.Error(err),
				)
			}
		}
	}
}

// runCycle executes each background domain processor once.
func (w *worker) runCycle(
	ctx context.Context,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	// Check PostgreSQL before attempting domain work.
	if err := w.db.Health(ctx); err != nil {
		return err
	}

	ready, err := w.notifications.AcquireReady(
		ctx,
		notifications.QueueFilter{
			Channel: notifications.ChannelEmail,
			Limit:   w.batchSize,
		},
	)
	if err != nil {
		return fmt.Errorf("acquire email notifications: %w", err)
	}
	_, deliveryErrors := w.notifications.DeliverAcquiredEmailBatch(
		ctx,
		ready,
	)
	cycleErrors := append([]error(nil), deliveryErrors...)
	expiredReservations, err := w.reservationExpiry.ExpirePending(
		ctx,
		time.Now().UTC(),
		w.batchSize,
	)
	if err != nil {
		cycleErrors = append(
			cycleErrors,
			fmt.Errorf("expire pending reservations: %w", err),
		)
	}
	if expiredReservations > 0 {
		w.logger.InfoContext(
			ctx,
			"expired pending reservation holds",
			slog.Int("count", expiredReservations),
		)
	}
	purgedIdentities, err := w.identityRetention.PurgeExpired(ctx, w.batchSize)
	if err != nil {
		cycleErrors = append(cycleErrors, fmt.Errorf("purge expired guest identities: %w", err))
	}
	if purgedIdentities > 0 {
		w.logger.InfoContext(
			ctx,
			"purged expired guest identity records",
			slog.Int("count", purgedIdentities),
		)
	}
	if w.identityKeyRotation != nil {
		rotatedIdentities, err := w.identityKeyRotation.RotateBatch(ctx, w.batchSize)
		if err != nil {
			cycleErrors = append(cycleErrors, fmt.Errorf("rotate guest identity encryption keys: %w", err))
		}
		if rotatedIdentities > 0 {
			w.logger.InfoContext(ctx, "rotated guest identity encryption keys", slog.Int("count", rotatedIdentities))
		}
	}
	if w.staffProfileKeyRotation != nil {
		rotatedProfiles, err := w.staffProfileKeyRotation.RotateBatch(ctx, w.batchSize)
		if err != nil {
			cycleErrors = append(cycleErrors, fmt.Errorf("rotate staff profile encryption keys: %w", err))
		}
		if rotatedProfiles > 0 {
			w.logger.InfoContext(ctx, "rotated staff profile encryption keys", slog.Int("count", rotatedProfiles))
		}
	}
	return errors.Join(cycleErrors...)
}

// validate checks worker infrastructure before the polling loop starts.
func (w *worker) validate() error {
	if w == nil {
		return errors.New(
			"worker is not initialized",
		)
	}

	if w.logger == nil {
		return errors.New(
			"worker logger is not initialized",
		)
	}

	if w.db == nil {
		return errors.New(
			"worker database is not initialized",
		)
	}

	if w.transactions == nil {
		return errors.New(
			"worker transaction manager is not initialized",
		)
	}

	if w.notifications == nil {
		return errors.New(
			"worker notification service is not initialized",
		)
	}
	if w.reservationExpiry == nil {
		return errors.New("worker reservation expiry processor is not initialized")
	}
	if w.identityRetention == nil {
		return errors.New("worker guest identity retention worker is not initialized")
	}

	if w.pollInterval <= 0 {
		return errors.New(
			"worker poll interval must be positive",
		)
	}

	if w.batchSize <= 0 {
		return errors.New(
			"worker batch size must be positive",
		)
	}

	return nil
}

type unavailableEmailSenderResolver struct{}

func (unavailableEmailSenderResolver) ResolveEmailSender(
	context.Context,
	notifications.Notification,
) (notifications.EmailSender, error) {
	return nil, errors.New("notification email delivery is not configured")
}

// -------------------------------------------------------------------------
// Worker Configuration
// -------------------------------------------------------------------------

func loadWorkerConfig() (
	workerConfig,
	error,
) {
	cfg := workerConfig{
		PollInterval: defaultPollInterval,

		BatchSize: defaultBatchSize,

		ShutdownTimeout: defaultShutdownTimeout,
	}

	if raw := strings.TrimSpace(
		os.Getenv(
			"WORKER_POLL_INTERVAL",
		),
	); raw != "" {
		value, err :=
			time.ParseDuration(raw)
		if err != nil {
			return workerConfig{},
				errors.New(
					"WORKER_POLL_INTERVAL must be a valid duration",
				)
		}

		cfg.PollInterval = value
	}

	if raw := strings.TrimSpace(
		os.Getenv(
			"WORKER_BATCH_SIZE",
		),
	); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil {
			return workerConfig{},
				errors.New(
					"WORKER_BATCH_SIZE must be an integer",
				)
		}

		cfg.BatchSize = value
	}

	if raw := strings.TrimSpace(
		os.Getenv(
			"WORKER_SHUTDOWN_TIMEOUT",
		),
	); raw != "" {
		value, err :=
			time.ParseDuration(raw)
		if err != nil {
			return workerConfig{},
				errors.New(
					"WORKER_SHUTDOWN_TIMEOUT must be a valid duration",
				)
		}

		cfg.ShutdownTimeout = value
	}

	if cfg.PollInterval <= 0 {
		return workerConfig{},
			errors.New(
				"WORKER_POLL_INTERVAL must be greater than zero",
			)
	}

	if cfg.BatchSize <= 0 {
		return workerConfig{},
			errors.New(
				"WORKER_BATCH_SIZE must be greater than zero",
			)
	}

	if cfg.BatchSize > 500 {
		return workerConfig{},
			errors.New(
				"WORKER_BATCH_SIZE must not exceed 500",
			)
	}

	if cfg.ShutdownTimeout <= 0 {
		return workerConfig{},
			errors.New(
				"WORKER_SHUTDOWN_TIMEOUT must be greater than zero",
			)
	}

	return cfg, nil
}
