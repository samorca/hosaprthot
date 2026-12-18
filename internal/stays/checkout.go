package stays

import (
	"context"
	"errors"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

// CheckOutTransactionManager executes the checkout workflow inside one
// database transaction.
//
// Implementations must commit only when fn returns nil and roll back when fn
// returns an error.
type CheckOutTransactionManager interface {
	WithinTransaction(
		ctx context.Context,
		fn func(database.Querier) error,
	) error
}

// CheckOutClock returns the current time.
type CheckOutClock func() time.Time

// CheckOutCoordinatorConfig contains dependencies required by checkout.
type CheckOutCoordinatorConfig struct {
	Repository Repository

	Transactions CheckOutTransactionManager

	Clock CheckOutClock
}

// CheckOutCoordinator performs the transactional operational checkout.
type CheckOutCoordinator struct {
	repository Repository

	transactions CheckOutTransactionManager

	clock CheckOutClock
}

// NewCheckOutCoordinator creates a checkout coordinator.
func NewCheckOutCoordinator(
	cfg CheckOutCoordinatorConfig,
) (*CheckOutCoordinator, error) {
	if cfg.Repository == nil {
		return nil, errors.New(
			"stay repository must not be nil",
		)
	}

	if cfg.Transactions == nil {
		return nil, errors.New(
			"stay checkout transaction manager must not be nil",
		)
	}

	clock := cfg.Clock
	if clock == nil {
		clock = time.Now
	}

	return &CheckOutCoordinator{
		repository: cfg.Repository,

		transactions: cfg.Transactions,

		clock: clock,
	}, nil
}

// Execute checks out a currently checked-in stay.
//
// The workflow:
//
//   - locks the stay
//   - verifies CHECKED_IN state
//   - verifies the physical-room assignment
//   - locks that room
//   - validates checkout chronology
//   - persists CHECKED_OUT and actual checkout time
//
// The physical room remains on the Stay after checkout as historical
// occupancy information.
func (c *CheckOutCoordinator) Execute(
	ctx context.Context,
	propertyID identifiers.ID,
	stayID identifiers.ID,
	input CheckOutInput,
) (*Stay, error) {
	if err := c.ensureReady(); err != nil {
		return nil, err
	}

	input = NormalizeCheckOutInput(input)

	if err := ValidateCheckOutInput(
		input,
	); err != nil {
		return nil, err
	}

	if err := ValidateLookup(
		propertyID,
		stayID,
	); err != nil {
		return nil, err
	}

	var checkedOut *Stay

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

			if err := validateCheckOutStayState(
				stay,
			); err != nil {
				return err
			}

			roomID := *stay.RoomID

			// Use the same physical-room lock used by check-in so occupancy
			// transitions for a room serialize consistently.
			if err := c.repository.LockRoom(
				ctx,
				tx,
				propertyID,
				roomID,
			); err != nil {
				return err
			}

			checkedOutAt := c.now()

			if checkedOutAt.Before(
				*stay.ActualCheckIn,
			) {
				return ErrCheckoutBeforeCheckIn(
					stayID,
				)
			}

			record := CheckOut{
				StayID: stay.ID,

				PropertyID: stay.PropertyID,

				ReservationID: stay.ReservationID,

				RoomID: roomID,

				CheckedOutAt: checkedOutAt,
			}

			if err := ValidateCheckOutRecord(
				record,
			); err != nil {
				return err
			}

			if err := c.repository.CheckOut(
				ctx,
				tx,
				propertyID,
				stayID,
				checkedOutAt,
				input.Notes,
			); err != nil {
				return err
			}

			checkedOut, err =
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
				*checkedOut,
			); err != nil {
				return err
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	if checkedOut == nil {
		return nil, ErrCheckOutPersistence(
			errors.New(
				"checkout transaction completed without a stay result",
			),
		)
	}

	return checkedOut, nil
}

// -------------------------------------------------------------------------
// Lifecycle Validation
// -------------------------------------------------------------------------

func validateCheckOutStayState(
	stay *Stay,
) error {
	if stay == nil {
		return ErrCheckOutPersistence(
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
		return ErrNotCheckedIn(
			stay.ID,
		)

	case StatusCheckedIn:
		if stay.ActualCheckIn == nil {
			return ErrCannotCheckOut(
				stay.ID,
				stay.Status,
			)
		}

		if stay.ActualCheckOut != nil {
			return ErrCannotCheckOut(
				stay.ID,
				stay.Status,
			)
		}

		if stay.RoomID == nil ||
			stay.RoomID.IsZero() {
			return ErrRoomRequired(
				stay.ID,
			)
		}

		return nil

	case StatusCheckedOut:
		return ErrAlreadyCheckedOut(
			stay.ID,
		)

	default:
		return ErrCannotCheckOut(
			stay.ID,
			stay.Status,
		)
	}
}

// -------------------------------------------------------------------------
// Infrastructure
// -------------------------------------------------------------------------

func (c *CheckOutCoordinator) ensureReady() error {
	if c == nil {
		return errors.New(
			"stay checkout coordinator is not initialized",
		)
	}

	if c.repository == nil {
		return errors.New(
			"stay repository is not initialized",
		)
	}

	if c.transactions == nil {
		return errors.New(
			"stay checkout transaction manager is not initialized",
		)
	}

	if c.clock == nil {
		return errors.New(
			"stay checkout clock is not initialized",
		)
	}

	return nil
}

func (c *CheckOutCoordinator) now() time.Time {
	return c.clock().UTC()
}
