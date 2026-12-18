package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
	"github.com/samorca/gcirh/internal/users"
)

const (
	defaultMaximumLoginFailures = 5
	defaultLoginLockDuration    = 15 * time.Minute
)

// Clock returns the current time.
//
// Injecting time keeps expiry and lockout behavior deterministic in tests.
type Clock func() time.Time

// IDGenerator creates internal session identifiers.
type IDGenerator func() (identifiers.ID, error)

// ServiceConfig contains dependencies required by the authentication service.
type ServiceConfig struct {
	Repository Repository
	Database   database.Querier

	Users *users.Service

	PasswordHasher PasswordHasher
	TokenManager   TokenManager

	Clock       Clock
	IDGenerator IDGenerator

	MaximumLoginFailures int
	LoginLockDuration    time.Duration
}

// Service implements authentication and session-management workflows.
type Service struct {
	repository Repository
	db         database.Querier

	users *users.Service

	passwordHasher PasswordHasher
	tokenManager   TokenManager

	clock      Clock
	generateID IDGenerator

	maximumLoginFailures int
	loginLockDuration    time.Duration
}

// NewService creates the authentication service.
func NewService(
	cfg ServiceConfig,
) (*Service, error) {
	if cfg.Repository == nil {
		return nil, errors.New(
			"auth repository must not be nil",
		)
	}

	if cfg.Database == nil {
		return nil, errors.New(
			"auth database must not be nil",
		)
	}

	if cfg.Users == nil {
		return nil, errors.New(
			"users service must not be nil",
		)
	}

	if cfg.PasswordHasher == nil {
		return nil, errors.New(
			"password hasher must not be nil",
		)
	}

	if cfg.TokenManager == nil {
		return nil, errors.New(
			"token manager must not be nil",
		)
	}

	clock := cfg.Clock
	if clock == nil {
		clock = time.Now
	}

	generateID := cfg.IDGenerator
	if generateID == nil {
		generateID = identifiers.New
	}

	maximumLoginFailures := cfg.MaximumLoginFailures
	if maximumLoginFailures <= 0 {
		maximumLoginFailures = defaultMaximumLoginFailures
	}

	loginLockDuration := cfg.LoginLockDuration
	if loginLockDuration <= 0 {
		loginLockDuration = defaultLoginLockDuration
	}

	return &Service{
		repository: cfg.Repository,
		db:         cfg.Database,

		users: cfg.Users,

		passwordHasher: cfg.PasswordHasher,
		tokenManager:   cfg.TokenManager,

		clock:      clock,
		generateID: generateID,

		maximumLoginFailures: maximumLoginFailures,
		loginLockDuration:    loginLockDuration,
	}, nil
}

// Login authenticates a user and creates a new persistent session.
//
// Public authentication failures are deliberately collapsed into the same
// invalid-credentials response, preventing callers from learning whether:
//
//   - the email exists
//   - the password was wrong
//   - the account is inactive
//   - the account is locked
func (s *Service) Login(
	ctx context.Context,
	input LoginInput,
	client ClientInfo,
) (*LoginResult, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	email := normalizeEmail(input.Email)

	if email == "" || input.Password == "" {
		return nil, ErrInvalidCredentials()
	}

	user, err := s.users.GetByEmail(
		ctx,
		email,
	)
	if err != nil {
		if isExpectedAuthenticationLookupError(err) {
			return nil, ErrInvalidCredentials()
		}

		return nil, err
	}

	now := s.now()

	// Verify the password even when the account cannot authenticate. This helps
	// avoid unnecessarily different handling paths for existing accounts.
	passwordMatches, verifyErr := s.passwordHasher.Verify(
		input.Password,
		user.PasswordHash,
	)
	if verifyErr != nil {
		return nil, apperrors.Internal(
			verifyErr,
		).WithOperation(
			"auth.password.verify",
		)
	}

	if !passwordMatches {
		if recordErr := s.recordFailedLogin(
			ctx,
			user,
			now,
		); recordErr != nil {
			return nil, recordErr
		}

		return nil, ErrInvalidCredentials()
	}

	if !user.CanAuthenticate(now) {
		return nil, ErrInvalidCredentials()
	}

	// Transparently upgrade older password hashes after a successful login.
	if s.passwordHasher.NeedsRehash(
		user.PasswordHash,
	) {
		newHash, hashErr := s.passwordHasher.Hash(
			input.Password,
		)
		if hashErr != nil {
			return nil, hashErr
		}

		if updateErr := s.users.SetPasswordHash(
			ctx,
			user.ID,
			newHash,
		); updateErr != nil {
			return nil, updateErr
		}
	}

	return s.createLoginSession(ctx, user, client, "PASSWORD", nil, now)
}

