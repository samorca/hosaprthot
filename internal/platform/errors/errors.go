package errors

import (
	"errors"
	"fmt"
)

// Code is a stable machine-readable application error code.
//
// These values may be returned by the API, so avoid changing existing codes
// after clients begin depending on them.
type Code string

const (
	CodeInvalidArgument    Code = "INVALID_ARGUMENT"
	CodeValidationFailed   Code = "VALIDATION_FAILED"
	CodeUnauthenticated    Code = "UNAUTHENTICATED"
	CodeForbidden          Code = "FORBIDDEN"
	CodeNotFound           Code = "NOT_FOUND"
	CodeConflict           Code = "CONFLICT"
	CodeAlreadyExists      Code = "ALREADY_EXISTS"
	CodePreconditionFailed Code = "PRECONDITION_FAILED"
	CodeRateLimited        Code = "RATE_LIMITED"
	CodeUnavailable        Code = "UNAVAILABLE"
	CodeInternal           Code = "INTERNAL"
)

// AppError represents an application-level failure.
//
// Message is safe to expose to API clients.
//
// Err contains the underlying internal error and must not automatically be
// exposed in an HTTP response.
//
// Details contains optional structured client-safe information such as field
// validation failures.
type AppError struct {
	Code       Code
	Message    string
	Operation  string
	Resource   string
	ResourceID string
	Details    map[string]any
	Err        error
}

// Error implements the error interface.
//
// It intentionally returns the client-safe message rather than exposing the
// wrapped internal error.
func (e *AppError) Error() string {
	if e == nil {
		return ""
	}

	if e.Message != "" {
		return e.Message
	}

	return string(e.Code)
}

// Unwrap allows errors.Is and errors.As to inspect the underlying cause.
func (e *AppError) Unwrap() error {
	if e == nil {
		return nil
	}

	return e.Err
}

// WithOperation records the application operation that failed.
//
// Example:
//
//	"reservations.create"
//	"payments.refund"
//	"stays.check_in"
func (e *AppError) WithOperation(operation string) *AppError {
	if e == nil {
		return nil
	}

	clone := e.clone()
	clone.Operation = operation

	return clone
}

// WithResource identifies the type of resource involved in the failure.
func (e *AppError) WithResource(resource string) *AppError {
	if e == nil {
		return nil
	}

	clone := e.clone()
	clone.Resource = resource

	return clone
}

// WithResourceID identifies a specific resource involved in the failure.
func (e *AppError) WithResourceID(resourceID string) *AppError {
	if e == nil {
		return nil
	}

	clone := e.clone()
	clone.ResourceID = resourceID

	return clone
}

// WithDetails adds structured, client-safe details.
//
// Do not place secrets, authentication credentials, raw payment data,
// database errors, or unnecessary personal information here.
func (e *AppError) WithDetails(details map[string]any) *AppError {
	if e == nil {
		return nil
	}

	clone := e.clone()

	if details == nil {
		clone.Details = nil
		return clone
	}

	clone.Details = make(map[string]any, len(details))

	for key, value := range details {
		clone.Details[key] = value
	}

	return clone
}

// WithCause attaches an internal error.
//
// The underlying cause is available to logs and errors.Is/errors.As, but must
// not automatically be serialized into public API responses.
func (e *AppError) WithCause(err error) *AppError {
	if e == nil {
		return nil
	}

	clone := e.clone()
	clone.Err = err

	return clone
}

func (e *AppError) clone() *AppError {
	clone := *e

	if e.Details != nil {
		clone.Details = make(map[string]any, len(e.Details))

		for key, value := range e.Details {
			clone.Details[key] = value
		}
	}

	return &clone
}

// New creates an application error with a stable code and safe message.
func New(code Code, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
	}
}

