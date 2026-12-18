package pricing

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

// Calculator performs pure pricing calculations.
//
// It has no database, HTTP, or cross-domain dependencies. Callers supply the
// authoritative rate candidates and the calculator resolves those records into
// exact nightly and stay totals.
type Calculator struct{}

// NewCalculator creates a pricing calculator.
func NewCalculator() *Calculator {
	return &Calculator{}
}

// StayCalculationInput contains everything required to calculate
// accommodation pricing for a stay.
type StayCalculationInput struct {
	PropertyID interface {
		String() string
	}

	RoomTypeID interface {
		String() string
	}

	RatePlanID interface {
		String() string
	}

	Stay RatePeriod

	Adults   int
	Children int

	Currency string

	Rates []RoomTypeRate
}

// CalculateNight calculates one room night's accommodation price.
//
// Capacity validation is intentionally not performed here. The rooms domain
// owns whether a given guest composition fits the room.
func (c *Calculator) CalculateNight(
	rate RoomTypeRate,
	date time.Time,
	adults int,
	children int,
) (PricedNight, error) {
	date = NormalizeDate(date)

	if date.IsZero() {
		return PricedNight{}, errors.New(
			"pricing date must not be zero",
		)
	}

	if !rate.IsActive() {
		return PricedNight{}, errors.New(
			"room type rate is not active",
		)
	}

	if !rate.Period.ContainsDate(date) {
		return PricedNight{}, errors.New(
			"room type rate does not apply to pricing date",
		)
	}

	if adults < 0 {
		return PricedNight{}, errors.New(
			"adult count must not be negative",
		)
	}

	if children < 0 {
		return PricedNight{}, errors.New(
			"child count must not be negative",
		)
	}

	supplement, err :=
		rate.OccupancyPricing.Supplement(
			adults,
			children,
		)
	if err != nil {
		return PricedNight{}, fmt.Errorf(
			"calculate occupancy supplement: %w",
			err,
		)
	}

	total, err := rate.NightlyRate.Add(
		supplement,
	)
	if err != nil {
		return PricedNight{}, fmt.Errorf(
			"calculate nightly total: %w",
			err,
		)
	}

	return PricedNight{
		Date: date,

		BaseRate: rate.NightlyRate,

		OccupancySupplement: supplement,

		Total: total,
	}, nil
}

// ResolveRate finds the single active rate applicable to date.
//
// Zero matching rates means the stay has incomplete pricing.
// Multiple matching rates means pricing configuration is ambiguous.
func (c *Calculator) ResolveRate(
	rates []RoomTypeRate,
	roomTypeID interface {
		String() string
	},
	ratePlanID interface {
		String() string
	},
	date time.Time,
) (*RoomTypeRate, error) {
	date = NormalizeDate(date)

	if date.IsZero() {
		return nil, errors.New(
			"pricing date must not be zero",
		)
	}

	matches := make(
		[]RoomTypeRate,
		0,
		1,
	)

	roomTypeIDString := roomTypeID.String()
	ratePlanIDString := ratePlanID.String()

	for _, rate := range rates {
		if !rate.IsActive() {
			continue
		}

		if rate.RoomTypeID.String() !=
			roomTypeIDString {
			continue
		}

		if rate.RatePlanID.String() !=
			ratePlanIDString {
			continue
		}

		if !rate.Period.ContainsDate(date) {
			continue
		}

		matches = append(
			matches,
			rate,
		)
	}

	switch len(matches) {
	case 0:
		return nil, errors.New(
			"no active rate applies to pricing date",
		)

	case 1:
		rate := matches[0]

		return &rate, nil

	default:
		return nil, errors.New(
			"multiple active rates apply to pricing date",
		)
	}
}

