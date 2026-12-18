package properties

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
	sqlStateUniqueViolation = "23505"

	constraintPropertySlugUnique = "properties_slug_uidx"

	constraintPropertyNameUnique = "properties_active_name_uidx"

	constraintAmenityCodeUnique = "property_amenities_property_code_uidx"

	constraintAmenityNameUnique = "property_amenities_property_name_uidx"

	constraintImageObjectKeyUnique = "property_images_object_key_uidx"

	constraintImageCoverUnique = "property_images_one_cover_uidx"

	operationPropertyFindByID   = "properties.find_by_id"
	operationPropertyFindBySlug = "properties.find_by_slug"
	operationPropertySlugExists = "properties.slug_exists"
	operationPropertyNameExists = "properties.name_exists"
	operationPropertyList       = "properties.list"
	operationPropertyStatus     = "properties.update_status"
	operationPropertyVisibility = "properties.update_visibility"
	operationPropertyReactivate = "properties.reactivate"

	operationAmenityList = "properties.amenity.list"

	operationImageList = "properties.image.list"
)

// propertyColumns must remain in the order expected by scanProperty.
const propertyColumns = `
	id,
	name,
	slug,
	description,
	status,
	email::text,
	phone,
	website_url,
	address_line1,
	address_line2,
	city,
	region,
	postal_code,
	country_code,
	timezone,
	currency,
	check_in_time,
	check_out_time,
	check_in_policy,
	check_out_policy,
	cancellation_policy,
	minimum_guest_age,
	public_visible,
	created_at,
	updated_at,
	deactivated_at,
	deleted_at
`

// amenityColumns must remain in the order expected by scanAmenity.
const amenityColumns = `
	id,
	property_id,
	name,
	description,
	code,
	public_visible,
	created_at,
	updated_at
`

// imageColumns must remain in the order expected by scanImage.
const imageColumns = `
	id,
	property_id,
	object_key,
	alt_text,
	sort_order,
	is_cover,
	public_visible,
	created_at,
	updated_at
`

// PostgresRepository implements Repository using PostgreSQL and pgx.
type PostgresRepository struct{}

// NewPostgresRepository creates a PostgreSQL-backed property repository.
func NewPostgresRepository() *PostgresRepository {
	return &PostgresRepository{}
}

var _ Repository = (*PostgresRepository)(nil)

// CreateProperty persists a property.
func (r *PostgresRepository) CreateProperty(
	ctx context.Context,
	db database.Querier,
	property *Property,
) error {
	if property == nil {
		return ErrPersistence(
			operationPropertyCreate,
			errors.New("property must not be nil"),
		)
	}

	const query = `
		INSERT INTO properties (
			id,
			name,
			slug,
			description,
			status,
			email,
			phone,
			website_url,
			address_line1,
			address_line2,
			city,
			region,
			postal_code,
			country_code,
			timezone,
			currency,
			check_in_time,
			check_out_time,
			check_in_policy,
			check_out_policy,
			cancellation_policy,
			minimum_guest_age,
			public_visible,
			created_at,
			updated_at,
			deactivated_at,
			deleted_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $12, $13, $14,
			$15, $16, $17, $18, $19, $20, $21,
			$22, $23, $24, $25, $26, $27
		)
	`

	_, err := db.Exec(
		ctx,
		query,
		property.ID.String(),
		strings.TrimSpace(property.Name),
		NormalizeSlug(property.Slug),
		normalizeOptionalString(property.Description),
		property.Status.String(),
		normalizeOptionalLowerString(property.Contact.Email),
		normalizeOptionalString(property.Contact.Phone),
		normalizeOptionalString(property.Contact.WebsiteURL),
		normalizeOptionalString(property.Address.Line1),
		normalizeOptionalString(property.Address.Line2),
		normalizeOptionalString(property.Address.City),
		normalizeOptionalString(property.Address.Region),
		normalizeOptionalString(property.Address.PostalCode),
		normalizeOptionalUpperString(property.Address.CountryCode),
		strings.TrimSpace(property.Timezone),
		NormalizeCurrency(property.Currency),
		property.CheckInTime,
		property.CheckOutTime,
		normalizeOptionalString(property.Policies.CheckIn),
		normalizeOptionalString(property.Policies.CheckOut),
		normalizeOptionalString(property.Policies.Cancellation),
		property.MinimumGuestAge,
		property.PublicVisible,
		property.CreatedAt,
		property.UpdatedAt,
		property.DeactivatedAt,
		property.DeletedAt,
	)
	if err != nil {
		return translatePropertyWriteError(
			err,
			property.Name,
			property.Slug,
			operationPropertyCreate,
		)
	}

	return nil
}