// Wrap creates an application error while preserving its internal cause.
func Wrap(err error, code Code, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// InvalidArgument indicates malformed or semantically invalid input.
func InvalidArgument(message string) *AppError {
	return New(CodeInvalidArgument, message)
}

// ValidationFailed indicates one or more validation failures.
func ValidationFailed(
	message string,
	details map[string]any,
) *AppError {
	return New(CodeValidationFailed, message).
		WithDetails(details)
}

// Unauthenticated indicates that valid authentication is required.
func Unauthenticated(message string) *AppError {
	return New(CodeUnauthenticated, message)
}

// Forbidden indicates that the authenticated actor does not have permission
// to perform the requested operation.
func Forbidden(message string) *AppError {
	return New(CodeForbidden, message)
}

// NotFound indicates that a requested resource could not be found.
func NotFound(resource, resourceID string) *AppError {
	message := "resource not found"

	if resource != "" {
		message = fmt.Sprintf("%s not found", resource)
	}

	return New(CodeNotFound, message).
		WithResource(resource).
		WithResourceID(resourceID)
}

// Conflict indicates that an operation conflicts with current system state.
//
// Hotel-specific examples include:
//   - overlapping reservation inventory
//   - assigning an unavailable room
//   - conflicting state transitions
func Conflict(message string) *AppError {
	return New(CodeConflict, message)
}

// AlreadyExists indicates that creation would violate a uniqueness rule.
func AlreadyExists(resource string) *AppError {
	message := "resource already exists"

	if resource != "" {
		message = fmt.Sprintf("%s already exists", resource)
	}

	return New(CodeAlreadyExists, message).
		WithResource(resource)
}

// PreconditionFailed indicates that the resource exists but is not currently
// in a state that permits the requested operation.
//
// Examples:
//   - checking in a cancelled reservation
//   - checking out a reservation that is not checked in
//   - marking an out-of-service room as occupied
func PreconditionFailed(message string) *AppError {
	return New(CodePreconditionFailed, message)
}

// RateLimited indicates that the caller exceeded an applicable request limit.
func RateLimited(message string) *AppError {
	return New(CodeRateLimited, message)
}

// Unavailable indicates a temporarily unavailable dependency or service.
func Unavailable(message string) *AppError {
	return New(CodeUnavailable, message)
}

// Internal returns a generic internal application error.
//
// Public responses should retain a generic message while detailed causes are
// recorded only in internal logs.
func Internal(err error) *AppError {
	return Wrap(
		err,
		CodeInternal,
		"an internal error occurred",
	)
}

// As extracts an AppError from err.
func As(err error) (*AppError, bool) {
	if err == nil {
		return nil, false
	}

	var appErr *AppError

	if !errors.As(err, &appErr) {
		return nil, false
	}

	return appErr, true
}

// CodeOf returns the application error code associated with err.
//
// Unknown errors are intentionally treated as internal failures.
func CodeOf(err error) Code {
	appErr, ok := As(err)
	if !ok {
		return CodeInternal
	}

	if appErr.Code == "" {
		return CodeInternal
	}

	return appErr.Code
}

// IsCode reports whether err contains an AppError with the requested code.
func IsCode(err error, code Code) bool {
	return CodeOf(err) == code
}

// IsNotFound reports whether err is a not-found application error.
func IsNotFound(err error) bool {
	return IsCode(err, CodeNotFound)
}

// IsConflict reports whether err is a conflict application error.
func IsConflict(err error) bool {
	return IsCode(err, CodeConflict)
}

// IsUnauthenticated reports whether err represents an authentication failure.
func IsUnauthenticated(err error) bool {
	return IsCode(err, CodeUnauthenticated)
}

// IsForbidden reports whether err represents an authorization failure.
func IsForbidden(err error) bool {
	return IsCode(err, CodeForbidden)
}

// PublicMessage returns a message that is safe to expose to an API client.
//
// Unknown errors deliberately return a generic internal error message.
func PublicMessage(err error) string {
	appErr, ok := As(err)
	if !ok {
		return "an internal error occurred"
	}

	if appErr.Message == "" {
		return "an internal error occurred"
	}

	return appErr.Message
}