// CalculateStay resolves and prices every occupied night.
//
// The caller remains responsible for converting configuration failures into
// HTTP/domain-facing errors such as:
//
//	ErrIncompleteStayPricing
//	ErrAmbiguousRate
//
// This calculator intentionally returns ordinary errors because it is a pure
// calculation component.
func (c *Calculator) CalculateStay(
	input StayCalculationInput,
) ([]PricedNight, Money, error) {
	stay := NormalizeRatePeriod(
		input.Stay,
	)

	if !stay.Valid() {
		return nil, Money{}, errors.New(
			"pricing stay period is invalid",
		)
	}

	if input.Adults < 0 {
		return nil, Money{}, errors.New(
			"adult count must not be negative",
		)
	}

	if input.Children < 0 {
		return nil, Money{}, errors.New(
			"child count must not be negative",
		)
	}

	currency := NormalizeCurrency(
		input.Currency,
	)

	if currency == "" {
		return nil, Money{}, errors.New(
			"pricing currency is required",
		)
	}

	// Work on a copy so caller-owned candidate ordering is never mutated.
	rates := append(
		[]RoomTypeRate(nil),
		input.Rates...,
	)

	sort.SliceStable(
		rates,
		func(i int, j int) bool {
			leftStart := NormalizeDate(
				rates[i].Period.StartDate,
			)

			rightStart := NormalizeDate(
				rates[j].Period.StartDate,
			)

			if !leftStart.Equal(rightStart) {
				return leftStart.Before(
					rightStart,
				)
			}

			leftEnd := NormalizeDate(
				rates[i].Period.EndDate,
			)

			rightEnd := NormalizeDate(
				rates[j].Period.EndDate,
			)

			if !leftEnd.Equal(rightEnd) {
				return leftEnd.Before(
					rightEnd,
				)
			}

			return rates[i].ID.String() <
				rates[j].ID.String()
		},
	)

	pricedNights := make(
		[]PricedNight,
		0,
		stay.Nights(),
	)

	total := Money{}

	for date := stay.StartDate; date.Before(stay.EndDate); date = date.AddDate(0, 0, 1) {
		rate, err := c.ResolveRate(
			rates,
			input.RoomTypeID,
			input.RatePlanID,
			date,
		)
		if err != nil {
			return nil, Money{},
				fmt.Errorf(
					"resolve rate for %s: %w",
					date.Format("2006-01-02"),
					err,
				)
		}

		if NormalizeCurrency(
			rate.Currency,
		) != currency {
			return nil, Money{},
				fmt.Errorf(
					"rate currency %q does not match expected currency %q",
					rate.Currency,
					currency,
				)
		}

		night, err := c.CalculateNight(
			*rate,
			date,
			input.Adults,
			input.Children,
		)
		if err != nil {
			return nil, Money{},
				fmt.Errorf(
					"calculate price for %s: %w",
					date.Format("2006-01-02"),
					err,
				)
		}

		nextTotal, err := total.Add(
			night.Total,
		)
		if err != nil {
			return nil, Money{},
				fmt.Errorf(
					"calculate accommodation total: %w",
					err,
				)
		}

		total = nextTotal

		pricedNights = append(
			pricedNights,
			night,
		)
	}

	return pricedNights, total, nil
}

// CalculateOccupancySupplement calculates the per-night occupancy supplement
// independently of a complete room-type rate.
func (c *Calculator) CalculateOccupancySupplement(
	pricing OccupancyPricing,
	adults int,
	children int,
) (Money, error) {
	if adults < 0 {
		return Money{}, errors.New(
			"adult count must not be negative",
		)
	}

	if children < 0 {
		return Money{}, errors.New(
			"child count must not be negative",
		)
	}

	return pricing.Supplement(
		adults,
		children,
	)
}

// SumNights calculates the exact total represented by pricing nights.
func (c *Calculator) SumNights(
	nights []PricedNight,
) (Money, error) {
	total := Money{}

	for _, night := range nights {
		next, err := total.Add(
			night.Total,
		)
		if err != nil {
			return Money{}, fmt.Errorf(
				"sum priced nights: %w",
				err,
			)
		}

		total = next
	}

	return total, nil
}

// ValidateNight validates internal consistency of one calculated pricing night.
func (c *Calculator) ValidateNight(
	night PricedNight,
) error {
	if NormalizeDate(night.Date).IsZero() {
		return errors.New(
			"priced night date is required",
		)
	}

	if night.BaseRate.IsNegative() {
		return errors.New(
			"priced night base rate must not be negative",
		)
	}

	if night.OccupancySupplement.IsNegative() {
		return errors.New(
			"priced night occupancy supplement must not be negative",
		)
	}

	if night.Total.IsNegative() {
		return errors.New(
			"priced night total must not be negative",
		)
	}

	expected, err := night.BaseRate.Add(
		night.OccupancySupplement,
	)
	if err != nil {
		return fmt.Errorf(
			"validate priced night: %w",
			err,
		)
	}

	if expected != night.Total {
		return errors.New(
			"priced night total does not equal base rate plus occupancy supplement",
		)
	}

	return nil
}

// ValidateStayCalculation validates the internal consistency of a calculated
// collection of nightly prices.
func (c *Calculator) ValidateStayCalculation(
	stay RatePeriod,
	nights []PricedNight,
	total Money,
) error {
	stay = NormalizeRatePeriod(stay)

	if !stay.Valid() {
		return errors.New(
			"pricing stay period is invalid",
		)
	}

	if len(nights) != stay.Nights() {
		return errors.New(
			"priced nights do not completely cover the stay",
		)
	}

	seen := make(
		map[string]struct{},
		len(nights),
	)

	for _, night := range nights {
		if err := c.ValidateNight(
			night,
		); err != nil {
			return err
		}

		date := NormalizeDate(
			night.Date,
		)

		if !stay.ContainsDate(date) {
			return errors.New(
				"priced night lies outside the requested stay",
			)
		}

		key := date.Format(
			"2006-01-02",
		)

		if _, exists := seen[key]; exists {
			return errors.New(
				"pricing contains duplicate nightly dates",
			)
		}

		seen[key] = struct{}{}
	}

	calculatedTotal, err := c.SumNights(
		nights,
	)
	if err != nil {
		return err
	}

	if calculatedTotal != total {
		return errors.New(
			"accommodation total does not equal the sum of priced nights",
		)
	}

	return nil
}
