package pricing

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
	"github.com/samorca/gcirh/internal/properties"
	"github.com/samorca/gcirh/internal/rooms"
)

// Clock returns the current time.
//
// Injecting time keeps pricing lifecycle operations deterministic in tests.
type Clock func() time.Time

// IDGenerator creates internal domain identifiers.
type IDGenerator func() (identifiers.ID, error)

// ServiceConfig contains dependencies required by the pricing service.
type ServiceConfig struct {
	Repository Repository
	Database   database.Querier

	Properties *properties.Service
	Rooms      *rooms.Service

	Clock       Clock
	IDGenerator IDGenerator
}

// Service implements rate-plan management, room-type pricing, and exact stay
// price calculation.
type Service struct {
	repository Repository
	db         database.Querier

	properties *properties.Service
	rooms      *rooms.Service

	clock      Clock
	generateID IDGenerator
}

// NewService creates the pricing service.
func NewService(
	cfg ServiceConfig,
) (*Service, error) {
	if cfg.Repository == nil {
		return nil, errors.New(
			"pricing repository must not be nil",
		)
	}

	if cfg.Database == nil {
		return nil, errors.New(
			"pricing database must not be nil",
		)
	}

	if cfg.Properties == nil {
		return nil, errors.New(
			"properties service must not be nil",
		)
	}

	if cfg.Rooms == nil {
		return nil, errors.New(
			"rooms service must not be nil",
		)
	}

	clock := cfg.Clock
	if clock == nil {
		clock = time.Now
	}

	generateID := cfg.IDGenerator
	if generateID == nil {
		generateID = identifiers.New
	}

	return &Service{
		repository: cfg.Repository,
		db:         cfg.Database,

		properties: cfg.Properties,
		rooms:      cfg.Rooms,

		clock:      clock,
		generateID: generateID,
	}, nil
}

// -------------------------------------------------------------------------
// Rate Plans
// -------------------------------------------------------------------------

// CreateRatePlanInput contains externally supplied rate-plan values.
type CreateRatePlanInput struct {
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

// CreateRatePlan creates a property-scoped rate plan.
//
// Plans default to INACTIVE and unpublished. Public visibility is allowed only
// when the plan is ACTIVE and satisfies the basic publication requirements.
func (s *Service) CreateRatePlan(
	ctx context.Context,
	propertyID identifiers.ID,
	input CreateRatePlanInput,
) (*RatePlan, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	property, err := s.ensurePropertyAvailable(
		ctx,
		propertyID,
	)
	if err != nil {
		return nil, err
	}

	id, err := s.generateID()
	if err != nil {
		return nil, ErrRatePlanPersistence(
			operationRatePlanCreate,
			err,
		)
	}

	status := input.Status
	if status == "" {
		status = StatusInactive
	}

	newRatePlan := NewRatePlan{
		ID: id,

		PropertyID: propertyID,

		Name: strings.TrimSpace(
			input.Name,
		),

		Code: NormalizeRatePlanCode(
			input.Code,
		),

		Description: normalizePricingOptional(
			input.Description,
		),

		Status: status,

		Currency: NormalizeCurrency(
			input.Currency,
		),

		StayRestrictions: cloneStayRestrictions(
			input.StayRestrictions,
		),

		BookingWindow: cloneBookingWindow(
			input.BookingWindow,
		),

		BreakfastIncluded: input.BreakfastIncluded,
		Refundable:        input.Refundable,

		CancellationPolicy: normalizePricingOptional(
			input.CancellationPolicy,
		),

		PublicVisible: input.PublicVisible,

		SortOrder: input.SortOrder,
	}

	if newRatePlan.Status != StatusActive {
		newRatePlan.PublicVisible = false
	}

	if err := ValidateNewRatePlan(
		newRatePlan,
	); err != nil {
		return nil, err
	}

	if newRatePlan.Currency !=
		NormalizeCurrency(property.Currency) {
		return nil, ErrPropertyCurrencyMismatch(
			newRatePlan.Currency,
			NormalizeCurrency(property.Currency),
		)
	}

	if err := s.ensureRatePlanIdentityAvailable(
		ctx,
		propertyID,
		newRatePlan.Name,
		newRatePlan.Code,
		nil,
	); err != nil {
		return nil, err
	}

	now := s.now()

	ratePlan := &RatePlan{
		ID: newRatePlan.ID,

		PropertyID: newRatePlan.PropertyID,

		Name: newRatePlan.Name,
		Code: newRatePlan.Code,

		Description: cloneStringPointer(
			newRatePlan.Description,
		),

		Status: newRatePlan.Status,

		Currency: newRatePlan.Currency,

		StayRestrictions: cloneStayRestrictions(
			newRatePlan.StayRestrictions,
		),

		BookingWindow: cloneBookingWindow(
			newRatePlan.BookingWindow,
		),

		BreakfastIncluded: newRatePlan.BreakfastIncluded,

		Refundable: newRatePlan.Refundable,

		CancellationPolicy: cloneStringPointer(
			newRatePlan.CancellationPolicy,
		),

		PublicVisible: newRatePlan.PublicVisible,

		SortOrder: newRatePlan.SortOrder,

		CreatedAt: now,
		UpdatedAt: now,
	}

	if ratePlan.PublicVisible {
		if err := validateRatePlanPublication(
			ratePlan,
		); err != nil {
			return nil, err
		}
	}

	if err := s.repository.CreateRatePlan(
		ctx,
		s.db,
		ratePlan,
	); err != nil {
		return nil, err
	}

	return ratePlan, nil
}

// GetRatePlan retrieves a property-scoped rate plan.
func (s *Service) GetRatePlan(
	ctx context.Context,
	propertyID identifiers.ID,
	ratePlanID identifiers.ID,
) (*RatePlan, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	return s.repository.GetRatePlanByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		ratePlanID,
	)
}

