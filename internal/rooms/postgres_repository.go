package rooms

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
	sqlStateUniqueViolation     = "23505"
	sqlStateForeignKeyViolation = "23503"

	constraintRoomTypeNameUnique = "room_types_property_name_uidx"

	constraintRoomTypeCodeUnique = "room_types_property_code_uidx"

	constraintAmenityNameUnique = "room_amenities_property_name_uidx"

	constraintAmenityCodeUnique = "room_amenities_property_code_uidx"

	constraintRoomTypeAmenityPrimaryKey = "room_type_amenities_pkey"

	constraintRoomTypeAmenityRoomTypeProperty = "room_type_amenities_room_type_property_fk"

	constraintRoomTypeAmenityAmenityProperty = "room_type_amenities_amenity_property_fk"

	constraintRoomNumberUnique = "rooms_property_number_uidx"

	constraintRoomRoomTypeProperty = "rooms_room_type_property_fk"

	constraintRoomTypeReference = "rooms_room_type_fk"

	operationRoomTypeFindByID   = "rooms.type.find_by_id"
	operationRoomTypeFindByCode = "rooms.type.find_by_code"
	operationRoomTypeList       = "rooms.type.list"
	operationRoomTypeNameExists = "rooms.type.name_exists"
	operationRoomTypeCodeExists = "rooms.type.code_exists"
	operationRoomTypeStatus     = "rooms.type.update_status"
	operationRoomTypeVisibility = "rooms.type.update_visibility"
	operationRoomTypeReactivate = "rooms.type.reactivate"
	operationRoomTypeUsage      = "rooms.type.usage"

	operationAmenityList  = "rooms.amenity.list"
	operationAmenityUsage = "rooms.amenity.usage"

	operationAssignmentList = "rooms.amenity.assignment.list"

	operationRoomFindByID     = "rooms.find_by_id"
	operationRoomFindByNumber = "rooms.find_by_number"
	operationRoomNumberExists = "rooms.number_exists"
	operationRoomList         = "rooms.list"
	operationRoomStatus       = "rooms.update_status"
	operationRoomReactivate   = "rooms.reactivate"
)

// roomTypeColumns must remain in the order expected by scanRoomType.
//
// size_value is cast to float8 because the domain model uses float64 for
// approximate physical floor area. Pricing and payment amounts must not use
// this approach.
const roomTypeColumns = `
	id,
	property_id,
	name,
	code,
	description,
	status,
	max_occupancy,
	max_adults,
	max_children,
	bed_type,
	bed_count,
	size_value::float8,
	size_unit,
	public_visible,
	sort_order,
	created_at,
	updated_at,
	deactivated_at,
	deleted_at
`

const amenityColumns = `
	id,
	property_id,
	name,
	code,
	description,
	public_visible,
	created_at,
	updated_at
`

const roomColumns = `
	id,
	property_id,
	room_type_id,
	number,
	name,
	floor,
	building,
	status,
	operational_status,
	notes,
	created_at,
	updated_at,
	deactivated_at,
	deleted_at
`

// PostgresRepository implements Repository using PostgreSQL and pgx.
type PostgresRepository struct{}

// NewPostgresRepository creates a PostgreSQL-backed rooms repository.
func NewPostgresRepository() *PostgresRepository {
	return &PostgresRepository{}
}

var _ Repository = (*PostgresRepository)(nil)

// -------------------------------------------------------------------------
// Room Types
// -------------------------------------------------------------------------

func (r *PostgresRepository) CreateRoomType(
	ctx context.Context,
	db database.Querier,
	roomType *RoomType,
) error {
	if roomType == nil {
		return ErrRoomTypePersistence(
			operationRoomTypeCreate,
			errors.New("room type must not be nil"),
		)
	}

	const query = `
		INSERT INTO room_types (
			id,
			property_id,
			name,
			code,
			description,
			status,
			max_occupancy,
			max_adults,
			max_children,
			bed_type,
			bed_count,
			size_value,
			size_unit,
			public_visible,
			sort_order,
			created_at,
			updated_at,
			deactivated_at,
			deleted_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $12, $13, $14,
			$15, $16, $17, $18, $19
		)
	`

	_, err := db.Exec(
		ctx,
		query,
		roomType.ID.String(),
		roomType.PropertyID.String(),
		strings.TrimSpace(roomType.Name),
		NormalizeRoomTypeCode(roomType.Code),
		normalizeOptionalString(roomType.Description),
		roomType.Status.String(),
		roomType.Occupancy.MaxOccupancy,
		roomType.Occupancy.MaxAdults,
		roomType.Occupancy.MaxChildren,
		normalizeOptionalString(roomType.Bed.Type),
		roomType.Bed.Count,
		roomType.Size.Value,
		sizeUnitValue(roomType.Size.Unit),
		roomType.PublicVisible,
		roomType.SortOrder,
		roomType.CreatedAt,
		roomType.UpdatedAt,
		roomType.DeactivatedAt,
		roomType.DeletedAt,
	)
	if err != nil {
		return translateRoomTypeWriteError(
			err,
			roomType.PropertyID,
			roomType.Name,
			roomType.Code,
			operationRoomTypeCreate,
		)
	}

	return nil
}

