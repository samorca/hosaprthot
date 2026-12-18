package users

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
	usersEmailUniqueConstraint = "users_email_uidx"

	operationUserFindByID          = "users.find_by_id"
	operationUserFindByEmail       = "users.find_by_email"
	operationUserEmailExists       = "users.email_exists"
	operationUserList              = "users.list"
	operationUserUpdateProfile     = "users.update_profile"
	operationUserUpdateStatus      = "users.update_status"
	operationUserSetPassword       = "users.set_password"
	operationUserVerifyEmail       = "users.verify_email"
	operationUserLoginSuccess      = "users.record_login_success"
	operationUserLoginFailure      = "users.record_login_failure"
	operationUserClearLoginFailure = "users.clear_login_failures"
	operationUserReactivate        = "users.reactivate"
)

// PostgreSQL SQLSTATE codes used by this repository.
const (
	sqlStateUniqueViolation = "23505"
)

// userColumns must remain in the same order expected by scanUser.
//
// Keeping this list centralized reduces the chance of individual queries
// accidentally scanning columns in different orders.
const userColumns = `
	id,
	email::text,
	password_hash,
	first_name,
	last_name,
	phone,
	status,
	email_verified_at,
	password_changed_at,
	last_login_at,
	host(last_login_ip),
	failed_login_count,
	locked_until,
	created_at,
	updated_at,
	deactivated_at,
	deleted_at
`

// PostgresRepository implements Repository using PostgreSQL and pgx.
type PostgresRepository struct{}

// NewPostgresRepository creates a PostgreSQL-backed users repository.
func NewPostgresRepository() *PostgresRepository {
	return &PostgresRepository{}
}

// Compile-time assertion that PostgresRepository satisfies Repository.
var _ Repository = (*PostgresRepository)(nil)

// Create persists a new user.
func (r *PostgresRepository) Create(
	ctx context.Context,
	db database.Querier,
	user *User,
) error {
	if user == nil {
		return ErrPersistence(
			operationUserCreate,
			errors.New("user must not be nil"),
		)
	}

	const query = `
		INSERT INTO users (
			id,
			email,
			password_hash,
			first_name,
			last_name,
			phone,
			status,
			email_verified_at,
			password_changed_at,
			last_login_at,
			last_login_ip,
			failed_login_count,
			locked_until,
			created_at,
			updated_at,
			deactivated_at,
			deleted_at
		)
		VALUES (
			$1,
			$2,
			$3,
			$4,
			$5,
			$6,
			$7,
			$8,
			$9,
			$10,
			$11,
			$12,
			$13,
			$14,
			$15,
			$16,
			$17
		)
	`

	_, err := db.Exec(
		ctx,
		query,
		user.ID.String(),
		normalizeEmail(user.Email),
		user.PasswordHash,
		strings.TrimSpace(user.FirstName),
		strings.TrimSpace(user.LastName),
		normalizeOptionalString(user.Phone),
		user.Status.String(),
		user.EmailVerifiedAt,
		user.PasswordChangedAt,
		user.LastLoginAt,
		normalizeOptionalString(user.LastLoginIP),
		user.FailedLoginCount,
		user.LockedUntil,
		user.CreatedAt,
		user.UpdatedAt,
		user.DeactivatedAt,
		user.DeletedAt,
	)
	if err != nil {
		if isUniqueConstraint(
			err,
			usersEmailUniqueConstraint,
		) {
			return ErrEmailAlreadyExists()
		}

		return ErrPersistence(
			operationUserCreate,
			err,
		)
	}

	return nil
}

// GetByID retrieves a user by internal identifier.
//
// This method includes soft-deleted users because administrative and audit
// workflows may need to resolve historical actor identity.
func (r *PostgresRepository) GetByID(
	ctx context.Context,
	db database.Querier,
	id identifiers.ID,
) (*User, error) {
	query := `
		SELECT
			` + userColumns + `
		FROM users
		WHERE id = $1
	`

	user, err := scanUser(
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
			operationUserFindByID,
			err,
		)
	}

	return user, nil
}

