package reporting

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/samorca/gcirh/internal/platform/database"
)

// PostgresRepository implements reporting queries against the live
// operational domain tables.
type PostgresRepository struct{}

// NewPostgresRepository creates the PostgreSQL reporting repository.
func NewPostgresRepository() *PostgresRepository {
	return &PostgresRepository{}
}

var _ Repository = (*PostgresRepository)(nil)

// -------------------------------------------------------------------------
// Combined Aggregate
// -------------------------------------------------------------------------

func (r *PostgresRepository) Aggregate(
	ctx context.Context,
	db database.Querier,
	scope Scope,
) (*Aggregate, error) {
	reservations, err :=
		r.ReservationSummary(
			ctx,
			db,
			scope,
		)
	if err != nil {
		return nil, err
	}

	stays, err := r.StaySummary(
		ctx,
		db,
		scope,
	)
	if err != nil {
		return nil, err
	}

	occupancy, err :=
		r.OccupancySummary(
			ctx,
			db,
			scope,
		)
	if err != nil {
		return nil, err
	}

	rooms, err := r.RoomStatusSummary(
		ctx,
		db,
		scope,
	)
	if err != nil {
		return nil, err
	}

	housekeeping, err :=
		r.HousekeepingSummary(
			ctx,
			db,
			scope,
		)
	if err != nil {
		return nil, err
	}

	maintenance, err :=
		r.MaintenanceSummary(
			ctx,
			db,
			scope,
		)
	if err != nil {
		return nil, err
	}

	invoices, err :=
		r.InvoiceSummaries(
			ctx,
			db,
			scope,
		)
	if err != nil {
		return nil, err
	}

	payments, err :=
		r.PaymentSummaries(
			ctx,
			db,
			scope,
		)
	if err != nil {
		return nil, err
	}

	return &Aggregate{
		Reservations: reservations,

		Stays: stays,

		Occupancy: occupancy,

		Rooms: rooms,

		Housekeeping: housekeeping,

		Maintenance: maintenance,

		Invoices: invoices,

		Payments: payments,
	}, nil
}

// -------------------------------------------------------------------------
// Reservations
// -------------------------------------------------------------------------

func (r *PostgresRepository) ReservationSummary(
	ctx context.Context,
	db database.Querier,
	scope Scope,
) (ReservationSummary, error) {
	scope = NormalizeScope(scope)

	const query = `
		SELECT
			COUNT(*)::bigint,

			COUNT(*) FILTER (
				WHERE status = 'PENDING'
			)::bigint,

			COUNT(*) FILTER (
				WHERE status = 'CONFIRMED'
			)::bigint,

			COUNT(*) FILTER (
				WHERE status = 'CANCELLED'
			)::bigint

		FROM reservations

		WHERE property_id = $1
		  AND created_at BETWEEN $2 AND $3
		  AND deleted_at IS NULL
	`

	var summary ReservationSummary

	if err := db.QueryRow(
		ctx,
		query,
		scope.PropertyID.String(),
		scope.Period.From,
		scope.Period.To,
	).Scan(
		&summary.Total,
		&summary.Pending,
		&summary.Confirmed,
		&summary.Cancelled,
	); err != nil {
		return ReservationSummary{},
			ErrReservationSummaryPersistence(
				err,
			)
	}

	return summary, nil
}

// -------------------------------------------------------------------------
// Stays
// -------------------------------------------------------------------------

func (r *PostgresRepository) StaySummary(
	ctx context.Context,
	db database.Querier,
	scope Scope,
) (StaySummary, error) {
	scope = NormalizeScope(scope)

	const query = `
		SELECT
			COUNT(*)::bigint,

			COUNT(*) FILTER (
				WHERE actual_check_in IS NOT NULL
			)::bigint,

			COUNT(*) FILTER (
				WHERE actual_check_out IS NOT NULL
			)::bigint,

			COUNT(*) FILTER (
				WHERE actual_check_in IS NOT NULL
				  AND actual_check_out IS NULL
			)::bigint

		FROM stays

		WHERE property_id = $1
		  AND (
				created_at BETWEEN $2 AND $3
				OR actual_check_in BETWEEN $2 AND $3
				OR actual_check_out BETWEEN $2 AND $3
		  )
		  AND deleted_at IS NULL
	`

	var summary StaySummary

	if err := db.QueryRow(
		ctx,
		query,
		scope.PropertyID.String(),
		scope.Period.From,
		scope.Period.To,
	).Scan(
		&summary.Total,
		&summary.CheckedIn,
		&summary.CheckedOut,
		&summary.InHouse,
	); err != nil {
		return StaySummary{},
			ErrStaySummaryPersistence(err)
	}

	return summary, nil
}