func (r *PostgresRepository) GetRoomTypeByID(
	ctx context.Context,
	db database.Querier,
	id identifiers.ID,
) (*RoomType, error) {
	query := `
		SELECT
			` + roomTypeColumns + `
		FROM room_types
		WHERE id = $1
	`

	roomType, err := scanRoomType(
		db.QueryRow(ctx, query, id.String()),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoomTypeNotFound(id)
		}

		return nil, ErrRoomTypePersistence(
			operationRoomTypeFindByID,
			err,
		)
	}

	return roomType, nil
}

func (r *PostgresRepository) GetRoomTypeByPropertyAndID(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
) (*RoomType, error) {
	query := `
		SELECT
			` + roomTypeColumns + `
		FROM room_types
		WHERE property_id = $1
		  AND id = $2
	`

	roomType, err := scanRoomType(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			roomTypeID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoomTypePropertyMismatch()
		}

		return nil, ErrRoomTypePersistence(
			operationRoomTypeGet,
			err,
		)
	}

	return roomType, nil
}

func (r *PostgresRepository) GetRoomTypeByCode(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	code string,
) (*RoomType, error) {
	query := `
		SELECT
			` + roomTypeColumns + `
		FROM room_types
		WHERE property_id = $1
		  AND code = $2
		  AND deleted_at IS NULL
	`

	roomType, err := scanRoomType(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			NormalizeRoomTypeCode(code),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoomTypePropertyMismatch()
		}

		return nil, ErrRoomTypePersistence(
			operationRoomTypeFindByCode,
			err,
		)
	}

	return roomType, nil
}

func (r *PostgresRepository) ExistsRoomTypeByName(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	name string,
	excludeID *identifiers.ID,
) (bool, error) {
	const withoutExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM room_types
			WHERE property_id = $1
			  AND lower(name) = lower($2)
			  AND deleted_at IS NULL
		)
	`

	const withExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM room_types
			WHERE property_id = $1
			  AND lower(name) = lower($2)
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
			strings.TrimSpace(name),
		).Scan(&exists)
	} else {
		err = db.QueryRow(
			ctx,
			withExclusion,
			propertyID.String(),
			strings.TrimSpace(name),
			excludeID.String(),
		).Scan(&exists)
	}

	if err != nil {
		return false, ErrRoomTypePersistence(
			operationRoomTypeNameExists,
			err,
		)
	}

	return exists, nil
}

func (r *PostgresRepository) ExistsRoomTypeByCode(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	code string,
	excludeID *identifiers.ID,
) (bool, error) {
	const withoutExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM room_types
			WHERE property_id = $1
			  AND code = $2
			  AND deleted_at IS NULL
		)
	`

	const withExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM room_types
			WHERE property_id = $1
			  AND code = $2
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
			NormalizeRoomTypeCode(code),
		).Scan(&exists)
	} else {
		err = db.QueryRow(
			ctx,
			withExclusion,
			propertyID.String(),
			NormalizeRoomTypeCode(code),
			excludeID.String(),
		).Scan(&exists)
	}

	if err != nil {
		return false, ErrRoomTypePersistence(
			operationRoomTypeCodeExists,
			err,
		)
	}

	return exists, nil
}

func (r *PostgresRepository) ListRoomTypes(
	ctx context.Context,
	db database.Querier,
	filter RoomTypeListFilter,
	page pagination.Params,
) ([]RoomType, int64, error) {
	where, arguments := buildRoomTypeWhere(filter)

	countQuery := `
		SELECT COUNT(*)
		FROM room_types
	` + where

	var total int64

	if err := db.QueryRow(
		ctx,
		countQuery,
		arguments...,
	).Scan(&total); err != nil {
		return nil, 0, ErrRoomTypePersistence(
			operationRoomTypeList,
			err,
		)
	}

	if total == 0 {
		return []RoomType{}, 0, nil
	}

	limitPosition := len(arguments) + 1
	offsetPosition := len(arguments) + 2

	query := fmt.Sprintf(
		`
			SELECT
				%s
			FROM room_types
			%s
			ORDER BY sort_order ASC, name ASC, id ASC
			LIMIT $%d
			OFFSET $%d
		`,
		roomTypeColumns,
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
		return nil, 0, ErrRoomTypePersistence(
			operationRoomTypeList,
			err,
		)
	}
	defer rows.Close()

	roomTypes := make(
		[]RoomType,
		0,
		page.Limit(),
	)

	for rows.Next() {
		roomType, scanErr := scanRoomType(rows)
		if scanErr != nil {
			return nil, 0, ErrRoomTypePersistence(
				operationRoomTypeList,
				scanErr,
			)
		}

		roomTypes = append(roomTypes, *roomType)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, ErrRoomTypePersistence(
			operationRoomTypeList,
			err,
		)
	}

	return roomTypes, total, nil
}

func (r *PostgresRepository) UpdateRoomType(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	input UpdateRoomType,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE room_types
		SET
			name = $3,
			code = $4,
			description = $5,
			max_occupancy = $6,
			max_adults = $7,
			max_children = $8,
			bed_type = $9,
			bed_count = $10,
			size_value = $11,
			size_unit = $12,
			sort_order = $13,
			updated_at = $14
		WHERE property_id = $1
		  AND id = $2
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		roomTypeID.String(),
		strings.TrimSpace(input.Name),
		NormalizeRoomTypeCode(input.Code),
		normalizeOptionalString(input.Description),
		input.Occupancy.MaxOccupancy,
		input.Occupancy.MaxAdults,
		input.Occupancy.MaxChildren,
		normalizeOptionalString(input.Bed.Type),
		input.Bed.Count,
		input.Size.Value,
		sizeUnitValue(input.Size.Unit),
		input.SortOrder,
		updatedAt,
	)
	if err != nil {
		return translateRoomTypeWriteError(
			err,
			propertyID,
			input.Name,
			input.Code,
			operationRoomTypeUpdate,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrRoomTypePropertyMismatch()
	}

	return nil
}

