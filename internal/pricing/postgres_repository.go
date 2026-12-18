package pricing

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
	pricingSQLStateUniqueViolation     = "23505"
	pricingSQLStateForeignKeyViolation = "23503"

	constraintRatePlanNameUnique = "rate_plans_property_name_uidx"

	constraintRatePlanCodeUnique = "rate_plans_property_code_uidx"

	constraintRateBusinessIntervalUnique = "room_type_rates_business_interval_uidx"

	constraintRateRoomTypeProperty = "room_type_rates_room_type_property_fk"

	constraintRatePlanProperty = "room_type_rates_rate_plan_property_fk"

	constraintRatePlanReference = "room_type_rates_rate_plan_property_fk"

	pricingOperationRatePlanFindByID = "pricing.rate_plan.find_by_id"

	pricingOperationRatePlanFindByCode = "pricing.rate_plan.find_by_code"

	pricingOperationRatePlanNameExists = "pricing.rate_plan.name_exists"

	pricingOperationRatePlanCodeExists = "pricing.rate_plan.code_exists"

	pricingOperationRatePlanStatus = "pricing.rate_plan.update_status"

	pricingOperationRatePlanVisibility = "pricing.rate_plan.update_visibility"

	pricingOperationRatePlanReactivate = "pricing.rate_plan.reactivate"

	pricingOperationRatePlanUsage = "pricing.rate_plan.usage"

	pricingOperationRateFindByID = "pricing.room_type_rate.find_by_id"

	pricingOperationRateStatus = "pricing.room_type_rate.update_status"

	pricingOperationRateReactivate = "pricing.room_type_rate.reactivate"

	pricingOperationRateOverlap = "pricing.room_type_rate.overlap"

	pricingOperationRateCandidates = "pricing.room_type_rate.candidates"
)

// ratePlanColumns must remain in the order expected by scanRatePlan.
const ratePlanColumns = `
	id,
	property_id,
	name,
	code,
	description,
	status,
	currency,
	minimum_nights,
	maximum_nights,
	minimum_advance_days,
	maximum_advance_days,
	breakfast_included,
	refundable,
	cancellation_policy,
	public_visible,
	sort_order,
	created_at,
	updated_at,
	deactivated_at,
	deleted_at
`

// Monetary numeric values are cast to text deliberately. The domain parser
// converts those exact decimal strings into integer minor units.
const roomTypeRateColumns = `
	id,
	property_id,
	room_type_id,
	rate_plan_id,
	start_date,
	end_date,
	nightly_rate::text,
	currency,
	additional_adult_rate::text,
	additional_child_rate::text,
	included_adults,
	included_children,
	status,
	created_at,
	updated_at,
	deactivated_at,
	deleted_at
`

// PostgresRepository implements Repository using PostgreSQL and pgx.
type PostgresRepository struct{}

// NewPostgresRepository creates a PostgreSQL-backed pricing repository.
func NewPostgresRepository() *PostgresRepository {
	return &PostgresRepository{}
}

var _ Repository = (*PostgresRepository)(nil)

// -------------------------------------------------------------------------
// Rate Plans
// -------------------------------------------------------------------------

func (r *PostgresRepository) CreateRatePlan(
	ctx context.Context,
	db database.Querier,
	ratePlan *RatePlan,
) error {
	if ratePlan == nil {
		return ErrRatePlanPersistence(
			operationRatePlanCreate,
			errors.New("rate plan must not be nil"),
		)
	}

	const query = `
		INSERT INTO rate_plans (
			id,
			property_id,
			name,
			code,
			description,
			status,
			currency,
			minimum_nights,
			maximum_nights,
			minimum_advance_days,
			maximum_advance_days,
			breakfast_included,
			refundable,
			cancellation_policy,
			public_visible,
			sort_order,
			created_at,
			updated_at,
			deactivated_at,
			deleted_at
		)
		VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10,
			$11, $12, $13, $14, $15,
			$16, $17, $18, $19, $20
		)
	`

	_, err := db.Exec(
		ctx,
		query,
		ratePlan.ID.String(),
		ratePlan.PropertyID.String(),
		strings.TrimSpace(ratePlan.Name),
		NormalizeRatePlanCode(ratePlan.Code),
		normalizePricingOptionalString(
			ratePlan.Description,
		),
		ratePlan.Status.String(),
		NormalizeCurrency(ratePlan.Currency),
		ratePlan.StayRestrictions.MinimumNights,
		ratePlan.StayRestrictions.MaximumNights,
		ratePlan.BookingWindow.MinimumAdvanceDays,
		ratePlan.BookingWindow.MaximumAdvanceDays,
		ratePlan.BreakfastIncluded,
		ratePlan.Refundable,
		normalizePricingOptionalString(
			ratePlan.CancellationPolicy,
		),
		ratePlan.PublicVisible,
		ratePlan.SortOrder,
		ratePlan.CreatedAt,
		ratePlan.UpdatedAt,
		ratePlan.DeactivatedAt,
		ratePlan.DeletedAt,
	)
	if err != nil {
		return translateRatePlanWriteError(
			err,
			ratePlan.PropertyID,
			ratePlan.Name,
			ratePlan.Code,
			operationRatePlanCreate,
		)
	}

	return nil
}

