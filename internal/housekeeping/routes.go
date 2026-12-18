package housekeeping

import (
	"errors"
	"net/http"

	"github.com/samorca/gcirh/internal/platform/httpserver"
)

const housekeepingPropertyRoutePrefix = "/api/v1/properties"

// Routes registers housekeeping HTTP endpoints.
type Routes struct {
	handler *Handler

	readMiddleware         []httpserver.Middleware
	taskListReadMiddleware []httpserver.Middleware

	stateManageMiddleware []httpserver.Middleware
	taskManageMiddleware  []httpserver.Middleware

	readinessMiddleware []httpserver.Middleware
}

// RoutesConfig contains housekeeping route dependencies and middleware.
type RoutesConfig struct {
	Handler *Handler

	// ReadMiddleware protects normal housekeeping directory reads.
	//
	// Intended permission:
	//
	//	housekeeping.read
	ReadMiddleware []httpserver.Middleware

	// TaskListReadMiddleware protects property-wide task listings.
	//
	// Intended permission:
	//
	//	housekeeping.team.read
	TaskListReadMiddleware []httpserver.Middleware

	// StateManageMiddleware protects mutations to the current housekeeping
	// state of physical rooms.
	//
	// Intended permission:
	//
	//	housekeeping.manage
	StateManageMiddleware []httpserver.Middleware

	// TaskManageMiddleware protects housekeeping task creation, assignment,
	// lifecycle operations, and deletion.
	//
	// Intended permission:
	//
	//	housekeeping.manage
	TaskManageMiddleware []httpserver.Middleware

	// ReadinessMiddleware protects the narrow room-readiness endpoint.
	//
	// This is kept separate because internal operational consumers may require
	// housekeeping readiness without general access to housekeeping notes and
	// task history.
	ReadinessMiddleware []httpserver.Middleware
}

// NewRoutes creates the housekeeping route registrar.
func NewRoutes(
	cfg RoutesConfig,
) (*Routes, error) {
	if cfg.Handler == nil {
		return nil, errors.New(
			"housekeeping handler must not be nil",
		)
	}

	return &Routes{
		handler: cfg.Handler,

		readMiddleware: cloneHousekeepingMiddleware(
			cfg.ReadMiddleware,
		),
		taskListReadMiddleware: cloneHousekeepingMiddleware(
			cfg.TaskListReadMiddleware,
		),

		stateManageMiddleware: cloneHousekeepingMiddleware(
			cfg.StateManageMiddleware,
		),

		taskManageMiddleware: cloneHousekeepingMiddleware(
			cfg.TaskManageMiddleware,
		),

		readinessMiddleware: cloneHousekeepingMiddleware(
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
	r.registerTaskRoutes(mux)
}

// -------------------------------------------------------------------------
// Room States
// -------------------------------------------------------------------------

func (r *Routes) registerRoomStateRoutes(
	mux *http.ServeMux,
) {
	base :=
		housekeepingPropertyRoutePrefix +
			"/{propertyID}/housekeeping/rooms"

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
	// Lifecycle
	// ---------------------------------------------------------------------

	mux.Handle(
		"POST "+
			base+
			"/{stateID}/dirty",
		r.stateManage(
			http.HandlerFunc(
				r.handler.MarkRoomDirty,
			),
		),
	)

	mux.Handle(
		"POST "+
			base+
			"/{stateID}/start-cleaning",
		r.stateManage(
			http.HandlerFunc(
				r.handler.StartRoomCleaning,
			),
		),
	)

	mux.Handle(
		"POST "+
			base+
			"/{stateID}/complete-cleaning",
		r.stateManage(
			http.HandlerFunc(
				r.handler.CompleteRoomCleaning,
			),
		),
	)

	mux.Handle(
		"POST "+
			base+
			"/{stateID}/inspect",
		r.stateManage(
			http.HandlerFunc(
				r.handler.InspectRoom,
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
// Physical Room -> Housekeeping Projection
// -------------------------------------------------------------------------

func (r *Routes) registerRoomRelationshipRoutes(
	mux *http.ServeMux,
) {
	base :=
		housekeepingPropertyRoutePrefix +
			"/{propertyID}/rooms/{roomID}/housekeeping"

	// Full current housekeeping state.
	mux.Handle(
		"GET "+base,
		r.read(
			http.HandlerFunc(
				r.handler.GetRoomStateByRoom,
			),
		),
	)

	// Narrow cross-domain readiness projection.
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
// Tasks
// -------------------------------------------------------------------------

func (r *Routes) registerTaskRoutes(
	mux *http.ServeMux,
) {
	base :=
		housekeepingPropertyRoutePrefix +
			"/{propertyID}/housekeeping/tasks"

	// ---------------------------------------------------------------------
	// Reads
	// ---------------------------------------------------------------------

	mux.Handle(
		"GET "+base,
		r.taskListRead(
			http.HandlerFunc(
				r.handler.ListTasks,
			),
		),
	)

	mux.Handle(
		"GET "+base+"/mine",
		r.read(
			http.HandlerFunc(
				r.handler.ListMyTasks,
			),
		),
	)

	mux.Handle(
		"GET "+base+"/{taskID}",
		r.read(
			http.HandlerFunc(
				r.handler.GetTask,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Creation / metadata
	// ---------------------------------------------------------------------

	mux.Handle(
		"POST "+base,
		r.taskManage(
			http.HandlerFunc(
				r.handler.CreateTask,
			),
		),
	)

	mux.Handle(
		"PUT "+base+"/{taskID}",
		r.taskManage(
			http.HandlerFunc(
				r.handler.UpdateTask,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Lifecycle
	// ---------------------------------------------------------------------

	mux.Handle(
		"POST "+
			base+
			"/{taskID}/start",
		r.taskManage(
			http.HandlerFunc(
				r.handler.StartTask,
			),
		),
	)

	mux.Handle(
		"POST "+
			base+
			"/{taskID}/complete",
		r.taskManage(
			http.HandlerFunc(
				r.handler.CompleteTask,
			),
		),
	)

	mux.Handle(
		"POST "+
			base+
			"/{taskID}/cancel",
		r.taskManage(
			http.HandlerFunc(
				r.handler.CancelTask,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Administrative deletion
	// ---------------------------------------------------------------------

	mux.Handle(
		"DELETE "+base+"/{taskID}",
		r.taskManage(
			http.HandlerFunc(
				r.handler.DeleteTask,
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

func (r *Routes) taskListRead(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.taskListReadMiddleware...,
	).Then(handler)
}

func (r *Routes) stateManage(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.stateManageMiddleware...,
	).Then(handler)
}

func (r *Routes) taskManage(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.taskManageMiddleware...,
	).Then(handler)
}

func (r *Routes) readiness(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.readinessMiddleware...,
	).Then(handler)
}

func cloneHousekeepingMiddleware(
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