func (s *Service) createLoginSession(ctx context.Context, user *users.User, client ClientInfo, method string, pinVersion *time.Time, now time.Time) (*LoginResult, error) {
	sessionID, err := s.generateID()
	if err != nil {
		return nil, ErrTokenGeneration(err)
	}
	issued, err := s.tokenManager.Issue(user.ID, sessionID, now)
	if err != nil {
		return nil, err
	}
	client = NormalizeClientInfo(client)
	session := &Session{
		ID: sessionID, UserID: user.ID, AuthMethod: method, PINVersion: pinVersion,
		RefreshTokenHash: issued.RefreshTokenHash, Status: SessionActive,
		CreatedAt: now, ExpiresAt: issued.Tokens.RefreshTokenExpiresAt,
		IPAddress: cloneOptionalString(client.IPAddress),
		UserAgent: cloneOptionalString(client.UserAgent),
	}
	if err := s.repository.CreateSession(ctx, s.db, session); err != nil {
		return nil, err
	}
	if err := s.users.RecordSuccessfulLogin(ctx, user.ID, client.IPAddress); err != nil {
		revokeErr := s.repository.RevokeSession(ctx, s.db, sessionID, now, "login finalization failed")
		if revokeErr != nil {
			return nil, apperrors.Internal(errors.Join(err, revokeErr)).WithOperation("auth.login.revoke_failed_session")
		}
		if errors.Is(err, users.ErrLoginStateChanged) {
			return nil, ErrInvalidCredentials()
		}
		return nil, err
	}
	return &LoginResult{User: authenticatedUserFromUser(user), Tokens: issued.Tokens}, nil
}

