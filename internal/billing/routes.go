package billing

import (
	"errors"
	"net/http"

	"github.com/samorca/gcirh/internal/platform/httpserver"
)

const billingPropertyRoutePrefix = "/api/v1/properties"

// Routes registers billing-domain HTTP endpoints.
type Routes struct {
	handler *Handler

	readMiddleware []httpserver.Middleware

	invoiceManageMiddleware []httpserver.Middleware
	structureMiddleware     []httpserver.Middleware
	lifecycleMiddleware     []httpserver.Middleware

	paymentAllocationMiddleware []httpserver.Middleware
}

// RoutesConfig contains billing route dependencies and middleware.
type RoutesConfig struct {
	Handler *Handler

	// ReadMiddleware protects invoice, line-item, and adjustment reads.
	//
	// Intended permission:
	//
	//	billing.read
	ReadMiddleware []httpserver.Middleware

	// InvoiceManageMiddleware protects invoice creation, metadata mutation,
	// recalculation, and administrative deletion.
	//
	// Intended permission:
	//
	//	billing.manage
	InvoiceManageMiddleware []httpserver.Middleware

	// StructureMiddleware protects DRAFT invoice structure changes:
	//
	//   - line-item creation/update/deletion
	//   - adjustment creation/deletion
	//
	// Intended permission:
	//
	//	billing.edit
	StructureMiddleware []httpserver.Middleware

	// LifecycleMiddleware protects authoritative invoice issue and void
	// transitions.
	//
	// Intended permission:
	//
	//	billing.lifecycle
	LifecycleMiddleware []httpserver.Middleware

	// PaymentAllocationMiddleware protects the narrow integration through
	// which the payments domain projects a confirmed allocation onto an
	// invoice.
	//
	// This should normally be protected by internal/service authorization,
	// not ordinary staff-facing billing permissions.
	PaymentAllocationMiddleware []httpserver.Middleware
}

