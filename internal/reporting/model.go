package reporting

import (
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/platform/identifiers"
)

// -------------------------------------------------------------------------
// Report Period
// -------------------------------------------------------------------------

// Period defines the inclusive reporting window.
//
// Repository queries should consistently interpret:
//
//	From <= event timestamp <= To
//
// unless a specific repository query documents different semantics.
type Period struct {
	From time.Time `json:"from"`

	To time.Time `json:"to"`
}

// Normalize returns the reporting period in UTC.
func (p Period) Normalize() Period {
	result := p

	if !result.From.IsZero() {
		result.From =
			result.From.UTC()
	}

	if !result.To.IsZero() {
		result.To =
			result.To.UTC()
	}

	return result
}

// Empty reports whether neither reporting boundary is supplied.
func (p Period) Empty() bool {
	return p.From.IsZero() &&
		p.To.IsZero()
}

// Duration returns the duration between the boundaries.
func (p Period) Duration() time.Duration {
	if p.From.IsZero() ||
		p.To.IsZero() {
		return 0
	}

	return p.To.Sub(p.From)
}

// -------------------------------------------------------------------------
// Report Scope
// -------------------------------------------------------------------------

// Scope identifies the property and reporting period for a report.
type Scope struct {
	PropertyID identifiers.ID `json:"property_id"`

	Period Period `json:"period"`
}

// Normalize returns canonical reporting scope values.
func (s Scope) Normalize() Scope {
	s.Period = s.Period.Normalize()

	return s
}

// -------------------------------------------------------------------------
// Money
// -------------------------------------------------------------------------

// Money stores exact monetary values using minor currency units.
//
// Reporting must not use binary floating-point values for monetary totals.
type Money struct {
	Currency string `json:"currency"`

	Minor int64 `json:"minor"`
}

func NewMoney(
	currency string,
	minor int64,
) Money {
	return Money{
		Currency: NormalizeCurrency(currency),

		Minor: minor,
	}
}

// ZeroMoney returns a zero-valued amount for a currency.
func ZeroMoney(
	currency string,
) Money {
	return NewMoney(currency, 0)
}

func (m Money) IsZero() bool {
	return m.Minor == 0
}

func (m Money) IsPositive() bool {
	return m.Minor > 0
}

func (m Money) IsNegative() bool {
	return m.Minor < 0
}

func (m Money) SameCurrency(
	other Money,
) bool {
	return NormalizeCurrency(
		m.Currency,
	) == NormalizeCurrency(
		other.Currency,
	)
}

// -------------------------------------------------------------------------
// Reservation Reporting
// -------------------------------------------------------------------------

// ReservationSummary contains reservation activity associated with the report
// period.
type ReservationSummary struct {
	Total int64 `json:"total"`

	Pending int64 `json:"pending"`

	Confirmed int64 `json:"confirmed"`

	Cancelled int64 `json:"cancelled"`
}

// -------------------------------------------------------------------------
// Stay Reporting
// -------------------------------------------------------------------------

// StaySummary reports operational stay activity.
type StaySummary struct {
	Total int64 `json:"total"`

	CheckedIn int64 `json:"checked_in"`

	CheckedOut int64 `json:"checked_out"`

	InHouse int64 `json:"in_house"`
}

// -------------------------------------------------------------------------
// Occupancy Reporting
// -------------------------------------------------------------------------

// OccupancySummary describes room inventory and occupied room-night
// measurements for a reporting period.
//
// OccupancyRate should be derived by the service from OccupiedRoomNights and
// AvailableRoomNights rather than independently persisted.
type OccupancySummary struct {
	TotalRooms int64 `json:"total_rooms"`

	OccupiedRoomNights int64 `json:"occupied_room_nights"`

	AvailableRoomNights int64 `json:"available_room_nights"`

	OccupancyRate float64 `json:"occupancy_rate"`
}

// -------------------------------------------------------------------------
// Room Status Reporting
// -------------------------------------------------------------------------

// RoomStatusSummary contains the current or period-specific room status counts
// returned by the repository.
type RoomStatusSummary struct {
	Total int64 `json:"total"`

	Available int64 `json:"available"`

	Occupied int64 `json:"occupied"`

	OutOfService int64 `json:"out_of_service"`
}

