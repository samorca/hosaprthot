package stays

import (
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/platform/identifiers"
)

// Status represents the operational lifecycle of a hotel stay.
type Status string

const (
	// StatusExpected represents a stay created from a valid reservation but
	// whose guest has not yet checked in.
	StatusExpected Status = "EXPECTED"

	// StatusCheckedIn represents a guest currently occupying an assigned
	// physical room.
	StatusCheckedIn Status = "CHECKED_IN"

	// StatusCheckedOut represents a completed stay.
	StatusCheckedOut Status = "CHECKED_OUT"
)

// Valid reports whether the status is supported.
func (s Status) Valid() bool {
	switch s {
	case StatusExpected,
		StatusCheckedIn,
		StatusCheckedOut:
		return true
	default:
		return false
	}
}

// String returns the canonical persistence representation.
func (s Status) String() string {
	return string(s)
}

// ParseStatus normalizes an externally supplied stay status.
func ParseStatus(
	value string,
) Status {
	return Status(
		strings.ToUpper(
			strings.TrimSpace(value),
		),
	)
}

// CanCheckIn reports whether this lifecycle state permits check-in.
func (s Status) CanCheckIn() bool {
	return s == StatusExpected
}

// CanCheckOut reports whether this lifecycle state permits checkout.
func (s Status) CanCheckOut() bool {
	return s == StatusCheckedIn
}

// IsTerminal reports whether the stay has completed.
func (s Status) IsTerminal() bool {
	return s == StatusCheckedOut
}

// -------------------------------------------------------------------------
// Stay
// -------------------------------------------------------------------------

