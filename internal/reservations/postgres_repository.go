package reservations

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/samorca/gcirh/internal/availability"
	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
	"github.com/samorca/gcirh/internal/pricing"
)

const (
	reservationSQLStateUniqueViolation      = "23505"
	reservationSQLStateForeignKeyViolation  = "23503"
	reservationSQLStateSerializationFailure = "40001"
	reservationSQLStateDeadlockDetected     = "40P01"
	reservationSQLStateLockNotAvailable     = "55P03"

	constraintReservationConfirmationUnique = "reservations_property_confirmation_uidx"

	constraintReservationExternalReferenceUnique = "reservations_external_reference_uidx"

	constraintReservationRoomTypeProperty = "reservations_room_type_property_fk"

	constraintReservationRatePlanProperty = "reservations_rate_plan_property_fk"

	constraintReservationNightPrimary = "reservation_nights_pkey"

	constraintReservationPriceNightPrimary = "reservation_price_nights_pkey"

	constraintReservationNightReservationProperty = "reservation_nights_reservation_property_fk"

	constraintReservationNightRoomTypeProperty = "reservation_nights_room_type_property_fk"

	constraintReservationPriceNightReservationProperty = "reservation_price_nights_reservation_property_fk"

	operationReservationFindByID = "reservations.find_by_id"

	operationReservationFindByConfirmation = "reservations.find_by_confirmation"

	operationReservationConfirmationExists = "reservations.confirmation_exists"

	operationReservationExternalReferenceExists = "reservations.external_reference_exists"

	operationReservationLock = "reservations.lock"

	operationReservationInventoryLock = "reservations.inventory.lock"

	operationReservationNightCreate = "reservations.nights.create"

	operationReservationNightList = "reservations.nights.list"

	operationReservationNightDelete = "reservations.nights.delete"

	operationReservationNightReplace = "reservations.nights.replace"

	operationReservationPriceNightCreate = "reservations.price_nights.create"

	operationReservationPriceNightList = "reservations.price_nights.list"

	operationReservationPriceNightReplace = "reservations.price_nights.replace"
)

// Monetary values are cast to text so they never pass through float64.
const reservationColumns = `
	id,
	property_id,
	room_type_id,
	rate_plan_id,
	confirmation_code,
	status,
	check_in_date,
	check_out_date,
	adults,
	children,
	units,
	guest_first_name,
	guest_last_name,
	guest_email,
	guest_phone,
	guest_travel_from_country,
	guest_travel_to_country,
	special_requests,
	currency,
	accommodation_total::text,
	source,
	external_reference,
	created_at,
	updated_at,
	confirmed_at,
	cancelled_at,
	cancellation_reason,
	hold_expires_at,
	deleted_at
`

const reservationNightColumns = `
	reservation_id,
	property_id,
	room_type_id,
	stay_date,
	units,
	created_at
`

const reservationPriceNightColumns = `
	reservation_id,
	property_id,
	stay_date,
	currency,
	base_rate::text,
	occupancy_supplement::text,
	total::text,
	created_at
`

// PostgresRepository implements Repository using PostgreSQL and pgx.
type PostgresRepository struct{}

// NewPostgresRepository creates the PostgreSQL reservation repository.
func NewPostgresRepository() *PostgresRepository {
	return &PostgresRepository{}
}

var _ Repository = (*PostgresRepository)(nil)

// -------------------------------------------------------------------------
// Reservation Creation / Retrieval
// -------------------------------------------------------------------------

func (r *PostgresRepository) CreateReservation(
	ctx context.Context,
	db database.Querier,
	reservation *Reservation,
) error {
	if reservation == nil {
		return ErrReservationPersistence(
			operationReservationCreate,
			errors.New("reservation must not be nil"),
		)
	}

	stay := NormalizeStay(reservation.Stay)

	const query = `
		INSERT INTO reservations (
			id,
			property_id,
			room_type_id,
			rate_plan_id,
			confirmation_code,
			status,
			check_in_date,
			check_out_date,
			adults,
			children,
			units,
			guest_first_name,
			guest_last_name,
			guest_email,
			guest_phone,
			guest_travel_from_country,
			guest_travel_to_country,
			special_requests,
			currency,
			accommodation_total,
			source,
			external_reference,
			created_at,
			updated_at,
			confirmed_at,
			cancelled_at,
			cancellation_reason,
			hold_expires_at,
			deleted_at
		)
		VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10,
			$11, $12, $13, $14, $15,
			$16, $17, $18, $19, $20::numeric,
			$21, $22, $23, $24,
			$25, $26, $27, $28, $29
		)
	`

	_, err := db.Exec(
		ctx,
		query,
		reservation.ID.String(),
		reservation.PropertyID.String(),
		reservation.RoomTypeID.String(),
		reservation.RatePlanID.String(),
		NormalizeConfirmationCode(
			reservation.ConfirmationCode,
		),
		reservation.Status.String(),
		stay.CheckIn,
		stay.CheckOut,
		reservation.Occupancy.Adults,
		reservation.Occupancy.Children,
		reservation.Units,
		strings.TrimSpace(
			reservation.Guest.FirstName,
		),
		strings.TrimSpace(
			reservation.Guest.LastName,
		),
		normalizeReservationOptionalEmail(
			reservation.Guest.Email,
		),
		normalizeReservationOptional(
			reservation.Guest.Phone,
		),
		normalizeReservationOptional(
			reservation.Guest.TravelFromCountry,
		),
		normalizeReservationOptional(
			reservation.Guest.TravelToCountry,
		),
		normalizeReservationOptional(
			reservation.SpecialRequests,
		),
		NormalizeCurrency(
			reservation.Currency,
		),
		reservation.AccommodationTotal.String(),
		reservation.Source.String(),
		normalizeReservationOptional(
			reservation.ExternalReference,
		),
		reservation.CreatedAt,
		reservation.UpdatedAt,
		reservation.ConfirmedAt,
		reservation.CancelledAt,
		normalizeReservationOptional(
			reservation.CancellationReason,
		),
		reservation.HoldExpiresAt,
		reservation.DeletedAt,
	)
	if err != nil {
		return translateReservationWriteError(
			err,
			reservation,
			operationReservationCreate,
		)
	}

	return nil
}

