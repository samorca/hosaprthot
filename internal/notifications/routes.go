package notifications

import (
	"errors"
	"net/http"

	"github.com/samorca/gcirh/internal/platform/httpserver"
)

const (
	notificationsPropertyRoutePrefix = "/api/v1/properties"

	notificationsSystemRoutePrefix = "/api/v1/notifications"
)

// Routes registers notification-domain HTTP endpoints.
//
// Authorization is supplied by the application composition layer. The route
// registrar deliberately separates property operations, template
// administration, system administration, and worker delivery authority.
type Routes struct {
	handler *Handler

	readMiddleware []httpserver.Middleware

	manageMiddleware []httpserver.Middleware

	templateMiddleware []httpserver.Middleware

	systemTemplateMiddleware []httpserver.Middleware

	workerMiddleware []httpserver.Middleware
}

// RoutesConfig contains notification route dependencies and middleware.
type RoutesConfig struct {
	Handler *Handler

	// ReadMiddleware protects property-scoped notification and template
	// reads.
	//
	// Intended permissions:
	//
	//	notifications.read
	//
	// and the corresponding property/tenant authorization.
	ReadMiddleware []httpserver.Middleware

	// ManageMiddleware protects property notification creation,
	// cancellation, and administrative deletion.
	//
	// Intended permission:
	//
	//	notifications.manage
	ManageMiddleware []httpserver.Middleware

	// TemplateMiddleware protects property-owned template creation and
	// mutation.
	//
	// Intended permission:
	//
	//	notifications.templates.manage
	TemplateMiddleware []httpserver.Middleware

	// SystemTemplateMiddleware protects global/cross-property template
	// administration.
	//
	// This must remain separate from ordinary property template management.
	SystemTemplateMiddleware []httpserver.Middleware

	// WorkerMiddleware protects internal delivery-worker operations:
	//
	//   - acquire queue work
	//   - start delivery
	//   - mark sent
	//   - mark failed
	//   - contact configured email senders
	//
	// This should normally use internal/service authorization.
	WorkerMiddleware []httpserver.Middleware
}

