package httpserver

import (
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

var requestDurationBounds = [...]float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10}

// RequestMetrics exposes aggregate HTTP metrics without paths or user data.
type RequestMetrics struct {
	mu       sync.Mutex
	active   int64
	requests [6]uint64
	buckets  [len(requestDurationBounds)]uint64
	count    uint64
	duration float64
}

func (m *RequestMetrics) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		m.mu.Lock()
		m.active++
		m.mu.Unlock()
		recorder := &responseRecorder{ResponseWriter: w, status: http.StatusOK}
		defer func() {
			elapsed := time.Since(start).Seconds()
			class := recorder.status / 100
			if class < 1 || class > 5 {
				class = 0
			}
			m.mu.Lock()
			m.active--
			m.requests[class]++
			m.count++
			m.duration += elapsed
			for i, bound := range requestDurationBounds {
				if elapsed <= bound {
					m.buckets[i]++
				}
			}
			m.mu.Unlock()
		}()
		next.ServeHTTP(recorder, r)
	})
}

func (m *RequestMetrics) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/metrics" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	m.mu.Lock()
	active, requests, buckets, count, duration := m.active, m.requests, m.buckets, m.count, m.duration
	m.mu.Unlock()

	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	var output strings.Builder
	fmt.Fprintln(&output, "# HELP gcirh_http_requests_total HTTP requests by response status class.")
	fmt.Fprintln(&output, "# TYPE gcirh_http_requests_total counter")
	for i := 1; i <= 5; i++ {
		fmt.Fprintf(&output, "gcirh_http_requests_total{status_class=%q} %d\n", strconv.Itoa(i)+"xx", requests[i])
	}
	fmt.Fprintf(&output, "gcirh_http_requests_total{status_class=\"other\"} %d\n", requests[0])
	fmt.Fprintln(&output, "# HELP gcirh_http_requests_in_flight Requests currently being served.")
	fmt.Fprintln(&output, "# TYPE gcirh_http_requests_in_flight gauge")
	fmt.Fprintf(&output, "gcirh_http_requests_in_flight %d\n", active)
	fmt.Fprintln(&output, "# HELP gcirh_http_request_duration_seconds HTTP request duration in seconds.")
	fmt.Fprintln(&output, "# TYPE gcirh_http_request_duration_seconds histogram")
	for i, bound := range requestDurationBounds {
		fmt.Fprintf(&output, "gcirh_http_request_duration_seconds_bucket{le=%q} %d\n", strconv.FormatFloat(bound, 'f', -1, 64), buckets[i])
	}
	fmt.Fprintf(&output, "gcirh_http_request_duration_seconds_bucket{le=\"+Inf\"} %d\n", count)
	fmt.Fprintf(&output, "gcirh_http_request_duration_seconds_sum %g\n", duration)
	fmt.Fprintf(&output, "gcirh_http_request_duration_seconds_count %d\n", count)
	if _, err := w.Write([]byte(output.String())); err != nil {
		slog.ErrorContext(r.Context(), "failed to write metrics response", slog.Any("error", err))
	}
}
