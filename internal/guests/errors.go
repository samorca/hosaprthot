package guests

import (
	"fmt"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

const (
	resourceGuest = "guest"

	operationGuestCreate = "guests.create"

	operationGuestGet = "guests.get"

	operationGuestList = "guests.list"

	operationGuestUpdate = "guests.update"

	operationGuestDeactivate = "guests.deactivate"

	operationGuestReactivate = "guests.reactivate"

	operationGuestDelete = "guests.delete"

	operationGuestLookupEmail = "guests.lookup_email"

	operationGuestReservations = "guests.reservations"
)

// -------------------------------------------------------------------------
// Retrieval / Property Boundary
// -------------------------------------------------------------------------

// ErrNotFound reports a missing guest profile.
func ErrNotFound(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.NotFound(
		resourceGuest,
		id.String(),
	).WithOperation(
		operationGuestGet,
	)
}

// ErrPropertyMismatch hides the existence of a guest belonging to another
// property.
//
// Property-scoped APIs should generally return this rather than exposing that a
// valid guest identifier belongs to a different property.
func ErrPropertyMismatch() *apperrors.AppError {
	return apperrors.NotFound(
		resourceGuest,
		"",
	).WithOperation(
		operationGuestGet,
	)
}

// -------------------------------------------------------------------------
// Contact Identity Conflicts
// -------------------------------------------------------------------------

// ErrEmailAlreadyExists reports that another non-deleted guest profile in the
// same property already owns the normalized email address.
func ErrEmailAlreadyExists(
	propertyID identifiers.ID,
	email string,
) *apperrors.AppError {
	return apperrors.AlreadyExists(
		resourceGuest,
	).WithOperation(
		operationGuestCreate,
	).WithResource(
		resourceGuest,
	).WithResourceID(
		propertyID.String(),
	).WithDetails(
		map[string]any{
			"email": fmt.Sprintf(
				"guest email %q already exists for this property",
				NormalizeEmail(email),
			),
		},
	)
}

// ErrEmailConflictDuringUpdate reports an email collision while changing an
// existing guest.
//
// Keeping this separately named from creation makes service intent explicit,
// while both errors can still map to the same HTTP conflict semantics.
func ErrEmailConflictDuringUpdate(
	propertyID identifiers.ID,
	email string,
) *apperrors.AppError {
	return apperrors.AlreadyExists(
		resourceGuest,
	).WithOperation(
		operationGuestUpdate,
	).WithResource(
		resourceGuest,
	).WithResourceID(
		propertyID.String(),
	).WithDetails(
		map[string]any{
			"email": fmt.Sprintf(
				"guest email %q is already used by another profile in this property",
				NormalizeEmail(email),
			),
		},
	)
}

// -------------------------------------------------------------------------
// Lifecycle
// -------------------------------------------------------------------------

// ErrAlreadyDeactivated reports repeated profile deactivation.
func ErrAlreadyDeactivated(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"guest profile is already deactivated",
	).WithOperation(
		operationGuestDeactivate,
	).WithResource(
		resourceGuest,
	).WithResourceID(
		id.String(),
	)
}

// ErrNotDeactivated reports an attempt to reactivate a guest that is not
// currently deactivated.
func ErrNotDeactivated(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"guest profile is not deactivated",
	).WithOperation(
		operationGuestReactivate,
	).WithResource(
		resourceGuest,
	).WithResourceID(
		id.String(),
	)
}

// ErrDeleted reports an operation against a soft-deleted guest profile.
func ErrDeleted(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"guest profile has been deleted",
	).WithOperation(
		operationGuestUpdate,
	).WithResource(
		resourceGuest,
	).WithResourceID(
		id.String(),
	)
}

// ErrMustDeactivateBeforeDelete requires the explicit lifecycle:
//
//	active -> deactivated -> deleted
func ErrMustDeactivateBeforeDelete(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"guest profile must be deactivated before deletion",
	).WithOperation(
		operationGuestDelete,
	).WithResource(
		resourceGuest,
	).WithResourceID(
		id.String(),
	)
}

