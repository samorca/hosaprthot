package properties

import (
	"fmt"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

const (
	resourceProperty = "property"
	resourceAmenity  = "property amenity"
	resourceImage    = "property image"

	operationPropertyCreate     = "properties.create"
	operationPropertyGet        = "properties.get"
	operationPropertyUpdate     = "properties.update"
	operationPropertyActivate   = "properties.activate"
	operationPropertyDeactivate = "properties.deactivate"
	operationPropertyDelete     = "properties.delete"
	operationPropertyPublish    = "properties.publish"
	operationPropertyUnpublish  = "properties.unpublish"

	operationAmenityCreate = "properties.amenity.create"
	operationAmenityGet    = "properties.amenity.get"
	operationAmenityUpdate = "properties.amenity.update"
	operationAmenityDelete = "properties.amenity.delete"

	operationImageCreate   = "properties.image.create"
	operationImageGet      = "properties.image.get"
	operationImageUpdate   = "properties.image.update"
	operationImageDelete   = "properties.image.delete"
	operationImageSetCover = "properties.image.set_cover"
)

// ErrNotFound reports that a property could not be found.
func ErrNotFound(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.NotFound(
		resourceProperty,
		id.String(),
	).WithOperation(
		operationPropertyGet,
	)
}

// ErrSlugAlreadyExists reports that another property already owns the
// requested public slug.
func ErrSlugAlreadyExists(
	slug string,
) *apperrors.AppError {
	return apperrors.AlreadyExists(
		resourceProperty,
	).WithOperation(
		operationPropertyCreate,
	).WithResource(
		resourceProperty,
	).WithDetails(
		map[string]any{
			"slug": fmt.Sprintf(
				"property slug %q is already in use",
				slug,
			),
		},
	)
}

// ErrNameAlreadyExists reports that another non-deleted property already uses
// the requested name.
//
// Property names are not primary identifiers, but the initial schema prevents
// ambiguous duplicate active/non-deleted names.
func ErrNameAlreadyExists(
	name string,
) *apperrors.AppError {
	return apperrors.AlreadyExists(
		resourceProperty,
	).WithOperation(
		operationPropertyCreate,
	).WithDetails(
		map[string]any{
			"name": fmt.Sprintf(
				"property name %q is already in use",
				name,
			),
		},
	)
}

// ErrInvalidStatus reports an unsupported property lifecycle status.
func ErrInvalidStatus(
	status Status,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"property contains invalid fields",
		map[string]any{
			"status": fmt.Sprintf(
				"%q is not a supported property status",
				status,
			),
		},
	).WithOperation(
		operationPropertyUpdate,
	).WithResource(
		resourceProperty,
	)
}

// ErrInvalidTransition reports an unsupported property lifecycle transition.
func ErrInvalidTransition(
	from Status,
	to Status,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		fmt.Sprintf(
			"property cannot transition from %s to %s",
			from,
			to,
		),
	).WithOperation(
		operationPropertyUpdate,
	).WithResource(
		resourceProperty,
	).WithDetails(
		map[string]any{
			"current_status":   from.String(),
			"requested_status": to.String(),
		},
	)
}

// ErrAlreadyDeactivated reports an attempt to deactivate an already
// deactivated property.
func ErrAlreadyDeactivated(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"property is already deactivated",
	).WithOperation(
		operationPropertyDeactivate,
	).WithResource(
		resourceProperty,
	).WithResourceID(
		id.String(),
	)
}

// ErrNotDeactivated reports an operation requiring a deactivated property when
// the property has not been deactivated.
func ErrNotDeactivated(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"property is not deactivated",
	).WithOperation(
		operationPropertyActivate,
	).WithResource(
		resourceProperty,
	).WithResourceID(
		id.String(),
	)
}

// ErrDeleted reports an operation attempted against a soft-deleted property.
func ErrDeleted(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"property has been deleted",
	).WithOperation(
		operationPropertyUpdate,
	).WithResource(
		resourceProperty,
	).WithResourceID(
		id.String(),
	)
}

// ErrCannotPublish indicates that a property does not currently satisfy
// property-level publication requirements.
//
// Detailed publication rules are enforced by the service layer.
func ErrCannotPublish(
	id identifiers.ID,
	reason string,
) *apperrors.AppError {
	if reason == "" {
		reason = "property is not ready for public publication"
	}

	return apperrors.PreconditionFailed(
		reason,
	).WithOperation(
		operationPropertyPublish,
	).WithResource(
		resourceProperty,
	).WithResourceID(
		id.String(),
	)
}

