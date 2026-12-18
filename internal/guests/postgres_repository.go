package guests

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
	guestSQLStateUniqueViolation     = "23505"
	guestSQLStateForeignKeyViolation = "23503"

	constraintGuestPropertyEmailUnique = "guests_property_email_uidx"

	constraintReservationGuestProperty = "reservations_guest_property_fk"

	operationGuestFindByID = "guests.find_by_id"

	operationGuestFindByEmail = "guests.find_by_email"

	operationGuestEmailExists = "guests.email_exists"

	operationGuestFindByContact = "guests.find_by_contact"
)

const guestColumns = `
	id,
	property_id,
	first_name,
	last_name,
	email,
	phone,
	preferred_language,
	notes,
	created_at,
	updated_at,
	deactivated_at,
	deleted_at
`

// PostgresRepository implements Repository using PostgreSQL and pgx.
type PostgresRepository struct{}

// NewPostgresRepository creates a PostgreSQL-backed guest repository.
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
	guest *Guest,
) error {
	if guest == nil {
		return ErrCreatePersistence(
			errors.New(
				"guest must not be nil",
			),
		)
	}

	const query = `
		INSERT INTO guests (
			id,
			property_id,
			first_name,
			last_name,
			email,
			phone,
			preferred_language,
			notes,
			created_at,
			updated_at,
			deactivated_at,
			deleted_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, $11, $12
		)
	`

	_, err := db.Exec(
		ctx,
		query,
		guest.ID.String(),
		guest.PropertyID.String(),
		NormalizeName(
			guest.FirstName,
		),
		NormalizeName(
			guest.LastName,
		),
		guestOptionalEmail(
			guest.Email,
		),
		guestOptionalPhone(
			guest.Phone,
		),
		guestOptionalLanguage(
			guest.PreferredLanguage,
		),
		guestOptionalString(
			guest.Notes,
		),
		guest.CreatedAt,
		guest.UpdatedAt,
		guest.DeactivatedAt,
		guest.DeletedAt,
	)
	if err != nil {
		return translateGuestWriteError(
			err,
			guest.PropertyID,
			guest.Email,
			operationGuestCreate,
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Retrieval
// -------------------------------------------------------------------------

func (r *PostgresRepository) GetByID(
	ctx context.Context,
	db database.Querier,
	guestID identifiers.ID,
) (*Guest, error) {
	query := `
		SELECT
			` + guestColumns + `
		FROM guests
		WHERE id = $1
	`

	guest, err := scanGuest(
		db.QueryRow(
			ctx,
			query,
			guestID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound(guestID)
		}

		return nil, ErrPersistence(
			operationGuestFindByID,
			err,
		)
	}

	return guest, nil
}

func (r *PostgresRepository) GetByPropertyAndID(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	guestID identifiers.ID,
) (*Guest, error) {
	query := `
		SELECT
			` + guestColumns + `
		FROM guests
		WHERE property_id = $1
		  AND id = $2
	`

	guest, err := scanGuest(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			guestID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPropertyMismatch()
		}

		return nil, ErrGetPersistence(err)
	}

	return guest, nil
}

func (r *PostgresRepository) GetByEmail(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	email string,
) (*Guest, error) {
	email = NormalizeEmail(email)

	query := `
		SELECT
			` + guestColumns + `
		FROM guests
		WHERE property_id = $1
		  AND lower(email) = $2
		  AND deleted_at IS NULL
	`

	guest, err := scanGuest(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			email,
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound("")
		}

		return nil, ErrPersistence(
			operationGuestFindByEmail,
			err,
		)
	}

	return guest, nil
}

// -------------------------------------------------------------------------
// Contact Identity
// -------------------------------------------------------------------------

func (r *PostgresRepository) ExistsEmail(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	email string,
	excludeID *identifiers.ID,
) (bool, error) {
	email = NormalizeEmail(email)

	if email == "" {
		return false, nil
	}

	const withoutExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM guests
			WHERE property_id = $1
			  AND lower(email) = $2
			  AND deleted_at IS NULL
		)
	`

	const withExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM guests
			WHERE property_id = $1
			  AND lower(email) = $2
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
			email,
		).Scan(&exists)
	} else {
		err = db.QueryRow(
			ctx,
			withExclusion,
			propertyID.String(),
			email,
			excludeID.String(),
		).Scan(&exists)
	}

	if err != nil {
		return false, ErrPersistence(
			operationGuestEmailExists,
			err,
		)
	}

	return exists, nil
}

func (r *PostgresRepository) FindByContact(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	identity ContactIdentity,
) ([]Guest, error) {
	email := NormalizeOptionalEmail(
		identity.Email,
	)

	phone := NormalizeOptionalPhone(
		identity.Phone,
	)

	if email == nil && phone == nil {
		return []Guest{}, nil
	}

	conditions := make(
		[]string,
		0,
		2,
	)

	arguments := []any{
		propertyID.String(),
	}

	if email != nil {
		arguments = append(
			arguments,
			*email,
		)

		conditions = append(
			conditions,
			fmt.Sprintf(
				"lower(email) = $%d",
				len(arguments),
			),
		)
	}

	if phone != nil {
		arguments = append(
			arguments,
			*phone,
		)

		conditions = append(
			conditions,
			fmt.Sprintf(
				"phone = $%d",
				len(arguments),
			),
		)
	}

	query := `
		SELECT
			` + guestColumns + `
		FROM guests
		WHERE property_id = $1
		  AND deleted_at IS NULL
		  AND (
			` + strings.Join(
		conditions,
		" OR ",
	) + `
		  )
		ORDER BY
			deactivated_at NULLS FIRST,
			updated_at DESC,
			id ASC
	`

	rows, err := db.Query(
		ctx,
		query,
		arguments...,
	)
	if err != nil {
		return nil, ErrPersistence(
			operationGuestFindByContact,
			err,
		)
	}
	defer rows.Close()

	guests := make([]Guest, 0, 2)

	for rows.Next() {
		guest, scanErr := scanGuest(rows)
		if scanErr != nil {
			return nil, ErrPersistence(
				operationGuestFindByContact,
				scanErr,
			)
		}

		guests = append(
			guests,
			*guest,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, ErrPersistence(
			operationGuestFindByContact,
			err,
		)
	}

	return guests, nil
}

// -------------------------------------------------------------------------
// Listing
// -------------------------------------------------------------------------

func (r *PostgresRepository) List(
	ctx context.Context,
	db database.Querier,
	filter ListFilter,
	page pagination.Params,
) ([]Guest, int64, error) {
	where, arguments := buildGuestWhere(
		filter,
	)

	countQuery := `
		SELECT COUNT(*)
		FROM guests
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
		return []Guest{}, 0, nil
	}

	limitPosition := len(arguments) + 1
	offsetPosition := len(arguments) + 2

	query := fmt.Sprintf(
		`
			SELECT
				%s
			FROM guests
			%s
			ORDER BY
				lower(last_name) ASC,
				lower(first_name) ASC,
				id ASC
			LIMIT $%d
			OFFSET $%d
		`,
		guestColumns,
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

	guests := make(
		[]Guest,
		0,
		page.Limit(),
	)

	for rows.Next() {
		guest, scanErr := scanGuest(rows)
		if scanErr != nil {
			return nil, 0,
				ErrListPersistence(scanErr)
		}

		guests = append(
			guests,
			*guest,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, ErrListPersistence(err)
	}

	return guests, total, nil
}

// -------------------------------------------------------------------------
// Update
// -------------------------------------------------------------------------

func (r *PostgresRepository) Update(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	guestID identifiers.ID,
	input UpdateGuest,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE guests
		SET
			first_name = $3,
			last_name = $4,
			email = $5,
			phone = $6,
			preferred_language = $7,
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
		guestID.String(),
		NormalizeName(
			input.FirstName,
		),
		NormalizeName(
			input.LastName,
		),
		guestOptionalEmail(
			input.Email,
		),
		guestOptionalPhone(
			input.Phone,
		),
		guestOptionalLanguage(
			input.PreferredLanguage,
		),
		guestOptionalString(
			input.Notes,
		),
		updatedAt,
	)
	if err != nil {
		return translateGuestWriteError(
			err,
			propertyID,
			input.Email,
			operationGuestUpdate,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrPropertyMismatch()
	}

	return nil
}

// -------------------------------------------------------------------------
// Lifecycle
// -------------------------------------------------------------------------

func (r *PostgresRepository) Deactivate(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	guestID identifiers.ID,
	deactivatedAt time.Time,
) error {
	const query = `
		UPDATE guests
		SET
			deactivated_at = $3,
			updated_at = $3
		WHERE property_id = $1
		  AND id = $2
		  AND deactivated_at IS NULL
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		guestID.String(),
		deactivatedAt,
	)
	if err != nil {
		return ErrDeactivatePersistence(err)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	guest, err := r.GetByPropertyAndID(
		ctx,
		db,
		propertyID,
		guestID,
	)
	if err != nil {
		return err
	}

	if guest.IsDeleted() {
		return ErrDeleted(guestID)
	}

	return ErrAlreadyDeactivated(guestID)
}

func (r *PostgresRepository) Reactivate(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	guestID identifiers.ID,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE guests
		SET
			deactivated_at = NULL,
			updated_at = $3
		WHERE property_id = $1
		  AND id = $2
		  AND deactivated_at IS NOT NULL
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		guestID.String(),
		updatedAt,
	)
	if err != nil {
		return ErrReactivatePersistence(err)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	guest, err := r.GetByPropertyAndID(
		ctx,
		db,
		propertyID,
		guestID,
	)
	if err != nil {
		return err
	}

	if guest.IsDeleted() {
		return ErrDeleted(guestID)
	}

	return ErrNotDeactivated(guestID)
}

func (r *PostgresRepository) SoftDelete(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	guestID identifiers.ID,
	deletedAt time.Time,
) error {
	const query = `
		UPDATE guests
		SET
			deleted_at = $3,
			updated_at = $3
		WHERE property_id = $1
		  AND id = $2
		  AND deactivated_at IS NOT NULL
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		guestID.String(),
		deletedAt,
	)
	if err != nil {
		if guestConstraintName(err) ==
			constraintReservationGuestProperty {
			return ErrGuestInUse(guestID)
		}

		return ErrDeletePersistence(err)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	guest, err := r.GetByPropertyAndID(
		ctx,
		db,
		propertyID,
		guestID,
	)
	if err != nil {
		return err
	}

	if guest.IsDeleted() {
		return ErrDeleted(guestID)
	}

	return ErrMustDeactivateBeforeDelete(guestID)
}

// -------------------------------------------------------------------------
// Reservation Relationships
// -------------------------------------------------------------------------

func (r *PostgresRepository) HasReservations(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	guestID identifiers.ID,
) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1
			FROM reservations
			WHERE property_id = $1
			  AND guest_id = $2
		)
	`

	var exists bool

	if err := db.QueryRow(
		ctx,
		query,
		propertyID.String(),
		guestID.String(),
	).Scan(&exists); err != nil {
		return false,
			ErrReservationRelationshipFailure(
				guestID,
				err,
			)
	}

	return exists, nil
}

// -------------------------------------------------------------------------
// Query Builder
// -------------------------------------------------------------------------

func buildGuestWhere(
	filter ListFilter,
) (string, []any) {
	conditions := make(
		[]string,
		0,
		10,
	)

	arguments := make(
		[]any,
		0,
		6,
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

	if !filter.IncludeDeactivated {
		conditions = append(
			conditions,
			"deactivated_at IS NULL",
		)
	}

	if filter.Email != nil {
		email := NormalizeEmail(
			*filter.Email,
		)

		if email != "" {
			conditions = append(
				conditions,
				"lower(email) = "+
					addArgument(email),
			)
		}
	}

	if filter.Phone != nil {
		phone := NormalizePhone(
			*filter.Phone,
		)

		if phone != "" {
			conditions = append(
				conditions,
				"phone = "+
					addArgument(phone),
			)
		}
	}

	if filter.PreferredLanguage != nil {
		language := NormalizeLanguage(
			*filter.PreferredLanguage,
		)

		if language != "" {
			conditions = append(
				conditions,
				"preferred_language = "+
					addArgument(language),
			)
		}
	}

	search := strings.TrimSpace(
		filter.Search,
	)

	if search != "" {
		placeholder := addArgument(
			"%" +
				escapeGuestLike(search) +
				"%",
		)

		conditions = append(
			conditions,
			`(
				first_name ILIKE `+
				placeholder+` ESCAPE '\'
				OR last_name ILIKE `+
				placeholder+` ESCAPE '\'
				OR email ILIKE `+
				placeholder+` ESCAPE '\'
				OR phone ILIKE `+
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
// Scanner
// -------------------------------------------------------------------------

func scanGuest(
	row pgx.Row,
) (*Guest, error) {
	var guest Guest

	var id string
	var propertyID string

	if err := row.Scan(
		&id,
		&propertyID,
		&guest.FirstName,
		&guest.LastName,
		&guest.Email,
		&guest.Phone,
		&guest.PreferredLanguage,
		&guest.Notes,
		&guest.CreatedAt,
		&guest.UpdatedAt,
		&guest.DeactivatedAt,
		&guest.DeletedAt,
	); err != nil {
		return nil, err
	}

	parsedID, err := identifiers.Parse(id)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored guest identifier: %w",
			err,
		)
	}

	parsedPropertyID, err :=
		identifiers.Parse(propertyID)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored guest property identifier: %w",
			err,
		)
	}

	guest.ID = parsedID
	guest.PropertyID = parsedPropertyID

	guest.FirstName = NormalizeName(
		guest.FirstName,
	)

	guest.LastName = NormalizeName(
		guest.LastName,
	)

	guest.Email = NormalizeOptionalEmail(
		guest.Email,
	)

	guest.Phone = NormalizeOptionalPhone(
		guest.Phone,
	)

	guest.PreferredLanguage =
		NormalizeOptionalLanguage(
			guest.PreferredLanguage,
		)

	guest.Notes = NormalizeOptionalString(
		guest.Notes,
	)

	return &guest, nil
}

// -------------------------------------------------------------------------
// Error Translation
// -------------------------------------------------------------------------

func translateGuestWriteError(
	err error,
	propertyID identifiers.ID,
	email *string,
	operation string,
) error {
	switch guestConstraintName(err) {
	case constraintGuestPropertyEmailUnique:
		normalized := ""

		if email != nil {
			normalized = NormalizeEmail(
				*email,
			)
		}

		if operation == operationGuestUpdate {
			return ErrEmailConflictDuringUpdate(
				propertyID,
				normalized,
			)
		}

		return ErrEmailAlreadyExists(
			propertyID,
			normalized,
		)

	default:
		return ErrPersistence(
			operation,
			err,
		)
	}
}

func guestConstraintName(
	err error,
) string {
	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		return ""
	}

	if pgErr.Code !=
		guestSQLStateUniqueViolation &&
		pgErr.Code !=
			guestSQLStateForeignKeyViolation {
		return ""
	}

	return pgErr.ConstraintName
}

// -------------------------------------------------------------------------
// Common Helpers
// -------------------------------------------------------------------------

func guestOptionalString(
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

func guestOptionalEmail(
	value *string,
) any {
	normalized := NormalizeOptionalEmail(
		value,
	)

	if normalized == nil {
		return nil
	}

	return *normalized
}

func guestOptionalPhone(
	value *string,
) any {
	normalized := NormalizeOptionalPhone(
		value,
	)

	if normalized == nil {
		return nil
	}

	return *normalized
}

func guestOptionalLanguage(
	value *string,
) any {
	normalized :=
		NormalizeOptionalLanguage(value)

	if normalized == nil {
		return nil
	}

	return *normalized
}

func escapeGuestLike(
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