func (r *PostgresRepository) GetReservationByID(
	ctx context.Context,
	db database.Querier,
	reservationID identifiers.ID,
) (*Reservation, error) {
	query := `
		SELECT
			` + reservationColumns + `
		FROM reservations
		WHERE id = $1
	`

	reservation, err := scanReservation(
		db.QueryRow(
			ctx,
			query,
			reservationID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrReservationNotFound(
				reservationID,
			)
		}

		return nil, ErrReservationPersistence(
			operationReservationFindByID,
			err,
		)
	}

	return reservation, nil
}

func (r *PostgresRepository) GetReservationByPropertyAndID(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
) (*Reservation, error) {
	query := `
		SELECT
			` + reservationColumns + `
		FROM reservations
		WHERE property_id = $1
		  AND id = $2
	`

	reservation, err := scanReservation(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			reservationID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrReservationPropertyMismatch()
		}

		return nil, ErrReservationPersistence(
			operationReservationGet,
			err,
		)
	}

	return reservation, nil
}

func (r *PostgresRepository) GetReservationByConfirmationCode(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	confirmationCode string,
) (*Reservation, error) {
	query := `
		SELECT
			` + reservationColumns + `
		FROM reservations
		WHERE property_id = $1
		  AND confirmation_code = $2
		  AND deleted_at IS NULL
	`

	reservation, err := scanReservation(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			NormalizeConfirmationCode(
				confirmationCode,
			),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrReservationPropertyMismatch()
		}

		return nil, ErrReservationPersistence(
			operationReservationFindByConfirmation,
			err,
		)
	}

	return reservation, nil
}

// -------------------------------------------------------------------------
// Identity Checks
// -------------------------------------------------------------------------

func (r *PostgresRepository) ExistsConfirmationCode(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	confirmationCode string,
	excludeID *identifiers.ID,
) (bool, error) {
	const withoutExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM reservations
			WHERE property_id = $1
			  AND confirmation_code = $2
			  AND deleted_at IS NULL
		)
	`

	const withExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM reservations
			WHERE property_id = $1
			  AND confirmation_code = $2
			  AND id <> $3
			  AND deleted_at IS NULL
		)
	`

	var exists bool
	var err error

	if excludeID == nil {
		err = db.QueryRow(
			ctx,
			withoutExclusion,
			propertyID.String(),
			NormalizeConfirmationCode(
				confirmationCode,
			),
		).Scan(&exists)
	} else {
		err = db.QueryRow(
			ctx,
			withExclusion,
			propertyID.String(),
			NormalizeConfirmationCode(
				confirmationCode,
			),
			excludeID.String(),
		).Scan(&exists)
	}

	if err != nil {
		return false, ErrReservationPersistence(
			operationReservationConfirmationExists,
			err,
		)
	}

	return exists, nil
}

func (r *PostgresRepository) ExistsExternalReference(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	source Source,
	externalReference string,
	excludeID *identifiers.ID,
) (bool, error) {
	externalReference = strings.TrimSpace(
		externalReference,
	)

	if externalReference == "" {
		return false, nil
	}

	const withoutExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM reservations
			WHERE property_id = $1
			  AND source = $2
			  AND external_reference = $3
			  AND deleted_at IS NULL
		)
	`

	const withExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM reservations
			WHERE property_id = $1
			  AND source = $2
			  AND external_reference = $3
			  AND id <> $4
			  AND deleted_at IS NULL
		)
	`

	var exists bool
	var err error

	if excludeID == nil {
		err = db.QueryRow(
			ctx,
			withoutExclusion,
			propertyID.String(),
			source.String(),
			externalReference,
		).Scan(&exists)
	} else {
		err = db.QueryRow(
			ctx,
			withExclusion,
			propertyID.String(),
			source.String(),
			externalReference,
			excludeID.String(),
		).Scan(&exists)
	}

	if err != nil {
		return false, ErrReservationPersistence(
			operationReservationExternalReferenceExists,
			err,
		)
	}

	return exists, nil
}