// -------------------------------------------------------------------------
// Occupancy
// -------------------------------------------------------------------------

func (r *PostgresRepository) OccupancySummary(
	ctx context.Context,
	db database.Querier,
	scope Scope,
) (OccupancySummary, error) {
	scope = NormalizeScope(scope)

	// A room contributes one available room-night for each property-local day
	// in the requested period unless it is currently marked OUT_OF_SERVICE.
	//
	// A stay contributes occupied room-nights for the overlap between:
	//
	//	report period
	//	stay check-in/check-out interval
	//
	// The service recalculates OccupancyRate from the returned raw values.
	const query = `
		WITH report_days AS (
			SELECT
				d.local_day AT TIME ZONE p.timezone AS report_day,
				(d.local_day + interval '1 day')
					AT TIME ZONE p.timezone AS next_day
			FROM properties p
			CROSS JOIN LATERAL generate_series(
				date_trunc(
					'day',
					$2::timestamptz AT TIME ZONE p.timezone
				),
				date_trunc(
					'day',
					$3::timestamptz AT TIME ZONE p.timezone
				),
				interval '1 day'
			) AS d(local_day)
			WHERE p.id = $1
			  AND p.deleted_at IS NULL
		),

		room_inventory AS (
			SELECT
				COUNT(*)::bigint AS total_rooms,

				COUNT(*) FILTER (
					WHERE status <> 'OUT_OF_SERVICE'
				)::bigint AS available_rooms

			FROM rooms

			WHERE property_id = $1
			  AND deleted_at IS NULL
		),

		occupied AS (
			SELECT
				COUNT(*)::bigint AS occupied_room_nights

			FROM report_days d

			JOIN stays s
			  ON s.property_id = $1
			 AND s.deleted_at IS NULL
			 AND s.actual_check_in IS NOT NULL
			 AND s.actual_check_in < d.next_day
			 AND COALESCE(
					s.actual_check_out,
					$3::timestamptz + interval '1 microsecond'
			 ) > d.report_day
		)

		SELECT
			room_inventory.total_rooms,

			occupied.occupied_room_nights,

			(
				room_inventory.available_rooms
				*
				(
					SELECT COUNT(*)::bigint
					FROM report_days
				)
			)::bigint AS available_room_nights

		FROM room_inventory
		CROSS JOIN occupied
	`

	var summary OccupancySummary

	if err := db.QueryRow(
		ctx,
		query,
		scope.PropertyID.String(),
		scope.Period.From,
		scope.Period.To,
	).Scan(
		&summary.TotalRooms,
		&summary.OccupiedRoomNights,
		&summary.AvailableRoomNights,
	); err != nil {
		return OccupancySummary{},
			ErrOccupancySummaryPersistence(
				err,
			)
	}

	summary = ApplyOccupancyRate(summary)

	return summary, nil
}

// -------------------------------------------------------------------------
// Rooms
// -------------------------------------------------------------------------

func (r *PostgresRepository) RoomStatusSummary(
	ctx context.Context,
	db database.Querier,
	scope Scope,
) (RoomStatusSummary, error) {
	scope = NormalizeScope(scope)

	const query = `
		SELECT
			COUNT(*)::bigint,

			COUNT(*) FILTER (
				WHERE status = 'AVAILABLE'
			)::bigint,

			COUNT(*) FILTER (
				WHERE status = 'OCCUPIED'
			)::bigint,

			COUNT(*) FILTER (
				WHERE status = 'OUT_OF_SERVICE'
			)::bigint

		FROM rooms

		WHERE property_id = $1
		  AND deleted_at IS NULL
	`

	var summary RoomStatusSummary

	if err := db.QueryRow(
		ctx,
		query,
		scope.PropertyID.String(),
	).Scan(
		&summary.Total,
		&summary.Available,
		&summary.Occupied,
		&summary.OutOfService,
	); err != nil {
		return RoomStatusSummary{},
			ErrRoomSummaryPersistence(err)
	}

	return summary, nil
}

