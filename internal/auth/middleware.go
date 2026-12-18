package auth

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"github.com/samorca/gcirh/internal/platform/httpserver"
	"github.com/samorca/gcirh/internal/platform/logging"
)

const (
	authorizationHeader = "Authorization"
	bearerScheme        = "Bearer"
)

// principalContextKey is deliberately unexported so unrelated packages cannot
// accidentally collide with the authenticated principal context value.
type principalContextKey struct{}

// Authentication creates middleware that requires a valid Bearer access token.
//
// Authentication does:
//
//   - extract the Authorization header
//   - require the Bearer authentication scheme
//   - validate the token through Service.Authenticate
//   - confirm persistent session state through the auth service
//   - confirm the user can still authenticate
//   - attach Principal to request context
//   - enrich the request-scoped structured logger
//
// Authentication does NOT:
//
//   - determine roles
//   - determine permissions
//   - determine property access
//   - authorize hotel operations
//
// Those responsibilities belong to authorization middleware.
func Authentication(
	service *Service,
	baseLogger *slog.Logger,
) httpserver.Middleware {
	if baseLogger == nil {
		baseLogger = slog.Default()
	}

	baseLogger = logging.Component(
		baseLogger,
		"authentication",
	)

	return func(next http.Handler) http.Handler {
		if next == nil {
			next = http.NotFoundHandler()
		}

		return http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			if service == nil {
				baseLogger.ErrorContext(
					r.Context(),
					"authentication service is not configured",
					slog.String(
						logging.FieldRequestID,
						httpserver.RequestIDFromRequest(r),
					),
				)

				httpserver.WriteError(
					w,
					r,
					ErrAuthenticationRequired(),
				)
				return
			}

			accessToken, err := bearerTokenFromRequest(
				r,
			)
			if err != nil {
				writeAuthenticationFailure(
					w,
					r,
					err,
				)
				return
			}

			principal, err := service.Authenticate(
				r.Context(),
				accessToken,
			)
			if err != nil {
				writeAuthenticationFailure(
					w,
					r,
					err,
				)
				return
			}

			ctx := WithPrincipal(
				r.Context(),
				principal,
			)

			requestLogger := logging.FromContext(
				ctx,
			)

			if requestLogger == nil {
				requestLogger = baseLogger
			}

			requestLogger = logging.WithUserID(
				requestLogger,
				principal.UserID.String(),
			)

			requestLogger = requestLogger.With(
				slog.String(
					"session_id",
					principal.SessionID.String(),
				),
			)

			ctx = logging.WithContext(
				ctx,
				requestLogger,
			)

			next.ServeHTTP(
				w,
				r.WithContext(ctx),
			)
		})
	}
}

// OptionalAuthentication attempts authentication when a Bearer credential is
// present but allows requests without credentials to continue anonymously.
//
// Invalid credentials are still rejected.
//
// This is useful for endpoints that genuinely support both anonymous and
// authenticated callers.
//
// Do not use this merely to avoid deciding whether an endpoint should be
// protected.
func OptionalAuthentication(
	service *Service,
	baseLogger *slog.Logger,
) httpserver.Middleware {
	if baseLogger == nil {
		baseLogger = slog.Default()
	}

	baseLogger = logging.Component(
		baseLogger,
		"optional_authentication",
	)

	return func(next http.Handler) http.Handler {
		if next == nil {
			next = http.NotFoundHandler()
		}

		return http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			header := strings.TrimSpace(
				r.Header.Get(
					authorizationHeader,
				),
			)

			if header == "" {
				next.ServeHTTP(
					w,
					r,
				)
				return
			}

			if service == nil {
				httpserver.WriteError(
					w,
					r,
					ErrAuthenticationRequired(),
				)
				return
			}

			accessToken, err := parseBearerHeader(
				header,
			)
			if err != nil {
				writeAuthenticationFailure(
					w,
					r,
					err,
				)
				return
			}

			principal, err := service.Authenticate(
				r.Context(),
				accessToken,
			)
			if err != nil {
				writeAuthenticationFailure(
					w,
					r,
					err,
				)
				return
			}

			ctx := WithPrincipal(
				r.Context(),
				principal,
			)

			requestLogger := logging.FromContext(
				ctx,
			)

			if requestLogger == nil {
				requestLogger = baseLogger
			}

			requestLogger = logging.WithUserID(
				requestLogger,
				principal.UserID.String(),
			)

			requestLogger = requestLogger.With(
				slog.String(
					"session_id",
					principal.SessionID.String(),
				),
			)

			ctx = logging.WithContext(
				ctx,
				requestLogger,
			)

			next.ServeHTTP(
				w,
				r.WithContext(ctx),
			)
		})
	}
}

// WithPrincipal attaches an authenticated principal to context.
func WithPrincipal(
	ctx context.Context,
	principal Principal,
) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}

	return context.WithValue(
		ctx,
		principalContextKey{},
		principal,
	)
}

// PrincipalFromContext returns the authenticated principal from context.
func PrincipalFromContext(
	ctx context.Context,
) (Principal, bool) {
	if ctx == nil {
		return Principal{}, false
	}

	principal, ok := ctx.Value(
		principalContextKey{},
	).(Principal)

	if !ok || principal.IsZero() {
		return Principal{}, false
	}

	return principal, true
}

// PrincipalFromRequest returns the authenticated principal attached to an HTTP
// request.
func PrincipalFromRequest(
	r *http.Request,
) (Principal, bool) {
	if r == nil {
		return Principal{}, false
	}

	return PrincipalFromContext(
		r.Context(),
	)
}

// RequirePrincipal returns the authenticated principal or the canonical
// authentication-required error.
//
// Protected handlers can use this defensively even when authentication
// middleware is already installed.
func RequirePrincipal(
	r *http.Request,
) (Principal, error) {
	principal, ok := PrincipalFromRequest(r)
	if !ok {
		return Principal{}, ErrAuthenticationRequired()
	}

	return principal, nil
}

// bearerTokenFromRequest extracts a Bearer access token from Authorization.
func bearerTokenFromRequest(
	r *http.Request,
) (string, error) {
	if r == nil {
		return "", ErrAuthenticationRequired()
	}

	header := strings.TrimSpace(
		r.Header.Get(
			authorizationHeader,
		),
	)

	if header != "" {
		return parseBearerHeader(header)
	}

	cookie, err := r.Cookie(accessTokenCookieName)
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		return "", ErrAuthenticationRequired()
	}

	return cookie.Value, nil
}

// parseBearerHeader strictly parses:
//
//	Authorization: Bearer <token>
//
// It deliberately rejects additional whitespace-separated components.
func parseBearerHeader(
	header string,
) (string, error) {
	parts := strings.Fields(header)

	if len(parts) != 2 {
		return "", ErrInvalidAccessToken()
	}

	if !strings.EqualFold(
		parts[0],
		bearerScheme,
	) {
		return "", ErrInvalidAccessToken()
	}

	token := strings.TrimSpace(
		parts[1],
	)

	if token == "" {
		return "", ErrInvalidAccessToken()
	}

	return token, nil
}

// writeAuthenticationFailure writes a standard authentication failure.
//
// It deliberately does not log or return the supplied Bearer token.
func writeAuthenticationFailure(
	w http.ResponseWriter,
	r *http.Request,
	err error,
) {
	// This header tells HTTP clients which authentication scheme is expected.
	w.Header().Set(
		"WWW-Authenticate",
		bearerScheme,
	)

	httpserver.WriteError(
		w,
		r,
		err,
	)
}
