package availability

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
	availabilitySQLStateUniqueViolation     = "23505"
	availabilitySQLStateForeignKeyViolation = "23503"

	constraintInventoryOverrideBusinessUnique = "room_type_inventory_overrides_business_uidx"

	constraintInventoryOverrideRoomTypeProperty = "room_type_inventory_overrides_room_type_property_fk"

	constraintRestrictionBusinessUnique = "room_type_availability_restrictions_business_uidx"

	constraintRestrictionRoomTypeProperty = "room_type_availability_restrictions_room_type_property_fk"

	operationOverrideFindByID = "availability.override.find_by_id"

	operationOverrideFindByDate = "availability.override.find_by_date"

	operationOverrideExists = "availability.override.exists"

	operationOverridePeriod = "availability.override.period"

	operationRestrictionFindByID = "availability.restriction.find_by_id"

	operationRestrictionExists = "availability.restriction.exists"

	operationRestrictionPeriod = "availability.restriction.period"
)

const inventoryOverrideColumns = `
	id,
	property_id,
	room_type_id,
	inventory_date,
	sellable_inventory,
	reason,
	created_at,
	updated_at,
	deleted_at
`

const restrictionColumns = `
	id,
	property_id,
	room_type_id,
	restriction_date,
	restriction_type,
	reason,
	created_at,
	updated_at,
	deleted_at
`

// PostgresRepository implements Repository using PostgreSQL and pgx.
type PostgresRepository struct{}

// NewPostgresRepository creates a PostgreSQL-backed availability repository.
func NewPostgresRepository() *PostgresRepository {
	return &PostgresRepository{}
}

var _ Repository = (*PostgresRepository)(nil)

// -------------------------------------------------------------------------
// Inventory Overrides
// -------------------------------------------------------------------------

func (r *PostgresRepository) CreateInventoryOverride(
	ctx context.Context,
	db database.Querier,
	override *InventoryOverride,
) error {
	if override == nil {
		return ErrInventoryOverridePersistence(
			operationOverrideCreate,
			errors.New(
				"inventory override must not be nil",
			),
		)
	}

	const query = `
		INSERT INTO room_type_inventory_overrides (
			id,
			property_id,
			room_type_id,
			inventory_date,
			sellable_inventory,
			reason,
			created_at,
			updated_at,
			deleted_at
		)
		VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9
		)
	`

	_, err := db.Exec(
		ctx,
		query,
		override.ID.String(),
		override.PropertyID.String(),
		override.RoomTypeID.String(),
		NormalizeDate(override.Date),
		override.SellableInventory,
		normalizeAvailabilityOptionalString(
			override.Reason,
		),
		override.CreatedAt,
		override.UpdatedAt,
		override.DeletedAt,
	)
	if err != nil {
		return translateInventoryOverrideWriteError(
			err,
			override.PropertyID,
			override.RoomTypeID,
			override.Date,
			operationOverrideCreate,
		)
	}

	return nil
}

func (r *PostgresRepository) GetInventoryOverrideByID(
	ctx context.Context,
	db database.Querier,
	overrideID identifiers.ID,
) (*InventoryOverride, error) {
	query := `
		SELECT
			` + inventoryOverrideColumns + `
		FROM room_type_inventory_overrides
		WHERE id = $1
	`

	override, err := scanInventoryOverride(
		db.QueryRow(
			ctx,
			query,
			overrideID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil,
				ErrInventoryOverrideNotFound(
					overrideID,
				)
		}

		return nil,
			ErrInventoryOverridePersistence(
				operationOverrideFindByID,
				err,
			)
	}

	return override, nil
}

func (r *PostgresRepository) GetInventoryOverrideByPropertyAndID(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	overrideID identifiers.ID,
) (*InventoryOverride, error) {
	query := `
		SELECT
			` + inventoryOverrideColumns + `
		FROM room_type_inventory_overrides
		WHERE property_id = $1
		  AND id = $2
	`

	override, err := scanInventoryOverride(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			overrideID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil,
				ErrInventoryOverridePropertyMismatch()
		}

		return nil,
			ErrInventoryOverridePersistence(
				operationOverrideGet,
				err,
			)
	}

	return override, nil
}

