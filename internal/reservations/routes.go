package reservations

import (
	"errors"
	"net/http"

	"github.com/samorca/gcirh/internal/platform/httpserver"
)

const (
	reservationPropertyRoutePrefix = "/api/v1/properties"

	publicReservationPropertyRoutePrefix = "/api/v1/public/properties"
)

// Routes registers reservation-domain HTTP endpoints.
//
// Authentication and authorization are injected by the application
// composition layer rather than hard-coded into the reservations package.
//
// Public reservation creation and public reservation retrieval intentionally
// use different middleware chains. Knowing a confirmation code alone should
// not automatically grant access to guest reservation details.
type Routes struct {
	handler *Handler

	publicCreateMiddleware []httpserver.Middleware

	guestLookupMiddleware []httpserver.Middleware

	readMiddleware   []httpserver.Middleware
	manageMiddleware []httpserver.Middleware
	createMiddleware []httpserver.Middleware
	updateMiddleware []httpserver.Middleware
	cancelMiddleware []httpserver.Middleware
	deleteMiddleware []httpserver.Middleware
}

func (r *Routes) create(handler http.Handler) http.Handler {
	return httpserver.NewChain(r.createMiddleware...).Then(handler)
}

func (r *Routes) update(handler http.Handler) http.Handler {
	return httpserver.NewChain(r.updateMiddleware...).Then(handler)
}

func (r *Routes) cancel(handler http.Handler) http.Handler {
	return httpserver.NewChain(r.cancelMiddleware...).Then(handler)
}

func (r *Routes) delete(handler http.Handler) http.Handler {
	return httpserver.NewChain(r.deleteMiddleware...).Then(handler)
}

func reservationMiddlewareOrFallback(
	middleware []httpserver.Middleware,
	fallback []httpserver.Middleware,
) []httpserver.Middleware {
	if len(middleware) > 0 {
		return cloneReservationMiddleware(middleware)
	}
	return cloneReservationMiddleware(fallback)
}

// RoutesConfig contains dependencies and middleware required by reservation
// routes.
type RoutesConfig struct {
	Handler *Handler

	// PublicCreateMiddleware applies to guest booking creation.
	//
	// It should not require staff authentication. The application can attach
	// public throttling, request tracing, abuse prevention, or similar controls.
	PublicCreateMiddleware []httpserver.Middleware

	// GuestLookupMiddleware protects guest-facing reservation retrieval.
	//
	// A confirmation code is an identifier, not an authentication secret.
	// Application composition should therefore attach a guest verification,
	// authenticated guest, signed-token, or equivalent authorization mechanism
	// before enabling this endpoint.
	GuestLookupMiddleware []httpserver.Middleware

	// ReadMiddleware protects staff-facing reservation reads.
	//
	// Intended permission:
	//
	//	reservation.read
	ReadMiddleware []httpserver.Middleware

	// ManageMiddleware protects reservation mutations.
	//
	// Intended permission:
	//
	//	reservation.manage
	ManageMiddleware []httpserver.Middleware

	// Operation-specific middleware can narrow legacy ManageMiddleware access.
	CreateMiddleware []httpserver.Middleware
	UpdateMiddleware []httpserver.Middleware
	CancelMiddleware []httpserver.Middleware
	DeleteMiddleware []httpserver.Middleware
}

