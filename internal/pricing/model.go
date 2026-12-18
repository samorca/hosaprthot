package pricing

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/platform/identifiers"
)

// Status represents lifecycle state for rate plans and room-type rates.
type Status string

const (
	StatusActive   Status = "ACTIVE"
	StatusInactive Status = "INACTIVE"
)

// Valid reports whether status is supported.
func (s Status) Valid() bool {
	switch s {
	case StatusActive,
		StatusInactive:
		return true
	default:
		return false
	}
}

// String returns the canonical status representation.
func (s Status) String() string {
	return string(s)
}

// ParseStatus normalizes externally supplied status.
func ParseStatus(
	value string,
) Status {
	return Status(
		strings.ToUpper(
			strings.TrimSpace(value),
		),
	)
}

// -------------------------------------------------------------------------
// Money
// -------------------------------------------------------------------------

// Money stores an exact monetary amount using minor units.
//
// The current pricing schema uses numeric(18,2), so this domain works at two
// decimal places:
//
//	"2500.00" -> MinorUnits = 250000
//	"0.25"    -> MinorUnits = 25
//
// Money intentionally contains no floating-point representation.
type Money struct {
	MinorUnits int64 `json:"-"`
}

// NewMoneyFromMinorUnits constructs Money without parsing.
//
// Callers remain responsible for domain validation such as non-negativity.
func NewMoneyFromMinorUnits(
	value int64,
) Money {
	return Money{
		MinorUnits: value,
	}
}

// ParseMoney parses an exact decimal amount with at most two fractional
// digits.
//
// Scientific notation and locale-specific separators are intentionally not
// accepted at the domain/API boundary.
func ParseMoney(
	value string,
) (Money, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return Money{}, errors.New(
			"money amount must not be empty",
		)
	}

	negative := false

	switch value[0] {
	case '-':
		negative = true
		value = value[1:]

	case '+':
		value = value[1:]
	}

	if value == "" {
		return Money{}, errors.New(
			"money amount is invalid",
		)
	}

	if strings.ContainsAny(
		value,
		"eE, ",
	) {
		return Money{}, errors.New(
			"money amount must use plain decimal notation",
		)
	}

	parts := strings.Split(value, ".")

	if len(parts) > 2 {
		return Money{}, errors.New(
			"money amount is invalid",
		)
	}

	wholeText := parts[0]

	if wholeText == "" {
		wholeText = "0"
	}

	if !decimalDigitsOnly(wholeText) {
		return Money{}, errors.New(
			"money amount is invalid",
		)
	}

	fractionText := ""

	if len(parts) == 2 {
		fractionText = parts[1]

		if fractionText == "" ||
			!decimalDigitsOnly(fractionText) {
			return Money{}, errors.New(
				"money amount is invalid",
			)
		}

		if len(fractionText) > 2 {
			return Money{}, errors.New(
				"money amount must have at most two decimal places",
			)
		}
	}

	switch len(fractionText) {
	case 0:
		fractionText = "00"

	case 1:
		fractionText += "0"
	}

	whole, err := strconv.ParseInt(
		wholeText,
		10,
		64,
	)
	if err != nil {
		return Money{}, fmt.Errorf(
			"parse money whole amount: %w",
			err,
		)
	}

	fraction, err := strconv.ParseInt(
		fractionText,
		10,
		64,
	)
	if err != nil {
		return Money{}, fmt.Errorf(
			"parse money fractional amount: %w",
			err,
		)
	}

	// Prevent overflow before multiplication/addition.
	const maximumWhole = (int64(^uint64(0)>>1) - 99) / 100

	if whole > maximumWhole {
		return Money{}, errors.New(
			"money amount is too large",
		)
	}

	minorUnits := whole*100 + fraction

	if negative {
		minorUnits = -minorUnits
	}

	return Money{
		MinorUnits: minorUnits,
	}, nil
}

// String returns the canonical two-decimal monetary representation.
func (m Money) String() string {
	value := m.MinorUnits

	negative := value < 0

	// Avoid overflowing when negating the minimum int64 by splitting quotient
	// and remainder before taking their magnitude.
	whole := value / 100
	fraction := value % 100

	if whole < 0 {
		whole = -whole
	}

	if fraction < 0 {
		fraction = -fraction
	}

	result := fmt.Sprintf(
		"%d.%02d",
		whole,
		fraction,
	)

	if negative {
		return "-" + result
	}

	return result
}

// IsNegative reports whether the monetary amount is below zero.
func (m Money) IsNegative() bool {
	return m.MinorUnits < 0
}

