package properties

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

// Clock returns the current time.
//
// Injecting time keeps property lifecycle behavior deterministic in tests.
type Clock func() time.Time

// IDGenerator creates internal identifiers.
type IDGenerator func() (identifiers.ID, error)

// ServiceConfig contains dependencies required by the properties service.
type ServiceConfig struct {
	Repository   Repository
	Database     database.Querier
	Transactions database.TransactionManager

	Clock       Clock
	IDGenerator IDGenerator
}

// Service implements properties-domain business operations.
type Service struct {
	repository   Repository
	db           database.Querier
	transactions database.TransactionManager

	clock      Clock
	generateID IDGenerator
}

// NewService creates the properties service.
func NewService(
	cfg ServiceConfig,
) (*Service, error) {
	if cfg.Repository == nil {
		return nil, errors.New(
			"properties repository must not be nil",
		)
	}

	if cfg.Database == nil {
		return nil, errors.New(
			"properties database must not be nil",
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
		repository:   cfg.Repository,
		db:           cfg.Database,
		transactions: cfg.Transactions,

		clock:      clock,
		generateID: generateID,
	}, nil
}

// CreatePropertyInput contains values accepted when creating a property.
//
// ID and lifecycle timestamps are generated internally.
type CreatePropertyInput struct {
	Name        string
	Slug        string
	Description *string

	Status Status

	Contact Contact
	Address Address

	Timezone string
	Currency string

	CheckInTime  time.Time
	CheckOutTime time.Time

	Policies Policies

	MinimumGuestAge *int

	PublicVisible bool
}

// Create creates a property.
//
// When no status is supplied, the new property defaults to INACTIVE. This
// avoids accidentally making a partially configured property operational.
//
// PublicVisible is also forced false for an inactive property.
func (s *Service) Create(
	ctx context.Context,
	input CreatePropertyInput,
) (*Property, error) {
	return s.create(ctx, input, "", "")
}

// CreateInOrganization creates a property and its organization link atomically.
func (s *Service) CreateInOrganization(
	ctx context.Context,
	organizationID string,
	input CreatePropertyInput,
) (*Property, error) {
	if _, err := identifiers.Parse(organizationID); err != nil {
		return nil, apperrors.InvalidArgument("invalid organization identifier")
	}
	if s.transactions == nil {
		return nil, apperrors.Internal(
			errors.New("property transaction manager is not configured"),
		).WithOperation("properties.create_in_organization")
	}
	return s.create(ctx, input, organizationID, "")
}

// CreateInOrganizationWithBrand creates a property, its organization link,
// and its brand assignment atomically.
func (s *Service) CreateInOrganizationWithBrand(
	ctx context.Context,
	organizationID string,
	brandID string,
	input CreatePropertyInput,
) (*Property, error) {
	if _, err := identifiers.Parse(organizationID); err != nil {
		return nil, apperrors.InvalidArgument("invalid organization identifier")
	}
	if _, err := identifiers.Parse(brandID); err != nil {
		return nil, apperrors.InvalidArgument("invalid brand identifier")
	}
	if s.transactions == nil {
		return nil, apperrors.Internal(
			errors.New("property transaction manager is not configured"),
		).WithOperation("properties.create_in_organization")
	}
	return s.create(ctx, input, organizationID, brandID)
}

func (s *Service) create(
	ctx context.Context,
	input CreatePropertyInput,
	organizationID string,
	brandID string,
) (*Property, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	id, err := s.generateID()
	if err != nil {
		return nil, ErrPersistence(
			operationPropertyCreate,
			err,
		)
	}

	status := input.Status
	if status == "" {
		status = StatusInactive
	}

	newProperty := NewProperty{
		ID: id,

		Name: strings.TrimSpace(
			input.Name,
		),

		Slug: NormalizeSlug(
			input.Slug,
		),

		Description: normalizeOptional(
			input.Description,
		),

		Status: status,

		Contact: normalizeContact(
			input.Contact,
		),

		Address: normalizeAddress(
			input.Address,
		),

		Timezone: strings.TrimSpace(
			input.Timezone,
		),

		Currency: NormalizeCurrency(
			input.Currency,
		),

		CheckInTime:  input.CheckInTime,
		CheckOutTime: input.CheckOutTime,

		Policies: normalizePolicies(
			input.Policies,
		),

		MinimumGuestAge: cloneIntPointer(
			input.MinimumGuestAge,
		),

		PublicVisible: input.PublicVisible,
	}

	if newProperty.Status != StatusActive {
		newProperty.PublicVisible = false
	}

	if err := ValidateNewProperty(
		newProperty,
	); err != nil {
		return nil, err
	}

	if err := s.ensurePropertyIdentityAvailable(
		ctx,
		newProperty.Name,
		newProperty.Slug,
		nil,
	); err != nil {
		return nil, err
	}

	now := s.now()

	property := &Property{
		ID: newProperty.ID,

		Name: newProperty.Name,
		Slug: newProperty.Slug,
		Description: cloneStringPointer(
			newProperty.Description,
		),

		Status: newProperty.Status,

		Contact: cloneContact(
			newProperty.Contact,
		),

		Address: cloneAddress(
			newProperty.Address,
		),

		Timezone: newProperty.Timezone,
		Currency: newProperty.Currency,

		CheckInTime:  newProperty.CheckInTime,
		CheckOutTime: newProperty.CheckOutTime,

		Policies: clonePolicies(
			newProperty.Policies,
		),

		MinimumGuestAge: cloneIntPointer(
			newProperty.MinimumGuestAge,
		),

		PublicVisible: newProperty.PublicVisible,

		CreatedAt: now,
		UpdatedAt: now,
	}

	if property.PublicVisible {
		if err := validatePublicationReadiness(
			property,
		); err != nil {
			return nil, err
		}
	}

	if organizationID == "" {
		if err := s.repository.CreateProperty(ctx, s.db, property); err != nil {
			return nil, err
		}
	} else {
		err = s.transactions.WithinTransaction(ctx, func(tx database.Querier) error {
			if err := s.repository.CreateProperty(ctx, tx, property); err != nil {
				return err
			}
			_, err := tx.Exec(
				ctx,
				`INSERT INTO organization_properties (organization_id, property_id) VALUES ($1, $2)`,
				organizationID,
				property.ID.String(),
			)
			if err != nil {
				return ErrPersistence(operationPropertyCreate, err)
			}
			if brandID != "" {
				tag, err := tx.Exec(
					ctx,
					`
						INSERT INTO brand_properties (brand_id, organization_id, property_id)
						SELECT b.id, b.organization_id, $2
						FROM brands b
						JOIN organization_properties op
							ON op.organization_id = b.organization_id
							AND op.property_id = $2
						WHERE b.id = $1
							AND b.organization_id = $3
							AND b.status = 'ACTIVE'
							AND b.deleted_at IS NULL
					`,
					brandID,
					property.ID.String(),
					organizationID,
				)
				if err != nil {
					return ErrPersistence(operationPropertyCreate, err)
				}
				if tag.RowsAffected() == 0 {
					return apperrors.Conflict(
						"the selected brand is not active in this organization",
					)
				}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	return property, nil
}

// GetByID retrieves a property by internal ID.
func (s *Service) GetByID(
	ctx context.Context,
	id identifiers.ID,
) (*Property, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if id.IsZero() {
		return nil, ErrNotFound(id)
	}

	return s.repository.GetPropertyByID(
		ctx,
		s.db,
		id,
	)
}

// GetBySlug retrieves a non-deleted property by public/business slug.
func (s *Service) GetBySlug(
	ctx context.Context,
	slug string,
) (*Property, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	slug = NormalizeSlug(slug)

	if slug == "" {
		return nil, ErrNotFound("")
	}

	return s.repository.GetPropertyBySlug(
		ctx,
		s.db,
		slug,
	)
}

// GetPublicBySlug retrieves a property that is eligible for public exposure,
// together with its public amenities and images.
func (s *Service) GetPublicBySlug(
	ctx context.Context,
	slug string,
) (*PublicProperty, error) {
	property, err := s.GetBySlug(
		ctx,
		slug,
	)
	if err != nil {
		return nil, err
	}

	if !property.IsPubliclyBookable() {
		// Public callers should not be able to distinguish an unpublished
		// property from a nonexistent one.
		return nil, ErrNotFound(property.ID)
	}

	amenities, err := s.repository.ListAmenities(
		ctx,
		s.db,
		AmenityListFilter{
			PropertyID: property.ID,
			PublicOnly: true,
		},
	)
	if err != nil {
		return nil, err
	}

	images, err := s.repository.ListImages(
		ctx,
		s.db,
		ImageListFilter{
			PropertyID: property.ID,
			PublicOnly: true,
		},
	)
	if err != nil {
		return nil, err
	}

	view := property.Public(
		amenities,
		images,
	)

	return &view, nil
}

// List returns properties and pagination metadata.
func (s *Service) List(
	ctx context.Context,
	filter ListFilter,
	page pagination.Params,
) ([]Property, pagination.Meta, error) {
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

	properties, total, err := s.repository.ListProperties(
		ctx,
		s.db,
		filter,
		page,
	)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	return properties, pagination.NewMeta(
		page,
		total,
	), nil
}

// Update updates general mutable property configuration.
func (s *Service) Update(
	ctx context.Context,
	id identifiers.ID,
	input UpdateProperty,
) (*Property, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	property, err := s.repository.GetPropertyByID(
		ctx,
		s.db,
		id,
	)
	if err != nil {
		return nil, err
	}

	if property.IsDeleted() {
		return nil, ErrDeleted(id)
	}

	input = normalizeUpdateProperty(input)

	if err := ValidateUpdateProperty(
		input,
	); err != nil {
		return nil, err
	}

	if err := s.ensurePropertyIdentityAvailable(
		ctx,
		input.Name,
		input.Slug,
		&id,
	); err != nil {
		return nil, err
	}

	// If the property is already public, prevent an update from making its
	// basic public configuration invalid.
	if property.PublicVisible {
		candidate := *property

		applyPropertyUpdate(
			&candidate,
			input,
		)

		if err := validatePublicationReadiness(
			&candidate,
		); err != nil {
			return nil, err
		}
	}

	if err := s.repository.UpdateProperty(
		ctx,
		s.db,
		id,
		input,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetPropertyByID(
		ctx,
		s.db,
		id,
	)
}

// Activate makes a non-deactivated property operationally ACTIVE.
func (s *Service) Activate(
	ctx context.Context,
	id identifiers.ID,
) (*Property, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	property, err := s.repository.GetPropertyByID(
		ctx,
		s.db,
		id,
	)
	if err != nil {
		return nil, err
	}

	if property.IsDeleted() {
		return nil, ErrDeleted(id)
	}

	if property.IsDeactivated() {
		return nil, ErrInvalidTransition(
			property.Status,
			StatusActive,
		)
	}

	if property.Status == StatusActive {
		return property, nil
	}

	if err := s.repository.UpdatePropertyStatus(
		ctx,
		s.db,
		id,
		StatusActive,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetPropertyByID(
		ctx,
		s.db,
		id,
	)
}

// SetInactive makes a property operationally inactive and unpublishes it.
func (s *Service) SetInactive(
	ctx context.Context,
	id identifiers.ID,
) (*Property, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	property, err := s.repository.GetPropertyByID(
		ctx,
		s.db,
		id,
	)
	if err != nil {
		return nil, err
	}

	if property.IsDeleted() {
		return nil, ErrDeleted(id)
	}

	if property.IsDeactivated() {
		return nil, ErrAlreadyDeactivated(id)
	}

	now := s.now()

	if property.PublicVisible {
		if err := s.repository.SetPropertyPublicVisibility(
			ctx,
			s.db,
			id,
			false,
			now,
		); err != nil {
			return nil, err
		}
	}

	if property.Status != StatusInactive {
		if err := s.repository.UpdatePropertyStatus(
			ctx,
			s.db,
			id,
			StatusInactive,
			now,
		); err != nil {
			return nil, err
		}
	}

	return s.repository.GetPropertyByID(
		ctx,
		s.db,
		id,
	)
}

// Publish exposes an ACTIVE property to public property endpoints.
//
// This performs base property-level readiness checks only. Room inventory,
// pricing, availability, and reservation acceptance remain separate domain
// decisions.
func (s *Service) Publish(
	ctx context.Context,
	id identifiers.ID,
) (*Property, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	property, err := s.repository.GetPropertyByID(
		ctx,
		s.db,
		id,
	)
	if err != nil {
		return nil, err
	}

	if property.IsDeleted() {
		return nil, ErrDeleted(id)
	}

	if property.PublicVisible {
		return property, nil
	}

	if err := validatePublicationReadiness(
		property,
	); err != nil {
		return nil, err
	}

	if err := s.repository.SetPropertyPublicVisibility(
		ctx,
		s.db,
		id,
		true,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetPropertyByID(
		ctx,
		s.db,
		id,
	)
}

// Unpublish removes a property from public property endpoints without changing
// its operational lifecycle status.
func (s *Service) Unpublish(
	ctx context.Context,
	id identifiers.ID,
) (*Property, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	property, err := s.repository.GetPropertyByID(
		ctx,
		s.db,
		id,
	)
	if err != nil {
		return nil, err
	}

	if property.IsDeleted() {
		return nil, ErrDeleted(id)
	}

	if !property.PublicVisible {
		return property, nil
	}

	if err := s.repository.SetPropertyPublicVisibility(
		ctx,
		s.db,
		id,
		false,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetPropertyByID(
		ctx,
		s.db,
		id,
	)
}

// Deactivate administratively disables and unpublishes a property.
func (s *Service) Deactivate(
	ctx context.Context,
	id identifiers.ID,
) (*Property, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	property, err := s.repository.GetPropertyByID(
		ctx,
		s.db,
		id,
	)
	if err != nil {
		return nil, err
	}

	if property.IsDeleted() {
		return nil, ErrDeleted(id)
	}

	if property.IsDeactivated() {
		return nil, ErrAlreadyDeactivated(id)
	}

	if err := s.repository.DeactivateProperty(
		ctx,
		s.db,
		id,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetPropertyByID(
		ctx,
		s.db,
		id,
	)
}

// Reactivate clears administrative deactivation.
//
// Reactivation returns the property to INACTIVE. Activation is a separate,
// deliberate operation.
func (s *Service) Reactivate(
	ctx context.Context,
	id identifiers.ID,
) (*Property, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	property, err := s.repository.GetPropertyByID(
		ctx,
		s.db,
		id,
	)
	if err != nil {
		return nil, err
	}

	if property.IsDeleted() {
		return nil, ErrDeleted(id)
	}

	if !property.IsDeactivated() {
		return nil, ErrNotDeactivated(id)
	}

	if err := s.repository.ReactivateProperty(
		ctx,
		s.db,
		id,
		StatusInactive,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetPropertyByID(
		ctx,
		s.db,
		id,
	)
}

// SoftDelete marks a property deleted.
//
// Cross-domain checks for reservations, stays, invoices, etc. will be added as
// those domains are implemented. Until then we require explicit deactivation
// before deletion.
func (s *Service) SoftDelete(
	ctx context.Context,
	id identifiers.ID,
) error {
	if err := s.ensureReady(); err != nil {
		return err
	}

	property, err := s.repository.GetPropertyByID(
		ctx,
		s.db,
		id,
	)
	if err != nil {
		return err
	}

	if property.IsDeleted() {
		return ErrDeleted(id)
	}

	if !property.IsDeactivated() {
		return ErrCannotDelete(id)
	}

	return s.repository.SoftDeleteProperty(
		ctx,
		s.db,
		id,
		s.now(),
	)
}

// -------------------------------------------------------------------------
// Amenities
// -------------------------------------------------------------------------

// CreateAmenity creates a property-level amenity.
func (s *Service) CreateAmenity(
	ctx context.Context,
	propertyID identifiers.ID,
	input NewAmenity,
) (*Amenity, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	property, err := s.ensureMutableProperty(
		ctx,
		propertyID,
	)
	if err != nil {
		return nil, err
	}

	id, err := s.generateID()
	if err != nil {
		return nil, ErrAmenityPersistence(
			operationAmenityCreate,
			err,
		)
	}

	now := s.now()

	amenityInput := NewAmenity{
		ID: id,

		PropertyID: property.ID,

		Name: strings.TrimSpace(
			input.Name,
		),

		Code: NormalizeAmenityCode(
			input.Code,
		),

		Description: normalizeOptional(
			input.Description,
		),

		PublicVisible: input.PublicVisible,
	}

	if err := ValidateNewAmenity(
		amenityInput,
	); err != nil {
		return nil, err
	}

	amenity := &Amenity{
		ID: amenityInput.ID,

		PropertyID: amenityInput.PropertyID,

		Name: amenityInput.Name,
		Code: amenityInput.Code,

		Description: cloneStringPointer(
			amenityInput.Description,
		),

		PublicVisible: amenityInput.PublicVisible,

		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.repository.CreateAmenity(
		ctx,
		s.db,
		amenity,
	); err != nil {
		return nil, err
	}

	return amenity, nil
}

// ListAmenities returns amenities belonging to a property.
func (s *Service) ListAmenities(
	ctx context.Context,
	propertyID identifiers.ID,
	publicOnly bool,
) ([]Amenity, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if _, err := s.repository.GetPropertyByID(
		ctx,
		s.db,
		propertyID,
	); err != nil {
		return nil, err
	}

	return s.repository.ListAmenities(
		ctx,
		s.db,
		AmenityListFilter{
			PropertyID: propertyID,
			PublicOnly: publicOnly,
		},
	)
}

// UpdateAmenity updates property-scoped amenity information.
func (s *Service) UpdateAmenity(
	ctx context.Context,
	propertyID identifiers.ID,
	amenityID identifiers.ID,
	input UpdateAmenity,
) (*Amenity, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if _, err := s.ensureMutableProperty(
		ctx,
		propertyID,
	); err != nil {
		return nil, err
	}

	if _, err := s.repository.GetAmenityByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		amenityID,
	); err != nil {
		return nil, err
	}

	input.Name = strings.TrimSpace(
		input.Name,
	)

	input.Code = NormalizeAmenityCode(
		input.Code,
	)

	input.Description = normalizeOptional(
		input.Description,
	)

	if err := ValidateUpdateAmenity(
		input,
	); err != nil {
		return nil, err
	}

	if err := s.repository.UpdateAmenity(
		ctx,
		s.db,
		propertyID,
		amenityID,
		input,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetAmenityByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		amenityID,
	)
}

// DeleteAmenity removes a property amenity.
func (s *Service) DeleteAmenity(
	ctx context.Context,
	propertyID identifiers.ID,
	amenityID identifiers.ID,
) error {
	if err := s.ensureReady(); err != nil {
		return err
	}

	if _, err := s.ensureMutableProperty(
		ctx,
		propertyID,
	); err != nil {
		return err
	}

	return s.repository.DeleteAmenity(
		ctx,
		s.db,
		propertyID,
		amenityID,
	)
}

// -------------------------------------------------------------------------
// Images
// -------------------------------------------------------------------------

// CreateImage registers property-image metadata.
func (s *Service) CreateImage(
	ctx context.Context,
	propertyID identifiers.ID,
	input NewImage,
) (*Image, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	property, err := s.ensureMutableProperty(
		ctx,
		propertyID,
	)
	if err != nil {
		return nil, err
	}

	id, err := s.generateID()
	if err != nil {
		return nil, ErrImagePersistence(
			operationImageCreate,
			err,
		)
	}

	now := s.now()

	imageInput := NewImage{
		ID: id,

		PropertyID: property.ID,

		ObjectKey: strings.TrimSpace(
			input.ObjectKey,
		),

		AltText: normalizeOptional(
			input.AltText,
		),

		SortOrder: input.SortOrder,

		// A new cover is first persisted as a normal image, then promoted
		// through SetCoverImage so the existing cover is safely cleared.
		IsCover: false,

		PublicVisible: input.PublicVisible,
	}

	if err := ValidateNewImage(
		imageInput,
	); err != nil {
		return nil, err
	}

	image := &Image{
		ID: imageInput.ID,

		PropertyID: imageInput.PropertyID,

		ObjectKey: imageInput.ObjectKey,

		AltText: cloneStringPointer(
			imageInput.AltText,
		),

		SortOrder: imageInput.SortOrder,

		IsCover: false,

		PublicVisible: imageInput.PublicVisible,

		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.repository.CreateImage(
		ctx,
		s.db,
		image,
	); err != nil {
		return nil, err
	}

	if input.IsCover {
		if err := s.repository.SetCoverImage(
			ctx,
			s.db,
			propertyID,
			image.ID,
			now,
		); err != nil {
			// The metadata row exists if this operation fails. We do not
			// silently delete it because the storage object may already exist
			// and cleanup belongs to the wider image/storage workflow.
			return nil, err
		}
	}

	return s.repository.GetImageByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		image.ID,
	)
}

// ListImages returns ordered property images.
func (s *Service) ListImages(
	ctx context.Context,
	propertyID identifiers.ID,
	publicOnly bool,
) ([]Image, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if _, err := s.repository.GetPropertyByID(
		ctx,
		s.db,
		propertyID,
	); err != nil {
		return nil, err
	}

	return s.repository.ListImages(
		ctx,
		s.db,
		ImageListFilter{
			PropertyID: propertyID,
			PublicOnly: publicOnly,
		},
	)
}

// UpdateImage updates image metadata.
//
// If input.IsCover is true, the image is promoted through SetCoverImage after
// its normal metadata update.
func (s *Service) UpdateImage(
	ctx context.Context,
	propertyID identifiers.ID,
	imageID identifiers.ID,
	input UpdateImage,
) (*Image, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if _, err := s.ensureMutableProperty(
		ctx,
		propertyID,
	); err != nil {
		return nil, err
	}

	if _, err := s.repository.GetImageByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		imageID,
	); err != nil {
		return nil, err
	}

	input.AltText = normalizeOptional(
		input.AltText,
	)

	if err := ValidateUpdateImage(
		input,
	); err != nil {
		return nil, err
	}

	now := s.now()

	if err := s.repository.UpdateImage(
		ctx,
		s.db,
		propertyID,
		imageID,
		input,
		now,
	); err != nil {
		return nil, err
	}

	if input.IsCover {
		if err := s.repository.SetCoverImage(
			ctx,
			s.db,
			propertyID,
			imageID,
			now,
		); err != nil {
			return nil, err
		}
	}

	return s.repository.GetImageByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		imageID,
	)
}

// SetCoverImage explicitly selects a cover image.
func (s *Service) SetCoverImage(
	ctx context.Context,
	propertyID identifiers.ID,
	imageID identifiers.ID,
) (*Image, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if _, err := s.ensureMutableProperty(
		ctx,
		propertyID,
	); err != nil {
		return nil, err
	}

	if _, err := s.repository.GetImageByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		imageID,
	); err != nil {
		return nil, err
	}

	if err := s.repository.SetCoverImage(
		ctx,
		s.db,
		propertyID,
		imageID,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetImageByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		imageID,
	)
}

// DeleteImage removes property image metadata.
//
// Object-storage deletion remains outside this SQL service until the object
// storage/outbox workflow is implemented.
func (s *Service) DeleteImage(
	ctx context.Context,
	propertyID identifiers.ID,
	imageID identifiers.ID,
) error {
	if err := s.ensureReady(); err != nil {
		return err
	}

	if _, err := s.ensureMutableProperty(
		ctx,
		propertyID,
	); err != nil {
		return err
	}

	return s.repository.DeleteImage(
		ctx,
		s.db,
		propertyID,
		imageID,
	)
}

func (s *Service) ensureMutableProperty(
	ctx context.Context,
	propertyID identifiers.ID,
) (*Property, error) {
	property, err := s.repository.GetPropertyByID(
		ctx,
		s.db,
		propertyID,
	)
	if err != nil {
		return nil, err
	}

	if property.IsDeleted() {
		return nil, ErrDeleted(
			propertyID,
		)
	}

	return property, nil
}

func (s *Service) ensurePropertyIdentityAvailable(
	ctx context.Context,
	name string,
	slug string,
	excludeID *identifiers.ID,
) error {
	slugExists, err := s.repository.ExistsPropertyBySlug(
		ctx,
		s.db,
		slug,
		excludeID,
	)
	if err != nil {
		return err
	}

	if slugExists {
		return ErrSlugAlreadyExists(
			slug,
		)
	}

	nameExists, err := s.repository.ExistsPropertyByName(
		ctx,
		s.db,
		name,
		excludeID,
	)
	if err != nil {
		return err
	}

	if nameExists {
		return ErrNameAlreadyExists(
			name,
		)
	}

	return nil
}

// validatePublicationReadiness handles property-level publication requirements.
//
// This intentionally does not query rooms, pricing, or availability. Those
// domains do not exist yet and must not be simulated here.
func validatePublicationReadiness(
	property *Property,
) error {
	if property == nil {
		return errors.New(
			"property must not be nil",
		)
	}

	if property.IsDeleted() {
		return ErrCannotPublish(
			property.ID,
			"deleted property cannot be published",
		)
	}

	if property.IsDeactivated() {
		return ErrCannotPublish(
			property.ID,
			"deactivated property cannot be published",
		)
	}

	if property.Status != StatusActive {
		return ErrCannotPublish(
			property.ID,
			"property must be active before publication",
		)
	}

	if strings.TrimSpace(
		property.Name,
	) == "" {
		return ErrCannotPublish(
			property.ID,
			"property name is required before publication",
		)
	}

	if strings.TrimSpace(
		property.Slug,
	) == "" {
		return ErrCannotPublish(
			property.ID,
			"property slug is required before publication",
		)
	}

	if strings.TrimSpace(
		property.Timezone,
	) == "" {
		return ErrCannotPublish(
			property.ID,
			"property timezone is required before publication",
		)
	}

	if strings.TrimSpace(
		property.Currency,
	) == "" {
		return ErrCannotPublish(
			property.ID,
			"property currency is required before publication",
		)
	}

	if property.Address.CountryCode == nil ||
		strings.TrimSpace(
			*property.Address.CountryCode,
		) == "" {
		return ErrCannotPublish(
			property.ID,
			"property country is required before publication",
		)
	}

	if property.Address.City == nil ||
		strings.TrimSpace(
			*property.Address.City,
		) == "" {
		return ErrCannotPublish(
			property.ID,
			"property city is required before publication",
		)
	}

	return nil
}

func normalizeUpdateProperty(
	input UpdateProperty,
) UpdateProperty {
	input.Name = strings.TrimSpace(
		input.Name,
	)

	input.Slug = NormalizeSlug(
		input.Slug,
	)

	input.Description = normalizeOptional(
		input.Description,
	)

	input.Contact = normalizeContact(
		input.Contact,
	)

	input.Address = normalizeAddress(
		input.Address,
	)

	input.Timezone = strings.TrimSpace(
		input.Timezone,
	)

	input.Currency = NormalizeCurrency(
		input.Currency,
	)

	input.Policies = normalizePolicies(
		input.Policies,
	)

	input.MinimumGuestAge = cloneIntPointer(
		input.MinimumGuestAge,
	)

	return input
}

func applyPropertyUpdate(
	property *Property,
	input UpdateProperty,
) {
	property.Name = input.Name
	property.Slug = input.Slug

	property.Description = cloneStringPointer(
		input.Description,
	)

	property.Contact = cloneContact(
		input.Contact,
	)

	property.Address = cloneAddress(
		input.Address,
	)

	property.Timezone = input.Timezone
	property.Currency = input.Currency

	property.CheckInTime = input.CheckInTime
	property.CheckOutTime = input.CheckOutTime

	property.Policies = clonePolicies(
		input.Policies,
	)

	property.MinimumGuestAge = cloneIntPointer(
		input.MinimumGuestAge,
	)
}

func normalizeContact(
	value Contact,
) Contact {
	return Contact{
		Email: normalizeLowerOptional(
			value.Email,
		),

		Phone: normalizeOptional(
			value.Phone,
		),

		WebsiteURL: normalizeOptional(
			value.WebsiteURL,
		),
	}
}

func normalizeAddress(
	value Address,
) Address {
	result := Address{
		Line1: normalizeOptional(
			value.Line1,
		),

		Line2: normalizeOptional(
			value.Line2,
		),

		City: normalizeOptional(
			value.City,
		),

		Region: normalizeOptional(
			value.Region,
		),

		PostalCode: normalizeOptional(
			value.PostalCode,
		),
	}

	if value.CountryCode != nil {
		countryCode := NormalizeCountryCode(
			*value.CountryCode,
		)

		if countryCode != "" {
			result.CountryCode = &countryCode
		}
	}

	return result
}

func normalizePolicies(
	value Policies,
) Policies {
	return Policies{
		CheckIn: normalizeOptional(
			value.CheckIn,
		),

		CheckOut: normalizeOptional(
			value.CheckOut,
		),

		Cancellation: normalizeOptional(
			value.Cancellation,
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

func normalizeLowerOptional(
	value *string,
) *string {
	if value == nil {
		return nil
	}

	normalized := strings.ToLower(
		strings.TrimSpace(
			*value,
		),
	)

	if normalized == "" {
		return nil
	}

	return &normalized
}

func (s *Service) ensureReady() error {
	if s == nil {
		return errors.New(
			"properties service is not initialized",
		)
	}

	if s.repository == nil {
		return errors.New(
			"properties repository is not initialized",
		)
	}

	if s.db == nil {
		return errors.New(
			"properties database is not initialized",
		)
	}

	if s.clock == nil {
		return errors.New(
			"properties clock is not initialized",
		)
	}

	if s.generateID == nil {
		return errors.New(
			"properties identifier generator is not initialized",
		)
	}

	return nil
}

func (s *Service) now() time.Time {
	return s.clock().UTC()
}
