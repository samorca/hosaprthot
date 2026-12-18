package stays

import (
	"errors"
	"net/http"

	"github.com/samorca/gcirh/internal/platform/httpserver"
)

const (
	stayPropertyRoutePrefix = "/api/v1/properties"
)

// Routes registers stay-domain HTTP endpoints.
//
// Authentication and authorization remain application-composition concerns.
// Separate middleware chains are provided for:
//
//   - stay.read
//   - stay.manage
//   - stay.checkin
//   - stay.checkout
//   - authenticated guest/profile access
type Routes struct {
	handler *Handler

	readMiddleware []httpserver.Middleware

	manageMiddleware []httpserver.Middleware

	checkInMiddleware  []httpserver.Middleware
	checkOutMiddleware []httpserver.Middleware

	profileMiddleware []httpserver.Middleware
}

// RoutesConfig contains dependencies and middleware required by stay routes.
type RoutesConfig struct {
	Handler *Handler

	// ReadMiddleware protects normal operational stay reads.
	//
	// Intended permission:
	//
	//	stay.read
	ReadMiddleware []httpserver.Middleware

	// ManageMiddleware protects stay creation, metadata changes, physical-room
	// assignment, and administrative deletion.
	//
	// Intended permission:
	//
	//	stay.manage
	ManageMiddleware []httpserver.Middleware

	// CheckInMiddleware protects the physical check-in operation.
	//
	// Intended permission:
	//
	//	stay.checkin
	CheckInMiddleware []httpserver.Middleware

	// CheckOutMiddleware protects the operational checkout.
	//
	// Intended permission:
	//
	//	stay.checkout
	CheckOutMiddleware []httpserver.Middleware

	// ProfileMiddleware protects the guest-safe stay representation.
	//
	// This must enforce authenticated guest ownership or an equivalent access
	// policy. It should not be configured as an anonymous/public endpoint.
	ProfileMiddleware []httpserver.Middleware
}

// NewRoutes creates the stay route registrar.
func NewRoutes(
	cfg RoutesConfig,
) (*Routes, error) {
	if cfg.Handler == nil {
		return nil, errors.New(
			"stay handler must not be nil",
		)
	}

	return &Routes{
		handler: cfg.Handler,

		readMiddleware: cloneStayMiddleware(
			cfg.ReadMiddleware,
		),

		manageMiddleware: cloneStayMiddleware(
			cfg.ManageMiddleware,
		),

		checkInMiddleware: cloneStayMiddleware(
			cfg.CheckInMiddleware,
		),

		checkOutMiddleware: cloneStayMiddleware(
			cfg.CheckOutMiddleware,
		),

		profileMiddleware: cloneStayMiddleware(
			cfg.ProfileMiddleware,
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

	r.registerDirectoryRoutes(mux)
	r.registerReservationStayRoutes(mux)
	r.registerProfileRoutes(mux)
}

// -------------------------------------------------------------------------
// Stay Directory
// -------------------------------------------------------------------------

func (r *Routes) registerDirectoryRoutes(
	mux *http.ServeMux,
) {
	base :=
		stayPropertyRoutePrefix +
			"/{propertyID}/stays"

	// ---------------------------------------------------------------------
	// Reads
	// ---------------------------------------------------------------------

	mux.Handle(
		"GET "+base,
		r.read(
			http.HandlerFunc(
				r.handler.List,
			),
		),
	)

	mux.Handle(
		"GET "+base+"/{stayID}",
		r.read(
			http.HandlerFunc(
				r.handler.Get,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Creation
	// ---------------------------------------------------------------------

	mux.Handle(
		"POST "+base,
		r.manage(
			http.HandlerFunc(
				r.handler.Create,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Administrative metadata
	// ---------------------------------------------------------------------

	mux.Handle(
		"PUT "+base+"/{stayID}",
		r.manage(
			http.HandlerFunc(
				r.handler.Update,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Physical room assignment
	// ---------------------------------------------------------------------

	mux.Handle(
		"PUT "+
			base+
			"/{stayID}/room",
		r.manage(
			http.HandlerFunc(
				r.handler.AssignRoom,
			),
		),
	)

	mux.Handle(
		"DELETE "+
			base+
			"/{stayID}/room",
		r.manage(
			http.HandlerFunc(
				r.handler.ClearRoomAssignment,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Check-In
	// ---------------------------------------------------------------------

	mux.Handle(
		"POST "+
			base+
			"/{stayID}/check-in",
		r.checkIn(
			http.HandlerFunc(
				r.handler.CheckIn,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Check-Out
	// ---------------------------------------------------------------------

	mux.Handle(
		"POST "+
			base+
			"/{stayID}/check-out",
		r.checkOut(
			http.HandlerFunc(
				r.handler.CheckOut,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Administrative deletion
	// ---------------------------------------------------------------------

	// Current policy allows soft deletion only after CHECKED_OUT.
	mux.Handle(
		"DELETE "+base+"/{stayID}",
		r.manage(
			http.HandlerFunc(
				r.handler.Delete,
			),
		),
	)
}

// -------------------------------------------------------------------------
// Reservation -> Stay
// -------------------------------------------------------------------------

func (r *Routes) registerReservationStayRoutes(
	mux *http.ServeMux,
) {
	// This makes the reservation/stay relationship directly navigable without
	// requiring clients to search the full stay directory.
	mux.Handle(
		"GET "+
			stayPropertyRoutePrefix+
			"/{propertyID}/reservations/{reservationID}/stay",
		r.read(
			http.HandlerFunc(
				r.handler.GetByReservation,
			),
		),
	)
}

// -------------------------------------------------------------------------
// Guest-Safe Stay Profile
// -------------------------------------------------------------------------

func (r *Routes) registerProfileRoutes(
	mux *http.ServeMux,
) {
	mux.Handle(
		"GET "+
			stayPropertyRoutePrefix+
			"/{propertyID}/stays/{stayID}/profile",
		r.profile(
			http.HandlerFunc(
				r.handler.GetProfile,
			),
		),
	)
}

// -------------------------------------------------------------------------
// Middleware
// -------------------------------------------------------------------------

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

func (r *Routes) checkIn(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.checkInMiddleware...,
	).Then(handler)
}

func (r *Routes) checkOut(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.checkOutMiddleware...,
	).Then(handler)
}

func (r *Routes) profile(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.profileMiddleware...,
	).Then(handler)
}

func cloneStayMiddleware(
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