// GetByEmail retrieves a non-deleted user by email address.
//
// The database column uses citext, so equality comparison is
// case-insensitive.
func (r *PostgresRepository) GetByEmail(
	ctx context.Context,
	db database.Querier,
	email string,
) (*User, error) {
	query := `
		SELECT
			` + userColumns + `
		FROM users
		WHERE email = $1
		  AND deleted_at IS NULL
	`

	user, err := scanUser(
		db.QueryRow(
			ctx,
			query,
			normalizeEmail(email),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Do not expose the supplied email through the public error.
			return nil, ErrNotFound("")
		}

		return nil, ErrPersistence(
			operationUserFindByEmail,
			err,
		)
	}

	return user, nil
}

// ExistsByEmail reports whether another user owns the supplied email address.
func (r *PostgresRepository) ExistsByEmail(
	ctx context.Context,
	db database.Querier,
	email string,
	excludeID *identifiers.ID,
) (bool, error) {
	const queryWithoutExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM users
			WHERE email = $1
			  AND deleted_at IS NULL
		)
	`

	const queryWithExclusion = `
		SELECT EXISTS (
			SELECT 1
			FROM users
			WHERE email = $1
			  AND id <> $2
			  AND deleted_at IS NULL
		)
	`

	var exists bool
	var err error

	if excludeID == nil {
		err = db.QueryRow(
			ctx,
			queryWithoutExclusion,
			normalizeEmail(email),
		).Scan(&exists)
	} else {
		err = db.QueryRow(
			ctx,
			queryWithExclusion,
			normalizeEmail(email),
			excludeID.String(),
		).Scan(&exists)
	}

	if err != nil {
		return false, ErrPersistence(
			operationUserEmailExists,
			err,
		)
	}

	return exists, nil
}

// List retrieves users using deterministic pagination.
func (r *PostgresRepository) List(
	ctx context.Context,
	db database.Querier,
	filter ListFilter,
	page pagination.Params,
) ([]User, int64, error) {
	where, arguments := buildUserListWhere(filter)

	countQuery := `
		SELECT COUNT(*)
		FROM users
	` + where

	var total int64

	if err := db.QueryRow(
		ctx,
		countQuery,
		arguments...,
	).Scan(&total); err != nil {
		return nil, 0, ErrPersistence(
			operationUserList,
			err,
		)
	}

	if total == 0 {
		return []User{}, 0, nil
	}

	limitPosition := len(arguments) + 1
	offsetPosition := len(arguments) + 2

	listQuery := fmt.Sprintf(
		`
			SELECT
				%s
			FROM users
			%s
			ORDER BY created_at DESC, id DESC
			LIMIT $%d
			OFFSET $%d
		`,
		userColumns,
		where,
		limitPosition,
		offsetPosition,
	)

	listArguments := append(
		append([]any(nil), arguments...),
		page.Limit(),
		page.Offset(),
	)

	rows, err := db.Query(
		ctx,
		listQuery,
		listArguments...,
	)
	if err != nil {
		return nil, 0, ErrPersistence(
			operationUserList,
			err,
		)
	}
	defer rows.Close()

	users := make(
		[]User,
		0,
		page.Limit(),
	)

	for rows.Next() {
		user, scanErr := scanUser(rows)
		if scanErr != nil {
			return nil, 0, ErrPersistence(
				operationUserList,
				scanErr,
			)
		}

		users = append(
			users,
			*user,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, ErrPersistence(
			operationUserList,
			err,
		)
	}

	return users, total, nil
}

// UpdateProfile updates mutable profile information.
func (r *PostgresRepository) UpdateProfile(
	ctx context.Context,
	db database.Querier,
	id identifiers.ID,
	profile UpdateProfile,
	now time.Time,
) error {
	const query = `
		UPDATE users
		SET
			first_name = $2,
			last_name = $3,
			phone = $4,
			updated_at = $5
		WHERE id = $1
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		id.String(),
		strings.TrimSpace(profile.FirstName),
		strings.TrimSpace(profile.LastName),
		normalizeOptionalString(profile.Phone),
		now,
	)
	if err != nil {
		return ErrPersistence(
			operationUserUpdateProfile,
			err,
		)
	}

	return requireAffectedUser(
		result,
		id,
	)
}

