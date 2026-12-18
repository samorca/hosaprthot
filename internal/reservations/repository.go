package reservations

import (
	"context"
	"time"

	"github.com/samorca/gcirh/internal/availability"
	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
	"github.com/samorca/gcirh/internal/pricing"
)

// Repository defines persistence operations for reservations, inventory
// consumption, and immutable nightly pricing snapshots.
//
// All methods accept database.Querier so they can operate against either the
// normal database pool or a transaction supplied by the service.
type Repository interface {
	// ---------------------------------------------------------------------
	// Reservation
	// ---------------------------------------------------------------------

	CreateReservation(
		ctx context.Context,
		db database.Querier,
		reservation *Reservation,
	) error

	GetReservationByID(
		ctx context.Context,
		db database.Querier,
		reservationID identifiers.ID,
	) (*Reservation, error)

	GetReservationByPropertyAndID(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		reservationID identifiers.ID,
	) (*Reservation, error)

	GetReservationByConfirmationCode(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		confirmationCode string,
	) (*Reservation, error)

	ExistsConfirmationCode(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		confirmationCode string,
		excludeID *identifiers.ID,
	) (bool, error)

	ExistsExternalReference(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		source Source,
		externalReference string,
		excludeID *identifiers.ID,
	) (bool, error)

	ListReservations(
		ctx context.Context,
		db database.Querier,
		filter ListFilter,
		page pagination.Params,
	) ([]Reservation, int64, error)

	ListExpiredPendingReservations(
		ctx context.Context,
		db database.Querier,
		expiredAt time.Time,
		limit int,
	) ([]Reservation, error)

	UpdateReservation(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		reservationID identifiers.ID,
		input UpdateReservation,
		updatedAt time.Time,
	) error

	// ---------------------------------------------------------------------
	// Reservation Lifecycle
	// ---------------------------------------------------------------------

	// ConfirmReservation transitions a PENDING reservation to CONFIRMED.
	//
	// The caller is expected to perform this within the same transaction as
	// any other booking-state operations that must be atomic.
	ConfirmReservation(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		reservationID identifiers.ID,
		confirmedAt time.Time,
	) error

	// CancelReservation transitions an inventory-consuming reservation to
	// CANCELLED.
	//
	// Reservation-night deletion is intentionally a separate method so the
	// service can perform both operations atomically inside one transaction.
	CancelReservation(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		reservationID identifiers.ID,
		reason *string,
		cancelledAt time.Time,
	) error

	// SoftDeleteReservation marks an already-cancelled reservation deleted.
	SoftDeleteReservation(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		reservationID identifiers.ID,
		deletedAt time.Time,
	) error

	// ---------------------------------------------------------------------
	// Reservation Locking
	// ---------------------------------------------------------------------

	// GetReservationForUpdate retrieves and locks one reservation row.
	//
	// PostgreSQL implementations should use a row-level lock such as
	// SELECT ... FOR UPDATE.
	//
	// Lifecycle operations such as confirmation, cancellation, and stay
	// changes should prefer this method inside a transaction.
	GetReservationForUpdate(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		reservationID identifiers.ID,
	) (*Reservation, error)

	// ---------------------------------------------------------------------
	// Inventory Serialization
	// ---------------------------------------------------------------------

	// LockInventory serializes booking decisions for a property/room-type
	// combination while creating or changing a reservation.
	//
	// Its PostgreSQL implementation must acquire a deterministic database lock
	// that is held until the surrounding transaction completes.
	//
	// The exact PostgreSQL mechanism belongs in postgres_repository.go rather
	// than in the service contract.
	LockInventory(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomTypeID identifiers.ID,
	) error

	// ---------------------------------------------------------------------
	// Reservation Nights
	// ---------------------------------------------------------------------

	CreateReservationNights(
		ctx context.Context,
		db database.Querier,
		nights []Night,
	) error

	ListReservationNights(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		reservationID identifiers.ID,
	) ([]Night, error)

	// DeleteReservationNights releases all committed inventory for the
	// reservation.
	DeleteReservationNights(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		reservationID identifiers.ID,
	) error

	// ReplaceReservationNights supports a future stay modification workflow.
	//
	// Implementations should remove existing rows and insert the supplied
	// replacement set using the caller's current transaction.
	ReplaceReservationNights(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		reservationID identifiers.ID,
		nights []Night,
	) error

	// ---------------------------------------------------------------------
	// Price-Night Snapshots
	// ---------------------------------------------------------------------

	CreatePriceNights(
		ctx context.Context,
		db database.Querier,
		nights []PriceNight,
	) error

	ListPriceNights(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		reservationID identifiers.ID,
	) ([]PriceNight, error)

	// ReplacePriceNights supports an authorized stay change that requires
	// repricing.
	ReplacePriceNights(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		reservationID identifiers.ID,
		nights []PriceNight,
	) error

	// ---------------------------------------------------------------------
	// Stay / Pricing Snapshot Update
	// ---------------------------------------------------------------------

	// UpdateStayAndPriceSnapshot updates the reservation's stay, occupancy,
	// units, currency, and accommodation total after the service has rerun
	// availability and pricing.
	//
	// Child inventory/pricing rows are replaced independently inside the same
	// surrounding transaction.
	UpdateStayAndPriceSnapshot(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		reservationID identifiers.ID,
		change ChangeStay,
		currency string,
		accommodationTotal pricing.Money,
		updatedAt time.Time,
	) error

	// ---------------------------------------------------------------------
	// Aggregate Retrieval
	// ---------------------------------------------------------------------

	// GetAggregate returns the reservation and its inventory/pricing children.
	GetAggregate(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		reservationID identifiers.ID,
	) (*Aggregate, error)

	// ---------------------------------------------------------------------
	// Availability Consumption
	// ---------------------------------------------------------------------

	// ConsumedUnits returns authoritative reservation inventory consumption
	// aggregated by hotel-calendar date.
	//
	// This is the persistence operation used by reservations'
	// availability.ConsumptionSource adapter.
	ConsumedUnits(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomTypeID identifiers.ID,
		period availability.DatePeriod,
	) ([]availability.Consumption, error)
}
