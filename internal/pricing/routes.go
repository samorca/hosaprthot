package pricing

import (
	"errors"
	"net/http"

	"github.com/samorca/gcirh/internal/platform/httpserver"
)

const (
	pricingPropertyRoutePrefix       = "/api/v1/properties"
	publicPricingPropertyRoutePrefix = "/api/v1/public/properties"
)

// Routes registers pricing-domain HTTP endpoints.
//
// Authentication and authorization are injected by the application
// composition layer rather than hard-coded into this package.
//
// The middleware groups intentionally distinguish:
//
//   - public rate-plan and stay-pricing operations
//   - staff pricing reads
//   - pricing configuration management
type Routes struct {
	handler *Handler

	publicMiddleware []httpserver.Middleware
	readMiddleware   []httpserver.Middleware
	manageMiddleware []httpserver.Middleware
}

// RoutesConfig contains dependencies and middleware required by pricing
// routes.
type RoutesConfig struct {
	Handler *Handler

	// PublicMiddleware applies to guest-facing pricing operations.
	//
	// It must not require staff authentication, but the application may later
	// attach public throttling, request tracing, or abuse controls.
	PublicMiddleware []httpserver.Middleware

	// ReadMiddleware protects staff-facing pricing reads.
	//
	// Intended permission:
	//
	//	rate.read
	ReadMiddleware []httpserver.Middleware

	// ManageMiddleware protects rate-plan and room-type-rate configuration.
	//
	// Intended permission:
	//
	//	rate.manage
	ManageMiddleware []httpserver.Middleware
}

// NewRoutes creates the pricing route registrar.
func NewRoutes(
	cfg RoutesConfig,
) (*Routes, error) {
	if cfg.Handler == nil {
		return nil, errors.New(
			"pricing handler must not be nil",
		)
	}

	return &Routes{
		handler: cfg.Handler,

		publicMiddleware: clonePricingMiddleware(
			cfg.PublicMiddleware,
		),

		readMiddleware: clonePricingMiddleware(
			cfg.ReadMiddleware,
		),

		manageMiddleware: clonePricingMiddleware(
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
	r.registerRatePlanRoutes(mux)
	r.registerRoomTypeRateRoutes(mux)
}

// -------------------------------------------------------------------------
// Public Pricing
// -------------------------------------------------------------------------

func (r *Routes) registerPublicRoutes(
	mux *http.ServeMux,
) {
	// Public rate-plan presentation.
	mux.Handle(
		"GET "+
			publicPricingPropertyRoutePrefix+
			"/{propertyID}/rate-plans/{code}",
		r.public(
			http.HandlerFunc(
				r.handler.PublicGetRatePlanByCode,
			),
		),
	)

	// Public accommodation-price calculation.
	//
	// This endpoint prices a stay. It does not claim inventory availability
	// and therefore remains distinct from the future availability endpoint.
	mux.Handle(
		"POST "+
			publicPricingPropertyRoutePrefix+
			"/{propertyID}/pricing/stay",
		r.public(
			http.HandlerFunc(
				r.handler.PublicPriceStay,
			),
		),
	)
}

// -------------------------------------------------------------------------
// Rate Plans
// -------------------------------------------------------------------------

func (r *Routes) registerRatePlanRoutes(
	mux *http.ServeMux,
) {
	base :=
		pricingPropertyRoutePrefix +
			"/{propertyID}/rate-plans"

	// Staff pricing directory.
	mux.Handle(
		"GET "+base,
		r.read(
			http.HandlerFunc(
				r.handler.ListRatePlans,
			),
		),
	)

	mux.Handle(
		"GET "+base+"/{ratePlanID}",
		r.read(
			http.HandlerFunc(
				r.handler.GetRatePlan,
			),
		),
	)

	// Rate-plan configuration.
	mux.Handle(
		"POST "+base,
		r.manage(
			http.HandlerFunc(
				r.handler.CreateRatePlan,
			),
		),
	)

	mux.Handle(
		"PUT "+base+"/{ratePlanID}",
		r.manage(
			http.HandlerFunc(
				r.handler.UpdateRatePlan,
			),
		),
	)

	// Operational lifecycle.
	mux.Handle(
		"POST "+base+"/{ratePlanID}/activate",
		r.manage(
			http.HandlerFunc(
				r.handler.ActivateRatePlan,
			),
		),
	)

	mux.Handle(
		"POST "+base+"/{ratePlanID}/set-inactive",
		r.manage(
			http.HandlerFunc(
				r.handler.SetRatePlanInactive,
			),
		),
	)

	// Guest-facing publication state.
	mux.Handle(
		"POST "+base+"/{ratePlanID}/publish",
		r.manage(
			http.HandlerFunc(
				r.handler.PublishRatePlan,
			),
		),
	)

	mux.Handle(
		"POST "+base+"/{ratePlanID}/unpublish",
		r.manage(
			http.HandlerFunc(
				r.handler.UnpublishRatePlan,
			),
		),
	)

	// Administrative lifecycle.
	mux.Handle(
		"POST "+base+"/{ratePlanID}/deactivate",
		r.manage(
			http.HandlerFunc(
				r.handler.DeactivateRatePlan,
			),
		),
	)

	mux.Handle(
		"POST "+base+"/{ratePlanID}/reactivate",
		r.manage(
			http.HandlerFunc(
				r.handler.ReactivateRatePlan,
			),
		),
	)

	mux.Handle(
		"DELETE "+base+"/{ratePlanID}",
		r.manage(
			http.HandlerFunc(
				r.handler.DeleteRatePlan,
			),
		),
	)
}

// -------------------------------------------------------------------------
// Room-Type Rates
// -------------------------------------------------------------------------

func (r *Routes) registerRoomTypeRateRoutes(
	mux *http.ServeMux,
) {
	base :=
		pricingPropertyRoutePrefix +
			"/{propertyID}/room-type-rates"

	// Staff rate directory.
	mux.Handle(
		"GET "+base,
		r.read(
			http.HandlerFunc(
				r.handler.ListRoomTypeRates,
			),
		),
	)

	mux.Handle(
		"GET "+base+"/{rateID}",
		r.read(
			http.HandlerFunc(
				r.handler.GetRoomTypeRate,
			),
		),
	)

	// Price configuration.
	mux.Handle(
		"POST "+base,
		r.manage(
			http.HandlerFunc(
				r.handler.CreateRoomTypeRate,
			),
		),
	)

	mux.Handle(
		"PUT "+base+"/{rateID}",
		r.manage(
			http.HandlerFunc(
				r.handler.UpdateRoomTypeRate,
			),
		),
	)

	// Pricing-record lifecycle.
	mux.Handle(
		"POST "+base+"/{rateID}/activate",
		r.manage(
			http.HandlerFunc(
				r.handler.ActivateRoomTypeRate,
			),
		),
	)

	mux.Handle(
		"POST "+base+"/{rateID}/set-inactive",
		r.manage(
			http.HandlerFunc(
				r.handler.SetRoomTypeRateInactive,
			),
		),
	)

	mux.Handle(
		"POST "+base+"/{rateID}/deactivate",
		r.manage(
			http.HandlerFunc(
				r.handler.DeactivateRoomTypeRate,
			),
		),
	)

	mux.Handle(
		"POST "+base+"/{rateID}/reactivate",
		r.manage(
			http.HandlerFunc(
				r.handler.ReactivateRoomTypeRate,
			),
		),
	)

	mux.Handle(
		"DELETE "+base+"/{rateID}",
		r.manage(
			http.HandlerFunc(
				r.handler.DeleteRoomTypeRate,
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

func clonePricingMiddleware(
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
