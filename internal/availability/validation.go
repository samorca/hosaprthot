package availability

import (
	"strings"

	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/validation"
)

const (
	maxAvailabilityReasonLength = 500

	// This is an application sanity bound rather than the hotel's physical
	// capacity. The service performs the authoritative comparison against
	// actual room inventory.
	maxSellableInventory = 1000000

	maxAvailabilityGuests = 100

	// Prevent accidental requests covering an unreasonably large calendar
	// period. This is an API/domain guard rather than a database constraint.
	maxAvailabilityPeriodNights = 3650
)

// -------------------------------------------------------------------------
// Inventory Overrides
// -------------------------------------------------------------------------

// ValidateNewInventoryOverride validates an inventory override before
// creation.
//
// Whether sellable inventory exceeds physical room capacity or falls below
// committed reservation consumption requires authoritative service data and is
// therefore not checked here.
func ValidateNewInventoryOverride(
	input NewInventoryOverride,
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

	validateAvailabilityDate(
		&v,
		"date",
		input.Date,
	)

	validateSellableInventory(
		&v,
		input.SellableInventory,
	)

	validateReason(
		&v,
		input.Reason,
	)

	return v.Error()
}

// ValidateUpdateInventoryOverride validates mutable override values.
//
// PropertyID, RoomTypeID, and Date are intentionally absent because they form
// the record's business identity.
func ValidateUpdateInventoryOverride(
	input UpdateInventoryOverride,
) error {
	var v validation.Validator

	validateSellableInventory(
		&v,
		input.SellableInventory,
	)

	validateReason(
		&v,
		input.Reason,
	)

	return v.Error()
}

func validateSellableInventory(
	v *validation.Validator,
	value int,
) {
	v.IntBetween(
		"sellable_inventory",
		value,
		0,
		maxSellableInventory,
	)
}

// -------------------------------------------------------------------------
// Restrictions
// -------------------------------------------------------------------------

// ValidateNewRestriction validates an availability restriction before
// creation.
func ValidateNewRestriction(
	input NewRestriction,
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

	validateAvailabilityDate(
		&v,
		"date",
		input.Date,
	)

	validateRestrictionType(
		&v,
		input.Type,
	)

	validateReason(
		&v,
		input.Reason,
	)

	return v.Error()
}

// ValidateUpdateRestriction validates mutable restriction information.
func ValidateUpdateRestriction(
	input UpdateRestriction,
) error {
	var v validation.Validator

	validateReason(
		&v,
		input.Reason,
	)

	return v.Error()
}

// ValidateRestrictionType validates one restriction type.
func ValidateRestrictionType(
	restrictionType RestrictionType,
) error {
	var v validation.Validator

	validateRestrictionType(
		&v,
		restrictionType,
	)

	return v.Error()
}

func validateRestrictionType(
	v *validation.Validator,
	restrictionType RestrictionType,
) {
	v.Check(
		restrictionType.Valid(),
		"restriction_type",
		"contains an unsupported value",
	)
}

// -------------------------------------------------------------------------
// Availability Query
// -------------------------------------------------------------------------

// ValidateQuery validates a stay-availability request.
//
// This verifies request structure only. The service still needs to verify:
//
//   - property existence
//   - room-type ownership
//   - room-type lifecycle
//   - guest capacity
//   - physical inventory
//   - configured overrides
//   - restrictions
//   - reservation consumption
func ValidateQuery(
	query Query,
) error {
	var v validation.Validator

	v.Check(
		!query.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!query.RoomTypeID.IsZero(),
		"room_type_id",
		"is required",
	)

	validateDatePeriod(
		&v,
		query.Stay,
	)

	validateGuestOccupancy(
		&v,
		query.Adults,
		query.Children,
	)

	return v.Error()
}

func validateGuestOccupancy(
	v *validation.Validator,
	adults int,
	children int,
) {
	v.IntBetween(
		"adults",
		adults,
		1,
		maxAvailabilityGuests,
	)

	v.IntBetween(
		"children",
		children,
		0,
		maxAvailabilityGuests,
	)

	if adults+children >
		maxAvailabilityGuests {
		v.Add(
			"occupancy",
			"total guests exceed the supported request limit",
		)
	}
}

// -------------------------------------------------------------------------
// Date Period
// -------------------------------------------------------------------------

