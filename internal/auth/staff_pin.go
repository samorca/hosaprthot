package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/samorca/gcirh/internal/platform/database"
	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

var employeeIDPattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9._-]{0,99}$`)
var pinPattern = regexp.MustCompile(`^[0-9]{8,12}$`)

func pinHasher() (*Argon2Hasher, error) {
	return NewArgon2Hasher(DefaultArgon2Params(), PasswordPolicy{MinLength: 8, MaxLength: 12})
}

// pinEligible fails closed for users with organization-wide or privileged roles.
func (s *Service) pinEligible(ctx context.Context, db database.Querier, userID string, version *time.Time) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1 FROM staff_pin_credentials c
			JOIN staff_profiles sp ON sp.user_id = c.user_id AND sp.organization_id = c.organization_id
			JOIN organizations o ON o.id = c.organization_id
			WHERE c.user_id = $1 AND sp.employment_status = 'ACTIVE'
			  AND upper(trim(sp.employee_number)) = c.employee_number
			  AND ($2::timestamptz IS NULL OR c.updated_at = $2)
			  AND o.status = 'ACTIVE' AND o.deactivated_at IS NULL AND o.deleted_at IS NULL
			  AND EXISTS (
				SELECT 1 FROM property_memberships pm
				JOIN organization_properties op ON op.property_id = pm.property_id
				JOIN properties p ON p.id = pm.property_id
				WHERE pm.user_id = c.user_id AND op.organization_id = c.organization_id
				  AND p.status = 'ACTIVE' AND p.deactivated_at IS NULL AND p.deleted_at IS NULL
			  )
		)
		AND NOT EXISTS (SELECT 1 FROM organization_memberships WHERE user_id = $1)
		AND NOT EXISTS (
			SELECT 1 FROM property_memberships
			WHERE user_id = $1 AND role NOT IN ('RECEPTIONIST', 'HOUSEKEEPER', 'MAINTENANCE_STAFF', 'PROPERTY_STAFF')
		)
		AND NOT EXISTS (
			SELECT 1 FROM user_roles ur JOIN roles r ON r.id = ur.role_id
			WHERE ur.user_id = $1 AND lower(r.name) NOT IN ('receptionist', 'housekeeping', 'maintenance')
		)`
	var eligible bool
	if err := db.QueryRow(ctx, query, userID, version).Scan(&eligible); err != nil {
		return false, apperrors.Internal(err).WithOperation("auth.staff_pin.eligibility")
	}
	return eligible, nil
}

