package availability

import (
	"context"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

// Repository defines persistence operations required by the availability
// domain.
//
// Implementations should translate expected database constraint failures into
// availability-domain errors.
//
// database.Querier allows these operations to run against either the normal
// database pool or an existing transaction.
type Repository interface {
	// ---------------------------------------------------------------------
	// Inventory Overrides
	// ---------------------------------------------------------------------

	// CreateInventoryOverride persists a room-type inventory override.
	CreateInventoryOverride(
		ctx context.Context,
		db database.Querier,
		override *InventoryOverride,
	) error

	// GetInventoryOverrideByID retrieves an override by internal identifier,
	// including historical soft-deleted records.
	GetInventoryOverrideByID(
		ctx context.Context,
		db database.Querier,
		overrideID identifiers.ID,
	) (*InventoryOverride, error)

	// GetInventoryOverrideByPropertyAndID performs a property-scoped lookup.
	GetInventoryOverrideByPropertyAndID(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		overrideID identifiers.ID,
	) (*InventoryOverride, error)

	// GetInventoryOverrideByDate retrieves the currently configured,
	// non-deleted override for one property/room-type/date.
	//
	// A missing override is not necessarily an availability error. It means
	// baseline physical inventory should be used for that date.
	GetInventoryOverrideByDate(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomTypeID identifiers.ID,
		date time.Time,
	) (*InventoryOverride, error)

	// ExistsInventoryOverride reports whether a non-deleted override already
	// exists for the business identity:
	//
	//	property + room type + date
	//
	// excludeID is used by update workflows where needed.
	ExistsInventoryOverride(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomTypeID identifiers.ID,
		date time.Time,
		excludeID *identifiers.ID,
	) (bool, error)

	// ListInventoryOverrides returns persisted override configuration.
	ListInventoryOverrides(
		ctx context.Context,
		db database.Querier,
		filter InventoryOverrideListFilter,
		page pagination.Params,
	) ([]InventoryOverride, int64, error)

	// ListInventoryOverridesForPeriod returns active overrides needed to
	// calculate availability over:
	//
	//	[period.StartDate, period.EndDate)
	//
	// This calculation-oriented method intentionally does not paginate.
	ListInventoryOverridesForPeriod(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomTypeID identifiers.ID,
		period DatePeriod,
	) ([]InventoryOverride, error)

	// UpdateInventoryOverride updates mutable inventory override values.
	//
	// PropertyID, RoomTypeID, and Date remain immutable business identity.
	UpdateInventoryOverride(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		overrideID identifiers.ID,
		input UpdateInventoryOverride,
		updatedAt time.Time,
	) error

	// SoftDeleteInventoryOverride removes the override from normal
	// availability calculations while retaining historical identity.
	SoftDeleteInventoryOverride(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		overrideID identifiers.ID,
		deletedAt time.Time,
	) error

	// ---------------------------------------------------------------------
	// Restrictions
	// ---------------------------------------------------------------------

	// CreateRestriction persists an availability restriction.
	CreateRestriction(
		ctx context.Context,
		db database.Querier,
		restriction *Restriction,
	) error

	// GetRestrictionByID retrieves a restriction by internal identifier,
	// including historical soft-deleted records.
	GetRestrictionByID(
		ctx context.Context,
		db database.Querier,
		restrictionID identifiers.ID,
	) (*Restriction, error)

	// GetRestrictionByPropertyAndID performs property-scoped lookup.
	GetRestrictionByPropertyAndID(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		restrictionID identifiers.ID,
	) (*Restriction, error)

	// ExistsRestriction reports whether the same non-deleted restriction
	// business identity already exists:
	//
	//	property + room type + date + restriction type
	ExistsRestriction(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomTypeID identifiers.ID,
		date time.Time,
		restrictionType RestrictionType,
		excludeID *identifiers.ID,
	) (bool, error)

	// ListRestrictions returns persisted restriction configuration.
	ListRestrictions(
		ctx context.Context,
		db database.Querier,
		filter RestrictionListFilter,
		page pagination.Params,
	) ([]Restriction, int64, error)

	// ListRestrictionsForPeriod retrieves all active restrictions needed to
	// evaluate a stay.
	//
	// The requested period should include the checkout date when
	// CLOSED_TO_DEPARTURE must be evaluated.
	ListRestrictionsForPeriod(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomTypeID identifiers.ID,
		period DatePeriod,
	) ([]Restriction, error)

	// UpdateRestriction updates mutable restriction metadata.
	//
	// Date and Type remain immutable business identity.
	UpdateRestriction(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		restrictionID identifiers.ID,
		input UpdateRestriction,
		updatedAt time.Time,
	) error

	// SoftDeleteRestriction removes the rule from active availability
	// calculations while retaining historical identity.
	SoftDeleteRestriction(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		restrictionID identifiers.ID,
		deletedAt time.Time,
	) error

	// ---------------------------------------------------------------------
	// Baseline Physical Inventory
	// ---------------------------------------------------------------------

	// CountBaselineInventory returns the number of physical rooms belonging to
	// the requested room type that currently count toward its base inventory.
	//
	// The PostgreSQL implementation should count only rooms that are:
	//
	//	status = ACTIVE
	//	deactivated_at IS NULL
	//	deleted_at IS NULL
	//
	// Operational status is intentionally not part of this persistent
	// baseline. Short-term room conditions such as DIRTY or CLEANING are not
	// equivalent to permanently removing sellable inventory.
	//
	// OUT_OF_ORDER handling can be layered into availability policy once the
	// maintenance domain owns authoritative outage periods.
	CountBaselineInventory(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomTypeID identifiers.ID,
	) (int, error)
}
