package organizations

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/samorca/gcirh/internal/platform/httpserver"
)

func TestCurrentOccupancy(t *testing.T) {
	tests := []struct {
		rooms, outOfOrder, occupied int64
		want                        float64
		unavailable                 bool
	}{
		{rooms: 10, outOfOrder: 2, occupied: 4, want: 50},
		{rooms: 10, occupied: 0, want: 0},
		{rooms: 0, unavailable: true},
		{rooms: 2, outOfOrder: 2, unavailable: true},
	}
	for _, tt := range tests {
		got := currentOccupancy(tt.rooms, tt.outOfOrder, tt.occupied)
		if tt.unavailable {
			if got != nil {
				t.Fatalf("expected unavailable occupancy, got %v", *got)
			}
			continue
		}
		if got == nil || *got != tt.want {
			t.Fatalf("occupancy for %+v: got %v, want %v", tt, got, tt.want)
		}
	}
}

func TestGroupReportRequiresReportMiddleware(t *testing.T) {
	denied := httpserver.Middleware(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "forbidden", http.StatusForbidden)
		})
	})
	routes := &Routes{handler: &Handler{}, reportReadMiddleware: []httpserver.Middleware{denied}}
	mux := http.NewServeMux()
	routes.RegisterRoutes(mux)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/organizations/test/reports/operational", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("got status %d, want forbidden", response.Code)
	}
}