// GetPublicRatePlanByCode returns one guest-visible rate plan.
func (s *Service) GetPublicRatePlanByCode(
	ctx context.Context,
	propertyID identifiers.ID,
	code string,
) (*PublicRatePlan, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	ratePlan, err := s.repository.GetRatePlanByCode(
		ctx,
		s.db,
		propertyID,
		NormalizeRatePlanCode(code),
	)
	if err != nil {
		return nil, err
	}

	if !ratePlan.IsPublic() {
		return nil, ErrRatePlanNotFound(
			ratePlan.ID,
		)
	}

	view := ratePlan.Public()

	return &view, nil
}

// ListRatePlans returns rate plans and pagination metadata.
func (s *Service) ListRatePlans(
	ctx context.Context,
	filter RatePlanListFilter,
	page pagination.Params,
) ([]RatePlan, pagination.Meta, error) {
	if err := s.ensureReady(); err != nil {
		return nil, pagination.Meta{}, err
	}

	if filter.PropertyID.IsZero() {
		return nil, pagination.Meta{},
			ErrRatePlanPropertyMismatch()
	}

	if filter.Status != nil {
		if err := ValidateStatus(
			*filter.Status,
		); err != nil {
			return nil, pagination.Meta{}, err
		}
	}

	filter.Search = strings.TrimSpace(
		filter.Search,
	)

	if filter.Currency != nil {
		currency := NormalizeCurrency(
			*filter.Currency,
		)

		filter.Currency = &currency
	}

	ratePlans, total, err :=
		s.repository.ListRatePlans(
			ctx,
			s.db,
			filter,
			page,
		)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	return ratePlans, pagination.NewMeta(
		page,
		total,
	), nil
}

// UpdateRatePlan updates mutable rate-plan configuration.
func (s *Service) UpdateRatePlan(
	ctx context.Context,
	propertyID identifiers.ID,
	ratePlanID identifiers.ID,
	input UpdateRatePlan,
) (*RatePlan, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	property, err := s.ensurePropertyAvailable(
		ctx,
		propertyID,
	)
	if err != nil {
		return nil, err
	}

	ratePlan, err := s.ensureMutableRatePlan(
		ctx,
		propertyID,
		ratePlanID,
	)
	if err != nil {
		return nil, err
	}

	input = normalizeUpdateRatePlan(input)

	if err := ValidateUpdateRatePlan(
		input,
	); err != nil {
		return nil, err
	}

	if input.Currency !=
		NormalizeCurrency(property.Currency) {
		return nil, ErrPropertyCurrencyMismatch(
			input.Currency,
			NormalizeCurrency(property.Currency),
		)
	}

	if err := s.ensureRatePlanIdentityAvailable(
		ctx,
		propertyID,
		input.Name,
		input.Code,
		&ratePlanID,
	); err != nil {
		return nil, err
	}

	// Prevent changing a rate plan's currency while active/non-deleted rates
	// still reference it. Those rate rows copy the rate-plan currency.
	if input.Currency != ratePlan.Currency {
		hasRates, err := s.repository.RatePlanHasRates(
			ctx,
			s.db,
			propertyID,
			ratePlanID,
		)
		if err != nil {
			return nil, err
		}

		if hasRates {
			return nil, ErrRatePlanInUse(
				ratePlanID,
			)
		}
	}

	if ratePlan.PublicVisible {
		candidate := *ratePlan

		applyRatePlanUpdate(
			&candidate,
			input,
		)

		if err := validateRatePlanPublication(
			&candidate,
		); err != nil {
			return nil, err
		}
	}

	if err := s.repository.UpdateRatePlan(
		ctx,
		s.db,
		propertyID,
		ratePlanID,
		input,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetRatePlanByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		ratePlanID,
	)
}

// ActivateRatePlan makes a non-deactivated rate plan active.
func (s *Service) ActivateRatePlan(
	ctx context.Context,
	propertyID identifiers.ID,
	ratePlanID identifiers.ID,
) (*RatePlan, error) {
	ratePlan, err := s.ensureMutableRatePlan(
		ctx,
		propertyID,
		ratePlanID,
	)
	if err != nil {
		return nil, err
	}

	if ratePlan.IsDeactivated() {
		return nil, ErrInvalidRatePlanTransition(
			ratePlan.Status,
			StatusActive,
		)
	}

	if ratePlan.Status == StatusActive {
		return ratePlan, nil
	}

	if err := s.repository.UpdateRatePlanStatus(
		ctx,
		s.db,
		propertyID,
		ratePlanID,
		StatusActive,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetRatePlanByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		ratePlanID,
	)
}

