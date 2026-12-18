package auth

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
	authSessionsRefreshTokenHashConstraint = "auth_sessions_refresh_token_hash_uidx"

	sqlStateUniqueViolation = "23505"

	operationSessionFindByRefreshToken = "auth.session.find_by_refresh_token"

	operationSessionRotate = "auth.session.rotate"

	operationSessionTouch = "auth.session.touch"

	operationSessionRevokeAll = "auth.session.revoke_all"

	operationSessionRevokeOthers = "auth.session.revoke_others"

	operationSessionMarkExpired = "auth.session.mark_expired"

	operationSessionDeleteExpired = "auth.session.delete_expired"
)

// sessionColumns must remain in the exact order expected by scanSession.
const sessionColumns = `
	id,
	user_id,
	refresh_token_hash,
	status,
	created_at,
	expires_at,
	last_used_at,
	revoked_at,
	revoke_reason,
	host(ip_address),
	user_agent,
	auth_method,
	pin_version
`

// PostgresRepository implements session persistence through PostgreSQL.
type PostgresRepository struct{}

// NewPostgresRepository creates a PostgreSQL-backed auth repository.
func NewPostgresRepository() *PostgresRepository {
	return &PostgresRepository{}
}

// Compile-time assertion that PostgresRepository satisfies Repository.
var _ Repository = (*PostgresRepository)(nil)

// CreateSession persists a new authenticated session.
func (r *PostgresRepository) CreateSession(
	ctx context.Context,
	db database.Querier,
	session *Session,
) error {
	if session == nil {
		return ErrPersistence(
			operationSessionCreate,
			errors.New("session must not be nil"),
		)
	}

	const query = `
		INSERT INTO auth_sessions (
			id,
			user_id,
			refresh_token_hash,
			status,
			created_at,
			expires_at,
			last_used_at,
			revoked_at,
			revoke_reason,
			ip_address,
			user_agent,
			auth_method,
			pin_version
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
			COALESCE(NULLIF($12, ''), 'PASSWORD'),
			$13
		)
	`

	_, err := db.Exec(
		ctx,
		query,
		session.ID.String(),
		session.UserID.String(),
		strings.TrimSpace(
			session.RefreshTokenHash,
		),
		session.Status.String(),
		session.CreatedAt,
		session.ExpiresAt,
		session.LastUsedAt,
		session.RevokedAt,
		normalizeOptionalString(
			session.RevokeReason,
		),
		normalizeOptionalString(
			session.IPAddress,
		),
		normalizeOptionalString(
			session.UserAgent,
		),
		session.AuthMethod,
		session.PINVersion,
	)
	if err != nil {
		if isUniqueConstraint(
			err,
			authSessionsRefreshTokenHashConstraint,
		) {
			return ErrTokenGeneration(
				errors.New(
					"refresh token hash collision",
				),
			)
		}

		return ErrPersistence(
			operationSessionCreate,
			err,
		)
	}

	return nil
}

// GetSessionByID retrieves a session regardless of its lifecycle state.
func (r *PostgresRepository) GetSessionByID(
	ctx context.Context,
	db database.Querier,
	sessionID identifiers.ID,
) (*Session, error) {
	query := `
		SELECT
			` + sessionColumns + `
		FROM auth_sessions
		WHERE id = $1
	`

	session, err := scanSession(
		db.QueryRow(
			ctx,
			query,
			sessionID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSessionNotFound(
				sessionID,
			)
		}

		return nil, ErrPersistence(
			operationSessionGet,
			err,
		)
	}

	return session, nil
}

// GetSessionByRefreshTokenHash retrieves a session using the persisted one-way
// refresh-token representation.
//
// Unknown hashes are returned as a generic refresh-credential failure rather
// than exposing whether a session exists.
func (r *PostgresRepository) GetSessionByRefreshTokenHash(
	ctx context.Context,
	db database.Querier,
	refreshTokenHash string,
) (*Session, error) {
	query := `
		SELECT
			` + sessionColumns + `
		FROM auth_sessions
		WHERE refresh_token_hash = $1
	`

	session, err := scanSession(
		db.QueryRow(
			ctx,
			query,
			strings.TrimSpace(
				refreshTokenHash,
			),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInvalidRefreshToken()
		}

		return nil, ErrPersistence(
			operationSessionFindByRefreshToken,
			err,
		)
	}

	return session, nil
}

