package availability

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
	"github.com/samorca/gcirh/internal/pricing"
	"github.com/samorca/gcirh/internal/properties"
	"github.com/samorca/gcirh/internal/rooms"
)

// Clock returns the current time.
type Clock func() time.Time

// IDGenerator creates internal identifiers.
type IDGenerator func() (identifiers.ID, error)

// ServiceConfig contains availability service dependencies.
type ServiceConfig struct {
	Repository Repository
	Database   database.Querier

	Properties *properties.Service
	Rooms      *rooms.Service
	Pricing    *pricing.Service

	// Consumption supplies inventory already committed by reservations.
	//
	// It may be nil until the reservations domain is implemented. In that case
	// committed inventory is treated as zero.
	Consumption ConsumptionSource

	Clock       Clock
	IDGenerator IDGenerator
}

// Service manages availability configuration and calculates room-type
// availability.
type Service struct {
	repository Repository
	db         database.Querier

	properties *properties.Service
	rooms      *rooms.Service
	pricing    *pricing.Service

	consumption ConsumptionSource

	clock      Clock
	generateID IDGenerator
}

// NewService creates the availability service.
func NewService(
	cfg ServiceConfig,
) (*Service, error) {
	if cfg.Repository == nil {
		return nil, errors.New(
			"availability repository must not be nil",
		)
	}

	if cfg.Database == nil {
		return nil, errors.New(
			"availability database must not be nil",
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

	consumption := cfg.Consumption
	if consumption == nil {
		consumption = zeroConsumptionSource{}
	}

	return &Service{
		repository: cfg.Repository,
		db:         cfg.Database,

		properties: cfg.Properties,
		rooms:      cfg.Rooms,
		pricing:    cfg.Pricing,

		consumption: consumption,

		clock:      clock,
		generateID: generateID,
	}, nil
}

// -------------------------------------------------------------------------
// Inventory Overrides
// -------------------------------------------------------------------------

// CreateInventoryOverrideInput contains externally supplied override values.
type CreateInventoryOverrideInput struct {
	RoomTypeID identifiers.ID

	Date time.Time

	SellableInventory int

	Reason *string
}

// CreateInventoryOverride creates a property-scoped inventory override.
func (s *Service) CreateInventoryOverride(
	ctx context.Context,
	propertyID identifiers.ID,
	input CreateInventoryOverrideInput,
) (*InventoryOverride, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if _, err := s.ensureRoomType(
		ctx,
		propertyID,
		input.RoomTypeID,
		false,
	); err != nil {
		return nil, err
	}

	id, err := s.generateID()
	if err != nil {
		return nil, ErrInventoryOverridePersistence(
			operationOverrideCreate,
			err,
		)
	}

	newOverride := NewInventoryOverride{
		ID: id,

		PropertyID: propertyID,
		RoomTypeID: input.RoomTypeID,

		Date: NormalizeDate(
			input.Date,
		),

		SellableInventory: input.SellableInventory,

		Reason: NormalizeReason(
			input.Reason,
		),
	}

	if err := ValidateNewInventoryOverride(
		newOverride,
	); err != nil {
		return nil, err
	}

	if err := s.validateInventoryLevel(
		ctx,
		propertyID,
		newOverride.RoomTypeID,
		newOverride.Date,
		newOverride.SellableInventory,
	); err != nil {
		return nil, err
	}

	exists, err :=
		s.repository.ExistsInventoryOverride(
			ctx,
			s.db,
			propertyID,
			newOverride.RoomTypeID,
			newOverride.Date,
			nil,
		)
	if err != nil {
		return nil, err
	}

	if exists {
		return nil,
			ErrInventoryOverrideAlreadyExists(
				propertyID,
				newOverride.RoomTypeID,
				newOverride.Date,
			)
	}

	now := s.now()

	override := &InventoryOverride{
		ID: newOverride.ID,

		PropertyID: newOverride.PropertyID,
		RoomTypeID: newOverride.RoomTypeID,

		Date: newOverride.Date,

		SellableInventory: newOverride.SellableInventory,

		Reason: cloneAvailabilityString(
			newOverride.Reason,
		),

		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.repository.CreateInventoryOverride(
		ctx,
		s.db,
		override,
	); err != nil {
		return nil, err
	}

	return override, nil
}

// GetInventoryOverride retrieves a property-scoped override.
func (s *Service) GetInventoryOverride(
	ctx context.Context,
	propertyID identifiers.ID,
	overrideID identifiers.ID,
) (*InventoryOverride, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	return s.repository.GetInventoryOverrideByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		overrideID,
	)
}

// ListInventoryOverrides returns overrides and pagination metadata.
func (s *Service) ListInventoryOverrides(
	ctx context.Context,
	filter InventoryOverrideListFilter,
	page pagination.Params,
) ([]InventoryOverride, pagination.Meta, error) {
	if err := s.ensureReady(); err != nil {
		return nil, pagination.Meta{}, err
	}

	filter.Period = cloneDatePeriod(
		filter.Period,
	)

	if err := ValidateInventoryOverrideListFilter(
		filter,
	); err != nil {
		return nil, pagination.Meta{}, err
	}

	overrides, total, err :=
		s.repository.ListInventoryOverrides(
			ctx,
			s.db,
			filter,
			page,
		)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	return overrides, pagination.NewMeta(
		page,
		total,
	), nil
}

// UpdateInventoryOverride updates mutable override values.
func (s *Service) UpdateInventoryOverride(
	ctx context.Context,
	propertyID identifiers.ID,
	overrideID identifiers.ID,
	input UpdateInventoryOverride,
) (*InventoryOverride, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	override, err :=
		s.repository.GetInventoryOverrideByPropertyAndID(
			ctx,
			s.db,
			propertyID,
			overrideID,
		)
	if err != nil {
		return nil, err
	}

	if override.IsDeleted() {
		return nil, ErrInventoryOverrideDeleted(
			overrideID,
		)
	}

	input.Reason = NormalizeReason(
		input.Reason,
	)

	if err := ValidateUpdateInventoryOverride(
		input,
	); err != nil {
		return nil, err
	}

	if err := s.validateInventoryLevel(
		ctx,
		propertyID,
		override.RoomTypeID,
		override.Date,
		input.SellableInventory,
	); err != nil {
		return nil, err
	}

	if err := s.repository.UpdateInventoryOverride(
		ctx,
		s.db,
		propertyID,
		overrideID,
		input,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetInventoryOverrideByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		overrideID,
	)
}

// DeleteInventoryOverride soft-deletes an override.
func (s *Service) DeleteInventoryOverride(
	ctx context.Context,
	propertyID identifiers.ID,
	overrideID identifiers.ID,
) error {
	if err := s.ensureReady(); err != nil {
		return err
	}

	override, err :=
		s.repository.GetInventoryOverrideByPropertyAndID(
			ctx,
			s.db,
			propertyID,
			overrideID,
		)
	if err != nil {
		return err
	}

	if override.IsDeleted() {
		return ErrInventoryOverrideDeleted(
			overrideID,
		)
	}

	return s.repository.SoftDeleteInventoryOverride(
		ctx,
		s.db,
		propertyID,
		overrideID,
		s.now(),
	)
}

// -------------------------------------------------------------------------
// Restrictions
// -------------------------------------------------------------------------

// CreateRestrictionInput contains externally supplied restriction values.
type CreateRestrictionInput struct {
	RoomTypeID identifiers.ID

	Date time.Time

	Type RestrictionType

	Reason *string
}

// CreateRestriction creates a room-type sales restriction.
func (s *Service) CreateRestriction(
	ctx context.Context,
	propertyID identifiers.ID,
	input CreateRestrictionInput,
) (*Restriction, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if _, err := s.ensureRoomType(
		ctx,
		propertyID,
		input.RoomTypeID,
		false,
	); err != nil {
		return nil, err
	}

	id, err := s.generateID()
	if err != nil {
		return nil, ErrRestrictionPersistence(
			operationRestrictionCreate,
			err,
		)
	}

	newRestriction := NewRestriction{
		ID: id,

		PropertyID: propertyID,
		RoomTypeID: input.RoomTypeID,

		Date: NormalizeDate(
			input.Date,
		),

		Type: input.Type,

		Reason: NormalizeReason(
			input.Reason,
		),
	}

	if err := ValidateNewRestriction(
		newRestriction,
	); err != nil {
		return nil, err
	}

	exists, err := s.repository.ExistsRestriction(
		ctx,
		s.db,
		propertyID,
		newRestriction.RoomTypeID,
		newRestriction.Date,
		newRestriction.Type,
		nil,
	)
	if err != nil {
		return nil, err
	}

	if exists {
		return nil, ErrRestrictionAlreadyExists(
			propertyID,
			newRestriction.RoomTypeID,
			newRestriction.Date,
			newRestriction.Type,
		)
	}

	now := s.now()

	restriction := &Restriction{
		ID: newRestriction.ID,

		PropertyID: newRestriction.PropertyID,
		RoomTypeID: newRestriction.RoomTypeID,

		Date: newRestriction.Date,

		Type: newRestriction.Type,

		Reason: cloneAvailabilityString(
			newRestriction.Reason,
		),

		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.repository.CreateRestriction(
		ctx,
		s.db,
		restriction,
	); err != nil {
		return nil, err
	}

	return restriction, nil
}

// GetRestriction retrieves a property-scoped restriction.
func (s *Service) GetRestriction(
	ctx context.Context,
	propertyID identifiers.ID,
	restrictionID identifiers.ID,
) (*Restriction, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	return s.repository.GetRestrictionByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		restrictionID,
	)
}

// ListRestrictions returns restrictions and pagination metadata.
func (s *Service) ListRestrictions(
	ctx context.Context,
	filter RestrictionListFilter,
	page pagination.Params,
) ([]Restriction, pagination.Meta, error) {
	if err := s.ensureReady(); err != nil {
		return nil, pagination.Meta{}, err
	}

	filter.Type = cloneRestrictionTypePointer(
		filter.Type,
	)

	filter.Period = cloneDatePeriod(
		filter.Period,
	)

	if err := ValidateRestrictionListFilter(
		filter,
	); err != nil {
		return nil, pagination.Meta{}, err
	}

	restrictions, total, err :=
		s.repository.ListRestrictions(
			ctx,
			s.db,
			filter,
			page,
		)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	return restrictions, pagination.NewMeta(
		page,
		total,
	), nil
}

// UpdateRestriction updates restriction metadata.
func (s *Service) UpdateRestriction(
	ctx context.Context,
	propertyID identifiers.ID,
	restrictionID identifiers.ID,
	input UpdateRestriction,
) (*Restriction, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	restriction, err :=
		s.repository.GetRestrictionByPropertyAndID(
			ctx,
			s.db,
			propertyID,
			restrictionID,
		)
	if err != nil {
		return nil, err
	}

	if restriction.IsDeleted() {
		return nil, ErrRestrictionDeleted(
			restrictionID,
		)
	}

	input.Reason = NormalizeReason(
		input.Reason,
	)

	if err := ValidateUpdateRestriction(
		input,
	); err != nil {
		return nil, err
	}

	if err := s.repository.UpdateRestriction(
		ctx,
		s.db,
		propertyID,
		restrictionID,
		input,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetRestrictionByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		restrictionID,
	)
}

// DeleteRestriction soft-deletes a restriction.
func (s *Service) DeleteRestriction(
	ctx context.Context,
	propertyID identifiers.ID,
	restrictionID identifiers.ID,
) error {
	if err := s.ensureReady(); err != nil {
		return err
	}

	restriction, err :=
		s.repository.GetRestrictionByPropertyAndID(
			ctx,
			s.db,
			propertyID,
			restrictionID,
		)
	if err != nil {
		return err
	}

	if restriction.IsDeleted() {
		return ErrRestrictionDeleted(
			restrictionID,
		)
	}

	return s.repository.SoftDeleteRestriction(
		ctx,
		s.db,
		propertyID,
		restrictionID,
		s.now(),
	)
}

// -------------------------------------------------------------------------
// Availability Calculation
// -------------------------------------------------------------------------

// Check calculates room-type availability over a requested stay.
//
// A valid but unavailable stay returns Result{Available:false}, not an error.
func (s *Service) Check(
	ctx context.Context,
	query Query,
) (*Result, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	query.Stay = NormalizeDatePeriod(
		query.Stay,
	)

	if err := ValidateQuery(query); err != nil {
		return nil, err
	}

	roomType, err := s.ensureRoomType(
		ctx,
		query.PropertyID,
		query.RoomTypeID,
		true,
	)
	if err != nil {
		return nil, err
	}

	if !roomType.AllowsOccupancy(
		query.Adults,
		query.Children,
	) {
		return nil, ErrGuestOccupancyExceedsCapacity(
			query.RoomTypeID,
		)
	}

	baseline, err :=
		s.repository.CountBaselineInventory(
			ctx,
			s.db,
			query.PropertyID,
			query.RoomTypeID,
		)
	if err != nil {
		return nil, err
	}

	if baseline < 0 {
		return nil, ErrInvalidBaselineInventory(
			query.RoomTypeID,
			baseline,
		)
	}

	overrides, err :=
		s.repository.ListInventoryOverridesForPeriod(
			ctx,
			s.db,
			query.PropertyID,
			query.RoomTypeID,
			query.Stay,
		)
	if err != nil {
		return nil, err
	}

	// Checkout-date restrictions must be included because the occupied nights
	// themselves cover only [check-in, check-out).
	restrictionPeriod := DatePeriod{
		StartDate: query.Stay.StartDate,

		EndDate: query.Stay.EndDate.AddDate(
			0,
			0,
			1,
		),
	}

	restrictions, err :=
		s.repository.ListRestrictionsForPeriod(
			ctx,
			s.db,
			query.PropertyID,
			query.RoomTypeID,
			restrictionPeriod,
		)
	if err != nil {
		return nil, err
	}

	consumption, err :=
		s.consumption.ConsumedUnits(
			query.PropertyID,
			query.RoomTypeID,
			query.Stay,
		)
	if err != nil {
		return nil, ErrConsumptionFailure(err)
	}

	if err := ValidateConsumption(
		query.PropertyID,
		query.RoomTypeID,
		query.Stay,
		consumption,
	); err != nil {
		return nil, ErrConsumptionFailure(err)
	}

	overrideByDate := indexOverrides(
		overrides,
	)

	restrictionsByDate := indexRestrictions(
		restrictions,
	)

	consumptionByDate, err := indexConsumption(
		query.RoomTypeID,
		consumption,
	)
	if err != nil {
		return nil, err
	}

	nights := make(
		[]Night,
		0,
		query.Stay.Nights(),
	)

	for _, date := range query.Stay.Dates() {
		key := availabilityDateKey(date)

		snapshot := InventorySnapshot{
			Date: date,

			BaselineInventory: baseline,

			Override: overrideByDate[key],

			ConsumedInventory: consumptionByDate[key],

			Restrictions: restrictionsByDate[key],
		}

		nights = append(
			nights,
			snapshot.Resolve(),
		)
	}

	departureRestrictions := restrictionsByDate[availabilityDateKey(query.Stay.EndDate)]

	result := Evaluate(
		query,
		nights,
		departureRestrictions,
	)

	return &result, nil
}

// RequireAvailable checks availability and returns a precondition error when
// the stay cannot currently be sold.
//
// The reservation domain can use this operation as a business prerequisite.
// Atomic inventory commitment still requires reservation-level transaction and
// concurrency control.
func (s *Service) RequireAvailable(
	ctx context.Context,
	query Query,
) (*Result, error) {
	result, err := s.Check(
		ctx,
		query,
	)
	if err != nil {
		return nil, err
	}

	if result.Available {
		return result, nil
	}

	for _, night := range result.Nights {
		if night.Closed {
			return nil, ErrClosedForSale(
				query.RoomTypeID,
				night.Date,
			)
		}

		if NormalizeDate(
			night.Date,
		).Equal(
			NormalizeDate(
				query.Stay.StartDate,
			),
		) &&
			night.ClosedToArrival {
			return nil, ErrClosedToArrival(
				query.RoomTypeID,
				night.Date,
			)
		}
	}

	departurePeriod := DatePeriod{
		StartDate: query.Stay.EndDate,

		EndDate: query.Stay.EndDate.AddDate(
			0,
			0,
			1,
		),
	}

	restrictions, err :=
		s.repository.ListRestrictionsForPeriod(
			ctx,
			s.db,
			query.PropertyID,
			query.RoomTypeID,
			departurePeriod,
		)
	if err != nil {
		return nil, err
	}

	for _, restriction := range restrictions {
		if restriction.Type ==
			RestrictionClosedToDeparture {
			return nil, ErrClosedToDeparture(
				query.RoomTypeID,
				query.Stay.EndDate,
			)
		}
	}

	return nil, ErrInsufficientAvailability(
		query.RoomTypeID,
		query.Stay,
	)
}

// -------------------------------------------------------------------------
// Inventory Validation
// -------------------------------------------------------------------------

func (s *Service) validateInventoryLevel(
	ctx context.Context,
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	date time.Time,
	requested int,
) error {
	if requested < 0 {
		return ErrInvalidSellableInventory(
			requested,
		)
	}

	baseline, err :=
		s.repository.CountBaselineInventory(
			ctx,
			s.db,
			propertyID,
			roomTypeID,
		)
	if err != nil {
		return err
	}

	if baseline < 0 {
		return ErrInvalidBaselineInventory(
			roomTypeID,
			baseline,
		)
	}

	if requested > baseline {
		return ErrInventoryExceedsPhysicalCapacity(
			roomTypeID,
			requested,
			baseline,
		)
	}

	date = NormalizeDate(date)

	period := DatePeriod{
		StartDate: date,
		EndDate: date.AddDate(
			0,
			0,
			1,
		),
	}

	consumption, err :=
		s.consumption.ConsumedUnits(
			propertyID,
			roomTypeID,
			period,
		)
	if err != nil {
		return ErrConsumptionFailure(err)
	}

	if err := ValidateConsumption(
		propertyID,
		roomTypeID,
		period,
		consumption,
	); err != nil {
		return ErrConsumptionFailure(err)
	}

	consumed := 0

	for _, value := range consumption {
		if NormalizeDate(
			value.Date,
		).Equal(date) {
			consumed = value.Units
			break
		}
	}

	if requested < consumed {
		return ErrInventoryBelowConsumedCapacity(
			roomTypeID,
			date,
			requested,
			consumed,
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Domain Dependency Helpers
// -------------------------------------------------------------------------

func (s *Service) ensureRoomType(
	ctx context.Context,
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	requireSaleReady bool,
) (*rooms.RoomType, error) {
	if _, err := s.ensurePropertyAvailable(
		ctx,
		propertyID,
	); err != nil {
		return nil, err
	}

	roomType, err := s.rooms.GetRoomType(
		ctx,
		propertyID,
		roomTypeID,
	)
	if err != nil {
		return nil, ErrRoomTypePropertyMismatch()
	}

	if roomType.IsDeleted() {
		return nil, rooms.ErrRoomTypeDeleted(
			roomTypeID,
		)
	}

	if requireSaleReady &&
		!roomType.IsPublic() {
		return nil, ErrRoomTypeUnavailableForSale(
			roomTypeID,
		)
	}

	return roomType, nil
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

// -------------------------------------------------------------------------
// Indexing Helpers
// -------------------------------------------------------------------------

func indexOverrides(
	values []InventoryOverride,
) map[string]*InventoryOverride {
	result := make(
		map[string]*InventoryOverride,
		len(values),
	)

	for index := range values {
		if values[index].IsDeleted() {
			continue
		}

		copyValue := values[index]

		copyValue.Date = NormalizeDate(
			copyValue.Date,
		)

		copyValue.Reason =
			cloneAvailabilityString(
				copyValue.Reason,
			)

		result[availabilityDateKey(
			copyValue.Date,
		)] = &copyValue
	}

	return result
}

func indexRestrictions(
	values []Restriction,
) map[string][]Restriction {
	result := make(
		map[string][]Restriction,
	)

	for _, value := range values {
		if value.IsDeleted() {
			continue
		}

		value.Date = NormalizeDate(
			value.Date,
		)

		value.Reason =
			cloneAvailabilityString(
				value.Reason,
			)

		key := availabilityDateKey(
			value.Date,
		)

		result[key] = append(
			result[key],
			value,
		)
	}

	return result
}

func indexConsumption(
	roomTypeID identifiers.ID,
	values []Consumption,
) (map[string]int, error) {
	result := make(
		map[string]int,
		len(values),
	)

	for _, value := range values {
		if value.Units < 0 {
			return nil, ErrInvalidConsumption(
				roomTypeID,
				value.Date,
				value.Units,
			)
		}

		key := availabilityDateKey(
			value.Date,
		)

		if _, exists := result[key]; exists {
			return nil, ErrConsumptionFailure(
				errors.New(
					"duplicate consumption date",
				),
			)
		}

		result[key] = value.Units
	}

	return result, nil
}

func availabilityDateKey(
	value time.Time,
) string {
	return NormalizeDate(
		value,
	).Format(
		"2006-01-02",
	)
}

// -------------------------------------------------------------------------
// Default Consumption Source
// -------------------------------------------------------------------------

// zeroConsumptionSource is used until reservations provide authoritative
// consumption.
//
// It makes availability configuration usable before reservation persistence is
// implemented without simulating booked inventory.
type zeroConsumptionSource struct{}

func (zeroConsumptionSource) ConsumedUnits(
	_ identifiers.ID,
	_ identifiers.ID,
	_ DatePeriod,
) ([]Consumption, error) {
	return []Consumption{}, nil
}

// -------------------------------------------------------------------------
// Utility Helpers
// -------------------------------------------------------------------------

func cloneAvailabilityString(
	value *string,
) *string {
	if value == nil {
		return nil
	}

	cloned := strings.TrimSpace(
		*value,
	)

	if cloned == "" {
		return nil
	}

	return &cloned
}

// -------------------------------------------------------------------------
// Service Infrastructure
// -------------------------------------------------------------------------

func (s *Service) ensureReady() error {
	if s == nil {
		return errors.New(
			"availability service is not initialized",
		)
	}

	if s.repository == nil {
		return errors.New(
			"availability repository is not initialized",
		)
	}

	if s.db == nil {
		return errors.New(
			"availability database is not initialized",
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

	if s.consumption == nil {
		return errors.New(
			"availability consumption source is not initialized",
		)
	}

	if s.clock == nil {
		return errors.New(
			"availability clock is not initialized",
		)
	}

	if s.generateID == nil {
		return errors.New(
			"availability identifier generator is not initialized",
		)
	}

	return nil
}

func (s *Service) now() time.Time {
	return s.clock().UTC()
}