func (r *PostgresRepository) GetRatePlanByID(
	ctx context.Context,
	db database.Querier,
	ratePlanID identifiers.ID,
) (*RatePlan, error) {
	query := `
		SELECT
			` + ratePlanColumns + `
		FROM rate_plans
		WHERE id = $1
	`

	ratePlan, err := scanRatePlan(
		db.QueryRow(
			ctx,
			query,
			ratePlanID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRatePlanNotFound(
				ratePlanID,
			)
		}

		return nil, ErrRatePlanPersistence(
			pricingOperationRatePlanFindByID,
			err,
		)
	}

	return ratePlan, nil
}

func (r *PostgresRepository) GetRatePlanByPropertyAndID(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	ratePlanID identifiers.ID,
) (*RatePlan, error) {
	query := `
		SELECT
			` + ratePlanColumns + `
		FROM rate_plans
		WHERE property_id = $1
		  AND id = $2
	`

	ratePlan, err := scanRatePlan(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			ratePlanID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRatePlanPropertyMismatch()
		}

		return nil, ErrRatePlanPersistence(
			operationRatePlanGet,
			err,
		)
	}

	return ratePlan, nil
}

func (r *PostgresRepository) GetRatePlanByCode(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	code string,
) (*RatePlan, error) {
	query := `
		SELECT
			` + ratePlanColumns + `
		FROM rate_plans
		WHERE property_id = $1
		  AND code = $2
		  AND deleted_at IS NULL
	`

	ratePlan, err := scanRatePlan(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			NormalizeRatePlanCode(code),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRatePlanPropertyMismatch()
		}

		return nil, ErrRatePlanPersistence(
			pricingOperationRatePlanFindByCode,
			err,
		)
	}

	return ratePlan, nil
}