// UpdateStatus changes the account lifecycle status.
func (r *PostgresRepository) UpdateStatus(
	ctx context.Context,
	db database.Querier,
	id identifiers.ID,
	status Status,
	now time.Time,
) error {
	const query = `
		UPDATE users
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
		now,
	)
	if err != nil {
		return ErrPersistence(
			operationUserUpdateStatus,
			err,
		)
	}

	return requireAffectedUser(
		result,
		id,
	)
}

// SetPasswordHash updates the stored credential hash.
func (r *PostgresRepository) SetPasswordHash(
	ctx context.Context,
	db database.Querier,
	id identifiers.ID,
	passwordHash string,
	changedAt time.Time,
) error {
	const query = `
		UPDATE users
		SET
			password_hash = $2,
			password_changed_at = $3,
			failed_login_count = 0,
			locked_until = NULL,
			updated_at = $3
		WHERE id = $1
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		id.String(),
		passwordHash,
		changedAt,
	)
	if err != nil {
		return ErrPersistence(
			operationUserSetPassword,
			err,
		)
	}

	return requireAffectedUser(
		result,
		id,
	)
}

// MarkEmailVerified records successful email verification.
func (r *PostgresRepository) MarkEmailVerified(
	ctx context.Context,
	db database.Querier,
	id identifiers.ID,
	verifiedAt time.Time,
) error {
	const query = `
		UPDATE users
		SET
			email_verified_at = COALESCE(
				email_verified_at,
				$2
			),
			updated_at = $2
		WHERE id = $1
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		id.String(),
		verifiedAt,
	)
	if err != nil {
		return ErrPersistence(
			operationUserVerifyEmail,
			err,
		)
	}

	return requireAffectedUser(
		result,
		id,
	)
}

// RecordSuccessfulLogin records successful authentication activity and clears
// failed-login state.
func (r *PostgresRepository) RecordSuccessfulLogin(
	ctx context.Context,
	db database.Querier,
	id identifiers.ID,
	loginAt time.Time,
	ipAddress *string,
) error {
	const query = `
		UPDATE users
		SET
			last_login_at = $2,
			last_login_ip = $3,
			failed_login_count = 0,
			locked_until = NULL,
			updated_at = $2
		WHERE id = $1
		  AND deleted_at IS NULL
		  AND status = 'ACTIVE'
		  AND deactivated_at IS NULL
		  AND (locked_until IS NULL OR locked_until <= $2)
	`

	result, err := db.Exec(
		ctx,
		query,
		id.String(),
		loginAt,
		normalizeOptionalString(ipAddress),
	)
	if err != nil {
		return ErrPersistence(
			operationUserLoginSuccess,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrLoginStateChanged
	}
	return nil
}

// RecordFailedLogin increments and locks in one row-level atomic update.
func (r *PostgresRepository) RecordFailedLogin(
	ctx context.Context,
	db database.Querier,
	id identifiers.ID,
	maximumFailures int,
	lockedUntil time.Time,
	now time.Time,
) error {
	const query = `
		UPDATE users
		SET
			failed_login_count = LEAST(failed_login_count::bigint + 1, 2147483647)::integer,
			locked_until = CASE
				WHEN failed_login_count::bigint + 1 >= $2
				THEN GREATEST(COALESCE(locked_until, $3::timestamptz), $3::timestamptz)
				ELSE locked_until
			END,
			updated_at = $4
		WHERE id = $1
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		id.String(),
		maximumFailures,
		lockedUntil,
		now,
	)
	if err != nil {
		return ErrPersistence(
			operationUserLoginFailure,
			err,
		)
	}

	return requireAffectedUser(
		result,
		id,
	)
}

// ClearLoginFailures resets failed-login counters and temporary lock state.
func (r *PostgresRepository) ClearLoginFailures(
	ctx context.Context,
	db database.Querier,
	id identifiers.ID,
	now time.Time,
) error {
	const query = `
		UPDATE users
		SET
			failed_login_count = 0,
			locked_until = NULL,
			updated_at = $2
		WHERE id = $1
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		id.String(),
		now,
	)
	if err != nil {
		return ErrPersistence(
			operationUserClearLoginFailure,
			err,
		)
	}

	return requireAffectedUser(
		result,
		id,
	)
}

// Deactivate marks a user as administratively deactivated.
func (r *PostgresRepository) Deactivate(
	ctx context.Context,
	db database.Querier,
	id identifiers.ID,
	deactivatedAt time.Time,
) error {
	const query = `
		UPDATE users
		SET
			status = 'DISABLED',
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
			operationUserDeactivate,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		user, findErr := r.GetByID(
			ctx,
			db,
			id,
		)
		if findErr != nil {
			return findErr
		}

		if user.DeactivatedAt != nil {
			return ErrAlreadyDeactivated(id)
		}

		return ErrCannotDisable(
			id,
			user.Status,
		)
	}

	return nil
}

