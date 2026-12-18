package rooms

import (
	"regexp"
	"strings"

	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/validation"
)

const (
	maxRoomTypeNameLength        = 150
	maxRoomTypeCodeLength        = 64
	maxRoomTypeDescriptionLength = 5000

	maxBedTypeLength = 64

	maxRoomAmenityNameLength        = 120
	maxRoomAmenityCodeLength        = 100
	maxRoomAmenityDescriptionLength = 2000

	maxRoomNumberLength   = 64
	maxRoomNameLength     = 120
	maxRoomFloorLength    = 32
	maxRoomBuildingLength = 100
	maxRoomNotesLength    = 5000

	maxOccupancy = 100
	maxBedCount  = 50

	maxRoomSize = 100000

	maxSortOrder = 1000000
)

var (
	roomTypeCodePattern = regexp.MustCompile(
		`^[a-z0-9]+(?:[._-][a-z0-9]+)*$`,
	)

	amenityCodePattern = regexp.MustCompile(
		`^[a-z0-9]+(?:[._-][a-z0-9]+)*$`,
	)
)

// -------------------------------------------------------------------------
// Room Type Validation
// -------------------------------------------------------------------------

// ValidateNewRoomType validates a room type before creation.
func ValidateNewRoomType(
	input NewRoomType,
) error {
	var v validation.Validator

	v.Check(
		!input.ID.IsZero(),
		"id",
		"is required",
	)

	v.Check(
		!input.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	validateRoomTypeName(
		&v,
		input.Name,
	)

	validateRoomTypeCode(
		&v,
		input.Code,
	)

	validateOptionalText(
		&v,
		"description",
		input.Description,
		maxRoomTypeDescriptionLength,
	)

	validateLifecycleStatus(
		&v,
		input.Status,
	)

	validateOccupancy(
		&v,
		input.Occupancy,
	)

	validateBedConfiguration(
		&v,
		input.Bed,
	)

	validateSize(
		&v,
		input.Size,
	)

	validateSortOrder(
		&v,
		input.SortOrder,
	)

	return v.Error()
}

// ValidateUpdateRoomType validates mutable room-type configuration.
//
// Lifecycle status and public visibility are intentionally handled by their own
// service operations.
func ValidateUpdateRoomType(
	input UpdateRoomType,
) error {
	var v validation.Validator

	validateRoomTypeName(
		&v,
		input.Name,
	)

	validateRoomTypeCode(
		&v,
		input.Code,
	)

	validateOptionalText(
		&v,
		"description",
		input.Description,
		maxRoomTypeDescriptionLength,
	)

	validateOccupancy(
		&v,
		input.Occupancy,
	)

	validateBedConfiguration(
		&v,
		input.Bed,
	)

	validateSize(
		&v,
		input.Size,
	)

	validateSortOrder(
		&v,
		input.SortOrder,
	)

	return v.Error()
}

// ValidateStatus validates a room/room-type lifecycle status.
func ValidateStatus(
	status Status,
) error {
	var v validation.Validator

	validateLifecycleStatus(
		&v,
		status,
	)

	return v.Error()
}

// ValidateOperationalStatus validates a physical-room operational status.
func ValidateOperationalStatus(
	status OperationalStatus,
) error {
	var v validation.Validator

	validateOperationalStatus(
		&v,
		status,
	)

	return v.Error()
}

func validateRoomTypeName(
	v *validation.Validator,
	name string,
) {
	name = strings.TrimSpace(name)

	v.Required(
		"name",
		name,
	)

	if name == "" {
		return
	}

	v.MaxLength(
		"name",
		name,
		maxRoomTypeNameLength,
	)
}

func validateRoomTypeCode(
	v *validation.Validator,
	code string,
) {
	code = NormalizeRoomTypeCode(code)

	v.Required(
		"code",
		code,
	)

	if code == "" {
		return
	}

	v.MaxLength(
		"code",
		code,
		maxRoomTypeCodeLength,
	)

	v.Matches(
		"code",
		code,
		roomTypeCodePattern,
		"must contain lowercase letters, numbers, dots, underscores, or hyphen separators",
	)
}

func validateLifecycleStatus(
	v *validation.Validator,
	status Status,
) {
	v.Check(
		status.Valid(),
		"status",
		"contains an unsupported value",
	)
}

// -------------------------------------------------------------------------
// Occupancy
// -------------------------------------------------------------------------

func validateOccupancy(
	v *validation.Validator,
	occupancy Occupancy,
) {
	v.IntBetween(
		"max_occupancy",
		occupancy.MaxOccupancy,
		1,
		maxOccupancy,
	)

	v.IntBetween(
		"max_adults",
		occupancy.MaxAdults,
		1,
		maxOccupancy,
	)

	v.IntBetween(
		"max_children",
		occupancy.MaxChildren,
		0,
		maxOccupancy,
	)

	if occupancy.MaxAdults >
		occupancy.MaxOccupancy {
		v.Add(
			"max_adults",
			"must not exceed maximum occupancy",
		)
	}

	if occupancy.MaxChildren >
		occupancy.MaxOccupancy {
		v.Add(
			"max_children",
			"must not exceed maximum occupancy",
		)
	}

	if occupancy.MaxAdults+
		occupancy.MaxChildren <
		occupancy.MaxOccupancy {
		v.Add(
			"max_occupancy",
			"must be reachable within the configured adult and child limits",
		)
	}
}

// -------------------------------------------------------------------------
// Bed Configuration
// -------------------------------------------------------------------------

func validateBedConfiguration(
	v *validation.Validator,
	bed BedConfiguration,
) {
	if bed.Type == nil &&
		bed.Count == nil {
		return
	}

	if bed.Type == nil {
		v.Add(
			"bed_type",
			"is required when bed_count is provided",
		)
	}

	if bed.Count == nil {
		v.Add(
			"bed_count",
			"is required when bed_type is provided",
		)
	}

	if bed.Type != nil {
		bedType := strings.TrimSpace(
			*bed.Type,
		)

		v.Required(
			"bed_type",
			bedType,
		)

		if bedType != "" {
			v.MaxLength(
				"bed_type",
				bedType,
				maxBedTypeLength,
			)
		}
	}

	if bed.Count != nil {
		v.IntBetween(
			"bed_count",
			*bed.Count,
			1,
			maxBedCount,
		)
	}
}

// -------------------------------------------------------------------------
// Room Size
// -------------------------------------------------------------------------

func validateSize(
	v *validation.Validator,
	size Size,
) {
	if size.Value == nil &&
		size.Unit == nil {
		return
	}

	if size.Value == nil {
		v.Add(
			"size_value",
			"is required when size_unit is provided",
		)
	}

	if size.Unit == nil {
		v.Add(
			"size_unit",
			"is required when size_value is provided",
		)
	}

	if size.Value != nil {
		if *size.Value <= 0 {
			v.Add(
				"size_value",
				"must be greater than zero",
			)
		}

		if *size.Value > maxRoomSize {
			v.Add(
				"size_value",
				"is unreasonably large",
			)
		}
	}

	if size.Unit != nil {
		v.Check(
			size.Unit.Valid(),
			"size_unit",
			"contains an unsupported value",
		)
	}
}

func validateSortOrder(
	v *validation.Validator,
	sortOrder int,
) {
	v.IntBetween(
		"sort_order",
		sortOrder,
		0,
		maxSortOrder,
	)
}

// -------------------------------------------------------------------------
// Room Amenity Validation
// -------------------------------------------------------------------------

// ValidateNewAmenity validates a reusable room amenity.
func ValidateNewAmenity(
	input NewAmenity,
) error {
	var v validation.Validator

	v.Check(
		!input.ID.IsZero(),
		"id",
		"is required",
	)

	v.Check(
		!input.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	validateAmenityName(
		&v,
		input.Name,
	)

	validateAmenityCode(
		&v,
		input.Code,
	)

	validateOptionalText(
		&v,
		"description",
		input.Description,
		maxRoomAmenityDescriptionLength,
	)

	return v.Error()
}

// ValidateUpdateAmenity validates mutable room-amenity information.
func ValidateUpdateAmenity(
	input UpdateAmenity,
) error {
	var v validation.Validator

	validateAmenityName(
		&v,
		input.Name,
	)

	validateAmenityCode(
		&v,
		input.Code,
	)

	validateOptionalText(
		&v,
		"description",
		input.Description,
		maxRoomAmenityDescriptionLength,
	)

	return v.Error()
}

func validateAmenityName(
	v *validation.Validator,
	name string,
) {
	name = strings.TrimSpace(name)

	v.Required(
		"name",
		name,
	)

	if name == "" {
		return
	}

	v.MaxLength(
		"name",
		name,
		maxRoomAmenityNameLength,
	)
}

func validateAmenityCode(
	v *validation.Validator,
	code string,
) {
	code = NormalizeAmenityCode(code)

	v.Required(
		"code",
		code,
	)

	if code == "" {
		return
	}

	v.MaxLength(
		"code",
		code,
		maxRoomAmenityCodeLength,
	)

	v.Matches(
		"code",
		code,
		amenityCodePattern,
		"must contain lowercase letters, numbers, dots, underscores, or hyphen separators",
	)
}

// -------------------------------------------------------------------------
// Physical Room Validation
// -------------------------------------------------------------------------

// ValidateNewRoom validates a physical room before creation.
func ValidateNewRoom(
	input NewRoom,
) error {
	var v validation.Validator

	v.Check(
		!input.ID.IsZero(),
		"id",
		"is required",
	)

	v.Check(
		!input.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!input.RoomTypeID.IsZero(),
		"room_type_id",
		"is required",
	)

	validateRoomNumber(
		&v,
		input.Number,
	)

	validateOptionalFieldLength(
		&v,
		"name",
		input.Name,
		maxRoomNameLength,
	)

	validateOptionalFieldLength(
		&v,
		"floor",
		input.Floor,
		maxRoomFloorLength,
	)

	validateOptionalFieldLength(
		&v,
		"building",
		input.Building,
		maxRoomBuildingLength,
	)

	validateLifecycleStatus(
		&v,
		input.Status,
	)

	validateOperationalStatus(
		&v,
		input.OperationalStatus,
	)

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxRoomNotesLength,
	)

	return v.Error()
}

// ValidateUpdateRoom validates mutable room information.
//
// Lifecycle and operational states are intentionally excluded because they are
// handled through dedicated service methods.
func ValidateUpdateRoom(
	input UpdateRoom,
) error {
	var v validation.Validator

	v.Check(
		!input.RoomTypeID.IsZero(),
		"room_type_id",
		"is required",
	)

	validateRoomNumber(
		&v,
		input.Number,
	)

	validateOptionalFieldLength(
		&v,
		"name",
		input.Name,
		maxRoomNameLength,
	)

	validateOptionalFieldLength(
		&v,
		"floor",
		input.Floor,
		maxRoomFloorLength,
	)

	validateOptionalFieldLength(
		&v,
		"building",
		input.Building,
		maxRoomBuildingLength,
	)

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxRoomNotesLength,
	)

	return v.Error()
}

