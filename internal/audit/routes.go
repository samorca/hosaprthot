package audit

import (
	"errors"
	"net/http"

	"github.com/samorca/gcirh/internal/platform/httpserver"
)

const (
	auditPropertyRoutePrefix = "/api/v1/properties"
	auditSystemRoutePrefix   = "/api/v1/audit"
)

// Routes registers audit-domain HTTP endpoints.
//
// The audit domain is append-only. Consequently, this registrar deliberately
// provides no PUT, PATCH, or DELETE routes for audit events.
type Routes struct {
	handler *Handler

	propertyReadMiddleware []httpserver.Middleware

	systemReadMiddleware []httpserver.Middleware

	recordMiddleware []httpserver.Middleware
}

// RoutesConfig contains audit route dependencies and middleware.
type RoutesConfig struct {
	Handler *Handler

	// PropertyReadMiddleware protects audit history scoped to a single
	// property.
	//
	// Intended permission:
	//
	//	audit.read
	//
	// Property/tenant authorization should also be established by this
	// middleware chain or an outer application chain.
	PropertyReadMiddleware []httpserver.Middleware

	// SystemReadMiddleware protects cross-property/system-level audit
	// investigations.
	//
	// This is intentionally separate from normal property audit access.
	SystemReadMiddleware []httpserver.Middleware

	// RecordMiddleware protects the HTTP audit-ingestion endpoint.
	//
	// This should normally use internal/service-to-service authorization.
	// Business operations executing in the same database should prefer
	// Service.RecordWithQuerier so their mutation and audit event can share a
	// transaction.
	RecordMiddleware []httpserver.Middleware
}

// NewRoutes creates the audit route registrar.
func NewRoutes(
	cfg RoutesConfig,
) (*Routes, error) {
	if cfg.Handler == nil {
		return nil, errors.New(
			"audit handler must not be nil",
		)
	}

	return &Routes{
		handler: cfg.Handler,

		propertyReadMiddleware: cloneAuditMiddleware(
			cfg.PropertyReadMiddleware,
		),

		systemReadMiddleware: cloneAuditMiddleware(
			cfg.SystemReadMiddleware,
		),

		recordMiddleware: cloneAuditMiddleware(
			cfg.RecordMiddleware,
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

	r.registerPropertyRoutes(mux)
	r.registerSystemRoutes(mux)
	r.registerRecordingRoute(mux)
}

// -------------------------------------------------------------------------
// Property-Scoped Audit
// -------------------------------------------------------------------------

func (r *Routes) registerPropertyRoutes(
	mux *http.ServeMux,
) {
	base :=
		auditPropertyRoutePrefix +
			"/{propertyID}/audit"

	// ---------------------------------------------------------------------
	// Property history
	// ---------------------------------------------------------------------

	mux.Handle(
		"GET "+base+"/events",
		r.propertyRead(
			http.HandlerFunc(
				r.handler.ListPropertyEvents,
			),
		),
	)

	mux.Handle(
		"GET "+
			base+
			"/events/{eventID}",
		r.propertyRead(
			http.HandlerFunc(
				r.handler.GetPropertyEvent,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Resource history
	// ---------------------------------------------------------------------
	//
	// Example conceptual route:
	//
	//	/properties/{propertyID}/audit/resources/invoice/{invoiceID}
	//
	// resourceType remains generic so the audit domain does not need a
	// dependency on every business package.

	mux.Handle(
		"GET "+
			base+
			"/resources/{resourceType}/{resourceID}",
		r.propertyRead(
			http.HandlerFunc(
				r.handler.ListResourceHistory,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Actor history
	// ---------------------------------------------------------------------
	//
	// Example conceptual route:
	//
	//	/properties/{propertyID}/audit/actors/USER/{userID}

	mux.Handle(
		"GET "+
			base+
			"/actors/{actorType}/{actorID}",
		r.propertyRead(
			http.HandlerFunc(
				r.handler.ListActorHistory,
			),
		),
	)
}

// -------------------------------------------------------------------------
// System-Level Investigation
// -------------------------------------------------------------------------

func (r *Routes) registerSystemRoutes(
	mux *http.ServeMux,
) {
	base := auditSystemRoutePrefix

	// ---------------------------------------------------------------------
	// Cross-property history
	// ---------------------------------------------------------------------

	mux.Handle(
		"GET "+base+"/events",
		r.systemRead(
			http.HandlerFunc(
				r.handler.ListEvents,
			),
		),
	)

	mux.Handle(
		"GET "+
			base+
			"/events/{eventID}",
		r.systemRead(
			http.HandlerFunc(
				r.handler.GetEvent,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Request tracing
	// ---------------------------------------------------------------------
	//
	// Request traces are intentionally system-level because one operational
	// request may pass through components whose audit records are not all
	// represented by the same property-scoped URL.

	mux.Handle(
		"GET "+
			base+
			"/requests/{requestID}",
		r.systemRead(
			http.HandlerFunc(
				r.handler.ListRequestTrace,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Correlation tracing
	// ---------------------------------------------------------------------

	mux.Handle(
		"GET "+
			base+
			"/correlations/{correlationID}",
		r.systemRead(
			http.HandlerFunc(
				r.handler.ListCorrelationTrace,
			),
		),
	)
}

// -------------------------------------------------------------------------
// Trusted Audit Recording
// -------------------------------------------------------------------------

func (r *Routes) registerRecordingRoute(
	mux *http.ServeMux,
) {
	// Intentionally system-level rather than:
	//
	//	/properties/{propertyID}/audit/events
	//
	// because SYSTEM events may have no property and trusted services may
	// record events for different property scopes.
	mux.Handle(
		"POST "+
			auditSystemRoutePrefix+
			"/events",
		r.record(
			http.HandlerFunc(
				r.handler.RecordEvent,
			),
		),
	)
}

// -------------------------------------------------------------------------
// Middleware
// -------------------------------------------------------------------------

func (r *Routes) propertyRead(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.propertyReadMiddleware...,
	).Then(handler)
}

func (r *Routes) systemRead(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.systemReadMiddleware...,
	).Then(handler)
}

func (r *Routes) record(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.recordMiddleware...,
	).Then(handler)
}

func cloneAuditMiddleware(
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