// GetPropertyByID retrieves a property, including historical soft-deleted
// records.
func (r *PostgresRepository) GetPropertyByID(
	ctx context.Context,
	db database.Querier,
	id identifiers.ID,
) (*Property, error) {
	query := `
		SELECT
			` + propertyColumns + `
		FROM properties
		WHERE id = $1
	`

	property, err := scanProperty(
		db.QueryRow(
			ctx,
			query,
			id.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound(id)
		}

		return nil, ErrPersistence(
			operationPropertyFindByID,
			err,
		)
	}

	return property, nil
}

// GetPropertyBySlug retrieves a non-deleted property by public slug.
func (r *PostgresRepository) GetPropertyBySlug(
	ctx context.Context,
	db database.Querier,
	slug string,
) (*Property, error) {
	query := `
		SELECT
			` + propertyColumns + `
		FROM properties
		WHERE slug = $1
		  AND deleted_at IS NULL
	`

	property, err := scanProperty(
		db.QueryRow(
			ctx,
			query,
			NormalizeSlug(slug),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrorsPropertySlugNotFound()
		}

		return nil, ErrPersistence(
			operationPropertyFindBySlug,
			err,
		)
	}

	return property, nil
}

// ExistsPropertyBySlug reports whether another non-deleted property owns slug.
func (r *PostgresRepository) ExistsPropertyBySlug(
	ctx context.Context,
	db database.Querier,
	slug string,
	excludeID *identifiers.ID,
) (bool, error) {
	const withoutExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM properties
			WHERE slug = $1
			  AND deleted_at IS NULL
		)
	`

	const withExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM properties
			WHERE slug = $1
			  AND id <> $2
			  AND deleted_at IS NULL
		)
	`

	var exists bool
	var err error

	if excludeID == nil {
		err = db.QueryRow(
			ctx,
			withoutExclusion,
			NormalizeSlug(slug),
		).Scan(&exists)
	} else {
		err = db.QueryRow(
			ctx,
			withExclusion,
			NormalizeSlug(slug),
			excludeID.String(),
		).Scan(&exists)
	}

	if err != nil {
		return false, ErrPersistence(
			operationPropertySlugExists,
			err,
		)
	}

	return exists, nil
}

// ExistsPropertyByName reports whether another non-deleted property uses name.
func (r *PostgresRepository) ExistsPropertyByName(
	ctx context.Context,
	db database.Querier,
	name string,
	excludeID *identifiers.ID,
) (bool, error) {
	const withoutExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM properties
			WHERE lower(name) = lower($1)
			  AND deleted_at IS NULL
		)
	`

	const withExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM properties
			WHERE lower(name) = lower($1)
			  AND id <> $2
			  AND deleted_at IS NULL
		)
	`

	var exists bool
	var err error

	name = strings.TrimSpace(name)

	if excludeID == nil {
		err = db.QueryRow(
			ctx,
			withoutExclusion,
			name,
		).Scan(&exists)
	} else {
		err = db.QueryRow(
			ctx,
			withExclusion,
			name,
			excludeID.String(),
		).Scan(&exists)
	}

	if err != nil {
		return false, ErrPersistence(
			operationPropertyNameExists,
			err,
		)
	}

	return exists, nil
}

