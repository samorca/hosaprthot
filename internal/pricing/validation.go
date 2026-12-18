package pricing

import (
	"regexp"
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/validation"
)

const (
	maxRatePlanNameLength        = 150
	maxRatePlanCodeLength        = 64
	maxRatePlanDescriptionLength = 5000

	maxCancellationPolicyLength = 10000

	maximumStayNights = 3650

	maximumAdvanceDays = 3650

	maximumIncludedGuests = 100

	maximumSortOrder = 1000000

	// numeric(18,2) permits 16 whole-number decimal digits and two fractional
	// digits.
	//
	// Money stores those values as minor units, therefore the largest positive
	// amount accepted by this schema is:
	//
	//     99,999,999,999,999,999.99
	//
	// represented as:
	//
	//     9,999,999,999,999,999,999 minor units
	//
	// That value exceeds int64, however. The domain's int64 Money type is
	// intentionally narrower than PostgreSQL numeric(18,2). Its practical
	// upper bound is therefore int64's maximum minor-unit value.
)

var (
	ratePlanCodePattern = regexp.MustCompile(
		`^[a-z0-9]+(?:[._-][a-z0-9]+)*$`,
	)

	currencyPattern = regexp.MustCompile(
		`^[A-Z]{3}$`,
	)
)

// -------------------------------------------------------------------------
// Rate Plans
// -------------------------------------------------------------------------

// ValidateNewRatePlan validates a rate plan before creation.
func ValidateNewRatePlan(
	input NewRatePlan,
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

	validateRatePlanName(
		&v,
		input.Name,
	)

	validateRatePlanCode(
		&v,
		input.Code,
	)

	validateOptionalText(
		&v,
		"description",
		input.Description,
		maxRatePlanDescriptionLength,
	)

	validateStatus(
		&v,
		input.Status,
	)

	validateCurrency(
		&v,
		input.Currency,
	)

	validateStayRestrictions(
		&v,
		input.StayRestrictions,
	)

	validateBookingWindow(
		&v,
		input.BookingWindow,
	)

	validateCancellationPolicy(
		&v,
		input.CancellationPolicy,
	)

	validateSortOrder(
		&v,
		input.SortOrder,
	)

	return v.Error()
}

// ValidateUpdateRatePlan validates mutable rate-plan configuration.
func ValidateUpdateRatePlan(
	input UpdateRatePlan,
) error {
	var v validation.Validator

	validateRatePlanName(
		&v,
		input.Name,
	)

	validateRatePlanCode(
		&v,
		input.Code,
	)

	validateOptionalText(
		&v,
		"description",
		input.Description,
		maxRatePlanDescriptionLength,
	)

	validateCurrency(
		&v,
		input.Currency,
	)

	validateStayRestrictions(
		&v,
		input.StayRestrictions,
	)

	validateBookingWindow(
		&v,
		input.BookingWindow,
	)

	validateCancellationPolicy(
		&v,
		input.CancellationPolicy,
	)

	validateSortOrder(
		&v,
		input.SortOrder,
	)

	return v.Error()
}

// ValidateStatus validates the lifecycle status shared by rate plans and rates.
func ValidateStatus(
	status Status,
) error {
	var v validation.Validator

	validateStatus(
		&v,
		status,
	)

	return v.Error()
}

func validateRatePlanName(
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
		maxRatePlanNameLength,
	)
}

func validateRatePlanCode(
	v *validation.Validator,
	code string,
) {
	code = NormalizeRatePlanCode(code)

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
		maxRatePlanCodeLength,
	)

	v.Matches(
		"code",
		code,
		ratePlanCodePattern,
		"must contain lowercase letters, numbers, dots, underscores, or hyphen separators",
	)
}

func validateStatus(
	v *validation.Validator,
	status Status,
) {
	v.Check(
		status.Valid(),
		"status",
		"contains an unsupported value",
	)
}

func validateCurrency(
	v *validation.Validator,
	currency string,
) {
	currency = NormalizeCurrency(
		currency,
	)

	v.Required(
		"currency",
		currency,
	)

	if currency == "" {
		return
	}

	v.Matches(
		"currency",
		currency,
		currencyPattern,
		"must be a three-letter uppercase currency code",
	)
}

func validateStayRestrictions(
	v *validation.Validator,
	restrictions StayRestrictions,
) {
	v.IntBetween(
		"minimum_nights",
		restrictions.MinimumNights,
		1,
		maximumStayNights,
	)

	if restrictions.MaximumNights == nil {
		return
	}

	v.IntBetween(
		"maximum_nights",
		*restrictions.MaximumNights,
		1,
		maximumStayNights,
	)

	if *restrictions.MaximumNights <
		restrictions.MinimumNights {
		v.Add(
			"maximum_nights",
			"must be greater than or equal to minimum_nights",
		)
	}
}

func validateBookingWindow(
	v *validation.Validator,
	window BookingWindow,
) {
	v.IntBetween(
		"minimum_advance_days",
		window.MinimumAdvanceDays,
		0,
		maximumAdvanceDays,
	)

	if window.MaximumAdvanceDays == nil {
		return
	}

	v.IntBetween(
		"maximum_advance_days",
		*window.MaximumAdvanceDays,
		0,
		maximumAdvanceDays,
	)

	if *window.MaximumAdvanceDays <
		window.MinimumAdvanceDays {
		v.Add(
			"maximum_advance_days",
			"must be greater than or equal to minimum_advance_days",
		)
	}
}