// ListSessions retrieves sessions matching the supplied filter with
// deterministic pagination.
func (r *PostgresRepository) ListSessions(
	ctx context.Context,
	db database.Querier,
	filter SessionListFilter,
	page pagination.Params,
	now time.Time,
) ([]Session, int64, error) {
	where, arguments := buildSessionListWhere(
		filter,
		now,
	)

	countQuery := `
		SELECT COUNT(*)
		FROM auth_sessions
	` + where

	var total int64

	if err := db.QueryRow(
		ctx,
		countQuery,
		arguments...,
	).Scan(&total); err != nil {
		return nil, 0, ErrPersistence(
			operationSessionList,
			err,
		)
	}

	if total == 0 {
		return []Session{}, 0, nil
	}

	limitPosition := len(arguments) + 1
	offsetPosition := len(arguments) + 2

	listQuery := fmt.Sprintf(
		`
			SELECT
				%s
			FROM auth_sessions
			%s
			ORDER BY created_at DESC, id DESC
			LIMIT $%d
			OFFSET $%d
		`,
		sessionColumns,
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
			operationSessionList,
			err,
		)
	}
	defer rows.Close()

	sessions := make(
		[]Session,
		0,
		page.Limit(),
	)

	for rows.Next() {
		session, scanErr := scanSession(rows)
		if scanErr != nil {
			return nil, 0, ErrPersistence(
				operationSessionList,
				scanErr,
			)
		}

		sessions = append(
			sessions,
			*session,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, ErrPersistence(
			operationSessionList,
			err,
		)
	}

	return sessions, total, nil
}

