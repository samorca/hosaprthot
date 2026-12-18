package reporting

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/auth"
	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/httpserver"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/logging"
)

// Handler exposes the reporting domain over HTTP.
//
// Reporting is read-only. This type intentionally contains no create, update,
// or delete handlers.
type Handler struct {
	service     *Service
	logger      *slog.Logger
	permissions auth.PropertyPermissionChecker
}

// HandlerConfig contains Handler dependencies.
type HandlerConfig struct {
	Service     *Service
	Logger      *slog.Logger
	Permissions auth.PropertyPermissionChecker
}

// NewHandler creates the reporting HTTP handler.
func NewHandler(
	cfg HandlerConfig,
) (*Handler, error) {
	if cfg.Service == nil {
		return nil, errors.New(
			"reporting service must not be nil",
		)
	}
	if cfg.Permissions == nil {
		return nil, errors.New("reporting property permission checker must not be nil")
	}

	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}

	return &Handler{
		service:     cfg.Service,
		permissions: cfg.Permissions,

		logger: logging.Component(
			logger,
			"reporting_handler",
		),
	}, nil
}

// ========================================================================
// Complete Property Report
// ========================================================================

// PropertySummary returns the complete operational and financial report for
// one property and period.
func (h *Handler) PropertySummary(
	w http.ResponseWriter,
	r *http.Request,
) {
	scope, ok := reportingScopeFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	report, err := h.service.PropertySummary(
		r.Context(),
		scope,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeReport(w, r, report)
}

// ========================================================================
// Dashboard
// ========================================================================

// DashboardSummary returns a smaller operational projection intended for
// interactive dashboards.
func (h *Handler) DashboardSummary(
	w http.ResponseWriter,
	r *http.Request,
) {
	scope, ok := reportingScopeFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	principal, err := auth.RequirePrincipal(r)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	access, err := resolveDashboardAccess(r.Context(), h.permissions, principal.UserID, scope.PropertyID)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "dashboard permission check failed", logging.Error(err))
		httpserver.WriteError(w, r, apperrors.Internal(err).WithOperation("reporting.dashboard.permissions"))
		return
	}

	report, err := h.service.DashboardSummary(
		r.Context(),
		scope,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeReport(w, r, projectDashboard(report, access))
}

// ========================================================================
// Operational Report
// ========================================================================