func (r *PostgresRepository) ExistsRatePlanByName(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	name string,
	excludeID *identifiers.ID,
) (bool, error) {
	const withoutExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM rate_plans
			WHERE property_id = $1
			  AND lower(name) = lower($2)
			  AND deleted_at IS NULL
		)
	`

	const withExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM rate_plans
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
		return false, ErrRatePlanPersistence(
			pricingOperationRatePlanNameExists,
			err,
		)
	}

	return exists, nil
}

func (r *PostgresRepository) ExistsRatePlanByCode(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	code string,
	excludeID *identifiers.ID,
) (bool, error) {
	const withoutExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM rate_plans
			WHERE property_id = $1
			  AND code = $2
			  AND deleted_at IS NULL
		)
	`

	const withExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM rate_plans
			WHERE property_id = $1
			  AND code = $2
			  AND id <> $3
			  AND deleted_at IS NULL
		)
	`

	var exists bool
	var err error

	code = NormalizeRatePlanCode(code)

	if excludeID == nil {
		err = db.QueryRow(
			ctx,
			withoutExclusion,
			propertyID.String(),
			code,
		).Scan(&exists)
	} else {
		err = db.QueryRow(
			ctx,
			withExclusion,
			propertyID.String(),
			code,
			excludeID.String(),
		).Scan(&exists)
	}

	if err != nil {
		return false, ErrRatePlanPersistence(
			pricingOperationRatePlanCodeExists,
			err,
		)
	}

	return exists, nil
}

func (r *PostgresRepository) ListRatePlans(
	ctx context.Context,
	db database.Querier,
	filter RatePlanListFilter,
	page pagination.Params,
) ([]RatePlan, int64, error) {
	where, arguments := buildRatePlanWhere(filter)

	countQuery := `
		SELECT COUNT(*)
		FROM rate_plans
	` + where

	var total int64

	if err := db.QueryRow(
		ctx,
		countQuery,
		arguments...,
	).Scan(&total); err != nil {
		return nil, 0, ErrRatePlanPersistence(
			operationRatePlanList,
			err,
		)
	}

	if total == 0 {
		return []RatePlan{}, 0, nil
	}

	limitPosition := len(arguments) + 1
	offsetPosition := len(arguments) + 2

	query := fmt.Sprintf(
		`
			SELECT
				%s
			FROM rate_plans
			%s
			ORDER BY
				sort_order ASC,
				name ASC,
				id ASC
			LIMIT $%d
			OFFSET $%d
		`,
		ratePlanColumns,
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
		return nil, 0, ErrRatePlanPersistence(
			operationRatePlanList,
			err,
		)
	}
	defer rows.Close()

	ratePlans := make(
		[]RatePlan,
		0,
		page.Limit(),
	)

	for rows.Next() {
		ratePlan, scanErr := scanRatePlan(rows)
		if scanErr != nil {
			return nil, 0, ErrRatePlanPersistence(
				operationRatePlanList,
				scanErr,
			)
		}

		ratePlans = append(
			ratePlans,
			*ratePlan,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, ErrRatePlanPersistence(
			operationRatePlanList,
			err,
		)
	}

	return ratePlans, total, nil
}

func (r *PostgresRepository) UpdateRatePlan(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	ratePlanID identifiers.ID,
	input UpdateRatePlan,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE rate_plans
		SET
			name = $3,
			code = $4,
			description = $5,
			currency = $6,
			minimum_nights = $7,
			maximum_nights = $8,
			minimum_advance_days = $9,
			maximum_advance_days = $10,
			breakfast_included = $11,
			refundable = $12,
			cancellation_policy = $13,
			sort_order = $14,
			updated_at = $15
		WHERE property_id = $1
		  AND id = $2
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		ratePlanID.String(),
		strings.TrimSpace(input.Name),
		NormalizeRatePlanCode(input.Code),
		normalizePricingOptionalString(
			input.Description,
		),
		NormalizeCurrency(input.Currency),
		input.StayRestrictions.MinimumNights,
		input.StayRestrictions.MaximumNights,
		input.BookingWindow.MinimumAdvanceDays,
		input.BookingWindow.MaximumAdvanceDays,
		input.BreakfastIncluded,
		input.Refundable,
		normalizePricingOptionalString(
			input.CancellationPolicy,
		),
		input.SortOrder,
		updatedAt,
	)
	if err != nil {
		return translateRatePlanWriteError(
			err,
			propertyID,
			input.Name,
			input.Code,
			operationRatePlanUpdate,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrRatePlanPropertyMismatch()
	}

	return nil
}

func (r *PostgresRepository) UpdateRatePlanStatus(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	ratePlanID identifiers.ID,
	status Status,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE rate_plans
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
		ratePlanID.String(),
		status.String(),
		updatedAt,
	)
	if err != nil {
		return ErrRatePlanPersistence(
			pricingOperationRatePlanStatus,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrRatePlanPropertyMismatch()
	}

	return nil
}

func (r *PostgresRepository) SetRatePlanPublicVisibility(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	ratePlanID identifiers.ID,
	visible bool,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE rate_plans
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
		ratePlanID.String(),
		visible,
		updatedAt,
	)
	if err != nil {
		return ErrRatePlanPersistence(
			pricingOperationRatePlanVisibility,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrRatePlanPropertyMismatch()
	}

	return nil
}

func (r *PostgresRepository) DeactivateRatePlan(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	ratePlanID identifiers.ID,
	deactivatedAt time.Time,
) error {
	const query = `
		UPDATE rate_plans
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
		ratePlanID.String(),
		deactivatedAt,
	)
	if err != nil {
		return ErrRatePlanPersistence(
			operationRatePlanDeactivate,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	ratePlan, err := r.GetRatePlanByPropertyAndID(
		ctx,
		db,
		propertyID,
		ratePlanID,
	)
	if err != nil {
		return err
	}

	if ratePlan.IsDeleted() {
		return ErrRatePlanDeleted(ratePlanID)
	}

	if ratePlan.IsDeactivated() {
		return ErrRatePlanAlreadyDeactivated(
			ratePlanID,
		)
	}

	return ErrInvalidRatePlanTransition(
		ratePlan.Status,
		StatusInactive,
	)
}

func (r *PostgresRepository) ReactivateRatePlan(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	ratePlanID identifiers.ID,
	status Status,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE rate_plans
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
		ratePlanID.String(),
		status.String(),
		updatedAt,
	)
	if err != nil {
		return ErrRatePlanPersistence(
			pricingOperationRatePlanReactivate,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	ratePlan, err := r.GetRatePlanByPropertyAndID(
		ctx,
		db,
		propertyID,
		ratePlanID,
	)
	if err != nil {
		return err
	}

	if ratePlan.IsDeleted() {
		return ErrRatePlanDeleted(ratePlanID)
	}

	return ErrRatePlanNotDeactivated(ratePlanID)
}

func (r *PostgresRepository) RatePlanHasRates(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	ratePlanID identifiers.ID,
) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1
			FROM room_type_rates
			WHERE property_id = $1
			  AND rate_plan_id = $2
			  AND deleted_at IS NULL
		)
	`

	var exists bool

	if err := db.QueryRow(
		ctx,
		query,
		propertyID.String(),
		ratePlanID.String(),
	).Scan(&exists); err != nil {
		return false, ErrRatePlanPersistence(
			pricingOperationRatePlanUsage,
			err,
		)
	}

	return exists, nil
}

func (r *PostgresRepository) SoftDeleteRatePlan(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	ratePlanID identifiers.ID,
	deletedAt time.Time,
) error {
	const query = `
		UPDATE rate_plans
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
		ratePlanID.String(),
		deletedAt,
	)
	if err != nil {
		if pricingConstraintName(err) ==
			constraintRatePlanReference {
			return ErrRatePlanInUse(
				ratePlanID,
			)
		}

		return ErrRatePlanPersistence(
			operationRatePlanDelete,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrRatePlanPropertyMismatch()
	}

	return nil
}

