package guests

import (
	"context"
	"errors"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
	"github.com/samorca/gcirh/internal/properties"
)

// Clock returns the current time.
//
// Injecting a clock keeps lifecycle operations deterministic in tests.
type Clock func() time.Time

// IDGenerator creates internal guest identifiers.
type IDGenerator func() (identifiers.ID, error)

// ServiceConfig contains dependencies required by the guest service.
type ServiceConfig struct {
	Repository Repository
	Database   database.Querier

	Properties *properties.Service

	Clock       Clock
	IDGenerator IDGenerator
}

// Service manages property-scoped guest profiles.
type Service struct {
	repository Repository
	db         database.Querier

	properties *properties.Service

	clock      Clock
	generateID IDGenerator
}

// NewService creates the guest service.
func NewService(
	cfg ServiceConfig,
) (*Service, error) {
	if cfg.Repository == nil {
		return nil, errors.New(
			"guest repository must not be nil",
		)
	}

	if cfg.Database == nil {
		return nil, errors.New(
			"guest database must not be nil",
		)
	}

	if cfg.Properties == nil {
		return nil, errors.New(
			"properties service must not be nil",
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

		properties: cfg.Properties,

		clock:      clock,
		generateID: generateID,
	}, nil
}

// -------------------------------------------------------------------------
// Creation
// -------------------------------------------------------------------------

// Create creates a reusable guest profile within one property.
func (s *Service) Create(
	ctx context.Context,
	propertyID identifiers.ID,
	input CreateInput,
) (*Guest, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if _, err := s.ensurePropertyAvailable(
		ctx,
		propertyID,
	); err != nil {
		return nil, err
	}

	input = NormalizeCreateInput(input)

	if err := ValidateCreateInput(input); err != nil {
		return nil, err
	}

	if err := s.ensureEmailAvailable(
		ctx,
		s.db,
		propertyID,
		input.Email,
		nil,
		false,
	); err != nil {
		return nil, err
	}

	id, err := s.generateID()
	if err != nil {
		return nil, ErrCreatePersistence(err)
	}

	now := s.now()

	newGuest := NewGuest{
		ID: id,

		PropertyID: propertyID,

		FirstName: input.FirstName,
		LastName:  input.LastName,

		Email: cloneStringPointer(
			input.Email,
		),

		Phone: cloneStringPointer(
			input.Phone,
		),

		PreferredLanguage: cloneStringPointer(
			input.PreferredLanguage,
		),

		Notes: cloneStringPointer(
			input.Notes,
		),
	}

	if err := ValidateNewGuest(newGuest); err != nil {
		return nil, err
	}

	guest := &Guest{
		ID: newGuest.ID,

		PropertyID: newGuest.PropertyID,

		FirstName: newGuest.FirstName,
		LastName:  newGuest.LastName,

		Email: cloneStringPointer(
			newGuest.Email,
		),

		Phone: cloneStringPointer(
			newGuest.Phone,
		),

		PreferredLanguage: cloneStringPointer(
			newGuest.PreferredLanguage,
		),

		Notes: cloneStringPointer(
			newGuest.Notes,
		),

		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := ValidateGuest(*guest); err != nil {
		return nil, err
	}

	if err := s.repository.Create(
		ctx,
		s.db,
		guest,
	); err != nil {
		return nil, err
	}

	return guest, nil
}

// -------------------------------------------------------------------------
// Retrieval
// -------------------------------------------------------------------------

// Get retrieves one property-scoped guest profile.
func (s *Service) Get(
	ctx context.Context,
	propertyID identifiers.ID,
	guestID identifiers.ID,
) (*Guest, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if err := ValidateLookup(
		propertyID,
		guestID,
	); err != nil {
		return nil, err
	}

	return s.repository.GetByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		guestID,
	)
}

// GetActive retrieves a profile that is available for normal operational use.
func (s *Service) GetActive(
	ctx context.Context,
	propertyID identifiers.ID,
	guestID identifiers.ID,
) (*Guest, error) {
	guest, err := s.Get(
		ctx,
		propertyID,
		guestID,
	)
	if err != nil {
		return nil, err
	}

	if guest.IsDeleted() {
		return nil, ErrDeleted(guestID)
	}

	if guest.IsDeactivated() {
		return nil, ErrAlreadyDeactivated(
			guestID,
		)
	}

	return guest, nil
}

// GetByEmail retrieves a current non-deleted guest profile by normalized
// property-scoped email.
func (s *Service) GetByEmail(
	ctx context.Context,
	propertyID identifiers.ID,
	email string,
) (*Guest, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if _, err := s.ensurePropertyAvailable(
		ctx,
		propertyID,
	); err != nil {
		return nil, err
	}

	email = NormalizeEmail(email)

	emailPointer := &email

	if err := ValidateEmail(
		emailPointer,
	); err != nil {
		return nil, err
	}

	if email == "" {
		return nil, ErrInvalidContactIdentity(
			"email is required",
		)
	}

	return s.repository.GetByEmail(
		ctx,
		s.db,
		propertyID,
		email,
	)
}

// GetSnapshot returns a defensive guest identity/contact snapshot suitable for
// copying into a reservation or another historical record.
func (s *Service) GetSnapshot(
	ctx context.Context,
	propertyID identifiers.ID,
	guestID identifiers.ID,
) (*Snapshot, error) {
	guest, err := s.GetActive(
		ctx,
		propertyID,
		guestID,
	)
	if err != nil {
		return nil, err
	}

	snapshot := guest.Snapshot()

	return &snapshot, nil
}

// -------------------------------------------------------------------------
// Contact Matching
// -------------------------------------------------------------------------

// MatchByContact attempts to identify one non-deleted guest profile using
// normalized email and/or phone.
//
// It returns:
//
//   - nil, nil when there is no match
//   - the guest when exactly one profile matches
//   - ErrGuestMatchingAmbiguous when multiple profiles match
//
// Matching does not create, merge, or modify guest profiles.
func (s *Service) MatchByContact(
	ctx context.Context,
	propertyID identifiers.ID,
	identity ContactIdentity,
) (*Guest, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if _, err := s.ensurePropertyAvailable(
		ctx,
		propertyID,
	); err != nil {
		return nil, err
	}

	identity = normalizeContactIdentity(
		identity,
	)

	if err := ValidateContactIdentity(
		identity,
	); err != nil {
		return nil, err
	}

	matches, err := s.repository.FindByContact(
		ctx,
		s.db,
		propertyID,
		identity,
	)
	if err != nil {
		return nil, err
	}

	switch len(matches) {
	case 0:
		return nil, nil

	case 1:
		match := matches[0]

		return &match, nil

	default:
		return nil, ErrGuestMatchingAmbiguous()
	}
}

// -------------------------------------------------------------------------
// Directory Listing
// -------------------------------------------------------------------------

// List returns guest profiles and pagination metadata.
func (s *Service) List(
	ctx context.Context,
	filter ListFilter,
	page pagination.Params,
) ([]Guest, pagination.Meta, error) {
	if err := s.ensureReady(); err != nil {
		return nil, pagination.Meta{}, err
	}

	filter = NormalizeListFilter(filter)

	if err := ValidateListFilter(filter); err != nil {
		return nil, pagination.Meta{}, err
	}

	if _, err := s.ensurePropertyAvailable(
		ctx,
		filter.PropertyID,
	); err != nil {
		return nil, pagination.Meta{}, err
	}

	guests, total, err := s.repository.List(
		ctx,
		s.db,
		filter,
		page,
	)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	return guests, pagination.NewMeta(
		page,
		total,
	), nil
}

// -------------------------------------------------------------------------
// Profile Updates
// -------------------------------------------------------------------------

// Update replaces the mutable guest profile fields.
func (s *Service) Update(
	ctx context.Context,
	propertyID identifiers.ID,
	guestID identifiers.ID,
	input UpdateInput,
) (*Guest, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	guest, err := s.repository.GetByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		guestID,
	)
	if err != nil {
		return nil, err
	}

	if guest.IsDeleted() {
		return nil, ErrDeleted(guestID)
	}

	input = NormalizeUpdateInput(input)

	if err := ValidateUpdateInput(input); err != nil {
		return nil, err
	}

	if err := s.ensureEmailAvailable(
		ctx,
		s.db,
		propertyID,
		input.Email,
		&guestID,
		true,
	); err != nil {
		return nil, err
	}

	update := UpdateGuest{
		FirstName: input.FirstName,
		LastName:  input.LastName,

		Email: cloneStringPointer(
			input.Email,
		),

		Phone: cloneStringPointer(
			input.Phone,
		),

		PreferredLanguage: cloneStringPointer(
			input.PreferredLanguage,
		),

		Notes: cloneStringPointer(
			input.Notes,
		),
	}

	if err := ValidateUpdateGuest(update); err != nil {
		return nil, err
	}

	if err := s.repository.Update(
		ctx,
		s.db,
		propertyID,
		guestID,
		update,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		guestID,
	)
}