// ListUserProperties returns active properties explicitly assigned to a user.
func (s *Service) ListUserProperties(
	ctx context.Context,
	userID identifiers.ID,
) ([]AuthenticatedProperty, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}
	if userID.IsZero() {
		return nil, ErrAuthenticationRequired()
	}

	const query = `
		SELECT p.id, p.name, p.timezone,
			COALESCE(
				(
					SELECT pm.role
					FROM property_memberships pm
					WHERE pm.user_id = $1 AND pm.property_id = p.id
				),
				(
					SELECT om.role
					FROM organization_properties op
					JOIN organization_memberships om
						ON om.organization_id = op.organization_id
					WHERE op.property_id = p.id AND om.user_id = $1
					LIMIT 1
				),
				(
					SELECT r.name
					FROM user_roles ur
					JOIN roles r ON r.id = ur.role_id
					WHERE ur.user_id = $1
					ORDER BY r.name
					LIMIT 1
				)
			) AS role,
			ARRAY(
				SELECT DISTINCT effective.code
				FROM (
					SELECT perm.code
					FROM property_memberships pm
					JOIN scoped_role_permissions srp ON srp.role_code = pm.role
					JOIN permissions perm ON perm.id = srp.permission_id
					WHERE pm.user_id = $1 AND pm.property_id = p.id
					UNION
					SELECT perm.code
					FROM organization_properties op
					JOIN organization_memberships om
						ON om.organization_id = op.organization_id
					JOIN scoped_role_permissions srp ON srp.role_code = om.role
					JOIN permissions perm ON perm.id = srp.permission_id
					JOIN organizations o ON o.id = op.organization_id
					WHERE op.property_id = p.id AND om.user_id = $1
						AND o.status = 'ACTIVE'
						AND o.deactivated_at IS NULL
						AND o.deleted_at IS NULL
					UNION
					SELECT perm.code
					FROM user_roles ur
					JOIN role_permissions rp ON rp.role_id = ur.role_id
					JOIN permissions perm ON perm.id = rp.permission_id
					WHERE ur.user_id = $1
				) effective
				ORDER BY effective.code
			) AS permissions
		FROM properties p
		WHERE p.status = 'ACTIVE'
		  AND p.deactivated_at IS NULL
		  AND p.deleted_at IS NULL
		  AND (
				EXISTS (
					SELECT 1
					FROM property_memberships pm
					JOIN scoped_role_permissions srp ON srp.role_code = pm.role
					JOIN permissions perm ON perm.id = srp.permission_id
					WHERE pm.user_id = $1
						AND pm.property_id = p.id
						AND perm.code = 'property.read'
				)
				OR EXISTS (
					SELECT 1
					FROM organization_properties op
					JOIN organization_memberships om
						ON om.organization_id = op.organization_id
					JOIN scoped_role_permissions srp ON srp.role_code = om.role
					JOIN permissions perm ON perm.id = srp.permission_id
					JOIN organizations o ON o.id = op.organization_id
					WHERE op.property_id = p.id
						AND om.user_id = $1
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
					WHERE ur.user_id = $1
						AND perm.code = 'organization.create'
				)
		  )
		ORDER BY p.name, p.id
	`

	rows, err := s.db.Query(
		ctx,
		query,
		userID.String(),
	)
	if err != nil {
		return nil, apperrors.Internal(err).WithOperation(
			"auth.properties.list",
		)
	}
	defer rows.Close()

	properties := make([]AuthenticatedProperty, 0)
	for rows.Next() {
		var rawID string
		var name string
		var timezone string
		var role *string
		var permissions []string
		if err := rows.Scan(&rawID, &name, &timezone, &role, &permissions); err != nil {
			return nil, apperrors.Internal(err).WithOperation(
				"auth.properties.scan",
			)
		}

		id, err := identifiers.Parse(rawID)
		if err != nil {
			return nil, apperrors.Internal(err).WithOperation(
				"auth.properties.identifier",
			)
		}

		property := AuthenticatedProperty{
			ID:          id,
			Name:        name,
			Timezone:    timezone,
			Permissions: permissions,
		}
		if role != nil {
			property.Role = *role
		}
		properties = append(properties, property)
	}
	if err := rows.Err(); err != nil {
		return nil, apperrors.Internal(err).WithOperation(
			"auth.properties.iterate",
		)
	}

	return properties, nil
}

// Refresh validates an opaque refresh token and atomically rotates its stored
// hash before returning newly issued credentials.
func (s *Service) Refresh(
	ctx context.Context,
	input RefreshInput,
) (*RefreshResult, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	currentHash, err := s.tokenManager.HashRefreshToken(
		input.RefreshToken,
	)
	if err != nil {
		return nil, ErrInvalidRefreshToken()
	}

	session, err := s.repository.GetSessionByRefreshTokenHash(
		ctx,
		s.db,
		currentHash,
	)
	if err != nil {
		if isAuthenticationError(err) {
			return nil, ErrInvalidRefreshToken()
		}

		return nil, err
	}

	now := s.now()

	if session.IsRevoked() {
		return nil, ErrInvalidRefreshToken()
	}

	if session.IsExpired(now) ||
		session.Status == SessionExpired {
		return nil, ErrRefreshTokenExpired()
	}

	if !session.IsActive(now) {
		return nil, ErrInvalidRefreshToken()
	}

	user, err := s.users.GetByID(
		ctx,
		session.UserID,
	)
	if err != nil {
		if isExpectedAuthenticationLookupError(err) {
			return nil, ErrInvalidRefreshToken()
		}

		return nil, err
	}

	if !user.CanAuthenticate(now) {
		return nil, ErrInvalidRefreshToken()
	}

	if session.AuthMethod == "STAFF_PIN" {
		eligible, err := s.pinEligible(ctx, s.db, user.ID.String(), session.PINVersion)
		if err != nil {
			return nil, err
		}
		if !eligible {
			return nil, ErrInvalidRefreshToken()
		}
	}

	issued, err := s.tokenManager.Issue(
		user.ID,
		session.ID,
		now,
	)
	if err != nil {
		return nil, err
	}

	if err := s.repository.RotateRefreshToken(
		ctx,
		s.db,
		session.ID,
		currentHash,
		issued.RefreshTokenHash,
		issued.Tokens.RefreshTokenExpiresAt,
		now,
	); err != nil {
		if isAuthenticationError(err) {
			return nil, ErrInvalidRefreshToken()
		}

		return nil, err
	}

	return &RefreshResult{
		Tokens: issued.Tokens,
	}, nil
}

