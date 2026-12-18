package reporting

import (
	"errors"
	"net/http"

	"github.com/samorca/gcirh/internal/platform/httpserver"
)

const reportingPropertyRoutePrefix = "/api/v1/properties"

// Routes registers property-scoped reporting endpoints.
//
// Reporting is read-only. This registrar intentionally exposes no POST, PUT,
// PATCH, or DELETE operations.
type Routes struct {
	handler *Handler

	readMiddleware []httpserver.Middleware

	dashboardMiddleware []httpserver.Middleware

	financialMiddleware []httpserver.Middleware
}

// RoutesConfig contains reporting route dependencies and middleware.
type RoutesConfig struct {
	Handler *Handler

	// ReadMiddleware protects general operational reporting.
	//
	// Intended permission:
	//
	//	reporting.read
	//
	// The chain should also establish the caller's property/tenant access.
	ReadMiddleware []httpserver.Middleware

	// DashboardMiddleware permits an operational dashboard without granting
	// access to broader management reports.
	DashboardMiddleware []httpserver.Middleware

	// FinancialMiddleware protects reports containing financial information.
	//
	// Intended permission:
	//
	//	reporting.financial.read
	//
	// This is kept separate because access to operational statistics should
	// not automatically imply access to financial reporting.
	FinancialMiddleware []httpserver.Middleware
}

// NewRoutes creates the reporting route registrar.
func NewRoutes(
	cfg RoutesConfig,
) (*Routes, error) {
	if cfg.Handler == nil {
		return nil, errors.New(
			"reporting handler must not be nil",
		)
	}

	return &Routes{
		handler: cfg.Handler,

		readMiddleware: cloneReportingMiddleware(
			cfg.ReadMiddleware,
		),

		dashboardMiddleware: cloneReportingMiddleware(
			cfg.DashboardMiddleware,
		),

		financialMiddleware: cloneReportingMiddleware(
			cfg.FinancialMiddleware,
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

	r.registerOverviewRoutes(mux)
	r.registerOperationalRoutes(mux)
	r.registerFinancialRoutes(mux)
	r.registerTrendRoutes(mux)
}

// ========================================================================
// Overview
// ========================================================================

func (r *Routes) registerOverviewRoutes(
	mux *http.ServeMux,
) {
	base :=
		reportingPropertyRoutePrefix +
			"/{propertyID}/reports"

	// ---------------------------------------------------------------------
	// Dashboard
	// ---------------------------------------------------------------------
	//
	// The dashboard projection contains operational metrics only and
	// therefore uses the normal reporting read boundary.

	mux.Handle(
		"GET "+
			base+
			"/dashboard",
		r.dashboard(
			http.HandlerFunc(
				r.handler.DashboardSummary,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Complete property report
	// ---------------------------------------------------------------------
	//
	// PropertySummary includes both operational and financial information,
	// so both authorization boundaries are applied.

	mux.Handle(
		"GET "+
			base+
			"/summary",
		r.financial(
			r.read(
				http.HandlerFunc(
					r.handler.PropertySummary,
				),
			),
		),
	)
}

// ========================================================================
// Operational Reporting
// ========================================================================

func (r *Routes) registerOperationalRoutes(
	mux *http.ServeMux,
) {
	base :=
		reportingPropertyRoutePrefix +
			"/{propertyID}/reports"

	// ---------------------------------------------------------------------
	// Combined operational report
	// ---------------------------------------------------------------------

	mux.Handle(
		"GET "+
			base+
			"/operational",
		r.read(
			http.HandlerFunc(
				r.handler.OperationalReport,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Reservations
	// ---------------------------------------------------------------------

	mux.Handle(
		"GET "+
			base+
			"/reservations",
		r.read(
			http.HandlerFunc(
				r.handler.ReservationSummary,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Stays
	// ---------------------------------------------------------------------

	mux.Handle(
		"GET "+
			base+
			"/stays",
		r.read(
			http.HandlerFunc(
				r.handler.StaySummary,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Occupancy
	// ---------------------------------------------------------------------

	mux.Handle(
		"GET "+
			base+
			"/occupancy",
		r.read(
			http.HandlerFunc(
				r.handler.OccupancySummary,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Rooms
	// ---------------------------------------------------------------------

	mux.Handle(
		"GET "+
			base+
			"/rooms",
		r.read(
			http.HandlerFunc(
				r.handler.RoomStatusSummary,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Housekeeping
	// ---------------------------------------------------------------------

	mux.Handle(
		"GET "+
			base+
			"/housekeeping",
		r.read(
			http.HandlerFunc(
				r.handler.HousekeepingSummary,
			),
		),
	)

	// ---------------------------------------------------------------------
	// Maintenance
	// ---------------------------------------------------------------------

	mux.Handle(
		"GET "+
			base+
			"/maintenance",
		r.read(
			http.HandlerFunc(
				r.handler.MaintenanceSummary,
			),
		),
	)
}

// ========================================================================
// Financial Reporting
// ========================================================================

func (r *Routes) registerFinancialRoutes(
	mux *http.ServeMux,
) {
	base :=
		reportingPropertyRoutePrefix +
			"/{propertyID}/reports"

	mux.Handle(
		"GET "+
			base+
			"/financial",
		r.financial(
			r.read(
				http.HandlerFunc(
					r.handler.FinancialReport,
				),
			),
		),
	)
}

// ========================================================================
// Trends
// ========================================================================

func (r *Routes) registerTrendRoutes(
	mux *http.ServeMux,
) {
	base :=
		reportingPropertyRoutePrefix +
			"/{propertyID}/reports"

	// TrendReport currently contains occupancy, reservation, and revenue
	// information. Revenue makes this a financial report, so both middleware
	// boundaries are required.
	mux.Handle(
		"GET "+
			base+
			"/trends",
		r.financial(
			r.read(
				http.HandlerFunc(
					r.handler.TrendReport,
				),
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

func (r *Routes) dashboard(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.dashboardMiddleware...,
	).Then(handler)
}

func (r *Routes) financial(
	handler http.Handler,
) http.Handler {
	return httpserver.NewChain(
		r.financialMiddleware...,
	).Then(handler)
}

func cloneReportingMiddleware(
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
