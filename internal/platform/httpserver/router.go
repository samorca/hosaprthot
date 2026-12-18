package httpserver

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"sync/atomic"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/logging"
)

const (
	// APIV1Prefix is the stable prefix for version 1 of the GCIRH API.
	APIV1Prefix = "/api/v1"
)

// HealthChecker represents a dependency that can report whether it is ready
// to serve application traffic.
//
// The PostgreSQL infrastructure package already satisfies this contract
// through:
//
//	func (p *Postgres) Healthy(ctx context.Context) error
type HealthChecker interface {
	Healthy(ctx context.Context) error
}

// RouteRegistrar is implemented by domain HTTP route registrars.
//
// Examples:
//
//	properties.RegisterRoutes(...)
//	rooms.RegisterRoutes(...)
//	reservations.RegisterRoutes(...)
//
// Using this interface allows the root router to remain unaware of domain
// implementation details.
type RouteRegistrar interface {
	RegisterRoutes(mux *http.ServeMux)
}

// RouteRegistrarFunc lets a function satisfy RouteRegistrar.
type RouteRegistrarFunc func(mux *http.ServeMux)

// RegisterRoutes implements RouteRegistrar.
func (f RouteRegistrarFunc) RegisterRoutes(mux *http.ServeMux) {
	if f != nil {
		f(mux)
	}
}

// RouterConfig contains the dependencies required by the root router.
type RouterConfig struct {
	Logger *slog.Logger

	// ReadinessChecks contains dependencies that must be healthy before this
	// application instance should receive production traffic.
	ReadinessChecks []HealthChecker

	// Registrars contains domain HTTP route registrars.
	Registrars []RouteRegistrar
}

// Router owns the application's root HTTP route tree.
type Router struct {
	mux    *http.ServeMux
	logger *slog.Logger

	readinessChecks []HealthChecker

	ready atomic.Bool
}

// NewRouter constructs and initializes the root application router.
func NewRouter(cfg RouterConfig) (*Router, error) {
	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}

	logger = logging.Component(logger, "router")

	router := &Router{
		mux:             http.NewServeMux(),
		logger:          logger,
		readinessChecks: cfg.ReadinessChecks,
	}

	// The process is considered ready once construction and route
	// registration have completed. Runtime dependency checks are also
	// evaluated by /readyz.
	router.ready.Store(false)

	router.registerPlatformRoutes()

	for _, registrar := range cfg.Registrars {
		if registrar == nil {
			continue
		}

		registrar.RegisterRoutes(router.mux)
	}

	router.ready.Store(true)

	return router, nil
}

// Handler returns the root HTTP handler.
//
// Middleware will later wrap this handler before it is passed to Server.
func (r *Router) Handler() http.Handler {
	if r == nil || r.mux == nil {
		return http.NotFoundHandler()
	}

	return r.mux
}

// SetReady updates the application's explicit readiness state.
//
// During graceful shutdown, main can call:
//
//	router.SetReady(false)
//
// before shutting down the HTTP server. This allows load balancers or
// orchestrators to stop routing new traffic to the instance.
func (r *Router) SetReady(ready bool) {
	if r == nil {
		return
	}

	r.ready.Store(ready)
}

// registerPlatformRoutes registers endpoints owned by the platform rather
// than a business domain.
func (r *Router) registerPlatformRoutes() {
	// Public operational endpoints.
	r.mux.HandleFunc("GET /healthz", r.handleHealth)
	r.mux.HandleFunc("GET /readyz", r.handleReady)

	// API discovery/root endpoint.
	r.mux.HandleFunc("GET /api/v1", r.handleAPIRoot)
	r.mux.HandleFunc("GET /api/v1/", r.handleAPIRoot)
}

// handleHealth is the liveness endpoint.
//
// Liveness answers a deliberately narrow question:
//
//	"Is this application process alive enough to answer HTTP requests?"
//
// It does not verify PostgreSQL or other external dependencies. A temporary
// dependency outage should not necessarily cause an orchestrator to restart
// an otherwise healthy process.
func (r *Router) handleHealth(
	w http.ResponseWriter,
	_ *http.Request,
) {
	if err := WriteJSON(
		w,
		http.StatusOK,
		map[string]string{
			"status": "ok",
		},
	); err != nil {
		r.logger.Error(
			"failed to write liveness response",
			logging.Error(err),
		)
	}
}

// handleReady is the readiness endpoint.
//
// Readiness answers:
//
//	"Can this instance currently serve application traffic?"
//
// Unlike liveness, readiness checks required infrastructure dependencies.
func (r *Router) handleReady(
	w http.ResponseWriter,
	req *http.Request,
) {
	if !r.ready.Load() {
		r.writeNotReady(
			w,
			req,
			errors.New("application is not ready"),
		)
		return
	}

	for _, checker := range r.readinessChecks {
		if checker == nil {
			continue
		}

		if err := checker.Healthy(req.Context()); err != nil {
			r.writeNotReady(w, req, err)
			return
		}
	}

	if err := WriteJSON(
		w,
		http.StatusOK,
		map[string]string{
			"status": "ready",
		},
	); err != nil {
		r.logger.ErrorContext(
			req.Context(),
			"failed to write readiness response",
			logging.Error(err),
		)
	}
}

func (r *Router) writeNotReady(
	w http.ResponseWriter,
	req *http.Request,
	cause error,
) {
	r.logger.WarnContext(
		req.Context(),
		"application readiness check failed",
		logging.Error(cause),
	)

	WriteError(
		w,
		req,
		apperrors.Unavailable(
			"service is not ready",
		),
	)
}

// handleAPIRoot returns minimal API metadata.
//
// This endpoint intentionally does not expose internal implementation details
// or dependency information.
func (r *Router) handleAPIRoot(
	w http.ResponseWriter,
	req *http.Request,
) {
	if req.URL.Path != APIV1Prefix &&
		req.URL.Path != APIV1Prefix+"/" {
		WriteError(
			w,
			req,
			apperrors.NotFound("endpoint", req.URL.Path),
		)
		return
	}

	if err := WriteJSON(
		w,
		http.StatusOK,
		map[string]string{
			"name":    "gcirh",
			"version": "v1",
			"status":  "available",
		},
	); err != nil {
		r.logger.ErrorContext(
			req.Context(),
			"failed to write API root response",
			logging.Error(err),
		)
	}
}
