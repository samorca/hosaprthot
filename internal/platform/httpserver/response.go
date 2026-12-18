package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/logging"
)

const contentTypeJSON = "application/json; charset=utf-8"

// Response is the standard successful API response envelope.
//
// Meta is optional and can later contain pagination or other response metadata.
type Response struct {
	Data any `json:"data,omitempty"`
	Meta any `json:"meta,omitempty"`
}

// ErrorResponse is the standard failed API response envelope.
type ErrorResponse struct {
	Error APIError `json:"error"`
}

// APIError is the public representation of an application error.
//
// Internal causes, SQL errors, stack traces, credentials, and other sensitive
// implementation details must never be included here.
type APIError struct {
	Code      apperrors.Code `json:"code"`
	Message   string         `json:"message"`
	Details   map[string]any `json:"details,omitempty"`
	RequestID string         `json:"request_id,omitempty"`
}

// PageMeta describes pagination metadata for collection responses.
type PageMeta struct {
	Page       int   `json:"page,omitempty"`
	PageSize   int   `json:"page_size,omitempty"`
	TotalItems int64 `json:"total_items,omitempty"`
	TotalPages int   `json:"total_pages,omitempty"`
}

// WriteJSON writes a successful JSON response.
func WriteJSON(
	w http.ResponseWriter,
	status int,
	data any,
) error {
	return writeJSON(w, status, Response{
		Data: data,
	})
}

// WriteJSONWithMeta writes a successful JSON response containing metadata.
//
// This will primarily be used for paginated collection endpoints.
func WriteJSONWithMeta(
	w http.ResponseWriter,
	status int,
	data any,
	meta any,
) error {
	return writeJSON(w, status, Response{
		Data: data,
		Meta: meta,
	})
}

// WriteCreated writes a standard HTTP 201 response.
func WriteCreated(
	w http.ResponseWriter,
	data any,
) error {
	return WriteJSON(w, http.StatusCreated, data)
}

// WriteAccepted writes a standard HTTP 202 response.
func WriteAccepted(
	w http.ResponseWriter,
	data any,
) error {
	return WriteJSON(w, http.StatusAccepted, data)
}

// WriteNoContent writes an HTTP 204 response.
//
// A 204 response must not contain a response body.
func WriteNoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

// WriteError converts an application error into a safe HTTP response.
//
// Unknown errors are intentionally converted to INTERNAL and must not expose
// their underlying error strings to clients.
func WriteError(
	w http.ResponseWriter,
	r *http.Request,
	err error,
) {
	requestID := RequestIDFromRequest(r)
	logger := loggerFromRequest(r)

	appErr := normalizeError(err)
	status := statusFromCode(appErr.Code)

	logError(
		r,
		logger,
		requestID,
		status,
		appErr,
		err,
	)

	response := ErrorResponse{
		Error: APIError{
			Code:      appErr.Code,
			Message:   appErr.Message,
			Details:   appErr.Details,
			RequestID: requestID,
		},
	}

	if writeErr := writeJSON(w, status, response); writeErr != nil {
		logger.ErrorContext(
			requestContext(r),
			"failed to write error response",
			slog.String(logging.FieldRequestID, requestID),
			slog.Int(logging.FieldStatus, status),
			logging.Error(writeErr),
		)
	}
}

// normalizeError ensures every failure has a safe AppError representation.
func normalizeError(err error) *apperrors.AppError {
	if err == nil {
		return apperrors.Internal(
			errors.New("nil error passed to HTTP error writer"),
		)
	}

	appErr, ok := apperrors.As(err)
	if !ok {
		return apperrors.Internal(err)
	}

	if appErr.Code == "" {
		return apperrors.Internal(err)
	}

	if appErr.Message == "" {
		return apperrors.New(
			appErr.Code,
			defaultMessage(appErr.Code),
		)
	}

	return appErr
}

// statusFromCode maps stable application codes onto HTTP semantics.
func statusFromCode(code apperrors.Code) int {
	switch code {
	case apperrors.CodeInvalidArgument,
		apperrors.CodeValidationFailed:
		return http.StatusBadRequest

	case apperrors.CodeUnauthenticated:
		return http.StatusUnauthorized

	case apperrors.CodeForbidden:
		return http.StatusForbidden

	case apperrors.CodeNotFound:
		return http.StatusNotFound

	case apperrors.CodeConflict,
		apperrors.CodeAlreadyExists:
		return http.StatusConflict

	case apperrors.CodePreconditionFailed:
		return http.StatusPreconditionFailed

	case apperrors.CodeRateLimited:
		return http.StatusTooManyRequests

	case apperrors.CodeUnavailable:
		return http.StatusServiceUnavailable

	case apperrors.CodeInternal:
		fallthrough
	default:
		return http.StatusInternalServerError
	}
}

