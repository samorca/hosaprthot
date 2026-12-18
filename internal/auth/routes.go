package auth

import (
	"errors"
	"net/http"

	"github.com/samorca/gcirh/internal/platform/httpserver"
)

const (
	authRoutePrefix       = "/api/v1/auth"
	adminSessionRouteBase = "/api/v1/admin/sessions"
)

// Routes registers authentication and session-management endpoints.
//
// The routes are deliberately divided into:
//
//   - Public authentication endpoints
//   - Authenticated user endpoints
//   - Administrative session-management endpoints
//
// Authorization policy is injected through middleware rather than hard-coded
// inside the auth package.
type Routes struct {
	handler *Handler

	publicMiddleware        []httpserver.Middleware
	authenticatedMiddleware []httpserver.Middleware
	adminMiddleware         []httpserver.Middleware
}

// RoutesConfig contains dependencies and middleware required by auth routes.
type RoutesConfig struct {
	Handler *Handler

	// PublicMiddleware applies to login and refresh.
	//
	// Typical future middleware:
	//
	//   - login rate limiting
	//   - request throttling
	//   - abuse detection
	PublicMiddleware []httpserver.Middleware

	// AuthenticatedMiddleware protects operations requiring a valid Principal.
	//
	// Authentication middleware should normally be included here.
	AuthenticatedMiddleware []httpserver.Middleware

	// AdminMiddleware protects administrative session-management operations.
	//
	// This should eventually contain both:
	//
	//   Authentication(...)
	//   RequirePermission("session.manage")
	//
	// Authentication without authorization is not sufficient for these routes.
	AdminMiddleware []httpserver.Middleware
}

// NewRoutes creates the authentication route registrar.
func NewRoutes(
	cfg RoutesConfig,
) (*Routes, error) {
	if cfg.Handler == nil {
		return nil, errors.New(
			"auth handler must not be nil",
		)
	}

	return &Routes{
		handler: cfg.Handler,

		publicMiddleware: cloneAuthMiddleware(
			cfg.PublicMiddleware,
		),

		authenticatedMiddleware: cloneAuthMiddleware(
			cfg.AuthenticatedMiddleware,
		),

		adminMiddleware: cloneAuthMiddleware(
			cfg.AdminMiddleware,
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

	r.registerPublicRoutes(mux)
	r.registerAuthenticatedRoutes(mux)
	r.registerAdminRoutes(mux)
}

func (r *Routes) registerPublicRoutes(
	mux *http.ServeMux,
) {
	mux.Handle("POST "+authRoutePrefix+"/staff-pin/login", r.public(http.HandlerFunc(r.handler.StaffPINLogin)))
	// Login.
	mux.Handle(
		"POST "+authRoutePrefix+"/login",
		r.public(
			http.HandlerFunc(
				r.handler.Login,
			),
		),
	)

	// Refresh-token rotation.
	mux.Handle(
		"POST "+authRoutePrefix+"/refresh",
		r.public(
			http.HandlerFunc(
				r.handler.Refresh,
			),
		),
	)
}

func (r *Routes) registerAuthenticatedRoutes(
	mux *http.ServeMux,
) {
	mux.Handle("POST "+authRoutePrefix+"/staff-pin", r.authenticated(http.HandlerFunc(r.handler.SetStaffPIN)))
	// Current authenticated identity.
	mux.Handle(
		"GET "+authRoutePrefix+"/me",
		r.authenticated(
			http.HandlerFunc(
				r.handler.Current,
			),
		),
	)

	// Logout current session.
	mux.Handle(
		"POST "+authRoutePrefix+"/logout",
		r.authenticated(
			http.HandlerFunc(
				r.handler.Logout,
			),
		),
	)

	// Password change.
	mux.Handle(
		"POST "+authRoutePrefix+"/change-password",
		r.authenticated(
			http.HandlerFunc(
				r.handler.ChangePassword,
			),
		),
	)

	// Current user's session directory.
	mux.Handle(
		"GET "+authRoutePrefix+"/sessions",
		r.authenticated(
			http.HandlerFunc(
				r.handler.ListMySessions,
			),
		),
	)

	// Sign out all sessions except the current session.
	//
	// Register this fixed route before the parameterized session route for
	// clarity, even though modern ServeMux chooses the more specific match.
	mux.Handle(
		"POST "+authRoutePrefix+"/sessions/revoke-others",
		r.authenticated(
			http.HandlerFunc(
				r.handler.RevokeOtherSessions,
			),
		),
	)

	// Revoke one session belonging to the authenticated user.
	mux.Handle(
		"DELETE "+authRoutePrefix+"/sessions/{id}",
		r.authenticated(
			http.HandlerFunc(
				r.handler.RevokeMySession,
			),
		),
	)
}

func (r *Routes) registerAdminRoutes(
	mux *http.ServeMux,
) {
	// Administrative session directory.
	mux.Handle(
		"GET "+adminSessionRouteBase,
		r.admin(
			http.HandlerFunc(
				r.handler.AdminListSessions,
			),
		),
	)

	// Administrative session revocation.
	mux.Handle(
		"POST "+adminSessionRouteBase+"/{id}/revoke",
		r.admin(
			http.HandlerFunc(
				r.handler.AdminRevokeSession,
			),
		),
	)
}

func (r *Routes) public(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.publicMiddleware...,
	).Then(handler)
}

func (r *Routes) authenticated(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.authenticatedMiddleware...,
	).Then(handler)
}

func (r *Routes) admin(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.adminMiddleware...,
	).Then(handler)
}

func cloneAuthMiddleware(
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
