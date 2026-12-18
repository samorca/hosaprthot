package availability

import (
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/platform/identifiers"
)

// RestrictionType identifies a sales restriction for a room type on a
// hotel-local calendar date.
type RestrictionType string

const (
	// RestrictionClosed prevents the room type from being sold for the
	// restricted night.
	RestrictionClosed RestrictionType = "CLOSED"

	// RestrictionClosedToArrival prevents a stay from beginning on the
	// restricted date.
	RestrictionClosedToArrival RestrictionType = "CLOSED_TO_ARRIVAL"

	// RestrictionClosedToDeparture prevents a stay from ending on the
	// restricted date.
	RestrictionClosedToDeparture RestrictionType = "CLOSED_TO_DEPARTURE"
)

// Valid reports whether the restriction type is supported.
func (r RestrictionType) Valid() bool {
	switch r {
	case RestrictionClosed,
		RestrictionClosedToArrival,
		RestrictionClosedToDeparture:
		return true
	default:
		return false
	}
}

// String returns the canonical restriction representation.
func (r RestrictionType) String() string {
	return string(r)
}

// ParseRestrictionType normalizes an externally supplied restriction type.
func ParseRestrictionType(
	value string,
) RestrictionType {
	return RestrictionType(
		strings.ToUpper(
			strings.TrimSpace(value),
		),
	)
}

// -------------------------------------------------------------------------
// Inventory Overrides
// -------------------------------------------------------------------------

// InventoryOverride overrides the sellable room-type inventory for one
// hotel-local calendar date.
//
// It represents configured inventory, not reservation consumption.
type InventoryOverride struct {
	ID identifiers.ID `json:"id"`

	PropertyID identifiers.ID `json:"property_id"`
	RoomTypeID identifiers.ID `json:"room_type_id"`

	Date time.Time `json:"date"`

	SellableInventory int `json:"sellable_inventory"`

	Reason *string `json:"reason,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	DeletedAt *time.Time `json:"-"`
}

// IsDeleted reports whether the inventory override has been soft deleted.
func (o InventoryOverride) IsDeleted() bool {
	return o.DeletedAt != nil
}

// NewInventoryOverride contains values required to create an inventory
// override.
type NewInventoryOverride struct {
	ID identifiers.ID

	PropertyID identifiers.ID
	RoomTypeID identifiers.ID

	Date time.Time

	SellableInventory int

	Reason *string
}

// UpdateInventoryOverride contains mutable inventory-override fields.
//
// Property, room type, and date form the override's business identity and are
// intentionally not changed through this structure.
type UpdateInventoryOverride struct {
	SellableInventory int

	Reason *string
}

// InventoryOverrideListFilter controls inventory-override listing.
type InventoryOverrideListFilter struct {
	PropertyID identifiers.ID

	RoomTypeID *identifiers.ID

	// Period, when present, selects overrides whose dates fall inside:
	//
	//	[StartDate, EndDate)
	Period *DatePeriod

	IncludeDeleted bool
}

// -------------------------------------------------------------------------
// Restrictions
// -------------------------------------------------------------------------

// Restriction represents one room-type sales restriction on one hotel-local
// calendar date.
type Restriction struct {
	ID identifiers.ID `json:"id"`

	PropertyID identifiers.ID `json:"property_id"`
	RoomTypeID identifiers.ID `json:"room_type_id"`

	Date time.Time `json:"date"`

	Type RestrictionType `json:"type"`

	Reason *string `json:"reason,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	DeletedAt *time.Time `json:"-"`
}

// IsDeleted reports whether the restriction has been soft deleted.
func (r Restriction) IsDeleted() bool {
	return r.DeletedAt != nil
}

// NewRestriction contains values required to create a restriction.
type NewRestriction struct {
	ID identifiers.ID

	PropertyID identifiers.ID
	RoomTypeID identifiers.ID

	Date time.Time

	Type RestrictionType

	Reason *string
}

// UpdateRestriction contains mutable descriptive restriction data.
//
// Date/type are part of the restriction's business identity. A restriction
// moving to another date or type should be replaced rather than silently
// rewritten.
type UpdateRestriction struct {
	Reason *string
}

// RestrictionListFilter controls restriction listing.
type RestrictionListFilter struct {
	PropertyID identifiers.ID

	RoomTypeID *identifiers.ID

	Type *RestrictionType

	Period *DatePeriod

	IncludeDeleted bool
}

// -------------------------------------------------------------------------
// Calendar Date Period
// -------------------------------------------------------------------------

// DatePeriod represents a half-open hotel-calendar interval:
//
//	[StartDate, EndDate)
//
// This matches pricing and hotel stay semantics.
type DatePeriod struct {
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
}

// Valid reports whether the date interval has positive length.
func (p DatePeriod) Valid() bool {
	p = NormalizeDatePeriod(p)

	return !p.StartDate.IsZero() &&
		!p.EndDate.IsZero() &&
		p.EndDate.After(p.StartDate)
}

