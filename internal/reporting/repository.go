package reporting

import (
	"context"

	"github.com/samorca/gcirh/internal/platform/database"
)

// Repository defines the read-only persistence boundary for reporting.
//
// Reporting does not own the underlying business records. It reads and
// aggregates data from reservations, stays, rooms, housekeeping,
// maintenance, billing, and payments.
//
// Consequently, this interface intentionally exposes no create, update, or
// delete operations.
type Repository interface {
	// ---------------------------------------------------------------------
	// Combined Aggregate
	// ---------------------------------------------------------------------

	// Aggregate returns all source-domain aggregates required to construct a
	// complete property report.
	//
	// Implementations may execute separate queries internally. All results
	// must use the same property and reporting period.
	Aggregate(
		ctx context.Context,
		db database.Querier,
		scope Scope,
	) (*Aggregate, error)

	// ---------------------------------------------------------------------
	// Reservations
	// ---------------------------------------------------------------------

	ReservationSummary(
		ctx context.Context,
		db database.Querier,
		scope Scope,
	) (ReservationSummary, error)

	// ---------------------------------------------------------------------
	// Stays
	// ---------------------------------------------------------------------

	StaySummary(
		ctx context.Context,
		db database.Querier,
		scope Scope,
	) (StaySummary, error)

	// ---------------------------------------------------------------------
	// Occupancy
	// ---------------------------------------------------------------------

	// OccupancySummary returns raw room-night measurements.
	//
	// OccupancyRate should normally be derived by the service from:
	//
	//	OccupiedRoomNights
	//	AvailableRoomNights
	OccupancySummary(
		ctx context.Context,
		db database.Querier,
		scope Scope,
	) (OccupancySummary, error)

	// ---------------------------------------------------------------------
	// Rooms
	// ---------------------------------------------------------------------

	RoomStatusSummary(
		ctx context.Context,
		db database.Querier,
		scope Scope,
	) (RoomStatusSummary, error)

	// ---------------------------------------------------------------------
	// Housekeeping
	// ---------------------------------------------------------------------

	HousekeepingSummary(
		ctx context.Context,
		db database.Querier,
		scope Scope,
	) (HousekeepingSummary, error)

	// ---------------------------------------------------------------------
	// Maintenance
	// ---------------------------------------------------------------------

	MaintenanceSummary(
		ctx context.Context,
		db database.Querier,
		scope Scope,
	) (MaintenanceSummary, error)

	// ---------------------------------------------------------------------
	// Billing
	// ---------------------------------------------------------------------

	// InvoiceSummaries returns at most one aggregate row per currency.
	//
	// The reporting service must not combine different currencies.
	InvoiceSummaries(
		ctx context.Context,
		db database.Querier,
		scope Scope,
	) ([]InvoiceSummary, error)

	// ---------------------------------------------------------------------
	// Payments
	// ---------------------------------------------------------------------

	// PaymentSummaries returns at most one aggregate row per currency.
	//
	// Gross collection and successful-refund data remain distinct so the
	// service can derive net collection.
	PaymentSummaries(
		ctx context.Context,
		db database.Querier,
		scope Scope,
	) ([]PaymentSummary, error)

	// ---------------------------------------------------------------------
	// Daily Trends
	// ---------------------------------------------------------------------

	DailyOccupancy(
		ctx context.Context,
		db database.Querier,
		scope Scope,
	) ([]DailyOccupancyPoint, error)

	DailyReservations(
		ctx context.Context,
		db database.Querier,
		scope Scope,
	) ([]DailyReservationPoint, error)

	DailyRevenue(
		ctx context.Context,
		db database.Querier,
		scope Scope,
	) ([]DailyRevenuePoint, error)
}
