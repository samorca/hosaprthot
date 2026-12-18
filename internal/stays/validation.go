package stays

import (
	"strings"
	"unicode/utf8"

	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/validation"
)

const (
	maxStayNotesLength = 10000

	// Defensive upper bound for malformed/imported stay periods.
	maxScheduledStayNights = 3650
)

// -------------------------------------------------------------------------
// Creation
// -------------------------------------------------------------------------

// ValidateCreateInput validates caller-supplied stay creation input.
//
// Reservation-derived fields are deliberately not accepted here. The service
// resolves the reservation, property, room type, scheduled dates, and guest
// association authoritatively.
func ValidateCreateInput(
	input CreateInput,
) error {
	var v validation.Validator

	v.Check(
		!input.ReservationID.IsZero(),
		"reservation_id",
		"is required",
	)

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxStayNotesLength,
	)

	return v.Error()
}

// ValidateNewStay validates a fully prepared stay before persistence.
func ValidateNewStay(
	input NewStay,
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
		!input.ReservationID.IsZero(),
		"reservation_id",
		"is required",
	)

	v.Check(
		!input.RoomTypeID.IsZero(),
		"room_type_id",
		"is required",
	)

	validateStatus(
		&v,
		input.Status,
	)

	validateScheduledPeriod(
		&v,
		CalendarPeriod{
			StartDate: input.ScheduledCheckIn,

			EndDate: input.ScheduledCheckOut,
		},
	)

	validateOptionalIdentifier(
		&v,
		"room_id",
		input.RoomID,
	)

	validateOptionalIdentifier(
		&v,
		"guest_id",
		input.GuestID,
	)

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxStayNotesLength,
	)

	if input.Status == StatusCheckedIn &&
		(input.RoomID == nil ||
			input.RoomID.IsZero()) {
		v.Add(
			"room_id",
			"is required for a checked-in stay",
		)
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Materialized Stay
// -------------------------------------------------------------------------

// ValidateStay validates a fully materialized stay.
func ValidateStay(
	stay Stay,
) error {
	var v validation.Validator

	v.Check(
		!stay.ID.IsZero(),
		"id",
		"is required",
	)

	v.Check(
		!stay.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!stay.ReservationID.IsZero(),
		"reservation_id",
		"is required",
	)

	v.Check(
		!stay.RoomTypeID.IsZero(),
		"room_type_id",
		"is required",
	)

	validateStatus(
		&v,
		stay.Status,
	)

	validateScheduledPeriod(
		&v,
		CalendarPeriod{
			StartDate: stay.ScheduledCheckIn,

			EndDate: stay.ScheduledCheckOut,
		},
	)

	validateOptionalIdentifier(
		&v,
		"room_id",
		stay.RoomID,
	)

	validateOptionalIdentifier(
		&v,
		"guest_id",
		stay.GuestID,
	)

	validateOptionalText(
		&v,
		"notes",
		stay.Notes,
		maxStayNotesLength,
	)

	validateLifecycle(
		&v,
		stay,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Administrative Update
// -------------------------------------------------------------------------

// ValidateUpdateInput validates caller-supplied administrative metadata.
func ValidateUpdateInput(
	input UpdateInput,
) error {
	var v validation.Validator

	validateOptionalIdentifier(
		&v,
		"guest_id",
		input.GuestID,
	)

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxStayNotesLength,
	)

	return v.Error()
}

// ValidateUpdateStay validates the repository update model.
func ValidateUpdateStay(
	input UpdateStay,
) error {
	var v validation.Validator

	validateOptionalIdentifier(
		&v,
		"guest_id",
		input.GuestID,
	)

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxStayNotesLength,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Room Assignment
// -------------------------------------------------------------------------

// ValidateAssignRoomInput validates a physical-room assignment request.
//
// Property ownership, room-type identity, room lifecycle, and current occupancy
// require authoritative service/repository state and are not checked here.
func ValidateAssignRoomInput(
	input AssignRoomInput,
) error {
	var v validation.Validator

	v.Check(
		!input.RoomID.IsZero(),
		"room_id",
		"is required",
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Check-In
// -------------------------------------------------------------------------

// ValidateCheckInInput validates caller-supplied check-in information.
func ValidateCheckInInput(
	input CheckInInput,
) error {
	var v validation.Validator

	validateOptionalIdentifier(
		&v,
		"room_id",
		input.RoomID,
	)

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxStayNotesLength,
	)

	return v.Error()
}

// ValidateCheckInRecord validates the materialized result of a successful
// check-in transition.
func ValidateCheckInRecord(
	input CheckIn,
) error {
	var v validation.Validator

	v.Check(
		!input.StayID.IsZero(),
		"stay_id",
		"is required",
	)

	v.Check(
		!input.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!input.ReservationID.IsZero(),
		"reservation_id",
		"is required",
	)

	v.Check(
		!input.RoomID.IsZero(),
		"room_id",
		"is required",
	)

	v.Check(
		!input.CheckedInAt.IsZero(),
		"checked_in_at",
		"is required",
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Check-Out
// -------------------------------------------------------------------------

// ValidateCheckOutInput validates caller-supplied checkout information.
func ValidateCheckOutInput(
	input CheckOutInput,
) error {
	var v validation.Validator

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxStayNotesLength,
	)

	return v.Error()
}

// ValidateCheckOutRecord validates the materialized result of checkout.
func ValidateCheckOutRecord(
	input CheckOut,
) error {
	var v validation.Validator

	v.Check(
		!input.StayID.IsZero(),
		"stay_id",
		"is required",
	)

	v.Check(
		!input.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!input.ReservationID.IsZero(),
		"reservation_id",
		"is required",
	)

	v.Check(
		!input.RoomID.IsZero(),
		"room_id",
		"is required",
	)

	v.Check(
		!input.CheckedOutAt.IsZero(),
		"checked_out_at",
		"is required",
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Status
// -------------------------------------------------------------------------

// ValidateStatus validates one stay lifecycle state.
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

// -------------------------------------------------------------------------
// Scheduled Period
// -------------------------------------------------------------------------

// ValidateCalendarPeriod validates a half-open hotel-calendar interval.
func ValidateCalendarPeriod(
	period CalendarPeriod,
) error {
	var v validation.Validator

	validateScheduledPeriod(
		&v,
		period,
	)

	return v.Error()
}

func validateScheduledPeriod(
	v *validation.Validator,
	period CalendarPeriod,
) {
	period = NormalizeCalendarPeriod(
		period,
	)

	if period.StartDate.IsZero() {
		v.Add(
			"scheduled_check_in",
			"is required",
		)
	}

	if period.EndDate.IsZero() {
		v.Add(
			"scheduled_check_out",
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
			"scheduled_check_out",
			"must be after scheduled_check_in",
		)

		return
	}

	if period.Nights() >
		maxScheduledStayNights {
		v.Add(
			"scheduled_check_out",
			"scheduled stay is too long",
		)
	}
}

// -------------------------------------------------------------------------
// Lifecycle Invariants
// -------------------------------------------------------------------------

func validateLifecycle(
	v *validation.Validator,
	stay Stay,
) {
	switch stay.Status {
	case StatusExpected:
		if stay.ActualCheckIn != nil {
			v.Add(
				"actual_check_in",
				"must be empty for an expected stay",
			)
		}

		if stay.ActualCheckOut != nil {
			v.Add(
				"actual_check_out",
				"must be empty for an expected stay",
			)
		}

	case StatusCheckedIn:
		if stay.RoomID == nil ||
			stay.RoomID.IsZero() {
			v.Add(
				"room_id",
				"is required for a checked-in stay",
			)
		}

		if stay.ActualCheckIn == nil {
			v.Add(
				"actual_check_in",
				"is required for a checked-in stay",
			)
		}

		if stay.ActualCheckOut != nil {
			v.Add(
				"actual_check_out",
				"must be empty while the stay is checked in",
			)
		}

	case StatusCheckedOut:
		if stay.RoomID == nil ||
			stay.RoomID.IsZero() {
			v.Add(
				"room_id",
				"is required for a checked-out stay",
			)
		}

		if stay.ActualCheckIn == nil {
			v.Add(
				"actual_check_in",
				"is required for a checked-out stay",
			)
		}

		if stay.ActualCheckOut == nil {
			v.Add(
				"actual_check_out",
				"is required for a checked-out stay",
			)
		}
	}

	if stay.ActualCheckIn != nil &&
		stay.ActualCheckOut != nil &&
		stay.ActualCheckOut.Before(
			*stay.ActualCheckIn,
		) {
		v.Add(
			"actual_check_out",
			"must not be before actual_check_in",
		)
	}

	if stay.DeletedAt != nil &&
		stay.Status != StatusCheckedOut {
		v.Add(
			"deleted_at",
			"stay must be checked out before deletion",
		)
	}
}

// -------------------------------------------------------------------------
// Listing
// -------------------------------------------------------------------------

// ValidateListFilter validates property stay-directory filters.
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
		"reservation_id",
		filter.ReservationID,
	)

	validateOptionalIdentifier(
		&v,
		"room_type_id",
		filter.RoomTypeID,
	)

	validateOptionalIdentifier(
		&v,
		"room_id",
		filter.RoomID,
	)

	validateOptionalIdentifier(
		&v,
		"guest_id",
		filter.GuestID,
	)

	if filter.Status != nil {
		validateStatus(
			&v,
			*filter.Status,
		)
	}

	if filter.ScheduledOverlapping != nil {
		validateScheduledPeriod(
			&v,
			*filter.ScheduledOverlapping,
		)
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Lookup
// -------------------------------------------------------------------------

// ValidateLookup validates property/stay identifiers used by property-scoped
// retrieval.
func ValidateLookup(
	propertyID identifiers.ID,
	stayID identifiers.ID,
) error {
	var v validation.Validator

	v.Check(
		!propertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!stayID.IsZero(),
		"stay_id",
		"is required",
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Helpers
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

	if !utf8.ValidString(normalized) {
		v.Add(
			field,
			"must contain valid UTF-8 text",
		)
	}
}