func (s *Service) SetStaffPIN(ctx context.Context, userID identifiers.ID, employeeID, password, pin string) error {
	employeeID = strings.ToUpper(strings.TrimSpace(employeeID))
	if !employeeIDPattern.MatchString(employeeID) {
		return apperrors.InvalidArgument("Enter the employee ID assigned in your staff profile.")
	}
	if !pinPattern.MatchString(pin) {
		return apperrors.InvalidArgument("PIN must contain 8 to 12 digits.")
	}
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	matches, err := s.passwordHasher.Verify(password, user.PasswordHash)
	if err != nil {
		return apperrors.Internal(err).WithOperation("auth.staff_pin.verify_password")
	}
	if !matches {
		if err := s.recordFailedLogin(ctx, user, s.now()); err != nil {
			return err
		}
		return apperrors.InvalidArgument("Current password is incorrect.")
	}
	if !user.CanAuthenticate(s.now()) {
		return ErrInvalidCredentials()
	}
	// Disallow organization-level and managerial accounts before creating a credential.
	var organizationID string
	err = s.db.QueryRow(ctx, `
		SELECT sp.organization_id FROM staff_profiles sp
		JOIN organizations o ON o.id = sp.organization_id
		WHERE sp.user_id = $1 AND upper(trim(sp.employee_number)) = $2
		  AND sp.employment_status = 'ACTIVE'
		  AND o.status = 'ACTIVE' AND o.deactivated_at IS NULL AND o.deleted_at IS NULL
		  AND NOT EXISTS (SELECT 1 FROM organization_memberships WHERE user_id = $1)
		  AND EXISTS (SELECT 1 FROM property_memberships pm
			JOIN organization_properties op ON op.property_id = pm.property_id
			JOIN properties p ON p.id = pm.property_id
			WHERE pm.user_id = $1 AND op.organization_id = sp.organization_id
			  AND p.status = 'ACTIVE' AND p.deactivated_at IS NULL AND p.deleted_at IS NULL)
		  AND NOT EXISTS (SELECT 1 FROM property_memberships WHERE user_id = $1
			AND role NOT IN ('RECEPTIONIST', 'HOUSEKEEPER', 'MAINTENANCE_STAFF', 'PROPERTY_STAFF'))
		  AND NOT EXISTS (SELECT 1 FROM user_roles ur JOIN roles r ON r.id = ur.role_id
			WHERE ur.user_id = $1 AND lower(r.name) NOT IN ('receptionist', 'housekeeping', 'maintenance'))
		ORDER BY sp.organization_id LIMIT 1`, userID.String(), employeeID).Scan(&organizationID)
	if errors.Is(err, pgx.ErrNoRows) {
		return apperrors.InvalidArgument("PIN sign-in requires an active staff profile, an employee ID and an operational staff role.")
	}
	if err != nil {
		return apperrors.Internal(err).WithOperation("auth.staff_pin.profile")
	}
	hasher, err := pinHasher()
	if err != nil {
		return apperrors.Internal(err)
	}
	hash, err := hasher.Hash(pin)
	if err != nil {
		return err
	}
	beginner, ok := s.db.(database.Beginner)
	if !ok {
		return apperrors.Internal(fmt.Errorf("transaction support is required for PIN setup"))
	}
	tx, err := beginner.Begin(ctx)
	if err != nil {
		return apperrors.Internal(err).WithOperation("auth.staff_pin.setup_begin")
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `
		INSERT INTO staff_pin_credentials (user_id, organization_id, employee_number, pin_hash)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id) DO UPDATE SET organization_id = EXCLUDED.organization_id,
			employee_number = EXCLUDED.employee_number, pin_hash = EXCLUDED.pin_hash,
			failed_attempts = 0, locked_until = NULL, updated_at = now()`,
		userID.String(), organizationID, employeeID, hash)
	if database.HasSQLState(err, database.SQLStateUniqueViolation) {
		return apperrors.InvalidArgument("This employee ID is already in use for PIN sign-in. Contact your manager.")
	}
	if err != nil {
		return apperrors.Internal(err).WithOperation("auth.staff_pin.set")
	}
	_, err = tx.Exec(ctx, `UPDATE auth_sessions SET status = 'REVOKED', revoked_at = now(),
		revoke_reason = 'staff PIN changed' WHERE user_id = $1 AND auth_method = 'STAFF_PIN' AND status = 'ACTIVE'`, userID.String())
	if err != nil {
		return apperrors.Internal(err).WithOperation("auth.staff_pin.revoke_sessions")
	}
	if err := tx.Commit(ctx); err != nil {
		return apperrors.Internal(err).WithOperation("auth.staff_pin.setup_commit")
	}
	return nil
}

