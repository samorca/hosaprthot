package reporting

import (
	"fmt"
	"time"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

const (
	resourceReport = "report"

	operationPropertySummary = "reporting.property_summary"

	operationDashboardSummary = "reporting.dashboard_summary"

	operationOperationalReport = "reporting.operational"

	operationFinancialReport = "reporting.financial"

	operationTrendReport = "reporting.trends"

	operationReservationSummary = "reporting.reservations"

	operationStaySummary = "reporting.stays"

	operationOccupancySummary = "reporting.occupancy"

	operationRoomSummary = "reporting.rooms"

	operationHousekeepingSummary = "reporting.housekeeping"

	operationMaintenanceSummary = "reporting.maintenance"

	operationInvoiceSummary = "reporting.invoices"

	operationPaymentSummary = "reporting.payments"
)

// -------------------------------------------------------------------------
// Scope
// -------------------------------------------------------------------------

// ErrPropertyRequired reports a report request with no property boundary.
func ErrPropertyRequired() *apperrors.AppError {
	return apperrors.ValidationFailed(
		"report scope is invalid",
		map[string]any{
			"property_id": "is required",
		},
	).WithOperation(
		operationPropertySummary,
	).WithResource(
		resourceReport,
	)
}

// ErrInvalidProperty reports an invalid reporting property identifier.
func ErrInvalidProperty(
	propertyID identifiers.ID,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"report scope is invalid",
		map[string]any{
			"property_id": fmt.Sprintf(
				"%q is not a valid reporting property",
				propertyID,
			),
		},
	).WithOperation(
		operationPropertySummary,
	).WithResource(
		resourceReport,
	)
}

// -------------------------------------------------------------------------
// Period
// -------------------------------------------------------------------------

// ErrPeriodRequired reports an incomplete reporting period.
func ErrPeriodRequired() *apperrors.AppError {
	return apperrors.ValidationFailed(
		"reporting period is required",
		map[string]any{
			"from": "is required",

			"to": "is required",
		},
	).WithOperation(
		operationPropertySummary,
	).WithResource(
		resourceReport,
	)
}

// ErrInvalidPeriod reports a reporting range where the start follows the end.
func ErrInvalidPeriod(
	from time.Time,
	to time.Time,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"reporting period is invalid",
		map[string]any{
			"from": from.UTC().Format(
				time.RFC3339,
			),

			"to": to.UTC().Format(
				time.RFC3339,
			),

			"reason": "from must not be after to",
		},
	).WithOperation(
		operationPropertySummary,
	).WithResource(
		resourceReport,
	)
}

// ErrReportPeriodTooLarge reports a range exceeding service policy.
func ErrReportPeriodTooLarge(
	maximum time.Duration,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"reporting period is too large",
		map[string]any{
			"period": fmt.Sprintf(
				"must not exceed %s",
				maximum,
			),
		},
	).WithOperation(
		operationPropertySummary,
	).WithResource(
		resourceReport,
	)
}

// ErrPeriodInFuture may be used by reports whose semantics prohibit future
// periods.
func ErrPeriodInFuture() *apperrors.AppError {
	return apperrors.ValidationFailed(
		"reporting period is invalid",
		map[string]any{
			"to": "must not be in the future",
		},
	).WithOperation(
		operationPropertySummary,
	).WithResource(
		resourceReport,
	)
}

// -------------------------------------------------------------------------
// Currency
// -------------------------------------------------------------------------

// ErrInvalidCurrency reports malformed currency information returned by a
// reporting query.
func ErrInvalidCurrency(
	currency string,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"report contains invalid currency information",
		map[string]any{
			"currency": fmt.Sprintf(
				"%q is not a valid currency code",
				NormalizeCurrency(
					currency,
				),
			),
		},
	).WithOperation(
		operationFinancialReport,
	).WithResource(
		resourceReport,
	)
}

// ErrCurrencyMismatch prevents unrelated monetary aggregates from being
// combined.
func ErrCurrencyMismatch(
	left string,
	right string,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"report monetary values use different currencies",
	).WithOperation(
		operationFinancialReport,
	).WithResource(
		resourceReport,
	).WithDetails(
		map[string]any{
			"left_currency": NormalizeCurrency(left),

			"right_currency": NormalizeCurrency(right),
		},
	)
}

// -------------------------------------------------------------------------
// Aggregate Consistency
// -------------------------------------------------------------------------

// ErrNegativeAggregate reports a count or monetary aggregate that cannot be
// negative according to its reporting semantics.
func ErrNegativeAggregate(
	field string,
	value int64,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"report source data produced an invalid aggregate",
	).WithOperation(
		operationPropertySummary,
	).WithResource(
		resourceReport,
	).WithDetails(
		map[string]any{
			"field": field,

			"value": value,
		},
	)
}