// -------------------------------------------------------------------------
// Reservation Listing
// -------------------------------------------------------------------------

func (r *PostgresRepository) ListReservations(
	ctx context.Context,
	db database.Querier,
	filter ListFilter,
	page pagination.Params,
) ([]Reservation, int64, error) {
	where, arguments := buildReservationWhere(
		filter,
	)

	countQuery := `
		SELECT COUNT(*)
		FROM reservations
	` + where

	var total int64

	if err := db.QueryRow(
		ctx,
		countQuery,
		arguments...,
	).Scan(&total); err != nil {
		return nil, 0, ErrReservationPersistence(
			operationReservationList,
			err,
		)
	}

	if total == 0 {
		return []Reservation{}, 0, nil
	}

	limitPosition := len(arguments) + 1
	offsetPosition := len(arguments) + 2

	query := fmt.Sprintf(
		`
			SELECT
				%s
			FROM reservations
			%s
			ORDER BY
				check_in_date ASC,
				created_at DESC,
				id ASC
			LIMIT $%d
			OFFSET $%d
		`,
		reservationColumns,
		where,
		limitPosition,
		offsetPosition,
	)

	queryArguments := append(
		append([]any(nil), arguments...),
		page.Limit(),
		page.Offset(),
	)

	rows, err := db.Query(
		ctx,
		query,
		queryArguments...,
	)
	if err != nil {
		return nil, 0, ErrReservationPersistence(
			operationReservationList,
			err,
		)
	}
	defer rows.Close()

	reservations := make(
		[]Reservation,
		0,
		page.Limit(),
	)

	for rows.Next() {
		reservation, scanErr :=
			scanReservation(rows)
		if scanErr != nil {
			return nil, 0,
				ErrReservationPersistence(
					operationReservationList,
					scanErr,
				)
		}

		reservations = append(
			reservations,
			*reservation,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, ErrReservationPersistence(
			operationReservationList,
			err,
		)
	}

	return reservations, total, nil
}

func (r *PostgresRepository) ListExpiredPendingReservations(
	ctx context.Context,
	db database.Querier,
	expiredAt time.Time,
	limit int,
) ([]Reservation, error) {
	query := `
		SELECT ` + reservationColumns + `
		FROM reservations
		WHERE status = 'PENDING'
		  AND hold_expires_at IS NOT NULL
		  AND hold_expires_at <= $1
		  AND deleted_at IS NULL
		ORDER BY hold_expires_at ASC, id ASC
		LIMIT $2
	`
	rows, err := db.Query(ctx, query, expiredAt.UTC(), limit)
	if err != nil {
		return nil, ErrReservationPersistence(
			operationReservationList,
			err,
		)
	}
	defer rows.Close()
	expired := make([]Reservation, 0, limit)
	for rows.Next() {
		reservation, scanErr := scanReservation(rows)
		if scanErr != nil {
			return nil, ErrReservationPersistence(
				operationReservationList,
				scanErr,
			)
		}
		expired = append(expired, *reservation)
	}
	if err := rows.Err(); err != nil {
		return nil, ErrReservationPersistence(
			operationReservationList,
			err,
		)
	}
	return expired, nil
}

// -------------------------------------------------------------------------
// Reservation Updates / Lifecycle
// -------------------------------------------------------------------------

func (r *PostgresRepository) UpdateReservation(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
	input UpdateReservation,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE reservations
		SET
			guest_first_name = $3,
			guest_last_name = $4,
			guest_email = $5,
			guest_phone = $6,
			guest_travel_from_country = $7,
			guest_travel_to_country = $8,
			special_requests = $9,
			external_reference = $10,
			updated_at = $11
		WHERE property_id = $1
		  AND id = $2
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		reservationID.String(),
		strings.TrimSpace(
			input.Guest.FirstName,
		),
		strings.TrimSpace(
			input.Guest.LastName,
		),
		normalizeReservationOptionalEmail(
			input.Guest.Email,
		),
		normalizeReservationOptional(
			input.Guest.Phone,
		),
		normalizeReservationOptional(
			input.Guest.TravelFromCountry,
		),
		normalizeReservationOptional(
			input.Guest.TravelToCountry,
		),
		normalizeReservationOptional(
			input.SpecialRequests,
		),
		normalizeReservationOptional(
			input.ExternalReference,
		),
		updatedAt,
	)
	if err != nil {
		existing, findErr :=
			r.GetReservationByPropertyAndID(
				ctx,
				db,
				propertyID,
				reservationID,
			)

		if findErr == nil {
			return translateReservationWriteError(
				err,
				existing,
				operationReservationUpdate,
			)
		}

		return ErrReservationPersistence(
			operationReservationUpdate,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrReservationPropertyMismatch()
	}

	return nil
}

func (r *PostgresRepository) ConfirmReservation(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
	confirmedAt time.Time,
) error {
	const query = `
		UPDATE reservations
		SET
			status = 'CONFIRMED',
			confirmed_at = $3,
			cancelled_at = NULL,
			cancellation_reason = NULL,
			hold_expires_at = NULL,
			updated_at = $3
		WHERE property_id = $1
		  AND id = $2
		  AND status = 'PENDING'
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		reservationID.String(),
		confirmedAt,
	)
	if err != nil {
		return translateReservationOperationError(
			err,
			operationReservationConfirm,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	reservation, err :=
		r.GetReservationByPropertyAndID(
			ctx,
			db,
			propertyID,
			reservationID,
		)
	if err != nil {
		return err
	}

	if reservation.IsDeleted() {
		return ErrReservationDeleted(
			reservationID,
		)
	}

	if reservation.Status == StatusConfirmed {
		return ErrReservationAlreadyConfirmed(
			reservationID,
		)
	}

	return ErrInvalidReservationTransition(
		reservation.Status,
		StatusConfirmed,
	)
}

func (r *PostgresRepository) CancelReservation(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
	reason *string,
	cancelledAt time.Time,
) error {
	const query = `
		UPDATE reservations
		SET
			status = 'CANCELLED',
			cancelled_at = $3,
			cancellation_reason = $4,
			hold_expires_at = NULL,
			updated_at = $3
		WHERE property_id = $1
		  AND id = $2
		  AND status IN (
				'PENDING',
				'CONFIRMED'
		  )
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		reservationID.String(),
		cancelledAt,
		normalizeReservationOptional(reason),
	)
	if err != nil {
		return translateReservationOperationError(
			err,
			operationReservationCancel,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	reservation, err :=
		r.GetReservationByPropertyAndID(
			ctx,
			db,
			propertyID,
			reservationID,
		)
	if err != nil {
		return err
	}

	if reservation.IsDeleted() {
		return ErrReservationDeleted(
			reservationID,
		)
	}

	if reservation.Status == StatusCancelled {
		return ErrReservationAlreadyCancelled(
			reservationID,
		)
	}

	return ErrReservationCannotCancel(
		reservationID,
		reservation.Status,
	)
}

func (r *PostgresRepository) SoftDeleteReservation(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
	deletedAt time.Time,
) error {
	const query = `
		UPDATE reservations
		SET
			deleted_at = $3,
			updated_at = $3
		WHERE property_id = $1
		  AND id = $2
		  AND status = 'CANCELLED'
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		reservationID.String(),
		deletedAt,
	)
	if err != nil {
		return translateReservationOperationError(
			err,
			operationReservationDelete,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	reservation, err :=
		r.GetReservationByPropertyAndID(
			ctx,
			db,
			propertyID,
			reservationID,
		)
	if err != nil {
		return err
	}

	if reservation.IsDeleted() {
		return ErrReservationDeleted(
			reservationID,
		)
	}

	return ErrReservationNotCancelled(
		reservationID,
	)
}

// -------------------------------------------------------------------------
// Locking
// -------------------------------------------------------------------------

func (r *PostgresRepository) GetReservationForUpdate(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
) (*Reservation, error) {
	query := `
		SELECT
			` + reservationColumns + `
		FROM reservations
		WHERE property_id = $1
		  AND id = $2
		FOR UPDATE
	`

	reservation, err := scanReservation(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			reservationID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrReservationPropertyMismatch()
		}

		return nil, translateReservationOperationError(
			err,
			operationReservationLock,
		)
	}

	return reservation, nil
}

func (r *PostgresRepository) LockInventory(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
) error {
	// hashtextextended generates a deterministic 64-bit key from the complete
	// property/room-type business identity.
	//
	// pg_advisory_xact_lock is held until the surrounding transaction ends.
	const query = `
		SELECT pg_advisory_xact_lock(
			hashtextextended(
				$1,
				0
			)
		)
	`

	key := propertyID.String() +
		":" +
		roomTypeID.String()

	if err := db.QueryRow(
		ctx,
		query,
		key,
	).Scan(new(any)); err != nil {
		return translateReservationOperationError(
			err,
			operationReservationInventoryLock,
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Reservation Nights
// -------------------------------------------------------------------------

func (r *PostgresRepository) CreateReservationNights(
	ctx context.Context,
	db database.Querier,
	nights []Night,
) error {
	const query = `
		INSERT INTO reservation_nights (
			reservation_id,
			property_id,
			room_type_id,
			stay_date,
			units,
			created_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6
		)
	`

	for _, night := range nights {
		_, err := db.Exec(
			ctx,
			query,
			night.ReservationID.String(),
			night.PropertyID.String(),
			night.RoomTypeID.String(),
			NormalizeDate(night.Date),
			night.Units,
			night.CreatedAt,
		)
		if err != nil {
			return translateReservationNightWriteError(
				err,
				night,
			)
		}
	}

	return nil
}

func (r *PostgresRepository) ListReservationNights(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
) ([]Night, error) {
	query := `
		SELECT
			` + reservationNightColumns + `
		FROM reservation_nights
		WHERE property_id = $1
		  AND reservation_id = $2
		ORDER BY stay_date ASC
	`

	rows, err := db.Query(
		ctx,
		query,
		propertyID.String(),
		reservationID.String(),
	)
	if err != nil {
		return nil, ErrReservationPersistence(
			operationReservationNightList,
			err,
		)
	}
	defer rows.Close()

	nights := make([]Night, 0)

	for rows.Next() {
		night, scanErr := scanReservationNight(
			rows,
		)
		if scanErr != nil {
			return nil, ErrReservationPersistence(
				operationReservationNightList,
				scanErr,
			)
		}

		nights = append(nights, *night)
	}

	if err := rows.Err(); err != nil {
		return nil, ErrReservationPersistence(
			operationReservationNightList,
			err,
		)
	}

	return nights, nil
}

func (r *PostgresRepository) DeleteReservationNights(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
) error {
	const query = `
		DELETE FROM reservation_nights
		WHERE property_id = $1
		  AND reservation_id = $2
	`

	if _, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		reservationID.String(),
	); err != nil {
		return ErrReservationPersistence(
			operationReservationNightDelete,
			err,
		)
	}

	return nil
}

func (r *PostgresRepository) ReplaceReservationNights(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
	nights []Night,
) error {
	if err := r.DeleteReservationNights(
		ctx,
		db,
		propertyID,
		reservationID,
	); err != nil {
		return ErrReservationPersistence(
			operationReservationNightReplace,
			err,
		)
	}

	if err := r.CreateReservationNights(
		ctx,
		db,
		nights,
	); err != nil {
		return ErrReservationPersistence(
			operationReservationNightReplace,
			err,
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Price Nights
// -------------------------------------------------------------------------

func (r *PostgresRepository) CreatePriceNights(
	ctx context.Context,
	db database.Querier,
	nights []PriceNight,
) error {
	const query = `
		INSERT INTO reservation_price_nights (
			reservation_id,
			property_id,
			stay_date,
			currency,
			base_rate,
			occupancy_supplement,
			total,
			created_at
		)
		VALUES (
			$1, $2, $3, $4,
			$5::numeric,
			$6::numeric,
			$7::numeric,
			$8
		)
	`

	for _, night := range nights {
		_, err := db.Exec(
			ctx,
			query,
			night.ReservationID.String(),
			night.PropertyID.String(),
			NormalizeDate(night.Date),
			NormalizeCurrency(
				night.Currency,
			),
			night.BaseRate.String(),
			night.OccupancySupplement.String(),
			night.Total.String(),
			night.CreatedAt,
		)
		if err != nil {
			return translateReservationPriceNightWriteError(
				err,
				night,
			)
		}
	}

	return nil
}

func (r *PostgresRepository) ListPriceNights(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
) ([]PriceNight, error) {
	query := `
		SELECT
			` + reservationPriceNightColumns + `
		FROM reservation_price_nights
		WHERE property_id = $1
		  AND reservation_id = $2
		ORDER BY stay_date ASC
	`

	rows, err := db.Query(
		ctx,
		query,
		propertyID.String(),
		reservationID.String(),
	)
	if err != nil {
		return nil, ErrReservationPersistence(
			operationReservationPriceNightList,
			err,
		)
	}
	defer rows.Close()

	nights := make([]PriceNight, 0)

	for rows.Next() {
		night, scanErr :=
			scanReservationPriceNight(rows)
		if scanErr != nil {
			return nil, ErrReservationPersistence(
				operationReservationPriceNightList,
				scanErr,
			)
		}

		nights = append(nights, *night)
	}

	if err := rows.Err(); err != nil {
		return nil, ErrReservationPersistence(
			operationReservationPriceNightList,
			err,
		)
	}

	return nights, nil
}

func (r *PostgresRepository) ReplacePriceNights(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
	nights []PriceNight,
) error {
	const deleteQuery = `
		DELETE FROM reservation_price_nights
		WHERE property_id = $1
		  AND reservation_id = $2
	`

	if _, err := db.Exec(
		ctx,
		deleteQuery,
		propertyID.String(),
		reservationID.String(),
	); err != nil {
		return ErrReservationPersistence(
			operationReservationPriceNightReplace,
			err,
		)
	}

	if err := r.CreatePriceNights(
		ctx,
		db,
		nights,
	); err != nil {
		return ErrReservationPersistence(
			operationReservationPriceNightReplace,
			err,
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Stay / Price Snapshot
// -------------------------------------------------------------------------

func (r *PostgresRepository) UpdateStayAndPriceSnapshot(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
	change ChangeStay,
	currency string,
	accommodationTotal pricing.Money,
	updatedAt time.Time,
) error {
	stay := NormalizeStay(change.Stay)

	const query = `
		UPDATE reservations
		SET
			check_in_date = $3,
			check_out_date = $4,
			adults = $5,
			children = $6,
			units = $7,
			currency = $8,
			accommodation_total = $9::numeric,
			updated_at = $10
		WHERE property_id = $1
		  AND id = $2
		  AND status IN (
				'PENDING',
				'CONFIRMED'
		  )
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		reservationID.String(),
		stay.CheckIn,
		stay.CheckOut,
		change.Occupancy.Adults,
		change.Occupancy.Children,
		change.Units,
		NormalizeCurrency(currency),
		accommodationTotal.String(),
		updatedAt,
	)
	if err != nil {
		return translateReservationOperationError(
			err,
			operationReservationChangeStay,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	reservation, err :=
		r.GetReservationByPropertyAndID(
			ctx,
			db,
			propertyID,
			reservationID,
		)
	if err != nil {
		return err
	}

	if reservation.IsDeleted() {
		return ErrReservationDeleted(
			reservationID,
		)
	}

	return ErrInvalidReservationTransition(
		reservation.Status,
		reservation.Status,
	)
}

// -------------------------------------------------------------------------
// Aggregate
// -------------------------------------------------------------------------

func (r *PostgresRepository) GetAggregate(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
) (*Aggregate, error) {
	reservation, err :=
		r.GetReservationByPropertyAndID(
			ctx,
			db,
			propertyID,
			reservationID,
		)
	if err != nil {
		return nil, err
	}

	nights, err := r.ListReservationNights(
		ctx,
		db,
		propertyID,
		reservationID,
	)
	if err != nil {
		return nil, err
	}

	priceNights, err := r.ListPriceNights(
		ctx,
		db,
		propertyID,
		reservationID,
	)
	if err != nil {
		return nil, err
	}

	return &Aggregate{
		Reservation: *reservation,
		Nights:      nights,
		PriceNights: priceNights,
	}, nil
}

// -------------------------------------------------------------------------
// Availability Consumption
// -------------------------------------------------------------------------

func (r *PostgresRepository) ConsumedUnits(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	period availability.DatePeriod,
) ([]availability.Consumption, error) {
	period = availability.NormalizeDatePeriod(
		period,
	)

	const query = `
		SELECT
			stay_date,
			SUM(units)::bigint
		FROM reservation_nights
		WHERE property_id = $1
		  AND room_type_id = $2
		  AND stay_date >= $3
		  AND stay_date < $4
		GROUP BY stay_date
		ORDER BY stay_date ASC
	`

	rows, err := db.Query(
		ctx,
		query,
		propertyID.String(),
		roomTypeID.String(),
		period.StartDate,
		period.EndDate,
	)
	if err != nil {
		return nil, ErrReservationPersistence(
			operationReservationConsumption,
			err,
		)
	}
	defer rows.Close()

	result := make(
		[]availability.Consumption,
		0,
		period.Nights(),
	)

	for rows.Next() {
		var date time.Time
		var units int64

		if err := rows.Scan(
			&date,
			&units,
		); err != nil {
			return nil, ErrReservationPersistence(
				operationReservationConsumption,
				err,
			)
		}

		if units < 0 ||
			units > int64(maxIntValue()) {
			return nil, ErrInvalidConsumptionState(
				roomTypeID,
				date,
				int(units),
			)
		}

		result = append(
			result,
			availability.Consumption{
				Date: availability.NormalizeDate(
					date,
				),

				Units: int(units),
			},
		)
	}

	if err := rows.Err(); err != nil {
		return nil, ErrReservationPersistence(
			operationReservationConsumption,
			err,
		)
	}

	return result, nil
}

// -------------------------------------------------------------------------
// Query Builder
// -------------------------------------------------------------------------

func buildReservationWhere(
	filter ListFilter,
) (string, []any) {
	conditions := make([]string, 0, 12)
	arguments := make([]any, 0, 8)

	addArgument := func(value any) string {
		arguments = append(
			arguments,
			value,
		)

		return fmt.Sprintf(
			"$%d",
			len(arguments),
		)
	}

	if !filter.PropertyID.IsZero() {
		conditions = append(
			conditions,
			"property_id = "+
				addArgument(
					filter.PropertyID.String(),
				),
		)
	}

	if !filter.IncludeDeleted {
		conditions = append(
			conditions,
			"deleted_at IS NULL",
		)
	}

	if filter.RoomTypeID != nil {
		conditions = append(
			conditions,
			"room_type_id = "+
				addArgument(
					filter.RoomTypeID.String(),
				),
		)
	}

	if filter.RatePlanID != nil {
		conditions = append(
			conditions,
			"rate_plan_id = "+
				addArgument(
					filter.RatePlanID.String(),
				),
		)
	}

	if filter.Status != nil {
		conditions = append(
			conditions,
			"status = "+
				addArgument(
					filter.Status.String(),
				),
		)
	}

	if filter.Source != nil {
		conditions = append(
			conditions,
			"source = "+
				addArgument(
					filter.Source.String(),
				),
		)
	}

	if filter.StayOverlapping != nil {
		stay := NormalizeStay(
			*filter.StayOverlapping,
		)

		startPlaceholder := addArgument(
			stay.CheckIn,
		)

		endPlaceholder := addArgument(
			stay.CheckOut,
		)

		conditions = append(
			conditions,
			"check_in_date < "+
				endPlaceholder,
			"check_out_date > "+
				startPlaceholder,
		)
	}

	if filter.ConfirmationCode != nil {
		code := NormalizeConfirmationCode(
			*filter.ConfirmationCode,
		)

		if code != "" {
			conditions = append(
				conditions,
				"confirmation_code = "+
					addArgument(code),
			)
		}
	}

	if filter.GuestEmail != nil {
		email := NormalizeEmail(
			*filter.GuestEmail,
		)

		if email != "" {
			conditions = append(
				conditions,
				"lower(guest_email) = "+
					addArgument(email),
			)
		}
	}

	search := strings.TrimSpace(
		filter.Search,
	)

	if search != "" {
		placeholder := addArgument(
			"%" +
				escapeReservationLike(search) +
				"%",
		)

		conditions = append(
			conditions,
			`(
				confirmation_code ILIKE `+
				placeholder+` ESCAPE '\'
				OR guest_first_name ILIKE `+
				placeholder+` ESCAPE '\'
				OR guest_last_name ILIKE `+
				placeholder+` ESCAPE '\'
				OR guest_email ILIKE `+
				placeholder+` ESCAPE '\'
				OR external_reference ILIKE `+
				placeholder+` ESCAPE '\'
			)`,
		)
	}

	if len(conditions) == 0 {
		return "", arguments
	}

	return "WHERE " + strings.Join(
		conditions,
		" AND ",
	), arguments
}

// -------------------------------------------------------------------------
// Scanners
// -------------------------------------------------------------------------

func scanReservation(
	row pgx.Row,
) (*Reservation, error) {
	var reservation Reservation

	var id string
	var propertyID string
	var roomTypeID string
	var ratePlanID string

	var status string
	var source string

	var accommodationTotal string

	err := row.Scan(
		&id,
		&propertyID,
		&roomTypeID,
		&ratePlanID,
		&reservation.ConfirmationCode,
		&status,
		&reservation.Stay.CheckIn,
		&reservation.Stay.CheckOut,
		&reservation.Occupancy.Adults,
		&reservation.Occupancy.Children,
		&reservation.Units,
		&reservation.Guest.FirstName,
		&reservation.Guest.LastName,
		&reservation.Guest.Email,
		&reservation.Guest.Phone,
		&reservation.Guest.TravelFromCountry,
		&reservation.Guest.TravelToCountry,
		&reservation.SpecialRequests,
		&reservation.Currency,
		&accommodationTotal,
		&source,
		&reservation.ExternalReference,
		&reservation.CreatedAt,
		&reservation.UpdatedAt,
		&reservation.ConfirmedAt,
		&reservation.CancelledAt,
		&reservation.CancellationReason,
		&reservation.HoldExpiresAt,
		&reservation.DeletedAt,
	)
	if err != nil {
		return nil, err
	}

	parsedID, err := identifiers.Parse(id)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored reservation identifier: %w",
			err,
		)
	}

	parsedPropertyID, err :=
		identifiers.Parse(propertyID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored reservation property identifier: %w",
			err,
		)
	}

	parsedRoomTypeID, err :=
		identifiers.Parse(roomTypeID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored reservation room type identifier: %w",
			err,
		)
	}

	parsedRatePlanID, err :=
		identifiers.Parse(ratePlanID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored reservation rate plan identifier: %w",
			err,
		)
	}

	parsedStatus := ParseStatus(status)
	if !parsedStatus.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored reservation status %q",
			status,
		)
	}

	parsedSource := ParseSource(source)
	if !parsedSource.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored reservation source %q",
			source,
		)
	}

	parsedTotal, err := pricing.ParseMoney(
		accommodationTotal,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored reservation accommodation total: %w",
			err,
		)
	}

	reservation.ID = parsedID
	reservation.PropertyID = parsedPropertyID
	reservation.RoomTypeID = parsedRoomTypeID
	reservation.RatePlanID = parsedRatePlanID

	reservation.Status = parsedStatus

	reservation.Stay = NormalizeStay(
		reservation.Stay,
	)

	reservation.Currency = NormalizeCurrency(
		reservation.Currency,
	)

	reservation.AccommodationTotal =
		parsedTotal

	reservation.Source = parsedSource

	return &reservation, nil
}