// ListProperties retrieves properties with deterministic pagination.
func (r *PostgresRepository) ListProperties(
	ctx context.Context,
	db database.Querier,
	filter ListFilter,
	page pagination.Params,
) ([]Property, int64, error) {
	where, arguments := buildPropertyListWhere(filter)

	countQuery := `
		SELECT COUNT(*)
		FROM properties
	` + where

	var total int64

	if err := db.QueryRow(
		ctx,
		countQuery,
		arguments...,
	).Scan(&total); err != nil {
		return nil, 0, ErrPersistence(
			operationPropertyList,
			err,
		)
	}

	if total == 0 {
		return []Property{}, 0, nil
	}

	limitPosition := len(arguments) + 1
	offsetPosition := len(arguments) + 2

	query := fmt.Sprintf(
		`
			SELECT
				%s
			FROM properties
			%s
			ORDER BY created_at DESC, id DESC
			LIMIT $%d
			OFFSET $%d
		`,
		propertyColumns,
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
		return nil, 0, ErrPersistence(
			operationPropertyList,
			err,
		)
	}
	defer rows.Close()

	properties := make(
		[]Property,
		0,
		page.Limit(),
	)

	for rows.Next() {
		property, scanErr := scanProperty(rows)
		if scanErr != nil {
			return nil, 0, ErrPersistence(
				operationPropertyList,
				scanErr,
			)
		}

		properties = append(
			properties,
			*property,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, ErrPersistence(
			operationPropertyList,
			err,
		)
	}

	return properties, total, nil
}

// UpdateProperty updates mutable configuration.
func (r *PostgresRepository) UpdateProperty(
	ctx context.Context,
	db database.Querier,
	id identifiers.ID,
	input UpdateProperty,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE properties
		SET
			name = $2,
			slug = $3,
			description = $4,
			email = $5,
			phone = $6,
			website_url = $7,
			address_line1 = $8,
			address_line2 = $9,
			city = $10,
			region = $11,
			postal_code = $12,
			country_code = $13,
			timezone = $14,
			currency = $15,
			check_in_time = $16,
			check_out_time = $17,
			check_in_policy = $18,
			check_out_policy = $19,
			cancellation_policy = $20,
			minimum_guest_age = $21,
			updated_at = $22
		WHERE id = $1
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		id.String(),
		strings.TrimSpace(input.Name),
		NormalizeSlug(input.Slug),
		normalizeOptionalString(input.Description),
		normalizeOptionalLowerString(input.Contact.Email),
		normalizeOptionalString(input.Contact.Phone),
		normalizeOptionalString(input.Contact.WebsiteURL),
		normalizeOptionalString(input.Address.Line1),
		normalizeOptionalString(input.Address.Line2),
		normalizeOptionalString(input.Address.City),
		normalizeOptionalString(input.Address.Region),
		normalizeOptionalString(input.Address.PostalCode),
		normalizeOptionalUpperString(input.Address.CountryCode),
		strings.TrimSpace(input.Timezone),
		NormalizeCurrency(input.Currency),
		input.CheckInTime,
		input.CheckOutTime,
		normalizeOptionalString(input.Policies.CheckIn),
		normalizeOptionalString(input.Policies.CheckOut),
		normalizeOptionalString(input.Policies.Cancellation),
		input.MinimumGuestAge,
		updatedAt,
	)
	if err != nil {
		return translatePropertyWriteError(
			err,
			input.Name,
			input.Slug,
			operationPropertyUpdate,
		)
	}

	return requirePropertyAffected(
		result,
		id,
	)
}

// UpdatePropertyStatus changes the lifecycle status.
func (r *PostgresRepository) UpdatePropertyStatus(
	ctx context.Context,
	db database.Querier,
	id identifiers.ID,
	status Status,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE properties
		SET
			status = $2,
			updated_at = $3
		WHERE id = $1
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		id.String(),
		status.String(),
		updatedAt,
	)
	if err != nil {
		return ErrPersistence(
			operationPropertyStatus,
			err,
		)
	}

	return requirePropertyAffected(result, id)
}

// SetPropertyPublicVisibility changes guest-facing visibility.
func (r *PostgresRepository) SetPropertyPublicVisibility(
	ctx context.Context,
	db database.Querier,
	id identifiers.ID,
	visible bool,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE properties
		SET
			public_visible = $2,
			updated_at = $3
		WHERE id = $1
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		id.String(),
		visible,
		updatedAt,
	)
	if err != nil {
		return ErrPersistence(
			operationPropertyVisibility,
			err,
		)
	}

	return requirePropertyAffected(result, id)
}