// SetRatePlanInactive makes a rate plan inactive and unpublished.
func (s *Service) SetRatePlanInactive(
	ctx context.Context,
	propertyID identifiers.ID,
	ratePlanID identifiers.ID,
) (*RatePlan, error) {
	ratePlan, err := s.ensureMutableRatePlan(
		ctx,
		propertyID,
		ratePlanID,
	)
	if err != nil {
		return nil, err
	}

	if ratePlan.IsDeactivated() {
		return nil, ErrRatePlanAlreadyDeactivated(
			ratePlanID,
		)
	}

	if ratePlan.Status == StatusInactive &&
		!ratePlan.PublicVisible {
		return ratePlan, nil
	}

	if err := s.repository.UpdateRatePlanStatus(
		ctx,
		s.db,
		propertyID,
		ratePlanID,
		StatusInactive,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetRatePlanByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		ratePlanID,
	)
}

// PublishRatePlan makes an eligible rate plan guest-visible.
func (s *Service) PublishRatePlan(
	ctx context.Context,
	propertyID identifiers.ID,
	ratePlanID identifiers.ID,
) (*RatePlan, error) {
	ratePlan, err := s.ensureMutableRatePlan(
		ctx,
		propertyID,
		ratePlanID,
	)
	if err != nil {
		return nil, err
	}

	if ratePlan.PublicVisible {
		return ratePlan, nil
	}

	if err := validateRatePlanPublication(
		ratePlan,
	); err != nil {
		return nil, err
	}

	if err := s.repository.SetRatePlanPublicVisibility(
		ctx,
		s.db,
		propertyID,
		ratePlanID,
		true,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetRatePlanByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		ratePlanID,
	)
}

// UnpublishRatePlan removes guest-facing visibility.
func (s *Service) UnpublishRatePlan(
	ctx context.Context,
	propertyID identifiers.ID,
	ratePlanID identifiers.ID,
) (*RatePlan, error) {
	ratePlan, err := s.ensureMutableRatePlan(
		ctx,
		propertyID,
		ratePlanID,
	)
	if err != nil {
		return nil, err
	}

	if !ratePlan.PublicVisible {
		return ratePlan, nil
	}

	if err := s.repository.SetRatePlanPublicVisibility(
		ctx,
		s.db,
		propertyID,
		ratePlanID,
		false,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetRatePlanByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		ratePlanID,
	)
}

// DeactivateRatePlan administratively deactivates and unpublishes a rate plan.
func (s *Service) DeactivateRatePlan(
	ctx context.Context,
	propertyID identifiers.ID,
	ratePlanID identifiers.ID,
) (*RatePlan, error) {
	ratePlan, err := s.ensureMutableRatePlan(
		ctx,
		propertyID,
		ratePlanID,
	)
	if err != nil {
		return nil, err
	}

	if ratePlan.IsDeactivated() {
		return nil, ErrRatePlanAlreadyDeactivated(
			ratePlanID,
		)
	}

	if err := s.repository.DeactivateRatePlan(
		ctx,
		s.db,
		propertyID,
		ratePlanID,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetRatePlanByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		ratePlanID,
	)
}

// ReactivateRatePlan clears administrative deactivation and returns the plan
// to INACTIVE. Activation/publication remain separate operations.
func (s *Service) ReactivateRatePlan(
	ctx context.Context,
	propertyID identifiers.ID,
	ratePlanID identifiers.ID,
) (*RatePlan, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	ratePlan, err :=
		s.repository.GetRatePlanByPropertyAndID(
			ctx,
			s.db,
			propertyID,
			ratePlanID,
		)
	if err != nil {
		return nil, err
	}

	if ratePlan.IsDeleted() {
		return nil, ErrRatePlanDeleted(
			ratePlanID,
		)
	}

	if !ratePlan.IsDeactivated() {
		return nil, ErrRatePlanNotDeactivated(
			ratePlanID,
		)
	}

	if err := s.repository.ReactivateRatePlan(
		ctx,
		s.db,
		propertyID,
		ratePlanID,
		StatusInactive,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetRatePlanByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		ratePlanID,
	)
}

// SoftDeleteRatePlan deletes a deactivated plan when no non-deleted rates
// reference it.
func (s *Service) SoftDeleteRatePlan(
	ctx context.Context,
	propertyID identifiers.ID,
	ratePlanID identifiers.ID,
) error {
	if err := s.ensureReady(); err != nil {
		return err
	}

	ratePlan, err :=
		s.repository.GetRatePlanByPropertyAndID(
			ctx,
			s.db,
			propertyID,
			ratePlanID,
		)
	if err != nil {
		return err
	}

	if ratePlan.IsDeleted() {
		return ErrRatePlanDeleted(ratePlanID)
	}

	if !ratePlan.IsDeactivated() {
		return ErrInvalidRatePlanTransition(
			ratePlan.Status,
			StatusInactive,
		)
	}

	hasRates, err := s.repository.RatePlanHasRates(
		ctx,
		s.db,
		propertyID,
		ratePlanID,
	)
	if err != nil {
		return err
	}

	if hasRates {
		return ErrRatePlanInUse(ratePlanID)
	}

	return s.repository.SoftDeleteRatePlan(
		ctx,
		s.db,
		propertyID,
		ratePlanID,
		s.now(),
	)
}

