package availability

import (
	"fmt"
	"time"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

const (
	resourceInventoryOverride = "room type inventory override"
	resourceRestriction       = "room type availability restriction"
	resourceAvailability      = "availability"

	operationOverrideCreate = "availability.override.create"
	operationOverrideGet    = "availability.override.get"
	operationOverrideUpdate = "availability.override.update"
	operationOverrideDelete = "availability.override.delete"
	operationOverrideList   = "availability.override.list"

	operationRestrictionCreate = "availability.restriction.create"
	operationRestrictionGet    = "availability.restriction.get"
	operationRestrictionUpdate = "availability.restriction.update"
	operationRestrictionDelete = "availability.restriction.delete"
	operationRestrictionList   = "availability.restriction.list"

	operationAvailabilityCheck = "availability.check"
	operationInventoryBaseline = "availability.inventory.baseline"
	operationConsumption       = "availability.consumption"
)

// -------------------------------------------------------------------------
// Inventory Override Errors
// -------------------------------------------------------------------------

// ErrInventoryOverrideNotFound reports a missing inventory override.
func ErrInventoryOverrideNotFound(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.NotFound(
		resourceInventoryOverride,
		id.String(),
	).WithOperation(
		operationOverrideGet,
	)
}

// ErrInventoryOverridePropertyMismatch hides an inventory override belonging to
// another property.
func ErrInventoryOverridePropertyMismatch() *apperrors.AppError {
	return apperrors.NotFound(
		resourceInventoryOverride,
		"",
	).WithOperation(
		operationOverrideGet,
	)
}

// ErrInventoryOverrideAlreadyExists reports duplicate configured inventory for
// the same property, room type, and calendar date.
func ErrInventoryOverrideAlreadyExists(
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	date time.Time,
) *apperrors.AppError {
	return apperrors.AlreadyExists(
		resourceInventoryOverride,
	).WithOperation(
		operationOverrideCreate,
	).WithResource(
		resourceInventoryOverride,
	).WithResourceID(
		propertyID.String(),
	).WithDetails(
		map[string]any{
			"room_type_id": roomTypeID.String(),
			"date":         formatAvailabilityDate(date),
		},
	)
}

// ErrInvalidSellableInventory reports a negative inventory override.
func ErrInvalidSellableInventory(
	value int,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"inventory override contains invalid fields",
		map[string]any{
			"sellable_inventory": fmt.Sprintf(
				"must not be negative; received %d",
				value,
			),
		},
	).WithOperation(
		operationOverrideUpdate,
	).WithResource(
		resourceInventoryOverride,
	)
}

// ErrInventoryExceedsPhysicalCapacity reports an override greater than the
// room type's current physical inventory.
//
// This is a service policy rather than merely a database constraint.
func ErrInventoryExceedsPhysicalCapacity(
	roomTypeID identifiers.ID,
	requested int,
	capacity int,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"sellable inventory exceeds physical room capacity",
	).WithOperation(
		operationOverrideUpdate,
	).WithResource(
		resourceInventoryOverride,
	).WithDetails(
		map[string]any{
			"room_type_id": roomTypeID.String(),
			"requested":    requested,
			"capacity":     capacity,
		},
	)
}

// ErrInventoryBelowConsumedCapacity reports an override that would reduce
// sellable inventory below inventory already committed.
//
// This becomes relevant once the reservations domain provides authoritative
// consumption.
func ErrInventoryBelowConsumedCapacity(
	roomTypeID identifiers.ID,
	date time.Time,
	requested int,
	consumed int,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"sellable inventory cannot be lower than committed inventory",
	).WithOperation(
		operationOverrideUpdate,
	).WithResource(
		resourceInventoryOverride,
	).WithDetails(
		map[string]any{
			"room_type_id": roomTypeID.String(),
			"date":         formatAvailabilityDate(date),
			"requested":    requested,
			"consumed":     consumed,
		},
	)
}

// ErrInventoryOverrideDeleted reports an operation against a soft-deleted
// override.
func ErrInventoryOverrideDeleted(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"inventory override has been deleted",
	).WithOperation(
		operationOverrideUpdate,
	).WithResource(
		resourceInventoryOverride,
	).WithResourceID(
		id.String(),
	)
}

// ErrInventoryOverridePersistence wraps an unexpected inventory-override
// persistence failure.
func ErrInventoryOverridePersistence(
	operation string,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operation,
	).WithResource(
		resourceInventoryOverride,
	)
}