func scanReservationNight(
	row pgx.Row,
) (*Night, error) {
	var night Night

	var reservationID string
	var propertyID string
	var roomTypeID string

	if err := row.Scan(
		&reservationID,
		&propertyID,
		&roomTypeID,
		&night.Date,
		&night.Units,
		&night.CreatedAt,
	); err != nil {
		return nil, err
	}

	parsedReservationID, err :=
		identifiers.Parse(reservationID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored reservation-night reservation identifier: %w",
			err,
		)
	}

	parsedPropertyID, err :=
		identifiers.Parse(propertyID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored reservation-night property identifier: %w",
			err,
		)
	}

	parsedRoomTypeID, err :=
		identifiers.Parse(roomTypeID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored reservation-night room type identifier: %w",
			err,
		)
	}

	night.ReservationID = parsedReservationID
	night.PropertyID = parsedPropertyID
	night.RoomTypeID = parsedRoomTypeID
	night.Date = NormalizeDate(night.Date)

	return &night, nil
}

func scanReservationPriceNight(
	row pgx.Row,
) (*PriceNight, error) {
	var night PriceNight

	var reservationID string
	var propertyID string

	var baseRate string
	var supplement string
	var total string

	if err := row.Scan(
		&reservationID,
		&propertyID,
		&night.Date,
		&night.Currency,
		&baseRate,
		&supplement,
		&total,
		&night.CreatedAt,
	); err != nil {
		return nil, err
	}

	parsedReservationID, err :=
		identifiers.Parse(reservationID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored price-night reservation identifier: %w",
			err,
		)
	}

	parsedPropertyID, err :=
		identifiers.Parse(propertyID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored price-night property identifier: %w",
			err,
		)
	}

	parsedBaseRate, err :=
		pricing.ParseMoney(baseRate)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored price-night base rate: %w",
			err,
		)
	}

	parsedSupplement, err :=
		pricing.ParseMoney(supplement)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored price-night supplement: %w",
			err,
		)
	}

	parsedTotal, err :=
		pricing.ParseMoney(total)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored price-night total: %w",
			err,
		)
	}

	night.ReservationID = parsedReservationID
	night.PropertyID = parsedPropertyID
	night.Date = NormalizeDate(night.Date)

	night.Currency = NormalizeCurrency(
		night.Currency,
	)

	night.BaseRate = parsedBaseRate
	night.OccupancySupplement =
		parsedSupplement
	night.Total = parsedTotal

	return &night, nil
}