func (s *Service) LoginStaffPIN(ctx context.Context, employeeID, pin string, client ClientInfo) (*LoginResult, error) {
	employeeID = strings.ToUpper(strings.TrimSpace(employeeID))
	if !employeeIDPattern.MatchString(employeeID) || !pinPattern.MatchString(pin) {
		return nil, ErrInvalidCredentials()
	}
	client = NormalizeClientInfo(client)
	ip := "unknown"
	if client.IPAddress != nil {
		ip = *client.IPAddress
	}
	key := sha256.Sum256([]byte(ip))
	var attempts int
	err := s.db.QueryRow(ctx, `
		INSERT INTO staff_pin_rate_limits (client_key, window_started_at, attempts)
		VALUES ($1, now(), 1)
		ON CONFLICT (client_key) DO UPDATE SET
		  attempts = CASE WHEN staff_pin_rate_limits.window_started_at <= now() - interval '15 minutes'
			THEN 1 ELSE staff_pin_rate_limits.attempts + 1 END,
		  window_started_at = CASE WHEN staff_pin_rate_limits.window_started_at <= now() - interval '15 minutes'
			THEN now() ELSE staff_pin_rate_limits.window_started_at END
		RETURNING attempts`, hex.EncodeToString(key[:])).Scan(&attempts)
	if err != nil {
		return nil, apperrors.Internal(err).WithOperation("auth.staff_pin.rate_limit")
	}
	if attempts > 120 {
		return nil, apperrors.RateLimited("Too many sign-in attempts. Please wait and try again.")
	}
	beginner, ok := s.db.(database.Beginner)
	if !ok {
		return nil, apperrors.Internal(fmt.Errorf("transaction support is required for PIN login"))
	}
	tx, err := beginner.Begin(ctx)
	if err != nil {
		return nil, apperrors.Internal(err).WithOperation("auth.staff_pin.begin")
	}
	defer tx.Rollback(ctx)
	var userID, hash string
	var lockedUntil *time.Time
	var pinVersion time.Time
	err = tx.QueryRow(ctx, `SELECT user_id, pin_hash, locked_until, updated_at FROM staff_pin_credentials
		WHERE employee_number = $1 FOR UPDATE`, employeeID).Scan(&userID, &hash, &lockedUntil, &pinVersion)
	if errors.Is(err, pgx.ErrNoRows) {
		hasher, hashErr := pinHasher()
		if hashErr != nil {
			return nil, apperrors.Internal(hashErr)
		}
		if _, hashErr = hasher.Hash(pin); hashErr != nil {
			return nil, apperrors.Internal(hashErr).WithOperation("auth.staff_pin.dummy_hash")
		}
		return nil, ErrInvalidCredentials()
	}
	if err != nil {
		return nil, apperrors.Internal(err).WithOperation("auth.staff_pin.lookup")
	}
	hasher, err := pinHasher()
	if err != nil {
		return nil, apperrors.Internal(err)
	}
	matches, err := hasher.Verify(pin, hash)
	if err != nil {
		return nil, apperrors.Internal(err).WithOperation("auth.staff_pin.verify")
	}
	if lockedUntil != nil && lockedUntil.After(s.now()) {
		return nil, ErrInvalidCredentials()
	}
	if !matches {
		_, err = tx.Exec(ctx, `UPDATE staff_pin_credentials SET
			failed_attempts = CASE WHEN locked_until IS NOT NULL AND locked_until <= now() THEN 1 ELSE failed_attempts + 1 END,
			locked_until = CASE WHEN (CASE WHEN locked_until IS NOT NULL AND locked_until <= now() THEN 1 ELSE failed_attempts + 1 END) >= 5
				THEN now() + interval '15 minutes' ELSE NULL END WHERE user_id = $1`, userID)
		if err != nil {
			return nil, apperrors.Internal(err).WithOperation("auth.staff_pin.failure")
		}
		if err := tx.Commit(ctx); err != nil {
			return nil, apperrors.Internal(err).WithOperation("auth.staff_pin.failure_commit")
		}
		return nil, ErrInvalidCredentials()
	}
	eligible, err := s.pinEligible(ctx, tx, userID, &pinVersion)
	if err != nil {
		return nil, err
	}
	if !eligible {
		return nil, ErrInvalidCredentials()
	}
	id, err := identifiers.Parse(userID)
	if err != nil {
		return nil, apperrors.Internal(err)
	}
	user, err := s.users.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !user.CanAuthenticate(s.now()) {
		return nil, ErrInvalidCredentials()
	}
	if _, err := tx.Exec(ctx, `UPDATE staff_pin_credentials SET failed_attempts = 0, locked_until = NULL WHERE user_id = $1`, userID); err != nil {
		return nil, apperrors.Internal(err).WithOperation("auth.staff_pin.reset_failures")
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, apperrors.Internal(err).WithOperation("auth.staff_pin.commit")
	}
	return s.createLoginSession(ctx, user, client, "STAFF_PIN", &pinVersion, s.now())
}
