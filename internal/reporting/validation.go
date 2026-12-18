package reporting

import (
	"regexp"
	"time"

	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/validation"
)

const (
	// Large enough for historical analysis while still preventing accidental
	// effectively-unbounded dashboard queries.
	defaultMaximumReportPeriod = 5 * 365 * 24 * time.Hour
)

var reportingCurrencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)

// -------------------------------------------------------------------------
// Scope
// -------------------------------------------------------------------------

func ValidateScope(
	scope Scope,
) error {
	var v validation.Validator

	v.Check(
		!scope.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	if err := ValidatePeriod(
		scope.Period,
	); err != nil {
		return err
	}

	return v.Error()
}

// ValidateScopeWithMaximumPeriod validates a scope and applies a configurable
// maximum reporting window.
//
// A zero maximum disables the duration check.
func ValidateScopeWithMaximumPeriod(
	scope Scope,
	maximum time.Duration,
) error {
	if err := ValidateScope(scope); err != nil {
		return err
	}

	if maximum > 0 &&
		scope.Period.Duration() > maximum {
		return ErrReportPeriodTooLarge(maximum)
	}

	return nil
}

// -------------------------------------------------------------------------
// Period
// -------------------------------------------------------------------------

func ValidatePeriod(
	period Period,
) error {
	period = period.Normalize()

	var v validation.Validator

	v.Check(
		!period.From.IsZero(),
		"from",
		"is required",
	)

	v.Check(
		!period.To.IsZero(),
		"to",
		"is required",
	)

	if err := v.Error(); err != nil {
		return err
	}

	if period.From.After(period.To) {
		return ErrInvalidPeriod(
			period.From,
			period.To,
		)
	}

	return nil
}

// ValidateDefaultReportPeriod applies the reporting package's default maximum
// period policy.
func ValidateDefaultReportPeriod(
	period Period,
) error {
	if err := ValidatePeriod(period); err != nil {
		return err
	}

	if period.Duration() >
		defaultMaximumReportPeriod {
		return ErrReportPeriodTooLarge(
			defaultMaximumReportPeriod,
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Currency
// -------------------------------------------------------------------------

func ValidateCurrency(
	currency string,
) error {
	currency = NormalizeCurrency(currency)

	if !reportingCurrencyPattern.MatchString(
		currency,
	) {
		return ErrInvalidCurrency(currency)
	}

	return nil
}

// -------------------------------------------------------------------------
// Reservation Summary
// -------------------------------------------------------------------------

func ValidateReservationSummary(
	summary ReservationSummary,
) error {
	if err := requireNonNegative(
		"reservations.total",
		summary.Total,
	); err != nil {
		return err
	}

	if err := requireNonNegative(
		"reservations.pending",
		summary.Pending,
	); err != nil {
		return err
	}

	if err := requireNonNegative(
		"reservations.confirmed",
		summary.Confirmed,
	); err != nil {
		return err
	}

	if err := requireNonNegative(
		"reservations.cancelled",
		summary.Cancelled,
	); err != nil {
		return err
	}

	if err := requireNotGreaterThan(
		"reservations.pending",
		summary.Pending,
		"reservations.total",
		summary.Total,
	); err != nil {
		return err
	}

	if err := requireNotGreaterThan(
		"reservations.confirmed",
		summary.Confirmed,
		"reservations.total",
		summary.Total,
	); err != nil {
		return err
	}

	if err := requireNotGreaterThan(
		"reservations.cancelled",
		summary.Cancelled,
		"reservations.total",
		summary.Total,
	); err != nil {
		return err
	}

	return nil
}

// -------------------------------------------------------------------------
// Stay Summary
// -------------------------------------------------------------------------

func ValidateStaySummary(
	summary StaySummary,
) error {
	if err := requireNonNegative(
		"stays.total",
		summary.Total,
	); err != nil {
		return err
	}

	if err := requireNonNegative(
		"stays.checked_in",
		summary.CheckedIn,
	); err != nil {
		return err
	}

	if err := requireNonNegative(
		"stays.checked_out",
		summary.CheckedOut,
	); err != nil {
		return err
	}

	if err := requireNonNegative(
		"stays.in_house",
		summary.InHouse,
	); err != nil {
		return err
	}

	if err := requireNotGreaterThan(
		"stays.checked_in",
		summary.CheckedIn,
		"stays.total",
		summary.Total,
	); err != nil {
		return err
	}

	if err := requireNotGreaterThan(
		"stays.checked_out",
		summary.CheckedOut,
		"stays.total",
		summary.Total,
	); err != nil {
		return err
	}

	if err := requireNotGreaterThan(
		"stays.in_house",
		summary.InHouse,
		"stays.total",
		summary.Total,
	); err != nil {
		return err
	}

	return nil
}

// -------------------------------------------------------------------------
// Occupancy Summary
// -------------------------------------------------------------------------

func ValidateOccupancySummary(
	summary OccupancySummary,
) error {
	if err := requireNonNegative(
		"occupancy.total_rooms",
		summary.TotalRooms,
	); err != nil {
		return err
	}

	if err := requireNonNegative(
		"occupancy.occupied_room_nights",
		summary.OccupiedRoomNights,
	); err != nil {
		return err
	}

	if err := requireNonNegative(
		"occupancy.available_room_nights",
		summary.AvailableRoomNights,
	); err != nil {
		return err
	}

	if summary.OccupiedRoomNights >
		summary.AvailableRoomNights {
		return ErrOccupiedExceedsAvailable(
			summary.OccupiedRoomNights,
			summary.AvailableRoomNights,
		)
	}

	if summary.OccupancyRate < 0 ||
		summary.OccupancyRate > 100 {
		return ErrNegativeAggregate(
			"occupancy.occupancy_rate",
			int64(summary.OccupancyRate),
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Room Summary
// -------------------------------------------------------------------------

func ValidateRoomStatusSummary(
	summary RoomStatusSummary,
) error {
	values := []struct {
		field string
		value int64
	}{
		{
			field: "rooms.total",
			value: summary.Total,
		},
		{
			field: "rooms.available",
			value: summary.Available,
		},
		{
			field: "rooms.occupied",
			value: summary.Occupied,
		},
		{
			field: "rooms.out_of_service",
			value: summary.OutOfService,
		},
	}

	for _, item := range values {
		if err := requireNonNegative(
			item.field,
			item.value,
		); err != nil {
			return err
		}
	}

	for _, item := range values[1:] {
		if err := requireNotGreaterThan(
			item.field,
			item.value,
			"rooms.total",
			summary.Total,
		); err != nil {
			return err
		}
	}

	return nil
}

// -------------------------------------------------------------------------
// Housekeeping Summary
// -------------------------------------------------------------------------

func ValidateHousekeepingSummary(
	summary HousekeepingSummary,
) error {
	values := []struct {
		field string
		value int64
	}{
		{
			field: "housekeeping.total",
			value: summary.Total,
		},
		{
			field: "housekeeping.pending",
			value: summary.Pending,
		},
		{
			field: "housekeeping.in_progress",
			value: summary.InProgress,
		},
		{
			field: "housekeeping.completed",
			value: summary.Completed,
		},
		{
			field: "housekeeping.cancelled",
			value: summary.Cancelled,
		},
	}

	if err := validateCountSummary(
		values,
		"housekeeping.total",
		summary.Total,
	); err != nil {
		return err
	}

	return nil
}

// -------------------------------------------------------------------------
// Maintenance Summary
// -------------------------------------------------------------------------

func ValidateMaintenanceSummary(
	summary MaintenanceSummary,
) error {
	values := []struct {
		field string
		value int64
	}{
		{
			field: "maintenance.total",
			value: summary.Total,
		},
		{
			field: "maintenance.open",
			value: summary.Open,
		},
		{
			field: "maintenance.in_progress",
			value: summary.InProgress,
		},
		{
			field: "maintenance.resolved",
			value: summary.Resolved,
		},
		{
			field: "maintenance.cancelled",
			value: summary.Cancelled,
		},
	}

	return validateCountSummary(
		values,
		"maintenance.total",
		summary.Total,
	)
}

// -------------------------------------------------------------------------
// Invoice Summary
// -------------------------------------------------------------------------

func ValidateInvoiceSummary(
	summary InvoiceSummary,
) error {
	summary =
		NormalizeInvoiceSummary(summary)

	if err := ValidateCurrency(
		summary.Currency,
	); err != nil {
		return err
	}

	if err := requireNonNegative(
		"invoices.invoice_count",
		summary.InvoiceCount,
	); err != nil {
		return err
	}

	if err := requireNonNegative(
		"invoices.invoiced_minor",
		summary.InvoicedMinor,
	); err != nil {
		return err
	}

	if err := requireNonNegative(
		"invoices.paid_minor",
		summary.PaidMinor,
	); err != nil {
		return err
	}

	if err := requireNonNegative(
		"invoices.outstanding_minor",
		summary.OutstandingMinor,
	); err != nil {
		return err
	}

	if summary.PaidMinor >
		summary.InvoicedMinor {
		return ErrInvoiceBalanceInconsistent(
			summary.Currency,
			summary.InvoicedMinor,
			summary.PaidMinor,
			summary.OutstandingMinor,
		)
	}

	expectedOutstanding :=
		summary.InvoicedMinor -
			summary.PaidMinor

	if summary.OutstandingMinor !=
		expectedOutstanding {
		return ErrInvoiceBalanceInconsistent(
			summary.Currency,
			summary.InvoicedMinor,
			summary.PaidMinor,
			summary.OutstandingMinor,
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Payment Summary
// -------------------------------------------------------------------------

func ValidatePaymentSummary(
	summary PaymentSummary,
) error {
	summary =
		NormalizePaymentSummary(summary)

	if err := ValidateCurrency(
		summary.Currency,
	); err != nil {
		return err
	}

	if err := requireNonNegative(
		"payments.successful_payments",
		summary.SuccessfulPayments,
	); err != nil {
		return err
	}

	if err := requireNonNegative(
		"payments.gross_collected_minor",
		summary.GrossCollectedMinor,
	); err != nil {
		return err
	}

	if err := requireNonNegative(
		"payments.refunded_minor",
		summary.RefundedMinor,
	); err != nil {
		return err
	}

	if err := requireNonNegative(
		"payments.net_collected_minor",
		summary.NetCollectedMinor,
	); err != nil {
		return err
	}

	if summary.RefundedMinor >
		summary.GrossCollectedMinor {
		return ErrRefundExceedsCollection(
			summary.Currency,
			summary.GrossCollectedMinor,
			summary.RefundedMinor,
		)
	}

	expectedNet :=
		summary.GrossCollectedMinor -
			summary.RefundedMinor

	if summary.NetCollectedMinor !=
		expectedNet {
		return ErrNegativeAggregate(
			"payments.net_collected_minor",
			summary.NetCollectedMinor,
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Aggregate
// -------------------------------------------------------------------------

func ValidateAggregate(
	aggregate Aggregate,
) error {
	if err := ValidateReservationSummary(
		aggregate.Reservations,
	); err != nil {
		return err
	}

	if err := ValidateStaySummary(
		aggregate.Stays,
	); err != nil {
		return err
	}

	if err := ValidateOccupancySummary(
		aggregate.Occupancy,
	); err != nil {
		return err
	}

	if err := ValidateRoomStatusSummary(
		aggregate.Rooms,
	); err != nil {
		return err
	}

	if err := ValidateHousekeepingSummary(
		aggregate.Housekeeping,
	); err != nil {
		return err
	}

	if err := ValidateMaintenanceSummary(
		aggregate.Maintenance,
	); err != nil {
		return err
	}

	seenInvoiceCurrencies :=
		make(map[string]struct{})

	for _, summary := range aggregate.Invoices {
		summary =
			NormalizeInvoiceSummary(summary)

		if err := ValidateInvoiceSummary(
			summary,
		); err != nil {
			return err
		}

		if _, exists := seenInvoiceCurrencies[summary.Currency]; exists {
			return ErrDuplicateCurrencyAggregate(
				"invoices",
				summary.Currency,
			)
		}

		seenInvoiceCurrencies[summary.Currency] = struct{}{}
	}

	seenPaymentCurrencies :=
		make(map[string]struct{})

	for _, summary := range aggregate.Payments {
		summary = ApplyPaymentNet(
			summary,
		)

		if err := ValidatePaymentSummary(
			summary,
		); err != nil {
			return err
		}

		if _, exists := seenPaymentCurrencies[summary.Currency]; exists {
			return ErrDuplicateCurrencyAggregate(
				"payments",
				summary.Currency,
			)
		}

		seenPaymentCurrencies[summary.Currency] = struct{}{}
	}

	return nil
}

// -------------------------------------------------------------------------
// Financial Summary
// -------------------------------------------------------------------------

func ValidateFinancialSummary(
	summary FinancialSummary,
) error {
	summary =
		NormalizeFinancialSummary(
			summary,
		)

	if err := ValidateCurrency(
		summary.Currency,
	); err != nil {
		return err
	}

	if NormalizeCurrency(
		summary.Invoices.Currency,
	) != summary.Currency {
		return ErrCurrencyMismatch(
			summary.Currency,
			summary.Invoices.Currency,
		)
	}

	if NormalizeCurrency(
		summary.Payments.Currency,
	) != summary.Currency {
		return ErrCurrencyMismatch(
			summary.Currency,
			summary.Payments.Currency,
		)
	}

	if err := ValidateInvoiceSummary(
		summary.Invoices,
	); err != nil {
		return err
	}

	if err := ValidatePaymentSummary(
		summary.Payments,
	); err != nil {
		return err
	}

	return nil
}

// -------------------------------------------------------------------------
// Daily Occupancy
// -------------------------------------------------------------------------

func ValidateDailyOccupancyPoint(
	point DailyOccupancyPoint,
	period Period,
) error {
	if point.Date.IsZero() {
		return ErrInvalidTrendDate(
			"occupancy",
			point.Date,
		)
	}

	if !dateInsidePeriod(
		point.Date,
		period,
	) {
		return ErrInvalidTrendDate(
			"occupancy",
			point.Date,
		)
	}

	if err := requireNonNegative(
		"occupancy.occupied_room_nights",
		point.OccupiedRoomNights,
	); err != nil {
		return err
	}

	if err := requireNonNegative(
		"occupancy.available_room_nights",
		point.AvailableRoomNights,
	); err != nil {
		return err
	}

	if point.OccupiedRoomNights >
		point.AvailableRoomNights {
		return ErrOccupiedExceedsAvailable(
			point.OccupiedRoomNights,
			point.AvailableRoomNights,
		)
	}

	if point.OccupancyRate < 0 ||
		point.OccupancyRate > 100 {
		return ErrNegativeAggregate(
			"occupancy.occupancy_rate",
			int64(point.OccupancyRate),
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Daily Reservations
// -------------------------------------------------------------------------

func ValidateDailyReservationPoint(
	point DailyReservationPoint,
	period Period,
) error {
	if point.Date.IsZero() ||
		!dateInsidePeriod(
			point.Date,
			period,
		) {
		return ErrInvalidTrendDate(
			"reservations",
			point.Date,
		)
	}

	if err := requireNonNegative(
		"reservations.created",
		point.Created,
	); err != nil {
		return err
	}

	if err := requireNonNegative(
		"reservations.cancelled",
		point.Cancelled,
	); err != nil {
		return err
	}

	return nil
}

// -------------------------------------------------------------------------
// Daily Revenue
// -------------------------------------------------------------------------

func ValidateDailyRevenuePoint(
	point DailyRevenuePoint,
	period Period,
) error {
	point =
		NormalizeDailyRevenuePoint(
			point,
		)

	if point.Date.IsZero() ||
		!dateInsidePeriod(
			point.Date,
			period,
		) {
		return ErrInvalidTrendDate(
			"revenue",
			point.Date,
		)
	}

	if err := ValidateCurrency(
		point.Currency,
	); err != nil {
		return err
	}

	if err := requireNonNegative(
		"revenue.invoiced_minor",
		point.InvoicedMinor,
	); err != nil {
		return err
	}

	if err := requireNonNegative(
		"revenue.gross_collected_minor",
		point.GrossCollectedMinor,
	); err != nil {
		return err
	}

	if err := requireNonNegative(
		"revenue.refunded_minor",
		point.RefundedMinor,
	); err != nil {
		return err
	}

	if point.RefundedMinor >
		point.GrossCollectedMinor {
		return ErrRefundExceedsCollection(
			point.Currency,
			point.GrossCollectedMinor,
			point.RefundedMinor,
		)
	}

	expectedNet :=
		point.GrossCollectedMinor -
			point.RefundedMinor

	if point.NetCollectedMinor !=
		expectedNet {
		return ErrNegativeAggregate(
			"revenue.net_collected_minor",
			point.NetCollectedMinor,
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Trend Report
// -------------------------------------------------------------------------

func ValidateTrendReport(
	report TrendReport,
) error {
	scope := Scope{
		PropertyID: report.PropertyID,

		Period: report.Period,
	}

	if err := ValidateScope(scope); err != nil {
		return err
	}

	if report.GeneratedAt.IsZero() {
		return ErrInvalidTrendDate(
			"generated_at",
			report.GeneratedAt,
		)
	}

	for _, point := range report.Occupancy {
		if err := ValidateDailyOccupancyPoint(
			point,
			report.Period,
		); err != nil {
			return err
		}
	}

	for _, point := range report.Reservations {
		if err := ValidateDailyReservationPoint(
			point,
			report.Period,
		); err != nil {
			return err
		}
	}

	for _, point := range report.Revenue {
		if err := ValidateDailyRevenuePoint(
			point,
			report.Period,
		); err != nil {
			return err
		}
	}

	return nil
}

// -------------------------------------------------------------------------
// Report Outputs
// -------------------------------------------------------------------------

func ValidateOperationalReport(
	report OperationalReport,
) error {
	if err := ValidateScope(
		Scope{
			PropertyID: report.PropertyID,

			Period: report.Period,
		},
	); err != nil {
		return err
	}

	if err := ValidateReservationSummary(
		report.Reservations,
	); err != nil {
		return err
	}

	if err := ValidateStaySummary(
		report.Stays,
	); err != nil {
		return err
	}

	if err := ValidateOccupancySummary(
		report.Occupancy,
	); err != nil {
		return err
	}

	if err := ValidateRoomStatusSummary(
		report.Rooms,
	); err != nil {
		return err
	}

	if err := ValidateHousekeepingSummary(
		report.Housekeeping,
	); err != nil {
		return err
	}

	return ValidateMaintenanceSummary(
		report.Maintenance,
	)
}

func ValidateFinancialReport(
	report FinancialReport,
) error {
	if err := ValidateScope(
		Scope{
			PropertyID: report.PropertyID,

			Period: report.Period,
		},
	); err != nil {
		return err
	}

	seen :=
		make(map[string]struct{})

	for _, summary := range report.Summaries {
		summary =
			NormalizeFinancialSummary(
				summary,
			)

		if err := ValidateFinancialSummary(
			summary,
		); err != nil {
			return err
		}

		if _, exists :=
			seen[summary.Currency]; exists {
			return ErrDuplicateCurrencyAggregate(
				"financial",
				summary.Currency,
			)
		}

		seen[summary.Currency] =
			struct{}{}
	}

	return nil
}

func ValidatePropertySummary(
	report PropertySummary,
) error {
	if err := ValidateOperationalReport(
		OperationalReport{
			PropertyID: report.PropertyID,

			Period: report.Period,

			GeneratedAt: report.GeneratedAt,

			Reservations: report.Reservations,

			Stays: report.Stays,

			Occupancy: report.Occupancy,

			Rooms: report.Rooms,

			Housekeeping: report.Housekeeping,

			Maintenance: report.Maintenance,
		},
	); err != nil {
		return err
	}

	return ValidateFinancialReport(
		FinancialReport{
			PropertyID: report.PropertyID,

			Period: report.Period,

			GeneratedAt: report.GeneratedAt,

			Summaries: report.Financial,
		},
	)
}

// -------------------------------------------------------------------------
// Helpers
// -------------------------------------------------------------------------

func validateCountSummary(
	values []struct {
		field string
		value int64
	},
	totalField string,
	total int64,
) error {
	for _, item := range values {
		if err := requireNonNegative(
			item.field,
			item.value,
		); err != nil {
			return err
		}
	}

	for index := 1; index < len(values); index++ {
		if err := requireNotGreaterThan(
			values[index].field,
			values[index].value,
			totalField,
			total,
		); err != nil {
			return err
		}
	}

	return nil
}

func requireNonNegative(
	field string,
	value int64,
) error {
	if value < 0 {
		return ErrNegativeAggregate(
			field,
			value,
		)
	}

	return nil
}

func requireNotGreaterThan(
	field string,
	value int64,
	totalField string,
	total int64,
) error {
	if value > total {
		return ErrAggregateExceedsTotal(
			field,
			value,
			totalField,
			total,
		)
	}

	return nil
}

func dateInsidePeriod(
	value time.Time,
	period Period,
) bool {
	period = period.Normalize()

	value = value.UTC()

	if value.Before(period.From) {
		return false
	}

	if value.After(period.To) {
		return false
	}

	return true
}

// ValidatePropertyID provides a small reusable boundary for handlers.
func ValidatePropertyID(
	propertyID identifiers.ID,
) error {
	if propertyID.IsZero() {
		return ErrPropertyRequired()
	}

	return nil
}