// -------------------------------------------------------------------------
// Room-Type Rates
// -------------------------------------------------------------------------

func (r *PostgresRepository) CreateRoomTypeRate(
	ctx context.Context,
	db database.Querier,
	rate *RoomTypeRate,
) error {
	if rate == nil {
		return ErrRoomTypeRatePersistence(
			operationRateCreate,
			errors.New(
				"room type rate must not be nil",
			),
		)
	}

	period := NormalizeRatePeriod(rate.Period)

	const query = `
		INSERT INTO room_type_rates (
			id,
			property_id,
			room_type_id,
			rate_plan_id,
			start_date,
			end_date,
			nightly_rate,
			currency,
			additional_adult_rate,
			additional_child_rate,
			included_adults,
			included_children,
			status,
			created_at,
			updated_at,
			deactivated_at,
			deleted_at
		)
		VALUES (
			$1, $2, $3, $4, $5,
			$6, $7::numeric, $8, $9::numeric,
			$10::numeric, $11, $12, $13,
			$14, $15, $16, $17
		)
	`

	_, err := db.Exec(
		ctx,
		query,
		rate.ID.String(),
		rate.PropertyID.String(),
		rate.RoomTypeID.String(),
		rate.RatePlanID.String(),
		period.StartDate,
		period.EndDate,
		rate.NightlyRate.String(),
		NormalizeCurrency(rate.Currency),
		rate.OccupancyPricing.
			AdditionalAdultRate.String(),
		rate.OccupancyPricing.
			AdditionalChildRate.String(),
		rate.OccupancyPricing.IncludedAdults,
		rate.OccupancyPricing.IncludedChildren,
		rate.Status.String(),
		rate.CreatedAt,
		rate.UpdatedAt,
		rate.DeactivatedAt,
		rate.DeletedAt,
	)
	if err != nil {
		return translateRoomTypeRateWriteError(
			err,
			rate.PropertyID,
			rate.RoomTypeID,
			rate.RatePlanID,
			rate.Period,
			operationRateCreate,
		)
	}

	return nil
}

func (r *PostgresRepository) GetRoomTypeRateByID(
	ctx context.Context,
	db database.Querier,
	rateID identifiers.ID,
) (*RoomTypeRate, error) {
	query := `
		SELECT
			` + roomTypeRateColumns + `
		FROM room_type_rates
		WHERE id = $1
	`

	rate, err := scanRoomTypeRate(
		db.QueryRow(
			ctx,
			query,
			rateID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoomTypeRateNotFound(
				rateID,
			)
		}

		return nil, ErrRoomTypeRatePersistence(
			pricingOperationRateFindByID,
			err,
		)
	}

	return rate, nil
}