// defaultMessage provides a safe fallback if an AppError does not contain a
// public message.
func defaultMessage(code apperrors.Code) string {
	switch code {
	case apperrors.CodeInvalidArgument:
		return "invalid request"

	case apperrors.CodeValidationFailed:
		return "request validation failed"

	case apperrors.CodeUnauthenticated:
		return "authentication is required"

	case apperrors.CodeForbidden:
		return "you do not have permission to perform this action"

	case apperrors.CodeNotFound:
		return "resource not found"

	case apperrors.CodeConflict:
		return "request conflicts with the current resource state"

	case apperrors.CodeAlreadyExists:
		return "resource already exists"

	case apperrors.CodePreconditionFailed:
		return "request precondition failed"

	case apperrors.CodeRateLimited:
		return "too many requests"

	case apperrors.CodeUnavailable:
		return "service temporarily unavailable"

	default:
		return "an internal error occurred"
	}
}

// writeJSON serializes a response and writes it to the client.
//
// JSON is encoded before headers are written. This is intentional: if
// serialization fails, the caller still has an opportunity to send a different
// error response because the original status has not yet been committed.
func writeJSON(
	w http.ResponseWriter,
	status int,
	value any,
) error {
	payload, err := json.Marshal(value)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", contentTypeJSON)
	w.WriteHeader(status)

	_, err = w.Write(append(payload, '\n'))

	return err
}

// logError records the internal representation of a failed request.
//
// Only safe public information is returned to the client. Internal causes are
// kept in application logs.
func logError(
	r *http.Request,
	logger *slog.Logger,
	requestID string,
	status int,
	appErr *apperrors.AppError,
	originalErr error,
) {
	ctx := requestContext(r)

	attrs := []any{
		slog.String(logging.FieldRequestID, requestID),
		slog.Int(logging.FieldStatus, status),
		slog.String("error_code", string(appErr.Code)),
	}

	if r != nil {
		attrs = append(
			attrs,
			slog.String(logging.FieldMethod, r.Method),
			slog.String(logging.FieldPath, r.URL.Path),
		)
	}

	if appErr.Operation != "" {
		attrs = append(
			attrs,
			slog.String(logging.FieldOperation, appErr.Operation),
		)
	}

	if appErr.Resource != "" {
		attrs = append(
			attrs,
			slog.String("resource", appErr.Resource),
		)
	}

	if appErr.ResourceID != "" {
		attrs = append(
			attrs,
			slog.String("resource_id", appErr.ResourceID),
		)
	}

	// Client-side errors are generally warnings. Server-side failures are
	// errors because they indicate an infrastructure or application problem.
	if status >= http.StatusInternalServerError {
		if originalErr != nil {
			attrs = append(
				attrs,
				logging.Error(originalErr),
			)
		}

		logger.ErrorContext(
			ctx,
			"request failed",
			attrs...,
		)

		return
	}

	logger.WarnContext(
		ctx,
		"request rejected",
		attrs...,
	)
}

// RequestIDFromRequest returns the request identifier attached to the request.
//
// The request-ID middleware will eventually place the canonical ID in the
// request context. Until that middleware exists, this also checks the incoming
// X-Request-ID header.
//
// We do not blindly trust this header for security decisions; it is used only
// as request-correlation metadata.
func RequestIDFromRequest(r *http.Request) string {
	if r == nil {
		return ""
	}

	if requestID := RequestIDFromContext(r.Context()); requestID != "" {
		return requestID
	}

	return r.Header.Get("X-Request-ID")
}

// loggerFromRequest returns the context-aware request logger.
func loggerFromRequest(r *http.Request) *slog.Logger {
	if r == nil {
		return slog.Default()
	}

	return logging.FromContext(r.Context())
}

// requestContext safely returns a context for logging.
func requestContext(r *http.Request) interface {
	Done() <-chan struct{}
	Err() error
	Value(key any) any
	Deadline() (deadlineTime time.Time, ok bool)
} {
	if r == nil {
		return context.Background()
	}

	return r.Context()
}