func (r *PostgresRepository) UpdateRoomTypeStatus(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	status Status,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE room_types
		SET
			status = $3,
			public_visible = CASE
				WHEN $3 = 'INACTIVE' THEN false
				ELSE public_visible
			END,
			updated_at = $4
		WHERE property_id = $1
		  AND id = $2
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		roomTypeID.String(),
		status.String(),
		updatedAt,
	)
	if err != nil {
		return ErrRoomTypePersistence(
			operationRoomTypeStatus,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrRoomTypePropertyMismatch()
	}

	return nil
}

func (r *PostgresRepository) SetRoomTypePublicVisibility(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	visible bool,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE room_types
		SET
			public_visible = $3,
			updated_at = $4
		WHERE property_id = $1
		  AND id = $2
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		roomTypeID.String(),
		visible,
		updatedAt,
	)
	if err != nil {
		return ErrRoomTypePersistence(
			operationRoomTypeVisibility,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrRoomTypePropertyMismatch()
	}

	return nil
}

func (r *PostgresRepository) DeactivateRoomType(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	deactivatedAt time.Time,
) error {
	const query = `
		UPDATE room_types
		SET
			status = 'INACTIVE',
			public_visible = false,
			deactivated_at = $3,
			updated_at = $3
		WHERE property_id = $1
		  AND id = $2
		  AND deleted_at IS NULL
		  AND deactivated_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		roomTypeID.String(),
		deactivatedAt,
	)
	if err != nil {
		return ErrRoomTypePersistence(
			operationRoomTypeDeactivate,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	roomType, err := r.GetRoomTypeByPropertyAndID(
		ctx,
		db,
		propertyID,
		roomTypeID,
	)
	if err != nil {
		return err
	}

	if roomType.IsDeleted() {
		return ErrRoomTypeDeleted(roomTypeID)
	}

	if roomType.IsDeactivated() {
		return ErrRoomTypeAlreadyDeactivated(roomTypeID)
	}

	return ErrInvalidRoomTypeTransition(
		roomType.Status,
		StatusInactive,
	)
}

func (r *PostgresRepository) ReactivateRoomType(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	status Status,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE room_types
		SET
			status = $3,
			deactivated_at = NULL,
			updated_at = $4
		WHERE property_id = $1
		  AND id = $2
		  AND deleted_at IS NULL
		  AND deactivated_at IS NOT NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		roomTypeID.String(),
		status.String(),
		updatedAt,
	)
	if err != nil {
		return ErrRoomTypePersistence(
			operationRoomTypeReactivate,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	roomType, err := r.GetRoomTypeByPropertyAndID(
		ctx,
		db,
		propertyID,
		roomTypeID,
	)
	if err != nil {
		return err
	}

	if roomType.IsDeleted() {
		return ErrRoomTypeDeleted(roomTypeID)
	}

	return ErrRoomTypeNotDeactivated(roomTypeID)
}

func (r *PostgresRepository) RoomTypeHasRooms(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1
			FROM rooms
			WHERE property_id = $1
			  AND room_type_id = $2
			  AND deleted_at IS NULL
		)
	`

	var exists bool

	if err := db.QueryRow(
		ctx,
		query,
		propertyID.String(),
		roomTypeID.String(),
	).Scan(&exists); err != nil {
		return false, ErrRoomTypePersistence(
			operationRoomTypeUsage,
			err,
		)
	}

	return exists, nil
}

