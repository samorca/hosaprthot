package rooms

import (
	"fmt"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

const (
	resourceRoomType = "room type"
	resourceAmenity  = "room amenity"
	resourceRoom     = "room"

	operationRoomTypeCreate     = "rooms.type.create"
	operationRoomTypeGet        = "rooms.type.get"
	operationRoomTypeUpdate     = "rooms.type.update"
	operationRoomTypeActivate   = "rooms.type.activate"
	operationRoomTypeDeactivate = "rooms.type.deactivate"
	operationRoomTypeDelete     = "rooms.type.delete"
	operationRoomTypePublish    = "rooms.type.publish"
	operationRoomTypeUnpublish  = "rooms.type.unpublish"

	operationAmenityCreate   = "rooms.amenity.create"
	operationAmenityGet      = "rooms.amenity.get"
	operationAmenityUpdate   = "rooms.amenity.update"
	operationAmenityDelete   = "rooms.amenity.delete"
	operationAmenityAssign   = "rooms.amenity.assign"
	operationAmenityUnassign = "rooms.amenity.unassign"

	operationRoomCreate            = "rooms.create"
	operationRoomGet               = "rooms.get"
	operationRoomUpdate            = "rooms.update"
	operationRoomActivate          = "rooms.activate"
	operationRoomDeactivate        = "rooms.deactivate"
	operationRoomDelete            = "rooms.delete"
	operationRoomOperationalStatus = "rooms.operational_status"
)

// -------------------------------------------------------------------------
// Room Type Errors
// -------------------------------------------------------------------------

// ErrRoomTypeNotFound reports a missing room type.
func ErrRoomTypeNotFound(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.NotFound(
		resourceRoomType,
		id.String(),
	).WithOperation(
		operationRoomTypeGet,
	)
}

// ErrRoomTypePropertyMismatch prevents a room type belonging to one property
// from being exposed or manipulated through another property's resource path.
func ErrRoomTypePropertyMismatch() *apperrors.AppError {
	return apperrors.NotFound(
		resourceRoomType,
		"",
	).WithOperation(
		operationRoomTypeGet,
	)
}

// ErrRoomTypeNameAlreadyExists reports duplicate non-deleted room-type names
// within one property.
func ErrRoomTypeNameAlreadyExists(
	propertyID identifiers.ID,
	name string,
) *apperrors.AppError {
	return apperrors.AlreadyExists(
		resourceRoomType,
	).WithOperation(
		operationRoomTypeCreate,
	).WithResource(
		resourceRoomType,
	).WithResourceID(
		propertyID.String(),
	).WithDetails(
		map[string]any{
			"name": fmt.Sprintf(
				"room type name %q already exists for this property",
				name,
			),
		},
	)
}

// ErrRoomTypeCodeAlreadyExists reports duplicate room-type codes within one
// property.
func ErrRoomTypeCodeAlreadyExists(
	propertyID identifiers.ID,
	code string,
) *apperrors.AppError {
	return apperrors.AlreadyExists(
		resourceRoomType,
	).WithOperation(
		operationRoomTypeCreate,
	).WithResource(
		resourceRoomType,
	).WithResourceID(
		propertyID.String(),
	).WithDetails(
		map[string]any{
			"code": fmt.Sprintf(
				"room type code %q already exists for this property",
				code,
			),
		},
	)
}

// ErrInvalidRoomTypeStatus reports an unsupported room-type lifecycle status.
func ErrInvalidRoomTypeStatus(
	status Status,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"room type contains invalid fields",
		map[string]any{
			"status": fmt.Sprintf(
				"%q is not a supported room type status",
				status,
			),
		},
	).WithOperation(
		operationRoomTypeUpdate,
	).WithResource(
		resourceRoomType,
	)
}

// ErrInvalidRoomTypeTransition reports an illegal lifecycle transition.
func ErrInvalidRoomTypeTransition(
	from Status,
	to Status,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		fmt.Sprintf(
			"room type cannot transition from %s to %s",
			from,
			to,
		),
	).WithOperation(
		operationRoomTypeUpdate,
	).WithResource(
		resourceRoomType,
	).WithDetails(
		map[string]any{
			"current_status":   from.String(),
			"requested_status": to.String(),
		},
	)
}

// ErrRoomTypeAlreadyDeactivated reports repeated administrative deactivation.
func ErrRoomTypeAlreadyDeactivated(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"room type is already deactivated",
	).WithOperation(
		operationRoomTypeDeactivate,
	).WithResource(
		resourceRoomType,
	).WithResourceID(
		id.String(),
	)
}

