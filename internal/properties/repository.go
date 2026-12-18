package properties

import (
	"context"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

// Repository defines persistence operations for properties, property-level
// amenities, and property-image metadata.
//
// Implementations should translate expected persistence conflicts into
// properties-domain errors rather than exposing raw PostgreSQL errors to
// services or handlers.
type Repository interface {
	// ---------------------------------------------------------------------
	// Properties
	// ---------------------------------------------------------------------

	// CreateProperty persists a new property.
	CreateProperty(
		ctx context.Context,
		db database.Querier,
		property *Property,
	) error

	// GetPropertyByID retrieves a property by its internal identifier.
	//
	// Soft-deleted properties may still be returned because administrative
	// and audit workflows can require historical identity.
	GetPropertyByID(
		ctx context.Context,
		db database.Querier,
		id identifiers.ID,
	) (*Property, error)

	// GetPropertyBySlug retrieves a non-deleted property using its public slug.
	GetPropertyBySlug(
		ctx context.Context,
		db database.Querier,
		slug string,
	) (*Property, error)

	// ExistsPropertyBySlug reports whether another non-deleted property owns
	// the requested slug.
	//
	// excludeID is useful during property updates.
	ExistsPropertyBySlug(
		ctx context.Context,
		db database.Querier,
		slug string,
		excludeID *identifiers.ID,
	) (bool, error)

	// ExistsPropertyByName reports whether another non-deleted property uses
	// the requested name.
	ExistsPropertyByName(
		ctx context.Context,
		db database.Querier,
		name string,
		excludeID *identifiers.ID,
	) (bool, error)

	// ListProperties returns properties matching filter and pagination.
	//
	// total represents the complete matching row count before LIMIT/OFFSET.
	ListProperties(
		ctx context.Context,
		db database.Querier,
		filter ListFilter,
		page pagination.Params,
	) ([]Property, int64, error)

	// UpdateProperty updates general mutable property configuration.
	UpdateProperty(
		ctx context.Context,
		db database.Querier,
		id identifiers.ID,
		input UpdateProperty,
		updatedAt time.Time,
	) error

	// UpdatePropertyStatus changes the operational property status.
	UpdatePropertyStatus(
		ctx context.Context,
		db database.Querier,
		id identifiers.ID,
		status Status,
		updatedAt time.Time,
	) error

	// SetPropertyPublicVisibility changes guest-facing publication state.
	SetPropertyPublicVisibility(
		ctx context.Context,
		db database.Querier,
		id identifiers.ID,
		visible bool,
		updatedAt time.Time,
	) error

	// DeactivateProperty administratively disables a property.
	//
	// Service policy determines whether this operation is currently allowed.
	DeactivateProperty(
		ctx context.Context,
		db database.Querier,
		id identifiers.ID,
		deactivatedAt time.Time,
	) error

	// ReactivateProperty clears administrative deactivation and applies the
	// supplied lifecycle status.
	ReactivateProperty(
		ctx context.Context,
		db database.Querier,
		id identifiers.ID,
		status Status,
		updatedAt time.Time,
	) error

	// SoftDeleteProperty retains property identity for historical references
	// while removing it from normal application operations.
	SoftDeleteProperty(
		ctx context.Context,
		db database.Querier,
		id identifiers.ID,
		deletedAt time.Time,
	) error

	// ---------------------------------------------------------------------
	// Amenities
	// ---------------------------------------------------------------------

	// CreateAmenity persists a property-level amenity.
	CreateAmenity(
		ctx context.Context,
		db database.Querier,
		amenity *Amenity,
	) error

	// GetAmenityByID retrieves an amenity by internal identifier.
	GetAmenityByID(
		ctx context.Context,
		db database.Querier,
		id identifiers.ID,
	) (*Amenity, error)

	// GetAmenityByPropertyAndID performs property-scoped lookup.
	//
	// This should be preferred by nested property routes because it prevents
	// accidentally operating on an amenity belonging to another property.
	GetAmenityByPropertyAndID(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		amenityID identifiers.ID,
	) (*Amenity, error)

	// ListAmenities returns amenities belonging to a property.
	ListAmenities(
		ctx context.Context,
		db database.Querier,
		filter AmenityListFilter,
	) ([]Amenity, error)

	// UpdateAmenity updates mutable amenity information.
	UpdateAmenity(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		amenityID identifiers.ID,
		input UpdateAmenity,
		updatedAt time.Time,
	) error

	// DeleteAmenity removes a property-level amenity.
	DeleteAmenity(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		amenityID identifiers.ID,
	) error

	// ---------------------------------------------------------------------
	// Images
	// ---------------------------------------------------------------------

	// CreateImage registers property-image metadata.
	//
	// The binary image object is handled by object-storage infrastructure.
	CreateImage(
		ctx context.Context,
		db database.Querier,
		image *Image,
	) error

	// GetImageByID retrieves image metadata by internal identifier.
	GetImageByID(
		ctx context.Context,
		db database.Querier,
		id identifiers.ID,
	) (*Image, error)

	// GetImageByPropertyAndID performs property-scoped image lookup.
	GetImageByPropertyAndID(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		imageID identifiers.ID,
	) (*Image, error)

	// ListImages returns ordered property images.
	ListImages(
		ctx context.Context,
		db database.Querier,
		filter ImageListFilter,
	) ([]Image, error)

	// UpdateImage updates mutable image metadata.
	//
	// Changing the actual ObjectKey should be modeled as an explicit storage
	// replacement operation rather than silently changing object identity here.
	UpdateImage(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		imageID identifiers.ID,
		input UpdateImage,
		updatedAt time.Time,
	) error

	// SetCoverImage makes imageID the property's cover image.
	//
	// The PostgreSQL implementation should clear the existing cover and set
	// the requested image within the caller's transaction so the property
	// never commits with two cover images.
	SetCoverImage(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		imageID identifiers.ID,
		updatedAt time.Time,
	) error

	// DeleteImage deletes property-image metadata.
	//
	// Removal of the actual object-storage object should be coordinated by the
	// service/outbox/storage layer rather than hidden inside SQL persistence.
	DeleteImage(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		imageID identifiers.ID,
	) error
}
