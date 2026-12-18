package reservations

import (
	"fmt"
	"strings"
	"time"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

const (
	resourceReservation = "reservation"

	operationReservationCreate = "reservations.create"

	operationReservationGet = "reservations.get"

	operationReservationList = "reservations.list"

	operationReservationUpdate = "reservations.update"

	operationReservationChangeStay = "reservations.change_stay"

	operationReservationConfirm = "reservations.confirm"

	operationReservationCancel = "reservations.cancel"

	operationReservationDelete = "reservations.delete"

	operationReservationAvailability = "reservations.availability"

	operationReservationPricing = "reservations.pricing"

	operationReservationInventory = "reservations.inventory"

	operationReservationTransaction = "reservations.transaction"

	operationReservationConsumption = "reservations.consumption"
)

// -------------------------------------------------------------------------
// Reservation Identity
// -------------------------------------------------------------------------

// ErrReservationNotFound reports a missing reservation.
func ErrReservationNotFound(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.NotFound(
		resourceReservation,
		id.String(),
	).WithOperation(
		operationReservationGet,
	)
}

// ErrReservationPropertyMismatch hides the existence of a reservation
// belonging to another property.
func ErrReservationPropertyMismatch() *apperrors.AppError {
	return apperrors.NotFound(
		resourceReservation,
		"",
	).WithOperation(
		operationReservationGet,
	)
}

// ErrConfirmationCodeAlreadyExists reports a duplicate confirmation code
// within one property.
func ErrConfirmationCodeAlreadyExists(
	propertyID identifiers.ID,
	code string,
) *apperrors.AppError {
	return apperrors.AlreadyExists(
		resourceReservation,
	).WithOperation(
		operationReservationCreate,
	).WithResource(
		resourceReservation,
	).WithResourceID(
		propertyID.String(),
	).WithDetails(
		map[string]any{
			"confirmation_code": fmt.Sprintf(
				"confirmation code %q already exists for this property",
				NormalizeConfirmationCode(code),
			),
		},
	)
}

// ErrExternalReferenceAlreadyExists reports duplicate external booking
// identity for one property/source.
func ErrExternalReferenceAlreadyExists(
	propertyID identifiers.ID,
	source Source,
	reference string,
) *apperrors.AppError {
	return apperrors.AlreadyExists(
		resourceReservation,
	).WithOperation(
		operationReservationCreate,
	).WithResource(
		resourceReservation,
	).WithResourceID(
		propertyID.String(),
	).WithDetails(
		map[string]any{
			"source": source.String(),

			"external_reference": strings.TrimSpace(reference),
		},
	)
}

// -------------------------------------------------------------------------
// Cross-Domain Identity
// -------------------------------------------------------------------------

// ErrRoomTypePropertyMismatch reports a room type outside the reservation's
// property.
func ErrRoomTypePropertyMismatch() *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"reservation and room type must belong to the same property",
	).WithOperation(
		operationReservationCreate,
	).WithResource(
		resourceReservation,
	)
}

// ErrRatePlanPropertyMismatch reports a rate plan outside the reservation's
// property.
func ErrRatePlanPropertyMismatch() *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"reservation and rate plan must belong to the same property",
	).WithOperation(
		operationReservationCreate,
	).WithResource(
		resourceReservation,
	)
}

// -------------------------------------------------------------------------
// Lifecycle
// -------------------------------------------------------------------------

// ErrInvalidReservationStatus reports an unsupported reservation status.
func ErrInvalidReservationStatus(
	status Status,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"reservation contains invalid fields",
		map[string]any{
			"status": fmt.Sprintf(
				"%q is not a supported reservation status",
				status,
			),
		},
	).WithOperation(
		operationReservationUpdate,
	).WithResource(
		resourceReservation,
	)
}

// ErrInvalidReservationTransition reports an illegal lifecycle transition.
func ErrInvalidReservationTransition(
	from Status,
	to Status,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		fmt.Sprintf(
			"reservation cannot transition from %s to %s",
			from,
			to,
		),
	).WithOperation(
		operationReservationUpdate,
	).WithResource(
		resourceReservation,
	).WithDetails(
		map[string]any{
			"current_status": from.String(),

			"requested_status": to.String(),
		},
	)
}

// ErrReservationAlreadyConfirmed reports a repeated confirmation.
func ErrReservationAlreadyConfirmed(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"reservation is already confirmed",
	).WithOperation(
		operationReservationConfirm,
	).WithResource(
		resourceReservation,
	).WithResourceID(
		id.String(),
	)
}

// ErrReservationAlreadyCancelled reports a repeated cancellation.
func ErrReservationAlreadyCancelled(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"reservation is already cancelled",
	).WithOperation(
		operationReservationCancel,
	).WithResource(
		resourceReservation,
	).WithResourceID(
		id.String(),
	)
}

// ErrReservationNotCancelled reports an operation requiring a previously
// cancelled reservation.
func ErrReservationNotCancelled(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"reservation is not cancelled",
	).WithOperation(
		operationReservationDelete,
	).WithResource(
		resourceReservation,
	).WithResourceID(
		id.String(),
	)
}

