package stays

import (
	"context"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

// Repository defines persistence operations required by the stays domain.
//
// Every method accepts database.Querier so operations can run against either
// the normal database pool or an existing transaction.
type Repository interface {
	// ---------------------------------------------------------------------
	// Creation
	// ---------------------------------------------------------------------

	// Create persists a newly prepared operational stay.
	Create(
		ctx context.Context,
		db database.Querier,
		stay *Stay,
	) error

	// ExistsForReservation reports whether a non-deleted stay already exists
	// for the reservation.
	//
	// The service uses this as an early conflict check. The database must still
	// enforce reservation/stay uniqueness authoritatively.
	ExistsForReservation(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		reservationID identifiers.ID,
		excludeStayID *identifiers.ID,
	) (bool, error)

	// ---------------------------------------------------------------------
	// Retrieval
	// ---------------------------------------------------------------------

	// GetByID retrieves a stay without property scoping.
	//
	// Property-facing operations should normally use GetByPropertyAndID.
	GetByID(
		ctx context.Context,
		db database.Querier,
		stayID identifiers.ID,
	) (*Stay, error)

	// GetByPropertyAndID retrieves a stay inside one property boundary.
	GetByPropertyAndID(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		stayID identifiers.ID,
	) (*Stay, error)

	// GetByReservation retrieves the non-deleted stay belonging to one
	// reservation.
	GetByReservation(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		reservationID identifiers.ID,
	) (*Stay, error)

	// GetForUpdate retrieves and locks one stay row for lifecycle mutation.
	//
	// PostgreSQL implementations should use a row-level lock such as:
	//
	//	SELECT ... FOR UPDATE
	GetForUpdate(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		stayID identifiers.ID,
	) (*Stay, error)

	// ---------------------------------------------------------------------
	// Directory
	// ---------------------------------------------------------------------

	// List returns matching stays and the total result count before
	// pagination.
	List(
		ctx context.Context,
		db database.Querier,
		filter ListFilter,
		page pagination.Params,
	) ([]Stay, int64, error)

	// ---------------------------------------------------------------------
	// Administrative Metadata
	// ---------------------------------------------------------------------

	// Update replaces mutable stay metadata.
	//
	// Lifecycle state and physical-room assignment use dedicated operations.
	Update(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		stayID identifiers.ID,
		input UpdateStay,
		updatedAt time.Time,
	) error

	// ---------------------------------------------------------------------
	// Physical Room Assignment
	// ---------------------------------------------------------------------

	// AssignRoom assigns a physical room to an EXPECTED stay.
	//
	// The caller should perform this inside a transaction together with room
	// locking and authoritative room validation.
	AssignRoom(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		stayID identifiers.ID,
		roomID identifiers.ID,
		updatedAt time.Time,
	) error

	// ClearRoomAssignment removes the physical-room assignment from an
	// EXPECTED stay.
	//
	// A checked-in stay must not use this operation.
	ClearRoomAssignment(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		stayID identifiers.ID,
		updatedAt time.Time,
	) error

	// LockRoom serializes occupancy-sensitive operations for one physical
	// room.
	//
	// The PostgreSQL implementation may use a locked rooms row or an
	// equivalent transaction-scoped mechanism.
	//
	// The lock must remain held until the caller's surrounding transaction
	// completes.
	LockRoom(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomID identifiers.ID,
	) error

	// IsRoomOccupied reports whether another non-deleted CHECKED_IN stay
	// currently occupies the physical room.
	//
	// excludeStayID is useful when revalidating the room already attached to
	// the current stay.
	IsRoomOccupied(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomID identifiers.ID,
		excludeStayID *identifiers.ID,
	) (bool, error)

	// ---------------------------------------------------------------------
	// Check-In
	// ---------------------------------------------------------------------

	// CheckIn atomically persists the stay lifecycle transition:
	//
	//	EXPECTED -> CHECKED_IN
	//
	// along with the physical room and actual check-in timestamp.
	//
	// The repository does not decide whether the room is eligible. The
	// service performs those authoritative checks first inside the same
	// transaction.
	CheckIn(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		stayID identifiers.ID,
		roomID identifiers.ID,
		checkedInAt time.Time,
		notes *string,
	) error

	// ---------------------------------------------------------------------
	// Check-Out
	// ---------------------------------------------------------------------

	// CheckOut atomically persists:
	//
	//	CHECKED_IN -> CHECKED_OUT
	//
	// and the actual checkout timestamp.
	//
	// The room assignment remains on the historical stay after checkout.
	CheckOut(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		stayID identifiers.ID,
		checkedOutAt time.Time,
		notes *string,
	) error

	// ---------------------------------------------------------------------
	// Administrative Deletion
	// ---------------------------------------------------------------------

	// SoftDelete marks a CHECKED_OUT stay deleted.
	SoftDelete(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		stayID identifiers.ID,
		deletedAt time.Time,
	) error
}