// DeactivateProperty disables and unpublishes a property.
func (r *PostgresRepository) DeactivateProperty(
	ctx context.Context,
	db database.Querier,
	id identifiers.ID,
	deactivatedAt time.Time,
) error {
	const query = `
		UPDATE properties
		SET
			status = 'INACTIVE',
			public_visible = false,
			deactivated_at = $2,
			updated_at = $2
		WHERE id = $1
		  AND deleted_at IS NULL
		  AND deactivated_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		id.String(),
		deactivatedAt,
	)
	if err != nil {
		return ErrPersistence(
			operationPropertyDeactivate,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	property, err := r.GetPropertyByID(ctx, db, id)
	if err != nil {
		return err
	}

	if property.IsDeleted() {
		return ErrDeleted(id)
	}

	if property.IsDeactivated() {
		return ErrAlreadyDeactivated(id)
	}

	return ErrInvalidTransition(
		property.Status,
		StatusInactive,
	)
}

// ReactivateProperty clears deactivation and applies status.
func (r *PostgresRepository) ReactivateProperty(
	ctx context.Context,
	db database.Querier,
	id identifiers.ID,
	status Status,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE properties
		SET
			status = $2,
			deactivated_at = NULL,
			updated_at = $3
		WHERE id = $1
		  AND deleted_at IS NULL
		  AND deactivated_at IS NOT NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		id.String(),
		status.String(),
		updatedAt,
	)
	if err != nil {
		return ErrPersistence(
			operationPropertyReactivate,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	property, err := r.GetPropertyByID(ctx, db, id)
	if err != nil {
		return err
	}

	if property.IsDeleted() {
		return ErrDeleted(id)
	}

	return ErrNotDeactivated(id)
}

// SoftDeleteProperty preserves historical identity and removes publication.
func (r *PostgresRepository) SoftDeleteProperty(
	ctx context.Context,
	db database.Querier,
	id identifiers.ID,
	deletedAt time.Time,
) error {
	const query = `
		UPDATE properties
		SET
			status = 'INACTIVE',
			public_visible = false,
			deactivated_at = COALESCE(
				deactivated_at,
				$2
			),
			deleted_at = $2,
			updated_at = $2
		WHERE id = $1
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		id.String(),
		deletedAt,
	)
	if err != nil {
		return ErrPersistence(
			operationPropertyDelete,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	property, err := r.GetPropertyByID(ctx, db, id)
	if err != nil {
		return err
	}

	if property.IsDeleted() {
		return ErrDeleted(id)
	}

	return ErrCannotDelete(id)
}

// CreateAmenity persists a property amenity.
func (r *PostgresRepository) CreateAmenity(
	ctx context.Context,
	db database.Querier,
	amenity *Amenity,
) error {
	if amenity == nil {
		return ErrAmenityPersistence(
			operationAmenityCreate,
			errors.New("amenity must not be nil"),
		)
	}

	const query = `
		INSERT INTO property_amenities (
			id,
			property_id,
			name,
			description,
			code,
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
		normalizeOptionalString(amenity.Description),
		NormalizeAmenityCode(amenity.Code),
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

// GetAmenityByID retrieves an amenity.
func (r *PostgresRepository) GetAmenityByID(
	ctx context.Context,
	db database.Querier,
	id identifiers.ID,
) (*Amenity, error) {
	query := `
		SELECT
			` + amenityColumns + `
		FROM property_amenities
		WHERE id = $1
	`

	amenity, err := scanAmenity(
		db.QueryRow(
			ctx,
			query,
			id.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAmenityNotFound(id)
		}

		return nil, ErrAmenityPersistence(
			operationAmenityGet,
			err,
		)
	}

	return amenity, nil
}

// GetAmenityByPropertyAndID performs a property-scoped lookup.
func (r *PostgresRepository) GetAmenityByPropertyAndID(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	amenityID identifiers.ID,
) (*Amenity, error) {
	query := `
		SELECT
			` + amenityColumns + `
		FROM property_amenities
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

// ListAmenities returns property amenities ordered by name.
func (r *PostgresRepository) ListAmenities(
	ctx context.Context,
	db database.Querier,
	filter AmenityListFilter,
) ([]Amenity, error) {
	query := `
		SELECT
			` + amenityColumns + `
		FROM property_amenities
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

// UpdateAmenity updates a property-scoped amenity.
func (r *PostgresRepository) UpdateAmenity(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	amenityID identifiers.ID,
	input UpdateAmenity,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE property_amenities
		SET
			name = $3,
			description = $4,
			code = $5,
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
		normalizeOptionalString(input.Description),
		NormalizeAmenityCode(input.Code),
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

// DeleteAmenity removes a property-scoped amenity.
func (r *PostgresRepository) DeleteAmenity(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	amenityID identifiers.ID,
) error {
	const query = `
		DELETE FROM property_amenities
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

// CreateImage registers image metadata.
func (r *PostgresRepository) CreateImage(
	ctx context.Context,
	db database.Querier,
	image *Image,
) error {
	if image == nil {
		return ErrImagePersistence(
			operationImageCreate,
			errors.New("image must not be nil"),
		)
	}

	const query = `
		INSERT INTO property_images (
			id,
			property_id,
			object_key,
			alt_text,
			sort_order,
			is_cover,
			public_visible,
			created_at,
			updated_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9
		)
	`

	_, err := db.Exec(
		ctx,
		query,
		image.ID.String(),
		image.PropertyID.String(),
		strings.TrimSpace(image.ObjectKey),
		normalizeOptionalString(image.AltText),
		image.SortOrder,
		image.IsCover,
		image.PublicVisible,
		image.CreatedAt,
		image.UpdatedAt,
	)
	if err != nil {
		return translateImageWriteError(
			err,
			image.PropertyID,
			operationImageCreate,
		)
	}

	return nil
}

// GetImageByID retrieves image metadata.
func (r *PostgresRepository) GetImageByID(
	ctx context.Context,
	db database.Querier,
	id identifiers.ID,
) (*Image, error) {
	query := `
		SELECT
			` + imageColumns + `
		FROM property_images
		WHERE id = $1
	`

	image, err := scanImage(
		db.QueryRow(
			ctx,
			query,
			id.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrImageNotFound(id)
		}

		return nil, ErrImagePersistence(
			operationImageGet,
			err,
		)
	}

	return image, nil
}

// GetImageByPropertyAndID performs property-scoped image lookup.
func (r *PostgresRepository) GetImageByPropertyAndID(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	imageID identifiers.ID,
) (*Image, error) {
	query := `
		SELECT
			` + imageColumns + `
		FROM property_images
		WHERE property_id = $1
		  AND id = $2
	`

	image, err := scanImage(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			imageID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrImagePropertyMismatch()
		}

		return nil, ErrImagePersistence(
			operationImageGet,
			err,
		)
	}

	return image, nil
}

// ListImages returns ordered property images.
func (r *PostgresRepository) ListImages(
	ctx context.Context,
	db database.Querier,
	filter ImageListFilter,
) ([]Image, error) {
	query := `
		SELECT
			` + imageColumns + `
		FROM property_images
		WHERE property_id = $1
	`

	if filter.PublicOnly {
		query += `
		  AND public_visible = true
		`
	}

	query += `
		ORDER BY
			is_cover DESC,
			sort_order ASC,
			id ASC
	`

	rows, err := db.Query(
		ctx,
		query,
		filter.PropertyID.String(),
	)
	if err != nil {
		return nil, ErrImagePersistence(
			operationImageList,
			err,
		)
	}
	defer rows.Close()

	images := make([]Image, 0)

	for rows.Next() {
		image, scanErr := scanImage(rows)
		if scanErr != nil {
			return nil, ErrImagePersistence(
				operationImageList,
				scanErr,
			)
		}

		images = append(images, *image)
	}

	if err := rows.Err(); err != nil {
		return nil, ErrImagePersistence(
			operationImageList,
			err,
		)
	}

	return images, nil
}

// UpdateImage updates image metadata without changing object identity.
func (r *PostgresRepository) UpdateImage(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	imageID identifiers.ID,
	input UpdateImage,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE property_images
		SET
			alt_text = $3,
			sort_order = $4,
			is_cover = CASE
				WHEN $5 = false THEN false
				ELSE is_cover
			END,
			public_visible = $6,
			updated_at = $7
		WHERE property_id = $1
		  AND id = $2
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		imageID.String(),
		normalizeOptionalString(input.AltText),
		input.SortOrder,
		input.IsCover,
		input.PublicVisible,
		updatedAt,
	)
	if err != nil {
		return translateImageWriteError(
			err,
			propertyID,
			operationImageUpdate,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrImagePropertyMismatch()
	}

	// Setting cover=true is handled by SetCoverImage, which atomically clears
	// the previous cover.
	return nil
}

// SetCoverImage atomically clears the previous cover and sets the requested
// property-scoped image as cover in one SQL statement.
func (r *PostgresRepository) SetCoverImage(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	imageID identifiers.ID,
	updatedAt time.Time,
) error {
	const query = `
		WITH requested AS (
			SELECT id
			FROM property_images
			WHERE property_id = $1
			  AND id = $2
		),
		cleared AS (
			UPDATE property_images
			SET
				is_cover = false,
				updated_at = $3
			WHERE property_id = $1
			  AND is_cover = true
			  AND EXISTS (
				  SELECT 1
				  FROM requested
			  )
			RETURNING id
		)
		UPDATE property_images
		SET
			is_cover = true,
			updated_at = $3
		WHERE property_id = $1
		  AND id = $2
		  AND EXISTS (
			  SELECT 1
			  FROM requested
		  )
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		imageID.String(),
		updatedAt,
	)
	if err != nil {
		return translateImageWriteError(
			err,
			propertyID,
			operationImageSetCover,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrImagePropertyMismatch()
	}

	return nil
}

// DeleteImage removes property-scoped image metadata.
func (r *PostgresRepository) DeleteImage(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	imageID identifiers.ID,
) error {
	const query = `
		DELETE FROM property_images
		WHERE property_id = $1
		  AND id = $2
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		imageID.String(),
	)
	if err != nil {
		return ErrImagePersistence(
			operationImageDelete,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrImagePropertyMismatch()
	}

	return nil
}

func buildPropertyListWhere(
	filter ListFilter,
) (string, []any) {
	conditions := make([]string, 0, 6)
	arguments := make([]any, 0, 3)

	addArgument := func(value any) string {
		arguments = append(arguments, value)

		return fmt.Sprintf(
			"$%d",
			len(arguments),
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
		placeholder := addArgument(
			filter.Status.String(),
		)

		conditions = append(
			conditions,
			"status = "+placeholder,
		)
	}

	if slug := NormalizeSlug(filter.OrganizationSlug); slug != "" {
		placeholder := addArgument(slug)
		conditions = append(
			conditions,
			`EXISTS (
				SELECT 1
				FROM organization_properties op
				JOIN organizations o
					ON o.id = op.organization_id
				WHERE op.property_id = properties.id
					AND o.slug = `+placeholder+`
					AND o.status = 'ACTIVE'
					AND o.deactivated_at IS NULL
					AND o.deleted_at IS NULL
			)`,
		)
	}

	if slug := NormalizeSlug(filter.PropertySlug); slug != "" {
		placeholder := addArgument(slug)
		conditions = append(
			conditions,
			"slug = "+placeholder,
		)
	}

	if !filter.UserID.IsZero() {
		placeholder := addArgument(filter.UserID.String())
		conditions = append(
			conditions,
			`(
				EXISTS (
					SELECT 1
					FROM property_memberships pm
					JOIN scoped_role_permissions srp
						ON srp.role_code = pm.role
					JOIN permissions perm
						ON perm.id = srp.permission_id
					WHERE pm.property_id = properties.id
						AND pm.user_id = `+placeholder+`
						AND perm.code = 'property.read'
				)
				OR EXISTS (
					SELECT 1
					FROM organization_properties op
					JOIN organizations o
						ON o.id = op.organization_id
					JOIN organization_memberships om
						ON om.organization_id = op.organization_id
					JOIN scoped_role_permissions srp
						ON srp.role_code = om.role
					JOIN permissions perm
						ON perm.id = srp.permission_id
					WHERE op.property_id = properties.id
						AND om.user_id = `+placeholder+`
						AND perm.code = 'property.read'
						AND o.status = 'ACTIVE'
						AND o.deactivated_at IS NULL
						AND o.deleted_at IS NULL
				)
				OR EXISTS (
					SELECT 1
					FROM user_roles ur
					JOIN role_permissions rp ON rp.role_id = ur.role_id
					JOIN permissions perm ON perm.id = rp.permission_id
					WHERE ur.user_id = `+placeholder+`
						AND perm.code = 'organization.create'
				)
			)`,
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
				OR slug ILIKE `+placeholder+` ESCAPE '\'
				OR address_line1 ILIKE `+placeholder+` ESCAPE '\'
				OR address_line2 ILIKE `+placeholder+` ESCAPE '\'
				OR city ILIKE `+placeholder+` ESCAPE '\'
				OR region ILIKE `+placeholder+` ESCAPE '\'
				OR postal_code ILIKE `+placeholder+` ESCAPE '\'
				OR country_code ILIKE `+placeholder+` ESCAPE '\'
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

func scanProperty(
	row pgx.Row,
) (*Property, error) {
	var property Property
	var id string
	var status string

	err := row.Scan(
		&id,
		&property.Name,
		&property.Slug,
		&property.Description,
		&status,
		&property.Contact.Email,
		&property.Contact.Phone,
		&property.Contact.WebsiteURL,
		&property.Address.Line1,
		&property.Address.Line2,
		&property.Address.City,
		&property.Address.Region,
		&property.Address.PostalCode,
		&property.Address.CountryCode,
		&property.Timezone,
		&property.Currency,
		&property.CheckInTime,
		&property.CheckOutTime,
		&property.Policies.CheckIn,
		&property.Policies.CheckOut,
		&property.Policies.Cancellation,
		&property.MinimumGuestAge,
		&property.PublicVisible,
		&property.CreatedAt,
		&property.UpdatedAt,
		&property.DeactivatedAt,
		&property.DeletedAt,
	)
	if err != nil {
		return nil, err
	}

	parsedID, err := identifiers.Parse(id)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored property identifier: %w",
			err,
		)
	}

	propertyStatus := ParseStatus(status)
	if !propertyStatus.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored property status %q",
			status,
		)
	}

	property.ID = parsedID
	property.Status = propertyStatus

	return &property, nil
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
		&amenity.Description,
		&amenity.Code,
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
			"parse stored amenity identifier: %w",
			err,
		)
	}

	parsedPropertyID, err := identifiers.Parse(propertyID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored amenity property identifier: %w",
			err,
		)
	}

	amenity.ID = parsedID
	amenity.PropertyID = parsedPropertyID

	return &amenity, nil
}

