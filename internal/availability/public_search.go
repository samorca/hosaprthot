package availability

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
	"github.com/samorca/gcirh/internal/pricing"
	"github.com/samorca/gcirh/internal/properties"
	"github.com/samorca/gcirh/internal/rooms"
)

type PublicSearchInput struct {
	OrganizationSlug string
	PropertySlug     string
	Location         string
	Stay             DatePeriod
	Adults           int
	Children         int
	Rooms            int
}

type PublicSearchPage struct {
	Properties []PublicPropertyResult `json:"properties"`
	Meta       pagination.Meta        `json:"meta"`
}

type PublicPropertyResult struct {
	Property properties.PublicProperty `json:"property"`
	Offers   []PublicOffer             `json:"offers"`
}

type PublicOffer struct {
	RoomTypeID   identifiers.ID `json:"room_type_id"`
	RoomTypeName string         `json:"room_type_name"`
	RoomTypeCode string         `json:"room_type_code"`
	Capacity     int            `json:"capacity"`
	RatePlanID   identifiers.ID `json:"rate_plan_id"`
	RatePlanName string         `json:"rate_plan_name"`
	Currency     string         `json:"currency"`
	TotalMinor   int64          `json:"total_minor"`
	Breakfast    bool           `json:"breakfast_included"`
	Refundable   bool           `json:"refundable"`
	Cancellation string         `json:"cancellation_policy,omitempty"`
	Remaining    int            `json:"remaining_inventory"`
}

func (s *Service) SearchPublic(
	ctx context.Context,
	input PublicSearchInput,
	page pagination.Params,
) (PublicSearchPage, error) {
	if s.properties == nil || s.rooms == nil || s.pricing == nil {
		return PublicSearchPage{}, errors.Internal(
			fmt.Errorf("public search dependencies are not configured"),
		).WithOperation("availability.public_search.configure")
	}

	input.OrganizationSlug = properties.NormalizeSlug(input.OrganizationSlug)
	input.PropertySlug = properties.NormalizeSlug(input.PropertySlug)
	input.Location = strings.TrimSpace(input.Location)
	input.Stay = NormalizeDatePeriod(input.Stay)

	if err := validatePublicSearchInput(input); err != nil {
		return PublicSearchPage{}, err
	}

	items, meta, err := s.properties.List(
		ctx,
		properties.ListFilter{
			Search:           input.Location,
			PublicOnly:       true,
			OrganizationSlug: input.OrganizationSlug,
			PropertySlug:     input.PropertySlug,
		},
		page,
	)
	if err != nil {
		return PublicSearchPage{}, err
	}

	result := PublicSearchPage{
		Properties: make([]PublicPropertyResult, len(items)),
		Meta:       meta,
	}

	const propertySearchConcurrency = 4
	semaphore := make(chan struct{}, propertySearchConcurrency)
	errs := make([]error, len(items))
	var wait sync.WaitGroup

	for index := range items {
		wait.Add(1)
		go func(index int) {
			defer wait.Done()
			select {
			case semaphore <- struct{}{}:
				defer func() { <-semaphore }()
			case <-ctx.Done():
				errs[index] = ctx.Err()
				return
			}

			property := items[index]
			offers, searchErr := s.publicPropertyOffers(
				ctx,
				property.ID,
				input,
			)
			if searchErr != nil {
				errs[index] = searchErr
				return
			}
			result.Properties[index] = PublicPropertyResult{
				Property: property.Public(nil, nil),
				Offers:   offers,
			}
		}(index)
	}
	wait.Wait()

	for _, searchErr := range errs {
		if searchErr != nil {
			return PublicSearchPage{}, searchErr
		}
	}

	return result, nil
}

