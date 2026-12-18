package reporting

import (
	"context"
	"time"

	"github.com/samorca/gcirh/internal/auth"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

type dashboardAccess struct {
	reservations bool
	housekeeping bool
	maintenance  bool
}

func resolveDashboardAccess(ctx context.Context, checker auth.PropertyPermissionChecker, userID, propertyID identifiers.ID) (dashboardAccess, error) {
	var access dashboardAccess
	report, err := checker.HasPropertyPermission(ctx, userID, propertyID, "report.read")
	if err != nil {
		return access, err
	}
	if report {
		return dashboardAccess{reservations: true, housekeeping: true, maintenance: true}, nil
	}
	for _, entry := range []struct {
		permission string
		allowed    *bool
	}{
		{"reservation.read", &access.reservations},
		{"housekeeping.team.read", &access.housekeeping},
		{"maintenance.read", &access.maintenance},
	} {
		allowed, err := checker.HasPropertyPermission(ctx, userID, propertyID, entry.permission)
		if err != nil {
			return dashboardAccess{}, err
		}
		*entry.allowed = allowed
	}
	return access, nil
}

type dashboardResponse struct {
	PropertyID   identifiers.ID       `json:"property_id"`
	Period       Period               `json:"period"`
	GeneratedAt  time.Time            `json:"generated_at"`
	Occupancy    *OccupancySummary    `json:"occupancy,omitempty"`
	Reservations *ReservationSummary  `json:"reservations,omitempty"`
	Stays        *StaySummary         `json:"stays,omitempty"`
	Housekeeping *HousekeepingSummary `json:"housekeeping,omitempty"`
	Maintenance  *MaintenanceSummary  `json:"maintenance,omitempty"`
}

func projectDashboard(report *DashboardSummary, access dashboardAccess) dashboardResponse {
	result := dashboardResponse{
		PropertyID: report.PropertyID, Period: report.Period, GeneratedAt: report.GeneratedAt,
	}
	if access.reservations {
		result.Occupancy = &report.Occupancy
		result.Reservations = &report.Reservations
		result.Stays = &report.Stays
	}
	if access.housekeeping {
		result.Housekeeping = &report.Housekeeping
	}
	if access.maintenance {
		result.Maintenance = &report.Maintenance
	}
	return result
}