// ErrRoomTypeNotDeactivated reports an attempt to reactivate a room type that
// was not administratively deactivated.
func ErrRoomTypeNotDeactivated(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"room type is not deactivated",
	).WithOperation(
		operationRoomTypeActivate,
	).WithResource(
		resourceRoomType,
	).WithResourceID(
		id.String(),
	)
}

// ErrRoomTypeDeleted reports an operation against a soft-deleted room type.
func ErrRoomTypeDeleted(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"room type has been deleted",
	).WithOperation(
		operationRoomTypeUpdate,
	).WithResource(
		resourceRoomType,
	).WithResourceID(
		id.String(),
	)
}

// ErrRoomTypeInUse prevents deletion when physical rooms still reference the
// room type.
//
// The repository/database can detect the foreign-key conflict, while the
// service may perform a more intentional precondition check.
func ErrRoomTypeInUse(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"room type is still assigned to physical rooms",
	).WithOperation(
		operationRoomTypeDelete,
	).WithResource(
		resourceRoomType,
	).WithResourceID(
		id.String(),
	)
}

// ErrRoomTypeCannotPublish reports unmet room-type publication requirements.
func ErrRoomTypeCannotPublish(
	id identifiers.ID,
	reason string,
) *apperrors.AppError {
	if reason == "" {
		reason = "room type is not ready for public publication"
	}

	return apperrors.PreconditionFailed(
		reason,
	).WithOperation(
		operationRoomTypePublish,
	).WithResource(
		resourceRoomType,
	).WithResourceID(
		id.String(),
	)
}

// ErrRoomTypePersistence wraps an unexpected room-type persistence failure.
func ErrRoomTypePersistence(
	operation string,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operation,
	).WithResource(
		resourceRoomType,
	)
}

// -------------------------------------------------------------------------
// Amenity Errors
// -------------------------------------------------------------------------

// ErrAmenityNotFound reports a missing room amenity.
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

// ErrAmenityPropertyMismatch hides cross-property amenity existence.
func ErrAmenityPropertyMismatch() *apperrors.AppError {
	return apperrors.NotFound(
		resourceAmenity,
		"",
	).WithOperation(
		operationAmenityGet,
	)
}

// ErrAmenityNameAlreadyExists reports a duplicate room-amenity name within a
// property.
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
				"room amenity name %q already exists for this property",
				name,
			),
		},
	)
}

// ErrAmenityCodeAlreadyExists reports a duplicate room-amenity code within a
// property.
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
				"room amenity code %q already exists for this property",
				code,
			),
		},
	)
}

// ErrAmenityAlreadyAssigned reports an attempt to assign the same amenity to a
// room type more than once.
func ErrAmenityAlreadyAssigned(
	roomTypeID identifiers.ID,
	amenityID identifiers.ID,
) *apperrors.AppError {
	return apperrors.AlreadyExists(
		"room type amenity assignment",
	).WithOperation(
		operationAmenityAssign,
	).WithResource(
		resourceRoomType,
	).WithResourceID(
		roomTypeID.String(),
	).WithDetails(
		map[string]any{
			"amenity_id": amenityID.String(),
		},
	)
}

// ErrAmenityNotAssigned reports an attempt to remove an association that does
// not exist.
func ErrAmenityNotAssigned(
	roomTypeID identifiers.ID,
	amenityID identifiers.ID,
) *apperrors.AppError {
	return apperrors.NotFound(
		"room type amenity assignment",
		amenityID.String(),
	).WithOperation(
		operationAmenityUnassign,
	).WithResourceID(
		roomTypeID.String(),
	)
}

// ErrAmenityAssignmentPropertyMismatch prevents cross-property room-type
// amenity assignments.
func ErrAmenityAssignmentPropertyMismatch() *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"room type and amenity must belong to the same property",
	).WithOperation(
		operationAmenityAssign,
	)
}

// ErrAmenityInUse prevents deletion of an amenity while it remains assigned to
// room types when the service chooses not to cascade that business operation.
func ErrAmenityInUse(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"room amenity is still assigned to room types",
	).WithOperation(
		operationAmenityDelete,
	).WithResource(
		resourceAmenity,
	).WithResourceID(
		id.String(),
	)
}

// ErrAmenityPersistence wraps an unexpected room-amenity persistence failure.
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

// -------------------------------------------------------------------------
// Physical Room Errors
// -------------------------------------------------------------------------

// ErrRoomNotFound reports a missing physical room.
func ErrRoomNotFound(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.NotFound(
		resourceRoom,
		id.String(),
	).WithOperation(
		operationRoomGet,
	)
}

