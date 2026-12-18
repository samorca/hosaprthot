package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequireTrustedOrigin(t *testing.T) {
	nextCalled := false
	handler := RequireTrustedOrigin(
		[]string{"http://localhost:5173"},
	)(http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		nextCalled = true
		w.WriteHeader(http.StatusNoContent)
	}))

	tests := []struct {
		name       string
		origin     string
		wantStatus int
		wantNext   bool
	}{
		{
			name:       "allowed browser origin",
			origin:     "http://localhost:5173",
			wantStatus: http.StatusNoContent,
			wantNext:   true,
		},
		{
			name:       "untrusted browser origin",
			origin:     "https://attacker.example",
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "non-browser request",
			wantStatus: http.StatusNoContent,
			wantNext:   true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			nextCalled = false
			request := httptest.NewRequest(
				http.MethodPost,
				"/api/v1/auth/login",
				nil,
			)
			if test.origin != "" {
				request.Header.Set("Origin", test.origin)
			}

			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)

			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", response.Code, test.wantStatus)
			}
			if nextCalled != test.wantNext {
				t.Fatalf("next called = %t, want %t", nextCalled, test.wantNext)
			}
		})
	}
}