// NewRoutes creates the billing route registrar.
func NewRoutes(
	cfg RoutesConfig,
) (*Routes, error) {
	if cfg.Handler == nil {
		return nil, errors.New(
			"billing handler must not be nil",
		)
	}

	return &Routes{
		handler: cfg.Handler,

		readMiddleware: cloneBillingMiddleware(
			cfg.ReadMiddleware,
		),

		invoiceManageMiddleware: cloneBillingMiddleware(
			cfg.InvoiceManageMiddleware,
		),

		structureMiddleware: cloneBillingMiddleware(
			cfg.StructureMiddleware,
		),

		lifecycleMiddleware: cloneBillingMiddleware(
			cfg.LifecycleMiddleware,
		),

		paymentAllocationMiddleware: cloneBillingMiddleware(
			cfg.PaymentAllocationMiddleware,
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

	r.registerInvoiceRoutes(mux)
	r.registerLineItemRoutes(mux)
	r.registerAdjustmentRoutes(mux)
}

// -------------------------------------------------------------------------
// Invoices
// -------------------------------------------------------------------------

func (r *Routes) registerInvoiceRoutes(
	mux *http.ServeMux,
) {
	base :=
		billingPropertyRoutePrefix +
			"/{propertyID}/billing/invoices"

	// ---------------------------------------------------------------------
	// Reads
	// ---------------------------------------------------------------------

	mux.Handle(
		"GET "+base,
		r.read(
			http.HandlerFunc(
				r.handler.ListInvoices,
			),
		),
	)

	mux.Handle(
		"GET "+base+"/{invoiceID}",
		r.read(
			http.HandlerFunc(
				r.handler.GetInvoice,
			),
		),
	)

	// Aggregate invoice plus active lines and adjustments.
	mux.Handle(
		"GET "+
			base+
			"/{invoiceID}/view",
		r.read(
			http.HandlerFunc(
				r.handler.GetInvoiceView,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Creation / metadata
	// ---------------------------------------------------------------------

	mux.Handle(
		"POST "+base,
		r.invoiceManage(
			http.HandlerFunc(
				r.handler.CreateInvoice,
			),
		),
	)

	mux.Handle(
		"PUT "+base+"/{invoiceID}",
		r.invoiceManage(
			http.HandlerFunc(
				r.handler.UpdateInvoice,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Authoritative recalculation
	// ---------------------------------------------------------------------

	mux.Handle(
		"POST "+
			base+
			"/{invoiceID}/recalculate",
		r.invoiceManage(
			http.HandlerFunc(
				r.handler.RecalculateInvoice,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Lifecycle
	// ---------------------------------------------------------------------

	mux.Handle(
		"POST "+
			base+
			"/{invoiceID}/issue",
		r.lifecycle(
			http.HandlerFunc(
				r.handler.IssueInvoice,
			),
		),
	)

	mux.Handle(
		"POST "+
			base+
			"/{invoiceID}/void",
		r.lifecycle(
			http.HandlerFunc(
				r.handler.VoidInvoice,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Payment-domain projection
	// ---------------------------------------------------------------------

	mux.Handle(
		"POST "+
			base+
			"/{invoiceID}/payment-allocations",
		r.paymentAllocation(
			http.HandlerFunc(
				r.handler.AllocatePayment,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Administrative deletion
	// ---------------------------------------------------------------------

	mux.Handle(
		"DELETE "+base+"/{invoiceID}",
		r.invoiceManage(
			http.HandlerFunc(
				r.handler.DeleteInvoice,
			),
		),
	)
}

// -------------------------------------------------------------------------
// Invoice Line Items
// -------------------------------------------------------------------------

func (r *Routes) registerLineItemRoutes(
	mux *http.ServeMux,
) {
	base :=
		billingPropertyRoutePrefix +
			"/{propertyID}/billing/invoices/{invoiceID}/lines"

	// ---------------------------------------------------------------------
	// Reads
	// ---------------------------------------------------------------------

	mux.Handle(
		"GET "+base,
		r.read(
			http.HandlerFunc(
				r.handler.ListLineItems,
			),
		),
	)

	mux.Handle(
		"GET "+base+"/{lineItemID}",
		r.read(
			http.HandlerFunc(
				r.handler.GetLineItem,
			),
		),
	)

	// ---------------------------------------------------------------------
	// DRAFT structure mutation
	// ---------------------------------------------------------------------

	mux.Handle(
		"POST "+base,
		r.structure(
			http.HandlerFunc(
				r.handler.CreateLineItem,
			),
		),
	)

	mux.Handle(
		"PUT "+base+"/{lineItemID}",
		r.structure(
			http.HandlerFunc(
				r.handler.UpdateLineItem,
			),
		),
	)

	mux.Handle(
		"DELETE "+base+"/{lineItemID}",
		r.structure(
			http.HandlerFunc(
				r.handler.DeleteLineItem,
			),
		),
	)
}

// -------------------------------------------------------------------------
// Invoice Adjustments
// -------------------------------------------------------------------------

func (r *Routes) registerAdjustmentRoutes(
	mux *http.ServeMux,
) {
	base :=
		billingPropertyRoutePrefix +
			"/{propertyID}/billing/invoices/{invoiceID}/adjustments"

	// ---------------------------------------------------------------------
	// Reads
	// ---------------------------------------------------------------------

	mux.Handle(
		"GET "+base,
		r.read(
			http.HandlerFunc(
				r.handler.ListAdjustments,
			),
		),
	)

	mux.Handle(
		"GET "+base+"/{adjustmentID}",
		r.read(
			http.HandlerFunc(
				r.handler.GetAdjustment,
			),
		),
	)

	// ---------------------------------------------------------------------
	// DRAFT structure mutation
	// ---------------------------------------------------------------------

	mux.Handle(
		"POST "+base,
		r.structure(
			http.HandlerFunc(
				r.handler.CreateAdjustment,
			),
		),
	)

	// Adjustments are append-oriented. There is deliberately no PUT route.
	// An incorrect DRAFT adjustment should be removed and replaced with a new
	// explicit adjustment record.
	mux.Handle(
		"DELETE "+base+"/{adjustmentID}",
		r.structure(
			http.HandlerFunc(
				r.handler.DeleteAdjustment,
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

func (r *Routes) invoiceManage(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.invoiceManageMiddleware...,
	).Then(handler)
}

func (r *Routes) structure(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.structureMiddleware...,
	).Then(handler)
}

func (r *Routes) lifecycle(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.lifecycleMiddleware...,
	).Then(handler)
}

func (r *Routes) paymentAllocation(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.paymentAllocationMiddleware...,
	).Then(handler)
}

func cloneBillingMiddleware(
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
