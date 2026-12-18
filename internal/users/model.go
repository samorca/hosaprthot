package users

import (
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/platform/identifiers"
)

// Status represents the lifecycle state of a user account.
type Status string

const (
	StatusActive    Status = "ACTIVE"
	StatusInvited   Status = "INVITED"
	StatusLocked    Status = "LOCKED"
	StatusSuspended Status = "SUSPENDED"
	StatusDisabled  Status = "DISABLED"
)

// Valid reports whether status is one of the supported account states.
func (s Status) Valid() bool {
	switch s {
	case StatusActive,
		StatusInvited,
		StatusLocked,
		StatusSuspended,
		StatusDisabled:
		return true
	default:
		return false
	}
}

// String returns the canonical string representation of the status.
func (s Status) String() string {
	return string(s)
}

// ParseStatus converts an external string into a canonical Status.
//
// Validation of unsupported values is handled by the users validation layer.
func ParseStatus(value string) Status {
	return Status(
		strings.ToUpper(
			strings.TrimSpace(value),
		),
	)
}

// User represents a GCIRH staff/administrative identity.
//
// Roles, permissions, sessions, property membership, MFA configuration, and
// password-reset state deliberately do not belong directly to this model.
//
// PasswordHash is persistence/security-sensitive data and must never be
// serialized directly to API clients.
type User struct {
	ID identifiers.ID

	Email        string
	PasswordHash string

	FirstName string
	LastName  string
	Phone     *string

	Status Status

	EmailVerifiedAt   *time.Time
	PasswordChangedAt *time.Time

	LastLoginAt      *time.Time
	LastLoginIP      *string
	FailedLoginCount int
	LockedUntil      *time.Time

	CreatedAt time.Time
	UpdatedAt time.Time

	DeactivatedAt *time.Time
	DeletedAt     *time.Time
}

// FullName returns the user's display name.
func (u User) FullName() string {
	return strings.TrimSpace(
		strings.TrimSpace(u.FirstName) +
			" " +
			strings.TrimSpace(u.LastName),
	)
}

// IsActive reports whether the account is currently in the ACTIVE state and
// has not been deactivated or deleted.
//
// Authentication may impose additional runtime conditions such as a temporary
// lock timestamp. Those checks belong in the authentication policy rather than
// being hidden inside this basic lifecycle helper.
func (u User) IsActive() bool {
	return u.Status == StatusActive &&
		u.DeactivatedAt == nil &&
		u.DeletedAt == nil
}

// IsDeleted reports whether the user has been soft deleted.
func (u User) IsDeleted() bool {
	return u.DeletedAt != nil
}

// IsDeactivated reports whether the user has been deactivated.
func (u User) IsDeactivated() bool {
	return u.DeactivatedAt != nil
}

// IsEmailVerified reports whether the account's email address has been
// verified.
func (u User) IsEmailVerified() bool {
	return u.EmailVerifiedAt != nil
}

// IsTemporarilyLocked reports whether the account has an active lock window at
// the supplied point in time.
//
// The caller supplies now so domain behavior is deterministic and easy to
// test.
func (u User) IsTemporarilyLocked(now time.Time) bool {
	if u.LockedUntil == nil {
		return false
	}

	return now.Before(*u.LockedUntil)
}

// CanAuthenticate reports whether the user's lifecycle state permits an
// authentication attempt at the supplied time.
//
// This does not verify a password, token, MFA challenge, role, or permission.
// Those responsibilities belong to the authentication and authorization
// domains.
func (u User) CanAuthenticate(now time.Time) bool {
	if !u.IsActive() {
		return false
	}

	if u.IsTemporarilyLocked(now) {
		return false
	}

	return true
}

// DisplayName returns the preferred human-readable name for the user.
//
// If for any reason the name fields are empty, email is used as a safe
// operational fallback.
func (u User) DisplayName() string {
	name := u.FullName()
	if name != "" {
		return name
	}

	return u.Email
}

// PublicUser is the API-safe representation of a user.
//
// Security-sensitive fields such as PasswordHash, failed-login information,
// and internal authentication state are deliberately excluded.
type PublicUser struct {
	ID identifiers.ID `json:"id"`

	Email string `json:"email"`

	FirstName string  `json:"first_name"`
	LastName  string  `json:"last_name"`
	Phone     *string `json:"phone,omitempty"`

	Status Status `json:"status"`

	EmailVerified bool `json:"email_verified"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	DeactivatedAt *time.Time `json:"deactivated_at,omitempty"`
}

// Public converts the internal user model into an API-safe representation.
func (u User) Public() PublicUser {
	return PublicUser{
		ID: u.ID,

		Email: u.Email,

		FirstName: u.FirstName,
		LastName:  u.LastName,
		Phone:     cloneStringPointer(u.Phone),

		Status: u.Status,

		EmailVerified: u.IsEmailVerified(),

		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,

		DeactivatedAt: cloneTimePointer(
			u.DeactivatedAt,
		),
	}
}

// NewUser contains the values required to create a new user.
//
// PasswordHash must already contain a securely generated password hash.
// Password hashing itself belongs to the authentication/security layer.
type NewUser struct {
	ID identifiers.ID

	Email        string
	PasswordHash string

	FirstName string
	LastName  string
	Phone     *string

	Status Status
}

// UpdateProfile contains mutable user profile fields.
//
// Account status, credentials, roles, permissions, and security-sensitive
// account operations deliberately use separate use cases.
type UpdateProfile struct {
	FirstName string
	LastName  string
	Phone     *string
}

// ListFilter contains criteria supported by the user repository.
//
// Pagination itself remains in the platform pagination package and will be
// supplied separately to repository list operations.
type ListFilter struct {
	Status *Status
	Search string

	IncludeDeactivated bool
	IncludeDeleted     bool
}

func cloneStringPointer(
	value *string,
) *string {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}

func cloneTimePointer(
	value *time.Time,
) *time.Time {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}