// -------------------------------------------------------------------------
// Restriction Errors
// -------------------------------------------------------------------------

// ErrRestrictionNotFound reports a missing availability restriction.
func ErrRestrictionNotFound(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.NotFound(
		resourceRestriction,
		id.String(),
	).WithOperation(
		operationRestrictionGet,
	)
}

// ErrRestrictionPropertyMismatch hides a restriction belonging to another
// property.
func ErrRestrictionPropertyMismatch() *apperrors.AppError {
	return apperrors.NotFound(
		resourceRestriction,
		"",
	).WithOperation(
		operationRestrictionGet,
	)
}

// ErrRestrictionAlreadyExists reports the same restriction type being entered
// more than once for the same room type/date.
func ErrRestrictionAlreadyExists(
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	date time.Time,
	restrictionType RestrictionType,
) *apperrors.AppError {
	return apperrors.AlreadyExists(
		resourceRestriction,
	).WithOperation(
		operationRestrictionCreate,
	).WithResource(
		resourceRestriction,
	).WithResourceID(
		propertyID.String(),
	).WithDetails(
		map[string]any{
			"room_type_id": roomTypeID.String(),

			"date": formatAvailabilityDate(
				date,
			),

			"restriction_type": restrictionType.String(),
		},
	)
}

// ErrInvalidRestrictionType reports an unsupported restriction type.
func ErrInvalidRestrictionType(
	restrictionType RestrictionType,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"availability restriction contains invalid fields",
		map[string]any{
			"restriction_type": fmt.Sprintf(
				"%q is not a supported availability restriction",
				restrictionType,
			),
		},
	).WithOperation(
		operationRestrictionCreate,
	).WithResource(
		resourceRestriction,
	)
}

// ErrRestrictionDeleted reports an operation against a soft-deleted
// restriction.
func ErrRestrictionDeleted(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"availability restriction has been deleted",
	).WithOperation(
		operationRestrictionUpdate,
	).WithResource(
		resourceRestriction,
	).WithResourceID(
		id.String(),
	)
}

// ErrRestrictionPersistence wraps an unexpected restriction persistence
// failure.
func ErrRestrictionPersistence(
	operation string,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operation,
	).WithResource(
		resourceRestriction,
	)
}

// -------------------------------------------------------------------------
// Property / Room-Type Boundary Errors
// -------------------------------------------------------------------------

// ErrRoomTypePropertyMismatch reports availability configuration referencing a
// room type outside the requested property.
func ErrRoomTypePropertyMismatch() *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"availability configuration and room type must belong to the same property",
	).WithOperation(
		operationAvailabilityCheck,
	).WithResource(
		resourceAvailability,
	)
}

// ErrRoomTypeUnavailableForSale reports a room type that is not currently in a
// lifecycle state suitable for availability checks.
//
// Date inventory is not examined until the room type itself passes this
// prerequisite.
func ErrRoomTypeUnavailableForSale(
	roomTypeID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"room type is not active for sale",
	).WithOperation(
		operationAvailabilityCheck,
	).WithResource(
		resourceAvailability,
	).WithResourceID(
		roomTypeID.String(),
	)
}

// -------------------------------------------------------------------------
// Availability Query Errors
// -------------------------------------------------------------------------

// ErrInvalidStayPeriod reports an invalid [check-in, check-out) interval.
func ErrInvalidStayPeriod(
	period DatePeriod,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"availability request contains invalid fields",
		map[string]any{
			"stay": "check-out date must be after check-in date",

			"check_in": formatAvailabilityDate(
				period.StartDate,
			),

			"check_out": formatAvailabilityDate(
				period.EndDate,
			),
		},
	).WithOperation(
		operationAvailabilityCheck,
	).WithResource(
		resourceAvailability,
	)
}

// ErrInvalidGuestOccupancy reports malformed availability guest counts.
//
// Whether the room type actually supports the requested counts remains a rooms
// domain capacity check.
func ErrInvalidGuestOccupancy(
	reason string,
) *apperrors.AppError {
	if reason == "" {
		reason = "guest occupancy is invalid"
	}

	return apperrors.ValidationFailed(
		"availability request contains invalid fields",
		map[string]any{
			"occupancy": reason,
		},
	).WithOperation(
		operationAvailabilityCheck,
	).WithResource(
		resourceAvailability,
	)
}

