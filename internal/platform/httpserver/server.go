package httpserver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"

	"github.com/samorca/gcirh/internal/platform/config"
	"github.com/samorca/gcirh/internal/platform/logging"
)

// Server owns the application's HTTP server lifecycle.
//
// Routing and middleware construction belong outside this type. Server is
// responsible only for transport-level configuration, startup, and graceful
// shutdown.
type Server struct {
	server *http.Server
	logger *slog.Logger

	shutdownTimeout config.HTTPConfig

	startOnce sync.Once
	stopOnce  sync.Once
}

// NewServer constructs the application HTTP server.
//
// The supplied handler should already contain the router and middleware stack.
func NewServer(
	cfg config.HTTPConfig,
	handler http.Handler,
	logger *slog.Logger,
) (*Server, error) {
	if handler == nil {
		return nil, errors.New("HTTP handler must not be nil")
	}

	if logger == nil {
		logger = slog.Default()
	}

	logger = logging.Component(logger, "httpserver")

	httpServer := &http.Server{
		Addr:              cfg.Address(),
		Handler:           handler,
		ReadTimeout:       cfg.ReadTimeout,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,

		// Prevent the server package from writing operational errors through
		// the standard library's default logger. We intentionally leave this
		// nil for now and handle server lifecycle failures through slog.
		//
		// A slog-backed net/http ErrorLog adapter can be added later if we
		// need structured logging for protocol-level server errors.
		ErrorLog: nil,
	}

	return &Server{
		server:          httpServer,
		logger:          logger,
		shutdownTimeout: cfg,
	}, nil
}

// Start begins accepting HTTP requests.
//
// Start blocks until the HTTP server stops.
//
// http.ErrServerClosed is considered a normal shutdown condition and is not
// returned as an application error.
func (s *Server) Start() error {
	if s == nil || s.server == nil {
		return errors.New("HTTP server is not initialized")
	}

	var startErr error
	started := false

	s.startOnce.Do(func() {
		started = true

		s.logger.Info(
			"HTTP server starting",
			slog.String("address", s.server.Addr),
		)

		err := s.server.ListenAndServe()

		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			startErr = fmt.Errorf("HTTP server listen: %w", err)
			return
		}

		s.logger.Info(
			"HTTP server stopped accepting requests",
		)
	})

	if !started {
		return errors.New("HTTP server has already been started")
	}

	return startErr
}

// Shutdown gracefully shuts down the HTTP server.
//
// Shutdown first stops accepting new connections and then waits for active
// requests to finish until HTTP_SHUTDOWN_TIMEOUT is reached.
func (s *Server) Shutdown(ctx context.Context) error {
	if s == nil || s.server == nil {
		return nil
	}

	var shutdownErr error

	s.stopOnce.Do(func() {
		s.logger.Info(
			"HTTP server shutdown started",
			slog.String(
				"timeout",
				s.shutdownTimeout.ShutdownTimeout.String(),
			),
		)

		shutdownCtx, cancel := context.WithTimeout(
			ctx,
			s.shutdownTimeout.ShutdownTimeout,
		)
		defer cancel()

		if err := s.server.Shutdown(shutdownCtx); err != nil {
			shutdownErr = fmt.Errorf(
				"gracefully shutdown HTTP server: %w",
				err,
			)
			return
		}

		s.logger.Info(
			"HTTP server shutdown completed",
		)
	})

	return shutdownErr
}

// Close immediately closes all active listeners and connections.
//
// Prefer Shutdown during normal application termination. Close is intended as
// a fallback when graceful shutdown cannot complete.
func (s *Server) Close() error {
	if s == nil || s.server == nil {
		return nil
	}

	s.logger.Warn(
		"HTTP server force close requested",
	)

	if err := s.server.Close(); err != nil &&
		!errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("close HTTP server: %w", err)
	}

	return nil
}

// HTTPServer exposes the underlying net/http server.
//
// Most application code should not need this method. It exists for integration
// points that require direct access to the standard-library server.
func (s *Server) HTTPServer() *http.Server {
	if s == nil {
		return nil
	}

	return s.server
}

// Address returns the configured listen address.
func (s *Server) Address() string {
	if s == nil || s.server == nil {
		return ""
	}

	return s.server.Addr
}
