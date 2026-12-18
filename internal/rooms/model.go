package rooms

import (
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/platform/identifiers"
)

// Status represents lifecycle state shared by room types and physical rooms.
type Status string

const (
	StatusActive   Status = "ACTIVE"
	StatusInactive Status = "INACTIVE"
)

// Valid reports whether the lifecycle status is supported.
func (s Status) Valid() bool {
	switch s {
	case StatusActive,
		StatusInactive:
		return true
	default:
		return false
	}
}

// String returns the canonical lifecycle status.
func (s Status) String() string {
	return string(s)
}

// ParseStatus normalizes an externally supplied lifecycle status.
func ParseStatus(
	value string,
) Status {
	return Status(
		strings.ToUpper(
			strings.TrimSpace(value),
		),
	)
}

// OperationalStatus represents the current operational state of one physical
// room.
//
// This is intentionally separate from lifecycle Status.
type OperationalStatus string

const (
	OperationalAvailable  OperationalStatus = "AVAILABLE"
	OperationalOccupied   OperationalStatus = "OCCUPIED"
	OperationalDirty      OperationalStatus = "DIRTY"
	OperationalCleaning   OperationalStatus = "CLEANING"
	OperationalInspecting OperationalStatus = "INSPECTING"
	OperationalOutOfOrder OperationalStatus = "OUT_OF_ORDER"
)

// Valid reports whether the operational status is supported.
func (s OperationalStatus) Valid() bool {
	switch s {
	case OperationalAvailable,
		OperationalOccupied,
		OperationalDirty,
		OperationalCleaning,
		OperationalInspecting,
		OperationalOutOfOrder:
		return true
	default:
		return false
	}
}

// String returns the canonical operational status.
func (s OperationalStatus) String() string {
	return string(s)
}

// ParseOperationalStatus normalizes an externally supplied operational state.
func ParseOperationalStatus(
	value string,
) OperationalStatus {
	return OperationalStatus(
		strings.ToUpper(
			strings.TrimSpace(value),
		),
	)
}

// SizeUnit identifies the measurement unit used for room-type floor area.
type SizeUnit string

const (
	SizeUnitSquareMetres SizeUnit = "SQM"
	SizeUnitSquareFeet   SizeUnit = "SQFT"
)

// Valid reports whether the room-size unit is supported.
func (s SizeUnit) Valid() bool {
	switch s {
	case SizeUnitSquareMetres,
		SizeUnitSquareFeet:
		return true
	default:
		return false
	}
}

// String returns the canonical size-unit representation.
func (s SizeUnit) String() string {
	return string(s)
}

// ParseSizeUnit normalizes an externally supplied room-size unit.
func ParseSizeUnit(
	value string,
) SizeUnit {
	return SizeUnit(
		strings.ToUpper(
			strings.TrimSpace(value),
		),
	)
}

// Occupancy describes the guest capacity of a room type.
type Occupancy struct {
	MaxOccupancy int `json:"max_occupancy"`
	MaxAdults    int `json:"max_adults"`
	MaxChildren  int `json:"max_children"`
}

// Allows reports whether a concrete adult/child combination fits this room
// type.
//
// This is only a capacity check. Availability, rate restrictions, and booking
// policy are evaluated by their own domains.
func (o Occupancy) Allows(
	adults int,
	children int,
) bool {
	if adults < 0 || children < 0 {
		return false
	}

	if adults > o.MaxAdults {
		return false
	}

	if children > o.MaxChildren {
		return false
	}

	return adults+children <= o.MaxOccupancy
}

// BedConfiguration describes the initial room-type bed configuration.
//
// BedType and BedCount are intentionally simple at this stage. If room types
// later require several distinct bed layouts, that can become a dedicated
// domain model without changing the physical Room identity.
type BedConfiguration struct {
	Type  *string `json:"type,omitempty"`
	Count *int    `json:"count,omitempty"`
}

// Size describes approximate room floor area.
type Size struct {
	Value *float64  `json:"value,omitempty"`
	Unit  *SizeUnit `json:"unit,omitempty"`
}