func (r *PostgresRepository) GetInventoryOverrideByDate(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	date time.Time,
) (*InventoryOverride, error) {
	const query = `
		SELECT
			id,
			property_id,
			room_type_id,
			inventory_date,
			sellable_inventory,
			reason,
			created_at,
			updated_at,
			deleted_at
		FROM room_type_inventory_overrides
		WHERE property_id = $1
		  AND room_type_id = $2
		  AND inventory_date = $3
		  AND deleted_at IS NULL
	`

	override, err := scanInventoryOverride(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			roomTypeID.String(),
			NormalizeDate(date),
		),
	)
	if err != nil {
		// A missing override means availability should use baseline physical
		// inventory. It is not a domain failure.
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil,
			ErrInventoryOverridePersistence(
				operationOverrideFindByDate,
				err,
			)
	}

	return override, nil
}

func (r *PostgresRepository) ExistsInventoryOverride(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	date time.Time,
	excludeID *identifiers.ID,
) (bool, error) {
	const withoutExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM room_type_inventory_overrides
			WHERE property_id = $1
			  AND room_type_id = $2
			  AND inventory_date = $3
			  AND deleted_at IS NULL
		)
	`

	const withExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM room_type_inventory_overrides
			WHERE property_id = $1
			  AND room_type_id = $2
			  AND inventory_date = $3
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
			roomTypeID.String(),
			NormalizeDate(date),
		).Scan(&exists)
	} else {
		err = db.QueryRow(
			ctx,
			withExclusion,
			propertyID.String(),
			roomTypeID.String(),
			NormalizeDate(date),
			excludeID.String(),
		).Scan(&exists)
	}

	if err != nil {
		return false,
			ErrInventoryOverridePersistence(
				operationOverrideExists,
				err,
			)
	}

	return exists, nil
}

func (r *PostgresRepository) ListInventoryOverrides(
	ctx context.Context,
	db database.Querier,
	filter InventoryOverrideListFilter,
	page pagination.Params,
) ([]InventoryOverride, int64, error) {
	where, arguments := buildInventoryOverrideWhere(
		filter,
	)

	countQuery := `
		SELECT COUNT(*)
		FROM room_type_inventory_overrides
	` + where

	var total int64

	if err := db.QueryRow(
		ctx,
		countQuery,
		arguments...,
	).Scan(&total); err != nil {
		return nil, 0,
			ErrInventoryOverridePersistence(
				operationOverrideList,
				err,
			)
	}

	if total == 0 {
		return []InventoryOverride{}, 0, nil
	}

	limitPosition := len(arguments) + 1
	offsetPosition := len(arguments) + 2

	query := fmt.Sprintf(
		`
			SELECT
				%s
			FROM room_type_inventory_overrides
			%s
			ORDER BY
				inventory_date ASC,
				room_type_id ASC,
				id ASC
			LIMIT $%d
			OFFSET $%d
		`,
		inventoryOverrideColumns,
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
		return nil, 0,
			ErrInventoryOverridePersistence(
				operationOverrideList,
				err,
			)
	}
	defer rows.Close()

	overrides := make(
		[]InventoryOverride,
		0,
		page.Limit(),
	)

	for rows.Next() {
		override, scanErr :=
			scanInventoryOverride(rows)
		if scanErr != nil {
			return nil, 0,
				ErrInventoryOverridePersistence(
					operationOverrideList,
					scanErr,
				)
		}

		overrides = append(
			overrides,
			*override,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, 0,
			ErrInventoryOverridePersistence(
				operationOverrideList,
				err,
			)
	}

	return overrides, total, nil
}

func (r *PostgresRepository) ListInventoryOverridesForPeriod(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	period DatePeriod,
) ([]InventoryOverride, error) {
	period = NormalizeDatePeriod(period)

	const query = `
		SELECT
			id,
			property_id,
			room_type_id,
			inventory_date,
			sellable_inventory,
			reason,
			created_at,
			updated_at,
			deleted_at
		FROM room_type_inventory_overrides
		WHERE property_id = $1
		  AND room_type_id = $2
		  AND inventory_date >= $3
		  AND inventory_date < $4
		  AND deleted_at IS NULL
		ORDER BY inventory_date ASC, id ASC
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
		return nil,
			ErrInventoryOverridePersistence(
				operationOverridePeriod,
				err,
			)
	}
	defer rows.Close()

	overrides := make(
		[]InventoryOverride,
		0,
		period.Nights(),
	)

	for rows.Next() {
		override, scanErr :=
			scanInventoryOverride(rows)
		if scanErr != nil {
			return nil,
				ErrInventoryOverridePersistence(
					operationOverridePeriod,
					scanErr,
				)
		}

		overrides = append(
			overrides,
			*override,
		)
	}

	if err := rows.Err(); err != nil {
		return nil,
			ErrInventoryOverridePersistence(
				operationOverridePeriod,
				err,
			)
	}

	return overrides, nil
}