// -------------------------------------------------------------------------
// Room-Type Rates
// -------------------------------------------------------------------------

// CreateRoomTypeRateInput contains externally supplied room-type-rate values.
type CreateRoomTypeRateInput struct {
	RoomTypeID identifiers.ID
	RatePlanID identifiers.ID

	Period RatePeriod

	NightlyRate Money

	Currency string

	OccupancyPricing OccupancyPricing

	Status Status
}

// CreateRoomTypeRate creates a non-overlapping room-type price interval.
func (s *Service) CreateRoomTypeRate(
	ctx context.Context,
	propertyID identifiers.ID,
	input CreateRoomTypeRateInput,
) (*RoomTypeRate, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	property, roomType, ratePlan, err :=
		s.resolveRateDependencies(
			ctx,
			propertyID,
			input.RoomTypeID,
			input.RatePlanID,
		)
	if err != nil {
		return nil, err
	}

	id, err := s.generateID()
	if err != nil {
		return nil, ErrRoomTypeRatePersistence(
			operationRateCreate,
			err,
		)
	}

	status := input.Status
	if status == "" {
		status = StatusInactive
	}

	newRate := NewRoomTypeRate{
		ID: id,

		PropertyID: propertyID,

		RoomTypeID: input.RoomTypeID,
		RatePlanID: input.RatePlanID,

		Period: NormalizeRatePeriod(
			input.Period,
		),

		NightlyRate: input.NightlyRate,

		Currency: NormalizeCurrency(
			input.Currency,
		),

		OccupancyPricing: input.OccupancyPricing,

		Status: status,
	}

	if err := ValidateNewRoomTypeRate(
		newRate,
	); err != nil {
		return nil, err
	}

	if err := validateRateCurrencies(
		newRate.Currency,
		property.Currency,
		ratePlan.Currency,
	); err != nil {
		return nil, err
	}

	if err := validateIncludedOccupancy(
		roomType,
		newRate.OccupancyPricing,
	); err != nil {
		return nil, err
	}

	if err := s.ensureRatePeriodAvailable(
		ctx,
		propertyID,
		newRate.RoomTypeID,
		newRate.RatePlanID,
		newRate.Period,
		nil,
	); err != nil {
		return nil, err
	}

	now := s.now()

	rate := &RoomTypeRate{
		ID: newRate.ID,

		PropertyID: newRate.PropertyID,

		RoomTypeID: newRate.RoomTypeID,
		RatePlanID: newRate.RatePlanID,

		Period: newRate.Period,

		NightlyRate: newRate.NightlyRate,

		Currency: newRate.Currency,

		OccupancyPricing: newRate.OccupancyPricing,

		Status: newRate.Status,

		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.repository.CreateRoomTypeRate(
		ctx,
		s.db,
		rate,
	); err != nil {
		return nil, err
	}

	return rate, nil
}

// GetRoomTypeRate returns one property-scoped pricing record.
func (s *Service) GetRoomTypeRate(
	ctx context.Context,
	propertyID identifiers.ID,
	rateID identifiers.ID,
) (*RoomTypeRate, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	return s.repository.GetRoomTypeRateByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		rateID,
	)
}

// ListRoomTypeRates returns pricing records and pagination metadata.
func (s *Service) ListRoomTypeRates(
	ctx context.Context,
	filter RoomTypeRateListFilter,
	page pagination.Params,
) ([]RoomTypeRate, pagination.Meta, error) {
	if err := s.ensureReady(); err != nil {
		return nil, pagination.Meta{}, err
	}

	filter.OverlappingPeriod = cloneRatePeriod(
		filter.OverlappingPeriod,
	)

	if filter.Currency != nil {
		currency := NormalizeCurrency(
			*filter.Currency,
		)

		filter.Currency = &currency
	}

	if err := ValidateRateListFilter(
		filter,
	); err != nil {
		return nil, pagination.Meta{}, err
	}

	rates, total, err :=
		s.repository.ListRoomTypeRates(
			ctx,
			s.db,
			filter,
			page,
		)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	return rates, pagination.NewMeta(
		page,
		total,
	), nil
}

// UpdateRoomTypeRate updates one price interval.
//
// RoomTypeID and RatePlanID are immutable in this operation. Moving a rate
// between those identities should be modeled as create/delete rather than
// silently changing its business identity.
func (s *Service) UpdateRoomTypeRate(
	ctx context.Context,
	propertyID identifiers.ID,
	rateID identifiers.ID,
	input UpdateRoomTypeRate,
) (*RoomTypeRate, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	existing, err := s.ensureMutableRoomTypeRate(
		ctx,
		propertyID,
		rateID,
	)
	if err != nil {
		return nil, err
	}

	property, roomType, ratePlan, err :=
		s.resolveRateDependencies(
			ctx,
			propertyID,
			existing.RoomTypeID,
			existing.RatePlanID,
		)
	if err != nil {
		return nil, err
	}

	input.Period = NormalizeRatePeriod(
		input.Period,
	)

	input.Currency = NormalizeCurrency(
		input.Currency,
	)

	if err := ValidateUpdateRoomTypeRate(
		input,
	); err != nil {
		return nil, err
	}

	if err := validateRateCurrencies(
		input.Currency,
		property.Currency,
		ratePlan.Currency,
	); err != nil {
		return nil, err
	}

	if err := validateIncludedOccupancy(
		roomType,
		input.OccupancyPricing,
	); err != nil {
		return nil, err
	}

	if err := s.ensureRatePeriodAvailable(
		ctx,
		propertyID,
		existing.RoomTypeID,
		existing.RatePlanID,
		input.Period,
		&rateID,
	); err != nil {
		return nil, err
	}

	if err := s.repository.UpdateRoomTypeRate(
		ctx,
		s.db,
		propertyID,
		rateID,
		input,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetRoomTypeRateByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		rateID,
	)
}