// -------------------------------------------------------------------------
// Constraint / Concurrency Translation
// -------------------------------------------------------------------------

func translateReservationWriteError(
	err error,
	reservation *Reservation,
	operation string,
) error {
	if isReservationConcurrencyError(err) {
		return ErrReservationConcurrency(err)
	}

	switch reservationConstraintName(err) {
	case constraintReservationConfirmationUnique:
		return ErrConfirmationCodeAlreadyExists(
			reservation.PropertyID,
			reservation.ConfirmationCode,
		)

	case constraintReservationExternalReferenceUnique:
		reference := ""

		if reservation.ExternalReference != nil {
			reference = *reservation.ExternalReference
		}

		return ErrExternalReferenceAlreadyExists(
			reservation.PropertyID,
			reservation.Source,
			reference,
		)

	case constraintReservationRoomTypeProperty:
		return ErrRoomTypePropertyMismatch()

	case constraintReservationRatePlanProperty:
		return ErrRatePlanPropertyMismatch()

	default:
		return ErrReservationPersistence(
			operation,
			err,
		)
	}
}

func translateReservationNightWriteError(
	err error,
	night Night,
) error {
	if isReservationConcurrencyError(err) {
		return ErrReservationConcurrency(err)
	}

	switch reservationConstraintName(err) {
	case constraintReservationNightPrimary:
		return ErrInventoryNightMismatch(
			night.ReservationID,
		)

	case constraintReservationNightReservationProperty,
		constraintReservationNightRoomTypeProperty:
		return ErrInventoryNightMismatch(
			night.ReservationID,
		)

	default:
		return ErrReservationPersistence(
			operationReservationNightCreate,
			err,
		)
	}
}

