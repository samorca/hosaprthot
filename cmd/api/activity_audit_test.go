package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samorca/gcirh/internal/audit"
)

func TestActivityResourceExtractsStaffAndPropertyScope(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/v1/properties/property/reservations/reservation", nil)
	request.Pattern = "GET /api/v1/properties/{propertyID}/reservations/{reservationID}"
	request.SetPathValue("propertyID", "0123456789abcdef0123456789abcdef")
	request.SetPathValue("reservationID", "abcdef0123456789abcdef0123456789")

	action, resourceType, resourceID, propertyID := activityResource(request)
	if action != "staff_activity.get.properties.propertyid.reservations.reservationid" {
		t.Fatalf("unexpected action %q", action)
	}
	if resourceType != "reservations" {
		t.Fatalf("unexpected resource type %q", resourceType)
	}
	if resourceID == nil || *resourceID != "abcdef0123456789abcdef0123456789" {
		t.Fatalf("unexpected resource ID %#v", resourceID)
	}
	if propertyID == nil || propertyID.String() != "0123456789abcdef0123456789abcdef" {
		t.Fatalf("unexpected property ID %#v", propertyID)
	}
}

func TestCapturedResponseIDReadsStandardAPIEnvelope(t *testing.T) {
	recorder := httptest.NewRecorder()
	recorder.Header().Set("Content-Type", "application/json")
	writer := &activityResponseWriter{
		ResponseWriter: recorder,
		captureBody:    true,
	}
	writer.WriteHeader(http.StatusCreated)
	_, _ = writer.Write([]byte(`{"data":{"id":"0123456789abcdef0123456789abcdef"}}`))

	if got := capturedResponseID(writer); got != "0123456789abcdef0123456789abcdef" {
		t.Fatalf("unexpected response resource ID %q", got)
	}
	if got := createdResourceType(
		"POST /api/v1/organizations/{organizationID}/properties/create",
		"organization",
	); got != "properties" {
		t.Fatalf("unexpected created resource type %q", got)
	}
}

func TestActivityOutcomeDistinguishesDenialsAndFailures(t *testing.T) {
	tests := []struct {
		status int
		want   audit.Outcome
	}{
		{status: http.StatusOK, want: audit.OutcomeSucceeded},
		{status: http.StatusForbidden, want: audit.OutcomeDenied},
		{status: http.StatusInternalServerError, want: audit.OutcomeFailed},
	}
	for _, test := range tests {
		if got := activityOutcome(test.status); got != test.want {
			t.Errorf("activityOutcome(%d) = %q, want %q", test.status, got, test.want)
		}
	}
}

func TestActivityActionTruncatesLongRoutePatterns(t *testing.T) {
	segments := []string{"api", "v1", strings.Repeat("x", 140)}
	if got := len(activityAction(http.MethodGet, segments)); got > 128 {
		t.Fatalf("activity action length %d exceeds audit limit", got)
	}
}
