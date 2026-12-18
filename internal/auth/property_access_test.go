package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/samorca/gcirh/internal/platform/identifiers"
)

type propertyAccessCheckerStub struct {
	allowed bool
}

func (s propertyAccessCheckerStub) HasPropertyAccess(
	context.Context,
	identifiers.ID,
	identifiers.ID,
) (bool, error) {
	return s.allowed, nil
}

type propertyPermissionCheckerStub struct {
	allowed bool
}

func (s propertyPermissionCheckerStub) HasPropertyPermission(
	context.Context,
	identifiers.ID,
	identifiers.ID,
	string,
) (bool, error) {
	return s.allowed, nil
}

func TestRequirePropertyAccess(t *testing.T) {
	const propertyID = "0123456789abcdef0123456789abcdef"
	const userID = "abcdef0123456789abcdef0123456789"

	tests := []struct {
		name       string
		allowed    bool
		wantStatus int
	}{
		{
			name:       "member can access property",
			allowed:    true,
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "non-member is denied",
			allowed:    false,
			wantStatus: http.StatusForbidden,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := RequirePropertyAccess(
				propertyAccessCheckerStub{allowed: test.allowed},
				"propertyID",
				nil,
			)(http.HandlerFunc(func(
				w http.ResponseWriter,
				_ *http.Request,
			) {
				w.WriteHeader(http.StatusNoContent)
			}))

			request := httptest.NewRequest(
				http.MethodGet,
				"/api/v1/properties/"+propertyID+"/reports/dashboard",
				nil,
			)
			request.SetPathValue("propertyID", propertyID)
			request = request.WithContext(WithPrincipal(request.Context(), Principal{
				UserID:    identifiers.ID(userID),
				SessionID: identifiers.ID("1234567890abcdef1234567890abcdef"),
			}))

			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", response.Code, test.wantStatus)
			}
		})
	}
}

func TestRequirePropertyPermission(t *testing.T) {
	const propertyID = "0123456789abcdef0123456789abcdef"
	const userID = "abcdef0123456789abcdef0123456789"

	tests := []struct {
		name       string
		allowed    bool
		pathValue  string
		wantStatus int
	}{
		{
			name:       "authorized scoped role reaches handler",
			allowed:    true,
			pathValue:  propertyID,
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "unauthorized role is denied",
			pathValue:  propertyID,
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "invalid property id is rejected",
			allowed:    true,
			pathValue:  "invalid",
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := RequirePropertyPermission(
				propertyPermissionCheckerStub{allowed: test.allowed},
				"propertyID",
				"reservation.read",
				nil,
			)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			}))

			request := httptest.NewRequest(http.MethodGet, "/", nil)
			request.SetPathValue("propertyID", test.pathValue)
			request = request.WithContext(WithPrincipal(request.Context(), Principal{
				UserID:    identifiers.ID(userID),
				SessionID: identifiers.ID("1234567890abcdef0123456789abcdef"),
			}))

			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", response.Code, test.wantStatus)
			}
		})
	}
}