// ActivateRoomTypeRate activates a non-deactivated price interval.
func (s *Service) ActivateRoomTypeRate(
	ctx context.Context,
	propertyID identifiers.ID,
	rateID identifiers.ID,
) (*RoomTypeRate, error) {
	rate, err := s.ensureMutableRoomTypeRate(
		ctx,
		propertyID,
		rateID,
	)
	if err != nil {
		return nil, err
	}

	if rate.IsDeactivated() {
		return nil,
			ErrInvalidRoomTypeRateTransition(
				rate.Status,
				StatusActive,
			)
	}

	if rate.Status == StatusActive {
		return rate, nil
	}

	if err := s.repository.UpdateRoomTypeRateStatus(
		ctx,
		s.db,
		propertyID,
		rateID,
		StatusActive,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetRoomTypeRateByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		rateID,
	)
}

// SetRoomTypeRateInactive makes a price interval inactive.
func (s *Service) SetRoomTypeRateInactive(
	ctx context.Context,
	propertyID identifiers.ID,
	rateID identifiers.ID,
) (*RoomTypeRate, error) {
	rate, err := s.ensureMutableRoomTypeRate(
		ctx,
		propertyID,
		rateID,
	)
	if err != nil {
		return nil, err
	}

	if rate.IsDeactivated() {
		return nil,
			ErrRoomTypeRateAlreadyDeactivated(
				rateID,
			)
	}

	if rate.Status == StatusInactive {
		return rate, nil
	}

	if err := s.repository.UpdateRoomTypeRateStatus(
		ctx,
		s.db,
		propertyID,
		rateID,
		StatusInactive,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetRoomTypeRateByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		rateID,
	)
}

// DeactivateRoomTypeRate administratively deactivates a pricing interval.
func (s *Service) DeactivateRoomTypeRate(
	ctx context.Context,
	propertyID identifiers.ID,
	rateID identifiers.ID,
) (*RoomTypeRate, error) {
	rate, err := s.ensureMutableRoomTypeRate(
		ctx,
		propertyID,
		rateID,
	)
	if err != nil {
		return nil, err
	}

	if rate.IsDeactivated() {
		return nil,
			ErrRoomTypeRateAlreadyDeactivated(
				rateID,
			)
	}

	if err := s.repository.DeactivateRoomTypeRate(
		ctx,
		s.db,
		propertyID,
		rateID,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetRoomTypeRateByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		rateID,
	)
}

// ReactivateRoomTypeRate clears deactivation and returns the rate to INACTIVE.
func (s *Service) ReactivateRoomTypeRate(
	ctx context.Context,
	propertyID identifiers.ID,
	rateID identifiers.ID,
) (*RoomTypeRate, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	rate, err :=
		s.repository.GetRoomTypeRateByPropertyAndID(
			ctx,
			s.db,
			propertyID,
			rateID,
		)
	if err != nil {
		return nil, err
	}

	if rate.IsDeleted() {
		return nil, ErrRoomTypeRateDeleted(
			rateID,
		)
	}

	if !rate.IsDeactivated() {
		return nil, ErrRoomTypeRateNotDeactivated(
			rateID,
		)
	}

	if err := s.repository.ReactivateRoomTypeRate(
		ctx,
		s.db,
		propertyID,
		rateID,
		StatusInactive,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetRoomTypeRateByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		rateID,
	)
}

// SoftDeleteRoomTypeRate soft-deletes a deactivated price interval.
func (s *Service) SoftDeleteRoomTypeRate(
	ctx context.Context,
	propertyID identifiers.ID,
	rateID identifiers.ID,
) error {
	if err := s.ensureReady(); err != nil {
		return err
	}

	rate, err :=
		s.repository.GetRoomTypeRateByPropertyAndID(
			ctx,
			s.db,
			propertyID,
			rateID,
		)
	if err != nil {
		return err
	}

	if rate.IsDeleted() {
		return ErrRoomTypeRateDeleted(rateID)
	}

	if !rate.IsDeactivated() {
		return ErrInvalidRoomTypeRateTransition(
			rate.Status,
			StatusInactive,
		)
	}

	return s.repository.SoftDeleteRoomTypeRate(
		ctx,
		s.db,
		propertyID,
		rateID,
		s.now(),
	)
}

// -------------------------------------------------------------------------
// Stay Pricing
// -------------------------------------------------------------------------