func validateRoomNumber(
	v *validation.Validator,
	number string,
) {
	number = NormalizeRoomNumber(number)

	v.Required(
		"number",
		number,
	)

	if number == "" {
		return
	}

	v.MaxLength(
		"number",
		number,
		maxRoomNumberLength,
	)
}

func validateOperationalStatus(
	v *validation.Validator,
	status OperationalStatus,
) {
	v.Check(
		status.Valid(),
		"operational_status",
		"contains an unsupported value",
	)
}

// -------------------------------------------------------------------------
// Room Type Amenity Assignment
// -------------------------------------------------------------------------

// ValidateAmenityAssignment validates the structural identifiers required to
// assign an amenity to a room type.
//
// Whether the room type and amenity actually belong to the same property is a
// persistence/service concern and is also enforced by PostgreSQL.
func ValidateAmenityAssignment(
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	amenityID identifiers.ID,
) error {
	var v validation.Validator

	v.Check(
		!propertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!roomTypeID.IsZero(),
		"room_type_id",
		"is required",
	)

	v.Check(
		!amenityID.IsZero(),
		"amenity_id",
		"is required",
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Common Helpers
// -------------------------------------------------------------------------

func validateOptionalText(
	v *validation.Validator,
	field string,
	value *string,
	maximum int,
) {
	validateOptionalFieldLength(
		v,
		field,
		value,
		maximum,
	)
}

func validateOptionalFieldLength(
	v *validation.Validator,
	field string,
	value *string,
	maximum int,
) {
	if value == nil {
		return
	}

	normalized := strings.TrimSpace(
		*value,
	)

	if normalized == "" {
		return
	}

	v.MaxLength(
		field,
		normalized,
		maximum,
	)
}
