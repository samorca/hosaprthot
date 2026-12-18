package availability

import (
	"errors"
	"net/http"

	"github.com/samorca/gcirh/internal/platform/httpserver"
)

const (
	availabilityPropertyRoutePrefix = "/api/v1/properties"

	publicAvailabilityPropertyRoutePrefix = "/api/v1/public/properties"
)

// Routes registers availability-domain HTTP endpoints.
//
// Authentication and authorization are injected by the application
// composition layer rather than hard-coded into this package.
//
// The middleware groups intentionally distinguish:
//
//   - public availability checks
//   - staff availability/configuration reads
//   - inventory and restriction management
type Routes struct {
	handler *Handler

	publicMiddleware []httpserver.Middleware
	readMiddleware   []httpserver.Middleware
	manageMiddleware []httpserver.Middleware
}

// RoutesConfig contains dependencies and middleware required by availability
// routes.
type RoutesConfig struct {
	Handler *Handler

	// PublicMiddleware applies to guest-facing availability checks.
	//
	// It must not require staff authentication. The application can attach
	// throttling, request tracing, or other public API controls.
	PublicMiddleware []httpserver.Middleware

	// ReadMiddleware protects staff-facing availability reads.
	//
	// Intended permission:
	//
	//	availability.read
	ReadMiddleware []httpserver.Middleware

	// ManageMiddleware protects inventory overrides and availability
	// restrictions.
	//
	// Intended permission:
	//
	//	availability.manage
	ManageMiddleware []httpserver.Middleware
}

// NewRoutes creates the availability route registrar.
func NewRoutes(
	cfg RoutesConfig,
) (*Routes, error) {
	if cfg.Handler == nil {
		return nil, errors.New(
			"availability handler must not be nil",
		)
	}

	return &Routes{
		handler: cfg.Handler,

		publicMiddleware: cloneAvailabilityMiddleware(
			cfg.PublicMiddleware,
		),

		readMiddleware: cloneAvailabilityMiddleware(
			cfg.ReadMiddleware,
		),

		manageMiddleware: cloneAvailabilityMiddleware(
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

	r.registerPublicRoutes(mux)
	r.registerAvailabilityRoutes(mux)
	r.registerInventoryOverrideRoutes(mux)
	r.registerRestrictionRoutes(mux)
}

// -------------------------------------------------------------------------
// Public Availability
// -------------------------------------------------------------------------

func (r *Routes) registerPublicRoutes(
	mux *http.ServeMux,
) {
	mux.Handle(
		"POST "+
			publicAvailabilityPropertyRoutePrefix+
			"/{propertyID}/availability/check",
		r.public(
			http.HandlerFunc(
				r.handler.PublicCheck,
			),
		),
	)
	mux.Handle(
		"POST /api/v1/public/organizations/{organizationSlug}/availability/search",
		r.public(
			http.HandlerFunc(
				r.handler.PublicSearch,
			),
		),
	)
}

// -------------------------------------------------------------------------
// Staff Availability
// -------------------------------------------------------------------------

func (r *Routes) registerAvailabilityRoutes(
	mux *http.ServeMux,
) {
	mux.Handle(
		"POST "+
			availabilityPropertyRoutePrefix+
			"/{propertyID}/availability/check",
		r.read(
			http.HandlerFunc(
				r.handler.StaffCheck,
			),
		),
	)
}

// -------------------------------------------------------------------------
// Inventory Overrides
// -------------------------------------------------------------------------

func (r *Routes) registerInventoryOverrideRoutes(
	mux *http.ServeMux,
) {
	base :=
		availabilityPropertyRoutePrefix +
			"/{propertyID}/availability/inventory-overrides"

	// Staff configuration reads.
	mux.Handle(
		"GET "+base,
		r.read(
			http.HandlerFunc(
				r.handler.ListInventoryOverrides,
			),
		),
	)

	mux.Handle(
		"GET "+base+"/{overrideID}",
		r.read(
			http.HandlerFunc(
				r.handler.GetInventoryOverride,
			),
		),
	)

	// Inventory management.
	mux.Handle(
		"POST "+base,
		r.manage(
			http.HandlerFunc(
				r.handler.CreateInventoryOverride,
			),
		),
	)

	mux.Handle(
		"PUT "+base+"/{overrideID}",
		r.manage(
			http.HandlerFunc(
				r.handler.UpdateInventoryOverride,
			),
		),
	)

	mux.Handle(
		"DELETE "+base+"/{overrideID}",
		r.manage(
			http.HandlerFunc(
				r.handler.DeleteInventoryOverride,
			),
		),
	)
}

// -------------------------------------------------------------------------
// Availability Restrictions
// -------------------------------------------------------------------------

func (r *Routes) registerRestrictionRoutes(
	mux *http.ServeMux,
) {
	base :=
		availabilityPropertyRoutePrefix +
			"/{propertyID}/availability/restrictions"

	// Staff configuration reads.
	mux.Handle(
		"GET "+base,
		r.read(
			http.HandlerFunc(
				r.handler.ListRestrictions,
			),
		),
	)

	mux.Handle(
		"GET "+base+"/{restrictionID}",
		r.read(
			http.HandlerFunc(
				r.handler.GetRestriction,
			),
		),
	)

	// Restriction management.
	mux.Handle(
		"POST "+base,
		r.manage(
			http.HandlerFunc(
				r.handler.CreateRestriction,
			),
		),
	)

	mux.Handle(
		"PUT "+base+"/{restrictionID}",
		r.manage(
			http.HandlerFunc(
				r.handler.UpdateRestriction,
			),
		),
	)

	mux.Handle(
		"DELETE "+base+"/{restrictionID}",
		r.manage(
			http.HandlerFunc(
				r.handler.DeleteRestriction,
			),
		),
	)
}

// -------------------------------------------------------------------------
// Middleware
// -------------------------------------------------------------------------

func (r *Routes) public(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.publicMiddleware...,
	).Then(handler)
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

func cloneAvailabilityMiddleware(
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
