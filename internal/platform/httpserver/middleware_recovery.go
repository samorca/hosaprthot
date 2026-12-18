package httpserver

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/logging"
)

// Recovery creates middleware that converts unexpected panics into a controlled
// HTTP 500 response.
//
// Panic details and stack traces are written only to internal application logs.
// They must never be returned to API clients.
func Recovery(baseLogger *slog.Logger) Middleware {
	if baseLogger == nil {
		baseLogger = slog.Default()
	}

	return func(next http.Handler) http.Handler {
		if next == nil {
			next = http.NotFoundHandler()
		}

		return http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			defer func() {
				recovered := recover()
				if recovered == nil {
					return
				}

				handlePanic(
					w,
					r,
					baseLogger,
					recovered,
				)
			}()

			next.ServeHTTP(w, r)
		})
	}
}

func handlePanic(
	w http.ResponseWriter,
	r *http.Request,
	baseLogger *slog.Logger,
	recovered any,
) {
	ctx := requestContext(r)

	// Prefer the request-scoped logger created by RequestID middleware.
	// This ensures the panic is correlated with the rest of the request.
	logger := logging.FromContext(ctx)

	if logger == nil {
		logger = baseLogger
	}

	requestID := RequestIDFromRequest(r)

	panicErr := panicToError(recovered)

	attrs := []any{
		slog.String(
			logging.FieldRequestID,
			requestID,
		),
		slog.String(
			"panic",
			fmt.Sprint(recovered),
		),
		slog.String(
			"stack",
			string(debug.Stack()),
		),
	}

	if r != nil {
		attrs = append(
			attrs,
			slog.String(
				logging.FieldMethod,
				r.Method,
			),
			slog.String(
				logging.FieldPath,
				r.URL.Path,
			),
		)
	}

	logger.ErrorContext(
		ctx,
		"panic recovered while handling HTTP request",
		attrs...,
	)

	// Return only a generic client-safe internal error.
	//
	// The panic value and stack trace remain internal and are intentionally not
	// placed into the AppError details.
	WriteError(
		w,
		r,
		apperrors.Internal(panicErr),
	)
}

// panicToError converts a recovered panic value into an error suitable for
// internal error wrapping.
//
// Its value is for internal logging/error chains only and must not be exposed
// directly through public API responses.
func panicToError(value any) error {
	switch recovered := value.(type) {
	case error:
		return recovered

	case string:
		return fmt.Errorf(
			"panic: %s",
			recovered,
		)

	default:
		return fmt.Errorf(
			"panic: %v",
			recovered,
		)
	}
}