// -------------------------------------------------------------------------
// Housekeeping
// -------------------------------------------------------------------------

func (r *PostgresRepository) HousekeepingSummary(
	ctx context.Context,
	db database.Querier,
	scope Scope,
) (HousekeepingSummary, error) {
	scope = NormalizeScope(scope)

	const query = `
		SELECT
			COUNT(*)::bigint,

			COUNT(*) FILTER (
				WHERE status = 'OPEN'
			)::bigint,

			COUNT(*) FILTER (
				WHERE status = 'IN_PROGRESS'
			)::bigint,

			COUNT(*) FILTER (
				WHERE status = 'COMPLETED'
			)::bigint,

			COUNT(*) FILTER (
				WHERE status = 'CANCELLED'
			)::bigint

		FROM housekeeping_tasks

		WHERE property_id = $1
		  AND created_at BETWEEN $2 AND $3
		  AND deleted_at IS NULL
	`

	var summary HousekeepingSummary

	if err := db.QueryRow(
		ctx,
		query,
		scope.PropertyID.String(),
		scope.Period.From,
		scope.Period.To,
	).Scan(
		&summary.Total,
		&summary.Pending,
		&summary.InProgress,
		&summary.Completed,
		&summary.Cancelled,
	); err != nil {
		return HousekeepingSummary{},
			ErrHousekeepingSummaryPersistence(
				err,
			)
	}

	return summary, nil
}

// -------------------------------------------------------------------------
// Maintenance
// -------------------------------------------------------------------------

func (r *PostgresRepository) MaintenanceSummary(
	ctx context.Context,
	db database.Querier,
	scope Scope,
) (MaintenanceSummary, error) {
	scope = NormalizeScope(scope)

	const query = `
		SELECT
			COUNT(*)::bigint,

			COUNT(*) FILTER (
				WHERE status = 'OPEN'
			)::bigint,

			COUNT(*) FILTER (
				WHERE status = 'IN_PROGRESS'
			)::bigint,

			COUNT(*) FILTER (
				WHERE status = 'RESOLVED'
			)::bigint,

			COUNT(*) FILTER (
				WHERE status = 'CANCELLED'
			)::bigint

		FROM maintenance_work_orders

		WHERE property_id = $1
		  AND created_at BETWEEN $2 AND $3
		  AND deleted_at IS NULL
	`

	var summary MaintenanceSummary

	if err := db.QueryRow(
		ctx,
		query,
		scope.PropertyID.String(),
		scope.Period.From,
		scope.Period.To,
	).Scan(
		&summary.Total,
		&summary.Open,
		&summary.InProgress,
		&summary.Resolved,
		&summary.Cancelled,
	); err != nil {
		return MaintenanceSummary{},
			ErrMaintenanceSummaryPersistence(
				err,
			)
	}

	return summary, nil
}

// -------------------------------------------------------------------------
// Invoices
// -------------------------------------------------------------------------

func (r *PostgresRepository) InvoiceSummaries(
	ctx context.Context,
	db database.Querier,
	scope Scope,
) ([]InvoiceSummary, error) {
	scope = NormalizeScope(scope)

	const query = `
		SELECT
			currency,

			COUNT(*)::bigint AS invoice_count,

			COALESCE(
				SUM(total_minor),
				0
			)::bigint AS invoiced_minor,

			COALESCE(
				SUM(paid_minor),
				0
			)::bigint AS paid_minor,

			COALESCE(
				SUM(balance_minor),
				0
			)::bigint AS outstanding_minor

		FROM invoices

		WHERE property_id = $1
		  AND created_at BETWEEN $2 AND $3
		  AND deleted_at IS NULL
		  AND status <> 'VOID'

		GROUP BY currency

		ORDER BY currency ASC
	`

	rows, err := db.Query(
		ctx,
		query,
		scope.PropertyID.String(),
		scope.Period.From,
		scope.Period.To,
	)
	if err != nil {
		return nil,
			ErrInvoiceSummaryPersistence(err)
	}
	defer rows.Close()

	result := make(
		[]InvoiceSummary,
		0,
	)

	for rows.Next() {
		var summary InvoiceSummary

		if err := rows.Scan(
			&summary.Currency,
			&summary.InvoiceCount,
			&summary.InvoicedMinor,
			&summary.PaidMinor,
			&summary.OutstandingMinor,
		); err != nil {
			return nil,
				ErrInvoiceSummaryPersistence(
					err,
				)
		}

		summary =
			NormalizeInvoiceSummary(
				summary,
			)

		result = append(
			result,
			summary,
		)
	}

	if err := rows.Err(); err != nil {
		return nil,
			ErrInvoiceSummaryPersistence(err)
	}

	return result, nil
}

