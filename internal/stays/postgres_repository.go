package stays

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

const (
	staySQLStateUniqueViolation     = "23505"
	staySQLStateForeignKeyViolation = "23503"

	constraintStayReservationUnique = "stays_property_reservation_uidx"

	constraintStayReservationProperty = "stays_reservation_property_fk"

	constraintStayRoomTypeProperty = "stays_room_type_property_fk"

	constraintStayRoomProperty = "stays_room_property_fk"

	constraintStayGuestProperty = "stays_guest_property_fk"

	constraintStayOccupiedRoomUnique = "stays_checked_in_room_uidx"

	operationStayExistsForReservation = "stays.exists_for_reservation"

	operationStayFindByID = "stays.find_by_id"

	operationStayFindByReservation = "stays.find_by_reservation"

	operationStayLock = "stays.lock"

	operationStayRoomLock = "stays.room.lock"

	operationStayRoomOccupied = "stays.room.occupied"

	staySQLStateSerializationFailure = "40001"
	staySQLStateDeadlockDetected     = "40P01"
	staySQLStateLockNotAvailable     = "55P03"
)

const stayColumns = `
	id,
	property_id,
	reservation_id,
	room_type_id,
	room_id,
	status,
	scheduled_check_in,
	scheduled_check_out,
	actual_check_in,
	actual_check_out,
	guest_id,
	notes,
	created_at,
	updated_at,
	deleted_at
`

// PostgresRepository implements Repository using PostgreSQL and pgx.
type PostgresRepository struct{}

// NewPostgresRepository creates a PostgreSQL-backed stay repository.
func NewPostgresRepository() *PostgresRepository {
	return &PostgresRepository{}
}

var _ Repository = (*PostgresRepository)(nil)

// -------------------------------------------------------------------------
// Creation
// -------------------------------------------------------------------------

func (r *PostgresRepository) Create(
	ctx context.Context,
	db database.Querier,
	stay *Stay,
) error {
	if stay == nil {
		return ErrCreatePersistence(
			errors.New("stay must not be nil"),
		)
	}

	const query = `
		INSERT INTO stays (
			id,
			property_id,
			reservation_id,
			room_type_id,
			room_id,
			status,
			scheduled_check_in,
			scheduled_check_out,
			actual_check_in,
			actual_check_out,
			guest_id,
			notes,
			created_at,
			updated_at,
			deleted_at
		)
		VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10,
			$11, $12, $13, $14, $15
		)
	`

	_, err := db.Exec(
		ctx,
		query,
		stay.ID.String(),
		stay.PropertyID.String(),
		stay.ReservationID.String(),
		stay.RoomTypeID.String(),
		stayOptionalIdentifier(stay.RoomID),
		stay.Status.String(),
		NormalizeDate(stay.ScheduledCheckIn),
		NormalizeDate(stay.ScheduledCheckOut),
		stay.ActualCheckIn,
		stay.ActualCheckOut,
		stayOptionalIdentifier(stay.GuestID),
		stayOptionalString(stay.Notes),
		stay.CreatedAt,
		stay.UpdatedAt,
		stay.DeletedAt,
	)
	if err != nil {
		return translateStayWriteError(
			err,
			stay,
			operationStayCreate,
		)
	}

	return nil
}

func (r *PostgresRepository) ExistsForReservation(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
	excludeStayID *identifiers.ID,
) (bool, error) {
	const withoutExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM stays
			WHERE property_id = $1
			  AND reservation_id = $2
			  AND deleted_at IS NULL
		)
	`

	const withExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM stays
			WHERE property_id = $1
			  AND reservation_id = $2
			  AND id <> $3
			  AND deleted_at IS NULL
		)
	`

	var exists bool
	var err error

	if excludeStayID == nil {
		err = db.QueryRow(
			ctx,
			withoutExclusion,
			propertyID.String(),
			reservationID.String(),
		).Scan(&exists)
	} else {
		err = db.QueryRow(
			ctx,
			withExclusion,
			propertyID.String(),
			reservationID.String(),
			excludeStayID.String(),
		).Scan(&exists)
	}

	if err != nil {
		return false, ErrPersistence(
			operationStayExistsForReservation,
			err,
		)
	}

	return exists, nil
}

// -------------------------------------------------------------------------
// Retrieval
// -------------------------------------------------------------------------

func (r *PostgresRepository) GetByID(
	ctx context.Context,
	db database.Querier,
	stayID identifiers.ID,
) (*Stay, error) {
	query := `
		SELECT
			` + stayColumns + `
		FROM stays
		WHERE id = $1
	`

	stay, err := scanStay(
		db.QueryRow(
			ctx,
			query,
			stayID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound(stayID)
		}

		return nil, ErrPersistence(
			operationStayFindByID,
			err,
		)
	}

	return stay, nil
}

