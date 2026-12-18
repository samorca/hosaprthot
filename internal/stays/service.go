package stays

import (
	"context"
	"errors"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
	"github.com/samorca/gcirh/internal/reservations"
)

// Clock returns the current time.
type Clock func() time.Time

// IDGenerator creates internal stay identifiers.
type IDGenerator func() (identifiers.ID, error)

// TransactionManager executes a callback inside one database transaction.
type TransactionManager interface {
	WithinTransaction(
		ctx context.Context,
		fn func(database.Querier) error,
	) error
}

// ServiceConfig contains dependencies required by the stays service.
type ServiceConfig struct {
	Repository Repository
	Database   database.Querier

	Transactions TransactionManager

	Reservations CheckInReservationReader
	Rooms        CheckInRoomReader

	Clock       Clock
	IDGenerator IDGenerator

	AllowEarlyCheckIn bool
}

// Service coordinates stay creation, room assignment, profile updates,
// check-in, checkout, and administrative deletion.
type Service struct {
	repository Repository
	db         database.Querier

	transactions TransactionManager

	reservations CheckInReservationReader
	rooms        CheckInRoomReader

	checkIn  *CheckInCoordinator
	checkOut *CheckOutCoordinator

	clock      Clock
	generateID IDGenerator
}

// NewService creates the stays service and its check-in/check-out
// coordinators.
func NewService(
	cfg ServiceConfig,
) (*Service, error) {
	if cfg.Repository == nil {
		return nil, errors.New(
			"stay repository must not be nil",
		)
	}

	if cfg.Database == nil {
		return nil, errors.New(
			"stay database must not be nil",
		)
	}

	if cfg.Transactions == nil {
		return nil, errors.New(
			"stay transaction manager must not be nil",
		)
	}

	if cfg.Reservations == nil {
		return nil, errors.New(
			"stay reservation reader must not be nil",
		)
	}

	if cfg.Rooms == nil {
		return nil, errors.New(
			"stay physical room reader must not be nil",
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

	checkIn, err := NewCheckInCoordinator(
		CheckInCoordinatorConfig{
			Repository: cfg.Repository,

			Transactions: cfg.Transactions,

			Reservations: cfg.Reservations,

			Rooms: cfg.Rooms,

			Clock: CheckInClock(clock),

			AllowEarlyCheckIn: cfg.AllowEarlyCheckIn,
		},
	)
	if err != nil {
		return nil, err
	}

	checkOut, err := NewCheckOutCoordinator(
		CheckOutCoordinatorConfig{
			Repository: cfg.Repository,

			Transactions: cfg.Transactions,

			Clock: CheckOutClock(clock),
		},
	)
	if err != nil {
		return nil, err
	}

	return &Service{
		repository: cfg.Repository,
		db:         cfg.Database,

		transactions: cfg.Transactions,

		reservations: cfg.Reservations,

		rooms: cfg.Rooms,

		checkIn:  checkIn,
		checkOut: checkOut,

		clock:      clock,
		generateID: generateID,
	}, nil
}

// -------------------------------------------------------------------------
// Creation
// -------------------------------------------------------------------------

// Create creates an EXPECTED stay from a confirmed reservation.
//
// Reservation booking details are copied authoritatively. Callers cannot
// supply property, room type, scheduled dates, or lifecycle state.
func (s *Service) Create(
	ctx context.Context,
	propertyID identifiers.ID,
	input CreateInput,
) (*Stay, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	input = NormalizeCreateInput(input)

	if err := ValidateCreateInput(
		input,
	); err != nil {
		return nil, err
	}

	reservation, err := s.reservations.Get(
		ctx,
		propertyID,
		input.ReservationID,
	)
	if err != nil {
		return nil, ErrPersistence(
			operationStayReservation,
			err,
		)
	}

	if err := validateStayCreationReservation(
		propertyID,
		input.ReservationID,
		reservation,
	); err != nil {
		return nil, err
	}

	exists, err := s.repository.ExistsForReservation(
		ctx,
		s.db,
		propertyID,
		input.ReservationID,
		nil,
	)
	if err != nil {
		return nil, err
	}

	if exists {
		return nil, ErrStayAlreadyExistsForReservation(
			input.ReservationID,
		)
	}

	id, err := s.generateID()
	if err != nil {
		return nil, ErrCreatePersistence(err)
	}

	now := s.now()

	newStay := NewStay{
		ID: id,

		PropertyID: propertyID,

		ReservationID: reservation.ID,

		RoomTypeID: reservation.RoomTypeID,

		Status: StatusExpected,

		ScheduledCheckIn: NormalizeDate(
			reservation.Stay.CheckIn,
		),

		ScheduledCheckOut: NormalizeDate(
			reservation.Stay.CheckOut,
		),

		Notes: cloneStringPointer(
			input.Notes,
		),
	}

	if err := ValidateNewStay(
		newStay,
	); err != nil {
		return nil, err
	}

	stay := &Stay{
		ID: newStay.ID,

		PropertyID: newStay.PropertyID,

		ReservationID: newStay.ReservationID,

		RoomTypeID: newStay.RoomTypeID,

		RoomID: cloneIdentifierPointer(
			newStay.RoomID,
		),

		Status: newStay.Status,

		ScheduledCheckIn: newStay.ScheduledCheckIn,

		ScheduledCheckOut: newStay.ScheduledCheckOut,

		GuestID: cloneIdentifierPointer(
			newStay.GuestID,
		),

		Notes: cloneStringPointer(
			newStay.Notes,
		),

		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := ValidateStay(*stay); err != nil {
		return nil, err
	}

	if err := s.repository.Create(
		ctx,
		s.db,
		stay,
	); err != nil {
		return nil, err
	}

	return stay, nil
}

// -------------------------------------------------------------------------
// Retrieval
// -------------------------------------------------------------------------

// Get retrieves one property-scoped stay.
func (s *Service) Get(
	ctx context.Context,
	propertyID identifiers.ID,
	stayID identifiers.ID,
) (*Stay, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if err := ValidateLookup(
		propertyID,
		stayID,
	); err != nil {
		return nil, err
	}

	return s.repository.GetByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		stayID,
	)
}

// GetByReservation retrieves the current stay associated with a reservation.
func (s *Service) GetByReservation(
	ctx context.Context,
	propertyID identifiers.ID,
	reservationID identifiers.ID,
) (*Stay, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if propertyID.IsZero() {
		return nil, ErrPropertyMismatch()
	}

	if reservationID.IsZero() {
		return nil, ErrNotFound("")
	}

	return s.repository.GetByReservation(
		ctx,
		s.db,
		propertyID,
		reservationID,
	)
}

// GetPublic retrieves an active stay using the guest-safe representation.
func (s *Service) GetPublic(
	ctx context.Context,
	propertyID identifiers.ID,
	stayID identifiers.ID,
) (*PublicStay, error) {
	stay, err := s.Get(
		ctx,
		propertyID,
		stayID,
	)
	if err != nil {
		return nil, err
	}

	if stay.IsDeleted() {
		return nil, ErrDeleted(stayID)
	}

	public := stay.Public()

	return &public, nil
}

// -------------------------------------------------------------------------
// Listing
// -------------------------------------------------------------------------

// List returns stays and pagination metadata.
func (s *Service) List(
	ctx context.Context,
	filter ListFilter,
	page pagination.Params,
) ([]Stay, pagination.Meta, error) {
	if err := s.ensureReady(); err != nil {
		return nil, pagination.Meta{}, err
	}

	filter = NormalizeListFilter(filter)

	if err := ValidateListFilter(
		filter,
	); err != nil {
		return nil, pagination.Meta{}, err
	}

	stays, total, err := s.repository.List(
		ctx,
		s.db,
		filter,
		page,
	)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	return stays, pagination.NewMeta(
		page,
		total,
	), nil
}

// -------------------------------------------------------------------------
// Administrative Update
// -------------------------------------------------------------------------

// Update replaces mutable stay metadata.
//
// It does not change room assignment, reservation identity, scheduled dates,
// or lifecycle state.
func (s *Service) Update(
	ctx context.Context,
	propertyID identifiers.ID,
	stayID identifiers.ID,
	input UpdateInput,
) (*Stay, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	stay, err := s.repository.GetByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		stayID,
	)
	if err != nil {
		return nil, err
	}

	if stay.IsDeleted() {
		return nil, ErrDeleted(stayID)
	}

	input = NormalizeUpdateInput(input)

	if err := ValidateUpdateInput(
		input,
	); err != nil {
		return nil, err
	}

	update := UpdateStay{
		GuestID: cloneIdentifierPointer(
			input.GuestID,
		),

		Notes: cloneStringPointer(
			input.Notes,
		),
	}

	if err := ValidateUpdateStay(
		update,
	); err != nil {
		return nil, err
	}

	if err := s.repository.Update(
		ctx,
		s.db,
		propertyID,
		stayID,
		update,
		s.now(),
	); err != nil {
		return nil, err
	}

	return s.repository.GetByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		stayID,
	)
}

