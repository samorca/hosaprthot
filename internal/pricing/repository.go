package pricing

import (
	"context"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

// Repository defines persistence operations for rate plans and room-type rates.
//
// The interface accepts database.Querier so callers can use either the normal
// database pool or an existing transaction.
type Repository interface {
	// ---------------------------------------------------------------------
	// Rate Plans
	// ---------------------------------------------------------------------

	CreateRatePlan(
		ctx context.Context,
		db database.Querier,
		ratePlan *RatePlan,
	) error

	GetRatePlanByID(
		ctx context.Context,
		db database.Querier,
		ratePlanID identifiers.ID,
	) (*RatePlan, error)

	// GetRatePlanByPropertyAndID performs property-scoped lookup and should be
	// preferred by nested HTTP/service operations.
	GetRatePlanByPropertyAndID(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		ratePlanID identifiers.ID,
	) (*RatePlan, error)

	// GetRatePlanByCode retrieves a non-deleted property-scoped rate plan.
	GetRatePlanByCode(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		code string,
	) (*RatePlan, error)

	ExistsRatePlanByName(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		name string,
		excludeID *identifiers.ID,
	) (bool, error)

	ExistsRatePlanByCode(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		code string,
		excludeID *identifiers.ID,
	) (bool, error)

	ListRatePlans(
		ctx context.Context,
		db database.Querier,
		filter RatePlanListFilter,
		page pagination.Params,
	) ([]RatePlan, int64, error)

	UpdateRatePlan(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		ratePlanID identifiers.ID,
		input UpdateRatePlan,
		updatedAt time.Time,
	) error

	UpdateRatePlanStatus(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		ratePlanID identifiers.ID,
		status Status,
		updatedAt time.Time,
	) error

	SetRatePlanPublicVisibility(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		ratePlanID identifiers.ID,
		visible bool,
		updatedAt time.Time,
	) error

	DeactivateRatePlan(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		ratePlanID identifiers.ID,
		deactivatedAt time.Time,
	) error

	ReactivateRatePlan(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		ratePlanID identifiers.ID,
		status Status,
		updatedAt time.Time,
	) error

	// RatePlanHasRates reports whether non-deleted room-type rates still
	// reference the plan.
	RatePlanHasRates(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		ratePlanID identifiers.ID,
	) (bool, error)

	SoftDeleteRatePlan(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		ratePlanID identifiers.ID,
		deletedAt time.Time,
	) error

	// ---------------------------------------------------------------------
	// Room-Type Rates
	// ---------------------------------------------------------------------

	CreateRoomTypeRate(
		ctx context.Context,
		db database.Querier,
		rate *RoomTypeRate,
	) error

	GetRoomTypeRateByID(
		ctx context.Context,
		db database.Querier,
		rateID identifiers.ID,
	) (*RoomTypeRate, error)

	GetRoomTypeRateByPropertyAndID(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		rateID identifiers.ID,
	) (*RoomTypeRate, error)

	ListRoomTypeRates(
		ctx context.Context,
		db database.Querier,
		filter RoomTypeRateListFilter,
		page pagination.Params,
	) ([]RoomTypeRate, int64, error)

	UpdateRoomTypeRate(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		rateID identifiers.ID,
		input UpdateRoomTypeRate,
		updatedAt time.Time,
	) error

	UpdateRoomTypeRateStatus(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		rateID identifiers.ID,
		status Status,
		updatedAt time.Time,
	) error

	DeactivateRoomTypeRate(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		rateID identifiers.ID,
		deactivatedAt time.Time,
	) error

	ReactivateRoomTypeRate(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		rateID identifiers.ID,
		status Status,
		updatedAt time.Time,
	) error

	SoftDeleteRoomTypeRate(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		rateID identifiers.ID,
		deletedAt time.Time,
	) error

	// ---------------------------------------------------------------------
	// Overlap Detection
	// ---------------------------------------------------------------------

	// HasOverlappingRate reports whether another non-deleted rate overlaps the
	// requested half-open period for the same room type and rate plan.
	//
	// Implementations should use:
	//
	//	existing.start_date < requested.end_date
	//	AND existing.end_date > requested.start_date
	//
	// which corresponds to the RatePeriod.Overlaps semantics.
	//
	// excludeID is used while updating an existing rate.
	HasOverlappingRate(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomTypeID identifiers.ID,
		ratePlanID identifiers.ID,
		period RatePeriod,
		excludeID *identifiers.ID,
	) (bool, error)

	// ---------------------------------------------------------------------
	// Price Resolution
	// ---------------------------------------------------------------------

	// ListActiveRateCandidates returns active, non-deactivated, non-deleted
	// rate records overlapping the requested stay.
	//
	// The repository only retrieves candidates. The service remains
	// responsible for:
	//
	//   - validating the room type
	//   - validating the rate plan
	//   - checking room capacity
	//   - enforcing rate-plan restrictions
	//   - detecting missing nightly coverage
	//   - detecting ambiguous nightly coverage
	//   - calculating occupancy supplements
	//   - calculating StayPrice
	ListActiveRateCandidates(
		ctx context.Context,
		db database.Querier,
		query ActiveRateQuery,
	) ([]RoomTypeRate, error)
}