func (r *PostgresRepository) GetByPropertyAndID(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	stayID identifiers.ID,
) (*Stay, error) {
	query := `
		SELECT
			` + stayColumns + `
		FROM stays
		WHERE property_id = $1
		  AND id = $2
	`

	stay, err := scanStay(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			stayID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPropertyMismatch()
		}

		return nil, ErrGetPersistence(err)
	}

	return stay, nil
}

func (r *PostgresRepository) GetByReservation(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
) (*Stay, error) {
	query := `
		SELECT
			` + stayColumns + `
		FROM stays
		WHERE property_id = $1
		  AND reservation_id = $2
		  AND deleted_at IS NULL
	`

	stay, err := scanStay(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			reservationID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound("")
		}

		return nil, ErrPersistence(
			operationStayFindByReservation,
			err,
		)
	}

	return stay, nil
}

func (r *PostgresRepository) GetForUpdate(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	stayID identifiers.ID,
) (*Stay, error) {
	query := `
		SELECT
			` + stayColumns + `
		FROM stays
		WHERE property_id = $1
		  AND id = $2
		FOR UPDATE
	`

	stay, err := scanStay(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			stayID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPropertyMismatch()
		}

		return nil, translateStayOperationError(
			err,
			operationStayLock,
		)
	}

	return stay, nil
}

// -------------------------------------------------------------------------
// Listing
// -------------------------------------------------------------------------

func (r *PostgresRepository) List(
	ctx context.Context,
	db database.Querier,
	filter ListFilter,
	page pagination.Params,
) ([]Stay, int64, error) {
	where, arguments := buildStayWhere(filter)

	countQuery := `
		SELECT COUNT(*)
		FROM stays
	` + where

	var total int64

	if err := db.QueryRow(
		ctx,
		countQuery,
		arguments...,
	).Scan(&total); err != nil {
		return nil, 0, ErrListPersistence(err)
	}

	if total == 0 {
		return []Stay{}, 0, nil
	}

	limitPosition := len(arguments) + 1
	offsetPosition := len(arguments) + 2

	query := fmt.Sprintf(
		`
			SELECT
				%s
			FROM stays
			%s
			ORDER BY
				scheduled_check_in ASC,
				created_at ASC,
				id ASC
			LIMIT $%d
			OFFSET $%d
		`,
		stayColumns,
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
		return nil, 0, ErrListPersistence(err)
	}
	defer rows.Close()

	stays := make(
		[]Stay,
		0,
		page.Limit(),
	)

	for rows.Next() {
		stay, scanErr := scanStay(rows)
		if scanErr != nil {
			return nil, 0,
				ErrListPersistence(scanErr)
		}

		stays = append(stays, *stay)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, ErrListPersistence(err)
	}

	return stays, total, nil
}

// -------------------------------------------------------------------------
// Administrative Update
// -------------------------------------------------------------------------

func (r *PostgresRepository) Update(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	stayID identifiers.ID,
	input UpdateStay,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE stays
		SET
			guest_id = $3,
			notes = $4,
			updated_at = $5
		WHERE property_id = $1
		  AND id = $2
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		stayID.String(),
		stayOptionalIdentifier(input.GuestID),
		stayOptionalString(input.Notes),
		updatedAt,
	)
	if err != nil {
		candidate := &Stay{
			ID:         stayID,
			PropertyID: propertyID,
			GuestID:    input.GuestID,
		}

		return translateStayWriteError(
			err,
			candidate,
			operationStayUpdate,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrPropertyMismatch()
	}

	return nil
}

// -------------------------------------------------------------------------
// Room Assignment
// -------------------------------------------------------------------------