func (r *PostgresRepository) UpdateInventoryOverride(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	overrideID identifiers.ID,
	input UpdateInventoryOverride,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE room_type_inventory_overrides
		SET
			sellable_inventory = $3,
			reason = $4,
			updated_at = $5
		WHERE property_id = $1
		  AND id = $2
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		overrideID.String(),
		input.SellableInventory,
		normalizeAvailabilityOptionalString(
			input.Reason,
		),
		updatedAt,
	)
	if err != nil {
		return ErrInventoryOverridePersistence(
			operationOverrideUpdate,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrInventoryOverridePropertyMismatch()
	}

	return nil
}

func (r *PostgresRepository) SoftDeleteInventoryOverride(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	overrideID identifiers.ID,
	deletedAt time.Time,
) error {
	const query = `
		UPDATE room_type_inventory_overrides
		SET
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
		overrideID.String(),
		deletedAt,
	)
	if err != nil {
		return ErrInventoryOverridePersistence(
			operationOverrideDelete,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrInventoryOverridePropertyMismatch()
	}

	return nil
}

// -------------------------------------------------------------------------
// Restrictions
// -------------------------------------------------------------------------

func (r *PostgresRepository) CreateRestriction(
	ctx context.Context,
	db database.Querier,
	restriction *Restriction,
) error {
	if restriction == nil {
		return ErrRestrictionPersistence(
			operationRestrictionCreate,
			errors.New(
				"availability restriction must not be nil",
			),
		)
	}

	const query = `
		INSERT INTO room_type_availability_restrictions (
			id,
			property_id,
			room_type_id,
			restriction_date,
			restriction_type,
			reason,
			created_at,
			updated_at,
			deleted_at
		)
		VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9
		)
	`

	_, err := db.Exec(
		ctx,
		query,
		restriction.ID.String(),
		restriction.PropertyID.String(),
		restriction.RoomTypeID.String(),
		NormalizeDate(restriction.Date),
		restriction.Type.String(),
		normalizeAvailabilityOptionalString(
			restriction.Reason,
		),
		restriction.CreatedAt,
		restriction.UpdatedAt,
		restriction.DeletedAt,
	)
	if err != nil {
		return translateRestrictionWriteError(
			err,
			restriction.PropertyID,
			restriction.RoomTypeID,
			restriction.Date,
			restriction.Type,
			operationRestrictionCreate,
		)
	}

	return nil
}

func (r *PostgresRepository) GetRestrictionByID(
	ctx context.Context,
	db database.Querier,
	restrictionID identifiers.ID,
) (*Restriction, error) {
	query := `
		SELECT
			` + restrictionColumns + `
		FROM room_type_availability_restrictions
		WHERE id = $1
	`

	restriction, err := scanRestriction(
		db.QueryRow(
			ctx,
			query,
			restrictionID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil,
				ErrRestrictionNotFound(
					restrictionID,
				)
		}

		return nil,
			ErrRestrictionPersistence(
				operationRestrictionFindByID,
				err,
			)
	}

	return restriction, nil
}

func (r *PostgresRepository) GetRestrictionByPropertyAndID(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	restrictionID identifiers.ID,
) (*Restriction, error) {
	query := `
		SELECT
			` + restrictionColumns + `
		FROM room_type_availability_restrictions
		WHERE property_id = $1
		  AND id = $2
	`

	restriction, err := scanRestriction(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			restrictionID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil,
				ErrRestrictionPropertyMismatch()
		}

		return nil,
			ErrRestrictionPersistence(
				operationRestrictionGet,
				err,
			)
	}

	return restriction, nil
}

func (r *PostgresRepository) ExistsRestriction(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	date time.Time,
	restrictionType RestrictionType,
	excludeID *identifiers.ID,
) (bool, error) {
	const withoutExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM room_type_availability_restrictions
			WHERE property_id = $1
			  AND room_type_id = $2
			  AND restriction_date = $3
			  AND restriction_type = $4
			  AND deleted_at IS NULL
		)
	`

	const withExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM room_type_availability_restrictions
			WHERE property_id = $1
			  AND room_type_id = $2
			  AND restriction_date = $3
			  AND restriction_type = $4
			  AND id <> $5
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
			roomTypeID.String(),
			NormalizeDate(date),
			restrictionType.String(),
		).Scan(&exists)
	} else {
		err = db.QueryRow(
			ctx,
			withExclusion,
			propertyID.String(),
			roomTypeID.String(),
			NormalizeDate(date),
			restrictionType.String(),
			excludeID.String(),
		).Scan(&exists)
	}

	if err != nil {
		return false,
			ErrRestrictionPersistence(
				operationRestrictionExists,
				err,
			)
	}

	return exists, nil
}