// -------------------------------------------------------------------------
// Reservation Relationships
// -------------------------------------------------------------------------

// ErrGuestInUse reports that the guest profile is still referenced by
// reservation records and cannot be removed according to the current
// administrative policy.
//
// Reservation snapshots remain independent, but guest_id is still a
// referential relationship that must be handled intentionally.
func ErrGuestInUse(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"guest profile is referenced by reservations",
	).WithOperation(
		operationGuestDelete,
	).WithResource(
		resourceGuest,
	).WithResourceID(
		id.String(),
	)
}

// ErrReservationRelationshipFailure reports an unexpected failure while
// checking whether a guest profile is referenced by reservations.
func ErrReservationRelationshipFailure(
	id identifiers.ID,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operationGuestReservations,
	).WithResource(
		resourceGuest,
	).WithResourceID(
		id.String(),
	)
}

// -------------------------------------------------------------------------
// Validation-Oriented Domain Errors
// -------------------------------------------------------------------------

// ErrInvalidIdentity reports malformed guest identity information.
//
// Most normal field validation will come from validation.go. This error exists
// for service/domain operations that need to reject an identity as one
// precondition.
func ErrInvalidIdentity(
	reason string,
) *apperrors.AppError {
	if reason == "" {
		reason = "guest identity is invalid"
	}

	return apperrors.ValidationFailed(
		"guest profile contains invalid fields",
		map[string]any{
			"identity": reason,
		},
	).WithOperation(
		operationGuestCreate,
	).WithResource(
		resourceGuest,
	)
}

// ErrInvalidContactIdentity reports malformed or unusable guest contact
// information.
func ErrInvalidContactIdentity(
	reason string,
) *apperrors.AppError {
	if reason == "" {
		reason = "guest contact information is invalid"
	}

	return apperrors.ValidationFailed(
		"guest profile contains invalid fields",
		map[string]any{
			"contact": reason,
		},
	).WithOperation(
		operationGuestCreate,
	).WithResource(
		resourceGuest,
	)
}

// ErrGuestMatchingAmbiguous reports that a contact-based lookup matched more
// than one plausible guest and therefore cannot safely select a profile.
//
// The initial email uniqueness rule should prevent ambiguity for normalized
// email matching. This remains useful if future matching also considers phone,
// imported data, or other contact attributes.
func ErrGuestMatchingAmbiguous() *apperrors.AppError {
	return apperrors.Conflict(
		"guest profile matching is ambiguous",
	).WithOperation(
		operationGuestLookupEmail,
	).WithResource(
		resourceGuest,
	)
}

// -------------------------------------------------------------------------
// Persistence
// -------------------------------------------------------------------------

// ErrPersistence wraps an unexpected guest repository/database failure.
func ErrPersistence(
	operation string,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operation,
	).WithResource(
		resourceGuest,
	)
}

// ErrCreatePersistence wraps an unexpected guest creation failure.
func ErrCreatePersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationGuestCreate,
		err,
	)
}

// ErrGetPersistence wraps an unexpected guest retrieval failure.
func ErrGetPersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationGuestGet,
		err,
	)
}

// ErrListPersistence wraps an unexpected guest listing failure.
func ErrListPersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationGuestList,
		err,
	)
}

// ErrUpdatePersistence wraps an unexpected guest update failure.
func ErrUpdatePersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationGuestUpdate,
		err,
	)
}

// ErrDeactivatePersistence wraps an unexpected profile-deactivation failure.
func ErrDeactivatePersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationGuestDeactivate,
		err,
	)
}

// ErrReactivatePersistence wraps an unexpected profile-reactivation failure.
func ErrReactivatePersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationGuestReactivate,
		err,
	)
}

// ErrDeletePersistence wraps an unexpected guest soft-deletion failure.
func ErrDeletePersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationGuestDelete,
		err,
	)
}
