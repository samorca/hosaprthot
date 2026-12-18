package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/samorca/gcirh/internal/demo"
	"github.com/samorca/gcirh/internal/platform/config"
	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/httpserver"
	"github.com/samorca/gcirh/internal/platform/logging"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "-healthcheck" {
		if err := healthcheck(); err != nil {
			slog.Error("API health check failed", logging.Error(err))
			os.Exit(1)
		}

		return
	}

	if err := run(); err != nil {
		slog.Error(
			"API terminated with an error",
			logging.Error(err),
		)

		os.Exit(1)
	}
}

func healthcheck() error {
	client := http.Client{
		Timeout: 3 * time.Second,
	}

	response, err := client.Get("http://127.0.0.1:8080/healthz")
	if err != nil {
		return fmt.Errorf("request liveness endpoint: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("liveness endpoint returned HTTP %d", response.StatusCode)
	}

	return nil
}

func run() error {
	// ---------------------------------------------------------------------
	// Configuration
	// ---------------------------------------------------------------------

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// ---------------------------------------------------------------------
	// Logging
	// ---------------------------------------------------------------------

	logger := logging.New(cfg)

	logging.SetDefault(logger)

	logger.Info(
		"starting GCIRH API",
		slog.String(
			"environment",
			cfg.App.Environment,
		),
		slog.String(
			"version",
			cfg.App.Version,
		),
	)

	// ---------------------------------------------------------------------
	// Application lifetime
	// ---------------------------------------------------------------------

	appCtx, stop :=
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
		appCtx,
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

			ApplicationName: cfg.App.Name + "-api",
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

	if cfg.DemoDataEnabled {
		result, err := demo.SeedShowcase(
			appCtx,
			db,
			txManager,
		)
		if err != nil {
			return fmt.Errorf("seed development showcase: %w", err)
		}
		logger.Info(
			"development showcase is ready",
			slog.String("property_id", result.PropertyID.String()),
			slog.Bool("seeded", result.Seeded),
		)
	}

	// txManager is available to domain services that need atomic workflows.
	_ = txManager

	// ---------------------------------------------------------------------
	registrars, err := newRouteRegistrars(
		db,
		txManager,
		cfg,
		logger,
	)
	if err != nil {
		return err
	}

	// ---------------------------------------------------------------------
	// Root router
	// ---------------------------------------------------------------------

	router, err := httpserver.NewRouter(
		httpserver.RouterConfig{
			Logger: logger,

			ReadinessChecks: []httpserver.HealthChecker{
				db,
			},

			Registrars: registrars,
		},
	)
	if err != nil {
		return err
	}

	// ---------------------------------------------------------------------
	// Global middleware
	// ---------------------------------------------------------------------

	securityConfig :=
		httpserver.DefaultSecurityHeadersConfig()

	if cfg.App.Environment ==
		config.EnvironmentProduction {
		securityConfig.HSTS = true
	}

	metrics := &httpserver.RequestMetrics{}
	handler := httpserver.NewChain(
		metrics.Middleware,
		httpserver.Recovery(logger),

		httpserver.RequestID(logger),

		httpserver.AccessLog(logger),

		httpserver.SecurityHeaders(
			securityConfig,
		),

		httpserver.CORS(
			cfg.CORS,
			logger,
		),
	).Then(
		router.Handler(),
	)

	// ---------------------------------------------------------------------
	// HTTP server
	// ---------------------------------------------------------------------

	server, err := httpserver.NewServer(
		cfg.HTTP,
		handler,
		logger,
	)
	if err != nil {
		return err
	}

	serverErrors := make(chan error, 2)

	var metricsServer *http.Server
	if cfg.Metrics.ListenAddress != "" {
		listener, err := net.Listen("tcp", cfg.Metrics.ListenAddress)
		if err != nil {
			return fmt.Errorf("listen for metrics: %w", err)
		}
		metricsServer = &http.Server{
			Handler:           metrics,
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       10 * time.Second,
			WriteTimeout:      10 * time.Second,
			IdleTimeout:       30 * time.Second,
		}
		defer metricsServer.Close()
		go func() {
			err := metricsServer.Serve(listener)
			if errors.Is(err, http.ErrServerClosed) {
				err = nil
			}
			serverErrors <- err
		}()
		logger.Info("metrics listener started", slog.String("address", cfg.Metrics.ListenAddress))
	}

	go func() {
		serverErrors <- server.Start()
	}()

	logger.Info(
		"GCIRH API started",
		slog.String(
			"address",
			server.Address(),
		),
	)

	// ---------------------------------------------------------------------
	// Await shutdown or fatal server failure
	// ---------------------------------------------------------------------

	select {
	case <-appCtx.Done():
		logger.Info(
			"application shutdown requested",
		)

	case err := <-serverErrors:
		if err != nil {
			return err
		}

		// A server that exits without application shutdown is unexpected.
		if appCtx.Err() == nil {
			return errors.New(
				"HTTP server stopped unexpectedly",
			)
		}
	}

	// Stop advertising readiness before shutting down HTTP.
	router.SetReady(false)

	shutdownCtx, cancel :=
		context.WithTimeout(
			context.Background(),
			cfg.HTTP.ShutdownTimeout,
		)
	defer cancel()

	var shutdownErrors []error
	if err := server.Shutdown(
		shutdownCtx,
	); err != nil {
		_ = server.Close()
		shutdownErrors = append(shutdownErrors, fmt.Errorf("shutdown API server: %w", err))
	}
	if metricsServer != nil {
		if err := metricsServer.Shutdown(shutdownCtx); err != nil {
			_ = metricsServer.Close()
			shutdownErrors = append(shutdownErrors, fmt.Errorf("shutdown metrics server: %w", err))
		}
	}
	if len(shutdownErrors) > 0 {
		return errors.Join(shutdownErrors...)
	}

	logger.Info(
		"GCIRH API shutdown completed",
	)

	return nil
}

// Ensure imports remain anchored while domain composition is introduced.
var _ http.Handler