func (r *PostgresRepository) AssignRoom(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	stayID identifiers.ID,
	roomID identifiers.ID,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE stays
		SET
			room_id = $3,
			updated_at = $4
		WHERE property_id = $1
		  AND id = $2
		  AND status = 'EXPECTED'
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		stayID.String(),
		roomID.String(),
		updatedAt,
	)
	if err != nil {
		candidate := &Stay{
			ID:         stayID,
			PropertyID: propertyID,
			RoomID:     &roomID,
		}

		return translateStayWriteError(
			err,
			candidate,
			operationStayAssignRoom,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	return r.assignmentStateError(
		ctx,
		db,
		propertyID,
		stayID,
		roomID,
	)
}

func (r *PostgresRepository) ClearRoomAssignment(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	stayID identifiers.ID,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE stays
		SET
			room_id = NULL,
			updated_at = $3
		WHERE property_id = $1
		  AND id = $2
		  AND status = 'EXPECTED'
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		stayID.String(),
		updatedAt,
	)
	if err != nil {
		return ErrAssignRoomPersistence(err)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	stay, err := r.GetByPropertyAndID(
		ctx,
		db,
		propertyID,
		stayID,
	)
	if err != nil {
		return err
	}

	if stay.IsDeleted() {
		return ErrDeleted(stayID)
	}

	return ErrInvalidTransition(
		stay.Status,
		StatusExpected,
	)
}

func (r *PostgresRepository) LockRoom(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomID identifiers.ID,
) error {
	const query = `
		SELECT id
		FROM rooms
		WHERE property_id = $1
		  AND id = $2
		FOR UPDATE
	`

	var lockedRoomID string

	if err := db.QueryRow(
		ctx,
		query,
		propertyID.String(),
		roomID.String(),
	).Scan(&lockedRoomID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrRoomPropertyMismatch()
		}

		return translateStayOperationError(
			err,
			operationStayRoomLock,
		)
	}

	return nil
}

func (r *PostgresRepository) IsRoomOccupied(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomID identifiers.ID,
	excludeStayID *identifiers.ID,
) (bool, error) {
	const withoutExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM stays
			WHERE property_id = $1
			  AND room_id = $2
			  AND status = 'CHECKED_IN'
			  AND deleted_at IS NULL
		)
	`

	const withExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM stays
			WHERE property_id = $1
			  AND room_id = $2
			  AND status = 'CHECKED_IN'
			  AND id <> $3
			  AND deleted_at IS NULL
		)
	`

	var occupied bool
	var err error

	if excludeStayID == nil {
		err = db.QueryRow(
			ctx,
			withoutExclusion,
			propertyID.String(),
			roomID.String(),
		).Scan(&occupied)
	} else {
		err = db.QueryRow(
			ctx,
			withExclusion,
			propertyID.String(),
			roomID.String(),
			excludeStayID.String(),
		).Scan(&occupied)
	}

	if err != nil {
		return false, ErrPersistence(
			operationStayRoomOccupied,
			err,
		)
	}

	return occupied, nil
}

// -------------------------------------------------------------------------
// Check-In
// -------------------------------------------------------------------------