func (s *Service) publicPropertyOffers(
	ctx context.Context,
	propertyID identifiers.ID,
	input PublicSearchInput,
) ([]PublicOffer, error) {
	roomTypes, err := s.listPublicRoomTypes(ctx, propertyID)
	if err != nil {
		return nil, err
	}
	ratePlans, err := s.listPublicRatePlans(ctx, propertyID)
	if err != nil {
		return nil, err
	}

	offers := make([]PublicOffer, 0, len(roomTypes))
	for _, roomType := range roomTypes {
		if !roomType.AllowsOccupancy(input.Adults, input.Children) {
			continue
		}

		availability, err := s.Check(
			ctx,
			Query{
				PropertyID: propertyID,
				RoomTypeID: roomType.ID,
				Stay:       input.Stay,
				Adults:     input.Adults,
				Children:   input.Children,
			},
		)
		if err != nil {
			return nil, err
		}
		if !availability.Available ||
			availability.MinimumRemainingInventory < input.Rooms {
			continue
		}

		var bestOffer *PublicOffer
		for _, ratePlan := range ratePlans {
			price, priceErr := s.pricing.PriceStay(
				ctx,
				pricing.StayPriceInput{
					PropertyID: propertyID,
					RoomTypeID: roomType.ID,
					RatePlanID: ratePlan.ID,
					CheckIn:    input.Stay.StartDate,
					CheckOut:   input.Stay.EndDate,
					Adults:     input.Adults,
					Children:   input.Children,
					BookedAt:   s.now(),
				},
			)
			if priceErr != nil {
				if isPublicRateUnavailable(priceErr) {
					continue
				}
				return nil, priceErr
			}

			candidate := PublicOffer{
				RoomTypeID:   roomType.ID,
				RoomTypeName: roomType.Name,
				RoomTypeCode: roomType.Code,
				Capacity:     roomType.Occupancy.MaxOccupancy,
				RatePlanID:   ratePlan.ID,
				RatePlanName: ratePlan.Name,
				Currency:     price.Currency,
				TotalMinor:   price.AccommodationTotal.MinorUnits,
				Breakfast:    ratePlan.BreakfastIncluded,
				Refundable:   ratePlan.Refundable,
				Remaining:    availability.MinimumRemainingInventory,
			}
			if ratePlan.CancellationPolicy != nil {
				candidate.Cancellation = *ratePlan.CancellationPolicy
			}

			if bestOffer == nil ||
				candidate.Currency == bestOffer.Currency &&
					candidate.TotalMinor < bestOffer.TotalMinor {
				copy := candidate
				bestOffer = &copy
			}
		}

		if bestOffer != nil {
			offers = append(offers, *bestOffer)
		}
	}

	sort.Slice(offers, func(i, j int) bool {
		if offers[i].Currency == offers[j].Currency &&
			offers[i].TotalMinor != offers[j].TotalMinor {
			return offers[i].TotalMinor < offers[j].TotalMinor
		}
		return offers[i].RoomTypeName < offers[j].RoomTypeName
	})
	return offers, nil
}

func (s *Service) listPublicRoomTypes(
	ctx context.Context,
	propertyID identifiers.ID,
) ([]rooms.RoomType, error) {
	page := pagination.Params{
		Page:     1,
		PageSize: pagination.MaxPageSize,
	}
	var result []rooms.RoomType
	for {
		items, meta, err := s.rooms.ListRoomTypes(
			ctx,
			rooms.RoomTypeListFilter{
				PropertyID: propertyID,
				PublicOnly: true,
			},
			page,
		)
		if err != nil {
			return nil, err
		}
		result = append(result, items...)
		if !meta.HasNext {
			return result, nil
		}
		page.Page++
	}
}

func (s *Service) listPublicRatePlans(
	ctx context.Context,
	propertyID identifiers.ID,
) ([]pricing.RatePlan, error) {
	page := pagination.Params{
		Page:     1,
		PageSize: pagination.MaxPageSize,
	}
	var result []pricing.RatePlan
	for {
		items, meta, err := s.pricing.ListRatePlans(
			ctx,
			pricing.RatePlanListFilter{
				PropertyID: propertyID,
				PublicOnly: true,
			},
			page,
		)
		if err != nil {
			return nil, err
		}
		result = append(result, items...)
		if !meta.HasNext {
			return result, nil
		}
		page.Page++
	}
}

func validatePublicSearchInput(input PublicSearchInput) error {
	if input.OrganizationSlug == "" {
		return errors.InvalidArgument("organization slug is required")
	}
	if len(input.Location) > 200 {
		return errors.InvalidArgument("location must be 200 characters or fewer")
	}
	if !input.Stay.Valid() {
		return ErrInvalidStayPeriod(input.Stay)
	}
	if input.Adults < 1 || input.Children < 0 ||
		input.Rooms < 1 || input.Rooms > 100 {
		return errors.InvalidArgument("guest and room counts are invalid")
	}
	return nil
}

func isPublicRateUnavailable(err error) bool {
	return errors.IsCode(err, errors.CodeNotFound) ||
		errors.IsCode(err, errors.CodePreconditionFailed)
}