func (r *PostgresRepository) GetRoomTypeRateByPropertyAndID(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	rateID identifiers.ID,
) (*RoomTypeRate, error) {
	query := `
		SELECT
			` + roomTypeRateColumns + `
		FROM room_type_rates
		WHERE property_id = $1
		  AND id = $2
	`

	rate, err := scanRoomTypeRate(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			rateID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil,
				ErrRoomTypeRatePropertyMismatch()
		}

		return nil, ErrRoomTypeRatePersistence(
			operationRateGet,
			err,
		)
	}

	return rate, nil
}

func (r *PostgresRepository) ListRoomTypeRates(
	ctx context.Context,
	db database.Querier,
	filter RoomTypeRateListFilter,
	page pagination.Params,
) ([]RoomTypeRate, int64, error) {
	where, arguments := buildRoomTypeRateWhere(
		filter,
	)

	countQuery := `
		SELECT COUNT(*)
		FROM room_type_rates
	` + where

	var total int64

	if err := db.QueryRow(
		ctx,
		countQuery,
		arguments...,
	).Scan(&total); err != nil {
		return nil, 0,
			ErrRoomTypeRatePersistence(
				operationRateList,
				err,
			)
	}

	if total == 0 {
		return []RoomTypeRate{}, 0, nil
	}

	limitPosition := len(arguments) + 1
	offsetPosition := len(arguments) + 2

	query := fmt.Sprintf(
		`
			SELECT
				%s
			FROM room_type_rates
			%s
			ORDER BY
				start_date ASC,
				end_date ASC,
				room_type_id ASC,
				rate_plan_id ASC,
				id ASC
			LIMIT $%d
			OFFSET $%d
		`,
		roomTypeRateColumns,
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
			ErrRoomTypeRatePersistence(
				operationRateList,
				err,
			)
	}
	defer rows.Close()

	rates := make(
		[]RoomTypeRate,
		0,
		page.Limit(),
	)

	for rows.Next() {
		rate, scanErr := scanRoomTypeRate(rows)
		if scanErr != nil {
			return nil, 0,
				ErrRoomTypeRatePersistence(
					operationRateList,
					scanErr,
				)
		}

		rates = append(rates, *rate)
	}

	if err := rows.Err(); err != nil {
		return nil, 0,
			ErrRoomTypeRatePersistence(
				operationRateList,
				err,
			)
	}

	return rates, total, nil
}