// IsZero reports whether the monetary amount is zero.
func (m Money) IsZero() bool {
	return m.MinorUnits == 0
}

// Add adds exact minor-unit values.
func (m Money) Add(
	other Money,
) (Money, error) {
	if other.MinorUnits > 0 &&
		m.MinorUnits >
			int64(^uint64(0)>>1)-other.MinorUnits {
		return Money{}, errors.New(
			"money addition overflow",
		)
	}

	const minInt64 = -int64(^uint64(0)>>1) - 1

	if other.MinorUnits < 0 &&
		m.MinorUnits <
			minInt64-other.MinorUnits {
		return Money{}, errors.New(
			"money addition overflow",
		)
	}

	return Money{
		MinorUnits: m.MinorUnits +
			other.MinorUnits,
	}, nil
}

// Multiply multiplies a monetary amount by a whole-number quantity.
func (m Money) Multiply(
	quantity int64,
) (Money, error) {
	if quantity < 0 {
		return Money{}, errors.New(
			"money quantity must not be negative",
		)
	}

	if quantity == 0 ||
		m.MinorUnits == 0 {
		return Money{}, nil
	}

	const maxInt64 = int64(^uint64(0) >> 1)
	const minInt64 = -maxInt64 - 1

	if m.MinorUnits > 0 &&
		quantity > maxInt64/m.MinorUnits {
		return Money{}, errors.New(
			"money multiplication overflow",
		)
	}

	if m.MinorUnits < 0 &&
		m.MinorUnits < minInt64/quantity {
		return Money{}, errors.New(
			"money multiplication overflow",
		)
	}

	return Money{
		MinorUnits: m.MinorUnits *
			quantity,
	}, nil
}

// MarshalJSON serializes money as a decimal JSON string.
//
// Returning a string rather than a floating-point JSON number helps prevent
// clients from accidentally treating monetary values as binary floats.
func (m Money) MarshalJSON() ([]byte, error) {
	return json.Marshal(
		m.String(),
	)
}

// UnmarshalJSON accepts a decimal JSON string.
func (m *Money) UnmarshalJSON(
	data []byte,
) error {
	if m == nil {
		return errors.New(
			"money destination must not be nil",
		)
	}

	var value string

	if err := json.Unmarshal(
		data,
		&value,
	); err != nil {
		return errors.New(
			"money amount must be a decimal string",
		)
	}

	parsed, err := ParseMoney(value)
	if err != nil {
		return err
	}

	*m = parsed

	return nil
}

func decimalDigitsOnly(
	value string,
) bool {
	if value == "" {
		return false
	}

	for _, character := range value {
		if character < '0' ||
			character > '9' {
			return false
		}
	}

	return true
}

// -------------------------------------------------------------------------
// Stay / Booking Restrictions
// -------------------------------------------------------------------------

// StayRestrictions describes rate-plan restrictions related to stay length.
type StayRestrictions struct {
	MinimumNights int  `json:"minimum_nights"`
	MaximumNights *int `json:"maximum_nights,omitempty"`
}

// AllowsNights reports whether a stay length satisfies this plan.
func (r StayRestrictions) AllowsNights(
	nights int,
) bool {
	if nights < r.MinimumNights {
		return false
	}

	if r.MaximumNights != nil &&
		nights > *r.MaximumNights {
		return false
	}

	return true
}

// BookingWindow describes how far in advance a rate plan may be booked.
type BookingWindow struct {
	MinimumAdvanceDays int  `json:"minimum_advance_days"`
	MaximumAdvanceDays *int `json:"maximum_advance_days,omitempty"`
}

// AllowsAdvanceDays reports whether the requested booking lead time fits the
// configured window.
func (w BookingWindow) AllowsAdvanceDays(
	days int,
) bool {
	if days < w.MinimumAdvanceDays {
		return false
	}

	if w.MaximumAdvanceDays != nil &&
		days > *w.MaximumAdvanceDays {
		return false
	}

	return true
}

// -------------------------------------------------------------------------
// Rate Plans
// -------------------------------------------------------------------------

