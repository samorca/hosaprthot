package auth

import (
	"context"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

// Repository defines persistence operations for authenticated sessions.
//
// Implementations must persist only a one-way representation of refresh
// credentials. Raw access tokens, raw refresh tokens, plaintext passwords,
// and other authentication secrets must never be persisted through this
// interface.
type Repository interface {
	// CreateSession persists a newly authenticated session.
	CreateSession(
		ctx context.Context,
		db database.Querier,
		session *Session,
	) error

	// GetSessionByID retrieves a session by its internal identifier.
	//
	// Revoked and expired sessions may still be returned because
	// authentication/security logic needs to distinguish their lifecycle
	// state internally.
	GetSessionByID(
		ctx context.Context,
		db database.Querier,
		sessionID identifiers.ID,
	) (*Session, error)

	// GetSessionByRefreshTokenHash resolves a session from the stored one-way
	// refresh-token representation.
	//
	// Raw refresh tokens must never be supplied to this repository.
	GetSessionByRefreshTokenHash(
		ctx context.Context,
		db database.Querier,
		refreshTokenHash string,
	) (*Session, error)

	// ListSessions returns sessions matching the supplied filter.
	//
	// The total represents all matching records before LIMIT/OFFSET are
	// applied.
	ListSessions(
		ctx context.Context,
		db database.Querier,
		filter SessionListFilter,
		page pagination.Params,
		now time.Time,
	) ([]Session, int64, error)

	// RotateRefreshToken replaces the persisted one-way refresh-token
	// representation for an active session.
	//
	// Refresh-token rotation should normally occur within the same transaction
	// as any other security state that must change atomically.
	RotateRefreshToken(
		ctx context.Context,
		db database.Querier,
		sessionID identifiers.ID,
		currentRefreshTokenHash string,
		newRefreshTokenHash string,
		newExpiresAt time.Time,
		rotatedAt time.Time,
	) error

	// TouchSession records session activity.
	//
	// This operation must not extend the session's absolute expiry unless the
	// calling authentication policy explicitly performs a separate rotation or
	// expiry update.
	TouchSession(
		ctx context.Context,
		db database.Querier,
		sessionID identifiers.ID,
		usedAt time.Time,
	) error

	// RevokeSession explicitly invalidates one session.
	//
	// reason is internal operational/security context. Callers must avoid
	// placing secrets or unnecessary personal information in it.
	RevokeSession(
		ctx context.Context,
		db database.Querier,
		sessionID identifiers.ID,
		revokedAt time.Time,
		reason string,
	) error

	// RevokeAllUserSessions explicitly invalidates every active session
	// belonging to a user.
	//
	// This can later support operations such as:
	//
	//   - administrator account suspension
	//   - password reset
	//   - suspected credential compromise
	//   - "sign out everywhere"
	//
	// The repository does not decide when this should occur. That policy
	// belongs to the authentication/user service layer.
	RevokeAllUserSessions(
		ctx context.Context,
		db database.Querier,
		userID identifiers.ID,
		revokedAt time.Time,
		reason string,
	) (int64, error)

	// RevokeOtherUserSessions invalidates all active user sessions except the
	// supplied current session.
	//
	// This is useful for a future "sign out other sessions" operation.
	RevokeOtherUserSessions(
		ctx context.Context,
		db database.Querier,
		userID identifiers.ID,
		currentSessionID identifiers.ID,
		revokedAt time.Time,
		reason string,
	) (int64, error)

	// MarkExpired transitions active sessions whose absolute expiry has passed
	// into EXPIRED state.
	//
	// The return value contains the number of sessions changed.
	MarkExpired(
		ctx context.Context,
		db database.Querier,
		now time.Time,
	) (int64, error)

	// DeleteExpiredSessions permanently removes old expired session records
	// older than the supplied retention boundary.
	//
	// This is maintenance/retention behavior, not normal logout behavior.
	DeleteExpiredSessions(
		ctx context.Context,
		db database.Querier,
		olderThan time.Time,
	) (int64, error)
}