func (r *PostgresRepository) CheckIn(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	stayID identifiers.ID,
	roomID identifiers.ID,
	checkedInAt time.Time,
	notes *string,
) error {
	const query = `
		UPDATE stays
		SET
			room_id = $3,
			status = 'CHECKED_IN',
			actual_check_in = $4,
			actual_check_out = NULL,
			notes = COALESCE($5, notes),
			updated_at = $4
		WHERE property_id = $1
		  AND id = $2
		  AND status = 'EXPECTED'
		  AND actual_check_in IS NULL
		  AND actual_check_out IS NULL
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		stayID.String(),
		roomID.String(),
		checkedInAt,
		stayOptionalString(notes),
	)
	if err != nil {
		candidate := &Stay{
			ID:         stayID,
			PropertyID: propertyID,
			RoomID:     &roomID,
		}

		return translateStayWriteError(
			err,
			candidate,
			operationStayCheckIn,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	stay, err := r.GetByPropertyAndID(
		ctx,
		db,
		propertyID,
		stayID,
	)
	if err != nil {
		return err
	}

	if stay.IsDeleted() {
		return ErrDeleted(stayID)
	}

	switch stay.Status {
	case StatusCheckedIn:
		return ErrAlreadyCheckedIn(stayID)

	case StatusCheckedOut:
		return ErrAlreadyCheckedOut(stayID)

	default:
		return ErrCannotCheckIn(
			stayID,
			stay.Status,
		)
	}
}

// -------------------------------------------------------------------------
// Check-Out
// -------------------------------------------------------------------------

func (r *PostgresRepository) CheckOut(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	stayID identifiers.ID,
	checkedOutAt time.Time,
	notes *string,
) error {
	const query = `
		UPDATE stays
		SET
			status = 'CHECKED_OUT',
			actual_check_out = $3,
			notes = COALESCE($4, notes),
			updated_at = $3
		WHERE property_id = $1
		  AND id = $2
		  AND status = 'CHECKED_IN'
		  AND actual_check_in IS NOT NULL
		  AND actual_check_in <= $3
		  AND actual_check_out IS NULL
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		stayID.String(),
		checkedOutAt,
		stayOptionalString(notes),
	)
	if err != nil {
		return translateStayOperationError(
			err,
			operationStayCheckOut,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	stay, err := r.GetByPropertyAndID(
		ctx,
		db,
		propertyID,
		stayID,
	)
	if err != nil {
		return err
	}

	if stay.IsDeleted() {
		return ErrDeleted(stayID)
	}

	if stay.Status == StatusCheckedOut {
		return ErrAlreadyCheckedOut(stayID)
	}

	if stay.Status != StatusCheckedIn {
		return ErrNotCheckedIn(stayID)
	}

	if stay.ActualCheckIn != nil &&
		checkedOutAt.Before(*stay.ActualCheckIn) {
		return ErrCheckoutBeforeCheckIn(
			stayID,
		)
	}

	return ErrCannotCheckOut(
		stayID,
		stay.Status,
	)
}

// -------------------------------------------------------------------------
// Soft Delete
// -------------------------------------------------------------------------

func (r *PostgresRepository) SoftDelete(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	stayID identifiers.ID,
	deletedAt time.Time,
) error {
	const query = `
		UPDATE stays
		SET
			deleted_at = $3,
			updated_at = $3
		WHERE property_id = $1
		  AND id = $2
		  AND status = 'CHECKED_OUT'
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		stayID.String(),
		deletedAt,
	)
	if err != nil {
		return ErrDeletePersistence(err)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	stay, err := r.GetByPropertyAndID(
		ctx,
		db,
		propertyID,
		stayID,
	)
	if err != nil {
		return err
	}

	if stay.IsDeleted() {
		return ErrDeleted(stayID)
	}

	return ErrMustCheckOutBeforeDelete(stayID)
}

// -------------------------------------------------------------------------
// State Helpers
// -------------------------------------------------------------------------

func (r *PostgresRepository) assignmentStateError(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	stayID identifiers.ID,
	requestedRoomID identifiers.ID,
) error {
	stay, err := r.GetByPropertyAndID(
		ctx,
		db,
		propertyID,
		stayID,
	)
	if err != nil {
		return err
	}

	if stay.IsDeleted() {
		return ErrDeleted(stayID)
	}

	if stay.Status != StatusExpected {
		return ErrInvalidTransition(
			stay.Status,
			StatusExpected,
		)
	}

	if stay.RoomID != nil &&
		!stay.RoomID.IsZero() &&
		*stay.RoomID != requestedRoomID {
		return ErrRoomAssignmentConflict(
			stayID,
			*stay.RoomID,
			requestedRoomID,
		)
	}

	return ErrAssignRoomPersistence(
		errors.New(
			"room assignment did not modify the stay",
		),
	)
}

// -------------------------------------------------------------------------
// Query Builder
// -------------------------------------------------------------------------

func buildStayWhere(
	filter ListFilter,
) (string, []any) {
	conditions := make(
		[]string,
		0,
		12,
	)

	arguments := make(
		[]any,
		0,
		8,
	)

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

	if filter.ReservationID != nil {
		conditions = append(
			conditions,
			"reservation_id = "+
				addArgument(
					filter.ReservationID.String(),
				),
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

	if filter.RoomID != nil {
		conditions = append(
			conditions,
			"room_id = "+
				addArgument(
					filter.RoomID.String(),
				),
		)
	}

	if filter.GuestID != nil {
		conditions = append(
			conditions,
			"guest_id = "+
				addArgument(
					filter.GuestID.String(),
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

	if filter.ScheduledOverlapping != nil {
		period := NormalizeCalendarPeriod(
			*filter.ScheduledOverlapping,
		)

		startPlaceholder := addArgument(
			period.StartDate,
		)

		endPlaceholder := addArgument(
			period.EndDate,
		)

		conditions = append(
			conditions,
			"scheduled_check_in < "+
				endPlaceholder,
			"scheduled_check_out > "+
				startPlaceholder,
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
// Scanner
// -------------------------------------------------------------------------

func scanStay(
	row pgx.Row,
) (*Stay, error) {
	var stay Stay

	var id string
	var propertyID string
	var reservationID string
	var roomTypeID string

	var roomID *string
	var guestID *string

	var status string

	if err := row.Scan(
		&id,
		&propertyID,
		&reservationID,
		&roomTypeID,
		&roomID,
		&status,
		&stay.ScheduledCheckIn,
		&stay.ScheduledCheckOut,
		&stay.ActualCheckIn,
		&stay.ActualCheckOut,
		&guestID,
		&stay.Notes,
		&stay.CreatedAt,
		&stay.UpdatedAt,
		&stay.DeletedAt,
	); err != nil {
		return nil, err
	}

	parsedID, err := identifiers.Parse(id)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored stay identifier: %w",
			err,
		)
	}

	parsedPropertyID, err :=
		identifiers.Parse(propertyID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored stay property identifier: %w",
			err,
		)
	}

	parsedReservationID, err :=
		identifiers.Parse(reservationID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored stay reservation identifier: %w",
			err,
		)
	}

	parsedRoomTypeID, err :=
		identifiers.Parse(roomTypeID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored stay room type identifier: %w",
			err,
		)
	}

	parsedStatus := ParseStatus(status)
	if !parsedStatus.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored stay status %q",
			status,
		)
	}

	parsedRoomID, err :=
		parseOptionalStayIdentifier(
			roomID,
			"room",
		)
	if err != nil {
		return nil, err
	}

	parsedGuestID, err :=
		parseOptionalStayIdentifier(
			guestID,
			"guest",
		)
	if err != nil {
		return nil, err
	}

	stay.ID = parsedID
	stay.PropertyID = parsedPropertyID
	stay.ReservationID = parsedReservationID
	stay.RoomTypeID = parsedRoomTypeID
	stay.RoomID = parsedRoomID
	stay.GuestID = parsedGuestID
	stay.Status = parsedStatus

	stay.ScheduledCheckIn =
		NormalizeDate(
			stay.ScheduledCheckIn,
		)

	stay.ScheduledCheckOut =
		NormalizeDate(
			stay.ScheduledCheckOut,
		)

	stay.Notes = NormalizeOptionalString(
		stay.Notes,
	)

	return &stay, nil
}

func parseOptionalStayIdentifier(
	value *string,
	resource string,
) (*identifiers.ID, error) {
	if value == nil {
		return nil, nil
	}

	parsed, err := identifiers.Parse(*value)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored stay %s identifier: %w",
			resource,
			err,
		)
	}

	return &parsed, nil
}

// -------------------------------------------------------------------------
// Error Translation
// -------------------------------------------------------------------------

func translateStayWriteError(
	err error,
	stay *Stay,
	operation string,
) error {
	if isStayConcurrencyError(err) {
		return apperrorsConflict(
			operation,
		)
	}

	switch stayConstraintName(err) {
	case constraintStayReservationUnique:
		return ErrStayAlreadyExistsForReservation(
			stay.ReservationID,
		)

	case constraintStayReservationProperty:
		return ErrReservationPropertyMismatch()

	case constraintStayRoomTypeProperty:
		return ErrReservationStayMismatch(
			stay.ReservationID,
		)

	case constraintStayRoomProperty:
		return ErrRoomPropertyMismatch()

	case constraintStayGuestProperty:
		return ErrGuestPropertyMismatch()

	case constraintStayOccupiedRoomUnique:
		if stay.RoomID != nil {
			return ErrRoomAlreadyOccupied(
				*stay.RoomID,
			)
		}

		return ErrAssignRoomPersistence(err)

	default:
		return ErrPersistence(operation, err)
	}
}

func translateStayOperationError(
	err error,
	operation string,
) error {
	if isStayConcurrencyError(err) {
		return apperrorsConflict(operation)
	}

	return ErrPersistence(operation, err)
}

func stayConstraintName(
	err error,
) string {
	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		return ""
	}

	if pgErr.Code !=
		staySQLStateUniqueViolation &&
		pgErr.Code !=
			staySQLStateForeignKeyViolation {
		return ""
	}

	return pgErr.ConstraintName
}

func isStayConcurrencyError(
	err error,
) bool {
	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		return false
	}

	switch pgErr.Code {
	case staySQLStateSerializationFailure,
		staySQLStateDeadlockDetected,
		staySQLStateLockNotAvailable:
		return true

	default:
		return false
	}
}

// apperrorsConflict avoids introducing a second exported concurrency helper
// before service-level transaction behavior is defined.
func apperrorsConflict(
	operation string,
) error {
	return ErrPersistence(
		operation,
		errors.New(
			"concurrent stay state changed; retry the operation",
		),
	)
}

// -------------------------------------------------------------------------
// Argument Helpers
// -------------------------------------------------------------------------

func stayOptionalIdentifier(
	value *identifiers.ID,
) any {
	if value == nil ||
		value.IsZero() {
		return nil
	}

	return value.String()
}

func stayOptionalString(
	value *string,
) any {
	normalized := NormalizeOptionalString(
		value,
	)

	if normalized == nil {
		return nil
	}

	return *normalized
}
