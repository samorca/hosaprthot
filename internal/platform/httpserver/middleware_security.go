package httpserver

import (
	"net/http"
	"strconv"
	"strings"
)

// SecurityHeadersConfig controls HTTP response security headers.
//
// The defaults returned by DefaultSecurityHeadersConfig are intended for the
// JSON API. The public React application should eventually define its own CSP
// appropriate to the assets and external services it actually uses.
type SecurityHeadersConfig struct {
	// HSTS enables Strict-Transport-Security for HTTPS requests.
	HSTS bool

	// HSTSMaxAge controls how long browsers remember the HTTPS-only policy.
	HSTSMaxAge int

	// HSTSIncludeSubDomains applies the HSTS policy to subdomains.
	//
	// Enable this only when every relevant subdomain is intended to support
	// HTTPS.
	HSTSIncludeSubDomains bool

	// ContentSecurityPolicy controls the CSP header.
	ContentSecurityPolicy string

	// ReferrerPolicy controls referrer information sent by browsers.
	ReferrerPolicy string

	// FrameOptions supplies the legacy frame protection header.
	FrameOptions string

	// PermissionsPolicy controls access to selected browser capabilities.
	PermissionsPolicy string
}

// DefaultSecurityHeadersConfig returns conservative defaults appropriate for
// the GCIRH JSON API.
//
// HSTS is deliberately disabled here because local development commonly uses
// plain HTTP. Production bootstrap should enable it only when the externally
// visible service is actually HTTPS.
func DefaultSecurityHeadersConfig() SecurityHeadersConfig {
	return SecurityHeadersConfig{
		HSTS:                  false,
		HSTSMaxAge:            31536000,
		HSTSIncludeSubDomains: false,

		// GCIRH's API does not need browser-executable resources.
		ContentSecurityPolicy: "default-src 'none'; frame-ancestors 'none'",

		ReferrerPolicy: "strict-origin-when-cross-origin",

		// Retained as defense-in-depth for clients that support this older
		// framing control.
		FrameOptions: "DENY",

		// The API itself does not require these browser capabilities.
		PermissionsPolicy: "camera=(), microphone=(), geolocation=()",
	}
}

// SecurityHeaders returns middleware that adds baseline browser security
// headers to responses.
//
// This middleware does not replace:
//
//   - TLS
//   - authentication
//   - authorization
//   - CORS
//   - CSRF protection
//   - request validation
//   - output encoding
//
// Those are separate security controls.
func SecurityHeaders(cfg SecurityHeadersConfig) Middleware {
	return func(next http.Handler) http.Handler {
		if next == nil {
			next = http.NotFoundHandler()
		}

		return http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			applySecurityHeaders(
				w,
				r,
				cfg,
			)

			next.ServeHTTP(w, r)
		})
	}
}

func applySecurityHeaders(
	w http.ResponseWriter,
	r *http.Request,
	cfg SecurityHeadersConfig,
) {
	header := w.Header()

	// Prevent MIME-type sniffing.
	header.Set(
		"X-Content-Type-Options",
		"nosniff",
	)

	if value := strings.TrimSpace(
		cfg.ReferrerPolicy,
	); value != "" {
		header.Set(
			"Referrer-Policy",
			value,
		)
	}

	if value := strings.TrimSpace(
		cfg.ContentSecurityPolicy,
	); value != "" {
		header.Set(
			"Content-Security-Policy",
			value,
		)
	}

	if value := strings.TrimSpace(
		cfg.FrameOptions,
	); value != "" {
		header.Set(
			"X-Frame-Options",
			value,
		)
	}

	if value := strings.TrimSpace(
		cfg.PermissionsPolicy,
	); value != "" {
		header.Set(
			"Permissions-Policy",
			value,
		)
	}

	// Explicitly disable the legacy browser XSS auditor.
	//
	// Modern protection should rely on correct output handling and CSP rather
	// than the legacy X-XSS-Protection mechanism.
	header.Set(
		"X-XSS-Protection",
		"0",
	)

	if shouldApplyHSTS(r, cfg) {
		header.Set(
			"Strict-Transport-Security",
			buildHSTSValue(cfg),
		)
	}
}

// shouldApplyHSTS ensures we only emit HSTS when HTTPS is actually in use.
//
// When GCIRH is eventually deployed behind a TLS-terminating reverse proxy,
// trusted-proxy configuration should determine the external scheme rather than
// blindly trusting arbitrary forwarded headers.
func shouldApplyHSTS(
	r *http.Request,
	cfg SecurityHeadersConfig,
) bool {
	if !cfg.HSTS {
		return false
	}

	if r == nil {
		return false
	}

	return r.TLS != nil
}

func buildHSTSValue(
	cfg SecurityHeadersConfig,
) string {
	maxAge := cfg.HSTSMaxAge
	if maxAge < 0 {
		maxAge = 0
	}

	value := "max-age=" + intToString(maxAge)

	if cfg.HSTSIncludeSubDomains {
		value += "; includeSubDomains"
	}

	return value
}

// intToString exists here to keep construction of security-header values
// explicit and centralized.
func intToString(value int) string {
	return strconv.Itoa(value)
}
