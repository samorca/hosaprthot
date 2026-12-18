package auth

import (
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/platform/identifiers"
)

// SessionStatus represents the lifecycle state of an authenticated session.
type SessionStatus string

const (
	SessionActive  SessionStatus = "ACTIVE"
	SessionRevoked SessionStatus = "REVOKED"
	SessionExpired SessionStatus = "EXPIRED"
)

// Valid reports whether the session status is supported.
func (s SessionStatus) Valid() bool {
	switch s {
	case SessionActive,
		SessionRevoked,
		SessionExpired:
		return true
	default:
		return false
	}
}

// String returns the canonical session-status representation.
func (s SessionStatus) String() string {
	return string(s)
}

// ParseSessionStatus normalizes an external status value.
func ParseSessionStatus(
	value string,
) SessionStatus {
	return SessionStatus(
		strings.ToUpper(
			strings.TrimSpace(value),
		),
	)
}

// LoginInput contains credentials presented during password authentication.
//
// Password must exist only for the duration of the authentication operation.
// It must never be persisted, logged, included in audit records, or returned
// through an API response.
type LoginInput struct {
	Email    string
	Password string
}

// ClientInfo contains limited operational information associated with an
// authentication attempt or session.
//
// UserAgent and IPAddress are metadata, not authentication factors.
type ClientInfo struct {
	IPAddress *string
	UserAgent *string
}

// Session represents a server-recorded authenticated session.
//
// RefreshTokenHash stores only a one-way representation of the refresh token.
// The raw refresh token must never be persisted.
type Session struct {
	ID identifiers.ID

	UserID     identifiers.ID
	AuthMethod string
	PINVersion *time.Time

	RefreshTokenHash string

	Status SessionStatus

	CreatedAt time.Time
	ExpiresAt time.Time

	LastUsedAt *time.Time

	RevokedAt    *time.Time
	RevokeReason *string

	IPAddress *string
	UserAgent *string
}

// IsActive reports whether the session is usable at now.
func (s Session) IsActive(
	now time.Time,
) bool {
	if s.Status != SessionActive {
		return false
	}

	if s.RevokedAt != nil {
		return false
	}

	return now.Before(s.ExpiresAt)
}

// IsExpired reports whether the session has reached or passed its expiry time.
func (s Session) IsExpired(
	now time.Time,
) bool {
	return !now.Before(s.ExpiresAt)
}

// IsRevoked reports whether the session has been explicitly revoked.
func (s Session) IsRevoked() bool {
	return s.Status == SessionRevoked ||
		s.RevokedAt != nil
}

// Principal represents an authenticated application identity.
//
// This is the identity that authentication middleware will eventually attach
// to request context.
//
// Permissions are deliberately excluded here. Authorization middleware should
// resolve and enforce permissions separately.
type Principal struct {
	UserID identifiers.ID

	SessionID identifiers.ID

	AuthenticatedAt time.Time

	DisplayName string
	AuthMethod  string
}

// IsZero reports whether the principal is missing its required identity.
func (p Principal) IsZero() bool {
	return p.UserID.IsZero() ||
		p.SessionID.IsZero()
}

// TokenPair represents credentials issued after successful authentication or
// refresh.
//
// These values are intentionally transient and must never be written to logs.
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`

	TokenType string `json:"token_type"`

	AccessTokenExpiresAt  time.Time `json:"access_token_expires_at"`
	RefreshTokenExpiresAt time.Time `json:"refresh_token_expires_at"`
}

// LoginResult is returned after successful authentication.
type LoginResult struct {
	User AuthenticatedUser `json:"user"`

	Tokens TokenPair `json:"tokens"`
}

// AuthenticatedUser is the limited user representation returned by
// authentication endpoints.
//
// It deliberately excludes:
//
//   - password hash
//   - login failure counters
//   - lock timestamps
//   - internal authentication metadata
//   - account-wide roles and permissions
//
// The accessible-property projection includes effective property-scoped role
// and permission data for frontend presentation. APIs must resolve
// authorization independently on every request.
type AuthenticatedUser struct {
	ID identifiers.ID `json:"id"`

	Email string `json:"email"`

	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`

	Status string `json:"status"`

	Properties []AuthenticatedProperty `json:"properties,omitempty"`
}

// AuthenticatedProperty is a property the current user is authorized to
// access. Its role and permissions support frontend presentation only; the API
// still checks membership and permission on every property-scoped request.
type AuthenticatedProperty struct {
	ID          identifiers.ID `json:"id"`
	Name        string         `json:"name"`
	Timezone    string         `json:"timezone"`
	Role        string         `json:"role,omitempty"`
	Permissions []string       `json:"permissions"`
}

// RefreshInput contains the credential needed to rotate or refresh a session.
//
// The raw token is transient and must never be stored directly.
type RefreshInput struct {
	RefreshToken string
}

// RefreshResult contains newly issued credentials after a successful token
// refresh or rotation.
type RefreshResult struct {
	Tokens TokenPair `json:"tokens"`
}

// LogoutInput identifies the session being terminated.
type LogoutInput struct {
	SessionID identifiers.ID
}

// RevokeSessionInput describes an administrative or security-driven session
// revocation.
type RevokeSessionInput struct {
	SessionID identifiers.ID
	Reason    string
}

// NewSession contains values required when persisting an authenticated session.
type NewSession struct {
	ID identifiers.ID

	UserID identifiers.ID

	RefreshTokenHash string

	CreatedAt time.Time
	ExpiresAt time.Time

	IPAddress *string
	UserAgent *string
}

// SessionListFilter supports future administrative session management.
//
// A user can have multiple sessions across different browsers or devices.
type SessionListFilter struct {
	UserID *identifiers.ID

	Status *SessionStatus

	IncludeExpired bool
	IncludeRevoked bool
}

// PasswordChangeInput represents an authenticated password-change operation.
//
// CurrentPassword and NewPassword are transient.
//
// Neither value may be persisted or logged.
type PasswordChangeInput struct {
	UserID identifiers.ID

	CurrentPassword string
	NewPassword     string
}

// PasswordResetRequest represents the first stage of password recovery.
//
// The public response to this operation should not reveal whether the email
// address belongs to an existing account.
type PasswordResetRequest struct {
	Email string
}

// PasswordResetInput contains a reset credential and replacement password.
//
// Both are security-sensitive transient values.
type PasswordResetInput struct {
	Token       string
	NewPassword string
}

// NormalizeClientInfo returns defensive, trimmed client metadata.
//
// Empty values become nil so the database can persist NULL instead of empty
// strings.
func NormalizeClientInfo(
	info ClientInfo,
) ClientInfo {
	return ClientInfo{
		IPAddress: normalizeOptional(
			info.IPAddress,
		),
		UserAgent: normalizeOptional(
			info.UserAgent,
		),
	}
}

func normalizeOptional(
	value *string,
) *string {
	if value == nil {
		return nil
	}

	normalized := strings.TrimSpace(
		*value,
	)

	if normalized == "" {
		return nil
	}

	return &normalized
}