// ErrGuestOccupancyExceedsCapacity reports that the requested guest
// composition does not fit the room type.
func ErrGuestOccupancyExceedsCapacity(
	roomTypeID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"guest occupancy exceeds room type capacity",
	).WithOperation(
		operationAvailabilityCheck,
	).WithResource(
		resourceAvailability,
	).WithDetails(
		map[string]any{
			"room_type_id": roomTypeID.String(),
		},
	)
}

// ErrInsufficientAvailability reports a stay that cannot currently be sold.
//
// The public search flow can often return Result{Available:false} rather than
// this error. This error is intended for workflows that require availability
// as a hard precondition, such as reservation creation.
func ErrInsufficientAvailability(
	roomTypeID identifiers.ID,
	period DatePeriod,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"insufficient room availability for the requested stay",
	).WithOperation(
		operationAvailabilityCheck,
	).WithResource(
		resourceAvailability,
	).WithDetails(
		map[string]any{
			"room_type_id": roomTypeID.String(),

			"check_in": formatAvailabilityDate(
				period.StartDate,
			),

			"check_out": formatAvailabilityDate(
				period.EndDate,
			),
		},
	)
}

// ErrClosedForSale reports a general CLOSED restriction.
func ErrClosedForSale(
	roomTypeID identifiers.ID,
	date time.Time,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"room type is closed for sale on the requested date",
	).WithOperation(
		operationAvailabilityCheck,
	).WithResource(
		resourceAvailability,
	).WithDetails(
		map[string]any{
			"room_type_id": roomTypeID.String(),
			"date":         formatAvailabilityDate(date),
		},
	)
}

// ErrClosedToArrival reports an arrival blocked by a CTA restriction.
func ErrClosedToArrival(
	roomTypeID identifiers.ID,
	date time.Time,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"room type is closed to arrival on the requested check-in date",
	).WithOperation(
		operationAvailabilityCheck,
	).WithResource(
		resourceAvailability,
	).WithDetails(
		map[string]any{
			"room_type_id": roomTypeID.String(),
			"date":         formatAvailabilityDate(date),
		},
	)
}

// ErrClosedToDeparture reports a departure blocked by a CTD restriction.
func ErrClosedToDeparture(
	roomTypeID identifiers.ID,
	date time.Time,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"room type is closed to departure on the requested check-out date",
	).WithOperation(
		operationAvailabilityCheck,
	).WithResource(
		resourceAvailability,
	).WithDetails(
		map[string]any{
			"room_type_id": roomTypeID.String(),
			"date":         formatAvailabilityDate(date),
		},
	)
}

// -------------------------------------------------------------------------
// Baseline / Consumption Errors
// -------------------------------------------------------------------------

// ErrInvalidBaselineInventory reports a negative physical-room inventory
// result.
//
// This indicates an internal consistency problem rather than bad client input.
func ErrInvalidBaselineInventory(
	roomTypeID identifiers.ID,
	value int,
) *apperrors.AppError {
	return apperrors.Internal(
		fmt.Errorf(
			"negative baseline inventory %d for room type %s",
			value,
			roomTypeID.String(),
		),
	).WithOperation(
		operationInventoryBaseline,
	).WithResource(
		resourceAvailability,
	)
}

// ErrInvalidConsumption reports invalid negative committed inventory returned
// by the reservation-consumption source.
func ErrInvalidConsumption(
	roomTypeID identifiers.ID,
	date time.Time,
	value int,
) *apperrors.AppError {
	return apperrors.Internal(
		fmt.Errorf(
			"negative consumed inventory %d for room type %s on %s",
			value,
			roomTypeID.String(),
			formatAvailabilityDate(date),
		),
	).WithOperation(
		operationConsumption,
	).WithResource(
		resourceAvailability,
	)
}

// ErrConsumptionFailure wraps a failure while obtaining authoritative
// reservation consumption.
func ErrConsumptionFailure(
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operationConsumption,
	).WithResource(
		resourceAvailability,
	)
}

// ErrAvailabilityPersistence represents an unexpected database/infrastructure
// failure while building an availability result.
func ErrAvailabilityPersistence(
	operation string,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operation,
	).WithResource(
		resourceAvailability,
	)
}

// -------------------------------------------------------------------------
// Helpers
// -------------------------------------------------------------------------

func formatAvailabilityDate(
	value time.Time,
) string {
	if value.IsZero() {
		return ""
	}

	return NormalizeDate(
		value,
	).Format(
		"2006-01-02",
	)
}
