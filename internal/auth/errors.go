package auth

import (
	"fmt"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

const (
	resourceSession = "session"

	operationLogin              = "auth.login"
	operationLogout             = "auth.logout"
	operationRefresh            = "auth.refresh"
	operationAuthenticate       = "auth.authenticate"
	operationSessionCreate      = "auth.session.create"
	operationSessionGet         = "auth.session.get"
	operationSessionRevoke      = "auth.session.revoke"
	operationSessionList        = "auth.session.list"
	operationPasswordChange     = "auth.password.change"
	operationPasswordReset      = "auth.password.reset"
	operationPasswordResetStart = "auth.password.reset.request"
)

// ErrInvalidCredentials is intentionally generic.
//
// It must be used for externally visible login failures where distinguishing
// between an unknown account and an incorrect password would enable account
// enumeration.
func ErrInvalidCredentials() *apperrors.AppError {
	return apperrors.Unauthenticated(
		"invalid email or password",
	).WithOperation(
		operationLogin,
	)
}

// ErrAuthenticationRequired indicates that a protected operation has no valid
// authenticated principal.
func ErrAuthenticationRequired() *apperrors.AppError {
	return apperrors.Unauthenticated(
		"authentication is required",
	).WithOperation(
		operationAuthenticate,
	)
}

// ErrInvalidAccessToken indicates that an access credential cannot be
// accepted.
//
// Keep the public response generic. The underlying token parsing/verification
// failure belongs in internal logs if needed.
func ErrInvalidAccessToken() *apperrors.AppError {
	return apperrors.Unauthenticated(
		"authentication credentials are invalid",
	).WithOperation(
		operationAuthenticate,
	)
}

// ErrAccessTokenExpired indicates that the access credential has expired.
func ErrAccessTokenExpired() *apperrors.AppError {
	return apperrors.Unauthenticated(
		"authentication credentials have expired",
	).WithOperation(
		operationAuthenticate,
	)
}

// ErrInvalidRefreshToken indicates that a refresh credential cannot be
// accepted.
//
// This intentionally does not distinguish malformed, unknown, mismatched, or
// otherwise invalid refresh credentials.
func ErrInvalidRefreshToken() *apperrors.AppError {
	return apperrors.Unauthenticated(
		"refresh credentials are invalid",
	).WithOperation(
		operationRefresh,
	)
}

// ErrRefreshTokenExpired indicates that the refresh credential or associated
// session has expired.
func ErrRefreshTokenExpired() *apperrors.AppError {
	return apperrors.Unauthenticated(
		"refresh credentials have expired",
	).WithOperation(
		operationRefresh,
	)
}

// ErrSessionNotFound is intended primarily for authenticated administrative
// session-management operations.
//
// Login and refresh flows should generally prefer generic credential failures
// rather than exposing whether a session identifier exists.
func ErrSessionNotFound(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.NotFound(
		resourceSession,
		id.String(),
	).WithOperation(
		operationSessionGet,
	)
}

// ErrSessionRevoked reports a session that is no longer authorized for use.
//
// This can be used internally by authentication middleware. Public callers
// should receive only an authentication failure.
func ErrSessionRevoked(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.Unauthenticated(
		"authentication session is no longer valid",
	).WithOperation(
		operationAuthenticate,
	).WithResource(
		resourceSession,
	).WithResourceID(
		id.String(),
	)
}

// ErrSessionExpired reports that the session has reached its expiry time.
func ErrSessionExpired(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.Unauthenticated(
		"authentication session has expired",
	).WithOperation(
		operationAuthenticate,
	).WithResource(
		resourceSession,
	).WithResourceID(
		id.String(),
	)
}

// ErrSessionUnavailable reports a session that exists but cannot currently be
// used.
//
// This avoids leaking unnecessary internal lifecycle detail.
func ErrSessionUnavailable(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.Unauthenticated(
		"authentication session is not available",
	).WithOperation(
		operationAuthenticate,
	).WithResource(
		resourceSession,
	).WithResourceID(
		id.String(),
	)
}

// ErrAccountUnavailable is deliberately generic.
//
// Login handlers should not reveal whether the underlying reason is:
//
//   - disabled account
//   - suspended account
//   - account lifecycle lock
//   - temporary authentication lock
//   - deactivation
//
// Where enumeration resistance is required, callers may further collapse this
// into ErrInvalidCredentials.
func ErrAccountUnavailable() *apperrors.AppError {
	return apperrors.Unauthenticated(
		"account is not available for authentication",
	).WithOperation(
		operationLogin,
	)
}

// ErrPasswordMismatch is used for an authenticated password-change operation
// where the caller is already known.
//
// It must not be used by the public login operation.
func ErrPasswordMismatch() *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"current password is incorrect",
	).WithOperation(
		operationPasswordChange,
	)
}

// ErrPasswordUnacceptable reports that a proposed new password does not meet
// the authentication policy.
//
// Specific field-level policy failures should normally be returned through the
// validation layer rather than exposing internal hashing details.
func ErrPasswordUnacceptable(
	message string,
) *apperrors.AppError {
	if message == "" {
		message = "new password does not meet password requirements"
	}

	return apperrors.ValidationFailed(
		"password validation failed",
		map[string]any{
			"new_password": message,
		},
	).WithOperation(
		operationPasswordChange,
	)
}

// ErrPasswordReuse reports that password policy prevents reuse of a previous
// credential.
//
// We may only use this if password-history functionality is actually
// implemented later.
func ErrPasswordReuse() *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"new password cannot reuse a previous password",
	).WithOperation(
		operationPasswordChange,
	)
}

// ErrInvalidResetToken reports an unusable password-reset credential.
//
// The same public failure should cover unknown, malformed, consumed, and
// otherwise invalid reset credentials where practical.
func ErrInvalidResetToken() *apperrors.AppError {
	return apperrors.Unauthenticated(
		"password reset credentials are invalid",
	).WithOperation(
		operationPasswordReset,
	)
}

// ErrResetTokenExpired reports an expired password-reset credential.
func ErrResetTokenExpired() *apperrors.AppError {
	return apperrors.Unauthenticated(
		"password reset credentials have expired",
	).WithOperation(
		operationPasswordReset,
	)
}

// ErrSessionInvalidTransition reports an illegal persistent session lifecycle
// transition.
func ErrSessionInvalidTransition(
	from SessionStatus,
	to SessionStatus,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		fmt.Sprintf(
			"session cannot transition from %s to %s",
			from,
			to,
		),
	).WithOperation(
		operationSessionRevoke,
	).WithResource(
		resourceSession,
	).WithDetails(
		map[string]any{
			"current_status":   from.String(),
			"requested_status": to.String(),
		},
	)
}

// ErrPersistence converts an unexpected authentication persistence failure
// into a safe INTERNAL application error.
//
// The original database error remains available through the wrapped error
// chain for internal structured logging.
func ErrPersistence(
	operation string,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operation,
	)
}

// ErrTokenGeneration converts a failure while generating authentication
// credentials into a safe internal error.
func ErrTokenGeneration(
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		"auth.token.generate",
	)
}

// ErrTokenSigning converts a token-signing failure into a safe internal error.
func ErrTokenSigning(
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		"auth.token.sign",
	)
}

// ErrTokenVerification converts an internal token verification failure.
//
// External callers should normally receive ErrInvalidAccessToken or
// ErrInvalidRefreshToken instead of this lower-level error.
func ErrTokenVerification(
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		"auth.token.verify",
	)
}
