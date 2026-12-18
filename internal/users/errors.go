package users

import (
	"fmt"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

const (
	resourceUser = "user"

	operationUserCreate     = "users.create"
	operationUserGet        = "users.get"
	operationUserUpdate     = "users.update"
	operationUserDeactivate = "users.deactivate"
	operationUserEnable     = "users.enable"
	operationUserDisable    = "users.disable"
	operationUserSuspend    = "users.suspend"
	operationUserDelete     = "users.delete"
)

// ErrNotFound returns the canonical user-not-found error.
//
// The internal user ID may be included because this error is intended for
// staff/admin APIs. Guest-facing APIs should not expose staff identifiers
// unnecessarily.
func ErrNotFound(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.NotFound(
		resourceUser,
		id.String(),
	).WithOperation(
		operationUserGet,
	)
}

// ErrEmailAlreadyExists reports that another account already owns the email
// address.
//
// The email address is deliberately not placed into the public error message
// or details. Authentication-related endpoints should avoid unnecessary
// account enumeration.
func ErrEmailAlreadyExists() *apperrors.AppError {
	return apperrors.AlreadyExists(
		resourceUser,
	).WithOperation(
		operationUserCreate,
	).WithDetails(
		map[string]any{
			"email": "an account with this email address already exists",
		},
	)
}

// ErrInvalidStatus reports an unsupported account status.
func ErrInvalidStatus(
	status Status,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"user contains invalid fields",
		map[string]any{
			"status": fmt.Sprintf(
				"%q is not a supported user status",
				status,
			),
		},
	).WithOperation(
		operationUserUpdate,
	).WithResource(
		resourceUser,
	)
}

// ErrInvalidTransition reports that an account lifecycle transition is not
// allowed.
//
// Examples:
//
//	DISABLED -> LOCKED
//	SUSPENDED -> INVITED
//
// The service layer decides which transitions are actually legal.
func ErrInvalidTransition(
	from Status,
	to Status,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		fmt.Sprintf(
			"user cannot transition from %s to %s",
			from,
			to,
		),
	).WithOperation(
		operationUserUpdate,
	).WithResource(
		resourceUser,
	).WithDetails(
		map[string]any{
			"current_status":   from.String(),
			"requested_status": to.String(),
		},
	)
}

// ErrAlreadyDeactivated reports an attempt to deactivate an account that is
// already deactivated.
func ErrAlreadyDeactivated(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"user is already deactivated",
	).WithOperation(
		operationUserDeactivate,
	).WithResource(
		resourceUser,
	).WithResourceID(
		id.String(),
	)
}

// ErrDeleted reports an operation that cannot be performed because the user
// has already been soft deleted.
func ErrDeleted(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"user account has been deleted",
	).WithOperation(
		operationUserUpdate,
	).WithResource(
		resourceUser,
	).WithResourceID(
		id.String(),
	)
}

// ErrCannotEnable reports that the current account state cannot be enabled.
func ErrCannotEnable(
	id identifiers.ID,
	status Status,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"user cannot be enabled from its current state",
	).WithOperation(
		operationUserEnable,
	).WithResource(
		resourceUser,
	).WithResourceID(
		id.String(),
	).WithDetails(
		map[string]any{
			"current_status": status.String(),
		},
	)
}

// ErrCannotDisable reports that the account cannot currently be disabled.
func ErrCannotDisable(
	id identifiers.ID,
	status Status,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"user cannot be disabled from its current state",
	).WithOperation(
		operationUserDisable,
	).WithResource(
		resourceUser,
	).WithResourceID(
		id.String(),
	).WithDetails(
		map[string]any{
			"current_status": status.String(),
		},
	)
}

// ErrCannotSuspend reports that the account cannot currently be suspended.
func ErrCannotSuspend(
	id identifiers.ID,
	status Status,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"user cannot be suspended from its current state",
	).WithOperation(
		operationUserSuspend,
	).WithResource(
		resourceUser,
	).WithResourceID(
		id.String(),
	).WithDetails(
		map[string]any{
			"current_status": status.String(),
		},
	)
}

// ErrCannotDelete reports that the user's current state does not allow
// deletion.
func ErrCannotDelete(
	id identifiers.ID,
	status Status,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"user cannot be deleted from its current state",
	).WithOperation(
		operationUserDelete,
	).WithResource(
		resourceUser,
	).WithResourceID(
		id.String(),
	).WithDetails(
		map[string]any{
			"current_status": status.String(),
		},
	)
}

// ErrPersistence converts an unexpected persistence failure into a safe
// internal application error.
//
// The original database error remains available through errors.Unwrap for
// structured internal logging but is never exposed through the public message.
func ErrPersistence(
	operation string,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operation,
	).WithResource(
		resourceUser,
	)
}
