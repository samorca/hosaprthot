package auth

import (
	"net/http"
	"net/url"
	"strings"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/httpserver"
)

// RequireTrustedOrigin rejects browser requests whose Origin is not explicitly
// allowed. Requests without Origin remain available to non-browser clients.
func RequireTrustedOrigin(
	allowedOrigins []string,
) httpserver.Middleware {
	allowed := make(map[string]struct{}, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		normalized, ok := normalizeOrigin(origin)
		if ok {
			allowed[normalized] = struct{}{}
		}
	}

	return func(next http.Handler) http.Handler {
		if next == nil {
			next = http.NotFoundHandler()
		}

		return http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			origin := strings.TrimSpace(r.Header.Get("Origin"))
			if origin != "" {
				normalized, ok := normalizeOrigin(origin)
				if !ok {
					httpserver.WriteError(
						w,
						r,
						apperrors.Forbidden("request origin is not allowed"),
					)
					return
				}

				if _, ok := allowed[normalized]; !ok {
					httpserver.WriteError(
						w,
						r,
						apperrors.Forbidden("request origin is not allowed"),
					)
					return
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}

func normalizeOrigin(origin string) (string, bool) {
	parsed, err := url.Parse(strings.TrimSpace(origin))
	if err != nil ||
		parsed.Scheme == "" ||
		parsed.Host == "" ||
		parsed.User != nil ||
		parsed.Path != "" ||
		parsed.RawQuery != "" ||
		parsed.Fragment != "" {
		return "", false
	}

	return strings.ToLower(parsed.Scheme + "://" + parsed.Host), true
}