// RoomType represents sellable accommodation inventory.
//
// Examples include Standard Queen, Deluxe King, Executive Suite, and Family
// Room.
//
// Individual physical rooms reference a RoomType.
type RoomType struct {
	ID identifiers.ID `json:"id"`

	PropertyID identifiers.ID `json:"property_id"`

	Name        string  `json:"name"`
	Code        string  `json:"code"`
	Description *string `json:"description,omitempty"`

	Status Status `json:"status"`

	Occupancy Occupancy `json:"occupancy"`

	Bed BedConfiguration `json:"bed"`

	Size Size `json:"size"`

	PublicVisible bool `json:"public_visible"`

	SortOrder int `json:"sort_order"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	DeactivatedAt *time.Time `json:"deactivated_at,omitempty"`
	DeletedAt     *time.Time `json:"-"`
}

// IsActive reports whether the room type is operationally active.
func (r RoomType) IsActive() bool {
	return r.Status == StatusActive &&
		r.DeactivatedAt == nil &&
		r.DeletedAt == nil
}

// IsDeactivated reports whether the room type is administratively
// deactivated.
func (r RoomType) IsDeactivated() bool {
	return r.DeactivatedAt != nil
}

// IsDeleted reports whether the room type is soft deleted.
func (r RoomType) IsDeleted() bool {
	return r.DeletedAt != nil
}

// IsPublic reports whether the room type can participate in public
// presentation.
//
// This does not imply availability, inventory, or pricing.
func (r RoomType) IsPublic() bool {
	return r.IsActive() &&
		r.PublicVisible
}

// AllowsOccupancy reports whether a concrete guest composition fits the room
// type.
func (r RoomType) AllowsOccupancy(
	adults int,
	children int,
) bool {
	return r.Occupancy.Allows(
		adults,
		children,
	)
}

// Amenity represents a reusable room/room-type amenity belonging to one
// property.
type Amenity struct {
	ID identifiers.ID `json:"id"`

	PropertyID identifiers.ID `json:"property_id"`

	Name        string  `json:"name"`
	Code        string  `json:"code"`
	Description *string `json:"description,omitempty"`

	PublicVisible bool `json:"public_visible"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Room represents one physical accommodation unit.
type Room struct {
	ID identifiers.ID `json:"id"`

	PropertyID identifiers.ID `json:"property_id"`
	RoomTypeID identifiers.ID `json:"room_type_id"`

	Number string  `json:"number"`
	Name   *string `json:"name,omitempty"`

	Floor    *string `json:"floor,omitempty"`
	Building *string `json:"building,omitempty"`

	Status Status `json:"status"`

	OperationalStatus OperationalStatus `json:"operational_status"`

	Notes *string `json:"notes,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	DeactivatedAt *time.Time `json:"deactivated_at,omitempty"`
	DeletedAt     *time.Time `json:"-"`
}

// IsActive reports whether the physical room is part of active operational
// inventory.
func (r Room) IsActive() bool {
	return r.Status == StatusActive &&
		r.DeactivatedAt == nil &&
		r.DeletedAt == nil
}

// IsDeactivated reports whether the room has been administratively
// deactivated.
func (r Room) IsDeactivated() bool {
	return r.DeactivatedAt != nil
}

// IsDeleted reports whether the room has been soft deleted.
func (r Room) IsDeleted() bool {
	return r.DeletedAt != nil
}

// IsOperationallyAvailable reports whether the room is active and its current
// operational state is AVAILABLE.
//
// This must not be confused with reservation availability for dates. The
// availability domain will determine whether a room type can actually be sold
// for a requested stay.
func (r Room) IsOperationallyAvailable() bool {
	return r.IsActive() &&
		r.OperationalStatus == OperationalAvailable
}

// -------------------------------------------------------------------------
// Room Type Inputs
// -------------------------------------------------------------------------

// CreateRoomTypeInput contains values accepted when creating a room type.
type CreateRoomTypeInput struct {
	Name        string
	Code        string
	Description *string

	Status Status

	Occupancy Occupancy
	Bed       BedConfiguration
	Size      Size

	PublicVisible bool
	SortOrder     int
}

// CreateRoomInput contains values accepted when creating a physical room.
type CreateRoomInput struct {
	RoomTypeID identifiers.ID

	Number string
	Name   *string

	Floor    *string
	Building *string

	Status            Status
	OperationalStatus OperationalStatus

	Notes *string
}

// NewRoomType contains values required to create a room type.
type NewRoomType struct {
	ID identifiers.ID

	PropertyID identifiers.ID

	Name        string
	Code        string
	Description *string

	Status Status

	Occupancy Occupancy

	Bed BedConfiguration

	Size Size

	PublicVisible bool

	SortOrder int
}

// UpdateRoomType contains mutable room-type configuration.
type UpdateRoomType struct {
	Name        string
	Code        string
	Description *string

	Occupancy Occupancy

	Bed BedConfiguration

	Size Size

	SortOrder int
}

// RoomTypeListFilter controls room-type directory queries.
type RoomTypeListFilter struct {
	PropertyID identifiers.ID

	Status *Status

	Search string

	PublicOnly bool

	IncludeDeactivated bool
	IncludeDeleted     bool
}

// -------------------------------------------------------------------------
// Amenity Inputs
// -------------------------------------------------------------------------

// NewAmenity contains values required to create a room amenity.
type NewAmenity struct {
	ID identifiers.ID

	PropertyID identifiers.ID

	Name        string
	Code        string
	Description *string

	PublicVisible bool
}

// UpdateAmenity contains mutable room-amenity information.
type UpdateAmenity struct {
	Name        string
	Code        string
	Description *string

	PublicVisible bool
}

// AmenityListFilter controls room-amenity listing.
type AmenityListFilter struct {
	PropertyID identifiers.ID

	PublicOnly bool
}

// -------------------------------------------------------------------------
// Room Type Amenity Assignment
// -------------------------------------------------------------------------

// RoomTypeAmenity represents the assignment of an amenity to a room type.
//
// PropertyID is retained because the database schema explicitly enforces the
// property boundary across both sides of the association.
type RoomTypeAmenity struct {
	PropertyID identifiers.ID `json:"property_id"`

	RoomTypeID identifiers.ID `json:"room_type_id"`
	AmenityID  identifiers.ID `json:"amenity_id"`

	CreatedAt time.Time `json:"created_at"`
}

// -------------------------------------------------------------------------
// Physical Room Inputs
// -------------------------------------------------------------------------

// NewRoom contains values required to register a physical room.
type NewRoom struct {
	ID identifiers.ID

	PropertyID identifiers.ID
	RoomTypeID identifiers.ID

	Number string
	Name   *string

	Floor    *string
	Building *string

	Status Status

	OperationalStatus OperationalStatus

	Notes *string
}

// UpdateRoom contains mutable physical-room configuration.
//
// Lifecycle and operational-status changes use dedicated operations because
// they represent different business transitions.
type UpdateRoom struct {
	RoomTypeID identifiers.ID

	Number string
	Name   *string

	Floor    *string
	Building *string

	Notes *string
}

// RoomListFilter controls physical-room directory queries.
type RoomListFilter struct {
	PropertyID identifiers.ID

	RoomTypeID *identifiers.ID

	Status *Status

	OperationalStatus *OperationalStatus

	Floor    *string
	Building *string

	Search string

	IncludeDeactivated bool
	IncludeDeleted     bool
}

// -------------------------------------------------------------------------
// Public Room Type Representation
// -------------------------------------------------------------------------

// PublicRoomType is the guest-facing representation of sellable room-type
// information.
//
// It deliberately does not expose physical room IDs/numbers or internal
// lifecycle metadata.
type PublicRoomType struct {
	ID identifiers.ID `json:"id"`

	PropertyID identifiers.ID `json:"property_id"`

	Name        string  `json:"name"`
	Code        string  `json:"code"`
	Description *string `json:"description,omitempty"`

	Occupancy Occupancy `json:"occupancy"`

	Bed BedConfiguration `json:"bed"`

	Size Size `json:"size"`

	Amenities []Amenity `json:"amenities,omitempty"`
}

// Public converts the room type into a guest-facing representation.
func (r RoomType) Public(
	amenities []Amenity,
) PublicRoomType {
	return PublicRoomType{
		ID: r.ID,

		PropertyID: r.PropertyID,

		Name: r.Name,
		Code: r.Code,

		Description: cloneStringPointer(
			r.Description,
		),

		Occupancy: r.Occupancy,

		Bed: cloneBedConfiguration(
			r.Bed,
		),

		Size: cloneSize(
			r.Size,
		),

		Amenities: cloneAmenities(
			amenities,
		),
	}
}

// -------------------------------------------------------------------------
// Normalization Helpers
// -------------------------------------------------------------------------

// NormalizeRoomTypeCode converts a room-type code to canonical form.
func NormalizeRoomTypeCode(
	value string,
) string {
	return strings.ToLower(
		strings.TrimSpace(value),
	)
}

// NormalizeAmenityCode converts a room-amenity code to canonical form.
func NormalizeAmenityCode(
	value string,
) string {
	return strings.ToLower(
		strings.TrimSpace(value),
	)
}

// NormalizeRoomNumber trims a physical room number.
//
// Room numbers remain case-preserving for display even though database
// uniqueness is case-insensitive within a property.
func NormalizeRoomNumber(
	value string,
) string {
	return strings.TrimSpace(value)
}

// NormalizeSizeUnit converts a supplied size unit to canonical form.
func NormalizeSizeUnit(
	value string,
) SizeUnit {
	return ParseSizeUnit(value)
}

// -------------------------------------------------------------------------
// Defensive Copy Helpers
// -------------------------------------------------------------------------

func cloneBedConfiguration(
	value BedConfiguration,
) BedConfiguration {
	return BedConfiguration{
		Type: cloneStringPointer(
			value.Type,
		),

		Count: cloneIntPointer(
			value.Count,
		),
	}
}

func cloneSize(
	value Size,
) Size {
	result := Size{
		Value: cloneFloatPointer(
			value.Value,
		),
	}

	if value.Unit != nil {
		unit := *value.Unit
		result.Unit = &unit
	}

	return result
}

func cloneAmenities(
	values []Amenity,
) []Amenity {
	if values == nil {
		return nil
	}

	result := make(
		[]Amenity,
		len(values),
	)

	for index := range values {
		result[index] = values[index]

		result[index].Description = cloneStringPointer(
			values[index].Description,
		)
	}

	return result
}

func cloneStringPointer(
	value *string,
) *string {
	if value == nil {
		return nil
	}

	cloned := *value
	return &cloned
}

func cloneIntPointer(
	value *int,
) *int {
	if value == nil {
		return nil
	}

	cloned := *value
	return &cloned
}

func cloneFloatPointer(
	value *float64,
) *float64 {
	if value == nil {
		return nil
	}

	cloned := *value
	return &cloned
}

func cloneIdentifierPointer(
	value *identifiers.ID,
) *identifiers.ID {
	if value == nil {
		return nil
	}

	cloned := *value
	return &cloned
}