func (h *Handler) OperationalReport(
	w http.ResponseWriter,
	r *http.Request,
) {
	scope, ok := reportingScopeFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	report, err := h.service.OperationalReport(
		r.Context(),
		scope,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeReport(w, r, report)
}

// ========================================================================
// Financial Report
// ========================================================================

func (h *Handler) FinancialReport(
	w http.ResponseWriter,
	r *http.Request,
) {
	scope, ok := reportingScopeFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	report, err := h.service.FinancialReport(
		r.Context(),
		scope,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeReport(w, r, report)
}

// ========================================================================
// Trends
// ========================================================================

func (h *Handler) TrendReport(
	w http.ResponseWriter,
	r *http.Request,
) {
	scope, ok := reportingScopeFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	report, err := h.service.TrendReport(
		r.Context(),
		scope,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeReport(w, r, report)
}

// ========================================================================
// Reservation Summary
// ========================================================================

func (h *Handler) ReservationSummary(
	w http.ResponseWriter,
	r *http.Request,
) {
	scope, ok := reportingScopeFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	summary, err :=
		h.service.ReservationSummary(
			r.Context(),
			scope,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeReport(w, r, summary)
}

// ========================================================================
// Stay Summary
// ========================================================================

func (h *Handler) StaySummary(
	w http.ResponseWriter,
	r *http.Request,
) {
	scope, ok := reportingScopeFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	summary, err := h.service.StaySummary(
		r.Context(),
		scope,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeReport(w, r, summary)
}

// ========================================================================
// Occupancy Summary
// ========================================================================

func (h *Handler) OccupancySummary(
	w http.ResponseWriter,
	r *http.Request,
) {
	scope, ok := reportingScopeFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	summary, err :=
		h.service.OccupancySummary(
			r.Context(),
			scope,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeReport(w, r, summary)
}

// ========================================================================
// Room Status Summary
// ========================================================================

func (h *Handler) RoomStatusSummary(
	w http.ResponseWriter,
	r *http.Request,
) {
	scope, ok := reportingScopeFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	summary, err :=
		h.service.RoomStatusSummary(
			r.Context(),
			scope,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeReport(w, r, summary)
}

// ========================================================================
// Housekeeping Summary
// ========================================================================

func (h *Handler) HousekeepingSummary(
	w http.ResponseWriter,
	r *http.Request,
) {
	scope, ok := reportingScopeFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	summary, err :=
		h.service.HousekeepingSummary(
			r.Context(),
			scope,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeReport(w, r, summary)
}

// ========================================================================
// Maintenance Summary
// ========================================================================

func (h *Handler) MaintenanceSummary(
	w http.ResponseWriter,
	r *http.Request,
) {
	scope, ok := reportingScopeFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	summary, err :=
		h.service.MaintenanceSummary(
			r.Context(),
			scope,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeReport(w, r, summary)
}

// ========================================================================
// Scope Parsing
// ========================================================================

func reportingScopeFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (Scope, bool) {
	propertyID, ok := reportingPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return Scope{}, false
	}

	period, err := parseReportingPeriod(r)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return Scope{}, false
	}

	scope := NormalizeScope(
		Scope{
			PropertyID: propertyID,

			Period: period,
		},
	)

	if err := ValidateScope(scope); err != nil {
		httpserver.WriteError(w, r, err)
		return Scope{}, false
	}

	return scope, true
}

// ========================================================================
// Period Parsing
// ========================================================================

// parseReportingPeriod requires explicit from/to query parameters.
//
// Example:
//
//	?from=2026-12-01T00:00:00Z&to=2026-12-31T23:59:59Z
//
// The handler deliberately does not infer "today", "this month", or another
// period. Consumers must state the reporting window they want.
func parseReportingPeriod(
	r *http.Request,
) (Period, error) {
	query := r.URL.Query()

	fromRaw := strings.TrimSpace(
		query.Get("from"),
	)

	toRaw := strings.TrimSpace(
		query.Get("to"),
	)

	if fromRaw == "" ||
		toRaw == "" {
		return Period{},
			apperrors.InvalidArgument(
				"reporting period is required",
			).WithDetails(
				map[string]any{
					"from": "must contain an RFC3339 timestamp",

					"to": "must contain an RFC3339 timestamp",
				},
			)
	}

	from, err := parseReportingTime(
		fromRaw,
		"from",
	)
	if err != nil {
		return Period{}, err
	}

	to, err := parseReportingTime(
		toRaw,
		"to",
	)
	if err != nil {
		return Period{}, err
	}

	period := Period{
		From: from,
		To:   to,
	}.Normalize()

	if err := ValidatePeriod(
		period,
	); err != nil {
		return Period{}, err
	}

	return period, nil
}

func parseReportingTime(
	value string,
	field string,
) (time.Time, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return time.Time{},
			apperrors.InvalidArgument(
				field + " is required",
			)
	}

	parsed, err := time.Parse(
		time.RFC3339,
		value,
	)
	if err != nil {
		return time.Time{},
			apperrors.InvalidArgument(
				field + " is invalid",
			).WithDetails(
				map[string]any{
					field: "must use RFC3339 format",
				},
			)
	}

	return parsed.UTC(), nil
}

// ========================================================================
// Identifier Parsing
// ========================================================================

func reportingPathID(
	w http.ResponseWriter,
	r *http.Request,
	pathName string,
	resource string,
) (identifiers.ID, bool) {
	id, err := parseReportingID(
		r.PathValue(pathName),
		pathName,
		resource,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return "", false
	}

	return id, true
}

func parseReportingID(
	value string,
	field string,
	resource string,
) (identifiers.ID, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return "",
			apperrors.InvalidArgument(
				resource + " id is required",
			).WithDetails(
				map[string]any{
					field: "is required",
				},
			)
	}

	id, err := identifiers.Parse(value)
	if err != nil {
		return "",
			apperrors.InvalidArgument(
				resource + " id is invalid",
			).WithDetails(
				map[string]any{
					field: "must be a valid identifier",
				},
			)
	}

	return id, nil
}

// ========================================================================
// Response Helpers
// ========================================================================

// Reports may contain operational and financial information, so user-facing
// responses are deliberately marked non-cacheable by shared/public caches.
func setReportingResponseHeaders(
	w http.ResponseWriter,
) {
	w.Header().Set(
		"Cache-Control",
		"private, no-store",
	)
}

func (h *Handler) writeReport(
	w http.ResponseWriter,
	r *http.Request,
	report any,
) {
	setReportingResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		report,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

func (h *Handler) writeResponseFailure(
	r *http.Request,
	err error,
) {
	h.logger.ErrorContext(
		r.Context(),
		"failed to encode reporting response",

		slog.String(
			logging.FieldRequestID,
			httpserver.RequestIDFromRequest(r),
		),

		slog.String(
			logging.FieldMethod,
			r.Method,
		),

		slog.String(
			logging.FieldPath,
			r.URL.Path,
		),

		logging.Error(err),
	)
}
