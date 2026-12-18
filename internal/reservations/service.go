package reservations

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/availability"
	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
	"github.com/samorca/gcirh/internal/pricing"
)

const defaultHoldDuration = 30 * time.Minute

// Clock returns the current time.
type Clock func() time.Time

// IDGenerator creates internal reservation identifiers.
type IDGenerator func() (identifiers.ID, error)

// ConfirmationCodeGenerator creates human-facing reservation references.
type ConfirmationCodeGenerator func() (string, error)

// TransactionManager executes a callback inside one database transaction.
//
// The implementation must:
//
//   - begin a transaction
//   - invoke fn with the transaction-backed database.Querier
//   - roll back when fn returns an error
//   - commit when fn returns nil
type TransactionManager interface {
	WithinTransaction(
		ctx context.Context,
		fn func(database.Querier) error,
	) error
}

// ServiceConfig contains dependencies required by the reservations service.
type ServiceConfig struct {
	Repository Repository
	Database   database.Querier

	Transactions TransactionManager

	Availability *availability.Service
	Pricing      *pricing.Service
	HoldDuration time.Duration

	Clock Clock

	IDGenerator IDGenerator

	ConfirmationCodeGenerator ConfirmationCodeGenerator
}

// Service implements reservation creation, updates, lifecycle transitions,
// inventory commitment, and pricing snapshots.
type Service struct {
	repository Repository
	db         database.Querier

	transactions TransactionManager

	availability *availability.Service
	pricing      *pricing.Service
	holdDuration time.Duration

	clock Clock

	generateID IDGenerator

	generateConfirmationCode ConfirmationCodeGenerator
}

// NewService creates the reservations service.
func NewService(
	cfg ServiceConfig,
) (*Service, error) {
	if cfg.Repository == nil {
		return nil, errors.New(
			"reservations repository must not be nil",
		)
	}

	if cfg.Database == nil {
		return nil, errors.New(
			"reservations database must not be nil",
		)
	}

	if cfg.Transactions == nil {
		return nil, errors.New(
			"reservation transaction manager must not be nil",
		)
	}

	if cfg.Availability == nil {
		return nil, errors.New(
			"availability service must not be nil",
		)
	}

	if cfg.Pricing == nil {
		return nil, errors.New(
			"pricing service must not be nil",
		)
	}

	clock := cfg.Clock
	if clock == nil {
		clock = time.Now
	}
	holdDuration := cfg.HoldDuration
	if holdDuration == 0 {
		holdDuration = defaultHoldDuration
	}
	if holdDuration < 5*time.Minute || holdDuration > 24*time.Hour {
		return nil, errors.New("reservation hold duration must be between 5m and 24h")
	}

	generateID := cfg.IDGenerator
	if generateID == nil {
		generateID = identifiers.New
	}

	generateConfirmationCode :=
		cfg.ConfirmationCodeGenerator

	if generateConfirmationCode == nil {
		generateConfirmationCode =
			func() (string, error) {
				id, err := generateID()
				if err != nil {
					return "", err
				}

				code := strings.ToUpper(
					id.String(),
				)

				if len(code) > maxConfirmationCodeLength {
					code = code[len(code)-
						maxConfirmationCodeLength:]
				}

				return code, nil
			}
	}

	return &Service{
		repository: cfg.Repository,
		db:         cfg.Database,

		transactions: cfg.Transactions,

		availability: cfg.Availability,
		pricing:      cfg.Pricing,
		holdDuration: holdDuration,

		clock: clock,

		generateID: generateID,

		generateConfirmationCode: generateConfirmationCode,
	}, nil
}

// -------------------------------------------------------------------------
// Reservation Creation
// -------------------------------------------------------------------------

// CreateReservationInput contains externally supplied booking information.
//
// Pricing values are not accepted from callers. The service obtains an
// authoritative pricing snapshot from the pricing domain.
type CreateReservationInput struct {
	RoomTypeID identifiers.ID
	RatePlanID identifiers.ID

	Stay Stay

	Occupancy Occupancy

	Units int

	Guest Guest

	SpecialRequests *string

	Source Source

	ExternalReference *string
}

