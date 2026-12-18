package payments

import (
	"errors"
	"net/http"

	"github.com/samorca/gcirh/internal/platform/httpserver"
)

const paymentsPropertyRoutePrefix = "/api/v1/properties"

// Routes registers payments-domain HTTP endpoints.
//
// Authorization policy is supplied by the application composition layer.
// This package only defines the separation between payment capabilities.
type Routes struct {
	handler *Handler

	readMiddleware []httpserver.Middleware

	manageMiddleware []httpserver.Middleware

	lifecycleMiddleware []httpserver.Middleware

	providerMiddleware []httpserver.Middleware

	allocationMiddleware []httpserver.Middleware

	refundMiddleware []httpserver.Middleware
}

// RoutesConfig contains payment route dependencies and middleware.
type RoutesConfig struct {
	Handler *Handler

	// ReadMiddleware protects payment, allocation, and refund reads.
	//
	// Intended permission:
	//
	//	payments.read
	ReadMiddleware []httpserver.Middleware

	// ManageMiddleware protects payment creation and ordinary metadata
	// changes.
	//
	// Intended permission:
	//
	//	payments.manage
	ManageMiddleware []httpserver.Middleware

	// LifecycleMiddleware protects explicit local lifecycle transitions.
	//
	// These endpoints are normally reserved for trusted internal workflows
	// rather than ordinary client applications.
	LifecycleMiddleware []httpserver.Middleware

	// ProviderMiddleware protects operations that trigger communication with
	// configured external payment providers or reconcile provider state.
	ProviderMiddleware []httpserver.Middleware

	// AllocationMiddleware protects allocation of successful payments to
	// invoices.
	//
	// Intended permission:
	//
	//	payments.allocate
	AllocationMiddleware []httpserver.Middleware

	// RefundMiddleware protects refund creation, provider processing, and
	// refund lifecycle operations.
	//
	// Intended permission:
	//
	//	payments.refund
	RefundMiddleware []httpserver.Middleware
}

