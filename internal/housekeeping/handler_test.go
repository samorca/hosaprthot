package housekeeping

import (
	"net/http/httptest"
	"testing"

	"github.com/samorca/gcirh/internal/platform/identifiers"
)

func TestParseTaskListFilterUsesAuthenticatedAssignee(t *testing.T) {
	propertyID := identifiers.ID("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	userID := identifiers.ID("bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")
	request := httptest.NewRequest(
		"GET",
		"/api/v1/properties/"+propertyID.String()+"/housekeeping/tasks/mine?assigned_to=invalid",
		nil,
	)

	filter, err := parseTaskListFilter(request, propertyID, &userID)
	if err != nil {
		t.Fatalf("parseTaskListFilter() error = %v", err)
	}
	if filter.AssignedTo == nil || *filter.AssignedTo != userID {
		t.Fatalf("AssignedTo = %v, want authenticated user %q", filter.AssignedTo, userID)
	}
}