// PriceStay calculates exact accommodation pricing for every requested night.
//
// It does not evaluate availability and does not include taxes, discounts,
// fees, deposits, invoices, or payments.
func (s *Service) PriceStay(
	ctx context.Context,
	input StayPriceInput,
) (*StayPrice, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	input.CheckIn = NormalizeDate(
		input.CheckIn,
	)

	input.CheckOut = NormalizeDate(
		input.CheckOut,
	)

	if err := ValidateStayPriceInput(
		input,
	); err != nil {
		return nil, err
	}

	property, roomType, ratePlan, err :=
		s.resolveRateDependencies(
			ctx,
			input.PropertyID,
			input.RoomTypeID,
			input.RatePlanID,
		)
	if err != nil {
		return nil, err
	}

	if !roomType.AllowsOccupancy(
		input.Adults,
		input.Children,
	) {
		return nil, ErrOccupancyCannotBePriced(
			"guest counts exceed room type capacity",
		)
	}

	if !ratePlan.IsActive() {
		return nil, ErrRatePlanNotFound(
			ratePlan.ID,
		)
	}

	stay := RatePeriod{
		StartDate: input.CheckIn,
		EndDate:   input.CheckOut,
	}

	nights := calendarDaysBetween(
		stay.StartDate,
		stay.EndDate,
	)

	if !ratePlan.AllowsStay(nights) {
		return nil, ErrRatePlanStayRestriction(
			ratePlan.ID,
			nights,
		)
	}

	advanceDays, err := bookingAdvanceDays(
		property.Timezone,
		input.BookedAt,
		stay.StartDate,
	)
	if err != nil {
		return nil, ErrRoomTypeRatePersistence(
			operationStayPrice,
			err,
		)
	}

	if !ratePlan.AllowsBookingWindow(
		advanceDays,
	) {
		return nil, ErrRatePlanBookingWindow(
			ratePlan.ID,
			advanceDays,
		)
	}

	query := ActiveRateQuery{
		PropertyID: input.PropertyID,
		RoomTypeID: input.RoomTypeID,

		RatePlanID: &input.RatePlanID,

		Stay: stay,
	}

	if err := ValidateActiveRateQuery(
		query,
	); err != nil {
		return nil, err
	}

	candidates, err :=
		s.repository.ListActiveRateCandidates(
			ctx,
			s.db,
			query,
		)
	if err != nil {
		return nil, err
	}

	pricedNights := make(
		[]PricedNight,
		0,
		nights,
	)

	total := Money{}

	for date := stay.StartDate; date.Before(stay.EndDate); date = date.AddDate(0, 0, 1) {
		applicable := applicableRates(
			candidates,
			date,
		)

		if len(applicable) == 0 {
			return nil, ErrIncompleteStayPricing(
				input.RoomTypeID,
				stay,
			)
		}

		if len(applicable) > 1 {
			return nil, ErrAmbiguousRate(
				input.RoomTypeID,
				input.RatePlanID,
				date,
			)
		}

		rate := applicable[0]

		if rate.Currency != ratePlan.Currency {
			return nil, ErrRateCurrencyMismatch(
				rate.Currency,
				ratePlan.Currency,
			)
		}

		supplement, err :=
			rate.OccupancyPricing.Supplement(
				input.Adults,
				input.Children,
			)
		if err != nil {
			return nil, ErrPricingOverflow(err)
		}

		nightTotal, err :=
			rate.NightlyRate.Add(
				supplement,
			)
		if err != nil {
			return nil, ErrPricingOverflow(err)
		}

		total, err = total.Add(nightTotal)
		if err != nil {
			return nil, ErrPricingOverflow(err)
		}

		pricedNights = append(
			pricedNights,
			PricedNight{
				Date: date,

				BaseRate: rate.NightlyRate,

				OccupancySupplement: supplement,

				Total: nightTotal,
			},
		)
	}

	return &StayPrice{
		PropertyID: input.PropertyID,

		RoomTypeID: input.RoomTypeID,
		RatePlanID: input.RatePlanID,

		Currency: ratePlan.Currency,

		CheckIn:  stay.StartDate,
		CheckOut: stay.EndDate,

		Adults:   input.Adults,
		Children: input.Children,

		Nights: pricedNights,

		AccommodationTotal: total,
	}, nil
}

// -------------------------------------------------------------------------
// Internal Resolution
// -------------------------------------------------------------------------

func (s *Service) resolveRateDependencies(
	ctx context.Context,
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	ratePlanID identifiers.ID,
) (
	*properties.Property,
	*rooms.RoomType,
	*RatePlan,
	error,
) {
	property, err := s.ensurePropertyAvailable(
		ctx,
		propertyID,
	)
	if err != nil {
		return nil, nil, nil, err
	}

	roomType, err := s.rooms.GetRoomType(
		ctx,
		propertyID,
		roomTypeID,
	)
	if err != nil {
		return nil, nil, nil,
			ErrRateRoomTypePropertyMismatch()
	}

	if roomType.IsDeleted() {
		return nil, nil, nil,
			rooms.ErrRoomTypeDeleted(
				roomTypeID,
			)
	}

	ratePlan, err :=
		s.repository.GetRatePlanByPropertyAndID(
			ctx,
			s.db,
			propertyID,
			ratePlanID,
		)
	if err != nil {
		return nil, nil, nil, err
	}

	if ratePlan.IsDeleted() {
		return nil, nil, nil,
			ErrRatePlanDeleted(
				ratePlanID,
			)
	}

	return property,
		roomType,
		ratePlan,
		nil
}