// ErrAggregateExceedsTotal reports a component count larger than its total.
func ErrAggregateExceedsTotal(
	field string,
	value int64,
	totalField string,
	total int64,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"report source data produced inconsistent aggregate counts",
	).WithOperation(
		operationPropertySummary,
	).WithResource(
		resourceReport,
	).WithDetails(
		map[string]any{
			"field": field,

			"value": value,

			"total_field": totalField,

			"total": total,
		},
	)
}

// ErrOccupiedExceedsAvailable reports impossible occupancy aggregates.
func ErrOccupiedExceedsAvailable(
	occupied int64,
	available int64,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"occupied room nights exceed available room nights",
	).WithOperation(
		operationOccupancySummary,
	).WithResource(
		resourceReport,
	).WithDetails(
		map[string]any{
			"occupied_room_nights": occupied,

			"available_room_nights": available,
		},
	)
}

// ErrRefundExceedsCollection reports impossible payment reporting state.
func ErrRefundExceedsCollection(
	currency string,
	grossMinor int64,
	refundedMinor int64,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"reported refunds exceed gross collected amount",
	).WithOperation(
		operationPaymentSummary,
	).WithResource(
		resourceReport,
	).WithDetails(
		map[string]any{
			"currency": NormalizeCurrency(
				currency,
			),

			"gross_collected_minor": grossMinor,

			"refunded_minor": refundedMinor,
		},
	)
}

// ErrInvoiceBalanceInconsistent reports billing aggregates that do not satisfy
// the expected:
//
//	outstanding = invoiced - paid
//
// relationship.
func ErrInvoiceBalanceInconsistent(
	currency string,
	invoicedMinor int64,
	paidMinor int64,
	outstandingMinor int64,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"reported invoice totals are inconsistent",
	).WithOperation(
		operationInvoiceSummary,
	).WithResource(
		resourceReport,
	).WithDetails(
		map[string]any{
			"currency": NormalizeCurrency(
				currency,
			),

			"invoiced_minor": invoicedMinor,

			"paid_minor": paidMinor,

			"outstanding_minor": outstandingMinor,
		},
	)
}

// ErrDuplicateCurrencyAggregate reports more than one aggregate row for a
// currency where the repository contract requires one.
func ErrDuplicateCurrencyAggregate(
	source string,
	currency string,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"report source returned duplicate currency aggregates",
	).WithOperation(
		operationFinancialReport,
	).WithResource(
		resourceReport,
	).WithDetails(
		map[string]any{
			"source": source,

			"currency": NormalizeCurrency(
				currency,
			),
		},
	)
}

// -------------------------------------------------------------------------
// Trend Data
// -------------------------------------------------------------------------

// ErrInvalidTrendDate reports a repository trend point outside the requested
// reporting window or a point with no date.
func ErrInvalidTrendDate(
	field string,
	date time.Time,
) *apperrors.AppError {
	details := map[string]any{
		"field": field,
	}

	if !date.IsZero() {
		details["date"] =
			date.UTC().Format(
				time.RFC3339,
			)
	}

	return apperrors.PreconditionFailed(
		"report source returned invalid trend data",
	).WithOperation(
		operationTrendReport,
	).WithResource(
		resourceReport,
	).WithDetails(
		details,
	)
}

// -------------------------------------------------------------------------
// Persistence / Query Errors
// -------------------------------------------------------------------------

// ErrPersistence wraps an infrastructure failure while constructing a report.
func ErrPersistence(
	operation string,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operation,
	).WithResource(
		resourceReport,
	)
}

func ErrPropertySummaryPersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationPropertySummary,
		err,
	)
}

func ErrDashboardSummaryPersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationDashboardSummary,
		err,
	)
}

func ErrOperationalReportPersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationOperationalReport,
		err,
	)
}

func ErrFinancialReportPersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationFinancialReport,
		err,
	)
}

func ErrTrendReportPersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationTrendReport,
		err,
	)
}

func ErrReservationSummaryPersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationReservationSummary,
		err,
	)
}

func ErrStaySummaryPersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationStaySummary,
		err,
	)
}

func ErrOccupancySummaryPersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationOccupancySummary,
		err,
	)
}

func ErrRoomSummaryPersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationRoomSummary,
		err,
	)
}

func ErrHousekeepingSummaryPersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationHousekeepingSummary,
		err,
	)
}

func ErrMaintenanceSummaryPersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationMaintenanceSummary,
		err,
	)
}

func ErrInvoiceSummaryPersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationInvoiceSummary,
		err,
	)
}

func ErrPaymentSummaryPersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationPaymentSummary,
		err,
	)
}