// -------------------------------------------------------------------------
// Payments
// -------------------------------------------------------------------------

func (r *PostgresRepository) PaymentSummaries(
	ctx context.Context,
	db database.Querier,
	scope Scope,
) ([]PaymentSummary, error) {
	scope = NormalizeScope(scope)

	const query = `
		SELECT
			currency,

			COUNT(*)::bigint AS successful_payments,

			COALESCE(
				SUM(amount_minor),
				0
			)::bigint AS gross_collected_minor,

			COALESCE(
				SUM(refunded_minor),
				0
			)::bigint AS refunded_minor

		FROM payments

		WHERE property_id = $1
		  AND status = 'SUCCEEDED'
		  AND succeeded_at BETWEEN $2 AND $3
		  AND deleted_at IS NULL

		GROUP BY currency

		ORDER BY currency ASC
	`

	rows, err := db.Query(
		ctx,
		query,
		scope.PropertyID.String(),
		scope.Period.From,
		scope.Period.To,
	)
	if err != nil {
		return nil,
			ErrPaymentSummaryPersistence(err)
	}
	defer rows.Close()

	result := make(
		[]PaymentSummary,
		0,
	)

	for rows.Next() {
		var summary PaymentSummary

		if err := rows.Scan(
			&summary.Currency,
			&summary.SuccessfulPayments,
			&summary.GrossCollectedMinor,
			&summary.RefundedMinor,
		); err != nil {
			return nil,
				ErrPaymentSummaryPersistence(
					err,
				)
		}

		summary = ApplyPaymentNet(
			summary,
		)

		result = append(
			result,
			summary,
		)
	}

	if err := rows.Err(); err != nil {
		return nil,
			ErrPaymentSummaryPersistence(err)
	}

	return result, nil
}

// -------------------------------------------------------------------------
// Daily Occupancy
// -------------------------------------------------------------------------

func (r *PostgresRepository) DailyOccupancy(
	ctx context.Context,
	db database.Querier,
	scope Scope,
) ([]DailyOccupancyPoint, error) {
	scope = NormalizeScope(scope)

	const query = `
		WITH report_days AS (
			SELECT
				d.local_day AT TIME ZONE p.timezone AS report_day,
				(d.local_day + interval '1 day')
					AT TIME ZONE p.timezone AS next_day
			FROM properties p
			CROSS JOIN LATERAL generate_series(
				date_trunc(
					'day',
					$2::timestamptz AT TIME ZONE p.timezone
				),
				date_trunc(
					'day',
					$3::timestamptz AT TIME ZONE p.timezone
				),
				interval '1 day'
			) AS d(local_day)
			WHERE p.id = $1
			  AND p.deleted_at IS NULL
		),

		room_inventory AS (
			SELECT
				COUNT(*) FILTER (
					WHERE status <> 'OUT_OF_SERVICE'
				)::bigint AS available_rooms

			FROM rooms

			WHERE property_id = $1
			  AND deleted_at IS NULL
		)

		SELECT
			d.report_day,

			COUNT(s.id)::bigint
				AS occupied_room_nights,

			room_inventory.available_rooms
				AS available_room_nights

		FROM report_days d

		CROSS JOIN room_inventory

		LEFT JOIN stays s
		  ON s.property_id = $1
		 AND s.deleted_at IS NULL
		 AND s.actual_check_in IS NOT NULL
		 AND s.actual_check_in < d.next_day
		 AND COALESCE(
				s.actual_check_out,
				$3::timestamptz + interval '1 microsecond'
		 ) > d.report_day

		GROUP BY
			d.report_day,
			room_inventory.available_rooms

		ORDER BY d.report_day ASC
	`

	rows, err := db.Query(
		ctx,
		query,
		scope.PropertyID.String(),
		scope.Period.From,
		scope.Period.To,
	)
	if err != nil {
		return nil,
			ErrTrendReportPersistence(err)
	}
	defer rows.Close()

	result := make(
		[]DailyOccupancyPoint,
		0,
	)

	for rows.Next() {
		var point DailyOccupancyPoint

		if err := rows.Scan(
			&point.Date,
			&point.OccupiedRoomNights,
			&point.AvailableRoomNights,
		); err != nil {
			return nil,
				ErrTrendReportPersistence(
					err,
				)
		}

		point =
			ApplyDailyOccupancyRate(
				point,
			)

		result = append(
			result,
			point,
		)
	}

	if err := rows.Err(); err != nil {
		return nil,
			ErrTrendReportPersistence(err)
	}

	return result, nil
}