// NewRoutes creates the payments route registrar.
func NewRoutes(
	cfg RoutesConfig,
) (*Routes, error) {
	if cfg.Handler == nil {
		return nil, errors.New(
			"payments handler must not be nil",
		)
	}

	return &Routes{
		handler: cfg.Handler,

		readMiddleware: clonePaymentsMiddleware(
			cfg.ReadMiddleware,
		),

		manageMiddleware: clonePaymentsMiddleware(
			cfg.ManageMiddleware,
		),

		lifecycleMiddleware: clonePaymentsMiddleware(
			cfg.LifecycleMiddleware,
		),

		providerMiddleware: clonePaymentsMiddleware(
			cfg.ProviderMiddleware,
		),

		allocationMiddleware: clonePaymentsMiddleware(
			cfg.AllocationMiddleware,
		),

		refundMiddleware: clonePaymentsMiddleware(
			cfg.RefundMiddleware,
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

	r.registerPaymentRoutes(mux)
	r.registerAllocationRoutes(mux)
	r.registerRefundRoutes(mux)
	mux.Handle(
		"POST /api/v1/webhooks/paystack",
		http.HandlerFunc(r.handler.ProcessPaystackWebhook),
	)
	mux.Handle(
		"POST "+paymentsPropertyRoutePrefix+"/{propertyID}/reservations/{reservationID}/payment-link",
		r.provider(
			http.HandlerFunc(r.handler.CreateReservationPaymentLink),
		),
	)
}

// -------------------------------------------------------------------------
// Payments
// -------------------------------------------------------------------------

func (r *Routes) registerPaymentRoutes(
	mux *http.ServeMux,
) {
	base :=
		paymentsPropertyRoutePrefix +
			"/{propertyID}/payments"

	// ---------------------------------------------------------------------
	// Reads
	// ---------------------------------------------------------------------

	mux.Handle(
		"GET "+base,
		r.read(
			http.HandlerFunc(
				r.handler.ListPayments,
			),
		),
	)

	mux.Handle(
		"GET "+base+"/{paymentID}",
		r.read(
			http.HandlerFunc(
				r.handler.GetPayment,
			),
		),
	)

	// Aggregate payment, allocations, and refunds.
	mux.Handle(
		"GET "+
			base+
			"/{paymentID}/view",
		r.read(
			http.HandlerFunc(
				r.handler.GetPaymentView,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Creation / metadata
	// ---------------------------------------------------------------------

	mux.Handle(
		"POST "+base,
		r.manage(
			http.HandlerFunc(
				r.handler.CreatePayment,
			),
		),
	)

	mux.Handle(
		"PUT "+base+"/{paymentID}",
		r.manage(
			http.HandlerFunc(
				r.handler.UpdatePayment,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Explicit local lifecycle
	// ---------------------------------------------------------------------
	//
	// These are intentionally separate from provider-powered operations.
	// They support trusted internal workflows, manual payment mechanisms,
	// webhook adapters, and integration/testing paths.

	mux.Handle(
		"POST "+
			base+
			"/{paymentID}/start",
		r.lifecycle(
			http.HandlerFunc(
				r.handler.StartPayment,
			),
		),
	)

	mux.Handle(
		"POST "+
			base+
			"/{paymentID}/succeed",
		r.lifecycle(
			http.HandlerFunc(
				r.handler.SucceedPayment,
			),
		),
	)

	mux.Handle(
		"POST "+
			base+
			"/{paymentID}/fail",
		r.lifecycle(
			http.HandlerFunc(
				r.handler.FailPayment,
			),
		),
	)

	mux.Handle(
		"POST "+
			base+
			"/{paymentID}/cancel",
		r.lifecycle(
			http.HandlerFunc(
				r.handler.CancelPayment,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Provider operations
	// ---------------------------------------------------------------------

	// Initiates payment processing through the configured provider.
	mux.Handle(
		"POST "+
			base+
			"/{paymentID}/process",
		r.provider(
			http.HandlerFunc(
				r.handler.ProcessWithProvider,
			),
		),
	)

	// Pulls the authoritative current payment state from the provider and
	// reconciles the local payment lifecycle.
	mux.Handle(
		"POST "+
			base+
			"/{paymentID}/reconcile",
		r.provider(
			http.HandlerFunc(
				r.handler.ReconcilePayment,
			),
		),
	)
}

// -------------------------------------------------------------------------
// Payment Allocations
// -------------------------------------------------------------------------

func (r *Routes) registerAllocationRoutes(
	mux *http.ServeMux,
) {
	base :=
		paymentsPropertyRoutePrefix +
			"/{propertyID}/payments/{paymentID}/allocations"

	// ---------------------------------------------------------------------
	// Reads
	// ---------------------------------------------------------------------

	mux.Handle(
		"GET "+base,
		r.read(
			http.HandlerFunc(
				r.handler.ListAllocations,
			),
		),
	)

	mux.Handle(
		"GET "+base+"/{allocationID}",
		r.read(
			http.HandlerFunc(
				r.handler.GetAllocation,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Creation
	// ---------------------------------------------------------------------
	//
	// Allocation creation validates:
	//
	//   payment SUCCEEDED
	//   payment/invoice currencies agree
	//   payment has sufficient value remaining
	//   invoice has sufficient outstanding balance
	//
	// before committing the allocation.

	mux.Handle(
		"POST "+base,
		r.allocation(
			http.HandlerFunc(
				r.handler.CreateAllocation,
			),
		),
	)
}

// -------------------------------------------------------------------------
// Refunds
// -------------------------------------------------------------------------

func (r *Routes) registerRefundRoutes(
	mux *http.ServeMux,
) {
	base :=
		paymentsPropertyRoutePrefix +
			"/{propertyID}/payments/{paymentID}/refunds"

	// ---------------------------------------------------------------------
	// Reads
	// ---------------------------------------------------------------------

	mux.Handle(
		"GET "+base,
		r.read(
			http.HandlerFunc(
				r.handler.ListRefunds,
			),
		),
	)

	mux.Handle(
		"GET "+base+"/{refundID}",
		r.read(
			http.HandlerFunc(
				r.handler.GetRefund,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Creation
	// ---------------------------------------------------------------------

	mux.Handle(
		"POST "+base,
		r.refund(
			http.HandlerFunc(
				r.handler.CreateRefund,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Explicit local lifecycle
	// ---------------------------------------------------------------------

	mux.Handle(
		"POST "+
			base+
			"/{refundID}/start",
		r.lifecycle(
			http.HandlerFunc(
				r.handler.StartRefund,
			),
		),
	)

	mux.Handle(
		"POST "+
			base+
			"/{refundID}/succeed",
		r.lifecycle(
			http.HandlerFunc(
				r.handler.SucceedRefund,
			),
		),
	)

	mux.Handle(
		"POST "+
			base+
			"/{refundID}/fail",
		r.lifecycle(
			http.HandlerFunc(
				r.handler.FailRefund,
			),
		),
	)

	mux.Handle(
		"POST "+
			base+
			"/{refundID}/cancel",
		r.lifecycle(
			http.HandlerFunc(
				r.handler.CancelRefund,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Provider operations
	// ---------------------------------------------------------------------

	// Initiates the refund with the payment provider.
	mux.Handle(
		"POST "+
			base+
			"/{refundID}/process",
		r.provider(
			r.refund(
				http.HandlerFunc(
					r.handler.ProcessRefundWithProvider,
				),
			),
		),
	)

	// Retrieves the current provider refund state and reconciles the local
	// refund lifecycle.
	mux.Handle(
		"POST "+
			base+
			"/{refundID}/reconcile",
		r.provider(
			r.refund(
				http.HandlerFunc(
					r.handler.ReconcileRefund,
				),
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

func (r *Routes) lifecycle(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.lifecycleMiddleware...,
	).Then(handler)
}

func (r *Routes) provider(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.providerMiddleware...,
	).Then(handler)
}

func (r *Routes) allocation(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.allocationMiddleware...,
	).Then(handler)
}

func (r *Routes) refund(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.refundMiddleware...,
	).Then(handler)
}

func clonePaymentsMiddleware(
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