// Reactivate clears administrative deactivation state.
func (r *PostgresRepository) Reactivate(
	ctx context.Context,
	db database.Querier,
	id identifiers.ID,
	status Status,
	now time.Time,
) error {
	const query = `
		UPDATE users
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
		now,
	)
	if err != nil {
		return ErrPersistence(
			operationUserReactivate,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		user, findErr := r.GetByID(
			ctx,
			db,
			id,
		)
		if findErr != nil {
			return findErr
		}

		if user.DeletedAt != nil {
			return ErrDeleted(id)
		}

		return ErrCannotEnable(
			id,
			user.Status,
		)
	}

	return nil
}

// SoftDelete retains the record while making the account unusable.
func (r *PostgresRepository) SoftDelete(
	ctx context.Context,
	db database.Querier,
	id identifiers.ID,
	deletedAt time.Time,
) error {
	const query = `
		UPDATE users
		SET
			status = 'DISABLED',
			deactivated_at = COALESCE(
				deactivated_at,
				$2
			),
			deleted_at = $2,
			failed_login_count = 0,
			locked_until = NULL,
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
			operationUserDelete,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		user, findErr := r.GetByID(
			ctx,
			db,
			id,
		)
		if findErr != nil {
			return findErr
		}

		if user.DeletedAt != nil {
			return ErrDeleted(id)
		}

		return ErrCannotDelete(
			id,
			user.Status,
		)
	}

	return nil
}

// buildUserListWhere constructs a parameterized WHERE clause.
func buildUserListWhere(
	filter ListFilter,
) (string, []any) {
	conditions := make(
		[]string,
		0,
		4,
	)

	arguments := make(
		[]any,
		0,
		4,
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

	search := strings.TrimSpace(
		filter.Search,
	)

	if search != "" {
		placeholder := addArgument(
			"%" + escapeLike(search) + "%",
		)

		conditions = append(
			conditions,
			`(
				email ILIKE `+placeholder+` ESCAPE '\'
				OR first_name ILIKE `+placeholder+` ESCAPE '\'
				OR last_name ILIKE `+placeholder+` ESCAPE '\'
				OR concat_ws(
					' ',
					first_name,
					last_name
				) ILIKE `+placeholder+` ESCAPE '\'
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

// scanUser maps a pgx row onto the users domain model.
func scanUser(
	row pgx.Row,
) (*User, error) {
	var user User
	var id string
	var status string

	err := row.Scan(
		&id,
		&user.Email,
		&user.PasswordHash,
		&user.FirstName,
		&user.LastName,
		&user.Phone,
		&status,
		&user.EmailVerifiedAt,
		&user.PasswordChangedAt,
		&user.LastLoginAt,
		&user.LastLoginIP,
		&user.FailedLoginCount,
		&user.LockedUntil,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.DeactivatedAt,
		&user.DeletedAt,
	)
	if err != nil {
		return nil, err
	}

	parsedID, err := identifiers.Parse(id)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored user identifier: %w",
			err,
		)
	}

	user.ID = parsedID
	user.Status = ParseStatus(status)

	if !user.Status.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored user status %q",
			status,
		)
	}

	return &user, nil
}

// requireAffectedUser converts a zero-row update into the canonical
// user-not-found error.
func requireAffectedUser(
	result pgconn.CommandTag,
	id identifiers.ID,
) error {
	if result.RowsAffected() == 0 {
		return ErrNotFound(id)
	}

	return nil
}

func isUniqueConstraint(
	err error,
	constraint string,
) bool {
	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		return false
	}

	return pgErr.Code == sqlStateUniqueViolation &&
		pgErr.ConstraintName == constraint
}

func normalizeEmail(
	email string,
) string {
	return strings.ToLower(
		strings.TrimSpace(email),
	)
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