// Stay represents the operational occupancy created from a reservation.
//
// Reservations book a room type. A stay records the physical room eventually
// assigned to the guest.
type Stay struct {
	ID identifiers.ID `json:"id"`

	PropertyID identifiers.ID `json:"property_id"`

	ReservationID identifiers.ID `json:"reservation_id"`

	RoomTypeID identifiers.ID `json:"room_type_id"`

	// RoomID identifies the physical room assigned for occupancy.
	//
	// It may be nil while the stay is EXPECTED. It must be populated before
	// CHECKED_IN.
	RoomID *identifiers.ID `json:"room_id,omitempty"`

	Status Status `json:"status"`

	// ScheduledCheckIn and ScheduledCheckOut are hotel-calendar dates copied
	// from the reservation.
	ScheduledCheckIn  time.Time `json:"scheduled_check_in"`
	ScheduledCheckOut time.Time `json:"scheduled_check_out"`

	// ActualCheckIn and ActualCheckOut record operational timestamps.
	ActualCheckIn  *time.Time `json:"actual_check_in,omitempty"`
	ActualCheckOut *time.Time `json:"actual_check_out,omitempty"`

	// GuestID optionally links the stay to the reusable guest profile.
	//
	// Reservation guest snapshots remain historical booking data.
	GuestID *identifiers.ID `json:"guest_id,omitempty"`

	Notes *string `json:"notes,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	DeletedAt *time.Time `json:"-"`
}

// IsExpected reports whether the guest has not yet checked in.
func (s Stay) IsExpected() bool {
	return s.Status == StatusExpected &&
		s.ActualCheckIn == nil &&
		s.ActualCheckOut == nil &&
		s.DeletedAt == nil
}

// IsCheckedIn reports whether the stay is currently occupying a room.
func (s Stay) IsCheckedIn() bool {
	return s.Status == StatusCheckedIn &&
		s.RoomID != nil &&
		s.ActualCheckIn != nil &&
		s.ActualCheckOut == nil &&
		s.DeletedAt == nil
}

// IsCheckedOut reports whether the stay has completed.
func (s Stay) IsCheckedOut() bool {
	return s.Status == StatusCheckedOut &&
		s.ActualCheckIn != nil &&
		s.ActualCheckOut != nil
}

// IsDeleted reports whether this operational stay record has been soft
// deleted.
func (s Stay) IsDeleted() bool {
	return s.DeletedAt != nil
}

// HasAssignedRoom reports whether a physical room is assigned.
func (s Stay) HasAssignedRoom() bool {
	return s.RoomID != nil &&
		!s.RoomID.IsZero()
}

// ScheduledNights returns the number of hotel-calendar nights represented by
// the scheduled reservation dates.
func (s Stay) ScheduledNights() int {
	return CalendarPeriod{
		StartDate: s.ScheduledCheckIn,
		EndDate:   s.ScheduledCheckOut,
	}.Nights()
}

// -------------------------------------------------------------------------
// Calendar Period
// -------------------------------------------------------------------------

// CalendarPeriod is a half-open hotel-calendar interval:
//
//	[StartDate, EndDate)
type CalendarPeriod struct {
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
}

// Valid reports whether the period contains at least one calendar night.
func (p CalendarPeriod) Valid() bool {
	p = NormalizeCalendarPeriod(p)

	return !p.StartDate.IsZero() &&
		!p.EndDate.IsZero() &&
		p.EndDate.After(p.StartDate)
}

// Nights returns the number of hotel-calendar nights.
func (p CalendarPeriod) Nights() int {
	p = NormalizeCalendarPeriod(p)

	if !p.Valid() {
		return 0
	}

	count := 0

	for date := p.StartDate; date.Before(p.EndDate); date = date.AddDate(0, 0, 1) {
		count++
	}

	return count
}

// Contains reports whether a hotel-calendar date lies inside the half-open
// interval.
func (p CalendarPeriod) Contains(
	date time.Time,
) bool {
	p = NormalizeCalendarPeriod(p)
	date = NormalizeDate(date)

	if !p.Valid() ||
		date.IsZero() {
		return false
	}

	return !date.Before(p.StartDate) &&
		date.Before(p.EndDate)
}

// -------------------------------------------------------------------------
// Stay Creation
// -------------------------------------------------------------------------

// NewStay contains persistence values required to create a stay.
//
// A stay should normally be created from a confirmed reservation rather than
// arbitrary caller-supplied identifiers.
type NewStay struct {
	ID identifiers.ID

	PropertyID identifiers.ID

	ReservationID identifiers.ID
	RoomTypeID    identifiers.ID

	RoomID *identifiers.ID

	Status Status

	ScheduledCheckIn  time.Time
	ScheduledCheckOut time.Time

	GuestID *identifiers.ID

	Notes *string
}

// CreateInput identifies the reservation from which an operational stay should
// be created.
//
// Reservation/property/room-type/guest details must be resolved
// authoritatively by the service.
type CreateInput struct {
	ReservationID identifiers.ID

	Notes *string
}

// -------------------------------------------------------------------------
// Room Assignment
// -------------------------------------------------------------------------

// AssignRoomInput contains the physical room selected for an expected stay.
type AssignRoomInput struct {
	RoomID identifiers.ID
}

// RoomAssignment captures an assigned physical room.
type RoomAssignment struct {
	RoomID identifiers.ID `json:"room_id"`

	AssignedAt time.Time `json:"assigned_at"`
}

// -------------------------------------------------------------------------
// Check-In
// -------------------------------------------------------------------------

// CheckInInput contains information supplied to the check-in workflow.
//
// RoomID is optional when the stay already has a room assignment. When
// supplied, the service must validate that the physical room belongs to the
// expected property and room type.
type CheckInInput struct {
	RoomID *identifiers.ID

	Notes *string
}

// CheckIn records the materialized check-in transition.
type CheckIn struct {
	StayID identifiers.ID `json:"stay_id"`

	PropertyID identifiers.ID `json:"property_id"`

	ReservationID identifiers.ID `json:"reservation_id"`

	RoomID identifiers.ID `json:"room_id"`

	CheckedInAt time.Time `json:"checked_in_at"`
}

// -------------------------------------------------------------------------
// Check-Out
// -------------------------------------------------------------------------

// CheckOutInput contains information supplied to checkout.
//
// Billing/payment settlement belongs to the billing/payment domains. The stay
// domain records the operational occupancy transition.
type CheckOutInput struct {
	Notes *string
}

// CheckOut records the materialized checkout transition.
type CheckOut struct {
	StayID identifiers.ID `json:"stay_id"`

	PropertyID identifiers.ID `json:"property_id"`

	ReservationID identifiers.ID `json:"reservation_id"`

	RoomID identifiers.ID `json:"room_id"`

	CheckedOutAt time.Time `json:"checked_out_at"`
}

// -------------------------------------------------------------------------
// General Update
// -------------------------------------------------------------------------

// UpdateStay contains mutable administrative stay metadata.
//
// Room assignment and lifecycle changes use dedicated operations.
type UpdateStay struct {
	GuestID *identifiers.ID

	Notes *string
}

// UpdateInput contains caller-supplied administrative updates.
type UpdateInput struct {
	GuestID *identifiers.ID

	Notes *string
}

// -------------------------------------------------------------------------
// Listing
// -------------------------------------------------------------------------

// ListFilter controls property stay-directory queries.
type ListFilter struct {
	PropertyID identifiers.ID

	ReservationID *identifiers.ID
	RoomTypeID    *identifiers.ID
	RoomID        *identifiers.ID
	GuestID       *identifiers.ID

	Status *Status

	// ScheduledOverlapping selects stays whose scheduled hotel-calendar period
	// overlaps this period.
	ScheduledOverlapping *CalendarPeriod

	IncludeDeleted bool
}

// -------------------------------------------------------------------------
// Public / Guest-Safe Representation
// -------------------------------------------------------------------------

// PublicStay contains operational information suitable for an authenticated
// guest context.
//
// Internal notes and administrative deletion metadata are excluded.
type PublicStay struct {
	ID identifiers.ID `json:"id"`

	PropertyID identifiers.ID `json:"property_id"`

	ReservationID identifiers.ID `json:"reservation_id"`

	RoomTypeID identifiers.ID `json:"room_type_id"`

	RoomID *identifiers.ID `json:"room_id,omitempty"`

	Status Status `json:"status"`

	ScheduledCheckIn  time.Time `json:"scheduled_check_in"`
	ScheduledCheckOut time.Time `json:"scheduled_check_out"`

	ActualCheckIn  *time.Time `json:"actual_check_in,omitempty"`
	ActualCheckOut *time.Time `json:"actual_check_out,omitempty"`
}

// Public converts a stay to its guest-safe representation.
func (s Stay) Public() PublicStay {
	return PublicStay{
		ID: s.ID,

		PropertyID: s.PropertyID,

		ReservationID: s.ReservationID,

		RoomTypeID: s.RoomTypeID,

		RoomID: cloneIdentifierPointer(
			s.RoomID,
		),

		Status: s.Status,

		ScheduledCheckIn: NormalizeDate(
			s.ScheduledCheckIn,
		),

		ScheduledCheckOut: NormalizeDate(
			s.ScheduledCheckOut,
		),

		ActualCheckIn: cloneTimePointer(
			s.ActualCheckIn,
		),

		ActualCheckOut: cloneTimePointer(
			s.ActualCheckOut,
		),
	}
}

// -------------------------------------------------------------------------
// Normalization
// -------------------------------------------------------------------------

// NormalizeDate converts an already-established hotel-calendar date to UTC
// midnight.
//
// Property-timezone conversion must happen before calling this function.
func NormalizeDate(
	value time.Time,
) time.Time {
	if value.IsZero() {
		return time.Time{}
	}

	return time.Date(
		value.Year(),
		value.Month(),
		value.Day(),
		0,
		0,
		0,
		0,
		time.UTC,
	)
}

// NormalizeCalendarPeriod normalizes both endpoints.
func NormalizeCalendarPeriod(
	period CalendarPeriod,
) CalendarPeriod {
	return CalendarPeriod{
		StartDate: NormalizeDate(
			period.StartDate,
		),

		EndDate: NormalizeDate(
			period.EndDate,
		),
	}
}

// NormalizeOptionalString trims optional values and converts blanks to nil.
func NormalizeOptionalString(
	value *string,
) *string {
	if value == nil {
		return nil
	}

	normalized := strings.TrimSpace(
		*value,
	)

	if normalized == "" {
		return nil
	}

	return &normalized
}

// NormalizeCreateInput normalizes caller-supplied stay creation metadata.
func NormalizeCreateInput(
	input CreateInput,
) CreateInput {
	input.Notes = NormalizeOptionalString(
		input.Notes,
	)

	return input
}

// NormalizeCheckInInput normalizes check-in metadata.
func NormalizeCheckInInput(
	input CheckInInput,
) CheckInInput {
	input.RoomID = cloneIdentifierPointer(
		input.RoomID,
	)

	input.Notes = NormalizeOptionalString(
		input.Notes,
	)

	return input
}

// NormalizeCheckOutInput normalizes checkout metadata.
func NormalizeCheckOutInput(
	input CheckOutInput,
) CheckOutInput {
	input.Notes = NormalizeOptionalString(
		input.Notes,
	)

	return input
}

// NormalizeUpdateInput normalizes mutable stay metadata.
func NormalizeUpdateInput(
	input UpdateInput,
) UpdateInput {
	input.GuestID = cloneIdentifierPointer(
		input.GuestID,
	)

	input.Notes = NormalizeOptionalString(
		input.Notes,
	)

	return input
}

// NormalizeListFilter returns canonical stay filters.
func NormalizeListFilter(
	filter ListFilter,
) ListFilter {
	filter.ReservationID =
		cloneIdentifierPointer(
			filter.ReservationID,
		)

	filter.RoomTypeID =
		cloneIdentifierPointer(
			filter.RoomTypeID,
		)

	filter.RoomID =
		cloneIdentifierPointer(
			filter.RoomID,
		)

	filter.GuestID =
		cloneIdentifierPointer(
			filter.GuestID,
		)

	filter.Status =
		cloneStatusPointer(
			filter.Status,
		)

	filter.ScheduledOverlapping =
		cloneCalendarPeriodPointer(
			filter.ScheduledOverlapping,
		)

	return filter
}

// -------------------------------------------------------------------------
// Defensive Copy Helpers
// -------------------------------------------------------------------------

func cloneStringPointer(
	value *string,
) *string {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}

func cloneTimePointer(
	value *time.Time,
) *time.Time {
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

func cloneStatusPointer(
	value *Status,
) *Status {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}

func cloneCalendarPeriodPointer(
	value *CalendarPeriod,
) *CalendarPeriod {
	if value == nil {
		return nil
	}

	cloned := NormalizeCalendarPeriod(
		*value,
	)

	return &cloned
}
