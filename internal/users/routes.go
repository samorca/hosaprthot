package users

import (
	"errors"
	"net/http"

	"github.com/samorca/gcirh/internal/platform/httpserver"
)

const (
	usersRoutePrefix = "/api/v1/users"
)

// Routes registers users-domain HTTP endpoints.
//
// Authentication and authorization are injected through middleware rather than
// being hard-coded into the users package.
type Routes struct {
	handler *Handler

	readMiddleware   []httpserver.Middleware
	manageMiddleware []httpserver.Middleware
}

// RoutesConfig contains dependencies and middleware required by users routes.
type RoutesConfig struct {
	Handler *Handler

	// ReadMiddleware protects operations that expose staff/user information.
	//
	// Future examples:
	//
	//	Authenticate(...)
	//	RequirePermission("staff.read")
	ReadMiddleware []httpserver.Middleware

	// ManageMiddleware protects operations that mutate staff accounts.
	//
	// Future examples:
	//
	//	Authenticate(...)
	//	RequirePermission("staff.manage")
	ManageMiddleware []httpserver.Middleware
}

// NewRoutes creates the users route registrar.
func NewRoutes(
	cfg RoutesConfig,
) (*Routes, error) {
	if cfg.Handler == nil {
		return nil, errors.New(
			"users handler must not be nil",
		)
	}

	return &Routes{
		handler: cfg.Handler,

		readMiddleware: cloneMiddleware(
			cfg.ReadMiddleware,
		),

		manageMiddleware: cloneMiddleware(
			cfg.ManageMiddleware,
		),
	}, nil
}

// RegisterRoutes implements httpserver.RouteRegistrar.
func (r *Routes) RegisterRoutes(
	mux *http.ServeMux,
) {
	if r == nil ||
		r.handler == nil ||
		mux == nil {
		return
	}

	// Read operations.
	mux.Handle(
		"GET "+usersRoutePrefix,
		r.read(
			http.HandlerFunc(
				r.handler.List,
			),
		),
	)

	mux.Handle(
		"GET "+usersRoutePrefix+"/{id}",
		r.read(
			http.HandlerFunc(
				r.handler.Get,
			),
		),
	)

	// Profile management.
	mux.Handle(
		"PATCH "+usersRoutePrefix+"/{id}/profile",
		r.manage(
			http.HandlerFunc(
				r.handler.UpdateProfile,
			),
		),
	)

	// Lifecycle management.
	mux.Handle(
		"PATCH "+usersRoutePrefix+"/{id}/status",
		r.manage(
			http.HandlerFunc(
				r.handler.ChangeStatus,
			),
		),
	)

	mux.Handle(
		"POST "+usersRoutePrefix+"/{id}/enable",
		r.manage(
			http.HandlerFunc(
				r.handler.Enable,
			),
		),
	)

	mux.Handle(
		"POST "+usersRoutePrefix+"/{id}/disable",
		r.manage(
			http.HandlerFunc(
				r.handler.Disable,
			),
		),
	)

	mux.Handle(
		"POST "+usersRoutePrefix+"/{id}/suspend",
		r.manage(
			http.HandlerFunc(
				r.handler.Suspend,
			),
		),
	)

	mux.Handle(
		"POST "+usersRoutePrefix+"/{id}/deactivate",
		r.manage(
			http.HandlerFunc(
				r.handler.Deactivate,
			),
		),
	)

	mux.Handle(
		"POST "+usersRoutePrefix+"/{id}/reactivate",
		r.manage(
			http.HandlerFunc(
				r.handler.Reactivate,
			),
		),
	)

	mux.Handle(
		"DELETE "+usersRoutePrefix+"/{id}",
		r.manage(
			http.HandlerFunc(
				r.handler.Delete,
			),
		),
	)
}

func (r *Routes) read(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.readMiddleware...,
	).Then(handler)
}

func (r *Routes) manage(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.manageMiddleware...,
	).Then(handler)
}

func cloneMiddleware(
	middleware []httpserver.Middleware,
) []httpserver.Middleware {
	if len(middleware) == 0 {
		return nil
	}

	result := make(
		[]httpserver.Middleware,
		len(middleware),
	)

	copy(
		result,
		middleware,
	)

	return result
}