func (r *PostgresRepository) SoftDeleteRoomType(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	deletedAt time.Time,
) error {
	const query = `
		UPDATE room_types
		SET
			status = 'INACTIVE',
			public_visible = false,
			deactivated_at = COALESCE(
				deactivated_at,
				$3
			),
			deleted_at = $3,
			updated_at = $3
		WHERE property_id = $1
		  AND id = $2
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		roomTypeID.String(),
		deletedAt,
	)
	if err != nil {
		if constraintName(err) == constraintRoomTypeReference {
			return ErrRoomTypeInUse(roomTypeID)
		}

		return ErrRoomTypePersistence(
			operationRoomTypeDelete,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrRoomTypePropertyMismatch()
	}

	return nil
}

// -------------------------------------------------------------------------
// Room Amenities
// -------------------------------------------------------------------------

func (r *PostgresRepository) CreateAmenity(
	ctx context.Context,
	db database.Querier,
	amenity *Amenity,
) error {
	if amenity == nil {
		return ErrAmenityPersistence(
			operationAmenityCreate,
			errors.New("room amenity must not be nil"),
		)
	}

	const query = `
		INSERT INTO room_amenities (
			id,
			property_id,
			name,
			code,
			description,
			public_visible,
			created_at,
			updated_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8
		)
	`

	_, err := db.Exec(
		ctx,
		query,
		amenity.ID.String(),
		amenity.PropertyID.String(),
		strings.TrimSpace(amenity.Name),
		NormalizeAmenityCode(amenity.Code),
		normalizeOptionalString(amenity.Description),
		amenity.PublicVisible,
		amenity.CreatedAt,
		amenity.UpdatedAt,
	)
	if err != nil {
		return translateAmenityWriteError(
			err,
			amenity.PropertyID,
			amenity.Name,
			amenity.Code,
			operationAmenityCreate,
		)
	}

	return nil
}

func (r *PostgresRepository) GetAmenityByID(
	ctx context.Context,
	db database.Querier,
	amenityID identifiers.ID,
) (*Amenity, error) {
	query := `
		SELECT
			` + amenityColumns + `
		FROM room_amenities
		WHERE id = $1
	`

	amenity, err := scanAmenity(
		db.QueryRow(ctx, query, amenityID.String()),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAmenityNotFound(amenityID)
		}

		return nil, ErrAmenityPersistence(
			operationAmenityGet,
			err,
		)
	}

	return amenity, nil
}

func (r *PostgresRepository) GetAmenityByPropertyAndID(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	amenityID identifiers.ID,
) (*Amenity, error) {
	query := `
		SELECT
			` + amenityColumns + `
		FROM room_amenities
		WHERE property_id = $1
		  AND id = $2
	`

	amenity, err := scanAmenity(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			amenityID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAmenityPropertyMismatch()
		}

		return nil, ErrAmenityPersistence(
			operationAmenityGet,
			err,
		)
	}

	return amenity, nil
}

func (r *PostgresRepository) ListAmenities(
	ctx context.Context,
	db database.Querier,
	filter AmenityListFilter,
) ([]Amenity, error) {
	query := `
		SELECT
			` + amenityColumns + `
		FROM room_amenities
		WHERE property_id = $1
	`

	if filter.PublicOnly {
		query += `
		  AND public_visible = true
		`
	}

	query += `
		ORDER BY name ASC, id ASC
	`

	rows, err := db.Query(
		ctx,
		query,
		filter.PropertyID.String(),
	)
	if err != nil {
		return nil, ErrAmenityPersistence(
			operationAmenityList,
			err,
		)
	}
	defer rows.Close()

	amenities := make([]Amenity, 0)

	for rows.Next() {
		amenity, scanErr := scanAmenity(rows)
		if scanErr != nil {
			return nil, ErrAmenityPersistence(
				operationAmenityList,
				scanErr,
			)
		}

		amenities = append(amenities, *amenity)
	}

	if err := rows.Err(); err != nil {
		return nil, ErrAmenityPersistence(
			operationAmenityList,
			err,
		)
	}

	return amenities, nil
}

func (r *PostgresRepository) UpdateAmenity(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	amenityID identifiers.ID,
	input UpdateAmenity,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE room_amenities
		SET
			name = $3,
			code = $4,
			description = $5,
			public_visible = $6,
			updated_at = $7
		WHERE property_id = $1
		  AND id = $2
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		amenityID.String(),
		strings.TrimSpace(input.Name),
		NormalizeAmenityCode(input.Code),
		normalizeOptionalString(input.Description),
		input.PublicVisible,
		updatedAt,
	)
	if err != nil {
		return translateAmenityWriteError(
			err,
			propertyID,
			input.Name,
			input.Code,
			operationAmenityUpdate,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrAmenityPropertyMismatch()
	}

	return nil
}

func (r *PostgresRepository) AmenityIsAssigned(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	amenityID identifiers.ID,
) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1
			FROM room_type_amenities
			WHERE property_id = $1
			  AND amenity_id = $2
		)
	`

	var assigned bool

	if err := db.QueryRow(
		ctx,
		query,
		propertyID.String(),
		amenityID.String(),
	).Scan(&assigned); err != nil {
		return false, ErrAmenityPersistence(
			operationAmenityUsage,
			err,
		)
	}

	return assigned, nil
}

func (r *PostgresRepository) DeleteAmenity(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	amenityID identifiers.ID,
) error {
	const query = `
		DELETE FROM room_amenities
		WHERE property_id = $1
		  AND id = $2
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		amenityID.String(),
	)
	if err != nil {
		return ErrAmenityPersistence(
			operationAmenityDelete,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrAmenityPropertyMismatch()
	}

	return nil
}

// -------------------------------------------------------------------------
// Room-Type Amenity Assignments
// -------------------------------------------------------------------------

func (r *PostgresRepository) AssignAmenity(
	ctx context.Context,
	db database.Querier,
	assignment RoomTypeAmenity,
) error {
	const query = `
		INSERT INTO room_type_amenities (
			room_type_id,
			amenity_id,
			created_at,
			property_id
		)
		VALUES (
			$1, $2, $3, $4
		)
	`

	_, err := db.Exec(
		ctx,
		query,
		assignment.RoomTypeID.String(),
		assignment.AmenityID.String(),
		assignment.CreatedAt,
		assignment.PropertyID.String(),
	)
	if err != nil {
		switch constraintName(err) {
		case constraintRoomTypeAmenityPrimaryKey:
			return ErrAmenityAlreadyAssigned(
				assignment.RoomTypeID,
				assignment.AmenityID,
			)

		case constraintRoomTypeAmenityRoomTypeProperty,
			constraintRoomTypeAmenityAmenityProperty:
			return ErrAmenityAssignmentPropertyMismatch()

		default:
			return ErrAmenityPersistence(
				operationAmenityAssign,
				err,
			)
		}
	}

	return nil
}

func (r *PostgresRepository) UnassignAmenity(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	amenityID identifiers.ID,
) error {
	const query = `
		DELETE FROM room_type_amenities
		WHERE property_id = $1
		  AND room_type_id = $2
		  AND amenity_id = $3
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		roomTypeID.String(),
		amenityID.String(),
	)
	if err != nil {
		return ErrAmenityPersistence(
			operationAmenityUnassign,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrAmenityNotAssigned(
			roomTypeID,
			amenityID,
		)
	}

	return nil
}