func translateReservationPriceNightWriteError(
	err error,
	night PriceNight,
) error {
	if isReservationConcurrencyError(err) {
		return ErrReservationConcurrency(err)
	}

	switch reservationConstraintName(err) {
	case constraintReservationPriceNightPrimary,
		constraintReservationPriceNightReservationProperty:
		return ErrPricingStayMismatch(
			Stay{
				CheckIn: night.Date,
				CheckOut: night.Date.AddDate(
					0,
					0,
					1,
				),
			},
		)

	default:
		return ErrReservationPersistence(
			operationReservationPriceNightCreate,
			err,
		)
	}
}

func translateReservationOperationError(
	err error,
	operation string,
) error {
	if isReservationConcurrencyError(err) {
		return ErrReservationConcurrency(err)
	}

	return ErrReservationPersistence(
		operation,
		err,
	)
}

func reservationConstraintName(
	err error,
) string {
	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		return ""
	}

	if pgErr.Code !=
		reservationSQLStateUniqueViolation &&
		pgErr.Code !=
			reservationSQLStateForeignKeyViolation {
		return ""
	}

	return pgErr.ConstraintName
}

func isReservationConcurrencyError(
	err error,
) bool {
	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		return false
	}

	switch pgErr.Code {
	case reservationSQLStateSerializationFailure,
		reservationSQLStateDeadlockDetected,
		reservationSQLStateLockNotAvailable:
		return true

	default:
		return false
	}
}

// -------------------------------------------------------------------------
// Common Helpers
// -------------------------------------------------------------------------

func normalizeReservationOptional(
	value *string,
) any {
	if value == nil {
		return nil
	}

	normalized := strings.TrimSpace(
		*value,
	)

	if normalized == "" {
		return nil
	}

	return normalized
}

func normalizeReservationOptionalEmail(
	value *string,
) any {
	if value == nil {
		return nil
	}

	normalized := NormalizeEmail(
		*value,
	)

	if normalized == "" {
		return nil
	}

	return normalized
}

func escapeReservationLike(
	value string,
) string {
	replacer := strings.NewReplacer(
		`\`,
		`\\`,
		`%`,
		`\%`,
		`_`,
		`\_`,
	)

	return replacer.Replace(value)
}

func maxIntValue() int {
	return int(^uint(0) >> 1)
}