func (s *Service) ensurePropertyAvailable(
	ctx context.Context,
	propertyID identifiers.ID,
) (*properties.Property, error) {
	if propertyID.IsZero() {
		return nil, properties.ErrNotFound(
			propertyID,
		)
	}

	property, err := s.properties.GetByID(
		ctx,
		propertyID,
	)
	if err != nil {
		return nil, err
	}

	if property.IsDeleted() {
		return nil, properties.ErrDeleted(
			propertyID,
		)
	}

	return property, nil
}

func (s *Service) ensureMutableRatePlan(
	ctx context.Context,
	propertyID identifiers.ID,
	ratePlanID identifiers.ID,
) (*RatePlan, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	ratePlan, err :=
		s.repository.GetRatePlanByPropertyAndID(
			ctx,
			s.db,
			propertyID,
			ratePlanID,
		)
	if err != nil {
		return nil, err
	}

	if ratePlan.IsDeleted() {
		return nil, ErrRatePlanDeleted(
			ratePlanID,
		)
	}

	return ratePlan, nil
}

func (s *Service) ensureMutableRoomTypeRate(
	ctx context.Context,
	propertyID identifiers.ID,
	rateID identifiers.ID,
) (*RoomTypeRate, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	rate, err :=
		s.repository.GetRoomTypeRateByPropertyAndID(
			ctx,
			s.db,
			propertyID,
			rateID,
		)
	if err != nil {
		return nil, err
	}

	if rate.IsDeleted() {
		return nil, ErrRoomTypeRateDeleted(
			rateID,
		)
	}

	return rate, nil
}

func (s *Service) ensureRatePlanIdentityAvailable(
	ctx context.Context,
	propertyID identifiers.ID,
	name string,
	code string,
	excludeID *identifiers.ID,
) error {
	nameExists, err :=
		s.repository.ExistsRatePlanByName(
			ctx,
			s.db,
			propertyID,
			name,
			excludeID,
		)
	if err != nil {
		return err
	}

	if nameExists {
		return ErrRatePlanNameAlreadyExists(
			propertyID,
			name,
		)
	}

	codeExists, err :=
		s.repository.ExistsRatePlanByCode(
			ctx,
			s.db,
			propertyID,
			code,
			excludeID,
		)
	if err != nil {
		return err
	}

	if codeExists {
		return ErrRatePlanCodeAlreadyExists(
			propertyID,
			code,
		)
	}

	return nil
}