func (r *PostgresRepository) ListRoomTypeAmenities(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	publicOnly bool,
) ([]Amenity, error) {
	query := `
		SELECT
			a.id,
			a.property_id,
			a.name,
			a.code,
			a.description,
			a.public_visible,
			a.created_at,
			a.updated_at
		FROM room_type_amenities AS rta

		INNER JOIN room_amenities AS a
			ON a.id = rta.amenity_id
			AND a.property_id = rta.property_id

		WHERE rta.property_id = $1
		  AND rta.room_type_id = $2
	`

	if publicOnly {
		query += `
		  AND a.public_visible = true
		`
	}

	query += `
		ORDER BY a.name ASC, a.id ASC
	`

	rows, err := db.Query(
		ctx,
		query,
		propertyID.String(),
		roomTypeID.String(),
	)
	if err != nil {
		return nil, ErrAmenityPersistence(
			operationAssignmentList,
			err,
		)
	}
	defer rows.Close()

	amenities := make([]Amenity, 0)

	for rows.Next() {
		amenity, scanErr := scanAmenity(rows)
		if scanErr != nil {
			return nil, ErrAmenityPersistence(
				operationAssignmentList,
				scanErr,
			)
		}

		amenities = append(amenities, *amenity)
	}

	if err := rows.Err(); err != nil {
		return nil, ErrAmenityPersistence(
			operationAssignmentList,
			err,
		)
	}

	return amenities, nil
}

// -------------------------------------------------------------------------
// Physical Rooms
// -------------------------------------------------------------------------

func (r *PostgresRepository) CreateRoom(
	ctx context.Context,
	db database.Querier,
	room *Room,
) error {
	if room == nil {
		return ErrRoomPersistence(
			operationRoomCreate,
			errors.New("room must not be nil"),
		)
	}

	const query = `
		INSERT INTO rooms (
			id,
			property_id,
			room_type_id,
			number,
			name,
			floor,
			building,
			status,
			operational_status,
			notes,
			created_at,
			updated_at,
			deactivated_at,
			deleted_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $12, $13, $14
		)
	`

	_, err := db.Exec(
		ctx,
		query,
		room.ID.String(),
		room.PropertyID.String(),
		room.RoomTypeID.String(),
		NormalizeRoomNumber(room.Number),
		normalizeOptionalString(room.Name),
		normalizeOptionalString(room.Floor),
		normalizeOptionalString(room.Building),
		room.Status.String(),
		room.OperationalStatus.String(),
		normalizeOptionalString(room.Notes),
		room.CreatedAt,
		room.UpdatedAt,
		room.DeactivatedAt,
		room.DeletedAt,
	)
	if err != nil {
		return translateRoomWriteError(
			err,
			room.PropertyID,
			room.Number,
			operationRoomCreate,
		)
	}

	return nil
}

func (r *PostgresRepository) GetRoomByID(
	ctx context.Context,
	db database.Querier,
	roomID identifiers.ID,
) (*Room, error) {
	query := `
		SELECT
			` + roomColumns + `
		FROM rooms
		WHERE id = $1
	`

	room, err := scanRoom(
		db.QueryRow(ctx, query, roomID.String()),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoomNotFound(roomID)
		}

		return nil, ErrRoomPersistence(
			operationRoomFindByID,
			err,
		)
	}

	return room, nil
}

func (r *PostgresRepository) GetRoomByPropertyAndID(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomID identifiers.ID,
) (*Room, error) {
	query := `
		SELECT
			` + roomColumns + `
		FROM rooms
		WHERE property_id = $1
		  AND id = $2
	`

	room, err := scanRoom(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			roomID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoomPropertyMismatch()
		}

		return nil, ErrRoomPersistence(
			operationRoomGet,
			err,
		)
	}

	return room, nil
}

func (r *PostgresRepository) GetRoomByNumber(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	number string,
) (*Room, error) {
	query := `
		SELECT
			` + roomColumns + `
		FROM rooms
		WHERE property_id = $1
		  AND lower(number) = lower($2)
		  AND deleted_at IS NULL
	`

	room, err := scanRoom(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			NormalizeRoomNumber(number),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoomPropertyMismatch()
		}

		return nil, ErrRoomPersistence(
			operationRoomFindByNumber,
			err,
		)
	}

	return room, nil
}