// ErrCannotDelete indicates that the current property lifecycle does not allow
// deletion.
//
// Later domains may add additional restrictions, such as active reservations
// or stays, before a property can be deleted.
func ErrCannotDelete(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"property cannot be deleted in its current state",
	).WithOperation(
		operationPropertyDelete,
	).WithResource(
		resourceProperty,
	).WithResourceID(
		id.String(),
	)
}

// ErrAmenityNotFound reports a missing property amenity.
func ErrAmenityNotFound(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.NotFound(
		resourceAmenity,
		id.String(),
	).WithOperation(
		operationAmenityGet,
	)
}

// ErrAmenityCodeAlreadyExists reports a duplicate property-scoped amenity
// code.
func ErrAmenityCodeAlreadyExists(
	propertyID identifiers.ID,
	code string,
) *apperrors.AppError {
	return apperrors.AlreadyExists(
		resourceAmenity,
	).WithOperation(
		operationAmenityCreate,
	).WithResource(
		resourceAmenity,
	).WithResourceID(
		propertyID.String(),
	).WithDetails(
		map[string]any{
			"code": fmt.Sprintf(
				"amenity code %q already exists for this property",
				code,
			),
		},
	)
}

// ErrAmenityNameAlreadyExists reports a duplicate property-scoped amenity
// name.
func ErrAmenityNameAlreadyExists(
	propertyID identifiers.ID,
	name string,
) *apperrors.AppError {
	return apperrors.AlreadyExists(
		resourceAmenity,
	).WithOperation(
		operationAmenityCreate,
	).WithResource(
		resourceAmenity,
	).WithResourceID(
		propertyID.String(),
	).WithDetails(
		map[string]any{
			"name": fmt.Sprintf(
				"amenity name %q already exists for this property",
				name,
			),
		},
	)
}

// ErrAmenityPropertyMismatch prevents an amenity belonging to one property
// from being manipulated through another property's resource path.
func ErrAmenityPropertyMismatch() *apperrors.AppError {
	return apperrors.NotFound(
		resourceAmenity,
		"",
	).WithOperation(
		operationAmenityGet,
	)
}

// ErrImageNotFound reports a missing property image.
func ErrImageNotFound(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.NotFound(
		resourceImage,
		id.String(),
	).WithOperation(
		operationImageGet,
	)
}

// ErrImageObjectAlreadyExists reports that the referenced object-storage key is
// already associated with a property image.
func ErrImageObjectAlreadyExists() *apperrors.AppError {
	return apperrors.AlreadyExists(
		resourceImage,
	).WithOperation(
		operationImageCreate,
	).WithDetails(
		map[string]any{
			"object_key": "image object is already registered",
		},
	)
}

// ErrImagePropertyMismatch prevents an image belonging to one property from
// being manipulated through another property's resource path.
func ErrImagePropertyMismatch() *apperrors.AppError {
	return apperrors.NotFound(
		resourceImage,
		"",
	).WithOperation(
		operationImageGet,
	)
}

// ErrCoverImageConflict reports an operation that would violate the
// one-cover-image-per-property invariant.
//
// The service/repository can normally solve this transactionally by clearing
// the previous cover before assigning the new cover. This error remains useful
// for unexpected conflicts or future conditional operations.
func ErrCoverImageConflict(
	propertyID identifiers.ID,
) *apperrors.AppError {
	return apperrors.Conflict(
		"property already has a cover image",
	).WithOperation(
		operationImageSetCover,
	).WithResource(
		resourceImage,
	).WithResourceID(
		propertyID.String(),
	)
}

// ErrPersistence converts an unexpected persistence failure into a client-safe
// INTERNAL application error.
//
// The underlying PostgreSQL error remains available through the wrapped error
// chain for structured internal logging.
func ErrPersistence(
	operation string,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operation,
	).WithResource(
		resourceProperty,
	)
}

// ErrAmenityPersistence converts an unexpected amenity-persistence failure.
func ErrAmenityPersistence(
	operation string,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operation,
	).WithResource(
		resourceAmenity,
	)
}

// ErrImagePersistence converts an unexpected image-persistence failure.
func ErrImagePersistence(
	operation string,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operation,
	).WithResource(
		resourceImage,
	)
}
