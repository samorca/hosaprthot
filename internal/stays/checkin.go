package stays

import (
	"context"
	"errors"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/reservations"
)

// CheckInTransactionManager executes a check-in workflow inside one database
// transaction.
//
// The implementation must:
//
//   - begin a transaction
//   - invoke fn with its transaction-backed database.Querier
//   - roll back when fn returns an error
//   - commit when fn returns nil
type CheckInTransactionManager interface {
	WithinTransaction(
		ctx context.Context,
		fn func(database.Querier) error,
	) error
}

// CheckInReservationReader provides the reservation state required by
// check-in.
//
// The reservations service or a small adapter around it can satisfy this
// interface.
type CheckInReservationReader interface {
	Get(
		ctx context.Context,
		propertyID identifiers.ID,
		reservationID identifiers.ID,
	) (*reservations.Reservation, error)
}

// CheckInRoomReader provides authoritative physical-room data.
//
// A local RoomSnapshot is used instead of coupling the stays domain to the
// complete rooms model.
type CheckInRoomReader interface {
	GetRoomForStay(
		ctx context.Context,
		propertyID identifiers.ID,
		roomID identifiers.ID,
	) (*RoomSnapshot, error)
}

// RoomSnapshot contains the physical-room information required by stay
// assignment and check-in.
type RoomSnapshot struct {
	ID identifiers.ID

	PropertyID identifiers.ID
	RoomTypeID identifiers.ID

	// Active means the room remains in normal operational service.
	Active bool

	// OccupancyReady means the room currently meets operational policy for a
	// guest to occupy it.
	//
	// The rooms/housekeeping adapter owns how this value is derived.
	OccupancyReady bool
}

// AvailableForCheckIn reports whether the physical room can currently receive
// a guest.
func (r RoomSnapshot) AvailableForCheckIn() bool {
	return r.Active &&
		r.OccupancyReady
}

// CheckInClock returns the current time.
type CheckInClock func() time.Time

// CheckInCoordinatorConfig contains dependencies for the transactional
// check-in workflow.
type CheckInCoordinatorConfig struct {
	Repository Repository

	Transactions CheckInTransactionManager

	Reservations CheckInReservationReader
	Rooms        CheckInRoomReader

	Clock CheckInClock

	// AllowEarlyCheckIn controls whether a check-in may occur before the
	// reservation's scheduled hotel-calendar check-in date.
	//
	// This is an operational policy hook, not a timezone conversion hook.
	AllowEarlyCheckIn bool
}

// CheckInCoordinator executes transactional physical-room check-in.
type CheckInCoordinator struct {
	repository Repository

	transactions CheckInTransactionManager

	reservations CheckInReservationReader
	rooms        CheckInRoomReader

	clock CheckInClock

	allowEarlyCheckIn bool
}

// NewCheckInCoordinator creates the transactional check-in coordinator.
func NewCheckInCoordinator(
	cfg CheckInCoordinatorConfig,
) (*CheckInCoordinator, error) {
	if cfg.Repository == nil {
		return nil, errors.New(
			"stay repository must not be nil",
		)
	}

	if cfg.Transactions == nil {
		return nil, errors.New(
			"stay check-in transaction manager must not be nil",
		)
	}

	if cfg.Reservations == nil {
		return nil, errors.New(
			"reservation reader must not be nil",
		)
	}

	if cfg.Rooms == nil {
		return nil, errors.New(
			"physical room reader must not be nil",
		)
	}

	clock := cfg.Clock
	if clock == nil {
		clock = time.Now
	}

	return &CheckInCoordinator{
		repository: cfg.Repository,

		transactions: cfg.Transactions,

		reservations: cfg.Reservations,
		rooms:        cfg.Rooms,

		clock: clock,

		allowEarlyCheckIn: cfg.AllowEarlyCheckIn,
	}, nil
}