// -------------------------------------------------------------------------
// Daily Reservations
// -------------------------------------------------------------------------

func (r *PostgresRepository) DailyReservations(
	ctx context.Context,
	db database.Querier,
	scope Scope,
) ([]DailyReservationPoint, error) {
	scope = NormalizeScope(scope)

	const query = `
		WITH report_days AS (
			SELECT
				d.local_day AT TIME ZONE p.timezone
					AS report_day

			FROM properties p

			CROSS JOIN LATERAL generate_series(
				date_trunc(
					'day',
					$2::timestamptz AT TIME ZONE p.timezone
				),
				date_trunc(
					'day',
					$3::timestamptz AT TIME ZONE p.timezone
				),
				interval '1 day'
			) AS d(local_day)

			WHERE p.id = $1
			  AND p.deleted_at IS NULL
		),

		created_counts AS (
			SELECT
				date_trunc(
					'day',
					r.created_at AT TIME ZONE p.timezone
				) AT TIME ZONE p.timezone AS report_day,

				COUNT(*)::bigint AS created

			FROM reservations r

			JOIN properties p
			  ON p.id = r.property_id

			WHERE r.property_id = $1
			  AND r.created_at BETWEEN $2 AND $3
			  AND r.deleted_at IS NULL
			  AND p.deleted_at IS NULL

			GROUP BY 1
		),

		cancelled_counts AS (
			SELECT
				date_trunc(
					'day',
					r.cancelled_at AT TIME ZONE p.timezone
				) AT TIME ZONE p.timezone AS report_day,

				COUNT(*)::bigint AS cancelled

			FROM reservations r

			JOIN properties p
			  ON p.id = r.property_id

			WHERE r.property_id = $1
			  AND r.status = 'CANCELLED'
			  AND r.cancelled_at BETWEEN $2 AND $3
			  AND r.deleted_at IS NULL
			  AND p.deleted_at IS NULL

			GROUP BY 1
		)

		SELECT
			d.report_day,

			COALESCE(
				c.created,
				0
			)::bigint,

			COALESCE(
				x.cancelled,
				0
			)::bigint

		FROM report_days d

		LEFT JOIN created_counts c
		  ON c.report_day = d.report_day

		LEFT JOIN cancelled_counts x
		  ON x.report_day = d.report_day

		ORDER BY d.report_day ASC
	`

	rows, err := db.Query(
		ctx,
		query,
		scope.PropertyID.String(),
		scope.Period.From,
		scope.Period.To,
	)
	if err != nil {
		return nil,
			ErrTrendReportPersistence(err)
	}
	defer rows.Close()

	result := make(
		[]DailyReservationPoint,
		0,
	)

	for rows.Next() {
		var point DailyReservationPoint

		if err := rows.Scan(
			&point.Date,
			&point.Created,
			&point.Cancelled,
		); err != nil {
			return nil,
				ErrTrendReportPersistence(
					err,
				)
		}

		point.Date = point.Date.UTC()

		result = append(
			result,
			point,
		)
	}

	if err := rows.Err(); err != nil {
		return nil,
			ErrTrendReportPersistence(err)
	}

	return result, nil
}

// -------------------------------------------------------------------------
// Daily Revenue
// -------------------------------------------------------------------------

