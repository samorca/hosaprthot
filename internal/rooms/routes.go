package rooms

import (
	"errors"
	"net/http"

	"github.com/samorca/gcirh/internal/platform/httpserver"
)

const (
	roomsPropertyRoutePrefix       = "/api/v1/properties"
	publicRoomsPropertyRoutePrefix = "/api/v1/public/properties"
)

// Routes registers room-domain HTTP endpoints.
//
// Authorization is injected by the application composition layer rather than
// hard-coded into the rooms package.
//
// The middleware groups intentionally distinguish:
//
//   - public room-type presentation
//   - room/property inventory reads
//   - room configuration management
//   - operational room-status changes
//
// This allows operational staff to receive room.status.update without
// automatically receiving room.manage.
type Routes struct {
	handler *Handler

	publicMiddleware            []httpserver.Middleware
	readMiddleware              []httpserver.Middleware
	manageMiddleware            []httpserver.Middleware
	operationalStatusMiddleware []httpserver.Middleware
}

// RoutesConfig contains dependencies and middleware required by room routes.
type RoutesConfig struct {
	Handler *Handler

	// PublicMiddleware applies to guest-facing room-type endpoints.
	PublicMiddleware []httpserver.Middleware

	// ReadMiddleware protects staff-facing room and room-type reads.
	//
	// Intended permission:
	//
	//	room.read
	ReadMiddleware []httpserver.Middleware

	// ManageMiddleware protects configuration operations such as:
	//
	//   - room-type management
	//   - amenity management
	//   - room creation/configuration
	//   - lifecycle changes
	//
	// Intended permission:
	//
	//	room.manage
	ManageMiddleware []httpserver.Middleware

	// OperationalStatusMiddleware protects day-to-day room-status changes
	// independently from room configuration.
	//
	// Intended permission:
	//
	//	room.status.update
	OperationalStatusMiddleware []httpserver.Middleware
}