// ErrReservationDeleted reports an operation against a soft-deleted
// reservation.
func ErrReservationDeleted(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"reservation has been deleted",
	).WithOperation(
		operationReservationUpdate,
	).WithResource(
		resourceReservation,
	).WithResourceID(
		id.String(),
	)
}

// -------------------------------------------------------------------------
// Stay / Occupancy
// -------------------------------------------------------------------------

// ErrInvalidStay reports an invalid reservation date interval.
func ErrInvalidStay(
	stay Stay,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"reservation contains invalid fields",
		map[string]any{
			"stay": "check-out date must be after check-in date",

			"check_in": formatReservationDate(
				stay.CheckIn,
			),

			"check_out": formatReservationDate(
				stay.CheckOut,
			),
		},
	).WithOperation(
		operationReservationCreate,
	).WithResource(
		resourceReservation,
	)
}

// ErrInvalidOccupancy reports structurally invalid guest counts.
func ErrInvalidOccupancy(
	reason string,
) *apperrors.AppError {
	if reason == "" {
		reason = "guest occupancy is invalid"
	}

	return apperrors.ValidationFailed(
		"reservation contains invalid fields",
		map[string]any{
			"occupancy": reason,
		},
	).WithOperation(
		operationReservationCreate,
	).WithResource(
		resourceReservation,
	)
}

// ErrOccupancyExceedsRoomCapacity reports a guest composition that exceeds
// room-type capacity.
func ErrOccupancyExceedsRoomCapacity(
	roomTypeID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"reservation occupancy exceeds room type capacity",
	).WithOperation(
		operationReservationCreate,
	).WithResource(
		resourceReservation,
	).WithDetails(
		map[string]any{
			"room_type_id": roomTypeID.String(),
		},
	)
}

// ErrInvalidReservationUnits reports a nonpositive room-unit count.
func ErrInvalidReservationUnits(
	units int,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"reservation contains invalid fields",
		map[string]any{
			"units": fmt.Sprintf(
				"must be greater than zero; received %d",
				units,
			),
		},
	).WithOperation(
		operationReservationCreate,
	).WithResource(
		resourceReservation,
	)
}

// -------------------------------------------------------------------------
// Availability
// -------------------------------------------------------------------------

// ErrAvailabilityUnavailable reports a valid reservation request for which
// sufficient inventory is not available.
//
// Detailed availability rules remain owned by the availability domain.
func ErrAvailabilityUnavailable(
	roomTypeID identifiers.ID,
	stay Stay,
	units int,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"requested reservation inventory is not available",
	).WithOperation(
		operationReservationAvailability,
	).WithResource(
		resourceReservation,
	).WithDetails(
		map[string]any{
			"room_type_id": roomTypeID.String(),

			"check_in": formatReservationDate(
				stay.CheckIn,
			),

			"check_out": formatReservationDate(
				stay.CheckOut,
			),

			"units": units,
		},
	)
}

// ErrAvailabilityFailure wraps a failure from the availability dependency.
func ErrAvailabilityFailure(
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operationReservationAvailability,
	).WithResource(
		resourceReservation,
	)
}

// -------------------------------------------------------------------------
// Pricing
// -------------------------------------------------------------------------

// ErrPricingFailure wraps a failure while obtaining the reservation's pricing
// snapshot.
func ErrPricingFailure(
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operationReservationPricing,
	).WithResource(
		resourceReservation,
	)
}

// ErrPricingPropertyMismatch reports a pricing result for another property.
func ErrPricingPropertyMismatch() *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"pricing result does not belong to the reservation property",
	).WithOperation(
		operationReservationPricing,
	).WithResource(
		resourceReservation,
	)
}

// ErrPricingRoomTypeMismatch reports a pricing result for another room type.
func ErrPricingRoomTypeMismatch() *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"pricing result does not belong to the reservation room type",
	).WithOperation(
		operationReservationPricing,
	).WithResource(
		resourceReservation,
	)
}

// ErrPricingRatePlanMismatch reports a pricing result for another rate plan.
func ErrPricingRatePlanMismatch() *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"pricing result does not belong to the reservation rate plan",
	).WithOperation(
		operationReservationPricing,
	).WithResource(
		resourceReservation,
	)
}

// ErrPricingStayMismatch reports a nightly price snapshot that does not cover
// exactly the reservation stay.
func ErrPricingStayMismatch(
	stay Stay,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"pricing result does not exactly cover the reservation stay",
	).WithOperation(
		operationReservationPricing,
	).WithResource(
		resourceReservation,
	).WithDetails(
		map[string]any{
			"check_in": formatReservationDate(
				stay.CheckIn,
			),

			"check_out": formatReservationDate(
				stay.CheckOut,
			),
		},
	)
}

// ErrPricingCurrencyMismatch reports disagreement between the pricing result
// and reservation currency snapshot.
func ErrPricingCurrencyMismatch(
	expected string,
	actual string,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"reservation pricing currency is inconsistent",
	).WithOperation(
		operationReservationPricing,
	).WithResource(
		resourceReservation,
	).WithDetails(
		map[string]any{
			"expected_currency": NormalizeCurrency(expected),

			"actual_currency": NormalizeCurrency(actual),
		},
	)
}