func validateCancellationPolicy(
	v *validation.Validator,
	value *string,
) {
	validateOptionalText(
		v,
		"cancellation_policy",
		value,
		maxCancellationPolicyLength,
	)
}

func validateSortOrder(
	v *validation.Validator,
	value int,
) {
	v.IntBetween(
		"sort_order",
		value,
		0,
		maximumSortOrder,
	)
}

// -------------------------------------------------------------------------
// Room-Type Rates
// -------------------------------------------------------------------------

// ValidateNewRoomTypeRate validates a new price record before creation.
func ValidateNewRoomTypeRate(
	input NewRoomTypeRate,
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

	v.Check(
		!input.RatePlanID.IsZero(),
		"rate_plan_id",
		"is required",
	)

	validateRatePeriod(
		&v,
		input.Period,
	)

	validateMoney(
		&v,
		"nightly_rate",
		input.NightlyRate,
	)

	validateCurrency(
		&v,
		input.Currency,
	)

	validateOccupancyPricing(
		&v,
		input.OccupancyPricing,
	)

	validateStatus(
		&v,
		input.Status,
	)

	return v.Error()
}

// ValidateUpdateRoomTypeRate validates mutable pricing configuration.
func ValidateUpdateRoomTypeRate(
	input UpdateRoomTypeRate,
) error {
	var v validation.Validator

	validateRatePeriod(
		&v,
		input.Period,
	)

	validateMoney(
		&v,
		"nightly_rate",
		input.NightlyRate,
	)

	validateCurrency(
		&v,
		input.Currency,
	)

	validateOccupancyPricing(
		&v,
		input.OccupancyPricing,
	)

	return v.Error()
}

func validateRatePeriod(
	v *validation.Validator,
	period RatePeriod,
) {
	period = NormalizeRatePeriod(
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
	}
}

func validateMoney(
	v *validation.Validator,
	field string,
	amount Money,
) {
	if amount.IsNegative() {
		v.Add(
			field,
			"must not be negative",
		)
	}
}

func validateOccupancyPricing(
	v *validation.Validator,
	value OccupancyPricing,
) {
	v.IntBetween(
		"included_adults",
		value.IncludedAdults,
		1,
		maximumIncludedGuests,
	)

	v.IntBetween(
		"included_children",
		value.IncludedChildren,
		0,
		maximumIncludedGuests,
	)

	validateMoney(
		v,
		"additional_adult_rate",
		value.AdditionalAdultRate,
	)

	validateMoney(
		v,
		"additional_child_rate",
		value.AdditionalChildRate,
	)
}

// -------------------------------------------------------------------------
// Active Rate Queries
// -------------------------------------------------------------------------

// ValidateActiveRateQuery validates pricing lookup input.
//
// Whether rates actually exist for the requested dates is a business lookup
// result, not structural validation.
func ValidateActiveRateQuery(
	query ActiveRateQuery,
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

	if query.RatePlanID != nil {
		v.Check(
			!query.RatePlanID.IsZero(),
			"rate_plan_id",
			"must be a valid identifier",
		)
	}

	validateRatePeriod(
		&v,
		query.Stay,
	)

	return v.Error()
}

// ValidateRateListFilter validates room-type-rate listing filters.
func ValidateRateListFilter(
	filter RoomTypeRateListFilter,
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

	if filter.RatePlanID != nil {
		v.Check(
			!filter.RatePlanID.IsZero(),
			"rate_plan_id",
			"must be a valid identifier",
		)
	}

	if filter.Status != nil {
		validateStatus(
			&v,
			*filter.Status,
		)
	}

	if filter.Currency != nil {
		currency := NormalizeCurrency(
			*filter.Currency,
		)

		validateCurrency(
			&v,
			currency,
		)
	}

	if filter.OverlappingPeriod != nil {
		validateRatePeriod(
			&v,
			*filter.OverlappingPeriod,
		)
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Stay-Pricing Request
// -------------------------------------------------------------------------

// StayPriceInput contains the non-persistence information required to price a
// stay.
//
// Availability is intentionally absent. A stay can be structurally priceable
// even when no inventory is available.
type StayPriceInput struct {
	PropertyID identifiers.ID

	RoomTypeID identifiers.ID
	RatePlanID identifiers.ID

	CheckIn  time.Time
	CheckOut time.Time

	Adults   int
	Children int

	// BookedAt is used for rate-plan advance-booking rules.
	BookedAt time.Time
}

// ValidateStayPriceInput validates a stay-pricing request.
func ValidateStayPriceInput(
	input StayPriceInput,
) error {
	var v validation.Validator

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

	v.Check(
		!input.RatePlanID.IsZero(),
		"rate_plan_id",
		"is required",
	)

	stay := NormalizeRatePeriod(
		RatePeriod{
			StartDate: input.CheckIn,
			EndDate:   input.CheckOut,
		},
	)

	validateRatePeriod(
		&v,
		stay,
	)

	v.IntBetween(
		"adults",
		input.Adults,
		1,
		maximumIncludedGuests,
	)

	v.IntBetween(
		"children",
		input.Children,
		0,
		maximumIncludedGuests,
	)

	if input.BookedAt.IsZero() {
		v.Add(
			"booked_at",
			"is required",
		)
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Overlap Query Validation
// -------------------------------------------------------------------------

// ValidateOverlapQuery validates the identifiers and period used when checking
// for conflicting room-type rates.
func ValidateOverlapQuery(
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	ratePlanID identifiers.ID,
	period RatePeriod,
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
		!ratePlanID.IsZero(),
		"rate_plan_id",
		"is required",
	)

	validateRatePeriod(
		&v,
		period,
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