func scanImage(
	row pgx.Row,
) (*Image, error) {
	var image Image
	var id string
	var propertyID string

	err := row.Scan(
		&id,
		&propertyID,
		&image.ObjectKey,
		&image.AltText,
		&image.SortOrder,
		&image.IsCover,
		&image.PublicVisible,
		&image.CreatedAt,
		&image.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	parsedID, err := identifiers.Parse(id)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored image identifier: %w",
			err,
		)
	}

	parsedPropertyID, err := identifiers.Parse(propertyID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored image property identifier: %w",
			err,
		)
	}

	image.ID = parsedID
	image.PropertyID = parsedPropertyID

	return &image, nil
}

func translatePropertyWriteError(
	err error,
	name string,
	slug string,
	operation string,
) error {
	switch constraintName(err) {
	case constraintPropertySlugUnique:
		return ErrSlugAlreadyExists(
			NormalizeSlug(slug),
		)

	case constraintPropertyNameUnique:
		return ErrNameAlreadyExists(
			strings.TrimSpace(name),
		)

	default:
		return ErrPersistence(operation, err)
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
	case constraintAmenityCodeUnique:
		return ErrAmenityCodeAlreadyExists(
			propertyID,
			NormalizeAmenityCode(code),
		)

	case constraintAmenityNameUnique:
		return ErrAmenityNameAlreadyExists(
			propertyID,
			strings.TrimSpace(name),
		)

	default:
		return ErrAmenityPersistence(operation, err)
	}
}

