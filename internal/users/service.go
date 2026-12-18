package users

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

// Clock returns the current time.
//
// Injecting time keeps user lifecycle behavior deterministic in tests.
type Clock func() time.Time

// IDGenerator creates internal user identifiers.
type IDGenerator func() (identifiers.ID, error)

var ErrLoginStateChanged = errors.New("user cannot authenticate in current account state")

// Service contains users-domain business operations.
type Service struct {
	repository Repository
	db         database.Querier
	clock      Clock
	generateID IDGenerator
}

// ServiceConfig contains dependencies required by Service.
type ServiceConfig struct {
	Repository  Repository
	Database    database.Querier
	Clock       Clock
	IDGenerator IDGenerator
}

// NewService creates the users service.
func NewService(
	cfg ServiceConfig,
) (*Service, error) {
	if cfg.Repository == nil {
		return nil, errors.New(
			"users repository must not be nil",
		)
	}

	if cfg.Database == nil {
		return nil, errors.New(
			"users database must not be nil",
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

	return &Service{
		repository: cfg.Repository,
		db:         cfg.Database,
		clock:      clock,
		generateID: generateID,
	}, nil
}

// CreateInput contains values required to create a staff user.
//
// PasswordHash must already contain a securely generated password hash.
// Plaintext password handling belongs to the authentication domain.
type CreateInput struct {
	Email        string
	PasswordHash string

	FirstName string
	LastName  string
	Phone     *string

	Status Status
}

// Create creates a new staff user.
//
// If no status is supplied, INVITED is used. This is safer for
// administrator-created accounts because the account can complete an
// invitation or credential activation flow before becoming active.
func (s *Service) Create(
	ctx context.Context,
	input CreateInput,
) (*User, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	id, err := s.generateID()
	if err != nil {
		return nil, ErrPersistence(
			operationUserCreate,
			err,
		)
	}

	status := input.Status
	if status == "" {
		status = StatusInvited
	}

	now := s.now()

	newUser := NewUser{
		ID: id,

		Email: normalizeServiceEmail(
			input.Email,
		),

		PasswordHash: strings.TrimSpace(
			input.PasswordHash,
		),

		FirstName: strings.TrimSpace(
			input.FirstName,
		),

		LastName: strings.TrimSpace(
			input.LastName,
		),

		Phone: normalizeServiceOptionalString(
			input.Phone,
		),

		Status: status,
	}

	if err := ValidateNewUser(newUser); err != nil {
		return nil, err
	}

	exists, err := s.repository.ExistsByEmail(
		ctx,
		s.db,
		newUser.Email,
		nil,
	)
	if err != nil {
		return nil, err
	}

	if exists {
		return nil, ErrEmailAlreadyExists()
	}

	user := &User{
		ID: newUser.ID,

		Email:        newUser.Email,
		PasswordHash: newUser.PasswordHash,

		FirstName: newUser.FirstName,
		LastName:  newUser.LastName,
		Phone:     cloneStringPointer(newUser.Phone),

		Status: newUser.Status,

		FailedLoginCount: 0,

		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.repository.Create(
		ctx,
		s.db,
		user,
	); err != nil {
		return nil, err
	}

	return user, nil
}

// GetByID returns a user by internal identifier.
func (s *Service) GetByID(
	ctx context.Context,
	id identifiers.ID,
) (*User, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if id.IsZero() {
		return nil, ErrNotFound(id)
	}

	return s.repository.GetByID(
		ctx,
		s.db,
		id,
	)
}

// GetByEmail returns a non-deleted user using case-insensitive email lookup.
//
// Authentication services can use this method to retrieve the stored password
// hash and account state. Guest-facing handlers must not expose the returned
// internal model directly.
func (s *Service) GetByEmail(
	ctx context.Context,
	email string,
) (*User, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	email = normalizeServiceEmail(email)

	if err := ValidateEmail(email); err != nil {
		return nil, err
	}

	return s.repository.GetByEmail(
		ctx,
		s.db,
		email,
	)
}

// List returns users matching the supplied filters and pagination.
func (s *Service) List(
	ctx context.Context,
	filter ListFilter,
	page pagination.Params,
) ([]User, pagination.Meta, error) {
	if err := s.ensureReady(); err != nil {
		return nil, pagination.Meta{}, err
	}

	if filter.Status != nil {
		if err := ValidateStatus(
			*filter.Status,
		); err != nil {
			return nil, pagination.Meta{}, err
		}
	}

	filter.Search = strings.TrimSpace(
		filter.Search,
	)

	users, total, err := s.repository.List(
		ctx,
		s.db,
		filter,
		page,
	)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	return users, pagination.NewMeta(
		page,
		total,
	), nil
}

// UpdateProfile updates mutable profile information.
func (s *Service) UpdateProfile(
	ctx context.Context,
	id identifiers.ID,
	input UpdateProfile,
) (*User, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	user, err := s.repository.GetByID(
		ctx,
		s.db,
		id,
	)
	if err != nil {
		return nil, err
	}

	if user.IsDeleted() {
		return nil, ErrDeleted(id)
	}

	input.FirstName = strings.TrimSpace(
		input.FirstName,
	)

	input.LastName = strings.TrimSpace(
		input.LastName,
	)

	input.Phone = normalizeServiceOptionalString(
		input.Phone,
	)

	if err := ValidateUpdateProfile(input); err != nil {
		return nil, err
	}

	if err := s.repository.UpdateProfile(
		ctx,
		s.db,
		id,
		input,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetByID(
		ctx,
		s.db,
		id,
	)
}

// ChangeStatus changes the account lifecycle status after verifying the
// requested state transition.
func (s *Service) ChangeStatus(
	ctx context.Context,
	id identifiers.ID,
	status Status,
) (*User, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if err := ValidateStatus(status); err != nil {
		return nil, err
	}

	user, err := s.repository.GetByID(
		ctx,
		s.db,
		id,
	)
	if err != nil {
		return nil, err
	}

	if user.IsDeleted() {
		return nil, ErrDeleted(id)
	}

	if user.Status == status {
		return user, nil
	}

	if !canTransition(
		user.Status,
		status,
	) {
		return nil, ErrInvalidTransition(
			user.Status,
			status,
		)
	}

	if err := s.repository.UpdateStatus(
		ctx,
		s.db,
		id,
		status,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetByID(
		ctx,
		s.db,
		id,
	)
}

// Enable moves an eligible account into ACTIVE state.
//
// Administratively deactivated users must be reactivated through Reactivate so
// deactivated_at is also cleared.
func (s *Service) Enable(
	ctx context.Context,
	id identifiers.ID,
) (*User, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	user, err := s.repository.GetByID(
		ctx,
		s.db,
		id,
	)
	if err != nil {
		return nil, err
	}

	if user.IsDeleted() {
		return nil, ErrDeleted(id)
	}

	if user.IsDeactivated() {
		return nil, ErrCannotEnable(
			id,
			user.Status,
		)
	}

	if user.Status == StatusActive {
		return user, nil
	}

	if !canTransition(
		user.Status,
		StatusActive,
	) {
		return nil, ErrCannotEnable(
			id,
			user.Status,
		)
	}

	if err := s.repository.UpdateStatus(
		ctx,
		s.db,
		id,
		StatusActive,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetByID(
		ctx,
		s.db,
		id,
	)
}

// Disable changes the lifecycle status to DISABLED.
//
// Disable does not set deactivated_at. Use Deactivate for explicit
// administrative deactivation.
func (s *Service) Disable(
	ctx context.Context,
	id identifiers.ID,
) (*User, error) {
	return s.changeToStatus(
		ctx,
		id,
		StatusDisabled,
		operationUserDisable,
	)
}

// Suspend changes the lifecycle status to SUSPENDED.
func (s *Service) Suspend(
	ctx context.Context,
	id identifiers.ID,
) (*User, error) {
	return s.changeToStatus(
		ctx,
		id,
		StatusSuspended,
		operationUserSuspend,
	)
}

// Deactivate administratively deactivates an account.
//
// The repository also changes the account status to DISABLED.
func (s *Service) Deactivate(
	ctx context.Context,
	id identifiers.ID,
) (*User, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	user, err := s.repository.GetByID(
		ctx,
		s.db,
		id,
	)
	if err != nil {
		return nil, err
	}

	if user.IsDeleted() {
		return nil, ErrDeleted(id)
	}

	if user.IsDeactivated() {
		return nil, ErrAlreadyDeactivated(id)
	}

	if err := s.repository.Deactivate(
		ctx,
		s.db,
		id,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetByID(
		ctx,
		s.db,
		id,
	)
}

// Reactivate clears administrative deactivation and returns the account to
// ACTIVE state.
func (s *Service) Reactivate(
	ctx context.Context,
	id identifiers.ID,
) (*User, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	user, err := s.repository.GetByID(
		ctx,
		s.db,
		id,
	)
	if err != nil {
		return nil, err
	}

	if user.IsDeleted() {
		return nil, ErrDeleted(id)
	}

	if !user.IsDeactivated() {
		return nil, ErrCannotEnable(
			id,
			user.Status,
		)
	}

	if err := s.repository.Reactivate(
		ctx,
		s.db,
		id,
		StatusActive,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetByID(
		ctx,
		s.db,
		id,
	)
}

// SoftDelete marks a user as deleted while keeping historical identity
// available for audit and other referential records.
func (s *Service) SoftDelete(
	ctx context.Context,
	id identifiers.ID,
) error {
	if err := s.ensureReady(); err != nil {
		return err
	}

	user, err := s.repository.GetByID(
		ctx,
		s.db,
		id,
	)
	if err != nil {
		return err
	}

	if user.IsDeleted() {
		return ErrDeleted(id)
	}

	if err := s.repository.SoftDelete(
		ctx,
		s.db,
		id,
		s.now(),
	); err != nil {
		return err
	}

	return nil
}

// SetPasswordHash stores a password hash generated by the authentication
// domain.
func (s *Service) SetPasswordHash(
	ctx context.Context,
	id identifiers.ID,
	passwordHash string,
) error {
	if err := s.ensureReady(); err != nil {
		return err
	}

	if err := ValidatePasswordHash(
		passwordHash,
	); err != nil {
		return err
	}

	user, err := s.repository.GetByID(
		ctx,
		s.db,
		id,
	)
	if err != nil {
		return err
	}

	if user.IsDeleted() {
		return ErrDeleted(id)
	}

	return s.repository.SetPasswordHash(
		ctx,
		s.db,
		id,
		strings.TrimSpace(passwordHash),
		s.now(),
	)
}

// MarkEmailVerified marks the user's email address as verified.
func (s *Service) MarkEmailVerified(
	ctx context.Context,
	id identifiers.ID,
) error {
	if err := s.ensureReady(); err != nil {
		return err
	}

	user, err := s.repository.GetByID(
		ctx,
		s.db,
		id,
	)
	if err != nil {
		return err
	}

	if user.IsDeleted() {
		return ErrDeleted(id)
	}

	if user.IsEmailVerified() {
		return nil
	}

	return s.repository.MarkEmailVerified(
		ctx,
		s.db,
		id,
		s.now(),
	)
}

// RecordSuccessfulLogin records successful authentication activity.
//
// Password and MFA verification must already have succeeded in the
// authentication domain.
func (s *Service) RecordSuccessfulLogin(
	ctx context.Context,
	id identifiers.ID,
	ipAddress *string,
) error {
	if err := s.ensureReady(); err != nil {
		return err
	}

	user, err := s.repository.GetByID(
		ctx,
		s.db,
		id,
	)
	if err != nil {
		return err
	}

	now := s.now()

	if !user.CanAuthenticate(now) {
		return ErrLoginStateChanged
	}

	return s.repository.RecordSuccessfulLogin(
		ctx,
		s.db,
		id,
		now,
		normalizeServiceOptionalString(ipAddress),
	)
}

// RecordFailedLogin atomically records a failure using the supplied lock policy.
func (s *Service) RecordFailedLogin(
	ctx context.Context,
	id identifiers.ID,
	maximumFailures int,
	lockedUntil time.Time,
) error {
	if err := s.ensureReady(); err != nil {
		return err
	}

	if maximumFailures <= 0 || lockedUntil.IsZero() {
		return errors.New(
			"login failure threshold and lock deadline must be valid",
		)
	}

	user, err := s.repository.GetByID(
		ctx,
		s.db,
		id,
	)
	if err != nil {
		return err
	}

	if user.IsDeleted() {
		return ErrDeleted(id)
	}

	return s.repository.RecordFailedLogin(
		ctx,
		s.db,
		id,
		maximumFailures,
		lockedUntil.UTC(),
		s.now(),
	)
}

// ClearLoginFailures clears authentication failure state.
func (s *Service) ClearLoginFailures(
	ctx context.Context,
	id identifiers.ID,
) error {
	if err := s.ensureReady(); err != nil {
		return err
	}

	user, err := s.repository.GetByID(
		ctx,
		s.db,
		id,
	)
	if err != nil {
		return err
	}

	if user.IsDeleted() {
		return ErrDeleted(id)
	}

	return s.repository.ClearLoginFailures(
		ctx,
		s.db,
		id,
		s.now(),
	)
}

func (s *Service) changeToStatus(
	ctx context.Context,
	id identifiers.ID,
	target Status,
	operation string,
) (*User, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	user, err := s.repository.GetByID(
		ctx,
		s.db,
		id,
	)
	if err != nil {
		return nil, err
	}

	if user.IsDeleted() {
		return nil, ErrDeleted(id)
	}

	if user.IsDeactivated() {
		return nil, ErrInvalidTransition(
			user.Status,
			target,
		).WithOperation(operation)
	}

	if user.Status == target {
		return user, nil
	}

	if !canTransition(
		user.Status,
		target,
	) {
		switch target {
		case StatusDisabled:
			return nil, ErrCannotDisable(
				id,
				user.Status,
			)

		case StatusSuspended:
			return nil, ErrCannotSuspend(
				id,
				user.Status,
			)

		default:
			return nil, ErrInvalidTransition(
				user.Status,
				target,
			)
		}
	}

	if err := s.repository.UpdateStatus(
		ctx,
		s.db,
		id,
		target,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetByID(
		ctx,
		s.db,
		id,
	)
}

// canTransition defines the supported account lifecycle transitions.
//
// LOCKED represents an explicit lifecycle status. Temporary authentication
// lockout remains represented separately by locked_until.
func canTransition(
	current Status,
	target Status,
) bool {
	switch current {
	case StatusInvited:
		return target == StatusActive ||
			target == StatusDisabled

	case StatusActive:
		return target == StatusLocked ||
			target == StatusSuspended ||
			target == StatusDisabled

	case StatusLocked:
		return target == StatusActive ||
			target == StatusSuspended ||
			target == StatusDisabled

	case StatusSuspended:
		return target == StatusActive ||
			target == StatusDisabled

	case StatusDisabled:
		return target == StatusActive

	default:
		return false
	}
}

func (s *Service) ensureReady() error {
	if s == nil {
		return errors.New(
			"users service is not initialized",
		)
	}

	if s.repository == nil {
		return errors.New(
			"users repository is not initialized",
		)
	}

	if s.db == nil {
		return errors.New(
			"users database is not initialized",
		)
	}

	if s.clock == nil {
		return errors.New(
			"users clock is not initialized",
		)
	}

	if s.generateID == nil {
		return errors.New(
			"users identifier generator is not initialized",
		)
	}

	return nil
}

func (s *Service) now() time.Time {
	return s.clock().UTC()
}

func normalizeServiceEmail(
	value string,
) string {
	return strings.ToLower(
		strings.TrimSpace(value),
	)
}

func normalizeServiceOptionalString(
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
