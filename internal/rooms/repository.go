package rooms

import (
	"context"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

// Repository defines persistence operations for:
//
//   - room types
//   - room amenities
//   - room-type amenity assignments
//   - physical rooms
//
// Implementations should translate expected database conflicts into
// rooms-domain errors rather than exposing raw persistence errors.
type Repository interface {
	// ---------------------------------------------------------------------
	// Room Types
	// ---------------------------------------------------------------------

	CreateRoomType(
		ctx context.Context,
		db database.Querier,
		roomType *RoomType,
	) error

	GetRoomTypeByID(
		ctx context.Context,
		db database.Querier,
		id identifiers.ID,
	) (*RoomType, error)

	// GetRoomTypeByPropertyAndID performs a property-scoped lookup.
	GetRoomTypeByPropertyAndID(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomTypeID identifiers.ID,
	) (*RoomType, error)

	// GetRoomTypeByCode retrieves a non-deleted room type using its stable
	// property-scoped code.
	GetRoomTypeByCode(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		code string,
	) (*RoomType, error)

	ExistsRoomTypeByName(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		name string,
		excludeID *identifiers.ID,
	) (bool, error)

	ExistsRoomTypeByCode(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		code string,
		excludeID *identifiers.ID,
	) (bool, error)

	ListRoomTypes(
		ctx context.Context,
		db database.Querier,
		filter RoomTypeListFilter,
		page pagination.Params,
	) ([]RoomType, int64, error)

	UpdateRoomType(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomTypeID identifiers.ID,
		input UpdateRoomType,
		updatedAt time.Time,
	) error

	UpdateRoomTypeStatus(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomTypeID identifiers.ID,
		status Status,
		updatedAt time.Time,
	) error

	SetRoomTypePublicVisibility(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomTypeID identifiers.ID,
		visible bool,
		updatedAt time.Time,
	) error

	DeactivateRoomType(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomTypeID identifiers.ID,
		deactivatedAt time.Time,
	) error

	ReactivateRoomType(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomTypeID identifiers.ID,
		status Status,
		updatedAt time.Time,
	) error

	// RoomTypeHasRooms reports whether physical rooms still reference this room
	// type.
	RoomTypeHasRooms(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomTypeID identifiers.ID,
	) (bool, error)

	SoftDeleteRoomType(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomTypeID identifiers.ID,
		deletedAt time.Time,
	) error

	// ---------------------------------------------------------------------
	// Room Amenities
	// ---------------------------------------------------------------------

	CreateAmenity(
		ctx context.Context,
		db database.Querier,
		amenity *Amenity,
	) error

	GetAmenityByID(
		ctx context.Context,
		db database.Querier,
		amenityID identifiers.ID,
	) (*Amenity, error)

	GetAmenityByPropertyAndID(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		amenityID identifiers.ID,
	) (*Amenity, error)

	ListAmenities(
		ctx context.Context,
		db database.Querier,
		filter AmenityListFilter,
	) ([]Amenity, error)

	UpdateAmenity(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		amenityID identifiers.ID,
		input UpdateAmenity,
		updatedAt time.Time,
	) error

	// AmenityIsAssigned reports whether one or more room types currently use
	// the amenity.
	AmenityIsAssigned(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		amenityID identifiers.ID,
	) (bool, error)

	DeleteAmenity(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		amenityID identifiers.ID,
	) error

	// ---------------------------------------------------------------------
	// Room Type Amenity Assignments
	// ---------------------------------------------------------------------

	AssignAmenity(
		ctx context.Context,
		db database.Querier,
		assignment RoomTypeAmenity,
	) error

	UnassignAmenity(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomTypeID identifiers.ID,
		amenityID identifiers.ID,
	) error

	// ListRoomTypeAmenities returns amenities assigned to one room type.
	ListRoomTypeAmenities(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomTypeID identifiers.ID,
		publicOnly bool,
	) ([]Amenity, error)

	// ---------------------------------------------------------------------
	// Physical Rooms
	// ---------------------------------------------------------------------

	CreateRoom(
		ctx context.Context,
		db database.Querier,
		room *Room,
	) error

	GetRoomByID(
		ctx context.Context,
		db database.Querier,
		roomID identifiers.ID,
	) (*Room, error)

	GetRoomByPropertyAndID(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomID identifiers.ID,
	) (*Room, error)

	GetRoomByNumber(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		number string,
	) (*Room, error)

	ExistsRoomByNumber(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		number string,
		excludeID *identifiers.ID,
	) (bool, error)

	ListRooms(
		ctx context.Context,
		db database.Querier,
		filter RoomListFilter,
		page pagination.Params,
	) ([]Room, int64, error)

	UpdateRoom(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomID identifiers.ID,
		input UpdateRoom,
		updatedAt time.Time,
	) error

	UpdateRoomStatus(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomID identifiers.ID,
		status Status,
		updatedAt time.Time,
	) error

	UpdateOperationalStatus(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomID identifiers.ID,
		status OperationalStatus,
		updatedAt time.Time,
	) error

	DeactivateRoom(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomID identifiers.ID,
		deactivatedAt time.Time,
	) error

	ReactivateRoom(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomID identifiers.ID,
		status Status,
		updatedAt time.Time,
	) error

	SoftDeleteRoom(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomID identifiers.ID,
		deletedAt time.Time,
	) error
}
