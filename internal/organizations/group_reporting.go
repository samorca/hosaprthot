package organizations

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/httpserver"
	"github.com/samorca/gcirh/internal/reporting"
)

// GroupOperationalReport combines current room status with activity during
// the selected period. Current room counts are not historical inventory.
type GroupOperationalReport struct {
	Period     reporting.Period           `json:"period"`
	AsOf       time.Time                  `json:"as_of"`
	Properties []GroupOperationalProperty `json:"properties"`
}

type GroupOperationalProperty struct {
	PropertyID            string   `json:"property_id"`
	PropertyName          string   `json:"property_name"`
	Currency              string   `json:"currency"`
	Rooms                 int64    `json:"rooms"`
	ReadyRooms            int64    `json:"ready_rooms"`
	OccupiedRooms         int64    `json:"occupied_rooms"`
	OutOfOrderRooms       int64    `json:"out_of_order_rooms"`
	OccupancyPercent      *float64 `json:"occupancy_percent"`
	HousekeepingCompleted int64    `json:"housekeeping_completed"`
	HousekeepingMinutes   *float64 `json:"housekeeping_average_minutes"`
	MaintenanceResolved   int64    `json:"maintenance_resolved"`
}

type groupReportingRepository interface {
	GroupOperational(context.Context, database.Querier, string, reporting.Period) ([]GroupOperationalProperty, error)
}

func (s *Service) GetGroupOperationalReport(ctx context.Context, organizationID string, period reporting.Period) (GroupOperationalReport, error) {
	if _, err := s.Get(ctx, organizationID); err != nil {
		return GroupOperationalReport{}, err
	}
	if err := reporting.ValidateDefaultReportPeriod(period); err != nil {
		return GroupOperationalReport{}, err
	}
	repository, ok := s.repository.(groupReportingRepository)
	if !ok {
		return GroupOperationalReport{}, apperrors.Internal(errors.New("group reporting repository is not configured"))
	}
	period = period.Normalize()
	properties, err := repository.GroupOperational(ctx, s.db, organizationID, period)
	if err != nil {
		return GroupOperationalReport{}, apperrors.Internal(err).WithOperation("organizations.group.operational_report")
	}
	for i := range properties {
		properties[i].OccupancyPercent = currentOccupancy(properties[i].Rooms, properties[i].OutOfOrderRooms, properties[i].OccupiedRooms)
	}
	return GroupOperationalReport{Period: period, AsOf: time.Now().UTC(), Properties: properties}, nil
}

func currentOccupancy(rooms, outOfOrder, occupied int64) *float64 {
	denominator := rooms - outOfOrder
	if denominator <= 0 {
		return nil
	}
	percent := 100 * float64(occupied) / float64(denominator)
	return &percent
}

func (r *PostgresRepository) GroupOperational(ctx context.Context, db database.Querier, organizationID string, period reporting.Period) ([]GroupOperationalProperty, error) {
	rows, err := db.Query(ctx, `
		SELECT p.id, p.name, p.currency,
			rooms.total, rooms.ready, rooms.occupied, rooms.out_of_order,
			housekeeping.completed, housekeeping.average_minutes,
			maintenance.resolved
		FROM organization_properties op
		JOIN properties p ON p.id = op.property_id
		CROSS JOIN LATERAL (
			SELECT count(*)::bigint AS total,
				count(*) FILTER (WHERE operational_status = 'AVAILABLE')::bigint AS ready,
				count(*) FILTER (WHERE operational_status = 'OCCUPIED')::bigint AS occupied,
				count(*) FILTER (WHERE operational_status = 'OUT_OF_ORDER')::bigint AS out_of_order
			FROM rooms
			WHERE property_id = p.id AND status = 'ACTIVE' AND deleted_at IS NULL
		) rooms
		CROSS JOIN LATERAL (
			SELECT count(*)::bigint AS completed,
				avg(extract(epoch FROM (completed_at - started_at)) / 60)::float8 AS average_minutes
			FROM housekeeping_tasks
			WHERE property_id = p.id AND deleted_at IS NULL
				AND status = 'COMPLETED' AND completed_at BETWEEN $2 AND $3
		) housekeeping
		CROSS JOIN LATERAL (
			SELECT count(*)::bigint AS resolved
			FROM maintenance_work_orders
			WHERE property_id = p.id AND deleted_at IS NULL
				AND status = 'RESOLVED' AND resolved_at BETWEEN $2 AND $3
		) maintenance
		WHERE op.organization_id = $1 AND p.deleted_at IS NULL
		ORDER BY lower(p.name), p.id
	`, organizationID, period.From, period.To)
	if err != nil {
		return nil, fmt.Errorf("query group operational report: %w", err)
	}
	defer rows.Close()
	result := make([]GroupOperationalProperty, 0)
	for rows.Next() {
		var item GroupOperationalProperty
		if err := rows.Scan(&item.PropertyID, &item.PropertyName, &item.Currency,
			&item.Rooms, &item.ReadyRooms, &item.OccupiedRooms, &item.OutOfOrderRooms,
			&item.HousekeepingCompleted, &item.HousekeepingMinutes, &item.MaintenanceResolved); err != nil {
			return nil, fmt.Errorf("scan group operational report: %w", err)
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate group operational report: %w", err)
	}
	return result, nil
}

func (h *Handler) GroupOperationalReport(w http.ResponseWriter, r *http.Request) {
	period, err := brandReportPeriodFromRequest(r)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	result, err := h.service.GetGroupOperationalReport(r.Context(), r.PathValue("organizationID"), period)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	h.writeJSON(w, r, http.StatusOK, result)
}