func (s *Service) ensureRatePeriodAvailable(
	ctx context.Context,
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	ratePlanID identifiers.ID,
	period RatePeriod,
	excludeID *identifiers.ID,
) error {
	period = NormalizeRatePeriod(period)

	if err := ValidateOverlapQuery(
		propertyID,
		roomTypeID,
		ratePlanID,
		period,
	); err != nil {
		return err
	}

	overlaps, err :=
		s.repository.HasOverlappingRate(
			ctx,
			s.db,
			propertyID,
			roomTypeID,
			ratePlanID,
			period,
			excludeID,
		)
	if err != nil {
		return err
	}

	if overlaps {
		return ErrRatePeriodOverlap(
			roomTypeID,
			ratePlanID,
			period,
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Validation Helpers
// -------------------------------------------------------------------------

func validateRatePlanPublication(
	ratePlan *RatePlan,
) error {
	if ratePlan == nil {
		return errors.New(
			"rate plan must not be nil",
		)
	}

	if ratePlan.IsDeleted() {
		return ErrRatePlanCannotPublish(
			ratePlan.ID,
			"deleted rate plan cannot be published",
		)
	}

	if ratePlan.IsDeactivated() {
		return ErrRatePlanCannotPublish(
			ratePlan.ID,
			"deactivated rate plan cannot be published",
		)
	}

	if ratePlan.Status != StatusActive {
		return ErrRatePlanCannotPublish(
			ratePlan.ID,
			"rate plan must be active before publication",
		)
	}

	if strings.TrimSpace(ratePlan.Name) == "" {
		return ErrRatePlanCannotPublish(
			ratePlan.ID,
			"rate plan name is required before publication",
		)
	}

	if strings.TrimSpace(ratePlan.Code) == "" {
		return ErrRatePlanCannotPublish(
			ratePlan.ID,
			"rate plan code is required before publication",
		)
	}

	if strings.TrimSpace(ratePlan.Currency) == "" {
		return ErrRatePlanCannotPublish(
			ratePlan.ID,
			"rate plan currency is required before publication",
		)
	}

	return nil
}

func validateRateCurrencies(
	rateCurrency string,
	propertyCurrency string,
	planCurrency string,
) error {
	rateCurrency = NormalizeCurrency(
		rateCurrency,
	)

	propertyCurrency = NormalizeCurrency(
		propertyCurrency,
	)

	planCurrency = NormalizeCurrency(
		planCurrency,
	)

	if rateCurrency != propertyCurrency {
		return ErrPropertyCurrencyMismatch(
			rateCurrency,
			propertyCurrency,
		)
	}

	if rateCurrency != planCurrency {
		return ErrRateCurrencyMismatch(
			rateCurrency,
			planCurrency,
		)
	}

	return nil
}

func validateIncludedOccupancy(
	roomType *rooms.RoomType,
	pricing OccupancyPricing,
) error {
	if roomType == nil {
		return ErrIncludedOccupancyExceedsRoomCapacity(
			"",
		)
	}

	if pricing.IncludedAdults >
		roomType.Occupancy.MaxAdults {
		return ErrIncludedOccupancyExceedsRoomCapacity(
			roomType.ID,
		)
	}

	if pricing.IncludedChildren >
		roomType.Occupancy.MaxChildren {
		return ErrIncludedOccupancyExceedsRoomCapacity(
			roomType.ID,
		)
	}

	if pricing.IncludedAdults+
		pricing.IncludedChildren >
		roomType.Occupancy.MaxOccupancy {
		return ErrIncludedOccupancyExceedsRoomCapacity(
			roomType.ID,
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Price Calculation Helpers
// -------------------------------------------------------------------------

func applicableRates(
	rates []RoomTypeRate,
	date time.Time,
) []RoomTypeRate {
	result := make(
		[]RoomTypeRate,
		0,
		1,
	)

	for _, rate := range rates {
		if rate.AppliesToDate(date) {
			result = append(
				result,
				rate,
			)
		}
	}

	return result
}

// calendarDaysBetween counts hotel calendar nights between normalized dates.
func calendarDaysBetween(
	start time.Time,
	end time.Time,
) int {
	start = NormalizeDate(start)
	end = NormalizeDate(end)

	if start.IsZero() ||
		end.IsZero() ||
		!end.After(start) {
		return 0
	}

	count := 0

	for date := start; date.Before(end); date = date.AddDate(0, 0, 1) {
		count++
	}

	return count
}

func bookingAdvanceDays(
	timezone string,
	bookedAt time.Time,
	checkIn time.Time,
) (int, error) {
	location, err := time.LoadLocation(
		strings.TrimSpace(timezone),
	)
	if err != nil {
		return 0, err
	}

	localBooking := bookedAt.In(location)

	bookingDate := time.Date(
		localBooking.Year(),
		localBooking.Month(),
		localBooking.Day(),
		0,
		0,
		0,
		0,
		time.UTC,
	)

	checkIn = NormalizeDate(checkIn)

	// A booking made after the check-in date is represented as a negative lead
	// time and will fail the rate plan's nonnegative booking window.
	if checkIn.Before(bookingDate) {
		return -calendarDaysBetween(
			checkIn,
			bookingDate,
		), nil
	}

	return calendarDaysBetween(
		bookingDate,
		checkIn,
	), nil
}

// -------------------------------------------------------------------------
// Normalization
// -------------------------------------------------------------------------

func normalizeUpdateRatePlan(
	input UpdateRatePlan,
) UpdateRatePlan {
	input.Name = strings.TrimSpace(
		input.Name,
	)

	input.Code = NormalizeRatePlanCode(
		input.Code,
	)

	input.Description = normalizePricingOptional(
		input.Description,
	)

	input.Currency = NormalizeCurrency(
		input.Currency,
	)

	input.StayRestrictions =
		cloneStayRestrictions(
			input.StayRestrictions,
		)

	input.BookingWindow = cloneBookingWindow(
		input.BookingWindow,
	)

	input.CancellationPolicy =
		normalizePricingOptional(
			input.CancellationPolicy,
		)

	return input
}

func applyRatePlanUpdate(
	ratePlan *RatePlan,
	input UpdateRatePlan,
) {
	ratePlan.Name = input.Name
	ratePlan.Code = input.Code

	ratePlan.Description =
		cloneStringPointer(
			input.Description,
		)

	ratePlan.Currency = input.Currency

	ratePlan.StayRestrictions =
		cloneStayRestrictions(
			input.StayRestrictions,
		)

	ratePlan.BookingWindow =
		cloneBookingWindow(
			input.BookingWindow,
		)

	ratePlan.BreakfastIncluded =
		input.BreakfastIncluded

	ratePlan.Refundable = input.Refundable

	ratePlan.CancellationPolicy =
		cloneStringPointer(
			input.CancellationPolicy,
		)

	ratePlan.SortOrder = input.SortOrder
}

func normalizePricingOptional(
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
// Service Infrastructure
// -------------------------------------------------------------------------

func (s *Service) ensureReady() error {
	if s == nil {
		return errors.New(
			"pricing service is not initialized",
		)
	}

	if s.repository == nil {
		return errors.New(
			"pricing repository is not initialized",
		)
	}

	if s.db == nil {
		return errors.New(
			"pricing database is not initialized",
		)
	}

	if s.properties == nil {
		return errors.New(
			"properties service is not initialized",
		)
	}

	if s.rooms == nil {
		return errors.New(
			"rooms service is not initialized",
		)
	}

	if s.clock == nil {
		return errors.New(
			"pricing clock is not initialized",
		)
	}

	if s.generateID == nil {
		return errors.New(
			"pricing identifier generator is not initialized",
		)
	}

	return nil
}

func (s *Service) now() time.Time {
	return s.clock().UTC()
}