// -------------------------------------------------------------------------
// Housekeeping Reporting
// -------------------------------------------------------------------------

// HousekeepingSummary describes housekeeping workload and completion.
type HousekeepingSummary struct {
	Total int64 `json:"total"`

	Pending int64 `json:"pending"`

	InProgress int64 `json:"in_progress"`

	Completed int64 `json:"completed"`

	Cancelled int64 `json:"cancelled"`
}

// -------------------------------------------------------------------------
// Maintenance Reporting
// -------------------------------------------------------------------------

// MaintenanceSummary describes maintenance workload.
type MaintenanceSummary struct {
	Total int64 `json:"total"`

	Open int64 `json:"open"`

	InProgress int64 `json:"in_progress"`

	Resolved int64 `json:"resolved"`

	Cancelled int64 `json:"cancelled"`
}

// -------------------------------------------------------------------------
// Invoice Reporting
// -------------------------------------------------------------------------

// InvoiceSummary reports billing-side invoice totals.
//
// All monetary fields must carry the same Currency value inside one summary.
type InvoiceSummary struct {
	Currency string `json:"currency"`

	InvoiceCount int64 `json:"invoice_count"`

	InvoicedMinor int64 `json:"invoiced_minor"`

	PaidMinor int64 `json:"paid_minor"`

	OutstandingMinor int64 `json:"outstanding_minor"`
}

// Invoiced returns the total invoice value.
func (s InvoiceSummary) Invoiced() Money {
	return NewMoney(
		s.Currency,
		s.InvoicedMinor,
	)
}

// Paid returns the amount represented as paid by billing.
func (s InvoiceSummary) Paid() Money {
	return NewMoney(
		s.Currency,
		s.PaidMinor,
	)
}

// Outstanding returns the remaining billing balance.
func (s InvoiceSummary) Outstanding() Money {
	return NewMoney(
		s.Currency,
		s.OutstandingMinor,
	)
}

// -------------------------------------------------------------------------
// Payment Reporting
// -------------------------------------------------------------------------

// PaymentSummary reports successful collection/refund activity.
//
// GrossCollectedMinor is the original amount of successful payments.
// RefundedMinor is the successful-refund projection.
// NetCollectedMinor is:
//
//	GrossCollectedMinor - RefundedMinor
type PaymentSummary struct {
	Currency string `json:"currency"`

	SuccessfulPayments int64 `json:"successful_payments"`

	GrossCollectedMinor int64 `json:"gross_collected_minor"`

	RefundedMinor int64 `json:"refunded_minor"`

	NetCollectedMinor int64 `json:"net_collected_minor"`
}

func (s PaymentSummary) GrossCollected() Money {
	return NewMoney(
		s.Currency,
		s.GrossCollectedMinor,
	)
}

func (s PaymentSummary) Refunded() Money {
	return NewMoney(
		s.Currency,
		s.RefundedMinor,
	)
}

func (s PaymentSummary) NetCollected() Money {
	return NewMoney(
		s.Currency,
		s.NetCollectedMinor,
	)
}

// -------------------------------------------------------------------------
// Financial Summary
// -------------------------------------------------------------------------

// FinancialSummary combines billing and payment perspectives for one currency.
//
// Invoice amounts describe what was billed.
// Payment amounts describe money collection/refund activity.
//
// They remain separately represented because billed revenue and collected cash
// are not interchangeable concepts.
type FinancialSummary struct {
	Currency string `json:"currency"`

	Invoices InvoiceSummary `json:"invoices"`

	Payments PaymentSummary `json:"payments"`
}

// -------------------------------------------------------------------------
// Property Summary
// -------------------------------------------------------------------------

// PropertySummary is the main cross-domain report.
//
// It is a read model assembled from existing domain tables. It is not
// independently persisted.
type PropertySummary struct {
	PropertyID identifiers.ID `json:"property_id"`

	Period Period `json:"period"`

	GeneratedAt time.Time `json:"generated_at"`

	Reservations ReservationSummary `json:"reservations"`

	Stays StaySummary `json:"stays"`

	Occupancy OccupancySummary `json:"occupancy"`

	Rooms RoomStatusSummary `json:"rooms"`

	Housekeeping HousekeepingSummary `json:"housekeeping"`

	Maintenance MaintenanceSummary `json:"maintenance"`

	Financial []FinancialSummary `json:"financial"`
}

