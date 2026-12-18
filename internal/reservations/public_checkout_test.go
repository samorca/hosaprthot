package reservations

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPublicCreateRejectsInvalidOrUnconfiguredCheckoutBeforeBooking(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		status int
	}{
		{"invalid choice", `{"payment_choice":"other"}`, http.StatusBadRequest},
		{"unconfigured online checkout", `{"payment_choice":"online"}`, http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			request.SetPathValue("propertyID", "0123456789abcdef0123456789abcdef")
			response := httptest.NewRecorder()
			(&Handler{}).PublicCreate(response, request)
			if response.Code != tt.status {
				t.Fatalf("status = %d, want %d", response.Code, tt.status)
			}
		})
	}
}