// -------------------------------------------------------------------------
// Room Assignment
// -------------------------------------------------------------------------

// AssignRoom assigns a physical room to an EXPECTED stay.
//
// Room assignment does not itself check the guest in. Check-in performs a
// second authoritative room validation and occupancy check.
func (s *Service) AssignRoom(
	ctx context.Context,
	propertyID identifiers.ID,
	stayID identifiers.ID,
	input AssignRoomInput,
) (*Stay, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if err := ValidateAssignRoomInput(
		input,
	); err != nil {
		return nil, err
	}

	var assigned *Stay

	err := s.transactions.WithinTransaction(
		ctx,
		func(tx database.Querier) error {
			stay, err := s.repository.GetForUpdate(
				ctx,
				tx,
				propertyID,
				stayID,
			)
			if err != nil {
				return err
			}

			if stay.IsDeleted() {
				return ErrDeleted(stayID)
			}

			if stay.Status != StatusExpected {
				return ErrInvalidTransition(
					stay.Status,
					StatusExpected,
				)
			}

			if stay.RoomID != nil &&
				!stay.RoomID.IsZero() {
				if *stay.RoomID == input.RoomID {
					assigned = stay
					return nil
				}

				return ErrRoomAssignmentConflict(
					stayID,
					*stay.RoomID,
					input.RoomID,
				)
			}

			if err := s.repository.LockRoom(
				ctx,
				tx,
				propertyID,
				input.RoomID,
			); err != nil {
				return err
			}

			room, err := s.rooms.GetRoomForStay(
				ctx,
				propertyID,
				input.RoomID,
			)
			if err != nil {
				return ErrPersistence(
					operationStayRoom,
					err,
				)
			}

			if err := validateRoomAssignment(
				stay,
				room,
			); err != nil {
				return err
			}

			if err := s.repository.AssignRoom(
				ctx,
				tx,
				propertyID,
				stayID,
				input.RoomID,
				s.now(),
			); err != nil {
				return err
			}

			assigned, err =
				s.repository.GetByPropertyAndID(
					ctx,
					tx,
					propertyID,
					stayID,
				)

			return err
		},
	)
	if err != nil {
		return nil, err
	}

	if assigned == nil {
		return nil, ErrAssignRoomPersistence(
			errors.New(
				"room assignment completed without a stay result",
			),
		)
	}

	return assigned, nil
}