// ErrPricingTotalMismatch reports disagreement between the reservation total
// and its nightly pricing snapshots.
func ErrPricingTotalMismatch() *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"reservation accommodation total does not match nightly pricing",
	).WithOperation(
		operationReservationPricing,
	).WithResource(
		resourceReservation,
	)
}

// ErrMissingPricingSnapshot reports an inventory-consuming reservation that
// does not have a complete immutable nightly pricing snapshot.
func ErrMissingPricingSnapshot(
	stay Stay,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"reservation requires a complete nightly pricing snapshot",
	).WithOperation(
		operationReservationPricing,
	).WithResource(
		resourceReservation,
	).WithDetails(
		map[string]any{
			"check_in": formatReservationDate(
				stay.CheckIn,
			),

			"check_out": formatReservationDate(
				stay.CheckOut,
			),
		},
	)
}

// -------------------------------------------------------------------------
// Inventory Consumption
// -------------------------------------------------------------------------

// ErrInventoryNightMismatch reports reservation-night rows that do not exactly
// represent the reservation stay.
func ErrInventoryNightMismatch(
	reservationID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"reservation inventory nights do not match the reservation stay",
	).WithOperation(
		operationReservationInventory,
	).WithResource(
		resourceReservation,
	).WithResourceID(
		reservationID.String(),
	)
}

// ErrInventoryUnitsMismatch reports dated inventory rows whose unit count does
// not match the reservation.
func ErrInventoryUnitsMismatch(
	reservationID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"reservation inventory units are inconsistent",
	).WithOperation(
		operationReservationInventory,
	).WithResource(
		resourceReservation,
	).WithResourceID(
		reservationID.String(),
	)
}

// ErrInventoryCommitConflict reports availability that changed before the
// reservation could atomically commit.
//
// This is intentionally different from normal "not available" because the
// caller may have just observed availability immediately before this
// concurrent conflict.
func ErrInventoryCommitConflict(
	roomTypeID identifiers.ID,
	stay Stay,
) *apperrors.AppError {
	return apperrors.Conflict(
		"reservation inventory changed before the booking could be committed",
	).WithOperation(
		operationReservationInventory,
	).WithResource(
		resourceReservation,
	).WithDetails(
		map[string]any{
			"room_type_id": roomTypeID.String(),

			"check_in": formatReservationDate(
				stay.CheckIn,
			),

			"check_out": formatReservationDate(
				stay.CheckOut,
			),
		},
	)
}

// ErrInvalidConsumptionState reports impossible inventory-consumption data
// discovered while implementing availability.ConsumptionSource.
func ErrInvalidConsumptionState(
	roomTypeID identifiers.ID,
	date time.Time,
	units int,
) *apperrors.AppError {
	return apperrors.Internal(
		fmt.Errorf(
			"invalid reservation consumption of %d units for room type %s on %s",
			units,
			roomTypeID.String(),
			formatReservationDate(date),
		),
	).WithOperation(
		operationReservationConsumption,
	).WithResource(
		resourceReservation,
	)
}

// -------------------------------------------------------------------------
// Cancellation
// -------------------------------------------------------------------------

// ErrCancellationReasonRequired can be used when policy requires an explicit
// reason for a particular cancellation workflow.
func ErrCancellationReasonRequired() *apperrors.AppError {
	return apperrors.ValidationFailed(
		"reservation cancellation contains invalid fields",
		map[string]any{
			"reason": "is required",
		},
	).WithOperation(
		operationReservationCancel,
	).WithResource(
		resourceReservation,
	)
}

// ErrReservationCannotCancel reports a lifecycle state that cannot be
// cancelled.
func ErrReservationCannotCancel(
	id identifiers.ID,
	status Status,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		fmt.Sprintf(
			"reservation in %s status cannot be cancelled",
			status,
		),
	).WithOperation(
		operationReservationCancel,
	).WithResource(
		resourceReservation,
	).WithResourceID(
		id.String(),
	)
}

// -------------------------------------------------------------------------
// Persistence / Transactions
// -------------------------------------------------------------------------

// ErrReservationPersistence wraps an unexpected repository failure.
func ErrReservationPersistence(
	operation string,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operation,
	).WithResource(
		resourceReservation,
	)
}

// ErrReservationTransaction wraps a failure beginning, committing, or rolling
// back an atomic reservation workflow.
func ErrReservationTransaction(
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operationReservationTransaction,
	).WithResource(
		resourceReservation,
	)
}

// ErrReservationConcurrency reports a serialization/locking conflict where
// the operation should be retried from a fresh authoritative state.
func ErrReservationConcurrency(
	err error,
) *apperrors.AppError {
	return apperrors.Conflict(
		"reservation could not be committed because concurrent inventory changed",
	).WithOperation(
		operationReservationTransaction,
	).WithResource(
		resourceReservation,
	).WithDetails(
		map[string]any{
			"retryable": true,
		},
	)
}

// -------------------------------------------------------------------------
// Helpers
// -------------------------------------------------------------------------

func formatReservationDate(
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