func (r *PostgresRepository) ListRestrictions(
	ctx context.Context,
	db database.Querier,
	filter RestrictionListFilter,
	page pagination.Params,
) ([]Restriction, int64, error) {
	where, arguments := buildRestrictionWhere(
		filter,
	)

	countQuery := `
		SELECT COUNT(*)
		FROM room_type_availability_restrictions
	` + where

	var total int64

	if err := db.QueryRow(
		ctx,
		countQuery,
		arguments...,
	).Scan(&total); err != nil {
		return nil, 0,
			ErrRestrictionPersistence(
				operationRestrictionList,
				err,
			)
	}

	if total == 0 {
		return []Restriction{}, 0, nil
	}

	limitPosition := len(arguments) + 1
	offsetPosition := len(arguments) + 2

	query := fmt.Sprintf(
		`
			SELECT
				%s
			FROM room_type_availability_restrictions
			%s
			ORDER BY
				restriction_date ASC,
				restriction_type ASC,
				room_type_id ASC,
				id ASC
			LIMIT $%d
			OFFSET $%d
		`,
		restrictionColumns,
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
		return nil, 0,
			ErrRestrictionPersistence(
				operationRestrictionList,
				err,
			)
	}
	defer rows.Close()

	restrictions := make(
		[]Restriction,
		0,
		page.Limit(),
	)

	for rows.Next() {
		restriction, scanErr :=
			scanRestriction(rows)
		if scanErr != nil {
			return nil, 0,
				ErrRestrictionPersistence(
					operationRestrictionList,
					scanErr,
				)
		}

		restrictions = append(
			restrictions,
			*restriction,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, 0,
			ErrRestrictionPersistence(
				operationRestrictionList,
				err,
			)
	}

	return restrictions, total, nil
}

func (r *PostgresRepository) ListRestrictionsForPeriod(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	period DatePeriod,
) ([]Restriction, error) {
	period = NormalizeDatePeriod(period)

	const query = `
		SELECT
			id,
			property_id,
			room_type_id,
			restriction_date,
			restriction_type,
			reason,
			created_at,
			updated_at,
			deleted_at
		FROM room_type_availability_restrictions
		WHERE property_id = $1
		  AND room_type_id = $2
		  AND restriction_date >= $3
		  AND restriction_date < $4
		  AND deleted_at IS NULL
		ORDER BY
			restriction_date ASC,
			restriction_type ASC,
			id ASC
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
		return nil,
			ErrRestrictionPersistence(
				operationRestrictionPeriod,
				err,
			)
	}
	defer rows.Close()

	restrictions := make([]Restriction, 0)

	for rows.Next() {
		restriction, scanErr :=
			scanRestriction(rows)
		if scanErr != nil {
			return nil,
				ErrRestrictionPersistence(
					operationRestrictionPeriod,
					scanErr,
				)
		}

		restrictions = append(
			restrictions,
			*restriction,
		)
	}

	if err := rows.Err(); err != nil {
		return nil,
			ErrRestrictionPersistence(
				operationRestrictionPeriod,
				err,
			)
	}

	return restrictions, nil
}

func (r *PostgresRepository) UpdateRestriction(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	restrictionID identifiers.ID,
	input UpdateRestriction,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE room_type_availability_restrictions
		SET
			reason = $3,
			updated_at = $4
		WHERE property_id = $1
		  AND id = $2
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		restrictionID.String(),
		normalizeAvailabilityOptionalString(
			input.Reason,
		),
		updatedAt,
	)
	if err != nil {
		return ErrRestrictionPersistence(
			operationRestrictionUpdate,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrRestrictionPropertyMismatch()
	}

	return nil
}

func (r *PostgresRepository) SoftDeleteRestriction(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	restrictionID identifiers.ID,
	deletedAt time.Time,
) error {
	const query = `
		UPDATE room_type_availability_restrictions
		SET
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
		restrictionID.String(),
		deletedAt,
	)
	if err != nil {
		return ErrRestrictionPersistence(
			operationRestrictionDelete,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrRestrictionPropertyMismatch()
	}

	return nil
}

// -------------------------------------------------------------------------
// Baseline Physical Inventory
// -------------------------------------------------------------------------

func (r *PostgresRepository) CountBaselineInventory(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
) (int, error) {
	const query = `
		SELECT COUNT(*)
		FROM rooms
		WHERE property_id = $1
		  AND room_type_id = $2
		  AND status = 'ACTIVE'
		  AND deactivated_at IS NULL
		  AND deleted_at IS NULL
	`

	var count int64

	if err := db.QueryRow(
		ctx,
		query,
		propertyID.String(),
		roomTypeID.String(),
	).Scan(&count); err != nil {
		return 0, ErrAvailabilityPersistence(
			operationInventoryBaseline,
			err,
		)
	}

	const maxInt = int64(^uint(0) >> 1)

	if count < 0 || count > maxInt {
		return 0, ErrInvalidBaselineInventory(
			roomTypeID,
			-1,
		)
	}

	return int(count), nil
}

// -------------------------------------------------------------------------
// Query Builders
// -------------------------------------------------------------------------

func buildInventoryOverrideWhere(
	filter InventoryOverrideListFilter,
) (string, []any) {
	conditions := make([]string, 0, 6)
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

	if filter.Period != nil {
		period := NormalizeDatePeriod(
			*filter.Period,
		)

		startPlaceholder := addArgument(
			period.StartDate,
		)

		endPlaceholder := addArgument(
			period.EndDate,
		)

		conditions = append(
			conditions,
			"inventory_date >= "+
				startPlaceholder,
			"inventory_date < "+
				endPlaceholder,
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

func buildRestrictionWhere(
	filter RestrictionListFilter,
) (string, []any) {
	conditions := make([]string, 0, 7)
	arguments := make([]any, 0, 5)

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

	if filter.Type != nil {
		conditions = append(
			conditions,
			"restriction_type = "+
				addArgument(
					filter.Type.String(),
				),
		)
	}

	if filter.Period != nil {
		period := NormalizeDatePeriod(
			*filter.Period,
		)

		startPlaceholder := addArgument(
			period.StartDate,
		)

		endPlaceholder := addArgument(
			period.EndDate,
		)

		conditions = append(
			conditions,
			"restriction_date >= "+
				startPlaceholder,
			"restriction_date < "+
				endPlaceholder,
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

func scanInventoryOverride(
	row pgx.Row,
) (*InventoryOverride, error) {
	var override InventoryOverride

	var id string
	var propertyID string
	var roomTypeID string

	err := row.Scan(
		&id,
		&propertyID,
		&roomTypeID,
		&override.Date,
		&override.SellableInventory,
		&override.Reason,
		&override.CreatedAt,
		&override.UpdatedAt,
		&override.DeletedAt,
	)
	if err != nil {
		return nil, err
	}

	parsedID, err := identifiers.Parse(id)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored inventory override identifier: %w",
			err,
		)
	}

	parsedPropertyID, err :=
		identifiers.Parse(propertyID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored inventory override property identifier: %w",
			err,
		)
	}

	parsedRoomTypeID, err :=
		identifiers.Parse(roomTypeID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored inventory override room type identifier: %w",
			err,
		)
	}

	override.ID = parsedID
	override.PropertyID = parsedPropertyID
	override.RoomTypeID = parsedRoomTypeID
	override.Date = NormalizeDate(override.Date)

	return &override, nil
}

func scanRestriction(
	row pgx.Row,
) (*Restriction, error) {
	var restriction Restriction

	var id string
	var propertyID string
	var roomTypeID string
	var restrictionType string

	err := row.Scan(
		&id,
		&propertyID,
		&roomTypeID,
		&restriction.Date,
		&restrictionType,
		&restriction.Reason,
		&restriction.CreatedAt,
		&restriction.UpdatedAt,
		&restriction.DeletedAt,
	)
	if err != nil {
		return nil, err
	}

	parsedID, err := identifiers.Parse(id)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored availability restriction identifier: %w",
			err,
		)
	}

	parsedPropertyID, err :=
		identifiers.Parse(propertyID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored restriction property identifier: %w",
			err,
		)
	}

	parsedRoomTypeID, err :=
		identifiers.Parse(roomTypeID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored restriction room type identifier: %w",
			err,
		)
	}

	parsedType := ParseRestrictionType(
		restrictionType,
	)

	if !parsedType.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored availability restriction type %q",
			restrictionType,
		)
	}

	restriction.ID = parsedID
	restriction.PropertyID = parsedPropertyID
	restriction.RoomTypeID = parsedRoomTypeID
	restriction.Date = NormalizeDate(
		restriction.Date,
	)
	restriction.Type = parsedType

	return &restriction, nil
}