// ClearRoomAssignment removes a room assignment from an EXPECTED stay.
func (s *Service) ClearRoomAssignment(
	ctx context.Context,
	propertyID identifiers.ID,
	stayID identifiers.ID,
) (*Stay, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	var updated *Stay

	err := s.transactions.WithinTransaction(
		ctx,
		func(tx database.Querier) error {
			stay, err := s.repository.GetForUpdate(
				ctx,
				tx,
				propertyID,
				stayID,
			)
			if err != nil {
				return err
			}

			if stay.IsDeleted() {
				return ErrDeleted(stayID)
			}

			if stay.Status != StatusExpected {
				return ErrInvalidTransition(
					stay.Status,
					StatusExpected,
				)
			}

			if stay.RoomID == nil ||
				stay.RoomID.IsZero() {
				updated = stay
				return nil
			}

			if err := s.repository.LockRoom(
				ctx,
				tx,
				propertyID,
				*stay.RoomID,
			); err != nil {
				return err
			}

			if err := s.repository.ClearRoomAssignment(
				ctx,
				tx,
				propertyID,
				stayID,
				s.now(),
			); err != nil {
				return err
			}

			updated, err =
				s.repository.GetByPropertyAndID(
					ctx,
					tx,
					propertyID,
					stayID,
				)

			return err
		},
	)
	if err != nil {
		return nil, err
	}

	if updated == nil {
		return nil, ErrAssignRoomPersistence(
			errors.New(
				"room assignment clearing completed without a stay result",
			),
		)
	}

	return updated, nil
}

// -------------------------------------------------------------------------
// Check-In / Check-Out
// -------------------------------------------------------------------------

// CheckIn performs the transactional EXPECTED -> CHECKED_IN transition.
func (s *Service) CheckIn(
	ctx context.Context,
	propertyID identifiers.ID,
	stayID identifiers.ID,
	input CheckInInput,
) (*Stay, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	return s.checkIn.Execute(
		ctx,
		propertyID,
		stayID,
		input,
	)
}