func (r *PostgresRepository) ExistsRoomByNumber(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	number string,
	excludeID *identifiers.ID,
) (bool, error) {
	const withoutExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM rooms
			WHERE property_id = $1
			  AND lower(number) = lower($2)
			  AND deleted_at IS NULL
		)
	`

	const withExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM rooms
			WHERE property_id = $1
			  AND lower(number) = lower($2)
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
			NormalizeRoomNumber(number),
		).Scan(&exists)
	} else {
		err = db.QueryRow(
			ctx,
			withExclusion,
			propertyID.String(),
			NormalizeRoomNumber(number),
			excludeID.String(),
		).Scan(&exists)
	}

	if err != nil {
		return false, ErrRoomPersistence(
			operationRoomNumberExists,
			err,
		)
	}

	return exists, nil
}

func (r *PostgresRepository) ListRooms(
	ctx context.Context,
	db database.Querier,
	filter RoomListFilter,
	page pagination.Params,
) ([]Room, int64, error) {
	where, arguments := buildRoomWhere(filter)

	countQuery := `
		SELECT COUNT(*)
		FROM rooms
	` + where

	var total int64

	if err := db.QueryRow(
		ctx,
		countQuery,
		arguments...,
	).Scan(&total); err != nil {
		return nil, 0, ErrRoomPersistence(
			operationRoomList,
			err,
		)
	}

	if total == 0 {
		return []Room{}, 0, nil
	}

	limitPosition := len(arguments) + 1
	offsetPosition := len(arguments) + 2

	query := fmt.Sprintf(
		`
			SELECT
				%s
			FROM rooms
			%s
			ORDER BY
				building ASC NULLS FIRST,
				floor ASC NULLS FIRST,
				number ASC,
				id ASC
			LIMIT $%d
			OFFSET $%d
		`,
		roomColumns,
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
		return nil, 0, ErrRoomPersistence(
			operationRoomList,
			err,
		)
	}
	defer rows.Close()

	rooms := make(
		[]Room,
		0,
		page.Limit(),
	)

	for rows.Next() {
		room, scanErr := scanRoom(rows)
		if scanErr != nil {
			return nil, 0, ErrRoomPersistence(
				operationRoomList,
				scanErr,
			)
		}

		rooms = append(rooms, *room)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, ErrRoomPersistence(
			operationRoomList,
			err,
		)
	}

	return rooms, total, nil
}

func (r *PostgresRepository) UpdateRoom(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomID identifiers.ID,
	input UpdateRoom,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE rooms
		SET
			room_type_id = $3,
			number = $4,
			name = $5,
			floor = $6,
			building = $7,
			notes = $8,
			updated_at = $9
		WHERE property_id = $1
		  AND id = $2
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		roomID.String(),
		input.RoomTypeID.String(),
		NormalizeRoomNumber(input.Number),
		normalizeOptionalString(input.Name),
		normalizeOptionalString(input.Floor),
		normalizeOptionalString(input.Building),
		normalizeOptionalString(input.Notes),
		updatedAt,
	)
	if err != nil {
		return translateRoomWriteError(
			err,
			propertyID,
			input.Number,
			operationRoomUpdate,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrRoomPropertyMismatch()
	}

	return nil
}

func (r *PostgresRepository) UpdateRoomStatus(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomID identifiers.ID,
	status Status,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE rooms
		SET
			status = $3,
			updated_at = $4
		WHERE property_id = $1
		  AND id = $2
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		roomID.String(),
		status.String(),
		updatedAt,
	)
	if err != nil {
		return ErrRoomPersistence(
			operationRoomStatus,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrRoomPropertyMismatch()
	}

	return nil
}

func (r *PostgresRepository) UpdateOperationalStatus(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomID identifiers.ID,
	status OperationalStatus,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE rooms
		SET
			operational_status = $3,
			updated_at = $4
		WHERE property_id = $1
		  AND id = $2
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		roomID.String(),
		status.String(),
		updatedAt,
	)
	if err != nil {
		return ErrRoomPersistence(
			operationRoomOperationalStatus,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrRoomPropertyMismatch()
	}

	return nil
}

func (r *PostgresRepository) DeactivateRoom(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomID identifiers.ID,
	deactivatedAt time.Time,
) error {
	const query = `
		UPDATE rooms
		SET
			status = 'INACTIVE',
			deactivated_at = $3,
			updated_at = $3
		WHERE property_id = $1
		  AND id = $2
		  AND deleted_at IS NULL
		  AND deactivated_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		roomID.String(),
		deactivatedAt,
	)
	if err != nil {
		return ErrRoomPersistence(
			operationRoomDeactivate,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	room, err := r.GetRoomByPropertyAndID(
		ctx,
		db,
		propertyID,
		roomID,
	)
	if err != nil {
		return err
	}

	if room.IsDeleted() {
		return ErrRoomDeleted(roomID)
	}

	if room.IsDeactivated() {
		return ErrRoomAlreadyDeactivated(roomID)
	}

	return ErrInvalidRoomTransition(
		room.Status,
		StatusInactive,
	)
}

func (r *PostgresRepository) ReactivateRoom(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomID identifiers.ID,
	status Status,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE rooms
		SET
			status = $3,
			deactivated_at = NULL,
			updated_at = $4
		WHERE property_id = $1
		  AND id = $2
		  AND deleted_at IS NULL
		  AND deactivated_at IS NOT NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		roomID.String(),
		status.String(),
		updatedAt,
	)
	if err != nil {
		return ErrRoomPersistence(
			operationRoomReactivate,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	room, err := r.GetRoomByPropertyAndID(
		ctx,
		db,
		propertyID,
		roomID,
	)
	if err != nil {
		return err
	}

	if room.IsDeleted() {
		return ErrRoomDeleted(roomID)
	}

	return ErrRoomNotDeactivated(roomID)
}

func (r *PostgresRepository) SoftDeleteRoom(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomID identifiers.ID,
	deletedAt time.Time,
) error {
	const query = `
		UPDATE rooms
		SET
			status = 'INACTIVE',
			deactivated_at = COALESCE(
				deactivated_at,
				$3
			),
			deleted_at = $3,
			updated_at = $3
		WHERE property_id = $1
		  AND id = $2
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		roomID.String(),
		deletedAt,
	)
	if err != nil {
		return ErrRoomPersistence(
			operationRoomDelete,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrRoomPropertyMismatch()
	}

	return nil
}

// -------------------------------------------------------------------------
// Query Builders
// -------------------------------------------------------------------------

func buildRoomTypeWhere(
	filter RoomTypeListFilter,
) (string, []any) {
	conditions := make([]string, 0, 7)
	arguments := make([]any, 0, 4)

	addArgument := func(value any) string {
		arguments = append(arguments, value)

		return fmt.Sprintf(
			"$%d",
			len(arguments),
		)
	}

	if !filter.PropertyID.IsZero() {
		conditions = append(
			conditions,
			"property_id = "+addArgument(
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

	if !filter.IncludeDeactivated {
		conditions = append(
			conditions,
			"deactivated_at IS NULL",
		)
	}

	if filter.Status != nil {
		conditions = append(
			conditions,
			"status = "+addArgument(
				filter.Status.String(),
			),
		)
	}

	if filter.PublicOnly {
		conditions = append(
			conditions,
			"public_visible = true",
			"status = 'ACTIVE'",
			"deactivated_at IS NULL",
			"deleted_at IS NULL",
		)
	}

	search := strings.TrimSpace(filter.Search)

	if search != "" {
		placeholder := addArgument(
			"%" + escapeLike(search) + "%",
		)

		conditions = append(
			conditions,
			`(
				name ILIKE `+placeholder+` ESCAPE '\'
				OR code ILIKE `+placeholder+` ESCAPE '\'
				OR description ILIKE `+placeholder+` ESCAPE '\'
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

func buildRoomWhere(
	filter RoomListFilter,
) (string, []any) {
	conditions := make([]string, 0, 10)
	arguments := make([]any, 0, 7)

	addArgument := func(value any) string {
		arguments = append(arguments, value)

		return fmt.Sprintf(
			"$%d",
			len(arguments),
		)
	}

	if !filter.PropertyID.IsZero() {
		conditions = append(
			conditions,
			"property_id = "+addArgument(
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

	if !filter.IncludeDeactivated {
		conditions = append(
			conditions,
			"deactivated_at IS NULL",
		)
	}

	if filter.RoomTypeID != nil {
		conditions = append(
			conditions,
			"room_type_id = "+addArgument(
				filter.RoomTypeID.String(),
			),
		)
	}

	if filter.Status != nil {
		conditions = append(
			conditions,
			"status = "+addArgument(
				filter.Status.String(),
			),
		)
	}

	if filter.OperationalStatus != nil {
		conditions = append(
			conditions,
			"operational_status = "+addArgument(
				filter.OperationalStatus.String(),
			),
		)
	}

	if filter.Floor != nil {
		floor := strings.TrimSpace(*filter.Floor)

		if floor != "" {
			conditions = append(
				conditions,
				"floor = "+addArgument(floor),
			)
		}
	}

	if filter.Building != nil {
		building := strings.TrimSpace(*filter.Building)

		if building != "" {
			conditions = append(
				conditions,
				"building = "+addArgument(building),
			)
		}
	}

	search := strings.TrimSpace(filter.Search)

	if search != "" {
		placeholder := addArgument(
			"%" + escapeLike(search) + "%",
		)

		conditions = append(
			conditions,
			`(
				number ILIKE `+placeholder+` ESCAPE '\'
				OR name ILIKE `+placeholder+` ESCAPE '\'
				OR floor ILIKE `+placeholder+` ESCAPE '\'
				OR building ILIKE `+placeholder+` ESCAPE '\'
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

func scanRoomType(
	row pgx.Row,
) (*RoomType, error) {
	var roomType RoomType

	var id string
	var propertyID string
	var status string

	var sizeUnit *string

	err := row.Scan(
		&id,
		&propertyID,
		&roomType.Name,
		&roomType.Code,
		&roomType.Description,
		&status,
		&roomType.Occupancy.MaxOccupancy,
		&roomType.Occupancy.MaxAdults,
		&roomType.Occupancy.MaxChildren,
		&roomType.Bed.Type,
		&roomType.Bed.Count,
		&roomType.Size.Value,
		&sizeUnit,
		&roomType.PublicVisible,
		&roomType.SortOrder,
		&roomType.CreatedAt,
		&roomType.UpdatedAt,
		&roomType.DeactivatedAt,
		&roomType.DeletedAt,
	)
	if err != nil {
		return nil, err
	}

	parsedID, err := identifiers.Parse(id)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored room type identifier: %w",
			err,
		)
	}

	parsedPropertyID, err := identifiers.Parse(propertyID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored room type property identifier: %w",
			err,
		)
	}

	parsedStatus := ParseStatus(status)
	if !parsedStatus.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored room type status %q",
			status,
		)
	}

	if sizeUnit != nil {
		parsedUnit := ParseSizeUnit(*sizeUnit)

		if !parsedUnit.Valid() {
			return nil, fmt.Errorf(
				"unsupported stored room size unit %q",
				*sizeUnit,
			)
		}

		roomType.Size.Unit = &parsedUnit
	}

	roomType.ID = parsedID
	roomType.PropertyID = parsedPropertyID
	roomType.Status = parsedStatus

	return &roomType, nil
}

func scanAmenity(
	row pgx.Row,
) (*Amenity, error) {
	var amenity Amenity
	var id string
	var propertyID string

	err := row.Scan(
		&id,
		&propertyID,
		&amenity.Name,
		&amenity.Code,
		&amenity.Description,
		&amenity.PublicVisible,
		&amenity.CreatedAt,
		&amenity.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	parsedID, err := identifiers.Parse(id)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored room amenity identifier: %w",
			err,
		)
	}

	parsedPropertyID, err := identifiers.Parse(propertyID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored room amenity property identifier: %w",
			err,
		)
	}

	amenity.ID = parsedID
	amenity.PropertyID = parsedPropertyID

	return &amenity, nil
}

func scanRoom(
	row pgx.Row,
) (*Room, error) {
	var room Room

	var id string
	var propertyID string
	var roomTypeID string

	var status string
	var operationalStatus string

	err := row.Scan(
		&id,
		&propertyID,
		&roomTypeID,
		&room.Number,
		&room.Name,
		&room.Floor,
		&room.Building,
		&status,
		&operationalStatus,
		&room.Notes,
		&room.CreatedAt,
		&room.UpdatedAt,
		&room.DeactivatedAt,
		&room.DeletedAt,
	)
	if err != nil {
		return nil, err
	}

	parsedID, err := identifiers.Parse(id)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored room identifier: %w",
			err,
		)
	}

	parsedPropertyID, err := identifiers.Parse(propertyID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored room property identifier: %w",
			err,
		)
	}

	parsedRoomTypeID, err := identifiers.Parse(roomTypeID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored room type identifier: %w",
			err,
		)
	}

	parsedStatus := ParseStatus(status)
	if !parsedStatus.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored room status %q",
			status,
		)
	}

	parsedOperationalStatus := ParseOperationalStatus(
		operationalStatus,
	)

	if !parsedOperationalStatus.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored room operational status %q",
			operationalStatus,
		)
	}

	room.ID = parsedID
	room.PropertyID = parsedPropertyID
	room.RoomTypeID = parsedRoomTypeID
	room.Status = parsedStatus
	room.OperationalStatus = parsedOperationalStatus

	return &room, nil
}

// -------------------------------------------------------------------------
// Error Translation
// -------------------------------------------------------------------------

func translateRoomTypeWriteError(
	err error,
	propertyID identifiers.ID,
	name string,
	code string,
	operation string,
) error {
	switch constraintName(err) {
	case constraintRoomTypeNameUnique:
		return ErrRoomTypeNameAlreadyExists(
			propertyID,
			strings.TrimSpace(name),
		)

	case constraintRoomTypeCodeUnique:
		return ErrRoomTypeCodeAlreadyExists(
			propertyID,
			NormalizeRoomTypeCode(code),
		)

	default:
		return ErrRoomTypePersistence(
			operation,
			err,
		)
	}
}

func translateAmenityWriteError(
	err error,
	propertyID identifiers.ID,
	name string,
	code string,
	operation string,
) error {
	switch constraintName(err) {
	case constraintAmenityNameUnique:
		return ErrAmenityNameAlreadyExists(
			propertyID,
			strings.TrimSpace(name),
		)

	case constraintAmenityCodeUnique:
		return ErrAmenityCodeAlreadyExists(
			propertyID,
			NormalizeAmenityCode(code),
		)

	default:
		return ErrAmenityPersistence(
			operation,
			err,
		)
	}
}

func translateRoomWriteError(
	err error,
	propertyID identifiers.ID,
	number string,
	operation string,
) error {
	switch constraintName(err) {
	case constraintRoomNumberUnique:
		return ErrRoomNumberAlreadyExists(
			propertyID,
			NormalizeRoomNumber(number),
		)

	case constraintRoomRoomTypeProperty:
		return ErrRoomAssignmentPropertyMismatch()

	default:
		return ErrRoomPersistence(
			operation,
			err,
		)
	}
}

func constraintName(
	err error,
) string {
	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		return ""
	}

	if pgErr.Code != sqlStateUniqueViolation &&
		pgErr.Code != sqlStateForeignKeyViolation {
		return ""
	}

	return pgErr.ConstraintName
}

// -------------------------------------------------------------------------
// Common Helpers
// -------------------------------------------------------------------------

func normalizeOptionalString(
	value *string,
) any {
	if value == nil {
		return nil
	}

	normalized := strings.TrimSpace(*value)

	if normalized == "" {
		return nil
	}

	return normalized
}

func sizeUnitValue(
	value *SizeUnit,
) any {
	if value == nil {
		return nil
	}

	return value.String()
}

func escapeLike(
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