// -------------------------------------------------------------------------
// Lifecycle
// -------------------------------------------------------------------------

// Deactivate administratively removes a guest profile from normal active use.
func (s *Service) Deactivate(
	ctx context.Context,
	propertyID identifiers.ID,
	guestID identifiers.ID,
) (*Guest, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	guest, err := s.repository.GetByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		guestID,
	)
	if err != nil {
		return nil, err
	}

	if guest.IsDeleted() {
		return nil, ErrDeleted(guestID)
	}

	if guest.IsDeactivated() {
		return nil, ErrAlreadyDeactivated(
			guestID,
		)
	}

	if err := s.repository.Deactivate(
		ctx,
		s.db,
		propertyID,
		guestID,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		guestID,
	)
}

// Reactivate returns a deactivated, non-deleted guest profile to active use.
func (s *Service) Reactivate(
	ctx context.Context,
	propertyID identifiers.ID,
	guestID identifiers.ID,
) (*Guest, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	guest, err := s.repository.GetByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		guestID,
	)
	if err != nil {
		return nil, err
	}

	if guest.IsDeleted() {
		return nil, ErrDeleted(guestID)
	}

	if !guest.IsDeactivated() {
		return nil, ErrNotDeactivated(
			guestID,
		)
	}

	// Reactivation can restore a profile whose email now conflicts with a
	// profile created after deactivation. The database index also protects
	// this, but checking here produces a stable domain error.
	if err := s.ensureEmailAvailable(
		ctx,
		s.db,
		propertyID,
		guest.Email,
		&guestID,
		true,
	); err != nil {
		return nil, err
	}

	if err := s.repository.Reactivate(
		ctx,
		s.db,
		propertyID,
		guestID,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		guestID,
	)
}