// ErrRoomPropertyMismatch prevents a physical room belonging to one property
// from being accessed through another property's resource path.
func ErrRoomPropertyMismatch() *apperrors.AppError {
	return apperrors.NotFound(
		resourceRoom,
		"",
	).WithOperation(
		operationRoomGet,
	)
}

// ErrRoomNumberAlreadyExists reports a duplicate physical room number within
// one property.
func ErrRoomNumberAlreadyExists(
	propertyID identifiers.ID,
	number string,
) *apperrors.AppError {
	return apperrors.AlreadyExists(
		resourceRoom,
	).WithOperation(
		operationRoomCreate,
	).WithResource(
		resourceRoom,
	).WithResourceID(
		propertyID.String(),
	).WithDetails(
		map[string]any{
			"number": fmt.Sprintf(
				"room number %q already exists for this property",
				number,
			),
		},
	)
}

// ErrRoomTypePropertyMismatch reports an attempt to assign a physical room to
// a room type belonging to another property.
func ErrRoomAssignmentPropertyMismatch() *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"room and room type must belong to the same property",
	).WithOperation(
		operationRoomUpdate,
	)
}

// ErrInvalidRoomStatus reports an unsupported physical-room lifecycle status.
func ErrInvalidRoomStatus(
	status Status,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"room contains invalid fields",
		map[string]any{
			"status": fmt.Sprintf(
				"%q is not a supported room status",
				status,
			),
		},
	).WithOperation(
		operationRoomUpdate,
	).WithResource(
		resourceRoom,
	)
}

// ErrInvalidOperationalStatus reports an unsupported room operational status.
func ErrInvalidOperationalStatus(
	status OperationalStatus,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"room contains invalid fields",
		map[string]any{
			"operational_status": fmt.Sprintf(
				"%q is not a supported room operational status",
				status,
			),
		},
	).WithOperation(
		operationRoomOperationalStatus,
	).WithResource(
		resourceRoom,
	)
}

// ErrInvalidRoomTransition reports an invalid room lifecycle transition.
func ErrInvalidRoomTransition(
	from Status,
	to Status,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		fmt.Sprintf(
			"room cannot transition from %s to %s",
			from,
			to,
		),
	).WithOperation(
		operationRoomUpdate,
	).WithResource(
		resourceRoom,
	).WithDetails(
		map[string]any{
			"current_status":   from.String(),
			"requested_status": to.String(),
		},
	)
}

// ErrInvalidOperationalTransition reports an invalid physical-room
// operational-state transition.
//
// The service layer owns the transition graph because housekeeping, stay, and
// maintenance workflows will eventually contribute additional requirements.
func ErrInvalidOperationalTransition(
	from OperationalStatus,
	to OperationalStatus,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		fmt.Sprintf(
			"room operational status cannot transition from %s to %s",
			from,
			to,
		),
	).WithOperation(
		operationRoomOperationalStatus,
	).WithResource(
		resourceRoom,
	).WithDetails(
		map[string]any{
			"current_status":   from.String(),
			"requested_status": to.String(),
		},
	)
}

// ErrRoomAlreadyDeactivated reports repeated administrative deactivation.
func ErrRoomAlreadyDeactivated(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"room is already deactivated",
	).WithOperation(
		operationRoomDeactivate,
	).WithResource(
		resourceRoom,
	).WithResourceID(
		id.String(),
	)
}

// ErrRoomNotDeactivated reports an attempt to reactivate a room that was not
// deactivated.
func ErrRoomNotDeactivated(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"room is not deactivated",
	).WithOperation(
		operationRoomActivate,
	).WithResource(
		resourceRoom,
	).WithResourceID(
		id.String(),
	)
}

// ErrRoomDeleted reports an operation against a soft-deleted physical room.
func ErrRoomDeleted(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"room has been deleted",
	).WithOperation(
		operationRoomUpdate,
	).WithResource(
		resourceRoom,
	).WithResourceID(
		id.String(),
	)
}

// ErrRoomOccupied reports an operation that cannot be performed while a room
// is operationally occupied.
//
// Later the stays domain will provide the authoritative occupancy transition
// workflow.
func ErrRoomOccupied(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"room cannot perform this operation while occupied",
	).WithOperation(
		operationRoomUpdate,
	).WithResource(
		resourceRoom,
	).WithResourceID(
		id.String(),
	)
}

// ErrRoomPersistence wraps an unexpected physical-room persistence failure.
func ErrRoomPersistence(
	operation string,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operation,
	).WithResource(
		resourceRoom,
	)
}
