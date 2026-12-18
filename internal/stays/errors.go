package stays

import (
	"fmt"
	"time"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

const (
	resourceStay = "stay"

	operationStayCreate = "stays.create"

	operationStayGet = "stays.get"

	operationStayList = "stays.list"

	operationStayUpdate = "stays.update"

	operationStayAssignRoom = "stays.assign_room"

	operationStayCheckIn = "stays.check_in"

	operationStayCheckOut = "stays.check_out"

	operationStayDelete = "stays.delete"

	operationStayReservation = "stays.reservation"

	operationStayRoom = "stays.room"
)

// -------------------------------------------------------------------------
// Retrieval / Property Boundary
// -------------------------------------------------------------------------

// ErrNotFound reports a missing stay.
func ErrNotFound(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.NotFound(
		resourceStay,
		id.String(),
	).WithOperation(
		operationStayGet,
	)
}

// ErrPropertyMismatch hides a stay belonging to another property.
func ErrPropertyMismatch() *apperrors.AppError {
	return apperrors.NotFound(
		resourceStay,
		"",
	).WithOperation(
		operationStayGet,
	)
}

// -------------------------------------------------------------------------
// Reservation Relationship
// -------------------------------------------------------------------------

// ErrReservationPropertyMismatch reports a reservation outside the requested
// property boundary.
func ErrReservationPropertyMismatch() *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"stay and reservation must belong to the same property",
	).WithOperation(
		operationStayReservation,
	).WithResource(
		resourceStay,
	)
}

// ErrReservationNotConfirmed reports an attempt to create/check in a stay from
// a reservation that is not confirmed.
func ErrReservationNotConfirmed(
	reservationID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"reservation must be confirmed before the stay can be checked in",
	).WithOperation(
		operationStayReservation,
	).WithResource(
		resourceStay,
	).WithDetails(
		map[string]any{
			"reservation_id": reservationID.String(),
		},
	)
}

// ErrReservationCancelled reports an attempt to use a cancelled reservation
// for an operational stay.
func ErrReservationCancelled(
	reservationID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"cancelled reservation cannot be used for an operational stay",
	).WithOperation(
		operationStayReservation,
	).WithResource(
		resourceStay,
	).WithDetails(
		map[string]any{
			"reservation_id": reservationID.String(),
		},
	)
}

// ErrStayAlreadyExistsForReservation prevents creating multiple active stay
// records for the same reservation.
func ErrStayAlreadyExistsForReservation(
	reservationID identifiers.ID,
) *apperrors.AppError {
	return apperrors.AlreadyExists(
		resourceStay,
	).WithOperation(
		operationStayCreate,
	).WithResource(
		resourceStay,
	).WithResourceID(
		reservationID.String(),
	).WithDetails(
		map[string]any{
			"reservation_id": reservationID.String(),
		},
	)
}

// ErrReservationStayMismatch reports stay dates or room-type identity that no
// longer agree with the reservation from which the stay was created.
func ErrReservationStayMismatch(
	reservationID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"stay does not match the reservation booking details",
	).WithOperation(
		operationStayReservation,
	).WithResource(
		resourceStay,
	).WithDetails(
		map[string]any{
			"reservation_id": reservationID.String(),
		},
	)
}

// -------------------------------------------------------------------------
// Physical Room Assignment
// -------------------------------------------------------------------------

// ErrRoomRequired reports that check-in requires an assigned physical room.
func ErrRoomRequired(
	stayID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"a physical room must be assigned before check-in",
	).WithOperation(
		operationStayCheckIn,
	).WithResource(
		resourceStay,
	).WithResourceID(
		stayID.String(),
	)
}

// ErrRoomPropertyMismatch reports a physical room from another property.
func ErrRoomPropertyMismatch() *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"assigned room must belong to the stay property",
	).WithOperation(
		operationStayRoom,
	).WithResource(
		resourceStay,
	)
}

// ErrRoomTypeMismatch reports a physical room whose room type differs from the
// room type booked by the reservation.
func ErrRoomTypeMismatch(
	roomID identifiers.ID,
	roomTypeID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"assigned room does not match the reserved room type",
	).WithOperation(
		operationStayRoom,
	).WithResource(
		resourceStay,
	).WithDetails(
		map[string]any{
			"room_id": roomID.String(),

			"required_room_type_id": roomTypeID.String(),
		},
	)
}