// NewRoutes creates the rooms route registrar.
func NewRoutes(
	cfg RoutesConfig,
) (*Routes, error) {
	if cfg.Handler == nil {
		return nil, errors.New(
			"rooms handler must not be nil",
		)
	}

	return &Routes{
		handler: cfg.Handler,

		publicMiddleware: cloneRoomsMiddleware(
			cfg.PublicMiddleware,
		),

		readMiddleware: cloneRoomsMiddleware(
			cfg.ReadMiddleware,
		),

		manageMiddleware: cloneRoomsMiddleware(
			cfg.ManageMiddleware,
		),

		operationalStatusMiddleware: cloneRoomsMiddleware(
			cfg.OperationalStatusMiddleware,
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
	r.registerRoomTypeRoutes(mux)
	r.registerAmenityRoutes(mux)
	r.registerRoomTypeAmenityRoutes(mux)
	r.registerPhysicalRoomRoutes(mux)
}

// -------------------------------------------------------------------------
// Public
// -------------------------------------------------------------------------

func (r *Routes) registerPublicRoutes(
	mux *http.ServeMux,
) {
	// Public room-type presentation.
	//
	// Physical room IDs and room numbers are deliberately not exposed through
	// this route.
	mux.Handle(
		"GET "+
			publicRoomsPropertyRoutePrefix+
			"/{propertyID}/room-types/{code}",
		r.public(
			http.HandlerFunc(
				r.handler.PublicGetRoomTypeByCode,
			),
		),
	)
}

// -------------------------------------------------------------------------
// Room Types
// -------------------------------------------------------------------------

func (r *Routes) registerRoomTypeRoutes(
	mux *http.ServeMux,
) {
	base :=
		roomsPropertyRoutePrefix +
			"/{propertyID}/room-types"

	// Staff room-type directory.
	mux.Handle(
		"GET "+base,
		r.read(
			http.HandlerFunc(
				r.handler.ListRoomTypes,
			),
		),
	)

	mux.Handle(
		"GET "+base+"/{roomTypeID}",
		r.read(
			http.HandlerFunc(
				r.handler.GetRoomType,
			),
		),
	)

	// Room-type configuration.
	mux.Handle(
		"POST "+base,
		r.manage(
			http.HandlerFunc(
				r.handler.CreateRoomType,
			),
		),
	)

	mux.Handle(
		"PUT "+base+"/{roomTypeID}",
		r.manage(
			http.HandlerFunc(
				r.handler.UpdateRoomType,
			),
		),
	)

	// Lifecycle.
	mux.Handle(
		"POST "+base+"/{roomTypeID}/activate",
		r.manage(
			http.HandlerFunc(
				r.handler.ActivateRoomType,
			),
		),
	)

	mux.Handle(
		"POST "+base+"/{roomTypeID}/set-inactive",
		r.manage(
			http.HandlerFunc(
				r.handler.SetRoomTypeInactive,
			),
		),
	)

	// Public visibility.
	mux.Handle(
		"POST "+base+"/{roomTypeID}/publish",
		r.manage(
			http.HandlerFunc(
				r.handler.PublishRoomType,
			),
		),
	)

	mux.Handle(
		"POST "+base+"/{roomTypeID}/unpublish",
		r.manage(
			http.HandlerFunc(
				r.handler.UnpublishRoomType,
			),
		),
	)

	// Administrative lifecycle.
	mux.Handle(
		"POST "+base+"/{roomTypeID}/deactivate",
		r.manage(
			http.HandlerFunc(
				r.handler.DeactivateRoomType,
			),
		),
	)

	mux.Handle(
		"POST "+base+"/{roomTypeID}/reactivate",
		r.manage(
			http.HandlerFunc(
				r.handler.ReactivateRoomType,
			),
		),
	)

	mux.Handle(
		"DELETE "+base+"/{roomTypeID}",
		r.manage(
			http.HandlerFunc(
				r.handler.DeleteRoomType,
			),
		),
	)
}

// -------------------------------------------------------------------------
// Room Amenity Vocabulary
// -------------------------------------------------------------------------

func (r *Routes) registerAmenityRoutes(
	mux *http.ServeMux,
) {
	base :=
		roomsPropertyRoutePrefix +
			"/{propertyID}/room-amenities"

	mux.Handle(
		"GET "+base,
		r.read(
			http.HandlerFunc(
				r.handler.ListAmenities,
			),
		),
	)

	mux.Handle(
		"POST "+base,
		r.manage(
			http.HandlerFunc(
				r.handler.CreateAmenity,
			),
		),
	)

	mux.Handle(
		"PUT "+base+"/{amenityID}",
		r.manage(
			http.HandlerFunc(
				r.handler.UpdateAmenity,
			),
		),
	)

	mux.Handle(
		"DELETE "+base+"/{amenityID}",
		r.manage(
			http.HandlerFunc(
				r.handler.DeleteAmenity,
			),
		),
	)
}

// -------------------------------------------------------------------------
// Room-Type Amenity Assignments
// -------------------------------------------------------------------------

func (r *Routes) registerRoomTypeAmenityRoutes(
	mux *http.ServeMux,
) {
	base :=
		roomsPropertyRoutePrefix +
			"/{propertyID}/room-types/{roomTypeID}/amenities"

	// Reading assignments requires only room.read.
	mux.Handle(
		"GET "+base,
		r.read(
			http.HandlerFunc(
				r.handler.ListRoomTypeAmenities,
			),
		),
	)

	// Assignment changes are configuration management operations.
	mux.Handle(
		"POST "+base+"/{amenityID}",
		r.manage(
			http.HandlerFunc(
				r.handler.AssignAmenity,
			),
		),
	)

	mux.Handle(
		"DELETE "+base+"/{amenityID}",
		r.manage(
			http.HandlerFunc(
				r.handler.UnassignAmenity,
			),
		),
	)
}

// -------------------------------------------------------------------------
// Physical Rooms
// -------------------------------------------------------------------------

func (r *Routes) registerPhysicalRoomRoutes(
	mux *http.ServeMux,
) {
	base :=
		roomsPropertyRoutePrefix +
			"/{propertyID}/rooms"

	// Staff room directory.
	mux.Handle(
		"GET "+base,
		r.read(
			http.HandlerFunc(
				r.handler.ListRooms,
			),
		),
	)

	mux.Handle(
		"GET "+base+"/{roomID}",
		r.read(
			http.HandlerFunc(
				r.handler.GetRoom,
			),
		),
	)

	// Physical-room configuration.
	mux.Handle(
		"POST "+base,
		r.manage(
			http.HandlerFunc(
				r.handler.CreateRoom,
			),
		),
	)

	mux.Handle(
		"PUT "+base+"/{roomID}",
		r.manage(
			http.HandlerFunc(
				r.handler.UpdateRoom,
			),
		),
	)

	// Lifecycle operations are configuration/administrative actions rather
	// than normal housekeeping status changes.
	mux.Handle(
		"POST "+base+"/{roomID}/activate",
		r.manage(
			http.HandlerFunc(
				r.handler.ActivateRoom,
			),
		),
	)

	mux.Handle(
		"POST "+base+"/{roomID}/set-inactive",
		r.manage(
			http.HandlerFunc(
				r.handler.SetRoomInactive,
			),
		),
	)

	mux.Handle(
		"POST "+base+"/{roomID}/deactivate",
		r.manage(
			http.HandlerFunc(
				r.handler.DeactivateRoom,
			),
		),
	)

	mux.Handle(
		"POST "+base+"/{roomID}/reactivate",
		r.manage(
			http.HandlerFunc(
				r.handler.ReactivateRoom,
			),
		),
	)

	mux.Handle(
		"DELETE "+base+"/{roomID}",
		r.manage(
			http.HandlerFunc(
				r.handler.DeleteRoom,
			),
		),
	)

	// Operational status intentionally has its own middleware chain.
	mux.Handle(
		"POST "+base+"/{roomID}/status",
		r.operationalStatus(
			http.HandlerFunc(
				r.handler.ChangeOperationalStatus,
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

func (r *Routes) operationalStatus(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.operationalStatusMiddleware...,
	).Then(handler)
}

func cloneRoomsMiddleware(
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
