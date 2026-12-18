package httpserver

import (
	"log/slog"
	"net/http"
	"slices"
	"strings"

	"github.com/samorca/gcirh/internal/platform/config"
	"github.com/samorca/gcirh/internal/platform/logging"
)

const (
	headerOrigin                      = "Origin"
	headerVary                        = "Vary"
	headerAccessControlAllowOrigin    = "Access-Control-Allow-Origin"
	headerAccessControlAllowMethods   = "Access-Control-Allow-Methods"
	headerAccessControlAllowHeaders   = "Access-Control-Allow-Headers"
	headerAccessControlAllowCreds     = "Access-Control-Allow-Credentials"
	headerAccessControlRequestMethod  = "Access-Control-Request-Method"
	headerAccessControlRequestHeaders = "Access-Control-Request-Headers"
)

// CORS creates Cross-Origin Resource Sharing middleware.
//
// The middleware:
//
//   - checks incoming browser origins against an explicit allowlist
//   - handles CORS preflight requests
//   - advertises permitted HTTP methods and headers
//   - optionally permits credentialed requests
//   - varies responses by Origin when required
//
// CORS is a browser access-control mechanism. It is not authentication or
// authorization and must never be treated as a replacement for either.
func CORS(
	cfg config.CORSConfig,
	baseLogger *slog.Logger,
) Middleware {
	if baseLogger == nil {
		baseLogger = slog.Default()
	}

	logger := logging.Component(
		baseLogger,
		"cors",
	)

	policy := newCORSPolicy(cfg)

	return func(next http.Handler) http.Handler {
		if next == nil {
			next = http.NotFoundHandler()
		}

		return http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			origin := strings.TrimSpace(
				r.Header.Get(headerOrigin),
			)

			// Requests without Origin are not browser cross-origin requests
			// requiring CORS processing.
			if origin == "" {
				next.ServeHTTP(w, r)
				return
			}

			if !policy.allowsOrigin(origin) {
				logger.WarnContext(
					r.Context(),
					"CORS origin rejected",
					slog.String(
						logging.FieldRequestID,
						RequestIDFromRequest(r),
					),
					slog.String(
						"origin",
						origin,
					),
					slog.String(
						logging.FieldMethod,
						r.Method,
					),
					slog.String(
						logging.FieldPath,
						r.URL.Path,
					),
				)

				// Do not emit Access-Control-Allow-Origin.
				//
				// The browser will therefore refuse to expose the response
				// to the requesting cross-origin script.
				if isPreflightRequest(r) {
					w.WriteHeader(http.StatusNoContent)
					return
				}

				next.ServeHTTP(w, r)
				return
			}

			policy.applyResponseHeaders(
				w,
				origin,
			)

			if isPreflightRequest(r) {
				policy.handlePreflight(
					w,
					r,
				)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

type corsPolicy struct {
	allowedOrigins map[string]struct{}
	allowAnyOrigin bool

	allowedMethods []string
	allowedHeaders []string

	allowCredentials bool
}

func newCORSPolicy(
	cfg config.CORSConfig,
) corsPolicy {
	policy := corsPolicy{
		allowedOrigins:   make(map[string]struct{}),
		allowedMethods:   normalizeList(cfg.AllowedMethods),
		allowedHeaders:   normalizeHeaderList(cfg.AllowedHeaders),
		allowCredentials: cfg.AllowCredentials,
	}

	for _, configuredOrigin := range cfg.AllowedOrigins {
		origin := normalizeOrigin(configuredOrigin)

		if origin == "" {
			continue
		}

		if origin == "*" {
			policy.allowAnyOrigin = true
			continue
		}

		policy.allowedOrigins[origin] = struct{}{}
	}

	return policy
}

func (p corsPolicy) allowsOrigin(
	origin string,
) bool {
	origin = normalizeOrigin(origin)

	if origin == "" || origin == "null" {
		return false
	}

	// A wildcard can only be used as a wildcard response when credentials
	// are not enabled.
	if p.allowAnyOrigin && !p.allowCredentials {
		return true
	}

	// If credentials are enabled, configured "*" does not grant arbitrary
	// origins. Explicit origins must still match the allowlist.
	_, ok := p.allowedOrigins[origin]

	return ok
}

func (p corsPolicy) applyResponseHeaders(
	w http.ResponseWriter,
	origin string,
) {
	header := w.Header()

	if p.allowAnyOrigin && !p.allowCredentials {
		header.Set(
			headerAccessControlAllowOrigin,
			"*",
		)
	} else {
		header.Set(
			headerAccessControlAllowOrigin,
			origin,
		)

		addVary(
			header,
			headerOrigin,
		)
	}

	if p.allowCredentials {
		header.Set(
			headerAccessControlAllowCreds,
			"true",
		)
	}
}

func (p corsPolicy) handlePreflight(
	w http.ResponseWriter,
	r *http.Request,
) {
	requestedMethod := strings.ToUpper(
		strings.TrimSpace(
			r.Header.Get(
				headerAccessControlRequestMethod,
			),
		),
	)

	if requestedMethod == "" ||
		!containsFold(
			p.allowedMethods,
			requestedMethod,
		) {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	requestedHeaders := parseHeaderList(
		r.Header.Get(
			headerAccessControlRequestHeaders,
		),
	)

	for _, requestedHeader := range requestedHeaders {
		if !containsFold(
			p.allowedHeaders,
			requestedHeader,
		) {
			w.WriteHeader(http.StatusForbidden)
			return
		}
	}

	header := w.Header()

	if len(p.allowedMethods) > 0 {
		header.Set(
			headerAccessControlAllowMethods,
			strings.Join(
				p.allowedMethods,
				", ",
			),
		)
	}

	if len(p.allowedHeaders) > 0 {
		header.Set(
			headerAccessControlAllowHeaders,
			strings.Join(
				p.allowedHeaders,
				", ",
			),
		)
	}

	addVary(
		header,
		headerAccessControlRequestMethod,
	)

	addVary(
		header,
		headerAccessControlRequestHeaders,
	)

	w.WriteHeader(http.StatusNoContent)
}

func isPreflightRequest(
	r *http.Request,
) bool {
	if r == nil {
		return false
	}

	return r.Method == http.MethodOptions &&
		strings.TrimSpace(
			r.Header.Get(
				headerOrigin,
			),
		) != "" &&
		strings.TrimSpace(
			r.Header.Get(
				headerAccessControlRequestMethod,
			),
		) != ""
}

func normalizeOrigin(
	origin string,
) string {
	return strings.TrimSpace(origin)
}

func normalizeList(
	values []string,
) []string {
	result := make(
		[]string,
		0,
		len(values),
	)

	seen := make(map[string]struct{})

	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}

		upper := strings.ToUpper(value)

		if _, ok := seen[upper]; ok {
			continue
		}

		seen[upper] = struct{}{}
		result = append(
			result,
			upper,
		)
	}

	return result
}

func normalizeHeaderList(
	values []string,
) []string {
	result := make(
		[]string,
		0,
		len(values),
	)

	seen := make(map[string]struct{})

	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}

		canonical := http.CanonicalHeaderKey(value)
		key := strings.ToLower(canonical)

		if _, ok := seen[key]; ok {
			continue
		}

		seen[key] = struct{}{}

		result = append(
			result,
			canonical,
		)
	}

	return result
}

func parseHeaderList(
	value string,
) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}

	parts := strings.Split(
		value,
		",",
	)

	headers := make(
		[]string,
		0,
		len(parts),
	)

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		headers = append(
			headers,
			http.CanonicalHeaderKey(part),
		)
	}

	return headers
}

func containsFold(
	values []string,
	target string,
) bool {
	return slices.ContainsFunc(
		values,
		func(value string) bool {
			return strings.EqualFold(
				value,
				target,
			)
		},
	)
}

func addVary(
	header http.Header,
	value string,
) {
	for _, existing := range header.Values(
		headerVary,
	) {
		for _, part := range strings.Split(
			existing,
			",",
		) {
			if strings.EqualFold(
				strings.TrimSpace(part),
				value,
			) {
				return
			}
		}
	}

	header.Add(
		headerVary,
		value,
	)
}
