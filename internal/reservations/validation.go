package reservations

import (
	"net/mail"
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/validation"
	"github.com/samorca/gcirh/internal/pricing"
)

const (
	maxConfirmationCodeLength = 32

	maxGuestFirstNameLength = 120
	maxGuestLastNameLength  = 120
	maxGuestEmailLength     = 320
	maxGuestPhoneLength     = 64
	maxGuestCountryLength   = 100

	maxSpecialRequestsLength = 10000

	maxExternalReferenceLength = 255

	maxCancellationReasonLength = 500

	maxReservationGuests = 100
	maxReservationUnits  = 100

	maxReservationNights = 3650

	maxReservationSearchLength = 255
)

// -------------------------------------------------------------------------
// Reservation Creation
// -------------------------------------------------------------------------

// ValidateNewReservation validates a reservation before persistence.
//
// Cross-domain checks are intentionally excluded. The service remains
// responsible for:
//
//   - property existence
//   - room-type ownership/capacity
//   - rate-plan ownership
//   - current availability
//   - authoritative pricing
//   - confirmation/external-reference uniqueness
//   - transactional inventory commitment
func ValidateNewReservation(
	input NewReservation,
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

	validateConfirmationCode(
		&v,
		input.ConfirmationCode,
	)

	validateReservationStatus(
		&v,
		input.Status,
	)

	validateStay(
		&v,
		input.Stay,
	)

	validateOccupancy(
		&v,
		input.Occupancy,
	)

	validateUnits(
		&v,
		input.Units,
	)

	validateGuest(
		&v,
		input.Guest,
	)

	validateOptionalText(
		&v,
		"special_requests",
		input.SpecialRequests,
		maxSpecialRequestsLength,
	)

	validateCurrency(
		&v,
		input.Currency,
	)

	validateMoney(
		&v,
		"accommodation_total",
		input.AccommodationTotal,
	)

	validateSource(
		&v,
		input.Source,
	)

	validateOptionalText(
		&v,
		"external_reference",
		input.ExternalReference,
		maxExternalReferenceLength,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// General Reservation Update
// -------------------------------------------------------------------------

// ValidateUpdateReservation validates guest/contact metadata updates.
//
// Stay, occupancy, units, room type, rate plan, pricing, and lifecycle are
// intentionally not mutable through this generic update.
func ValidateUpdateReservation(
	input UpdateReservation,
) error {
	var v validation.Validator

	validateGuest(
		&v,
		input.Guest,
	)

	validateOptionalText(
		&v,
		"special_requests",
		input.SpecialRequests,
		maxSpecialRequestsLength,
	)

	validateOptionalText(
		&v,
		"external_reference",
		input.ExternalReference,
		maxExternalReferenceLength,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Stay Changes
// -------------------------------------------------------------------------

// ValidateChangeStay validates a requested stay/occupancy modification.
//
// The service must still rerun room capacity, availability, and pricing.
func ValidateChangeStay(
	input ChangeStay,
) error {
	var v validation.Validator

	validateStay(
		&v,
		input.Stay,
	)

	validateOccupancy(
		&v,
		input.Occupancy,
	)

	validateUnits(
		&v,
		input.Units,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Cancellation
// -------------------------------------------------------------------------

// ValidateCancellation validates cancellation metadata.
//
// A cancellation reason remains optional in the initial reservation policy.
func ValidateCancellation(
	input Cancellation,
) error {
	var v validation.Validator

	validateOptionalText(
		&v,
		"reason",
		input.Reason,
		maxCancellationReasonLength,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Reservation Status / Source
// -------------------------------------------------------------------------

// ValidateStatus validates a reservation lifecycle status.
func ValidateStatus(
	status Status,
) error {
	var v validation.Validator

	validateReservationStatus(
		&v,
		status,
	)

	return v.Error()
}

// ValidateSource validates a reservation source.
func ValidateSource(
	source Source,
) error {
	var v validation.Validator

	validateSource(
		&v,
		source,
	)

	return v.Error()
}

func validateReservationStatus(
	v *validation.Validator,
	status Status,
) {
	v.Check(
		status.Valid(),
		"status",
		"contains an unsupported value",
	)
}

func validateSource(
	v *validation.Validator,
	source Source,
) {
	v.Check(
		source.Valid(),
		"source",
		"contains an unsupported value",
	)
}

// -------------------------------------------------------------------------
// Confirmation Code
// -------------------------------------------------------------------------

func validateConfirmationCode(
	v *validation.Validator,
	value string,
) {
	value = NormalizeConfirmationCode(
		value,
	)

	v.Required(
		"confirmation_code",
		value,
	)

	if value == "" {
		return
	}

	v.MaxLength(
		"confirmation_code",
		value,
		maxConfirmationCodeLength,
	)
}

// -------------------------------------------------------------------------
// Stay
// -------------------------------------------------------------------------

// ValidateStay validates a reservation stay.
func ValidateStay(
	stay Stay,
) error {
	var v validation.Validator

	validateStay(
		&v,
		stay,
	)

	return v.Error()
}

func validateStay(
	v *validation.Validator,
	stay Stay,
) {
	stay = NormalizeStay(stay)

	if stay.CheckIn.IsZero() {
		v.Add(
			"check_in",
			"is required",
		)
	}

	if stay.CheckOut.IsZero() {
		v.Add(
			"check_out",
			"is required",
		)
	}

	if stay.CheckIn.IsZero() ||
		stay.CheckOut.IsZero() {
		return
	}

	if !stay.CheckOut.After(
		stay.CheckIn,
	) {
		v.Add(
			"check_out",
			"must be after check_in",
		)

		return
	}

	if stay.Nights() >
		maxReservationNights {
		v.Add(
			"check_out",
			"reservation stay is too long",
		)
	}
}

// -------------------------------------------------------------------------
// Occupancy / Units
// -------------------------------------------------------------------------

// ValidateOccupancy validates reservation guest counts.
func ValidateOccupancy(
	occupancy Occupancy,
) error {
	var v validation.Validator

	validateOccupancy(
		&v,
		occupancy,
	)

	return v.Error()
}

func validateOccupancy(
	v *validation.Validator,
	occupancy Occupancy,
) {
	v.IntBetween(
		"adults",
		occupancy.Adults,
		1,
		maxReservationGuests,
	)

	v.IntBetween(
		"children",
		occupancy.Children,
		0,
		maxReservationGuests,
	)

	if occupancy.Total() >
		maxReservationGuests {
		v.Add(
			"occupancy",
			"total guests exceed the supported reservation limit",
		)
	}
}

func validateUnits(
	v *validation.Validator,
	units int,
) {
	v.IntBetween(
		"units",
		units,
		1,
		maxReservationUnits,
	)
}

// -------------------------------------------------------------------------
// Guest
// -------------------------------------------------------------------------

// ValidateGuest validates the primary reservation guest.
func ValidateGuest(
	guest Guest,
) error {
	var v validation.Validator

	validateGuest(
		&v,
		guest,
	)

	return v.Error()
}

func validateGuest(
	v *validation.Validator,
	guest Guest,
) {
	firstName := strings.TrimSpace(
		guest.FirstName,
	)

	lastName := strings.TrimSpace(
		guest.LastName,
	)

	v.Required(
		"guest_first_name",
		firstName,
	)

	if firstName != "" {
		v.MaxLength(
			"guest_first_name",
			firstName,
			maxGuestFirstNameLength,
		)
	}

	v.Required(
		"guest_last_name",
		lastName,
	)

	if lastName != "" {
		v.MaxLength(
			"guest_last_name",
			lastName,
			maxGuestLastNameLength,
		)
	}

	if guest.Email != nil {
		email := NormalizeEmail(
			*guest.Email,
		)

		if email != "" {
			v.MaxLength(
				"guest_email",
				email,
				maxGuestEmailLength,
			)

			if _, err := mail.ParseAddress(
				email,
			); err != nil {
				v.Add(
					"guest_email",
					"must be a valid email address",
				)
			}
		}
	}

	validateOptionalText(
		v,
		"guest_phone",
		guest.Phone,
		maxGuestPhoneLength,
	)

	validateOptionalText(
		v,
		"guest_travel_from_country",
		guest.TravelFromCountry,
		maxGuestCountryLength,
	)

	validateOptionalText(
		v,
		"guest_travel_to_country",
		guest.TravelToCountry,
		maxGuestCountryLength,
	)
}

// -------------------------------------------------------------------------
// Currency / Money
// -------------------------------------------------------------------------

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

	if len(currency) != 3 {
		v.Add(
			"currency",
			"must contain exactly three letters",
		)

		return
	}

	for _, character := range currency {
		if character < 'A' ||
			character > 'Z' {
			v.Add(
				"currency",
				"must contain three uppercase letters",
			)

			return
		}
	}
}

func validateMoney(
	v *validation.Validator,
	field string,
	amount pricing.Money,
) {
	if amount.IsNegative() {
		v.Add(
			field,
			"must not be negative",
		)
	}
}

// -------------------------------------------------------------------------
// Inventory Nights
// -------------------------------------------------------------------------

// ValidateReservationNights validates that inventory consumption exactly
// represents the reservation.
//
// This is useful immediately before transactional persistence and when
// defensively reading an aggregate.
func ValidateReservationNights(
	reservation Reservation,
	nights []Night,
) error {
	var v validation.Validator

	stay := NormalizeStay(
		reservation.Stay,
	)

	expectedDates := stay.Dates()

	if !reservation.ConsumesInventory() {
		if len(nights) != 0 {
			v.Add(
				"reservation_nights",
				"cancelled or deleted reservations must not consume inventory",
			)
		}

		return v.Error()
	}

	if len(nights) != len(expectedDates) {
		v.Add(
			"reservation_nights",
			"must contain exactly one inventory row per occupied night",
		)
	}

	expected := make(
		map[string]struct{},
		len(expectedDates),
	)

	for _, date := range expectedDates {
		expected[reservationDateKey(
			date,
		)] = struct{}{}
	}

	seen := make(
		map[string]struct{},
		len(nights),
	)

	for _, night := range nights {
		if night.ReservationID !=
			reservation.ID {
			v.Add(
				"reservation_nights",
				"contains a row for another reservation",
			)
		}

		if night.PropertyID !=
			reservation.PropertyID {
			v.Add(
				"reservation_nights",
				"contains a row for another property",
			)
		}

		if night.RoomTypeID !=
			reservation.RoomTypeID {
			v.Add(
				"reservation_nights",
				"contains a row for another room type",
			)
		}

		if night.Units !=
			reservation.Units {
			v.Add(
				"reservation_nights",
				"inventory units must match reservation units",
			)
		}

		if night.Units <= 0 {
			v.Add(
				"reservation_nights",
				"contains nonpositive inventory units",
			)
		}

		date := NormalizeDate(
			night.Date,
		)

		key := reservationDateKey(
			date,
		)

		if _, exists := expected[key]; !exists {
			v.Add(
				"reservation_nights",
				"contains a date outside the reservation stay",
			)
		}

		if _, exists := seen[key]; exists {
			v.Add(
				"reservation_nights",
				"contains duplicate stay dates",
			)
		}

		seen[key] = struct{}{}
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Price-Night Snapshots
// -------------------------------------------------------------------------

// ValidatePriceNights validates nightly pricing snapshots against the
// reservation aggregate.
func ValidatePriceNights(
	reservation Reservation,
	nights []PriceNight,
) error {
	var v validation.Validator

	stay := NormalizeStay(
		reservation.Stay,
	)

	expectedDates := stay.Dates()

	if len(nights) != len(expectedDates) {
		v.Add(
			"price_nights",
			"must contain exactly one pricing row per occupied night",
		)
	}

	expected := make(
		map[string]struct{},
		len(expectedDates),
	)

	for _, date := range expectedDates {
		expected[reservationDateKey(
			date,
		)] = struct{}{}
	}

	seen := make(
		map[string]struct{},
		len(nights),
	)

	total := pricing.Money{}

	totalValid := true

	for _, night := range nights {
		if night.ReservationID !=
			reservation.ID {
			v.Add(
				"price_nights",
				"contains a row for another reservation",
			)
		}

		if night.PropertyID !=
			reservation.PropertyID {
			v.Add(
				"price_nights",
				"contains a row for another property",
			)
		}

		currency := NormalizeCurrency(
			night.Currency,
		)

		if currency !=
			NormalizeCurrency(
				reservation.Currency,
			) {
			v.Add(
				"price_nights",
				"contains a currency inconsistent with the reservation",
			)
		}

		validateMoney(
			&v,
			"base_rate",
			night.BaseRate,
		)

		validateMoney(
			&v,
			"occupancy_supplement",
			night.OccupancySupplement,
		)

		validateMoney(
			&v,
			"night_total",
			night.Total,
		)

		expectedTotal, err :=
			night.BaseRate.Add(
				night.OccupancySupplement,
			)
		if err != nil {
			v.Add(
				"price_nights",
				"contains a monetary overflow",
			)

			totalValid = false
		} else if expectedTotal !=
			night.Total {
			v.Add(
				"price_nights",
				"night total must equal base rate plus occupancy supplement",
			)
		}

		date := NormalizeDate(
			night.Date,
		)

		key := reservationDateKey(
			date,
		)

		if _, exists := expected[key]; !exists {
			v.Add(
				"price_nights",
				"contains a date outside the reservation stay",
			)
		}

		if _, exists := seen[key]; exists {
			v.Add(
				"price_nights",
				"contains duplicate stay dates",
			)
		}

		seen[key] = struct{}{}

		if totalValid {
			next, err := total.Add(
				night.Total,
			)
			if err != nil {
				v.Add(
					"price_nights",
					"accommodation total overflows the supported monetary representation",
				)

				totalValid = false
			} else {
				total = next
			}
		}
	}

	if totalValid &&
		total != reservation.AccommodationTotal {
		v.Add(
			"accommodation_total",
			"must equal the sum of nightly pricing snapshots",
		)
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Aggregate
// -------------------------------------------------------------------------

// ValidateAggregate validates reservation persistence consistency.
func ValidateAggregate(
	aggregate Aggregate,
) error {
	if err := ValidateReservation(
		aggregate.Reservation,
	); err != nil {
		return err
	}

	if err := ValidateReservationNights(
		aggregate.Reservation,
		aggregate.Nights,
	); err != nil {
		return err
	}

	if err := ValidatePriceNights(
		aggregate.Reservation,
		aggregate.PriceNights,
	); err != nil {
		return err
	}

	return nil
}

// ValidateReservation validates a fully materialized reservation.
func ValidateReservation(
	reservation Reservation,
) error {
	var v validation.Validator

	v.Check(
		!reservation.ID.IsZero(),
		"id",
		"is required",
	)

	v.Check(
		!reservation.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!reservation.RoomTypeID.IsZero(),
		"room_type_id",
		"is required",
	)

	v.Check(
		!reservation.RatePlanID.IsZero(),
		"rate_plan_id",
		"is required",
	)

	validateConfirmationCode(
		&v,
		reservation.ConfirmationCode,
	)

	validateReservationStatus(
		&v,
		reservation.Status,
	)

	validateStay(
		&v,
		reservation.Stay,
	)

	validateOccupancy(
		&v,
		reservation.Occupancy,
	)

	validateUnits(
		&v,
		reservation.Units,
	)

	validateGuest(
		&v,
		reservation.Guest,
	)

	validateOptionalText(
		&v,
		"special_requests",
		reservation.SpecialRequests,
		maxSpecialRequestsLength,
	)

	validateCurrency(
		&v,
		reservation.Currency,
	)

	validateMoney(
		&v,
		"accommodation_total",
		reservation.AccommodationTotal,
	)

	validateSource(
		&v,
		reservation.Source,
	)

	validateOptionalText(
		&v,
		"external_reference",
		reservation.ExternalReference,
		maxExternalReferenceLength,
	)

	validateCancellationState(
		&v,
		reservation,
	)

	return v.Error()
}

func validateCancellationState(
	v *validation.Validator,
	reservation Reservation,
) {
	switch reservation.Status {
	case StatusPending:
		if reservation.CancelledAt != nil {
			v.Add(
				"cancelled_at",
				"must be empty for a pending reservation",
			)
		}

	case StatusConfirmed:
		if reservation.ConfirmedAt == nil {
			v.Add(
				"confirmed_at",
				"is required for a confirmed reservation",
			)
		}

		if reservation.CancelledAt != nil {
			v.Add(
				"cancelled_at",
				"must be empty for a confirmed reservation",
			)
		}

	case StatusCancelled:
		if reservation.CancelledAt == nil {
			v.Add(
				"cancelled_at",
				"is required for a cancelled reservation",
			)
		}
	}

	if reservation.CancellationReason != nil {
		reason := strings.TrimSpace(
			*reservation.CancellationReason,
		)

		if reason != "" &&
			reservation.Status !=
				StatusCancelled {
			v.Add(
				"cancellation_reason",
				"is only allowed for cancelled reservations",
			)
		}

		validateOptionalText(
			v,
			"cancellation_reason",
			reservation.CancellationReason,
			maxCancellationReasonLength,
		)
	}

	if reservation.DeletedAt != nil &&
		reservation.Status !=
			StatusCancelled {
		v.Add(
			"deleted_at",
			"reservation must be cancelled before deletion",
		)
	}
}

// -------------------------------------------------------------------------
// List Filters
// -------------------------------------------------------------------------

// ValidateListFilter validates reservation directory filters.
func ValidateListFilter(
	filter ListFilter,
) error {
	var v validation.Validator

	v.Check(
		!filter.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	validateOptionalIdentifier(
		&v,
		"room_type_id",
		filter.RoomTypeID,
	)

	validateOptionalIdentifier(
		&v,
		"rate_plan_id",
		filter.RatePlanID,
	)

	if filter.Status != nil {
		validateReservationStatus(
			&v,
			*filter.Status,
		)
	}

	if filter.Source != nil {
		validateSource(
			&v,
			*filter.Source,
		)
	}

	if filter.StayOverlapping != nil {
		validateStay(
			&v,
			*filter.StayOverlapping,
		)
	}

	if filter.ConfirmationCode != nil {
		code := NormalizeConfirmationCode(
			*filter.ConfirmationCode,
		)

		if code != "" {
			v.MaxLength(
				"confirmation_code",
				code,
				maxConfirmationCodeLength,
			)
		}
	}

	if filter.GuestEmail != nil {
		email := NormalizeEmail(
			*filter.GuestEmail,
		)

		if email != "" {
			v.MaxLength(
				"guest_email",
				email,
				maxGuestEmailLength,
			)
		}
	}

	search := strings.TrimSpace(
		filter.Search,
	)

	if search != "" {
		v.MaxLength(
			"search",
			search,
			maxReservationSearchLength,
		)
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Consumption Validation
// -------------------------------------------------------------------------

// ValidateConsumptionPeriod validates inputs used by the reservations
// implementation of availability.ConsumptionSource.
func ValidateConsumptionPeriod(
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	stay Stay,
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

	validateStay(
		&v,
		stay,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Common Helpers
// -------------------------------------------------------------------------

func validateOptionalIdentifier(
	v *validation.Validator,
	field string,
	value *identifiers.ID,
) {
	if value == nil {
		return
	}

	v.Check(
		!value.IsZero(),
		field,
		"must be a valid identifier",
	)
}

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

func reservationDateKey(
	value time.Time,
) string {
	return NormalizeDate(
		value,
	).Format(
		"2006-01-02",
	)
}