// -------------------------------------------------------------------------
// Dashboard Summary
// -------------------------------------------------------------------------

// DashboardSummary contains a smaller operational projection suitable for a
// property dashboard without requiring clients to understand each underlying
// domain.
type DashboardSummary struct {
	PropertyID identifiers.ID `json:"property_id"`

	Period Period `json:"period"`

	GeneratedAt time.Time `json:"generated_at"`

	Occupancy OccupancySummary `json:"occupancy"`

	Reservations ReservationSummary `json:"reservations"`

	Stays StaySummary `json:"stays"`

	Housekeeping HousekeepingSummary `json:"housekeeping"`

	Maintenance MaintenanceSummary `json:"maintenance"`
}

// -------------------------------------------------------------------------
// Financial Report
// -------------------------------------------------------------------------

// FinancialReport contains all per-currency financial summaries for a
// property and period.
type FinancialReport struct {
	PropertyID identifiers.ID `json:"property_id"`

	Period Period `json:"period"`

	GeneratedAt time.Time `json:"generated_at"`

	Summaries []FinancialSummary `json:"summaries"`
}

// -------------------------------------------------------------------------
// Operational Report
// -------------------------------------------------------------------------

// OperationalReport contains non-financial operational metrics.
type OperationalReport struct {
	PropertyID identifiers.ID `json:"property_id"`

	Period Period `json:"period"`

	GeneratedAt time.Time `json:"generated_at"`

	Reservations ReservationSummary `json:"reservations"`

	Stays StaySummary `json:"stays"`

	Occupancy OccupancySummary `json:"occupancy"`

	Rooms RoomStatusSummary `json:"rooms"`

	Housekeeping HousekeepingSummary `json:"housekeeping"`

	Maintenance MaintenanceSummary `json:"maintenance"`
}

// -------------------------------------------------------------------------
// Daily Trend Points
// -------------------------------------------------------------------------

// DailyOccupancyPoint contains occupancy measurements for one reporting day.
type DailyOccupancyPoint struct {
	Date time.Time `json:"date"`

	OccupiedRoomNights int64 `json:"occupied_room_nights"`

	AvailableRoomNights int64 `json:"available_room_nights"`

	OccupancyRate float64 `json:"occupancy_rate"`
}

// DailyReservationPoint contains reservation activity for one reporting day.
type DailyReservationPoint struct {
	Date time.Time `json:"date"`

	Created int64 `json:"created"`

	Cancelled int64 `json:"cancelled"`
}

// DailyRevenuePoint contains per-day financial values for one currency.
type DailyRevenuePoint struct {
	Date time.Time `json:"date"`

	Currency string `json:"currency"`

	InvoicedMinor int64 `json:"invoiced_minor"`

	GrossCollectedMinor int64 `json:"gross_collected_minor"`

	RefundedMinor int64 `json:"refunded_minor"`

	NetCollectedMinor int64 `json:"net_collected_minor"`
}

// -------------------------------------------------------------------------
// Trend Report
// -------------------------------------------------------------------------

// TrendReport contains daily time-series values used by dashboards and
// reporting visualizations.
type TrendReport struct {
	PropertyID identifiers.ID `json:"property_id"`

	Period Period `json:"period"`

	GeneratedAt time.Time `json:"generated_at"`

	Occupancy []DailyOccupancyPoint `json:"occupancy"`

	Reservations []DailyReservationPoint `json:"reservations"`

	Revenue []DailyRevenuePoint `json:"revenue"`
}

// -------------------------------------------------------------------------
// Repository Aggregate
// -------------------------------------------------------------------------

// Aggregate contains the complete set of raw reporting aggregates returned by
// the repository before service-level calculations are applied.
type Aggregate struct {
	Reservations ReservationSummary

	Stays StaySummary

	Occupancy OccupancySummary

	Rooms RoomStatusSummary

	Housekeeping HousekeepingSummary

	Maintenance MaintenanceSummary

	Invoices []InvoiceSummary

	Payments []PaymentSummary
}