// RatePlan describes commercial rules under which rooms are sold.
type RatePlan struct {
	ID identifiers.ID `json:"id"`

	PropertyID identifiers.ID `json:"property_id"`

	Name        string  `json:"name"`
	Code        string  `json:"code"`
	Description *string `json:"description,omitempty"`

	Status Status `json:"status"`

	Currency string `json:"currency"`

	StayRestrictions StayRestrictions `json:"stay_restrictions"`
	BookingWindow    BookingWindow    `json:"booking_window"`

	BreakfastIncluded bool `json:"breakfast_included"`
	Refundable        bool `json:"refundable"`

	CancellationPolicy *string `json:"cancellation_policy,omitempty"`

	PublicVisible bool `json:"public_visible"`

	SortOrder int `json:"sort_order"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	DeactivatedAt *time.Time `json:"deactivated_at,omitempty"`
	DeletedAt     *time.Time `json:"-"`
}

// IsActive reports whether the rate plan is operationally active.
func (r RatePlan) IsActive() bool {
	return r.Status == StatusActive &&
		r.DeactivatedAt == nil &&
		r.DeletedAt == nil
}

// IsDeactivated reports whether the rate plan is administratively deactivated.
func (r RatePlan) IsDeactivated() bool {
	return r.DeactivatedAt != nil
}

// IsDeleted reports whether the rate plan is soft deleted.
func (r RatePlan) IsDeleted() bool {
	return r.DeletedAt != nil
}

// IsPublic reports whether the rate plan can participate in public pricing
// presentation.
func (r RatePlan) IsPublic() bool {
	return r.IsActive() &&
		r.PublicVisible
}

// AllowsStay reports whether basic plan stay-length restrictions permit the
// requested number of nights.
func (r RatePlan) AllowsStay(
	nights int,
) bool {
	return r.StayRestrictions.AllowsNights(
		nights,
	)
}

// AllowsBookingWindow reports whether the lead time satisfies this rate plan.
func (r RatePlan) AllowsBookingWindow(
	advanceDays int,
) bool {
	return r.BookingWindow.AllowsAdvanceDays(
		advanceDays,
	)
}

// NewRatePlan contains values required to create a rate plan.
type NewRatePlan struct {
	ID identifiers.ID

	PropertyID identifiers.ID

	Name        string
	Code        string
	Description *string

	Status Status

	Currency string

	StayRestrictions StayRestrictions
	BookingWindow    BookingWindow

	BreakfastIncluded bool
	Refundable        bool

	CancellationPolicy *string

	PublicVisible bool

	SortOrder int
}

// UpdateRatePlan contains mutable rate-plan configuration.
//
// Lifecycle status and public visibility are handled separately.
type UpdateRatePlan struct {
	Name        string
	Code        string
	Description *string

	Currency string

	StayRestrictions StayRestrictions
	BookingWindow    BookingWindow

	BreakfastIncluded bool
	Refundable        bool

	CancellationPolicy *string

	SortOrder int
}

// RatePlanListFilter controls rate-plan directory queries.
type RatePlanListFilter struct {
	PropertyID identifiers.ID

	Status *Status

	Currency *string

	Search string

	PublicOnly bool

	IncludeDeactivated bool
	IncludeDeleted     bool
}

// -------------------------------------------------------------------------
// Rate Period
// -------------------------------------------------------------------------

// RatePeriod represents [StartDate, EndDate).
//
// StartDate is inclusive.
// EndDate is exclusive.
//
// Days are interpreted as hotel-local calendar dates. Callers should normalize
// date values before persistence/comparison rather than relying on their time
// components.
type RatePeriod struct {
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
}

// Valid reports whether a date interval has positive length.
func (p RatePeriod) Valid() bool {
	return !p.StartDate.IsZero() &&
		!p.EndDate.IsZero() &&
		p.EndDate.After(p.StartDate)
}

// ContainsDate reports whether date falls in:
//
//	[StartDate, EndDate)
func (p RatePeriod) ContainsDate(
	date time.Time,
) bool {
	if !p.Valid() {
		return false
	}

	return !date.Before(p.StartDate) &&
		date.Before(p.EndDate)
}

// Overlaps reports whether two half-open date ranges intersect.
func (p RatePeriod) Overlaps(
	other RatePeriod,
) bool {
	if !p.Valid() ||
		!other.Valid() {
		return false
	}

	return p.StartDate.Before(other.EndDate) &&
		other.StartDate.Before(p.EndDate)
}

// Nights returns the number of calendar-day boundaries in the period.
//
// The caller should supply normalized date-only values.
func (p RatePeriod) Nights() int {
	if !p.Valid() {
		return 0
	}

	return int(
		p.EndDate.Sub(
			p.StartDate,
		).Hours() / 24,
	)
}

// -------------------------------------------------------------------------
// Occupancy Pricing
// -------------------------------------------------------------------------

// OccupancyPricing describes what the base nightly price includes and the
// additional per-night amounts charged above those included counts.
//
// Room capacity remains owned by the rooms domain.
type OccupancyPricing struct {
	IncludedAdults   int `json:"included_adults"`
	IncludedChildren int `json:"included_children"`

	AdditionalAdultRate Money `json:"additional_adult_rate"`
	AdditionalChildRate Money `json:"additional_child_rate"`
}

// Supplement calculates the additional per-night occupancy amount.
//
// This does not validate room capacity.
func (o OccupancyPricing) Supplement(
	adults int,
	children int,
) (Money, error) {
	if adults < 0 ||
		children < 0 {
		return Money{}, errors.New(
			"guest counts must not be negative",
		)
	}

	additionalAdults := adults -
		o.IncludedAdults

	if additionalAdults < 0 {
		additionalAdults = 0
	}

	additionalChildren := children -
		o.IncludedChildren

	if additionalChildren < 0 {
		additionalChildren = 0
	}

	adultAmount, err :=
		o.AdditionalAdultRate.Multiply(
			int64(additionalAdults),
		)
	if err != nil {
		return Money{}, err
	}

	childAmount, err :=
		o.AdditionalChildRate.Multiply(
			int64(additionalChildren),
		)
	if err != nil {
		return Money{}, err
	}

	return adultAmount.Add(
		childAmount,
	)
}

// -------------------------------------------------------------------------
// Room-Type Rates
// -------------------------------------------------------------------------

// RoomTypeRate represents a nightly price for one room type and rate plan over
// a half-open date interval.
type RoomTypeRate struct {
	ID identifiers.ID `json:"id"`

	PropertyID identifiers.ID `json:"property_id"`

	RoomTypeID identifiers.ID `json:"room_type_id"`
	RatePlanID identifiers.ID `json:"rate_plan_id"`

	Period RatePeriod `json:"period"`

	NightlyRate Money `json:"nightly_rate"`

	Currency string `json:"currency"`

	OccupancyPricing OccupancyPricing `json:"occupancy_pricing"`

	Status Status `json:"status"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	DeactivatedAt *time.Time `json:"deactivated_at,omitempty"`
	DeletedAt     *time.Time `json:"-"`
}