// Authenticate verifies an access token and confirms that its session and user
// remain eligible for authentication.
func (s *Service) Authenticate(
	ctx context.Context,
	accessToken string,
) (Principal, error) {
	if err := s.ensureReady(); err != nil {
		return Principal{}, err
	}

	principal, err := s.tokenManager.VerifyAccessToken(
		accessToken,
	)
	if err != nil {
		return Principal{}, err
	}

	now := s.now()

	session, err := s.repository.GetSessionByID(
		ctx,
		s.db,
		principal.SessionID,
	)
	if err != nil {
		if isExpectedAuthenticationLookupError(err) ||
			isAuthenticationError(err) {
			return Principal{}, ErrInvalidAccessToken()
		}

		return Principal{}, err
	}

	if session.UserID != principal.UserID {
		return Principal{}, ErrInvalidAccessToken()
	}

	if session.IsRevoked() {
		return Principal{}, ErrSessionRevoked(
			session.ID,
		)
	}

	if session.IsExpired(now) ||
		session.Status == SessionExpired {
		return Principal{}, ErrSessionExpired(
			session.ID,
		)
	}

	if !session.IsActive(now) {
		return Principal{}, ErrSessionUnavailable(
			session.ID,
		)
	}

	user, err := s.users.GetByID(
		ctx,
		principal.UserID,
	)
	if err != nil {
		if isExpectedAuthenticationLookupError(err) {
			return Principal{}, ErrInvalidAccessToken()
		}

		return Principal{}, err
	}

	if !user.CanAuthenticate(now) {
		return Principal{}, ErrInvalidAccessToken()
	}

	if session.AuthMethod == "STAFF_PIN" {
		eligible, err := s.pinEligible(ctx, s.db, user.ID.String(), session.PINVersion)
		if err != nil {
			return Principal{}, err
		}
		if !eligible {
			return Principal{}, ErrInvalidAccessToken()
		}
	}

	if err := s.repository.TouchSession(
		ctx,
		s.db,
		session.ID,
		now,
	); err != nil {
		return Principal{}, err
	}

	principal.DisplayName = strings.TrimSpace(
		user.FirstName + " " + user.LastName,
	)
	principal.AuthMethod = session.AuthMethod
	if principal.DisplayName == "" {
		principal.DisplayName = user.Email
	}

	return principal, nil
}

// Logout revokes the authenticated session.
//
// Logout is idempotent because repository revocation is idempotent.
func (s *Service) Logout(
	ctx context.Context,
	input LogoutInput,
) error {
	if err := s.ensureReady(); err != nil {
		return err
	}

	if input.SessionID.IsZero() {
		return ErrAuthenticationRequired()
	}

	return s.repository.RevokeSession(
		ctx,
		s.db,
		input.SessionID,
		s.now(),
		"user logout",
	)
}