// ErrRoomUnavailable reports a room that cannot currently be assigned for
// occupancy.
func ErrRoomUnavailable(
	roomID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"physical room is not available for occupancy",
	).WithOperation(
		operationStayRoom,
	).WithResource(
		resourceStay,
	).WithDetails(
		map[string]any{
			"room_id": roomID.String(),
		},
	)
}

// ErrRoomAlreadyOccupied reports concurrent or existing occupancy of the same
// physical room by another checked-in stay.
func ErrRoomAlreadyOccupied(
	roomID identifiers.ID,
) *apperrors.AppError {
	return apperrors.Conflict(
		"physical room is already occupied by another stay",
	).WithOperation(
		operationStayAssignRoom,
	).WithResource(
		resourceStay,
	).WithDetails(
		map[string]any{
			"room_id": roomID.String(),
		},
	)
}

// ErrRoomAssignmentConflict reports that the stay already has a different
// room assigned.
func ErrRoomAssignmentConflict(
	stayID identifiers.ID,
	currentRoomID identifiers.ID,
	requestedRoomID identifiers.ID,
) *apperrors.AppError {
	return apperrors.Conflict(
		"stay already has a different physical room assigned",
	).WithOperation(
		operationStayAssignRoom,
	).WithResource(
		resourceStay,
	).WithResourceID(
		stayID.String(),
	).WithDetails(
		map[string]any{
			"current_room_id": currentRoomID.String(),

			"requested_room_id": requestedRoomID.String(),
		},
	)
}

// -------------------------------------------------------------------------
// Lifecycle
// -------------------------------------------------------------------------

// ErrInvalidStatus reports an unsupported stay lifecycle status.
func ErrInvalidStatus(
	status Status,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"stay contains invalid fields",
		map[string]any{
			"status": fmt.Sprintf(
				"%q is not a supported stay status",
				status,
			),
		},
	).WithOperation(
		operationStayUpdate,
	).WithResource(
		resourceStay,
	)
}

// ErrInvalidTransition reports an illegal stay lifecycle transition.
func ErrInvalidTransition(
	from Status,
	to Status,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		fmt.Sprintf(
			"stay cannot transition from %s to %s",
			from,
			to,
		),
	).WithOperation(
		operationStayUpdate,
	).WithResource(
		resourceStay,
	).WithDetails(
		map[string]any{
			"current_status": from.String(),

			"requested_status": to.String(),
		},
	)
}

// ErrDeleted reports an operation against a soft-deleted stay.
func ErrDeleted(
	stayID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"stay has been deleted",
	).WithOperation(
		operationStayUpdate,
	).WithResource(
		resourceStay,
	).WithResourceID(
		stayID.String(),
	)
}

// ErrMustCheckOutBeforeDelete requires operational completion before
// administrative deletion.
func ErrMustCheckOutBeforeDelete(
	stayID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"stay must be checked out before deletion",
	).WithOperation(
		operationStayDelete,
	).WithResource(
		resourceStay,
	).WithResourceID(
		stayID.String(),
	)
}

// -------------------------------------------------------------------------
// Check-In
// -------------------------------------------------------------------------

// ErrAlreadyCheckedIn reports repeated check-in.
func ErrAlreadyCheckedIn(
	stayID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"stay is already checked in",
	).WithOperation(
		operationStayCheckIn,
	).WithResource(
		resourceStay,
	).WithResourceID(
		stayID.String(),
	)
}

// ErrAlreadyCheckedOut reports an operation against a completed stay.
func ErrAlreadyCheckedOut(
	stayID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"stay is already checked out",
	).WithOperation(
		operationStayCheckOut,
	).WithResource(
		resourceStay,
	).WithResourceID(
		stayID.String(),
	)
}

// ErrCannotCheckIn reports a lifecycle state that cannot be checked in.
func ErrCannotCheckIn(
	stayID identifiers.ID,
	status Status,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		fmt.Sprintf(
			"stay in %s status cannot be checked in",
			status,
		),
	).WithOperation(
		operationStayCheckIn,
	).WithResource(
		resourceStay,
	).WithResourceID(
		stayID.String(),
	)
}

