package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/samorca/gcirh/internal/platform/identifiers"
)

type organizationPermissionCheckerStub struct {
	allowed bool
	calls   int
}

func (s *organizationPermissionCheckerStub) HasOrganizationPermission(
	context.Context,
	identifiers.ID,
	identifiers.ID,
	string,
) (bool, error) {
	s.calls++
	return s.allowed, nil
}

func TestRequireOrganizationPermission(t *testing.T) {
	const organizationID = "0123456789abcdef0123456789abcdef"
	const userID = "abcdef0123456789abcdef0123456789"

	tests := []struct {
		name       string
		allowed    bool
		wantStatus int
		wantCalls  int
	}{
		{
			name:       "member permission is accepted",
			allowed:    true,
			wantStatus: http.StatusNoContent,
			wantCalls:  1,
		},
		{
			name:       "non-member is denied",
			allowed:    false,
			wantStatus: http.StatusForbidden,
			wantCalls:  1,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checker := &organizationPermissionCheckerStub{
				allowed: test.allowed,
			}
			handler := RequireOrganizationPermission(
				checker,
				"organizationID",
				"organization.read",
				nil,
			)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			}))

			request := httptest.NewRequest(
				http.MethodGet,
				"/api/v1/organizations/"+organizationID,
				nil,
			)
			request.SetPathValue("organizationID", organizationID)
			request = request.WithContext(WithPrincipal(
				request.Context(),
				Principal{
					UserID:    identifiers.ID(userID),
					SessionID: identifiers.ID("1234567890abcdef1234567890abcdef"),
				},
			))
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)

			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", response.Code, test.wantStatus)
			}
			if checker.calls != test.wantCalls {
				t.Fatalf("permission checks = %d, want %d", checker.calls, test.wantCalls)
			}
		})
	}
}

func TestRequireOrganizationPermissionRejectsInvalidOrganizationID(t *testing.T) {
	checker := &organizationPermissionCheckerStub{allowed: true}
	handler := RequireOrganizationPermission(
		checker,
		"organizationID",
		"organization.read",
		nil,
	)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	request := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/organizations/invalid",
		nil,
	)
	request.SetPathValue("organizationID", "invalid")
	request = request.WithContext(WithPrincipal(
		request.Context(),
		Principal{
			UserID:    identifiers.ID("abcdef0123456789abcdef0123456789"),
			SessionID: identifiers.ID("1234567890abcdef1234567890abcdef"),
		},
	))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
	if checker.calls != 0 {
		t.Fatalf("permission checks = %d, want 0", checker.calls)
	}
}