func (r *PostgresRepository) DailyRevenue(
	ctx context.Context,
	db database.Querier,
	scope Scope,
) ([]DailyRevenuePoint, error) {
	scope = NormalizeScope(scope)

	// Invoices and successful payments are aggregated independently, then
	// combined by date and currency.
	const query = `
		WITH invoice_daily AS (
			SELECT
				date_trunc(
					'day',
					i.created_at AT TIME ZONE p.timezone
				) AT TIME ZONE p.timezone AS report_day,

				i.currency,

				COALESCE(
					SUM(i.total_minor),
					0
				)::bigint AS invoiced_minor

			FROM invoices i

			JOIN properties p
			  ON p.id = i.property_id

			WHERE i.property_id = $1
			  AND i.created_at BETWEEN $2 AND $3
			  AND i.deleted_at IS NULL
			  AND i.status <> 'VOID'
			  AND p.deleted_at IS NULL

			GROUP BY 1, i.currency
		),

		payment_daily AS (
			SELECT
				date_trunc(
					'day',
					payment.succeeded_at AT TIME ZONE property.timezone
				) AT TIME ZONE property.timezone AS report_day,

				payment.currency,

				COALESCE(
					SUM(payment.amount_minor),
					0
				)::bigint
					AS gross_collected_minor,

				COALESCE(
					SUM(payment.refunded_minor),
					0
				)::bigint
					AS refunded_minor

			FROM payments payment

			JOIN properties property
			  ON property.id = payment.property_id

			WHERE payment.property_id = $1
			  AND payment.status = 'SUCCEEDED'
			  AND payment.succeeded_at BETWEEN $2 AND $3
			  AND payment.deleted_at IS NULL
			  AND property.deleted_at IS NULL

			GROUP BY 1, payment.currency
		),

		keys AS (
			SELECT
				report_day,
				currency
			FROM invoice_daily

			UNION

			SELECT
				report_day,
				currency
			FROM payment_daily
		)

		SELECT
			k.report_day,
			k.currency,

			COALESCE(
				i.invoiced_minor,
				0
			)::bigint,

			COALESCE(
				p.gross_collected_minor,
				0
			)::bigint,

			COALESCE(
				p.refunded_minor,
				0
			)::bigint

		FROM keys k

		LEFT JOIN invoice_daily i
		  ON i.report_day = k.report_day
		 AND i.currency = k.currency

		LEFT JOIN payment_daily p
		  ON p.report_day = k.report_day
		 AND p.currency = k.currency

		ORDER BY
			k.report_day ASC,
			k.currency ASC
	`

	rows, err := db.Query(
		ctx,
		query,
		scope.PropertyID.String(),
		scope.Period.From,
		scope.Period.To,
	)
	if err != nil {
		return nil,
			ErrTrendReportPersistence(err)
	}
	defer rows.Close()

	result := make(
		[]DailyRevenuePoint,
		0,
	)

	for rows.Next() {
		var point DailyRevenuePoint

		if err := rows.Scan(
			&point.Date,
			&point.Currency,
			&point.InvoicedMinor,
			&point.GrossCollectedMinor,
			&point.RefundedMinor,
		); err != nil {
			return nil,
				ErrTrendReportPersistence(
					err,
				)
		}

		point = ApplyDailyRevenueNet(point)

		result = append(
			result,
			point,
		)
	}

	if err := rows.Err(); err != nil {
		return nil,
			ErrTrendReportPersistence(err)
	}

	return result, nil
}

// -------------------------------------------------------------------------
// Optional Query Helpers
// -------------------------------------------------------------------------

// QueryStringList is useful for future report dimensions such as room type or
// source channel.
//
// It is kept private to the repository because reporting callers should
// receive typed report models rather than raw SQL projection rows.
func queryStringList(
	ctx context.Context,
	db database.Querier,
	query string,
	args ...any,
) ([]string, error) {
	rows, err := db.Query(
		ctx,
		query,
		args...,
	)
	if err != nil {
		return nil,
			ErrPropertySummaryPersistence(
				err,
			)
	}
	defer rows.Close()

	result := make([]string, 0)

	for rows.Next() {
		var value string

		if err := rows.Scan(
			&value,
		); err != nil {
			return nil,
				ErrPropertySummaryPersistence(
					err,
				)
		}

		value = strings.TrimSpace(value)

		if value != "" {
			result = append(
				result,
				value,
			)
		}
	}

	if err := rows.Err(); err != nil {
		return nil,
			ErrPropertySummaryPersistence(
				err,
			)
	}

	return result, nil
}

// Ensure pgx remains part of the repository's explicit row-query contract.
var _ pgx.Row = (pgx.Row)(nil)

// Ensure time remains available for repository extensions that use explicit
// interval parameters.
var _ time.Time