// IsActive reports whether the price record is active.
func (r RoomTypeRate) IsActive() bool {
	return r.Status == StatusActive &&
		r.DeactivatedAt == nil &&
		r.DeletedAt == nil
}

// IsDeactivated reports whether the price record has been deactivated.
func (r RoomTypeRate) IsDeactivated() bool {
	return r.DeactivatedAt != nil
}

// IsDeleted reports whether the price record has been soft deleted.
func (r RoomTypeRate) IsDeleted() bool {
	return r.DeletedAt != nil
}

// AppliesToDate reports whether the rate is active and its period contains the
// requested date.
func (r RoomTypeRate) AppliesToDate(
	date time.Time,
) bool {
	return r.IsActive() &&
		r.Period.ContainsDate(date)
}

// NightlyPrice calculates the nightly rate for one guest composition.
//
// Room-type occupancy limits must be checked separately by the rooms domain.
func (r RoomTypeRate) NightlyPrice(
	adults int,
	children int,
) (Money, error) {
	supplement, err :=
		r.OccupancyPricing.Supplement(
			adults,
			children,
		)
	if err != nil {
		return Money{}, err
	}

	return r.NightlyRate.Add(
		supplement,
	)
}

// NewRoomTypeRate contains values required to create a room-type rate.
type NewRoomTypeRate struct {
	ID identifiers.ID

	PropertyID identifiers.ID

	RoomTypeID identifiers.ID
	RatePlanID identifiers.ID

	Period RatePeriod

	NightlyRate Money

	Currency string

	OccupancyPricing OccupancyPricing

	Status Status
}

// UpdateRoomTypeRate contains mutable room-type-rate configuration.
//
// Lifecycle is handled separately.
type UpdateRoomTypeRate struct {
	Period RatePeriod

	NightlyRate Money

	Currency string

	OccupancyPricing OccupancyPricing
}

// RoomTypeRateListFilter controls room-type-rate directory queries.
type RoomTypeRateListFilter struct {
	PropertyID identifiers.ID

	RoomTypeID *identifiers.ID
	RatePlanID *identifiers.ID

	Status *Status

	Currency *string

	// OverlappingPeriod, when provided, selects rates whose periods overlap the
	// requested date interval.
	OverlappingPeriod *RatePeriod

	IncludeDeactivated bool
	IncludeDeleted     bool
}