// ValidateDatePeriod validates a half-open hotel-calendar period.
func ValidateDatePeriod(
	period DatePeriod,
) error {
	var v validation.Validator

	validateDatePeriod(
		&v,
		period,
	)

	return v.Error()
}

func validateDatePeriod(
	v *validation.Validator,
	period DatePeriod,
) {
	period = NormalizeDatePeriod(
		period,
	)

	if period.StartDate.IsZero() {
		v.Add(
			"start_date",
			"is required",
		)
	}

	if period.EndDate.IsZero() {
		v.Add(
			"end_date",
			"is required",
		)
	}

	if period.StartDate.IsZero() ||
		period.EndDate.IsZero() {
		return
	}

	if !period.EndDate.After(
		period.StartDate,
	) {
		v.Add(
			"end_date",
			"must be after start_date",
		)

		return
	}

	nights := period.Nights()

	if nights >
		maxAvailabilityPeriodNights {
		v.Add(
			"end_date",
			"requested date period is too large",
		)
	}
}

// -------------------------------------------------------------------------
// Inventory Override Filters
// -------------------------------------------------------------------------

// ValidateInventoryOverrideListFilter validates override listing filters.
func ValidateInventoryOverrideListFilter(
	filter InventoryOverrideListFilter,
) error {
	var v validation.Validator

	v.Check(
		!filter.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	if filter.RoomTypeID != nil {
		v.Check(
			!filter.RoomTypeID.IsZero(),
			"room_type_id",
			"must be a valid identifier",
		)
	}

	if filter.Period != nil {
		validateDatePeriod(
			&v,
			*filter.Period,
		)
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Restriction Filters
// -------------------------------------------------------------------------

// ValidateRestrictionListFilter validates restriction listing filters.
func ValidateRestrictionListFilter(
	filter RestrictionListFilter,
) error {
	var v validation.Validator

	v.Check(
		!filter.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	if filter.RoomTypeID != nil {
		v.Check(
			!filter.RoomTypeID.IsZero(),
			"room_type_id",
			"must be a valid identifier",
		)
	}

	if filter.Type != nil {
		validateRestrictionType(
			&v,
			*filter.Type,
		)
	}

	if filter.Period != nil {
		validateDatePeriod(
			&v,
			*filter.Period,
		)
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Consumption Validation
// -------------------------------------------------------------------------

// ValidateConsumption validates consumption returned by the future reservation
// consumption source.
//
// Consumption is not accepted directly from availability HTTP clients.
func ValidateConsumption(
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	period DatePeriod,
	values []Consumption,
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

	validateDatePeriod(
		&v,
		period,
	)

	normalizedPeriod := NormalizeDatePeriod(
		period,
	)

	seen := make(
		map[string]struct{},
		len(values),
	)

	for _, consumption := range values {
		date := NormalizeDate(
			consumption.Date,
		)

		if date.IsZero() {
			v.Add(
				"consumption",
				"contains a record without a date",
			)

			continue
		}

		if !normalizedPeriod.Contains(
			date,
		) {
			v.Add(
				"consumption",
				"contains a date outside the requested period",
			)
		}

		if consumption.Units < 0 {
			v.Add(
				"consumption",
				"contains negative committed inventory",
			)
		}

		key := date.Format(
			"2006-01-02",
		)

		if _, exists := seen[key]; exists {
			v.Add(
				"consumption",
				"contains duplicate calendar dates",
			)

			continue
		}

		seen[key] = struct{}{}
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Baseline Inventory Validation
// -------------------------------------------------------------------------

// ValidateBaselineInventory validates physical-room inventory returned by the
// rooms persistence/service layer.
func ValidateBaselineInventory(
	roomTypeID identifiers.ID,
	value int,
) error {
	var v validation.Validator

	v.Check(
		!roomTypeID.IsZero(),
		"room_type_id",
		"is required",
	)

	v.Check(
		value >= 0,
		"baseline_inventory",
		"must not be negative",
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Common Helpers
// -------------------------------------------------------------------------

func validateAvailabilityDate(
	v *validation.Validator,
	field string,
	value interface {
		IsZero() bool
	},
) {
	v.Check(
		!value.IsZero(),
		field,
		"is required",
	)
}

func validateReason(
	v *validation.Validator,
	value *string,
) {
	if value == nil {
		return
	}

	reason := strings.TrimSpace(
		*value,
	)

	if reason == "" {
		return
	}

	v.MaxLength(
		"reason",
		reason,
		maxAvailabilityReasonLength,
	)
}