// -------------------------------------------------------------------------
// Error Translation
// -------------------------------------------------------------------------

func translateInventoryOverrideWriteError(
	err error,
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	date time.Time,
	operation string,
) error {
	switch availabilityConstraintName(err) {
	case constraintInventoryOverrideBusinessUnique:
		return ErrInventoryOverrideAlreadyExists(
			propertyID,
			roomTypeID,
			date,
		)

	case constraintInventoryOverrideRoomTypeProperty:
		return ErrRoomTypePropertyMismatch()

	default:
		return ErrInventoryOverridePersistence(
			operation,
			err,
		)
	}
}

func translateRestrictionWriteError(
	err error,
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	date time.Time,
	restrictionType RestrictionType,
	operation string,
) error {
	switch availabilityConstraintName(err) {
	case constraintRestrictionBusinessUnique:
		return ErrRestrictionAlreadyExists(
			propertyID,
			roomTypeID,
			date,
			restrictionType,
		)

	case constraintRestrictionRoomTypeProperty:
		return ErrRoomTypePropertyMismatch()

	default:
		return ErrRestrictionPersistence(
			operation,
			err,
		)
	}
}

func availabilityConstraintName(
	err error,
) string {
	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		return ""
	}

	if pgErr.Code !=
		availabilitySQLStateUniqueViolation &&
		pgErr.Code !=
			availabilitySQLStateForeignKeyViolation {
		return ""
	}

	return pgErr.ConstraintName
}

// -------------------------------------------------------------------------
// Common Helpers
// -------------------------------------------------------------------------

func normalizeAvailabilityOptionalString(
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