// Create creates a pending reservation and commits its inventory and pricing
// snapshots atomically.
//
// Initial policy supports one room unit per reservation. The schema remains
// capable of representing multiple units, but multi-unit guest allocation
// needs a dedicated model before it can be safely enabled.
func (s *Service) Create(
	ctx context.Context,
	propertyID identifiers.ID,
	input CreateReservationInput,
) (*Aggregate, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	input = normalizeCreateReservationInput(
		input,
	)

	if input.Units != 1 {
		return nil, ErrInvalidReservationUnits(
			input.Units,
		)
	}

	id, err := s.generateID()
	if err != nil {
		return nil, ErrReservationPersistence(
			operationReservationCreate,
			err,
		)
	}

	confirmationCode, err :=
		s.generateUniqueConfirmationCode(
			ctx,
			propertyID,
		)
	if err != nil {
		return nil, err
	}

	now := s.now()

	var created *Aggregate

	err = s.transactions.WithinTransaction(
		ctx,
		func(tx database.Querier) error {
			if err := s.repository.LockInventory(
				ctx,
				tx,
				propertyID,
				input.RoomTypeID,
			); err != nil {
				return err
			}

			if err := s.ensureExternalReferenceAvailable(
				ctx,
				tx,
				propertyID,
				input.Source,
				input.ExternalReference,
				nil,
			); err != nil {
				return err
			}

			availabilityResult, err :=
				s.availability.Check(
					ctx,
					availability.Query{
						PropertyID: propertyID,

						RoomTypeID: input.RoomTypeID,

						Stay: toAvailabilityPeriod(
							input.Stay,
						),

						Adults: input.Occupancy.Adults,

						Children: input.Occupancy.Children,
					},
				)
			if err != nil {
				return ErrAvailabilityFailure(err)
			}

			if !availabilityResult.Available ||
				availabilityResult.
					MinimumRemainingInventory <
					input.Units {
				return ErrAvailabilityUnavailable(
					input.RoomTypeID,
					input.Stay,
					input.Units,
				)
			}

			price, err := s.pricing.PriceStay(
				ctx,
				pricing.StayPriceInput{
					PropertyID: propertyID,

					RoomTypeID: input.RoomTypeID,

					RatePlanID: input.RatePlanID,

					CheckIn: input.Stay.CheckIn,

					CheckOut: input.Stay.CheckOut,

					Adults: input.Occupancy.Adults,

					Children: input.Occupancy.Children,

					BookedAt: now,
				},
			)
			if err != nil {
				return ErrPricingFailure(err)
			}

			if err := validatePricingResult(
				propertyID,
				input,
				price,
			); err != nil {
				return err
			}

			holdExpiresAt := now.Add(s.holdDuration)
			reservation := Reservation{
				ID: id,

				PropertyID: propertyID,

				RoomTypeID: input.RoomTypeID,

				RatePlanID: input.RatePlanID,

				ConfirmationCode: confirmationCode,

				Status: StatusPending,

				Stay: input.Stay,

				Occupancy: input.Occupancy,

				Units: input.Units,

				Guest: cloneGuest(
					input.Guest,
				),

				SpecialRequests: cloneStringPointer(
					input.SpecialRequests,
				),

				Currency: NormalizeCurrency(
					price.Currency,
				),

				AccommodationTotal: price.AccommodationTotal,

				Source: input.Source,

				ExternalReference: cloneStringPointer(
					input.ExternalReference,
				),

				CreatedAt:     now,
				UpdatedAt:     now,
				HoldExpiresAt: &holdExpiresAt,
			}

			nights := BuildNights(
				reservation.ID,
				reservation.PropertyID,
				reservation.RoomTypeID,
				reservation.Stay,
				reservation.Units,
				now,
			)

			priceNights := BuildPriceNights(
				reservation.ID,
				reservation.PropertyID,
				*price,
				now,
			)

			aggregate := Aggregate{
				Reservation: reservation,

				Nights: nights,

				PriceNights: priceNights,
			}

			if err := ValidateAggregate(
				aggregate,
			); err != nil {
				return err
			}

			if err := s.repository.CreateReservation(
				ctx,
				tx,
				&reservation,
			); err != nil {
				return err
			}

			if err := s.repository.CreateReservationNights(
				ctx,
				tx,
				nights,
			); err != nil {
				return err
			}

			if err := s.repository.CreatePriceNights(
				ctx,
				tx,
				priceNights,
			); err != nil {
				return err
			}

			created = &aggregate

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return created, nil
}

// CreatePublic creates a guest reservation only against a currently published
// rate plan. Staff-created reservations continue to use Create directly.
func (s *Service) CreatePublic(
	ctx context.Context,
	propertyID identifiers.ID,
	input CreateReservationInput,
) (*Aggregate, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	ratePlan, err := s.pricing.GetRatePlan(
		ctx,
		propertyID,
		input.RatePlanID,
	)
	if err != nil {
		return nil, err
	}
	if !ratePlan.IsPublic() {
		return nil, pricing.ErrRatePlanNotFound(input.RatePlanID)
	}

	return s.Create(ctx, propertyID, input)
}

// -------------------------------------------------------------------------
// Retrieval
// -------------------------------------------------------------------------

// Get retrieves one property-scoped reservation.
func (s *Service) Get(
	ctx context.Context,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
) (*Reservation, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	return s.repository.GetReservationByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		reservationID,
	)
}

// GetAggregate retrieves the reservation and its inventory/pricing snapshots.
func (s *Service) GetAggregate(
	ctx context.Context,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
) (*Aggregate, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	return s.repository.GetAggregate(
		ctx,
		s.db,
		propertyID,
		reservationID,
	)
}

// GetPublicByConfirmationCode retrieves a guest-facing reservation.
func (s *Service) GetPublicByConfirmationCode(
	ctx context.Context,
	propertyID identifiers.ID,
	confirmationCode string,
) (*PublicReservation, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	reservation, err :=
		s.repository.GetReservationByConfirmationCode(
			ctx,
			s.db,
			propertyID,
			NormalizeConfirmationCode(
				confirmationCode,
			),
		)
	if err != nil {
		return nil, err
	}

	if reservation.IsDeleted() {
		return nil, ErrReservationNotFound(
			reservation.ID,
		)
	}

	view := reservation.Public()

	return &view, nil
}

// List returns reservations and pagination metadata.
func (s *Service) List(
	ctx context.Context,
	filter ListFilter,
	page pagination.Params,
) ([]Reservation, pagination.Meta, error) {
	if err := s.ensureReady(); err != nil {
		return nil, pagination.Meta{}, err
	}

	filter = normalizeListFilter(filter)

	if err := ValidateListFilter(filter); err != nil {
		return nil, pagination.Meta{}, err
	}

	reservations, total, err :=
		s.repository.ListReservations(
			ctx,
			s.db,
			filter,
			page,
		)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	return reservations, pagination.NewMeta(
		page,
		total,
	), nil
}

// -------------------------------------------------------------------------
// General Update
// -------------------------------------------------------------------------

// Update modifies guest/contact metadata without changing stay, pricing,
// inventory, or lifecycle state.
func (s *Service) Update(
	ctx context.Context,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
	input UpdateReservation,
) (*Reservation, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	reservation, err :=
		s.repository.GetReservationByPropertyAndID(
			ctx,
			s.db,
			propertyID,
			reservationID,
		)
	if err != nil {
		return nil, err
	}

	if reservation.IsDeleted() {
		return nil, ErrReservationDeleted(
			reservationID,
		)
	}

	if reservation.IsCancelled() {
		return nil, ErrInvalidReservationTransition(
			reservation.Status,
			reservation.Status,
		)
	}

	if input.Guest.TravelFromCountry == nil {
		input.Guest.TravelFromCountry = cloneStringPointer(
			reservation.Guest.TravelFromCountry,
		)
	}

	if input.Guest.TravelToCountry == nil {
		input.Guest.TravelToCountry = cloneStringPointer(
			reservation.Guest.TravelToCountry,
		)
	}

	input = normalizeUpdateReservation(
		input,
	)

	if err := ValidateUpdateReservation(
		input,
	); err != nil {
		return nil, err
	}

	if err := s.ensureExternalReferenceAvailable(
		ctx,
		s.db,
		propertyID,
		reservation.Source,
		input.ExternalReference,
		&reservationID,
	); err != nil {
		return nil, err
	}

	if err := s.repository.UpdateReservation(
		ctx,
		s.db,
		propertyID,
		reservationID,
		input,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetReservationByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		reservationID,
	)
}

// -------------------------------------------------------------------------
// Confirmation
// -------------------------------------------------------------------------

// Confirm transitions a pending reservation to confirmed.
//
// Pending reservations already hold inventory, so confirmation does not create
// another set of reservation-night rows.
func (s *Service) Confirm(
	ctx context.Context,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
) (*Reservation, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	var confirmed *Reservation

	err := s.transactions.WithinTransaction(
		ctx,
		func(tx database.Querier) error {
			reservation, err :=
				s.repository.GetReservationForUpdate(
					ctx,
					tx,
					propertyID,
					reservationID,
				)
			if err != nil {
				return err
			}

			if reservation.IsDeleted() {
				return ErrReservationDeleted(
					reservationID,
				)
			}

			if reservation.Status ==
				StatusConfirmed {
				return ErrReservationAlreadyConfirmed(
					reservationID,
				)
			}

			if reservation.Status !=
				StatusPending {
				return ErrInvalidReservationTransition(
					reservation.Status,
					StatusConfirmed,
				)
			}

			nights, err :=
				s.repository.ListReservationNights(
					ctx,
					tx,
					propertyID,
					reservationID,
				)
			if err != nil {
				return err
			}

			if err := ValidateReservationNights(
				*reservation,
				nights,
			); err != nil {
				return ErrInventoryNightMismatch(
					reservationID,
				)
			}

			if err := s.repository.ConfirmReservation(
				ctx,
				tx,
				propertyID,
				reservationID,
				s.now(),
			); err != nil {
				return err
			}

			confirmed, err =
				s.repository.GetReservationByPropertyAndID(
					ctx,
					tx,
					propertyID,
					reservationID,
				)

			return err
		},
	)
	if err != nil {
		return nil, err
	}

	return confirmed, nil
}

// -------------------------------------------------------------------------
// Cancellation
// -------------------------------------------------------------------------

// Cancel transitions a pending/confirmed reservation to cancelled and releases
// its inventory in the same transaction.
func (s *Service) Cancel(
	ctx context.Context,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
	input Cancellation,
) (*Reservation, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	input.Reason = NormalizeOptional(
		input.Reason,
	)

	if err := ValidateCancellation(
		input,
	); err != nil {
		return nil, err
	}

	var cancelled *Reservation

	err := s.transactions.WithinTransaction(
		ctx,
		func(tx database.Querier) error {
			reservation, err :=
				s.repository.GetReservationForUpdate(
					ctx,
					tx,
					propertyID,
					reservationID,
				)
			if err != nil {
				return err
			}

			if reservation.IsDeleted() {
				return ErrReservationDeleted(
					reservationID,
				)
			}

			if reservation.Status ==
				StatusCancelled {
				return ErrReservationAlreadyCancelled(
					reservationID,
				)
			}

			if !reservation.Status.
				ConsumesInventory() {
				return ErrReservationCannotCancel(
					reservationID,
					reservation.Status,
				)
			}

			if err := s.repository.LockInventory(
				ctx,
				tx,
				propertyID,
				reservation.RoomTypeID,
			); err != nil {
				return err
			}

			cancelledAt := s.now()

			if err := s.repository.CancelReservation(
				ctx,
				tx,
				propertyID,
				reservationID,
				input.Reason,
				cancelledAt,
			); err != nil {
				return err
			}

			if err := s.repository.DeleteReservationNights(
				ctx,
				tx,
				propertyID,
				reservationID,
			); err != nil {
				return err
			}

			cancelled, err =
				s.repository.GetReservationByPropertyAndID(
					ctx,
					tx,
					propertyID,
					reservationID,
				)

			return err
		},
	)
	if err != nil {
		return nil, err
	}

	return cancelled, nil
}

// -------------------------------------------------------------------------
// Stay Modification
// -------------------------------------------------------------------------

// ChangeStay modifies stay dates, occupancy, and units.
//
// The operation locks the old/new room-type inventory identity, rechecks
// availability, reprices the stay, and replaces inventory/pricing rows within
// one transaction.
func (s *Service) ChangeStay(
	ctx context.Context,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
	change ChangeStay,
) (*Aggregate, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	change.Stay = NormalizeStay(
		change.Stay,
	)

	if change.Units != 1 {
		return nil, ErrInvalidReservationUnits(
			change.Units,
		)
	}

	if err := ValidateChangeStay(
		change,
	); err != nil {
		return nil, err
	}

	var updated *Aggregate

	err := s.transactions.WithinTransaction(
		ctx,
		func(tx database.Querier) error {
			reservation, err :=
				s.repository.GetReservationForUpdate(
					ctx,
					tx,
					propertyID,
					reservationID,
				)
			if err != nil {
				return err
			}

			if reservation.IsDeleted() {
				return ErrReservationDeleted(
					reservationID,
				)
			}

			if reservation.Status != StatusPending &&
				reservation.Status != StatusConfirmed {
				return ErrInvalidReservationTransition(
					reservation.Status,
					reservation.Status,
				)
			}

			if err := s.repository.LockInventory(
				ctx,
				tx,
				propertyID,
				reservation.RoomTypeID,
			); err != nil {
				return err
			}

			// Remove this reservation's current inventory before performing the
			// authoritative availability check for its replacement stay.
			if err := s.repository.DeleteReservationNights(
				ctx,
				tx,
				propertyID,
				reservationID,
			); err != nil {
				return err
			}

			availabilityResult, err :=
				s.availability.Check(
					ctx,
					availability.Query{
						PropertyID: propertyID,

						RoomTypeID: reservation.RoomTypeID,

						Stay: toAvailabilityPeriod(
							change.Stay,
						),

						Adults: change.Occupancy.Adults,

						Children: change.Occupancy.Children,
					},
				)
			if err != nil {
				return ErrAvailabilityFailure(err)
			}

			if !availabilityResult.Available ||
				availabilityResult.
					MinimumRemainingInventory <
					change.Units {
				return ErrAvailabilityUnavailable(
					reservation.RoomTypeID,
					change.Stay,
					change.Units,
				)
			}

			price, err := s.pricing.PriceStay(
				ctx,
				pricing.StayPriceInput{
					PropertyID: propertyID,

					RoomTypeID: reservation.RoomTypeID,

					RatePlanID: reservation.RatePlanID,

					CheckIn: change.Stay.CheckIn,

					CheckOut: change.Stay.CheckOut,

					Adults: change.Occupancy.Adults,

					Children: change.Occupancy.Children,

					BookedAt: s.now(),
				},
			)
			if err != nil {
				return ErrPricingFailure(err)
			}

			createInput := CreateReservationInput{
				RoomTypeID: reservation.RoomTypeID,

				RatePlanID: reservation.RatePlanID,

				Stay: change.Stay,

				Occupancy: change.Occupancy,

				Units: change.Units,
			}

			if err := validatePricingResult(
				propertyID,
				createInput,
				price,
			); err != nil {
				return err
			}

			now := s.now()

			newNights := BuildNights(
				reservation.ID,
				propertyID,
				reservation.RoomTypeID,
				change.Stay,
				change.Units,
				now,
			)

			newPriceNights := BuildPriceNights(
				reservation.ID,
				propertyID,
				*price,
				now,
			)

			candidate := *reservation

			candidate.Stay = change.Stay
			candidate.Occupancy =
				change.Occupancy
			candidate.Units = change.Units
			candidate.Currency =
				price.Currency
			candidate.AccommodationTotal =
				price.AccommodationTotal
			candidate.UpdatedAt = now

			candidateAggregate := Aggregate{
				Reservation: candidate,
				Nights:      newNights,
				PriceNights: newPriceNights,
			}

			if err := ValidateAggregate(
				candidateAggregate,
			); err != nil {
				return err
			}

			if err := s.repository.UpdateStayAndPriceSnapshot(
				ctx,
				tx,
				propertyID,
				reservationID,
				change,
				price.Currency,
				price.AccommodationTotal,
				now,
			); err != nil {
				return err
			}

			if err := s.repository.CreateReservationNights(
				ctx,
				tx,
				newNights,
			); err != nil {
				return err
			}

			if err := s.repository.ReplacePriceNights(
				ctx,
				tx,
				propertyID,
				reservationID,
				newPriceNights,
			); err != nil {
				return err
			}

			updated, err =
				s.repository.GetAggregate(
					ctx,
					tx,
					propertyID,
					reservationID,
				)

			return err
		},
	)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

// -------------------------------------------------------------------------
// Soft Deletion
// -------------------------------------------------------------------------

// SoftDelete deletes an already-cancelled reservation.
func (s *Service) SoftDelete(
	ctx context.Context,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
) error {
	if err := s.ensureReady(); err != nil {
		return err
	}

	reservation, err :=
		s.repository.GetReservationByPropertyAndID(
			ctx,
			s.db,
			propertyID,
			reservationID,
		)
	if err != nil {
		return err
	}

	if reservation.IsDeleted() {
		return ErrReservationDeleted(
			reservationID,
		)
	}

	if reservation.Status != StatusCancelled {
		return ErrReservationNotCancelled(
			reservationID,
		)
	}

	return s.repository.SoftDeleteReservation(
		ctx,
		s.db,
		propertyID,
		reservationID,
		s.now(),
	)
}

// -------------------------------------------------------------------------
// Availability Consumption Adapter
// -------------------------------------------------------------------------

// ConsumptionSource adapts the reservation repository to
// availability.ConsumptionSource.
//
// Construct this independently from Service to avoid a dependency cycle:
//
//	reservation repository -> availability consumption
//	availability service   -> reservation service
type ConsumptionSource struct {
	repository Repository
	db         database.Querier
}

// NewConsumptionSource creates the availability consumption adapter.
func NewConsumptionSource(
	repository Repository,
	db database.Querier,
) (*ConsumptionSource, error) {
	if repository == nil {
		return nil, errors.New(
			"reservation repository must not be nil",
		)
	}

	if db == nil {
		return nil, errors.New(
			"reservation database must not be nil",
		)
	}

	return &ConsumptionSource{
		repository: repository,
		db:         db,
	}, nil
}

var _ availability.ConsumptionSource = (*ConsumptionSource)(nil)

// ConsumedUnits returns committed inventory grouped by date.
func (s *ConsumptionSource) ConsumedUnits(
	propertyID identifiers.ID,
	roomTypeID identifiers.ID,
	period availability.DatePeriod,
) ([]availability.Consumption, error) {
	if s == nil ||
		s.repository == nil ||
		s.db == nil {
		return nil, errors.New(
			"reservation consumption source is not initialized",
		)
	}

	stay := Stay{
		CheckIn:  period.StartDate,
		CheckOut: period.EndDate,
	}

	if err := ValidateConsumptionPeriod(
		propertyID,
		roomTypeID,
		stay,
	); err != nil {
		return nil, err
	}

	return s.repository.ConsumedUnits(
		context.Background(),
		s.db,
		propertyID,
		roomTypeID,
		availability.NormalizeDatePeriod(
			period,
		),
	)
}

// -------------------------------------------------------------------------
// Identity Helpers
// -------------------------------------------------------------------------

func (s *Service) generateUniqueConfirmationCode(
	ctx context.Context,
	propertyID identifiers.ID,
) (string, error) {
	const maximumAttempts = 5

	for attempt := 0; attempt < maximumAttempts; attempt++ {
		code, err :=
			s.generateConfirmationCode()
		if err != nil {
			return "", ErrReservationPersistence(
				operationReservationCreate,
				err,
			)
		}

		code = NormalizeConfirmationCode(
			code,
		)

		if code == "" {
			continue
		}

		exists, err :=
			s.repository.ExistsConfirmationCode(
				ctx,
				s.db,
				propertyID,
				code,
				nil,
			)
		if err != nil {
			return "", err
		}

		if !exists {
			return code, nil
		}
	}

	return "", ErrReservationPersistence(
		operationReservationCreate,
		errors.New(
			"could not generate a unique confirmation code",
		),
	)
}

func (s *Service) ensureExternalReferenceAvailable(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	source Source,
	reference *string,
	excludeID *identifiers.ID,
) error {
	if reference == nil {
		return nil
	}

	normalized := strings.TrimSpace(
		*reference,
	)

	if normalized == "" {
		return nil
	}

	exists, err :=
		s.repository.ExistsExternalReference(
			ctx,
			db,
			propertyID,
			source,
			normalized,
			excludeID,
		)
	if err != nil {
		return err
	}

	if exists {
		return ErrExternalReferenceAlreadyExists(
			propertyID,
			source,
			normalized,
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Pricing Validation
// -------------------------------------------------------------------------

func validatePricingResult(
	propertyID identifiers.ID,
	input CreateReservationInput,
	price *pricing.StayPrice,
) error {
	if price == nil {
		return ErrMissingPricingSnapshot(
			input.Stay,
		)
	}

	if price.PropertyID != propertyID {
		return ErrPricingPropertyMismatch()
	}

	if price.RoomTypeID != input.RoomTypeID {
		return ErrPricingRoomTypeMismatch()
	}

	if price.RatePlanID != input.RatePlanID {
		return ErrPricingRatePlanMismatch()
	}

	stay := NormalizeStay(input.Stay)

	if !NormalizeDate(price.CheckIn).
		Equal(stay.CheckIn) ||
		!NormalizeDate(price.CheckOut).
			Equal(stay.CheckOut) {
		return ErrPricingStayMismatch(stay)
	}

	if len(price.Nights) != stay.Nights() {
		return ErrMissingPricingSnapshot(stay)
	}

	total := pricing.Money{}

	seen := make(
		map[string]struct{},
		len(price.Nights),
	)

	for _, night := range price.Nights {
		date := NormalizeDate(
			night.Date,
		)

		if !stay.ContainsNight(date) {
			return ErrPricingStayMismatch(stay)
		}

		key := reservationDateKey(date)

		if _, exists := seen[key]; exists {
			return ErrPricingStayMismatch(stay)
		}

		seen[key] = struct{}{}

		expectedNightTotal, err :=
			night.BaseRate.Add(
				night.OccupancySupplement,
			)
		if err != nil {
			return ErrPricingFailure(err)
		}

		if expectedNightTotal != night.Total {
			return ErrPricingTotalMismatch()
		}

		total, err = total.Add(
			night.Total,
		)
		if err != nil {
			return ErrPricingFailure(err)
		}
	}

	if total != price.AccommodationTotal {
		return ErrPricingTotalMismatch()
	}

	return nil
}

// -------------------------------------------------------------------------
// Normalization
// -------------------------------------------------------------------------

func normalizeCreateReservationInput(
	input CreateReservationInput,
) CreateReservationInput {
	input.Stay = NormalizeStay(
		input.Stay,
	)

	input.Guest.FirstName = strings.TrimSpace(
		input.Guest.FirstName,
	)

	input.Guest.LastName = strings.TrimSpace(
		input.Guest.LastName,
	)

	if input.Guest.Email != nil {
		email := NormalizeEmail(
			*input.Guest.Email,
		)

		if email == "" {
			input.Guest.Email = nil
		} else {
			input.Guest.Email = &email
		}
	}

	input.Guest.Phone = NormalizeOptional(
		input.Guest.Phone,
	)

	input.Guest.TravelFromCountry = NormalizeOptional(
		input.Guest.TravelFromCountry,
	)

	input.Guest.TravelToCountry = NormalizeOptional(
		input.Guest.TravelToCountry,
	)

	input.SpecialRequests = NormalizeOptional(
		input.SpecialRequests,
	)

	if input.Source == "" {
		input.Source = SourceDirect
	}

	input.ExternalReference = NormalizeOptional(
		input.ExternalReference,
	)

	return input
}

func normalizeUpdateReservation(
	input UpdateReservation,
) UpdateReservation {
	input.Guest.FirstName = strings.TrimSpace(
		input.Guest.FirstName,
	)

	input.Guest.LastName = strings.TrimSpace(
		input.Guest.LastName,
	)

	if input.Guest.Email != nil {
		email := NormalizeEmail(
			*input.Guest.Email,
		)

		if email == "" {
			input.Guest.Email = nil
		} else {
			input.Guest.Email = &email
		}
	}

	input.Guest.Phone = NormalizeOptional(
		input.Guest.Phone,
	)

	input.Guest.TravelFromCountry = NormalizeOptional(
		input.Guest.TravelFromCountry,
	)

	input.Guest.TravelToCountry = NormalizeOptional(
		input.Guest.TravelToCountry,
	)

	input.SpecialRequests = NormalizeOptional(
		input.SpecialRequests,
	)

	input.ExternalReference = NormalizeOptional(
		input.ExternalReference,
	)

	return input
}

func normalizeListFilter(
	filter ListFilter,
) ListFilter {
	filter.RoomTypeID = cloneIdentifierPointer(
		filter.RoomTypeID,
	)

	filter.RatePlanID = cloneIdentifierPointer(
		filter.RatePlanID,
	)

	filter.Status = cloneStatusPointer(
		filter.Status,
	)

	filter.Source = cloneSourcePointer(
		filter.Source,
	)

	filter.StayOverlapping = cloneStayPointer(
		filter.StayOverlapping,
	)

	if filter.ConfirmationCode != nil {
		code := NormalizeConfirmationCode(
			*filter.ConfirmationCode,
		)

		filter.ConfirmationCode = &code
	}

	if filter.GuestEmail != nil {
		email := NormalizeEmail(
			*filter.GuestEmail,
		)

		filter.GuestEmail = &email
	}

	filter.Search = strings.TrimSpace(
		filter.Search,
	)

	return filter
}

func toAvailabilityPeriod(
	stay Stay,
) availability.DatePeriod {
	stay = NormalizeStay(stay)

	return availability.DatePeriod{
		StartDate: stay.CheckIn,
		EndDate:   stay.CheckOut,
	}
}

// -------------------------------------------------------------------------
// Infrastructure
// -------------------------------------------------------------------------

func (s *Service) ensureReady() error {
	if s == nil {
		return errors.New(
			"reservations service is not initialized",
		)
	}

	if s.repository == nil {
		return errors.New(
			"reservations repository is not initialized",
		)
	}

	if s.db == nil {
		return errors.New(
			"reservations database is not initialized",
		)
	}

	if s.transactions == nil {
		return errors.New(
			"reservation transaction manager is not initialized",
		)
	}

	if s.availability == nil {
		return errors.New(
			"availability service is not initialized",
		)
	}

	if s.pricing == nil {
		return errors.New(
			"pricing service is not initialized",
		)
	}

	if s.clock == nil {
		return errors.New(
			"reservations clock is not initialized",
		)
	}

	if s.generateID == nil {
		return errors.New(
			"reservation identifier generator is not initialized",
		)
	}

	if s.generateConfirmationCode == nil {
		return errors.New(
			"confirmation code generator is not initialized",
		)
	}

	return nil
}

func (s *Service) now() time.Time {
	return s.clock().UTC()
}
