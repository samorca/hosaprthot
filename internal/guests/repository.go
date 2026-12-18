package guests

import (
	"context"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

// Repository defines persistence operations for property-scoped guest
// profiles.
//
// Every operation accepts database.Querier so callers may use either the
// normal database pool or an existing transaction.
type Repository interface {
	// ---------------------------------------------------------------------
	// Creation
	// ---------------------------------------------------------------------

	// Create persists a new guest profile.
	Create(
		ctx context.Context,
		db database.Querier,
		guest *Guest,
	) error

	// ---------------------------------------------------------------------
	// Retrieval
	// ---------------------------------------------------------------------

	// GetByID retrieves a guest without property scoping.
	//
	// This is primarily useful for trusted internal workflows. Property-facing
	// APIs should prefer GetByPropertyAndID.
	GetByID(
		ctx context.Context,
		db database.Querier,
		guestID identifiers.ID,
	) (*Guest, error)

	// GetByPropertyAndID retrieves a guest within a property boundary.
	GetByPropertyAndID(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		guestID identifiers.ID,
	) (*Guest, error)

	// GetByEmail retrieves the current non-deleted guest profile owning the
	// normalized email address within one property.
	//
	// A missing profile should be represented as a normal not-found condition.
	GetByEmail(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		email string,
	) (*Guest, error)

	// ---------------------------------------------------------------------
	// Identity / Matching
	// ---------------------------------------------------------------------

	// ExistsEmail reports whether a non-deleted guest already owns the
	// normalized email in the property.
	//
	// excludeID supports update workflows.
	ExistsEmail(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		email string,
		excludeID *identifiers.ID,
	) (bool, error)

	// FindByContact returns non-deleted guest profiles matching at least one
	// supplied normalized contact identifier.
	//
	// The repository performs lookup only. The service remains responsible
	// for deciding whether the result is:
	//
	//   - no profile
	//   - one safe match
	//   - ambiguous
	//
	// When both email and phone are nil, implementations should return an
	// empty result rather than scanning the entire guest table.
	FindByContact(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		identity ContactIdentity,
	) ([]Guest, error)

	// ---------------------------------------------------------------------
	// Directory Listing
	// ---------------------------------------------------------------------

	// List returns guest profiles matching the supplied filters along with the
	// total number of matching records before pagination.
	List(
		ctx context.Context,
		db database.Querier,
		filter ListFilter,
		page pagination.Params,
	) ([]Guest, int64, error)

	// ---------------------------------------------------------------------
	// Updates
	// ---------------------------------------------------------------------

	// Update replaces mutable guest profile fields.
	//
	// ID, PropertyID, CreatedAt, DeactivatedAt, and DeletedAt are not modified
	// by this operation.
	Update(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		guestID identifiers.ID,
		input UpdateGuest,
		updatedAt time.Time,
	) error

	// ---------------------------------------------------------------------
	// Lifecycle
	// ---------------------------------------------------------------------

	// Deactivate administratively deactivates a guest profile.
	Deactivate(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		guestID identifiers.ID,
		deactivatedAt time.Time,
	) error

	// Reactivate removes administrative deactivation.
	Reactivate(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		guestID identifiers.ID,
		updatedAt time.Time,
	) error

	// SoftDelete marks a previously deactivated guest profile deleted.
	SoftDelete(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		guestID identifiers.ID,
		deletedAt time.Time,
	) error

	// ---------------------------------------------------------------------
	// Reservation Relationships
	// ---------------------------------------------------------------------

	// HasReservations reports whether any reservation still references this
	// guest through reservations.guest_id.
	//
	// Reservation snapshot fields are independent of this relationship. This
	// method exists specifically for deciding whether the current guest profile
	// relationship permits administrative deletion.
	HasReservations(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		guestID identifiers.ID,
	) (bool, error)
}
