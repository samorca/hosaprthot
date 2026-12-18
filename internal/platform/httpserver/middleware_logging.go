package httpserver

import (
	"bufio"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/samorca/gcirh/internal/platform/logging"
)

// AccessLog creates structured HTTP request logging middleware.
//
// It intentionally logs request metadata only. It does not log:
//
//   - request or response bodies
//   - Authorization headers
//   - cookies
//   - passwords
//   - authentication tokens
//   - payment credentials
//   - guest personal information
func AccessLog(baseLogger *slog.Logger) Middleware {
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
			start := time.Now()

			recorder := &responseRecorder{
				ResponseWriter: w,
				status:         http.StatusOK,
			}

			next.ServeHTTP(recorder, r)

			duration := time.Since(start)

			logger := logging.FromContext(r.Context())
			if logger == nil {
				logger = baseLogger
			}

			attrs := requestLogAttributes(
				r,
				recorder,
				duration,
			)

			switch {
			case recorder.status >= http.StatusInternalServerError:
				logger.ErrorContext(
					r.Context(),
					"HTTP request completed",
					attrs...,
				)

			case recorder.status >= http.StatusBadRequest:
				logger.WarnContext(
					r.Context(),
					"HTTP request completed",
					attrs...,
				)

			default:
				logger.InfoContext(
					r.Context(),
					"HTTP request completed",
					attrs...,
				)
			}
		})
	}
}

func requestLogAttributes(
	r *http.Request,
	recorder *responseRecorder,
	duration time.Duration,
) []any {
	attrs := make([]any, 0, 12)

	if requestID := RequestIDFromRequest(r); requestID != "" {
		attrs = append(
			attrs,
			slog.String(
				logging.FieldRequestID,
				requestID,
			),
		)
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
			slog.String(
				"protocol",
				r.Proto,
			),
		)

		if remoteAddress := normalizeRemoteAddress(
			r.RemoteAddr,
		); remoteAddress != "" {
			attrs = append(
				attrs,
				slog.String(
					"remote_address",
					remoteAddress,
				),
			)
		}

		if r.ContentLength >= 0 {
			attrs = append(
				attrs,
				slog.Int64(
					"request_size",
					r.ContentLength,
				),
			)
		}
	}

	attrs = append(
		attrs,
		slog.Int(
			logging.FieldStatus,
			recorder.status,
		),
		slog.Int64(
			"response_size",
			recorder.bytesWritten,
		),
		slog.Duration(
			logging.FieldDuration,
			duration,
		),
	)

	return attrs
}

// responseRecorder captures response metadata without buffering the response.
//
// This means streaming behavior is preserved and response bodies are never
// copied into application memory merely for logging.
type responseRecorder struct {
	http.ResponseWriter

	status       int
	bytesWritten int64
	wroteHeader  bool
}

// WriteHeader records the first HTTP status code sent to the client.
//
// net/http ignores subsequent WriteHeader calls, so the recorder mirrors that
// behavior.
func (r *responseRecorder) WriteHeader(status int) {
	if r.wroteHeader {
		return
	}

	r.status = status
	r.wroteHeader = true

	r.ResponseWriter.WriteHeader(status)
}

// Write records the number of bytes written.
//
// If WriteHeader has not yet been called, net/http implicitly sends 200 OK.
// We record that implicit status here as well.
func (r *responseRecorder) Write(data []byte) (int, error) {
	if !r.wroteHeader {
		r.WriteHeader(http.StatusOK)
	}

	n, err := r.ResponseWriter.Write(data)
	r.bytesWritten += int64(n)

	return n, err
}

// Unwrap exposes the underlying ResponseWriter.
//
// This allows standard-library facilities that understand wrapped response
// writers to reach the original writer when appropriate.
func (r *responseRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

// Flush preserves HTTP streaming support when the wrapped ResponseWriter
// supports http.Flusher.
func (r *responseRecorder) Flush() {
	flusher, ok := r.ResponseWriter.(http.Flusher)
	if !ok {
		return
	}

	if !r.wroteHeader {
		r.WriteHeader(http.StatusOK)
	}

	flusher.Flush()
}

// Hijack preserves connection hijacking support when the underlying
// ResponseWriter supports http.Hijacker.
func (r *responseRecorder) Hijack() (
	net.Conn,
	*bufio.ReadWriter,
	error,
) {
	hijacker, ok := r.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, errors.New(
			"underlying response writer does not support hijacking",
		)
	}

	return hijacker.Hijack()
}

// normalizeRemoteAddress extracts the host portion of RemoteAddr when possible.
//
// This keeps access logs cleaner than storing host:port for every request.
func normalizeRemoteAddress(remoteAddr string) string {
	if remoteAddr == "" {
		return ""
	}

	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		return remoteAddr
	}

	return host
}
