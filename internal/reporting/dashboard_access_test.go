package reporting

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"sort"
	"testing"

	"github.com/samorca/gcirh/internal/platform/identifiers"
)

type dashboardPermissionStub struct {
	user, property identifiers.ID
	grants         map[string]bool
	fail           string
}

func (s dashboardPermissionStub) HasPropertyPermission(_ context.Context, user, property identifiers.ID, permission string) (bool, error) {
	if user != s.user || property != s.property {
		return false, errors.New("wrong permission scope")
	}
	if permission == s.fail {
		return false, errors.New("permission store unavailable")
	}
	return s.grants[permission], nil
}

func TestDashboardOnlyIncludesAuthorizedSections(t *testing.T) {
	user := identifiers.ID("0123456789abcdef0123456789abcdef")
	property := identifiers.ID("abcdef0123456789abcdef0123456789")
	tests := []struct {
		name   string
		grants map[string]bool
		want   []string
	}{
		{"reception", map[string]bool{"reservation.read": true}, []string{"occupancy", "reservations", "stays"}},
		{"housekeeping supervisor", map[string]bool{"housekeeping.team.read": true}, []string{"housekeeping"}},
		{"housekeeper", map[string]bool{"housekeeping.read": true}, nil},
		{"maintenance", map[string]bool{"maintenance.read": true}, []string{"maintenance"}},
		{"report reader", map[string]bool{"report.read": true}, []string{"housekeeping", "maintenance", "occupancy", "reservations", "stays"}},
		{"multiple roles", map[string]bool{"reservation.read": true, "maintenance.read": true}, []string{"maintenance", "occupancy", "reservations", "stays"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			access, err := resolveDashboardAccess(context.Background(), dashboardPermissionStub{user: user, property: property, grants: tt.grants}, user, property)
			if err != nil {
				t.Fatal(err)
			}
			encoded, err := json.Marshal(projectDashboard(&DashboardSummary{PropertyID: property}, access))
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(encoded, &fields); err != nil {
				t.Fatal(err)
			}
			var sections []string
			for _, name := range []string{"occupancy", "reservations", "stays", "housekeeping", "maintenance"} {
				if _, exists := fields[name]; exists {
					sections = append(sections, name)
				}
			}
			sort.Strings(sections)
			if !reflect.DeepEqual(sections, tt.want) {
				t.Fatalf("sections = %v, want %v", sections, tt.want)
			}
		})
	}
}

func TestDashboardPermissionFailureDoesNotReturnPartialAccess(t *testing.T) {
	checker := dashboardPermissionStub{
		grants: map[string]bool{"reservation.read": true},
		fail:   "housekeeping.team.read",
	}
	access, err := resolveDashboardAccess(context.Background(), checker, "", "")
	if err == nil || access != (dashboardAccess{}) {
		t.Fatalf("access = %#v, error = %v; want no access and an error", access, err)
	}
}