// NewRoutes creates the reservations route registrar.
func NewRoutes(
	cfg RoutesConfig,
) (*Routes, error) {
	if cfg.Handler == nil {
		return nil, errors.New(
			"reservations handler must not be nil",
		)
	}

	return &Routes{
		handler: cfg.Handler,

		publicCreateMiddleware: cloneReservationMiddleware(
			cfg.PublicCreateMiddleware,
		),

		guestLookupMiddleware: cloneReservationMiddleware(
			cfg.GuestLookupMiddleware,
		),

		readMiddleware: cloneReservationMiddleware(
			cfg.ReadMiddleware,
		),

		manageMiddleware: cloneReservationMiddleware(
			cfg.ManageMiddleware,
		),
		createMiddleware: reservationMiddlewareOrFallback(
			cfg.CreateMiddleware,
			cfg.ManageMiddleware,
		),
		updateMiddleware: reservationMiddlewareOrFallback(
			cfg.UpdateMiddleware,
			cfg.ManageMiddleware,
		),
		cancelMiddleware: reservationMiddlewareOrFallback(
			cfg.CancelMiddleware,
			cfg.ManageMiddleware,
		),
		deleteMiddleware: reservationMiddlewareOrFallback(
			cfg.DeleteMiddleware,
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
	r.registerStaffReservationRoutes(mux)
}

// -------------------------------------------------------------------------
// Public Reservation Routes
// -------------------------------------------------------------------------

func (r *Routes) registerPublicRoutes(
	mux *http.ServeMux,
) {
	base :=
		publicReservationPropertyRoutePrefix +
			"/{propertyID}/reservations"

	// Guest booking creation.
	mux.Handle(
		"POST "+base,
		r.publicCreate(
			http.HandlerFunc(
				r.handler.PublicCreate,
			),
		),
	)

	// Guest-facing reservation retrieval.
	//
	// This is intentionally not registered through publicCreateMiddleware.
	// It may expose guest contact and stay information and therefore requires
	// its own verification boundary.
	mux.Handle(
		"GET "+base+"/{confirmationCode}",
		r.guestLookup(
			http.HandlerFunc(
				r.handler.PublicGetByConfirmationCode,
			),
		),
	)
}

// -------------------------------------------------------------------------
// Staff Reservation Routes
// -------------------------------------------------------------------------

func (r *Routes) registerStaffReservationRoutes(
	mux *http.ServeMux,
) {
	base :=
		reservationPropertyRoutePrefix +
			"/{propertyID}/reservations"

	// ---------------------------------------------------------------------
	// Reservation reads
	// ---------------------------------------------------------------------

	mux.Handle(
		"GET "+base,
		r.read(
			http.HandlerFunc(
				r.handler.ListReservations,
			),
		),
	)

	mux.Handle(
		"GET "+base+"/{reservationID}",
		r.read(
			http.HandlerFunc(
				r.handler.GetReservation,
			),
		),
	)

	// Full aggregate includes inventory-consumption rows and immutable nightly
	// pricing snapshots.
	mux.Handle(
		"GET "+
			base+
			"/{reservationID}/aggregate",
		r.read(
			http.HandlerFunc(
				r.handler.GetAggregate,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Reservation creation / metadata
	// ---------------------------------------------------------------------

	mux.Handle(
		"POST "+base,
		r.create(
			http.HandlerFunc(
				r.handler.StaffCreate,
			),
		),
	)

	mux.Handle(
		"PUT "+base+"/{reservationID}",
		r.update(
			http.HandlerFunc(
				r.handler.UpdateReservation,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Stay modification
	// ---------------------------------------------------------------------

	// A stay modification is deliberately a dedicated operation rather than
	// part of the generic PUT because it requires:
	//
	//   - inventory locking
	//   - availability re-evaluation
	//   - repricing
	//   - reservation-night replacement
	//   - price-snapshot replacement
	mux.Handle(
		"PUT "+
			base+
			"/{reservationID}/stay",
		r.update(
			http.HandlerFunc(
				r.handler.ChangeStay,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Lifecycle
	// ---------------------------------------------------------------------

	mux.Handle(
		"POST "+
			base+
			"/{reservationID}/confirm",
		r.update(
			http.HandlerFunc(
				r.handler.ConfirmReservation,
			),
		),
	)

	mux.Handle(
		"POST "+
			base+
			"/{reservationID}/cancel",
		r.cancel(
			http.HandlerFunc(
				r.handler.CancelReservation,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Administrative deletion
	// ---------------------------------------------------------------------

	// Only an already-cancelled reservation may be soft deleted according to
	// the current service/domain policy.
	mux.Handle(
		"DELETE "+
			base+
			"/{reservationID}",
		r.delete(
			http.HandlerFunc(
				r.handler.DeleteReservation,
			),
		),
	)
}

// -------------------------------------------------------------------------
// Middleware
// -------------------------------------------------------------------------

func (r *Routes) publicCreate(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.publicCreateMiddleware...,
	).Then(handler)
}

func (r *Routes) guestLookup(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.guestLookupMiddleware...,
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

func cloneReservationMiddleware(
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
