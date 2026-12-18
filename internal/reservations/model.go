package reservations

import (
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/pricing"
)

// -------------------------------------------------------------------------
// Reservation Status
// -------------------------------------------------------------------------

// Status represents the reservation lifecycle.
type Status string

const (
	StatusPending   Status = "PENDING"
	StatusConfirmed Status = "CONFIRMED"
	StatusCancelled Status = "CANCELLED"
)

// Valid reports whether the reservation status is supported.
func (s Status) Valid() bool {
	switch s {
	case StatusPending,
		StatusConfirmed,
		StatusCancelled:
		return true
	default:
		return false
	}
}

// String returns the canonical reservation status.
func (s Status) String() string {
	return string(s)
}

// ParseStatus normalizes an externally supplied reservation status.
func ParseStatus(
	value string,
) Status {
	return Status(
		strings.ToUpper(
			strings.TrimSpace(value),
		),
	)
}

// ConsumesInventory reports whether the reservation status normally consumes
// inventory.
//
// Pending reservations are currently treated as inventory-holding records.
// The service will control exactly when reservation-night rows are created or
// removed.
func (s Status) ConsumesInventory() bool {
	switch s {
	case StatusPending,
		StatusConfirmed:
		return true

	case StatusCancelled:
		return false

	default:
		return false
	}
}

// -------------------------------------------------------------------------
// Reservation Source
// -------------------------------------------------------------------------

// Source identifies where the reservation originated.
type Source string

const (
	SourceDirect Source = "DIRECT"
	SourceStaff  Source = "STAFF"
	SourcePhone  Source = "PHONE"
	SourceWalkIn Source = "WALK_IN"
	SourceOTA    Source = "OTA"
	SourceOther  Source = "OTHER"
)

// Valid reports whether the source is supported.
func (s Source) Valid() bool {
	switch s {
	case SourceDirect,
		SourceStaff,
		SourcePhone,
		SourceWalkIn,
		SourceOTA,
		SourceOther:
		return true
	default:
		return false
	}
}

// String returns the canonical reservation source.
func (s Source) String() string {
	return string(s)
}

// ParseSource normalizes an externally supplied reservation source.
func ParseSource(
	value string,
) Source {
	return Source(
		strings.ToUpper(
			strings.TrimSpace(value),
		),
	)
}

// -------------------------------------------------------------------------
// Stay
// -------------------------------------------------------------------------

// Stay represents the half-open hotel-calendar reservation interval:
//
//	[CheckIn, CheckOut)
//
// A reservation checking in January 10 and checking out January 14 consumes
// the nights of January 10, 11, 12, and 13.
type Stay struct {
	CheckIn  time.Time `json:"check_in"`
	CheckOut time.Time `json:"check_out"`
}

// Valid reports whether the stay has at least one night.
func (s Stay) Valid() bool {
	s = NormalizeStay(s)

	return !s.CheckIn.IsZero() &&
		!s.CheckOut.IsZero() &&
		s.CheckOut.After(s.CheckIn)
}

// Nights returns the number of hotel-calendar nights in the stay.
func (s Stay) Nights() int {
	s = NormalizeStay(s)

	if !s.Valid() {
		return 0
	}

	count := 0

	for date := s.CheckIn; date.Before(s.CheckOut); date = date.AddDate(0, 0, 1) {
		count++
	}

	return count
}

// Dates returns every occupied hotel-calendar night.
func (s Stay) Dates() []time.Time {
	s = NormalizeStay(s)

	if !s.Valid() {
		return nil
	}

	result := make(
		[]time.Time,
		0,
		s.Nights(),
	)

	for date := s.CheckIn; date.Before(s.CheckOut); date = date.AddDate(0, 0, 1) {
		result = append(
			result,
			date,
		)
	}

	return result
}

// ContainsNight reports whether a calendar date is an occupied night.
func (s Stay) ContainsNight(
	date time.Time,
) bool {
	s = NormalizeStay(s)
	date = NormalizeDate(date)

	if !s.Valid() ||
		date.IsZero() {
		return false
	}

	return !date.Before(s.CheckIn) &&
		date.Before(s.CheckOut)
}

// -------------------------------------------------------------------------
// Guest Occupancy
// -------------------------------------------------------------------------

// Occupancy represents the guests attached to the reservation.
type Occupancy struct {
	Adults   int `json:"adults"`
	Children int `json:"children"`
}

// Total returns the total number of guests.
func (o Occupancy) Total() int {
	return o.Adults + o.Children
}