// NewRoutes creates the notification route registrar.
func NewRoutes(
	cfg RoutesConfig,
) (*Routes, error) {
	if cfg.Handler == nil {
		return nil, errors.New(
			"notifications handler must not be nil",
		)
	}

	return &Routes{
		handler: cfg.Handler,

		readMiddleware: cloneNotificationMiddleware(
			cfg.ReadMiddleware,
		),

		manageMiddleware: cloneNotificationMiddleware(
			cfg.ManageMiddleware,
		),

		templateMiddleware: cloneNotificationMiddleware(
			cfg.TemplateMiddleware,
		),

		systemTemplateMiddleware: cloneNotificationMiddleware(
			cfg.SystemTemplateMiddleware,
		),

		workerMiddleware: cloneNotificationMiddleware(
			cfg.WorkerMiddleware,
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

	r.registerPropertyNotificationRoutes(mux)
	r.registerPropertyTemplateRoutes(mux)
	r.registerSystemTemplateRoutes(mux)
	r.registerWorkerRoutes(mux)
}

// ========================================================================
// Property Notifications
// ========================================================================

func (r *Routes) registerPropertyNotificationRoutes(
	mux *http.ServeMux,
) {
	base :=
		notificationsPropertyRoutePrefix +
			"/{propertyID}/notifications"

	// ---------------------------------------------------------------------
	// Reads
	// ---------------------------------------------------------------------

	mux.Handle(
		"GET "+base,
		r.read(
			http.HandlerFunc(
				r.handler.ListNotifications,
			),
		),
	)

	mux.Handle(
		"GET "+
			base+
			"/{notificationID}",
		r.read(
			http.HandlerFunc(
				r.handler.GetNotification,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Creation
	// ---------------------------------------------------------------------

	// Creates a notification from already-rendered content.
	//
	// This route is useful for trusted callers that intentionally own their
	// rendering logic.
	mux.Handle(
		"POST "+base,
		r.manage(
			http.HandlerFunc(
				r.handler.CreateNotification,
			),
		),
	)

	// Renders a stored property/global template exactly once and persists
	// the resulting content.
	mux.Handle(
		"POST "+
			base+
			"/from-template",
		r.manage(
			http.HandlerFunc(
				r.handler.CreateFromTemplate,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Lifecycle
	// ---------------------------------------------------------------------

	mux.Handle(
		"POST "+
			base+
			"/{notificationID}/cancel",
		r.manage(
			http.HandlerFunc(
				r.handler.CancelNotification,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Administrative deletion
	// ---------------------------------------------------------------------

	mux.Handle(
		"DELETE "+
			base+
			"/{notificationID}",
		r.manage(
			http.HandlerFunc(
				r.handler.DeleteNotification,
			),
		),
	)
}

// ========================================================================
// Property Templates
// ========================================================================

func (r *Routes) registerPropertyTemplateRoutes(
	mux *http.ServeMux,
) {
	base :=
		notificationsPropertyRoutePrefix +
			"/{propertyID}/notification-templates"

	// ---------------------------------------------------------------------
	// Reads
	// ---------------------------------------------------------------------

	mux.Handle(
		"GET "+base,
		r.read(
			http.HandlerFunc(
				r.handler.ListPropertyTemplates,
			),
		),
	)

	mux.Handle(
		"GET "+
			base+
			"/{templateID}",
		r.read(
			http.HandlerFunc(
				r.handler.GetPropertyTemplate,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Administration
	// ---------------------------------------------------------------------

	mux.Handle(
		"POST "+base,
		r.templateManage(
			http.HandlerFunc(
				r.handler.CreatePropertyTemplate,
			),
		),
	)

	mux.Handle(
		"PUT "+
			base+
			"/{templateID}",
		r.templateManage(
			http.HandlerFunc(
				r.handler.UpdatePropertyTemplate,
			),
		),
	)

	mux.Handle(
		"DELETE "+
			base+
			"/{templateID}",
		r.templateManage(
			http.HandlerFunc(
				r.handler.DeletePropertyTemplate,
			),
		),
	)
}

// ========================================================================
// System / Global Templates
// ========================================================================

func (r *Routes) registerSystemTemplateRoutes(
	mux *http.ServeMux,
) {
	base :=
		notificationsSystemRoutePrefix +
			"/templates"

	// ---------------------------------------------------------------------
	// Cross-property/system reads
	// ---------------------------------------------------------------------

	mux.Handle(
		"GET "+base,
		r.systemTemplate(
			http.HandlerFunc(
				r.handler.ListTemplates,
			),
		),
	)

	mux.Handle(
		"GET "+
			base+
			"/{templateID}",
		r.systemTemplate(
			http.HandlerFunc(
				r.handler.GetTemplate,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Global creation / administration
	// ---------------------------------------------------------------------

	mux.Handle(
		"POST "+base,
		r.systemTemplate(
			http.HandlerFunc(
				r.handler.CreateGlobalTemplate,
			),
		),
	)

	mux.Handle(
		"PUT "+
			base+
			"/{templateID}",
		r.systemTemplate(
			http.HandlerFunc(
				r.handler.UpdateTemplate,
			),
		),
	)

	mux.Handle(
		"DELETE "+
			base+
			"/{templateID}",
		r.systemTemplate(
			http.HandlerFunc(
				r.handler.DeleteTemplate,
			),
		),
	)
}

// ========================================================================
// Worker / Internal Delivery
// ========================================================================

func (r *Routes) registerWorkerRoutes(
	mux *http.ServeMux,
) {
	base :=
		notificationsSystemRoutePrefix +
			"/delivery"

	// ---------------------------------------------------------------------
	// Queue acquisition
	// ---------------------------------------------------------------------
	//
	// The handler obtains a bounded batch and transitions each selected row
	// to PROCESSING.
	//
	// Provider delivery happens separately after the acquisition transaction
	// commits.

	mux.Handle(
		"POST "+
			base+
			"/acquire",
		r.worker(
			http.HandlerFunc(
				r.handler.AcquireReady,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Explicit lifecycle
	// ---------------------------------------------------------------------

	mux.Handle(
		"POST "+
			base+
			"/{notificationID}/start",
		r.worker(
			http.HandlerFunc(
				r.handler.StartDelivery,
			),
		),
	)

	mux.Handle(
		"POST "+
			base+
			"/{notificationID}/sent",
		r.worker(
			http.HandlerFunc(
				r.handler.MarkSent,
			),
		),
	)

	mux.Handle(
		"POST "+
			base+
			"/{notificationID}/failed",
		r.worker(
			http.HandlerFunc(
				r.handler.MarkFailed,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Provider-powered delivery
	// ---------------------------------------------------------------------
	//
	// ProcessEmail performs:
	//
	//	PENDING/FAILED
	//	    ↓
	//	PROCESSING
	//	    ↓
	//	EmailSender.Send
	//	    ↓
	//	SENT or FAILED
	//
	// StartDelivery commits before the external provider network operation.

	mux.Handle(
		"POST "+
			base+
			"/{notificationID}/process-email",
		r.worker(
			http.HandlerFunc(
				r.handler.ProcessEmail,
			),
		),
	)
}

// ========================================================================
// Middleware
// ========================================================================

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

func (r *Routes) templateManage(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.templateMiddleware...,
	).Then(handler)
}

func (r *Routes) systemTemplate(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.systemTemplateMiddleware...,
	).Then(handler)
}

func (r *Routes) worker(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.workerMiddleware...,
	).Then(handler)
}

func cloneNotificationMiddleware(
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