func (r *PostgresRepository) UpdateRoomTypeRate(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	rateID identifiers.ID,
	input UpdateRoomTypeRate,
	updatedAt time.Time,
) error {
	period := NormalizeRatePeriod(input.Period)

	const query = `
		UPDATE room_type_rates
		SET
			start_date = $3,
			end_date = $4,
			nightly_rate = $5::numeric,
			currency = $6,
			additional_adult_rate = $7::numeric,
			additional_child_rate = $8::numeric,
			included_adults = $9,
			included_children = $10,
			updated_at = $11
		WHERE property_id = $1
		  AND id = $2
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		rateID.String(),
		period.StartDate,
		period.EndDate,
		input.NightlyRate.String(),
		NormalizeCurrency(input.Currency),
		input.OccupancyPricing.
			AdditionalAdultRate.String(),
		input.OccupancyPricing.
			AdditionalChildRate.String(),
		input.OccupancyPricing.IncludedAdults,
		input.OccupancyPricing.IncludedChildren,
		updatedAt,
	)
	if err != nil {
		existing, findErr :=
			r.GetRoomTypeRateByPropertyAndID(
				ctx,
				db,
				propertyID,
				rateID,
			)

		if findErr == nil {
			return translateRoomTypeRateWriteError(
				err,
				propertyID,
				existing.RoomTypeID,
				existing.RatePlanID,
				input.Period,
				operationRateUpdate,
			)
		}

		return ErrRoomTypeRatePersistence(
			operationRateUpdate,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrRoomTypeRatePropertyMismatch()
	}

	return nil
}

func (r *PostgresRepository) UpdateRoomTypeRateStatus(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	rateID identifiers.ID,
	status Status,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE room_type_rates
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
		rateID.String(),
		status.String(),
		updatedAt,
	)
	if err != nil {
		return ErrRoomTypeRatePersistence(
			pricingOperationRateStatus,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrRoomTypeRatePropertyMismatch()
	}

	return nil
}

func (r *PostgresRepository) DeactivateRoomTypeRate(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	rateID identifiers.ID,
	deactivatedAt time.Time,
) error {
	const query = `
		UPDATE room_type_rates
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
		rateID.String(),
		deactivatedAt,
	)
	if err != nil {
		return ErrRoomTypeRatePersistence(
			operationRateDeactivate,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	rate, err :=
		r.GetRoomTypeRateByPropertyAndID(
			ctx,
			db,
			propertyID,
			rateID,
		)
	if err != nil {
		return err
	}

	if rate.IsDeleted() {
		return ErrRoomTypeRateDeleted(rateID)
	}

	if rate.IsDeactivated() {
		return ErrRoomTypeRateAlreadyDeactivated(
			rateID,
		)
	}

	return ErrInvalidRoomTypeRateTransition(
		rate.Status,
		StatusInactive,
	)
}

func (r *PostgresRepository) ReactivateRoomTypeRate(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	rateID identifiers.ID,
	status Status,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE room_type_rates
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
		rateID.String(),
		status.String(),
		updatedAt,
	)
	if err != nil {
		return ErrRoomTypeRatePersistence(
			pricingOperationRateReactivate,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	rate, err :=
		r.GetRoomTypeRateByPropertyAndID(
			ctx,
			db,
			propertyID,
			rateID,
		)
	if err != nil {
		return err
	}

	if rate.IsDeleted() {
		return ErrRoomTypeRateDeleted(rateID)
	}

	return ErrRoomTypeRateNotDeactivated(
		rateID,
	)
}

func (r *PostgresRepository) SoftDeleteRoomTypeRate(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	rateID identifiers.ID,
	deletedAt time.Time,
) error {
	const query = `
		UPDATE room_type_rates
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
		rateID.String(),
		deletedAt,
	)
	if err != nil {
		return ErrRoomTypeRatePersistence(
			operationRateDelete,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrRoomTypeRatePropertyMismatch()
	}

	return nil
}

// -------------------------------------------------------------------------
// Overlap Detection
// -------------------------------------------------------------------------

func (r *PostgresRepository) HasOverlappingRate(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	ratePlanID identifiers.ID,
	period RatePeriod,
	excludeID *identifiers.ID,
) (bool, error) {
	period = NormalizeRatePeriod(period)

	const withoutExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM room_type_rates
			WHERE property_id = $1
			  AND room_type_id = $2
			  AND rate_plan_id = $3
			  AND deleted_at IS NULL
			  AND start_date < $5
			  AND end_date > $4
		)
	`

	const withExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM room_type_rates
			WHERE property_id = $1
			  AND room_type_id = $2
			  AND rate_plan_id = $3
			  AND id <> $6
			  AND deleted_at IS NULL
			  AND start_date < $5
			  AND end_date > $4
		)
	`

	var overlaps bool
	var err error

	if excludeID == nil {
		err = db.QueryRow(
			ctx,
			withoutExclusion,
			propertyID.String(),
			roomTypeID.String(),
			ratePlanID.String(),
			period.StartDate,
			period.EndDate,
		).Scan(&overlaps)
	} else {
		err = db.QueryRow(
			ctx,
			withExclusion,
			propertyID.String(),
			roomTypeID.String(),
			ratePlanID.String(),
			period.StartDate,
			period.EndDate,
			excludeID.String(),
		).Scan(&overlaps)
	}

	if err != nil {
		return false,
			ErrRoomTypeRatePersistence(
				pricingOperationRateOverlap,
				err,
			)
	}

	return overlaps, nil
}

// -------------------------------------------------------------------------
// Active Price Resolution
// -------------------------------------------------------------------------

func (r *PostgresRepository) ListActiveRateCandidates(
	ctx context.Context,
	db database.Querier,
	request ActiveRateQuery,
) ([]RoomTypeRate, error) {
	stay := NormalizeRatePeriod(request.Stay)

	arguments := []any{
		request.PropertyID.String(),
		request.RoomTypeID.String(),
		stay.StartDate,
		stay.EndDate,
	}

	query := `
		SELECT
			` + roomTypeRateColumns + `
		FROM room_type_rates
		WHERE property_id = $1
		  AND room_type_id = $2
		  AND status = 'ACTIVE'
		  AND deactivated_at IS NULL
		  AND deleted_at IS NULL
		  AND start_date < $4
		  AND end_date > $3
	`

	if request.RatePlanID != nil {
		arguments = append(
			arguments,
			request.RatePlanID.String(),
		)

		query += `
		  AND rate_plan_id = $5
		`
	}

	query += `
		ORDER BY
			start_date ASC,
			end_date ASC,
			rate_plan_id ASC,
			id ASC
	`

	rows, err := db.Query(
		ctx,
		query,
		arguments...,
	)
	if err != nil {
		return nil,
			ErrRoomTypeRatePersistence(
				pricingOperationRateCandidates,
				err,
			)
	}
	defer rows.Close()

	rates := make([]RoomTypeRate, 0)

	for rows.Next() {
		rate, scanErr := scanRoomTypeRate(rows)
		if scanErr != nil {
			return nil,
				ErrRoomTypeRatePersistence(
					pricingOperationRateCandidates,
					scanErr,
				)
		}

		rates = append(rates, *rate)
	}

	if err := rows.Err(); err != nil {
		return nil,
			ErrRoomTypeRatePersistence(
				pricingOperationRateCandidates,
				err,
			)
	}

	return rates, nil
}

// -------------------------------------------------------------------------
// Query Builders
// -------------------------------------------------------------------------

func buildRatePlanWhere(
	filter RatePlanListFilter,
) (string, []any) {
	conditions := make([]string, 0, 8)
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

	if !filter.IncludeDeactivated {
		conditions = append(
			conditions,
			"deactivated_at IS NULL",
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

	if filter.Currency != nil {
		conditions = append(
			conditions,
			"currency = "+
				addArgument(
					NormalizeCurrency(
						*filter.Currency,
					),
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
			"%" + escapePricingLike(search) + "%",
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

func buildRoomTypeRateWhere(
	filter RoomTypeRateListFilter,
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

	if !filter.IncludeDeactivated {
		conditions = append(
			conditions,
			"deactivated_at IS NULL",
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

	if filter.Currency != nil {
		conditions = append(
			conditions,
			"currency = "+
				addArgument(
					NormalizeCurrency(
						*filter.Currency,
					),
				),
		)
	}

	if filter.OverlappingPeriod != nil {
		period := NormalizeRatePeriod(
			*filter.OverlappingPeriod,
		)

		startPlaceholder := addArgument(
			period.StartDate,
		)

		endPlaceholder := addArgument(
			period.EndDate,
		)

		conditions = append(
			conditions,
			"start_date < "+endPlaceholder,
			"end_date > "+startPlaceholder,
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

func scanRatePlan(
	row pgx.Row,
) (*RatePlan, error) {
	var ratePlan RatePlan

	var id string
	var propertyID string
	var status string

	err := row.Scan(
		&id,
		&propertyID,
		&ratePlan.Name,
		&ratePlan.Code,
		&ratePlan.Description,
		&status,
		&ratePlan.Currency,
		&ratePlan.StayRestrictions.MinimumNights,
		&ratePlan.StayRestrictions.MaximumNights,
		&ratePlan.BookingWindow.MinimumAdvanceDays,
		&ratePlan.BookingWindow.MaximumAdvanceDays,
		&ratePlan.BreakfastIncluded,
		&ratePlan.Refundable,
		&ratePlan.CancellationPolicy,
		&ratePlan.PublicVisible,
		&ratePlan.SortOrder,
		&ratePlan.CreatedAt,
		&ratePlan.UpdatedAt,
		&ratePlan.DeactivatedAt,
		&ratePlan.DeletedAt,
	)
	if err != nil {
		return nil, err
	}

	parsedID, err := identifiers.Parse(id)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored rate plan identifier: %w",
			err,
		)
	}

	parsedPropertyID, err :=
		identifiers.Parse(propertyID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored rate plan property identifier: %w",
			err,
		)
	}

	parsedStatus := ParseStatus(status)
	if !parsedStatus.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored rate plan status %q",
			status,
		)
	}

	ratePlan.ID = parsedID
	ratePlan.PropertyID = parsedPropertyID
	ratePlan.Status = parsedStatus

	return &ratePlan, nil
}

func scanRoomTypeRate(
	row pgx.Row,
) (*RoomTypeRate, error) {
	var rate RoomTypeRate

	var id string
	var propertyID string
	var roomTypeID string
	var ratePlanID string
	var status string

	var nightlyRate string
	var additionalAdultRate string
	var additionalChildRate string

	err := row.Scan(
		&id,
		&propertyID,
		&roomTypeID,
		&ratePlanID,
		&rate.Period.StartDate,
		&rate.Period.EndDate,
		&nightlyRate,
		&rate.Currency,
		&additionalAdultRate,
		&additionalChildRate,
		&rate.OccupancyPricing.IncludedAdults,
		&rate.OccupancyPricing.IncludedChildren,
		&status,
		&rate.CreatedAt,
		&rate.UpdatedAt,
		&rate.DeactivatedAt,
		&rate.DeletedAt,
	)
	if err != nil {
		return nil, err
	}

	parsedID, err := identifiers.Parse(id)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored room type rate identifier: %w",
			err,
		)
	}

	parsedPropertyID, err :=
		identifiers.Parse(propertyID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored rate property identifier: %w",
			err,
		)
	}

	parsedRoomTypeID, err :=
		identifiers.Parse(roomTypeID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored rate room type identifier: %w",
			err,
		)
	}

	parsedRatePlanID, err :=
		identifiers.Parse(ratePlanID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored rate plan identifier: %w",
			err,
		)
	}

	parsedNightlyRate, err :=
		ParseMoney(nightlyRate)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored nightly rate: %w",
			err,
		)
	}

	parsedAdultRate, err :=
		ParseMoney(additionalAdultRate)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored additional adult rate: %w",
			err,
		)
	}

	parsedChildRate, err :=
		ParseMoney(additionalChildRate)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored additional child rate: %w",
			err,
		)
	}

	parsedStatus := ParseStatus(status)
	if !parsedStatus.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored room type rate status %q",
			status,
		)
	}

	rate.ID = parsedID
	rate.PropertyID = parsedPropertyID
	rate.RoomTypeID = parsedRoomTypeID
	rate.RatePlanID = parsedRatePlanID

	rate.Period = NormalizeRatePeriod(
		rate.Period,
	)

	rate.NightlyRate = parsedNightlyRate

	rate.OccupancyPricing.
		AdditionalAdultRate = parsedAdultRate

	rate.OccupancyPricing.
		AdditionalChildRate = parsedChildRate

	rate.Status = parsedStatus

	return &rate, nil
}

// -------------------------------------------------------------------------
// Error Translation
// -------------------------------------------------------------------------

func translateRatePlanWriteError(
	err error,
	propertyID identifiers.ID,
	name string,
	code string,
	operation string,
) error {
	switch pricingConstraintName(err) {
	case constraintRatePlanNameUnique:
		return ErrRatePlanNameAlreadyExists(
			propertyID,
			strings.TrimSpace(name),
		)

	case constraintRatePlanCodeUnique:
		return ErrRatePlanCodeAlreadyExists(
			propertyID,
			NormalizeRatePlanCode(code),
		)

	default:
		return ErrRatePlanPersistence(
			operation,
			err,
		)
	}
}

func translateRoomTypeRateWriteError(
	err error,
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	ratePlanID identifiers.ID,
	period RatePeriod,
	operation string,
) error {
	switch pricingConstraintName(err) {
	case constraintRateBusinessIntervalUnique:
		return ErrRateIntervalAlreadyExists(
			roomTypeID,
			ratePlanID,
			period,
		)

	case constraintRateRoomTypeProperty:
		return ErrRateRoomTypePropertyMismatch()

	case constraintRatePlanProperty:
		return ErrRatePlanAssignmentPropertyMismatch()

	default:
		return ErrRoomTypeRatePersistence(
			operation,
			err,
		)
	}
}

func pricingConstraintName(
	err error,
) string {
	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		return ""
	}

	if pgErr.Code !=
		pricingSQLStateUniqueViolation &&
		pgErr.Code !=
			pricingSQLStateForeignKeyViolation {
		return ""
	}

	return pgErr.ConstraintName
}

// -------------------------------------------------------------------------
// Common Helpers
// -------------------------------------------------------------------------

func normalizePricingOptionalString(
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

func escapePricingLike(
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