// -------------------------------------------------------------------------
// Primary Guest
// -------------------------------------------------------------------------

// Guest contains the primary guest/contact identity attached to a reservation.
//
// This is intentionally a reservation snapshot rather than a reference to an
// external CRM/customer record.
type Guest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`

	Email *string `json:"email,omitempty"`
	Phone *string `json:"phone,omitempty"`

	TravelFromCountry *string `json:"travel_from_country,omitempty"`
	TravelToCountry   *string `json:"travel_to_country,omitempty"`
}

// DisplayName returns a normalized guest display name.
func (g Guest) DisplayName() string {
	return strings.TrimSpace(
		strings.TrimSpace(g.FirstName) +
			" " +
			strings.TrimSpace(g.LastName),
	)
}

// -------------------------------------------------------------------------
// Reservation
// -------------------------------------------------------------------------

// Reservation represents one accommodation booking.
//
// It reserves Units of one RoomType under one RatePlan for Stay.
//
// Physical room assignment intentionally does not belong here. A later stay /
// check-in domain can map this reservation to a specific physical room.
type Reservation struct {
	ID identifiers.ID `json:"id"`

	PropertyID identifiers.ID `json:"property_id"`

	RoomTypeID identifiers.ID `json:"room_type_id"`
	RatePlanID identifiers.ID `json:"rate_plan_id"`

	ConfirmationCode string `json:"confirmation_code"`

	Status Status `json:"status"`

	Stay Stay `json:"stay"`

	Occupancy Occupancy `json:"occupancy"`

	Units int `json:"units"`

	Guest Guest `json:"guest"`

	SpecialRequests *string `json:"special_requests,omitempty"`

	Currency string `json:"currency"`

	AccommodationTotal pricing.Money `json:"accommodation_total"`

	Source Source `json:"source"`

	ExternalReference *string `json:"external_reference,omitempty"`

	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	HoldExpiresAt *time.Time `json:"hold_expires_at,omitempty"`

	ConfirmedAt *time.Time `json:"confirmed_at,omitempty"`
	CancelledAt *time.Time `json:"cancelled_at,omitempty"`

	CancellationReason *string `json:"cancellation_reason,omitempty"`

	DeletedAt *time.Time `json:"-"`
}

// IsPending reports whether the reservation is pending.
func (r Reservation) IsPending() bool {
	return r.Status == StatusPending &&
		r.CancelledAt == nil &&
		r.DeletedAt == nil
}

// IsConfirmed reports whether the reservation is confirmed.
func (r Reservation) IsConfirmed() bool {
	return r.Status == StatusConfirmed &&
		r.ConfirmedAt != nil &&
		r.CancelledAt == nil &&
		r.DeletedAt == nil
}

// IsCancelled reports whether the reservation has been cancelled.
func (r Reservation) IsCancelled() bool {
	return r.Status == StatusCancelled &&
		r.CancelledAt != nil
}

// IsDeleted reports whether the reservation is soft deleted.
func (r Reservation) IsDeleted() bool {
	return r.DeletedAt != nil
}

// ConsumesInventory reports whether the reservation should currently have
// reservation-night inventory records.
func (r Reservation) ConsumesInventory() bool {
	return r.DeletedAt == nil &&
		r.Status.ConsumesInventory()
}

// Nights returns the duration of the reservation in hotel-calendar nights.
func (r Reservation) Nights() int {
	return r.Stay.Nights()
}

// -------------------------------------------------------------------------
// Reservation Creation / Update Inputs
// -------------------------------------------------------------------------

// NewReservation contains values required to create a reservation.
//
// Pricing values are snapshots produced by the pricing domain before
// persistence.
type NewReservation struct {
	ID identifiers.ID

	PropertyID identifiers.ID

	RoomTypeID identifiers.ID
	RatePlanID identifiers.ID

	ConfirmationCode string

	Status Status

	Stay Stay

	Occupancy Occupancy

	Units int

	Guest Guest

	SpecialRequests *string

	Currency string

	AccommodationTotal pricing.Money

	Source Source

	ExternalReference *string
}

// UpdateReservation contains mutable reservation information while preserving
// the booking's core room-type/rate-plan identity.
//
// Stay/occupancy changes need availability and repricing, so they are modeled
// separately rather than hidden inside a generic update.
type UpdateReservation struct {
	Guest Guest

	SpecialRequests *string

	ExternalReference *string
}

// ChangeStay contains a requested stay/occupancy modification.
//
// The service must re-run availability and pricing before accepting it.
type ChangeStay struct {
	Stay Stay

	Occupancy Occupancy

	Units int
}

// Cancellation contains reservation cancellation information.
type Cancellation struct {
	Reason *string
}

// -------------------------------------------------------------------------
// Reservation List Filters
// -------------------------------------------------------------------------

// ListFilter controls reservation directory queries.
type ListFilter struct {
	PropertyID identifiers.ID

	RoomTypeID *identifiers.ID
	RatePlanID *identifiers.ID

	Status *Status
	Source *Source

	// StayOverlapping selects reservations whose stays overlap:
	//
	//	[CheckIn, CheckOut)
	StayOverlapping *Stay

	ConfirmationCode *string
	GuestEmail       *string

	Search string

	IncludeDeleted bool
}

// -------------------------------------------------------------------------
// Reservation Nights
// -------------------------------------------------------------------------

// Night represents authoritative reservation inventory consumption for one
// hotel-calendar date.
type Night struct {
	ReservationID identifiers.ID `json:"reservation_id"`
	PropertyID    identifiers.ID `json:"property_id"`

	RoomTypeID identifiers.ID `json:"room_type_id"`

	Date time.Time `json:"date"`

	Units int `json:"units"`

	CreatedAt time.Time `json:"created_at"`
}

// BuildNights expands a reservation stay into inventory-consumption rows.
//
// Callers should persist the returned rows in the same transaction as the
// reservation.
func BuildNights(
	reservationID identifiers.ID,
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	stay Stay,
	units int,
	createdAt time.Time,
) []Night {
	stay = NormalizeStay(stay)

	if !stay.Valid() ||
		units <= 0 {
		return nil
	}

	dates := stay.Dates()

	result := make(
		[]Night,
		0,
		len(dates),
	)

	for _, date := range dates {
		result = append(
			result,
			Night{
				ReservationID: reservationID,

				PropertyID: propertyID,
				RoomTypeID: roomTypeID,

				Date: date,

				Units: units,

				CreatedAt: createdAt,
			},
		)
	}

	return result
}

// -------------------------------------------------------------------------
// Nightly Pricing Snapshots
// -------------------------------------------------------------------------

// PriceNight is the immutable nightly accommodation-pricing snapshot attached
// to a reservation.
//
// It deliberately does not reference a live room_type_rates row.
type PriceNight struct {
	ReservationID identifiers.ID `json:"reservation_id"`
	PropertyID    identifiers.ID `json:"property_id"`

	Date time.Time `json:"date"`

	Currency string `json:"currency"`

	BaseRate pricing.Money `json:"base_rate"`

	OccupancySupplement pricing.Money `json:"occupancy_supplement"`

	Total pricing.Money `json:"total"`

	CreatedAt time.Time `json:"created_at"`
}

// BuildPriceNights converts a pricing stay result to reservation pricing
// snapshots.
//
// It returns nil when the pricing result does not belong to the supplied
// property or does not contain nightly pricing.
func BuildPriceNights(
	reservationID identifiers.ID,
	propertyID identifiers.ID,
	price pricing.StayPrice,
	createdAt time.Time,
) []PriceNight {
	if reservationID.IsZero() ||
		propertyID.IsZero() ||
		price.PropertyID != propertyID ||
		len(price.Nights) == 0 {
		return nil
	}

	result := make(
		[]PriceNight,
		0,
		len(price.Nights),
	)

	for _, night := range price.Nights {
		result = append(
			result,
			PriceNight{
				ReservationID: reservationID,

				PropertyID: propertyID,

				Date: NormalizeDate(
					night.Date,
				),

				Currency: NormalizeCurrency(
					price.Currency,
				),

				BaseRate: night.BaseRate,

				OccupancySupplement: night.OccupancySupplement,

				Total: night.Total,

				CreatedAt: createdAt,
			},
		)
	}

	return result
}

// -------------------------------------------------------------------------
// Reservation Aggregate
// -------------------------------------------------------------------------

// Aggregate contains a reservation and its dated inventory/pricing snapshots.
//
// The service can use this when creation requires all child records to be
// persisted atomically.
type Aggregate struct {
	Reservation Reservation `json:"reservation"`

	Nights []Night `json:"nights"`

	PriceNights []PriceNight `json:"price_nights"`
}

// -------------------------------------------------------------------------
// Public Reservation Representation
// -------------------------------------------------------------------------

// PublicReservation contains guest-facing reservation information.
//
// Internal inventory-consumption rows and persistence metadata are excluded.
type PublicReservation struct {
	ID identifiers.ID `json:"id"`

	PropertyID identifiers.ID `json:"property_id"`

	ConfirmationCode string `json:"confirmation_code"`

	Status Status `json:"status"`

	RoomTypeID identifiers.ID `json:"room_type_id"`
	RatePlanID identifiers.ID `json:"rate_plan_id"`

	Stay Stay `json:"stay"`

	Occupancy Occupancy `json:"occupancy"`

	Units int `json:"units"`

	Guest Guest `json:"guest"`

	SpecialRequests *string `json:"special_requests,omitempty"`

	Currency string `json:"currency"`

	AccommodationTotal pricing.Money `json:"accommodation_total"`

	Source Source `json:"source"`

	CreatedAt     time.Time  `json:"created_at"`
	HoldExpiresAt *time.Time `json:"hold_expires_at,omitempty"`

	ConfirmedAt *time.Time `json:"confirmed_at,omitempty"`
	CancelledAt *time.Time `json:"cancelled_at,omitempty"`

	CancellationReason *string `json:"cancellation_reason,omitempty"`
}

// Public converts a reservation to the guest-safe representation.
func (r Reservation) Public() PublicReservation {
	return PublicReservation{
		ID: r.ID,

		PropertyID: r.PropertyID,

		ConfirmationCode: r.ConfirmationCode,

		Status: r.Status,

		RoomTypeID: r.RoomTypeID,
		RatePlanID: r.RatePlanID,

		Stay: r.Stay,

		Occupancy: r.Occupancy,

		Units: r.Units,

		Guest: cloneGuest(
			r.Guest,
		),

		SpecialRequests: cloneStringPointer(
			r.SpecialRequests,
		),

		Currency: r.Currency,

		AccommodationTotal: r.AccommodationTotal,

		Source: r.Source,

		CreatedAt: r.CreatedAt,
		HoldExpiresAt: cloneTimePointer(
			r.HoldExpiresAt,
		),

		ConfirmedAt: cloneTimePointer(
			r.ConfirmedAt,
		),

		CancelledAt: cloneTimePointer(
			r.CancelledAt,
		),

		CancellationReason: cloneStringPointer(
			r.CancellationReason,
		),
	}
}

// -------------------------------------------------------------------------
// Normalization
// -------------------------------------------------------------------------

// NormalizeDate converts a known hotel-calendar date representation to UTC
// midnight.
//
// The caller must first determine the intended property-local calendar date.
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

// NormalizeStay converts both stay endpoints to canonical date-only values.
func NormalizeStay(
	stay Stay,
) Stay {
	return Stay{
		CheckIn: NormalizeDate(
			stay.CheckIn,
		),

		CheckOut: NormalizeDate(
			stay.CheckOut,
		),
	}
}

// NormalizeConfirmationCode returns canonical booking-reference form.
func NormalizeConfirmationCode(
	value string,
) string {
	return strings.ToUpper(
		strings.TrimSpace(value),
	)
}

// NormalizeCurrency returns canonical currency representation.
func NormalizeCurrency(
	value string,
) string {
	return strings.ToUpper(
		strings.TrimSpace(value),
	)
}

// NormalizeEmail returns canonical email lookup representation.
//
// This is a storage/search normalization helper, not complete email-address
// validation.
func NormalizeEmail(
	value string,
) string {
	return strings.ToLower(
		strings.TrimSpace(value),
	)
}

// NormalizeOptional trims optional text and converts blank values to nil.
func NormalizeOptional(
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

func cloneSourcePointer(
	value *Source,
) *Source {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}

func cloneStayPointer(
	value *Stay,
) *Stay {
	if value == nil {
		return nil
	}

	cloned := NormalizeStay(
		*value,
	)

	return &cloned
}

func cloneGuest(
	value Guest,
) Guest {
	return Guest{
		FirstName: value.FirstName,
		LastName:  value.LastName,

		Email: cloneStringPointer(
			value.Email,
		),

		Phone: cloneStringPointer(
			value.Phone,
		),

		TravelFromCountry: cloneStringPointer(
			value.TravelFromCountry,
		),

		TravelToCountry: cloneStringPointer(
			value.TravelToCountry,
		),
	}
}

func cloneNights(
	values []Night,
) []Night {
	if values == nil {
		return nil
	}

	result := make(
		[]Night,
		len(values),
	)

	copy(result, values)

	return result
}

func clonePriceNights(
	values []PriceNight,
) []PriceNight {
	if values == nil {
		return nil
	}

	result := make(
		[]PriceNight,
		len(values),
	)

	copy(result, values)

	return result
}