// Contains reports whether date lies inside:
//
//	[StartDate, EndDate)
func (p DatePeriod) Contains(
	date time.Time,
) bool {
	p = NormalizeDatePeriod(p)
	date = NormalizeDate(date)

	if !p.Valid() ||
		date.IsZero() {
		return false
	}

	return !date.Before(p.StartDate) &&
		date.Before(p.EndDate)
}

// Nights returns the number of hotel calendar dates represented by the period.
func (p DatePeriod) Nights() int {
	p = NormalizeDatePeriod(p)

	if !p.Valid() {
		return 0
	}

	count := 0

	for date := p.StartDate; date.Before(p.EndDate); date = date.AddDate(0, 0, 1) {
		count++
	}

	return count
}

// Dates returns each calendar date in the period.
//
// A nil slice is returned for an invalid period.
func (p DatePeriod) Dates() []time.Time {
	p = NormalizeDatePeriod(p)

	if !p.Valid() {
		return nil
	}

	result := make(
		[]time.Time,
		0,
		p.Nights(),
	)

	for date := p.StartDate; date.Before(p.EndDate); date = date.AddDate(0, 0, 1) {
		result = append(
			result,
			date,
		)
	}

	return result
}

// -------------------------------------------------------------------------
// Availability Query
// -------------------------------------------------------------------------

// Query asks for room-type availability over a hotel-calendar stay period.
//
// Adults/children are included because the rooms domain owns capacity
// validation. Inventory itself remains unit-based.
type Query struct {
	PropertyID identifiers.ID

	RoomTypeID identifiers.ID

	Stay DatePeriod

	Adults   int
	Children int
}

// -------------------------------------------------------------------------
// Reservation Consumption
// -------------------------------------------------------------------------

// Consumption represents inventory already committed for one room type/date.
//
// The availability package defines this representation so it can calculate
// availability without depending on reservation persistence.
//
// The reservations domain will later provide authoritative consumption values.
type Consumption struct {
	Date time.Time `json:"date"`

	Units int `json:"units"`
}

// ConsumptionSource provides committed inventory consumption.
//
// Keeping this as an interface prevents availability from reaching directly
// into reservation tables or coupling itself to reservation SQL.
type ConsumptionSource interface {
	ConsumedUnits(
		propertyID identifiers.ID,
		roomTypeID identifiers.ID,
		period DatePeriod,
	) ([]Consumption, error)
}

// -------------------------------------------------------------------------
// Per-Night Availability
// -------------------------------------------------------------------------

// Night describes availability for one room type on one hotel-local calendar
// night.
type Night struct {
	Date time.Time `json:"date"`

	// BaselineInventory is derived from active physical rooms of the requested
	// room type.
	BaselineInventory int `json:"baseline_inventory"`

	// SellableInventory is either BaselineInventory or the explicit inventory
	// override for this date.
	SellableInventory int `json:"sellable_inventory"`

	// ConsumedInventory represents inventory committed by reservations.
	ConsumedInventory int `json:"consumed_inventory"`

	// RemainingInventory is:
	//
	//	max(SellableInventory - ConsumedInventory, 0)
	RemainingInventory int `json:"remaining_inventory"`

	// Closed identifies a general sales closure for the night.
	Closed bool `json:"closed"`

	// ClosedToArrival restricts arrivals on this date.
	ClosedToArrival bool `json:"closed_to_arrival"`

	// ClosedToDeparture restricts departures on this date.
	ClosedToDeparture bool `json:"closed_to_departure"`

	// InventoryOverrideID identifies the applied explicit inventory override,
	// when one exists.
	InventoryOverrideID *identifiers.ID `json:"inventory_override_id,omitempty"`

	// RestrictionIDs identify the rules that contributed to this result.
	RestrictionIDs []identifiers.ID `json:"restriction_ids,omitempty"`
}

// HasInventory reports whether at least one unit remains and the night is not
// generally closed for sale.
func (n Night) HasInventory() bool {
	return !n.Closed &&
		n.RemainingInventory > 0
}

// -------------------------------------------------------------------------
// Stay Availability Result
// -------------------------------------------------------------------------

// Result represents the availability decision for a requested stay.
//
// This result does not contain pricing.
type Result struct {
	PropertyID identifiers.ID `json:"property_id"`
	RoomTypeID identifiers.ID `json:"room_type_id"`

	CheckIn  time.Time `json:"check_in"`
	CheckOut time.Time `json:"check_out"`

	Adults   int `json:"adults"`
	Children int `json:"children"`

	Available bool `json:"available"`

	// MinimumRemainingInventory is the lowest remaining inventory across the
	// requested nights.
	//
	// For an unavailable stay this may be zero.
	MinimumRemainingInventory int `json:"minimum_remaining_inventory"`

	Nights []Night `json:"nights"`
}

// -------------------------------------------------------------------------
// Inventory Snapshot
// -------------------------------------------------------------------------

// InventorySnapshot contains the inputs required to derive one Night.
//
// It is primarily useful for service calculation and unit testing.
type InventorySnapshot struct {
	Date time.Time

	BaselineInventory int

	Override *InventoryOverride

	ConsumedInventory int

	Restrictions []Restriction
}