// RevokeSession revokes one session for an administrative or security reason.
func (s *Service) RevokeSession(
	ctx context.Context,
	input RevokeSessionInput,
) error {
	if err := s.ensureReady(); err != nil {
		return err
	}

	if input.SessionID.IsZero() {
		return ErrSessionNotFound(
			input.SessionID,
		)
	}

	return s.repository.RevokeSession(
		ctx,
		s.db,
		input.SessionID,
		s.now(),
		normalizeReasonText(
			input.Reason,
			"administrative revocation",
		),
	)
}

// RevokeAllUserSessions invalidates every session belonging to a user.
func (s *Service) RevokeAllUserSessions(
	ctx context.Context,
	userID identifiers.ID,
	reason string,
) (int64, error) {
	if err := s.ensureReady(); err != nil {
		return 0, err
	}

	if userID.IsZero() {
		return 0, errors.New(
			"user identifier must not be empty",
		)
	}

	return s.repository.RevokeAllUserSessions(
		ctx,
		s.db,
		userID,
		s.now(),
		normalizeReasonText(
			reason,
			"all user sessions revoked",
		),
	)
}

// RevokeOtherUserSessions invalidates all sessions except the caller's current
// authenticated session.
func (s *Service) RevokeOtherUserSessions(
	ctx context.Context,
	principal Principal,
	reason string,
) (int64, error) {
	if err := s.ensureReady(); err != nil {
		return 0, err
	}

	if principal.IsZero() {
		return 0, ErrAuthenticationRequired()
	}

	return s.repository.RevokeOtherUserSessions(
		ctx,
		s.db,
		principal.UserID,
		principal.SessionID,
		s.now(),
		normalizeReasonText(
			reason,
			"other user sessions revoked",
		),
	)
}

// ListSessions returns session records for administrative/session-management
// workflows.
//
// Callers must never serialize Session directly because it contains
// RefreshTokenHash.
func (s *Service) ListSessions(
	ctx context.Context,
	filter SessionListFilter,
	page pagination.Params,
) ([]Session, pagination.Meta, error) {
	if err := s.ensureReady(); err != nil {
		return nil, pagination.Meta{}, err
	}

	if filter.Status != nil &&
		!filter.Status.Valid() {
		return nil, pagination.Meta{},
			apperrors.ValidationFailed(
				"session filter contains invalid fields",
				map[string]any{
					"status": "contains an unsupported value",
				},
			).WithOperation(
				operationSessionList,
			)
	}

	sessions, total, err := s.repository.ListSessions(
		ctx,
		s.db,
		filter,
		page,
		s.now(),
	)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	return sessions, pagination.NewMeta(
		page,
		total,
	), nil
}

// ChangePassword verifies the current password, validates and hashes the new
// password, persists it, and revokes all authenticated sessions.
//
// A future re-authentication policy can choose whether to preserve the current
// session after this operation.
func (s *Service) ChangePassword(
	ctx context.Context,
	input PasswordChangeInput,
) error {
	if err := s.ensureReady(); err != nil {
		return err
	}

	if input.UserID.IsZero() {
		return ErrAuthenticationRequired()
	}

	if strings.TrimSpace(input.CurrentPassword) == "" {
		return ErrPasswordMismatch()
	}

	user, err := s.users.GetByID(
		ctx,
		input.UserID,
	)
	if err != nil {
		return err
	}

	now := s.now()

	if !user.CanAuthenticate(now) {
		return ErrAccountUnavailable()
	}

	matches, err := s.passwordHasher.Verify(
		input.CurrentPassword,
		user.PasswordHash,
	)
	if err != nil {
		return apperrors.Internal(
			err,
		).WithOperation(
			"auth.password.verify",
		)
	}

	if !matches {
		return ErrPasswordMismatch()
	}

	newHash, err := s.passwordHasher.Hash(
		input.NewPassword,
	)
	if err != nil {
		return err
	}

	// Avoid replacing the password with the same credential.
	reusesCurrentPassword, err := s.passwordHasher.Verify(
		input.NewPassword,
		user.PasswordHash,
	)
	if err != nil {
		return apperrors.Internal(
			err,
		).WithOperation(
			"auth.password.reuse_check",
		)
	}

	if reusesCurrentPassword {
		return ErrPasswordReuse()
	}

	if _, err := s.db.Exec(ctx, `DELETE FROM staff_pin_credentials WHERE user_id = $1`, user.ID.String()); err != nil {
		return apperrors.Internal(err).WithOperation("auth.password.disable_pin")
	}

	if err := s.users.SetPasswordHash(
		ctx,
		user.ID,
		newHash,
	); err != nil {
		return err
	}

	_, err = s.repository.RevokeAllUserSessions(
		ctx,
		s.db,
		user.ID,
		now,
		"password changed",
	)

	return err
}