// RotateRefreshToken atomically replaces a refresh-token hash when the current
// session state still matches the expected credential.
//
// A zero-row result is deliberately returned as a generic invalid-refresh
// error. It can mean:
//
//   - the session does not exist
//   - the current hash no longer matches
//   - the session is revoked
//   - the session is expired
//   - another refresh request already rotated the credential
func (r *PostgresRepository) RotateRefreshToken(
	ctx context.Context,
	db database.Querier,
	sessionID identifiers.ID,
	currentRefreshTokenHash string,
	newRefreshTokenHash string,
	newExpiresAt time.Time,
	rotatedAt time.Time,
) error {
	const query = `
		UPDATE auth_sessions
		SET
			refresh_token_hash = $3,
			expires_at = $4,
			last_used_at = $5
		WHERE id = $1
		  AND refresh_token_hash = $2
		  AND status = 'ACTIVE'
		  AND revoked_at IS NULL
		  AND expires_at > $5
	`

	result, err := db.Exec(
		ctx,
		query,
		sessionID.String(),
		strings.TrimSpace(
			currentRefreshTokenHash,
		),
		strings.TrimSpace(
			newRefreshTokenHash,
		),
		newExpiresAt,
		rotatedAt,
	)
	if err != nil {
		if isUniqueConstraint(
			err,
			authSessionsRefreshTokenHashConstraint,
		) {
			return ErrTokenGeneration(
				errors.New(
					"refresh token hash collision",
				),
			)
		}

		return ErrPersistence(
			operationSessionRotate,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrInvalidRefreshToken()
	}

	return nil
}

// TouchSession records activity for an active, unexpired session.
func (r *PostgresRepository) TouchSession(
	ctx context.Context,
	db database.Querier,
	sessionID identifiers.ID,
	usedAt time.Time,
) error {
	const query = `
		UPDATE auth_sessions
		SET
			last_used_at = CASE
				WHEN last_used_at IS NULL
					OR last_used_at < $2
				THEN $2
				ELSE last_used_at
			END
		WHERE id = $1
		  AND status = 'ACTIVE'
		  AND revoked_at IS NULL
		  AND expires_at > $2
	`

	result, err := db.Exec(
		ctx,
		query,
		sessionID.String(),
		usedAt,
	)
	if err != nil {
		return ErrPersistence(
			operationSessionTouch,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return r.sessionUnavailableError(
			ctx,
			db,
			sessionID,
			usedAt,
		)
	}

	return nil
}

// RevokeSession explicitly invalidates one active session.
//
// Revocation is idempotent. Revoking a session that is already revoked returns
// success without rewriting its original revocation timestamp or reason.
func (r *PostgresRepository) RevokeSession(
	ctx context.Context,
	db database.Querier,
	sessionID identifiers.ID,
	revokedAt time.Time,
	reason string,
) error {
	const query = `
		UPDATE auth_sessions
		SET
			status = 'REVOKED',
			revoked_at = $2,
			revoke_reason = $3
		WHERE id = $1
		  AND status <> 'REVOKED'
	`

	result, err := db.Exec(
		ctx,
		query,
		sessionID.String(),
		revokedAt,
		normalizeReason(reason),
	)
	if err != nil {
		return ErrPersistence(
			operationSessionRevoke,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	session, err := r.GetSessionByID(
		ctx,
		db,
		sessionID,
	)
	if err != nil {
		return err
	}

	if session.IsRevoked() {
		return nil
	}

	return ErrSessionInvalidTransition(
		session.Status,
		SessionRevoked,
	)
}

// RevokeAllUserSessions invalidates every non-revoked session belonging to a
// user.
func (r *PostgresRepository) RevokeAllUserSessions(
	ctx context.Context,
	db database.Querier,
	userID identifiers.ID,
	revokedAt time.Time,
	reason string,
) (int64, error) {
	const query = `
		UPDATE auth_sessions
		SET
			status = 'REVOKED',
			revoked_at = $2,
			revoke_reason = $3
		WHERE user_id = $1
		  AND status <> 'REVOKED'
	`

	result, err := db.Exec(
		ctx,
		query,
		userID.String(),
		revokedAt,
		normalizeReason(reason),
	)
	if err != nil {
		return 0, ErrPersistence(
			operationSessionRevokeAll,
			err,
		)
	}

	return result.RowsAffected(), nil
}

// RevokeOtherUserSessions invalidates all non-revoked user sessions except the
// current session.
func (r *PostgresRepository) RevokeOtherUserSessions(
	ctx context.Context,
	db database.Querier,
	userID identifiers.ID,
	currentSessionID identifiers.ID,
	revokedAt time.Time,
	reason string,
) (int64, error) {
	const query = `
		UPDATE auth_sessions
		SET
			status = 'REVOKED',
			revoked_at = $3,
			revoke_reason = $4
		WHERE user_id = $1
		  AND id <> $2
		  AND status <> 'REVOKED'
	`

	result, err := db.Exec(
		ctx,
		query,
		userID.String(),
		currentSessionID.String(),
		revokedAt,
		normalizeReason(reason),
	)
	if err != nil {
		return 0, ErrPersistence(
			operationSessionRevokeOthers,
			err,
		)
	}

	return result.RowsAffected(), nil
}

// MarkExpired changes elapsed ACTIVE sessions into EXPIRED state.
func (r *PostgresRepository) MarkExpired(
	ctx context.Context,
	db database.Querier,
	now time.Time,
) (int64, error) {
	const query = `
		UPDATE auth_sessions
		SET status = 'EXPIRED'
		WHERE status = 'ACTIVE'
		  AND revoked_at IS NULL
		  AND expires_at <= $1
	`

	result, err := db.Exec(
		ctx,
		query,
		now,
	)
	if err != nil {
		return 0, ErrPersistence(
			operationSessionMarkExpired,
			err,
		)
	}

	return result.RowsAffected(), nil
}

// DeleteExpiredSessions permanently removes expired session records older than
// the supplied retention boundary.
func (r *PostgresRepository) DeleteExpiredSessions(
	ctx context.Context,
	db database.Querier,
	olderThan time.Time,
) (int64, error) {
	const query = `
		DELETE FROM auth_sessions
		WHERE status = 'EXPIRED'
		  AND expires_at < $1
	`

	result, err := db.Exec(
		ctx,
		query,
		olderThan,
	)
	if err != nil {
		return 0, ErrPersistence(
			operationSessionDeleteExpired,
			err,
		)
	}

	return result.RowsAffected(), nil
}

func (r *PostgresRepository) sessionUnavailableError(
	ctx context.Context,
	db database.Querier,
	sessionID identifiers.ID,
	now time.Time,
) error {
	session, err := r.GetSessionByID(
		ctx,
		db,
		sessionID,
	)
	if err != nil {
		return err
	}

	if session.IsRevoked() {
		return ErrSessionRevoked(
			sessionID,
		)
	}

	if session.IsExpired(now) ||
		session.Status == SessionExpired {
		return ErrSessionExpired(
			sessionID,
		)
	}

	return ErrSessionUnavailable(
		sessionID,
	)
}

func buildSessionListWhere(
	filter SessionListFilter,
	now time.Time,
) (string, []any) {
	conditions := make(
		[]string,
		0,
		5,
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

	if filter.UserID != nil {
		placeholder := addArgument(
			filter.UserID.String(),
		)

		conditions = append(
			conditions,
			"user_id = "+placeholder,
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

	if !filter.IncludeRevoked {
		conditions = append(
			conditions,
			"status <> 'REVOKED'",
		)
	}

	if !filter.IncludeExpired {
		nowPlaceholder := addArgument(now)

		conditions = append(
			conditions,
			"status <> 'EXPIRED'",
			"expires_at > "+nowPlaceholder,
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

func scanSession(
	row pgx.Row,
) (*Session, error) {
	var session Session

	var sessionID string
	var userID string
	var status string

	err := row.Scan(
		&sessionID,
		&userID,
		&session.RefreshTokenHash,
		&status,
		&session.CreatedAt,
		&session.ExpiresAt,
		&session.LastUsedAt,
		&session.RevokedAt,
		&session.RevokeReason,
		&session.IPAddress,
		&session.UserAgent,
		&session.AuthMethod,
		&session.PINVersion,
	)
	if err != nil {
		return nil, err
	}

	parsedSessionID, err := identifiers.Parse(
		sessionID,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored session identifier: %w",
			err,
		)
	}

	parsedUserID, err := identifiers.Parse(
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"parse stored session user identifier: %w",
			err,
		)
	}

	sessionStatus := ParseSessionStatus(
		status,
	)

	if !sessionStatus.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored session status %q",
			status,
		)
	}

	session.ID = parsedSessionID
	session.UserID = parsedUserID
	session.Status = sessionStatus

	return &session, nil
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

func normalizeOptionalString(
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

func normalizeReason(
	reason string,
) any {
	reason = strings.TrimSpace(reason)

	if reason == "" {
		return nil
	}

	return reason
}