// SoftDelete deletes a previously deactivated guest profile when no
// reservations still reference it.
func (s *Service) SoftDelete(
	ctx context.Context,
	propertyID identifiers.ID,
	guestID identifiers.ID,
) error {
	if err := s.ensureReady(); err != nil {
		return err
	}

	guest, err := s.repository.GetByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		guestID,
	)
	if err != nil {
		return err
	}

	if guest.IsDeleted() {
		return ErrDeleted(guestID)
	}

	if !guest.IsDeactivated() {
		return ErrMustDeactivateBeforeDelete(
			guestID,
		)
	}

	hasReservations, err :=
		s.repository.HasReservations(
			ctx,
			s.db,
			propertyID,
			guestID,
		)
	if err != nil {
		return err
	}

	if hasReservations {
		return ErrGuestInUse(guestID)
	}

	return s.repository.SoftDelete(
		ctx,
		s.db,
		propertyID,
		guestID,
		s.now(),
	)
}

// -------------------------------------------------------------------------
// Email Identity
// -------------------------------------------------------------------------

func (s *Service) ensureEmailAvailable(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	email *string,
	excludeID *identifiers.ID,
	isUpdate bool,
) error {
	if email == nil {
		return nil
	}

	normalized := NormalizeEmail(
		*email,
	)

	if normalized == "" {
		return nil
	}

	exists, err := s.repository.ExistsEmail(
		ctx,
		db,
		propertyID,
		normalized,
		excludeID,
	)
	if err != nil {
		return err
	}

	if !exists {
		return nil
	}

	if isUpdate {
		return ErrEmailConflictDuringUpdate(
			propertyID,
			normalized,
		)
	}

	return ErrEmailAlreadyExists(
		propertyID,
		normalized,
	)
}

// -------------------------------------------------------------------------
// Property Dependency
// -------------------------------------------------------------------------

func (s *Service) ensurePropertyAvailable(
	ctx context.Context,
	propertyID identifiers.ID,
) (*properties.Property, error) {
	if propertyID.IsZero() {
		return nil, properties.ErrNotFound(
			propertyID,
		)
	}

	property, err := s.properties.GetByID(
		ctx,
		propertyID,
	)
	if err != nil {
		return nil, err
	}

	if property.IsDeleted() {
		return nil, properties.ErrDeleted(
			propertyID,
		)
	}

	return property, nil
}

// -------------------------------------------------------------------------
// Normalization
// -------------------------------------------------------------------------

func normalizeContactIdentity(
	identity ContactIdentity,
) ContactIdentity {
	identity.Email = NormalizeOptionalEmail(
		identity.Email,
	)

	identity.Phone = NormalizeOptionalPhone(
		identity.Phone,
	)

	return identity
}

// -------------------------------------------------------------------------
// Infrastructure
// -------------------------------------------------------------------------

func (s *Service) ensureReady() error {
	if s == nil {
		return errors.New(
			"guest service is not initialized",
		)
	}

	if s.repository == nil {
		return errors.New(
			"guest repository is not initialized",
		)
	}

	if s.db == nil {
		return errors.New(
			"guest database is not initialized",
		)
	}

	if s.properties == nil {
		return errors.New(
			"properties service is not initialized",
		)
	}

	if s.clock == nil {
		return errors.New(
			"guest clock is not initialized",
		)
	}

	if s.generateID == nil {
		return errors.New(
			"guest identifier generator is not initialized",
		)
	}

	return nil
}

func (s *Service) now() time.Time {
	return s.clock().UTC()
}
