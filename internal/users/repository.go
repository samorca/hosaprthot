package users

import (
	"context"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

// Repository defines persistence operations for user accounts.
//
// Implementations must not expose database-specific errors directly to higher
// application layers when those errors represent known domain conditions.
//
// For example, a unique email constraint violation should be translated into
// ErrEmailAlreadyExists rather than exposing a PostgreSQL constraint error.
type Repository interface {
	// Create persists a new user.
	Create(
		ctx context.Context,
		db database.Querier,
		user *User,
	) error

	// GetByID retrieves a user by its internal identifier.
	GetByID(
		ctx context.Context,
		db database.Querier,
		id identifiers.ID,
	) (*User, error)

	// GetByEmail retrieves a user by email address.
	//
	// Email lookup is case-insensitive at the database layer because the
	// users.email column uses PostgreSQL citext.
	GetByEmail(
		ctx context.Context,
		db database.Querier,
		email string,
	) (*User, error)

	// ExistsByEmail reports whether an account exists with the supplied email.
	//
	// excludeID can be supplied during profile/account updates so the current
	// user's own email does not cause a false duplicate result.
	ExistsByEmail(
		ctx context.Context,
		db database.Querier,
		email string,
		excludeID *identifiers.ID,
	) (bool, error)

	// List returns users matching the supplied filters and pagination.
	//
	// The returned total represents the complete number of matching records
	// before LIMIT/OFFSET are applied.
	List(
		ctx context.Context,
		db database.Querier,
		filter ListFilter,
		page pagination.Params,
	) ([]User, int64, error)

	// UpdateProfile updates mutable profile fields.
	//
	// Security-sensitive fields such as password hash and account status are
	// intentionally managed through dedicated methods.
	UpdateProfile(
		ctx context.Context,
		db database.Querier,
		id identifiers.ID,
		profile UpdateProfile,
		now time.Time,
	) error

	// UpdateStatus changes the user's account lifecycle status.
	UpdateStatus(
		ctx context.Context,
		db database.Querier,
		id identifiers.ID,
		status Status,
		now time.Time,
	) error

	// SetPasswordHash replaces the stored password hash and records when the
	// credential changed.
	//
	// Password hashing itself does not belong in the repository.
	SetPasswordHash(
		ctx context.Context,
		db database.Querier,
		id identifiers.ID,
		passwordHash string,
		changedAt time.Time,
	) error

	// MarkEmailVerified records successful verification of the user's email
	// address.
	MarkEmailVerified(
		ctx context.Context,
		db database.Querier,
		id identifiers.ID,
		verifiedAt time.Time,
	) error

	// RecordSuccessfulLogin records successful authentication activity and
	// resets temporary failed-login state.
	//
	// The auth service determines whether authentication succeeded. The
	// repository only persists that resulting state.
	RecordSuccessfulLogin(
		ctx context.Context,
		db database.Querier,
		id identifiers.ID,
		loginAt time.Time,
		ipAddress *string,
	) error

	// RecordFailedLogin records authentication failure state.
	//
	// The auth domain supplies the lockout threshold and deadline. The
	// repository increments the persisted counter atomically.
	RecordFailedLogin(
		ctx context.Context,
		db database.Querier,
		id identifiers.ID,
		maximumFailures int,
		lockedUntil time.Time,
		now time.Time,
	) error

	// ClearLoginFailures resets failed authentication state.
	ClearLoginFailures(
		ctx context.Context,
		db database.Querier,
		id identifiers.ID,
		now time.Time,
	) error

	// Deactivate records administrative deactivation of an account.
	Deactivate(
		ctx context.Context,
		db database.Querier,
		id identifiers.ID,
		deactivatedAt time.Time,
	) error

	// Reactivate removes administrative deactivation state and applies the
	// supplied account status.
	Reactivate(
		ctx context.Context,
		db database.Querier,
		id identifiers.ID,
		status Status,
		now time.Time,
	) error

	// SoftDelete marks the user deleted while retaining identity information
	// required by security and audit-sensitive historical records.
	//
	// The service layer is responsible for determining whether deletion is
	// permitted.
	SoftDelete(
		ctx context.Context,
		db database.Querier,
		id identifiers.ID,
		deletedAt time.Time,
	) error
}