// ErrCheckInBeforeAllowedDate reports an attempted check-in before the
// configured operational policy allows it.
//
// The service will decide the actual date/time policy.
func ErrCheckInBeforeAllowedDate(
	stayID identifiers.ID,
	scheduled time.Time,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"stay cannot be checked in before the allowed check-in date",
	).WithOperation(
		operationStayCheckIn,
	).WithResource(
		resourceStay,
	).WithResourceID(
		stayID.String(),
	).WithDetails(
		map[string]any{
			"scheduled_check_in": formatStayDate(scheduled),
		},
	)
}

// -------------------------------------------------------------------------
// Check-Out
// -------------------------------------------------------------------------

// ErrNotCheckedIn reports checkout attempted before check-in.
func ErrNotCheckedIn(
	stayID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"stay must be checked in before checkout",
	).WithOperation(
		operationStayCheckOut,
	).WithResource(
		resourceStay,
	).WithResourceID(
		stayID.String(),
	)
}

// ErrCannotCheckOut reports a lifecycle state that cannot be checked out.
func ErrCannotCheckOut(
	stayID identifiers.ID,
	status Status,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		fmt.Sprintf(
			"stay in %s status cannot be checked out",
			status,
		),
	).WithOperation(
		operationStayCheckOut,
	).WithResource(
		resourceStay,
	).WithResourceID(
		stayID.String(),
	)
}

// ErrCheckoutBeforeCheckIn protects impossible operational timestamps.
func ErrCheckoutBeforeCheckIn(
	stayID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"checkout time cannot be before check-in time",
	).WithOperation(
		operationStayCheckOut,
	).WithResource(
		resourceStay,
	).WithResourceID(
		stayID.String(),
	)
}

// -------------------------------------------------------------------------
// Scheduled Stay
// -------------------------------------------------------------------------

// ErrInvalidScheduledPeriod reports invalid scheduled hotel dates.
func ErrInvalidScheduledPeriod(
	period CalendarPeriod,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"stay contains invalid scheduled dates",
		map[string]any{
			"scheduled_check_in": formatStayDate(
				period.StartDate,
			),

			"scheduled_check_out": formatStayDate(
				period.EndDate,
			),

			"period": "scheduled check-out must be after scheduled check-in",
		},
	).WithOperation(
		operationStayCreate,
	).WithResource(
		resourceStay,
	)
}

// -------------------------------------------------------------------------
// Guest Relationship
// -------------------------------------------------------------------------

// ErrGuestPropertyMismatch reports a reusable guest profile from another
// property.
func ErrGuestPropertyMismatch() *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"guest profile and stay must belong to the same property",
	).WithOperation(
		operationStayUpdate,
	).WithResource(
		resourceStay,
	)
}

// ErrGuestUnavailable reports a deleted or otherwise unusable guest profile.
func ErrGuestUnavailable(
	guestID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"guest profile is not available for this stay",
	).WithOperation(
		operationStayUpdate,
	).WithResource(
		resourceStay,
	).WithDetails(
		map[string]any{
			"guest_id": guestID.String(),
		},
	)
}

// -------------------------------------------------------------------------
// Persistence
// -------------------------------------------------------------------------

// ErrPersistence wraps an unexpected stay persistence/database failure.
func ErrPersistence(
	operation string,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operation,
	).WithResource(
		resourceStay,
	)
}

// ErrCreatePersistence wraps stay creation failure.
func ErrCreatePersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationStayCreate,
		err,
	)
}

// ErrGetPersistence wraps stay retrieval failure.
func ErrGetPersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationStayGet,
		err,
	)
}

// ErrListPersistence wraps stay-listing failure.
func ErrListPersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationStayList,
		err,
	)
}

// ErrUpdatePersistence wraps metadata update failure.
func ErrUpdatePersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationStayUpdate,
		err,
	)
}

// ErrAssignRoomPersistence wraps room-assignment persistence failure.
func ErrAssignRoomPersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationStayAssignRoom,
		err,
	)
}

// ErrCheckInPersistence wraps check-in persistence failure.
func ErrCheckInPersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationStayCheckIn,
		err,
	)
}

// ErrCheckOutPersistence wraps checkout persistence failure.
func ErrCheckOutPersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationStayCheckOut,
		err,
	)
}

// ErrDeletePersistence wraps administrative soft-deletion failure.
func ErrDeletePersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationStayDelete,
		err,
	)
}

// -------------------------------------------------------------------------
// Helpers
// -------------------------------------------------------------------------

func formatStayDate(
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