// CheckOut performs the transactional CHECKED_IN -> CHECKED_OUT transition.
func (s *Service) CheckOut(
	ctx context.Context,
	propertyID identifiers.ID,
	stayID identifiers.ID,
	input CheckOutInput,
) (*Stay, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	return s.checkOut.Execute(
		ctx,
		propertyID,
		stayID,
		input,
	)
}

// -------------------------------------------------------------------------
// Administrative Deletion
// -------------------------------------------------------------------------

// SoftDelete deletes a completed operational stay.
func (s *Service) SoftDelete(
	ctx context.Context,
	propertyID identifiers.ID,
	stayID identifiers.ID,
) error {
	if err := s.ensureReady(); err != nil {
		return err
	}

	stay, err := s.repository.GetByPropertyAndID(
		ctx,
		s.db,
		propertyID,
		stayID,
	)
	if err != nil {
		return err
	}

	if stay.IsDeleted() {
		return ErrDeleted(stayID)
	}

	if stay.Status != StatusCheckedOut {
		return ErrMustCheckOutBeforeDelete(
			stayID,
		)
	}

	return s.repository.SoftDelete(
		ctx,
		s.db,
		propertyID,
		stayID,
		s.now(),
	)
}

// -------------------------------------------------------------------------
// Creation Validation
// -------------------------------------------------------------------------

func validateStayCreationReservation(
	propertyID identifiers.ID,
	reservationID identifiers.ID,
	reservation *reservations.Reservation,
) error {
	if reservation == nil {
		return ErrPersistence(
			operationStayReservation,
			errors.New(
				"reservation must not be nil",
			),
		)
	}

	if reservation.PropertyID != propertyID {
		return ErrReservationPropertyMismatch()
	}

	if reservation.ID != reservationID {
		return ErrReservationStayMismatch(
			reservationID,
		)
	}

	if reservation.IsCancelled() ||
		reservation.Status ==
			reservations.StatusCancelled {
		return ErrReservationCancelled(
			reservation.ID,
		)
	}

	if !reservation.IsConfirmed() ||
		reservation.Status !=
			reservations.StatusConfirmed {
		return ErrReservationNotConfirmed(
			reservation.ID,
		)
	}

	if reservation.RoomTypeID.IsZero() {
		return ErrReservationStayMismatch(
			reservation.ID,
		)
	}

	if !reservation.Stay.Valid() {
		return ErrReservationStayMismatch(
			reservation.ID,
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Room Validation
// -------------------------------------------------------------------------

func validateRoomAssignment(
	stay *Stay,
	room *RoomSnapshot,
) error {
	if stay == nil {
		return ErrAssignRoomPersistence(
			errors.New(
				"stay must not be nil",
			),
		)
	}

	if room == nil {
		return ErrAssignRoomPersistence(
			errors.New(
				"physical room must not be nil",
			),
		)
	}

	if room.PropertyID != stay.PropertyID {
		return ErrRoomPropertyMismatch()
	}

	if room.RoomTypeID != stay.RoomTypeID {
		return ErrRoomTypeMismatch(
			room.ID,
			stay.RoomTypeID,
		)
	}

	if !room.Active {
		return ErrRoomUnavailable(
			room.ID,
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Infrastructure
// -------------------------------------------------------------------------

func (s *Service) ensureReady() error {
	if s == nil {
		return errors.New(
			"stay service is not initialized",
		)
	}

	if s.repository == nil {
		return errors.New(
			"stay repository is not initialized",
		)
	}

	if s.db == nil {
		return errors.New(
			"stay database is not initialized",
		)
	}

	if s.transactions == nil {
		return errors.New(
			"stay transaction manager is not initialized",
		)
	}

	if s.reservations == nil {
		return errors.New(
			"stay reservation reader is not initialized",
		)
	}

	if s.rooms == nil {
		return errors.New(
			"stay physical room reader is not initialized",
		)
	}

	if s.checkIn == nil {
		return errors.New(
			"stay check-in coordinator is not initialized",
		)
	}

	if s.checkOut == nil {
		return errors.New(
			"stay checkout coordinator is not initialized",
		)
	}

	if s.clock == nil {
		return errors.New(
			"stay clock is not initialized",
		)
	}

	if s.generateID == nil {
		return errors.New(
			"stay identifier generator is not initialized",
		)
	}

	return nil
}

func (s *Service) now() time.Time {
	return s.clock().UTC()
}
