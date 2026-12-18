package httpserver

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestRequestMetricsConcurrentAndNoSensitiveLabels(t *testing.T) {
	metrics := &RequestMetrics{}
	handler := metrics.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	const count = 20
	var wait sync.WaitGroup
	for i := 0; i < count; i++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/private/guest-id?secret=hidden", nil))
		}()
	}
	wait.Wait()
	output := httptest.NewRecorder()
	metrics.ServeHTTP(output, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body := output.Body.String()
	for _, expected := range []string{
		`gcirh_http_requests_total{status_class="4xx"} 20`,
		`gcirh_http_request_duration_seconds_bucket{le="+Inf"} 20`,
		`gcirh_http_request_duration_seconds_count 20`,
		`gcirh_http_requests_in_flight 0`,
	} {
		if !strings.Contains(body, expected) {
			t.Errorf("missing metric %q", expected)
		}
	}
	if strings.Contains(body, "guest-id") || strings.Contains(body, "hidden") {
		t.Fatal("metrics exposed a URL or query value")
	}
}

func TestMetricsCanBeScrapedOverHTTP(t *testing.T) {
	metrics := &RequestMetrics{}
	handler := metrics.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))

	server := httptest.NewServer(metrics)
	defer server.Close()
	response, err := server.Client().Get(server.URL + "/metrics")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK || !strings.Contains(string(body), `gcirh_http_requests_total{status_class="5xx"} 1`) {
		t.Fatalf("unexpected scrape: status %d, body %s", response.StatusCode, body)
	}
}

func TestMetricsEndpointRejectsOtherPathsAndMethods(t *testing.T) {
	metrics := &RequestMetrics{}
	for _, test := range []struct {
		method, path string
		want         int
	}{
		{http.MethodGet, "/metrics", http.StatusOK},
		{http.MethodGet, "/other", http.StatusNotFound},
		{http.MethodPost, "/metrics", http.StatusMethodNotAllowed},
	} {
		response := httptest.NewRecorder()
		metrics.ServeHTTP(response, httptest.NewRequest(test.method, test.path, nil))
		if response.Code != test.want {
			t.Errorf("%s %s: got %d, want %d", test.method, test.path, response.Code, test.want)
		}
	}
}
