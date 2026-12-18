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

// PermissionChecker resolves authorization decisions for authenticated users.
//
// Implementations may later use:
//
//   - roles
//   - direct permissions
//   - property membership
//   - property-scoped roles
//
// The middleware deliberately depends on this small contract rather than
// depending directly on PostgreSQL or RBAC tables.
type PermissionChecker interface {
	// HasPermission reports whether the user currently has permission.
	//
	// Permission decisions should be based on current server-side
	// authorization state rather than trusting permissions embedded in an
	// access token.
	HasPermission(
		ctx context.Context,
		userID identifiers.ID,
		permission string,
	) (bool, error)
}

// OrganizationPermissionChecker resolves permissions within an organization.
type OrganizationPermissionChecker interface {
	HasOrganizationPermission(
		ctx context.Context,
		userID identifiers.ID,
		organizationID identifiers.ID,
		permission string,
	) (bool, error)
}

// RequireOrganizationPermission checks a permission against the organization
// identified by a named URL path parameter.
func RequireOrganizationPermission(
	checker OrganizationPermissionChecker,
	organizationIDParameter string,
	permission string,
	logger *slog.Logger,
) httpserver.Middleware {
	if logger == nil {
		logger = slog.Default()
	}

	logger = logging.Component(logger, "authorization")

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

			organizationID, err := identifiers.Parse(
				r.PathValue(organizationIDParameter),
			)
			if err != nil {
				httpserver.WriteError(
					w,
					r,
					apperrors.InvalidArgument("invalid organization identifier"),
				)
				return
			}

			if checker == nil || strings.TrimSpace(permission) == "" {
				logger.ErrorContext(
					r.Context(),
					"organization permission checker is not configured",
					slog.String(
						logging.FieldRequestID,
						httpserver.RequestIDFromRequest(r),
					),
				)
				httpserver.WriteError(
					w,
					r,
					apperrors.Internal(nil).WithOperation(
						"auth.organization_permission.check",
					),
				)
				return
			}

			allowed, err := checker.HasOrganizationPermission(
				r.Context(),
				principal.UserID,
				organizationID,
				permission,
			)
			if err != nil {
				logger.ErrorContext(
					r.Context(),
					"organization permission check failed",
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
						"auth.organization_permission.check",
					),
				)
				return
			}

			if !allowed {
				httpserver.WriteError(
					w,
					r,
					apperrors.Forbidden("organization permission denied"),
				)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RequirePermission rejects requests unless the authenticated user currently
// has the requested permission.
func RequirePermission(
	checker PermissionChecker,
	permission string,
	logger *slog.Logger,
) httpserver.Middleware {
	if logger == nil {
		logger = slog.Default()
	}

	logger = logging.Component(
		logger,
		"authorization",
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

			if checker == nil || strings.TrimSpace(permission) == "" {
				logger.ErrorContext(
					r.Context(),
					"permission checker is not configured",
					slog.String(
						logging.FieldRequestID,
						httpserver.RequestIDFromRequest(r),
					),
				)
				httpserver.WriteError(
					w,
					r,
					apperrors.Internal(
						nil,
					).WithOperation("auth.permission.check"),
				)
				return
			}

			allowed, err := checker.HasPermission(
				r.Context(),
				principal.UserID,
				permission,
			)
			if err != nil {
				logger.ErrorContext(
					r.Context(),
					"permission check failed",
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
						"auth.permission.check",
					),
				)
				return
			}

			if !allowed {
				httpserver.WriteError(
					w,
					r,
					apperrors.Forbidden("permission denied"),
				)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
