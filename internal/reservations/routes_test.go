package reservations

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/samorca/gcirh/internal/platform/httpserver"
)

func TestOperationMiddlewareSeparatesReservationMutations(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		status int
	}{
		{
			name:   "create",
			method: http.MethodPost,
			path:   "/api/v1/properties/00000000000000000000000000000001/reservations",
			status: http.StatusTeapot,
		},
		{
			name:   "update",
			method: http.MethodPut,
			path:   "/api/v1/properties/00000000000000000000000000000001/reservations/00000000000000000000000000000002",
			status: http.StatusConflict,
		},
		{
			name:   "cancel",
			method: http.MethodPost,
			path:   "/api/v1/properties/00000000000000000000000000000001/reservations/00000000000000000000000000000002/cancel",
			status: http.StatusLocked,
		},
		{
			name:   "delete",
			method: http.MethodDelete,
			path:   "/api/v1/properties/00000000000000000000000000000001/reservations/00000000000000000000000000000002",
			status: http.StatusUnavailableForLegalReasons,
		},
	}

	routes, err := NewRoutes(RoutesConfig{
		Handler:          &Handler{},
		CreateMiddleware: []httpserver.Middleware{statusMiddleware(http.StatusTeapot)},
		UpdateMiddleware: []httpserver.Middleware{statusMiddleware(http.StatusConflict)},
		CancelMiddleware: []httpserver.Middleware{statusMiddleware(http.StatusLocked)},
		DeleteMiddleware: []httpserver.Middleware{statusMiddleware(http.StatusUnavailableForLegalReasons)},
	})
	if err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	routes.RegisterRoutes(mux)

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(test.method, test.path, nil)
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			if response.Code != test.status {
				t.Fatalf("status = %d, want %d", response.Code, test.status)
			}
		})
	}
}

func statusMiddleware(status int) httpserver.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
		})
	}
}