func translateImageWriteError(
	err error,
	propertyID identifiers.ID,
	operation string,
) error {
	switch constraintName(err) {
	case constraintImageObjectKeyUnique:
		return ErrImageObjectAlreadyExists()

	case constraintImageCoverUnique:
		return ErrCoverImageConflict(propertyID)

	default:
		return ErrImagePersistence(operation, err)
	}
}

func constraintName(
	err error,
) string {
	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		return ""
	}

	if pgErr.Code != sqlStateUniqueViolation {
		return ""
	}

	return pgErr.ConstraintName
}

func requirePropertyAffected(
	result pgconn.CommandTag,
	id identifiers.ID,
) error {
	if result.RowsAffected() == 0 {
		return ErrNotFound(id)
	}

	return nil
}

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

func normalizeOptionalLowerString(
	value *string,
) any {
	if value == nil {
		return nil
	}

	normalized := strings.ToLower(
		strings.TrimSpace(*value),
	)

	if normalized == "" {
		return nil
	}

	return normalized
}

func normalizeOptionalUpperString(
	value *string,
) any {
	if value == nil {
		return nil
	}

	normalized := strings.ToUpper(
		strings.TrimSpace(*value),
	)

	if normalized == "" {
		return nil
	}

	return normalized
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

func apperrorsPropertySlugNotFound() error {
	// Slug lookup does not expose a fabricated internal resource ID.
	return ErrNotFound("")
}
