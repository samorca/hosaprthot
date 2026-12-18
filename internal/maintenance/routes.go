package maintenance

import (
	"errors"
	"net/http"

	"github.com/samorca/gcirh/internal/platform/httpserver"
)

const (
	maintenancePropertyRoutePrefix = "/api/v1/properties"
)

// Routes registers maintenance-domain HTTP endpoints.
//
// Authentication and authorization are supplied by the application
// composition layer rather than being hard-coded into this package.
type Routes struct {
	handler *Handler

	readMiddleware []httpserver.Middleware

	stateManageMiddleware []httpserver.Middleware

	workOrderManageMiddleware []httpserver.Middleware

	readinessMiddleware []httpserver.Middleware
}

// RoutesConfig contains dependencies and middleware required by maintenance
// routes.
type RoutesConfig struct {
	Handler *Handler

	// ReadMiddleware protects maintenance directory and detail reads.
	//
	// Intended permission:
	//
	//	maintenance.read
	ReadMiddleware []httpserver.Middleware

	// StateManageMiddleware protects current room-maintenance state changes.
	//
	// Intended permission:
	//
	//	maintenance.manage
	StateManageMiddleware []httpserver.Middleware

	// WorkOrderManageMiddleware protects work-order creation, modification,
	// lifecycle operations, and deletion.
	//
	// Intended permission:
	//
	//	maintenance.manage
	WorkOrderManageMiddleware []httpserver.Middleware

	// ReadinessMiddleware protects the narrow room-readiness projection.
	//
	// This is kept separate because internal operational consumers may need
	// maintenance availability without receiving maintenance descriptions,
	// assignments, or work-order history.
	ReadinessMiddleware []httpserver.Middleware
}

// NewRoutes creates the maintenance route registrar.
func NewRoutes(
	cfg RoutesConfig,
) (*Routes, error) {
	if cfg.Handler == nil {
		return nil, errors.New(
			"maintenance handler must not be nil",
		)
	}

	return &Routes{
		handler: cfg.Handler,

		readMiddleware: cloneMaintenanceMiddleware(
			cfg.ReadMiddleware,
		),

		stateManageMiddleware: cloneMaintenanceMiddleware(
			cfg.StateManageMiddleware,
		),

		workOrderManageMiddleware: cloneMaintenanceMiddleware(
			cfg.WorkOrderManageMiddleware,
		),

		readinessMiddleware: cloneMaintenanceMiddleware(
			cfg.ReadinessMiddleware,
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

	r.registerRoomStateRoutes(mux)
	r.registerRoomRelationshipRoutes(mux)
	r.registerWorkOrderRoutes(mux)
}

// -------------------------------------------------------------------------
// Maintenance Room States
// -------------------------------------------------------------------------

func (r *Routes) registerRoomStateRoutes(
	mux *http.ServeMux,
) {
	base :=
		maintenancePropertyRoutePrefix +
			"/{propertyID}/maintenance/rooms"

	// ---------------------------------------------------------------------
	// Reads
	// ---------------------------------------------------------------------

	mux.Handle(
		"GET "+base,
		r.read(
			http.HandlerFunc(
				r.handler.ListRoomStates,
			),
		),
	)

	mux.Handle(
		"GET "+base+"/{stateID}",
		r.read(
			http.HandlerFunc(
				r.handler.GetRoomState,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Creation / metadata
	// ---------------------------------------------------------------------

	mux.Handle(
		"POST "+base,
		r.stateManage(
			http.HandlerFunc(
				r.handler.CreateRoomState,
			),
		),
	)

	mux.Handle(
		"PUT "+base+"/{stateID}",
		r.stateManage(
			http.HandlerFunc(
				r.handler.UpdateRoomState,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Availability lifecycle
	// ---------------------------------------------------------------------

	mux.Handle(
		"POST "+
			base+
			"/{stateID}/block",
		r.stateManage(
			http.HandlerFunc(
				r.handler.BlockRoom,
			),
		),
	)

	mux.Handle(
		"POST "+
			base+
			"/{stateID}/restore",
		r.stateManage(
			http.HandlerFunc(
				r.handler.RestoreRoom,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Administrative deletion
	// ---------------------------------------------------------------------

	mux.Handle(
		"DELETE "+base+"/{stateID}",
		r.stateManage(
			http.HandlerFunc(
				r.handler.DeleteRoomState,
			),
		),
	)
}

// -------------------------------------------------------------------------
// Physical Room -> Maintenance Projection
// -------------------------------------------------------------------------

func (r *Routes) registerRoomRelationshipRoutes(
	mux *http.ServeMux,
) {
	base :=
		maintenancePropertyRoutePrefix +
			"/{propertyID}/rooms/{roomID}/maintenance"

	// Full current maintenance state.
	mux.Handle(
		"GET "+base,
		r.read(
			http.HandlerFunc(
				r.handler.GetRoomStateByRoom,
			),
		),
	)

	// Narrow cross-domain readiness representation.
	mux.Handle(
		"GET "+base+"/readiness",
		r.readiness(
			http.HandlerFunc(
				r.handler.GetReadiness,
			),
		),
	)
}

// -------------------------------------------------------------------------
// Maintenance Work Orders
// -------------------------------------------------------------------------

func (r *Routes) registerWorkOrderRoutes(
	mux *http.ServeMux,
) {
	base :=
		maintenancePropertyRoutePrefix +
			"/{propertyID}/maintenance/work-orders"

	// ---------------------------------------------------------------------
	// Reads
	// ---------------------------------------------------------------------

	mux.Handle(
		"GET "+base,
		r.read(
			http.HandlerFunc(
				r.handler.ListWorkOrders,
			),
		),
	)

	mux.Handle(
		"GET "+base+"/{workOrderID}",
		r.read(
			http.HandlerFunc(
				r.handler.GetWorkOrder,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Creation / metadata
	// ---------------------------------------------------------------------

	mux.Handle(
		"POST "+base,
		r.workOrderManage(
			http.HandlerFunc(
				r.handler.CreateWorkOrder,
			),
		),
	)

	mux.Handle(
		"PUT "+base+"/{workOrderID}",
		r.workOrderManage(
			http.HandlerFunc(
				r.handler.UpdateWorkOrder,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Lifecycle
	// ---------------------------------------------------------------------

	mux.Handle(
		"POST "+
			base+
			"/{workOrderID}/start",
		r.workOrderManage(
			http.HandlerFunc(
				r.handler.StartWorkOrder,
			),
		),
	)

	mux.Handle(
		"POST "+
			base+
			"/{workOrderID}/resolve",
		r.workOrderManage(
			http.HandlerFunc(
				r.handler.ResolveWorkOrder,
			),
		),
	)

	mux.Handle(
		"POST "+
			base+
			"/{workOrderID}/cancel",
		r.workOrderManage(
			http.HandlerFunc(
				r.handler.CancelWorkOrder,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Administrative deletion
	// ---------------------------------------------------------------------

	// The service allows soft deletion only after the work order reaches a
	// terminal lifecycle state.
	mux.Handle(
		"DELETE "+
			base+
			"/{workOrderID}",
		r.workOrderManage(
			http.HandlerFunc(
				r.handler.DeleteWorkOrder,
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

func (r *Routes) stateManage(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.stateManageMiddleware...,
	).Then(handler)
}

func (r *Routes) workOrderManage(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.workOrderManageMiddleware...,
	).Then(handler)
}

func (r *Routes) readiness(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.readinessMiddleware...,
	).Then(handler)
}

func cloneMaintenanceMiddleware(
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
