package auth

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/httpserver"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/logging"
)

// PropertyAccessChecker resolves a user's membership in a property.
type PropertyAccessChecker interface {
	HasPropertyAccess(
		ctx context.Context,
		userID identifiers.ID,
		propertyID identifiers.ID,
	) (bool, error)
}

// RequirePropertyAccess rejects requests unless the authenticated user is a
// member of the property identified by the named route parameter.
func RequirePropertyAccess(
	checker PropertyAccessChecker,
	pathParameter string,
	logger *slog.Logger,
) httpserver.Middleware {
	if logger == nil {
		logger = slog.Default()
	}

	logger = logging.Component(
		logger,
		"property_authorization",
	)

	return func(next http.Handler) http.Handler {
		if next == nil {
			next = http.NotFoundHandler()
		}

		return http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			principal, err := RequirePrincipal(r)
			if err != nil {
				httpserver.WriteError(w, r, err)
				return
			}

			if checker == nil || strings.TrimSpace(pathParameter) == "" {
				logger.ErrorContext(
					r.Context(),
					"property access checker is not configured",
					slog.String(
						logging.FieldRequestID,
						httpserver.RequestIDFromRequest(r),
					),
				)
				httpserver.WriteError(
					w,
					r,
					apperrors.Internal(nil).WithOperation(
						"auth.property_access.check",
					),
				)
				return
			}

			propertyID, err := identifiers.Parse(
				r.PathValue(pathParameter),
			)
			if err != nil {
				httpserver.WriteError(
					w,
					r,
					apperrors.InvalidArgument(
						"property id is invalid",
					).WithDetails(
						map[string]any{
							pathParameter: "must be a valid identifier",
						},
					),
				)
				return
			}

			allowed, err := checker.HasPropertyAccess(
				r.Context(),
				principal.UserID,
				propertyID,
			)
			if err != nil {
				logger.ErrorContext(
					r.Context(),
					"property access check failed",
					logging.Error(err),
					slog.String(
						logging.FieldRequestID,
						httpserver.RequestIDFromRequest(r),
					),
				)
				httpserver.WriteError(
					w,
					r,
					apperrors.Internal(err).WithOperation(
						"auth.property_access.check",
					),
				)
				return
			}

			if !allowed {
				httpserver.WriteError(
					w,
					r,
					apperrors.Forbidden("property access denied"),
				)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