// MarkExpiredSessions updates elapsed active sessions.
func (s *Service) MarkExpiredSessions(
	ctx context.Context,
) (int64, error) {
	if err := s.ensureReady(); err != nil {
		return 0, err
	}

	return s.repository.MarkExpired(
		ctx,
		s.db,
		s.now(),
	)
}

// DeleteExpiredSessions removes expired sessions older than the supplied
// retention boundary.
func (s *Service) DeleteExpiredSessions(
	ctx context.Context,
	olderThan time.Time,
) (int64, error) {
	if err := s.ensureReady(); err != nil {
		return 0, err
	}

	if olderThan.IsZero() {
		return 0, errors.New(
			"expired-session retention boundary must not be zero",
		)
	}

	return s.repository.DeleteExpiredSessions(
		ctx,
		s.db,
		olderThan.UTC(),
	)
}

func (s *Service) recordFailedLogin(
	ctx context.Context,
	user *users.User,
	now time.Time,
) error {
	if user == nil {
		return nil
	}

	return s.users.RecordFailedLogin(
		ctx,
		user.ID,
		s.maximumLoginFailures,
		now.Add(s.loginLockDuration),
	)
}

func (s *Service) ensureReady() error {
	if s == nil {
		return errors.New(
			"auth service is not initialized",
		)
	}

	if s.repository == nil {
		return errors.New(
			"auth repository is not initialized",
		)
	}

	if s.db == nil {
		return errors.New(
			"auth database is not initialized",
		)
	}

	if s.users == nil {
		return errors.New(
			"users service is not initialized",
		)
	}

	if s.passwordHasher == nil {
		return errors.New(
			"password hasher is not initialized",
		)
	}

	if s.tokenManager == nil {
		return errors.New(
			"token manager is not initialized",
		)
	}

	if s.clock == nil {
		return errors.New(
			"auth clock is not initialized",
		)
	}

	if s.generateID == nil {
		return errors.New(
			"auth identifier generator is not initialized",
		)
	}

	return nil
}

func (s *Service) now() time.Time {
	return s.clock().UTC()
}

func authenticatedUserFromUser(
	user *users.User,
) AuthenticatedUser {
	if user == nil {
		return AuthenticatedUser{}
	}

	return AuthenticatedUser{
		ID: user.ID,

		Email: user.Email,

		FirstName: user.FirstName,
		LastName:  user.LastName,

		Status: user.Status.String(),
	}
}

func isExpectedAuthenticationLookupError(
	err error,
) bool {
	return apperrors.IsCode(
		err,
		apperrors.CodeNotFound,
	)
}

func isAuthenticationError(
	err error,
) bool {
	code := apperrors.CodeOf(err)

	return code == apperrors.CodeUnauthenticated ||
		code == apperrors.CodeNotFound
}

func normalizeEmail(
	value string,
) string {
	return strings.ToLower(
		strings.TrimSpace(value),
	)
}

func normalizeReasonText(
	value string,
	fallback string,
) string {
	value = strings.TrimSpace(value)

	if value == "" {
		return fallback
	}

	return value
}

func cloneOptionalString(
	value *string,
) *string {
	if value == nil {
		return nil
	}

	clone := *value

	return &clone
}