// Resolve derives the per-night availability state from this snapshot.
func (s InventorySnapshot) Resolve() Night {
	date := NormalizeDate(s.Date)

	baseline := s.BaselineInventory
	if baseline < 0 {
		baseline = 0
	}

	sellable := baseline

	var overrideID *identifiers.ID

	if s.Override != nil &&
		!s.Override.IsDeleted() {
		sellable =
			s.Override.SellableInventory

		if sellable < 0 {
			sellable = 0
		}

		overrideID = cloneIdentifierPointer(
			&s.Override.ID,
		)
	}

	consumed := s.ConsumedInventory
	if consumed < 0 {
		consumed = 0
	}

	remaining := sellable - consumed
	if remaining < 0 {
		remaining = 0
	}

	night := Night{
		Date: date,

		BaselineInventory:  baseline,
		SellableInventory:  sellable,
		ConsumedInventory:  consumed,
		RemainingInventory: remaining,

		InventoryOverrideID: overrideID,
	}

	for _, restriction := range s.Restrictions {
		if restriction.IsDeleted() {
			continue
		}

		if !NormalizeDate(
			restriction.Date,
		).Equal(date) {
			continue
		}

		switch restriction.Type {
		case RestrictionClosed:
			night.Closed = true

		case RestrictionClosedToArrival:
			night.ClosedToArrival = true

		case RestrictionClosedToDeparture:
			night.ClosedToDeparture = true
		}

		night.RestrictionIDs = append(
			night.RestrictionIDs,
			restriction.ID,
		)
	}

	return night
}

// -------------------------------------------------------------------------
// Stay Decision
// -------------------------------------------------------------------------

// Evaluate determines whether a set of nightly results permits the requested
// stay.
//
// General closures and zero remaining inventory block any affected night.
//
// CLOSED_TO_ARRIVAL applies only to CheckIn.
//
// CLOSED_TO_DEPARTURE applies to CheckOut. Because Night represents occupied
// nights [CheckIn, CheckOut), the caller should provide departure restrictions
// separately when evaluating the check-out date.
func Evaluate(
	query Query,
	nights []Night,
	departureRestrictions []Restriction,
) Result {
	stay := NormalizeDatePeriod(
		query.Stay,
	)

	result := Result{
		PropertyID: query.PropertyID,
		RoomTypeID: query.RoomTypeID,

		CheckIn:  stay.StartDate,
		CheckOut: stay.EndDate,

		Adults:   query.Adults,
		Children: query.Children,

		Nights: cloneNights(nights),
	}

	if !stay.Valid() ||
		len(nights) != stay.Nights() {
		return result
	}

	available := true

	minimumRemaining := -1

	for _, night := range nights {
		if !night.HasInventory() {
			available = false
		}

		if NormalizeDate(
			night.Date,
		).Equal(stay.StartDate) &&
			night.ClosedToArrival {
			available = false
		}

		if minimumRemaining < 0 ||
			night.RemainingInventory <
				minimumRemaining {
			minimumRemaining =
				night.RemainingInventory
		}
	}

	for _, restriction := range departureRestrictions {
		if restriction.IsDeleted() {
			continue
		}

		if restriction.Type !=
			RestrictionClosedToDeparture {
			continue
		}

		if NormalizeDate(
			restriction.Date,
		).Equal(stay.EndDate) {
			available = false
			break
		}
	}

	if minimumRemaining < 0 {
		minimumRemaining = 0
	}

	result.Available = available

	result.MinimumRemainingInventory =
		minimumRemaining

	return result
}

// -------------------------------------------------------------------------
// Normalization
// -------------------------------------------------------------------------

// NormalizeDate converts a known calendar date representation to UTC midnight.
//
// Callers must determine the intended hotel-local calendar date before calling
// this function. This function does not perform property-timezone conversion.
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

// NormalizeDatePeriod normalizes both period endpoints.
func NormalizeDatePeriod(
	period DatePeriod,
) DatePeriod {
	return DatePeriod{
		StartDate: NormalizeDate(
			period.StartDate,
		),

		EndDate: NormalizeDate(
			period.EndDate,
		),
	}
}

// NormalizeReason trims an optional operational reason.
func NormalizeReason(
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

func cloneIdentifierPointer(
	value *identifiers.ID,
) *identifiers.ID {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}

func cloneDatePeriod(
	value *DatePeriod,
) *DatePeriod {
	if value == nil {
		return nil
	}

	cloned := NormalizeDatePeriod(
		*value,
	)

	return &cloned
}

func cloneRestrictionTypePointer(
	value *RestrictionType,
) *RestrictionType {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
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

	for index := range values {
		result[index] = values[index]

		result[index].InventoryOverrideID =
			cloneIdentifierPointer(
				values[index].
					InventoryOverrideID,
			)

		if values[index].RestrictionIDs != nil {
			result[index].RestrictionIDs =
				append(
					[]identifiers.ID(nil),
					values[index].
						RestrictionIDs...,
				)
		}
	}

	return result
}