// ActiveRateQuery describes lookup of price candidates for one room type over
// a requested stay.
type ActiveRateQuery struct {
	PropertyID identifiers.ID
	RoomTypeID identifiers.ID

	RatePlanID *identifiers.ID

	Stay RatePeriod
}

// -------------------------------------------------------------------------
// Public Pricing Views
// -------------------------------------------------------------------------

// PublicRatePlan contains guest-facing rate-plan policy information.
type PublicRatePlan struct {
	ID identifiers.ID `json:"id"`

	Name        string  `json:"name"`
	Code        string  `json:"code"`
	Description *string `json:"description,omitempty"`

	Currency string `json:"currency"`

	StayRestrictions StayRestrictions `json:"stay_restrictions"`
	BookingWindow    BookingWindow    `json:"booking_window"`

	BreakfastIncluded bool `json:"breakfast_included"`
	Refundable        bool `json:"refundable"`

	CancellationPolicy *string `json:"cancellation_policy,omitempty"`
}

// Public converts the rate plan to its guest-facing representation.
func (r RatePlan) Public() PublicRatePlan {
	return PublicRatePlan{
		ID: r.ID,

		Name: r.Name,
		Code: r.Code,

		Description: cloneStringPointer(
			r.Description,
		),

		Currency: r.Currency,

		StayRestrictions: cloneStayRestrictions(
			r.StayRestrictions,
		),

		BookingWindow: cloneBookingWindow(
			r.BookingWindow,
		),

		BreakfastIncluded: r.BreakfastIncluded,
		Refundable:        r.Refundable,

		CancellationPolicy: cloneStringPointer(
			r.CancellationPolicy,
		),
	}
}

// PricedNight describes one resolved room night.
//
// This will become useful when pricing spans multiple room_type_rates.
type PricedNight struct {
	Date time.Time `json:"date"`

	BaseRate Money `json:"base_rate"`

	OccupancySupplement Money `json:"occupancy_supplement"`

	Total Money `json:"total"`
}

// StayPrice represents the exact calculated accommodation price for a stay.
//
// Taxes, fees, discounts, deposits, payments, and invoice totals do not belong
// in this structure.
type StayPrice struct {
	PropertyID identifiers.ID `json:"property_id"`

	RoomTypeID identifiers.ID `json:"room_type_id"`
	RatePlanID identifiers.ID `json:"rate_plan_id"`

	Currency string `json:"currency"`

	CheckIn  time.Time `json:"check_in"`
	CheckOut time.Time `json:"check_out"`

	Adults   int `json:"adults"`
	Children int `json:"children"`

	Nights []PricedNight `json:"nights"`

	AccommodationTotal Money `json:"accommodation_total"`
}

// -------------------------------------------------------------------------
// Normalization
// -------------------------------------------------------------------------

// NormalizeRatePlanCode returns canonical machine-readable rate-plan code.
func NormalizeRatePlanCode(
	value string,
) string {
	return strings.ToLower(
		strings.TrimSpace(value),
	)
}

// NormalizeCurrency returns canonical uppercase currency.
func NormalizeCurrency(
	value string,
) string {
	return strings.ToUpper(
		strings.TrimSpace(value),
	)
}

// NormalizeDate strips clock/timezone representation and returns a UTC
// midnight calendar date.
//
// Call this only after the caller has determined the intended local calendar
// date. It does not convert a hotel-local instant into another date.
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

// NormalizeRatePeriod normalizes both endpoints as date-only values.
func NormalizeRatePeriod(
	period RatePeriod,
) RatePeriod {
	return RatePeriod{
		StartDate: NormalizeDate(
			period.StartDate,
		),

		EndDate: NormalizeDate(
			period.EndDate,
		),
	}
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

func cloneIntPointer(
	value *int,
) *int {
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

func cloneRatePeriod(
	value *RatePeriod,
) *RatePeriod {
	if value == nil {
		return nil
	}

	cloned := NormalizeRatePeriod(
		*value,
	)

	return &cloned
}

func cloneStayRestrictions(
	value StayRestrictions,
) StayRestrictions {
	return StayRestrictions{
		MinimumNights: value.MinimumNights,

		MaximumNights: cloneIntPointer(
			value.MaximumNights,
		),
	}
}

func cloneBookingWindow(
	value BookingWindow,
) BookingWindow {
	return BookingWindow{
		MinimumAdvanceDays: value.MinimumAdvanceDays,

		MaximumAdvanceDays: cloneIntPointer(
			value.MaximumAdvanceDays,
		),
	}
}
