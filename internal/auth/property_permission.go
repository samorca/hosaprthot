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

type PropertyPermissionChecker interface {
	HasPropertyPermission(
		context.Context,
		identifiers.ID,
		identifiers.ID,
		string,
	) (bool, error)
}

func RequirePropertyPermission(
	checker PropertyPermissionChecker,
	pathParameter string,
	permission string,
	logger *slog.Logger,
) httpserver.Middleware {
	if logger == nil {
		logger = slog.Default()
	}
	logger = logging.Component(logger, "property_authorization")

	return func(next http.Handler) http.Handler {
		if next == nil {
			next = http.NotFoundHandler()
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			principal, err := RequirePrincipal(r)
			if err != nil {
				httpserver.WriteError(w, r, err)
				return
			}
			if checker == nil || strings.TrimSpace(pathParameter) == "" ||
				strings.TrimSpace(permission) == "" {
				logger.ErrorContext(
					r.Context(),
					"property permission checker is not configured",
					slog.String(logging.FieldRequestID, httpserver.RequestIDFromRequest(r)),
				)
				httpserver.WriteError(
					w,
					r,
					apperrors.Internal(nil).WithOperation("auth.property_permission.check"),
				)
				return
			}
			propertyID, err := identifiers.Parse(r.PathValue(pathParameter))
			if err != nil {
				httpserver.WriteError(
					w,
					r,
					apperrors.InvalidArgument("property id is invalid").WithDetails(
						map[string]any{pathParameter: "must be a valid identifier"},
					),
				)
				return
			}
			allowed, err := checker.HasPropertyPermission(
				r.Context(),
				principal.UserID,
				propertyID,
				permission,
			)
			if err != nil {
				logger.ErrorContext(
					r.Context(),
					"property permission check failed",
					logging.Error(err),
					slog.String(logging.FieldRequestID, httpserver.RequestIDFromRequest(r)),
				)
				httpserver.WriteError(
					w,
					r,
					apperrors.Internal(err).WithOperation("auth.property_permission.check"),
				)
				return
			}
			if !allowed {
				httpserver.WriteError(
					w,
					r,
					apperrors.Forbidden("property permission denied"),
				)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
