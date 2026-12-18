package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/samorca/gcirh/internal/auth"
	"github.com/samorca/gcirh/internal/platform/config"
	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/logging"
	"github.com/samorca/gcirh/internal/users"
)

const bootstrapTimeout = 30 * time.Second

// bootstrapConfig contains credentials and identity information used only to
// create the initial administrative account.
//
// The password must never be logged.
type bootstrapConfig struct {
	Email string

	Password string

	FirstName string

	LastName string
}

func main() {
	if err := run(); err != nil {
		slog.Error(
			"administrator bootstrap failed",
			logging.Error(err),
		)

		os.Exit(1)
	}
}

func run() error {
	// ---------------------------------------------------------------------
	// Configuration
	// ---------------------------------------------------------------------

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	bootstrapCfg, err :=
		loadBootstrapConfig()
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
		"bootstrap_admin",
	)

	logger.Info(
		"starting administrator bootstrap",
		slog.String(
			"environment",
			cfg.App.Environment,
		),
	)

	// ---------------------------------------------------------------------
	// Process lifetime
	// ---------------------------------------------------------------------

	signalCtx, stop :=
		signal.NotifyContext(
			context.Background(),
			os.Interrupt,
			syscall.SIGTERM,
		)
	defer stop()

	ctx, cancel :=
		context.WithTimeout(
			signalCtx,
			bootstrapTimeout,
		)
	defer cancel()

	// ---------------------------------------------------------------------
	// PostgreSQL
	// ---------------------------------------------------------------------

	db, err := database.NewPostgres(
		ctx,
		database.PostgresConfig{
			DSN: cfg.Database.DSN(),

			MaxConnections: 2,

			MinConnections: 1,

			MaxConnectionLifetime: cfg.Database.ConnMaxLifetime,

			MaxConnectionIdleTime: cfg.Database.ConnMaxIdleTime,

			ApplicationName: cfg.App.Name +
				"-bootstrap-admin",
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
	// Transaction infrastructure
	// ---------------------------------------------------------------------

	txManager, err :=
		database.NewTransactionManager(db)
	if err != nil {
		return err
	}

	// ---------------------------------------------------------------------
	// Administrator creation
	// ---------------------------------------------------------------------
	//
	// IMPORTANT:
	//
	// Do not INSERT directly into the users/auth tables here.
	//
	// The bootstrap path must use the same user/auth domain rules as normal
	// account creation so that:
	//
	//   - password hashing remains centralized
	//   - identifier generation remains centralized
	//   - role/status invariants remain centralized
	//   - duplicate-user handling remains centralized
	//   - future audit integration remains possible
	//
	// Password is intentionally passed as application data and is never
	// written to logs.

	if err := bootstrapAdministrator(
		ctx,
		db,
		txManager,
		bootstrapCfg,
	); err != nil {
		return err
	}

	logger.Info(
		"administrator bootstrap completed",
		slog.String(
			"email",
			bootstrapCfg.Email,
		),
	)

	return nil
}

// ========================================================================
// Administrator Bootstrap
// ========================================================================

func bootstrapAdministrator(
	ctx context.Context,
	db database.Querier,
	transactions database.TransactionManager,
	cfg bootstrapConfig,
) error {
	if db == nil {
		return errors.New(
			"bootstrap database is not initialized",
		)
	}

	if transactions == nil {
		return errors.New(
			"bootstrap transaction manager is not initialized",
		)
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	passwordHasher, err :=
		auth.NewDefaultPasswordHasher()
	if err != nil {
		return fmt.Errorf(
			"initialize administrator password hasher: %w",
			err,
		)
	}

	passwordHash, err :=
		passwordHasher.Hash(
			cfg.Password,
		)
	if err != nil {
		return fmt.Errorf(
			"hash administrator password: %w",
			err,
		)
	}

	return transactions.WithinTransaction(
		ctx,
		func(tx database.Querier) error {
			userService, err :=
				users.NewService(
					users.ServiceConfig{
						Repository: users.NewPostgresRepository(),

						Database: tx,
					},
				)
			if err != nil {
				return fmt.Errorf(
					"initialize users service: %w",
					err,
				)
			}

			user, err :=
				userService.Create(
					ctx,
					users.CreateInput{
						Email: cfg.Email,

						PasswordHash: passwordHash,

						FirstName: cfg.FirstName,

						LastName: cfg.LastName,

						Status: users.StatusActive,
					},
				)
			if err != nil {
				return fmt.Errorf(
					"create administrator user: %w",
					err,
				)
			}

			tag, err := tx.Exec(
				ctx,
				`
					INSERT INTO user_roles (
						user_id,
						role_id
					)
					SELECT
						$1,
						id
					FROM roles
					WHERE lower(name) = lower($2)
					  AND system_role = true
					ON CONFLICT DO NOTHING
				`,
				user.ID.String(),
				"Administrator",
			)
			if err != nil {
				return fmt.Errorf(
					"assign administrator role: %w",
					err,
				)
			}

			if tag.RowsAffected() != 1 {
				return errors.New(
					"administrator system role is missing",
				)
			}

			return nil
		},
	)
}

// ========================================================================
// Bootstrap Configuration
// ========================================================================

func loadBootstrapConfig() (
	bootstrapConfig,
	error,
) {
	cfg := bootstrapConfig{
		Email: strings.ToLower(
			strings.TrimSpace(
				os.Getenv(
					"BOOTSTRAP_ADMIN_EMAIL",
				),
			),
		),

		Password: os.Getenv(
			"BOOTSTRAP_ADMIN_PASSWORD",
		),

		FirstName: strings.TrimSpace(
			os.Getenv(
				"BOOTSTRAP_ADMIN_FIRST_NAME",
			),
		),

		LastName: strings.TrimSpace(
			os.Getenv(
				"BOOTSTRAP_ADMIN_LAST_NAME",
			),
		),
	}

	if err := validateBootstrapConfig(
		cfg,
	); err != nil {
		return bootstrapConfig{}, err
	}

	return cfg, nil
}

func validateBootstrapConfig(
	cfg bootstrapConfig,
) error {
	var problems []error

	if cfg.Email == "" {
		problems = append(
			problems,
			errors.New(
				"BOOTSTRAP_ADMIN_EMAIL is required",
			),
		)
	} else {
		address, err :=
			mail.ParseAddress(
				cfg.Email,
			)

		if err != nil ||
			address.Address != cfg.Email {
			problems = append(
				problems,
				errors.New(
					"BOOTSTRAP_ADMIN_EMAIL must contain a valid email address",
				),
			)
		}
	}

	if cfg.Password == "" {
		problems = append(
			problems,
			errors.New(
				"BOOTSTRAP_ADMIN_PASSWORD is required",
			),
		)
	}

	if len(cfg.Password) < 12 {
		problems = append(
			problems,
			errors.New(
				"BOOTSTRAP_ADMIN_PASSWORD must contain at least 12 characters",
			),
		)
	}

	if cfg.FirstName == "" {
		problems = append(
			problems,
			errors.New(
				"BOOTSTRAP_ADMIN_FIRST_NAME is required",
			),
		)
	}

	if cfg.LastName == "" {
		problems = append(
			problems,
			errors.New(
				"BOOTSTRAP_ADMIN_LAST_NAME is required",
			),
		)
	}

	return errors.Join(problems...)
}