// Execute checks a guest into an assigned physical room.
//
// The operation performs:
//
//   - stay row locking
//   - reservation lifecycle revalidation
//   - room-row locking
//   - physical-room property/type validation
//   - physical-room operational validation
//   - current-occupancy validation
//   - EXPECTED -> CHECKED_IN persistence
//
// All occupancy-sensitive repository work runs inside one transaction.
func (c *CheckInCoordinator) Execute(
	ctx context.Context,
	propertyID identifiers.ID,
	stayID identifiers.ID,
	input CheckInInput,
) (*Stay, error) {
	if err := c.ensureReady(); err != nil {
		return nil, err
	}

	input = NormalizeCheckInInput(input)

	if err := ValidateCheckInInput(
		input,
	); err != nil {
		return nil, err
	}

	var checkedIn *Stay

	err := c.transactions.WithinTransaction(
		ctx,
		func(tx database.Querier) error {
			stay, err := c.repository.GetForUpdate(
				ctx,
				tx,
				propertyID,
				stayID,
			)
			if err != nil {
				return err
			}

			if err := validateCheckInStayState(
				stay,
			); err != nil {
				return err
			}

			reservation, err :=
				c.reservations.Get(
					ctx,
					propertyID,
					stay.ReservationID,
				)
			if err != nil {
				return ErrPersistence(
					operationStayReservation,
					err,
				)
			}

			if err := validateCheckInReservation(
				stay,
				reservation,
			); err != nil {
				return err
			}

			roomID, err := resolveCheckInRoomID(
				stay,
				input,
			)
			if err != nil {
				return err
			}

			// Lock the physical room before checking occupancy. Competing
			// check-ins for the same room must use the same lock order.
			if err := c.repository.LockRoom(
				ctx,
				tx,
				propertyID,
				roomID,
			); err != nil {
				return err
			}

			room, err := c.rooms.GetRoomForStay(
				ctx,
				propertyID,
				roomID,
			)
			if err != nil {
				return ErrPersistence(
					operationStayRoom,
					err,
				)
			}

			if err := validateCheckInRoom(
				stay,
				room,
			); err != nil {
				return err
			}

			occupied, err :=
				c.repository.IsRoomOccupied(
					ctx,
					tx,
					propertyID,
					roomID,
					&stayID,
				)
			if err != nil {
				return err
			}

			if occupied {
				return ErrRoomAlreadyOccupied(
					roomID,
				)
			}

			checkedInAt := c.now()

			if !c.allowEarlyCheckIn &&
				NormalizeDate(checkedInAt).Before(
					NormalizeDate(
						stay.ScheduledCheckIn,
					),
				) {
				return ErrCheckInBeforeAllowedDate(
					stay.ID,
					stay.ScheduledCheckIn,
				)
			}

			record := CheckIn{
				StayID: stay.ID,

				PropertyID: stay.PropertyID,

				ReservationID: stay.ReservationID,

				RoomID: roomID,

				CheckedInAt: checkedInAt,
			}

			if err := ValidateCheckInRecord(
				record,
			); err != nil {
				return err
			}

			if err := c.repository.CheckIn(
				ctx,
				tx,
				propertyID,
				stayID,
				roomID,
				checkedInAt,
				input.Notes,
			); err != nil {
				return err
			}

			checkedIn, err =
				c.repository.GetByPropertyAndID(
					ctx,
					tx,
					propertyID,
					stayID,
				)
			if err != nil {
				return err
			}

			if err := ValidateStay(
				*checkedIn,
			); err != nil {
				return err
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	if checkedIn == nil {
		return nil, ErrCheckInPersistence(
			errors.New(
				"check-in transaction completed without a stay result",
			),
		)
	}

	return checkedIn, nil
}

// -------------------------------------------------------------------------
// Lifecycle Validation
// -------------------------------------------------------------------------

func validateCheckInStayState(
	stay *Stay,
) error {
	if stay == nil {
		return ErrCheckInPersistence(
			errors.New(
				"locked stay must not be nil",
			),
		)
	}

	if stay.IsDeleted() {
		return ErrDeleted(stay.ID)
	}

	switch stay.Status {
	case StatusExpected:
		if stay.ActualCheckIn != nil ||
			stay.ActualCheckOut != nil {
			return ErrCannotCheckIn(
				stay.ID,
				stay.Status,
			)
		}

		return nil

	case StatusCheckedIn:
		return ErrAlreadyCheckedIn(
			stay.ID,
		)

	case StatusCheckedOut:
		return ErrAlreadyCheckedOut(
			stay.ID,
		)

	default:
		return ErrCannotCheckIn(
			stay.ID,
			stay.Status,
		)
	}
}

// -------------------------------------------------------------------------
// Reservation Validation
// -------------------------------------------------------------------------

func validateCheckInReservation(
	stay *Stay,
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

	if reservation.PropertyID !=
		stay.PropertyID {
		return ErrReservationPropertyMismatch()
	}

	if reservation.ID !=
		stay.ReservationID {
		return ErrReservationStayMismatch(
			stay.ReservationID,
		)
	}

	if reservation.Status ==
		reservations.StatusCancelled {
		return ErrReservationCancelled(
			reservation.ID,
		)
	}

	if reservation.Status !=
		reservations.StatusConfirmed ||
		!reservation.IsConfirmed() {
		return ErrReservationNotConfirmed(
			reservation.ID,
		)
	}

	if reservation.RoomTypeID !=
		stay.RoomTypeID {
		return ErrReservationStayMismatch(
			reservation.ID,
		)
	}

	if !NormalizeDate(
		reservation.Stay.CheckIn,
	).Equal(
		NormalizeDate(
			stay.ScheduledCheckIn,
		),
	) {
		return ErrReservationStayMismatch(
			reservation.ID,
		)
	}

	if !NormalizeDate(
		reservation.Stay.CheckOut,
	).Equal(
		NormalizeDate(
			stay.ScheduledCheckOut,
		),
	) {
		return ErrReservationStayMismatch(
			reservation.ID,
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Room Resolution / Validation
// -------------------------------------------------------------------------

func resolveCheckInRoomID(
	stay *Stay,
	input CheckInInput,
) (identifiers.ID, error) {
	if input.RoomID != nil &&
		!input.RoomID.IsZero() {
		if stay.RoomID != nil &&
			!stay.RoomID.IsZero() &&
			*stay.RoomID != *input.RoomID {
			return "", ErrRoomAssignmentConflict(
				stay.ID,
				*stay.RoomID,
				*input.RoomID,
			)
		}

		return *input.RoomID, nil
	}

	if stay.RoomID == nil ||
		stay.RoomID.IsZero() {
		return "", ErrRoomRequired(
			stay.ID,
		)
	}

	return *stay.RoomID, nil
}

func validateCheckInRoom(
	stay *Stay,
	room *RoomSnapshot,
) error {
	if room == nil {
		return ErrPersistence(
			operationStayRoom,
			errors.New(
				"physical room must not be nil",
			),
		)
	}

	if room.PropertyID !=
		stay.PropertyID {
		return ErrRoomPropertyMismatch()
	}

	if room.RoomTypeID !=
		stay.RoomTypeID {
		return ErrRoomTypeMismatch(
			room.ID,
			stay.RoomTypeID,
		)
	}

	if !room.AvailableForCheckIn() {
		return ErrRoomUnavailable(
			room.ID,
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Infrastructure
// -------------------------------------------------------------------------

func (c *CheckInCoordinator) ensureReady() error {
	if c == nil {
		return errors.New(
			"stay check-in coordinator is not initialized",
		)
	}

	if c.repository == nil {
		return errors.New(
			"stay repository is not initialized",
		)
	}

	if c.transactions == nil {
		return errors.New(
			"stay check-in transaction manager is not initialized",
		)
	}

	if c.reservations == nil {
		return errors.New(
			"stay reservation reader is not initialized",
		)
	}

	if c.rooms == nil {
		return errors.New(
			"stay physical room reader is not initialized",
		)
	}

	if c.clock == nil {
		return errors.New(
			"stay check-in clock is not initialized",
		)
	}

	return nil
}

func (c *CheckInCoordinator) now() time.Time {
	return c.clock().UTC()
}