// -------------------------------------------------------------------------
// Normalization
// -------------------------------------------------------------------------

func NormalizeCurrency(
	value string,
) string {
	return strings.ToUpper(
		strings.TrimSpace(value),
	)
}

func NormalizeInvoiceSummary(
	summary InvoiceSummary,
) InvoiceSummary {
	summary.Currency =
		NormalizeCurrency(
			summary.Currency,
		)

	return summary
}

func NormalizePaymentSummary(
	summary PaymentSummary,
) PaymentSummary {
	summary.Currency =
		NormalizeCurrency(
			summary.Currency,
		)

	return summary
}

func NormalizeFinancialSummary(
	summary FinancialSummary,
) FinancialSummary {
	summary.Currency =
		NormalizeCurrency(
			summary.Currency,
		)

	summary.Invoices =
		NormalizeInvoiceSummary(
			summary.Invoices,
		)

	summary.Payments =
		NormalizePaymentSummary(
			summary.Payments,
		)

	return summary
}

func NormalizeDailyRevenuePoint(
	point DailyRevenuePoint,
) DailyRevenuePoint {
	point.Currency =
		NormalizeCurrency(
			point.Currency,
		)

	if !point.Date.IsZero() {
		point.Date =
			point.Date.UTC()
	}

	return point
}

func NormalizeScope(
	scope Scope,
) Scope {
	return scope.Normalize()
}

// -------------------------------------------------------------------------
// Calculation Helpers
// -------------------------------------------------------------------------

// CalculateOccupancyRate calculates an occupancy percentage.
//
// The returned value uses the range:
//
//	0 <= rate <= 100
//
// when the supplied aggregate values themselves are valid.
func CalculateOccupancyRate(
	occupiedRoomNights int64,
	availableRoomNights int64,
) float64 {
	if occupiedRoomNights <= 0 ||
		availableRoomNights <= 0 {
		return 0
	}

	return (float64(occupiedRoomNights) /
		float64(availableRoomNights)) * 100
}

// ApplyOccupancyRate computes the derived occupancy rate.
func ApplyOccupancyRate(
	summary OccupancySummary,
) OccupancySummary {
	summary.OccupancyRate =
		CalculateOccupancyRate(
			summary.OccupiedRoomNights,
			summary.AvailableRoomNights,
		)

	return summary
}

// ApplyDailyOccupancyRate computes the derived daily occupancy rate.
func ApplyDailyOccupancyRate(
	point DailyOccupancyPoint,
) DailyOccupancyPoint {
	point.OccupancyRate =
		CalculateOccupancyRate(
			point.OccupiedRoomNights,
			point.AvailableRoomNights,
		)

	if !point.Date.IsZero() {
		point.Date =
			point.Date.UTC()
	}

	return point
}

// ApplyPaymentNet calculates:
//
//	net = gross - refunded
func ApplyPaymentNet(
	summary PaymentSummary,
) PaymentSummary {
	summary.NetCollectedMinor =
		summary.GrossCollectedMinor -
			summary.RefundedMinor

	return NormalizePaymentSummary(summary)
}

// ApplyDailyRevenueNet calculates the daily net collection value.
func ApplyDailyRevenueNet(
	point DailyRevenuePoint,
) DailyRevenuePoint {
	point.NetCollectedMinor =
		point.GrossCollectedMinor -
			point.RefundedMinor

	return NormalizeDailyRevenuePoint(
		point,
	)
}

// -------------------------------------------------------------------------
// Empty Financial Components
// -------------------------------------------------------------------------

// EmptyInvoiceSummary creates a zero invoice summary for the supplied
// currency.
func EmptyInvoiceSummary(
	currency string,
) InvoiceSummary {
	return InvoiceSummary{
		Currency: NormalizeCurrency(
			currency,
		),
	}
}

// EmptyPaymentSummary creates a zero payment summary for the supplied
// currency.
func EmptyPaymentSummary(
	currency string,
) PaymentSummary {
	return PaymentSummary{
		Currency: NormalizeCurrency(
			currency,
		),
	}
}
