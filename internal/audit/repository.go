package audit

import (
	"context"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

// Repository defines persistence operations for the append-only audit domain.
//
// Audit records are immutable after creation. Consequently, this interface
// deliberately contains no UpdateEvent, DeleteEvent, or SoftDeleteEvent
// methods.
//
// Every operation accepts database.Querier so audit creation can participate
// in an existing application transaction when appropriate.
type Repository interface {
	// ---------------------------------------------------------------------
	// Recording
	// ---------------------------------------------------------------------

	// Record persists one immutable audit event.
	Record(
		ctx context.Context,
		db database.Querier,
		event *Event,
	) error

	// ---------------------------------------------------------------------
	// Retrieval
	// ---------------------------------------------------------------------

	// GetByID retrieves an audit event regardless of its property scope.
	//
	// This is primarily intended for trusted system-level consumers.
	GetByID(
		ctx context.Context,
		db database.Querier,
		eventID identifiers.ID,
	) (*Event, error)

	// GetByPropertyAndID retrieves an audit event within a property boundary.
	//
	// Property-facing APIs should prefer this method instead of GetByID.
	GetByPropertyAndID(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		eventID identifiers.ID,
	) (*Event, error)

	// ---------------------------------------------------------------------
	// Listing / Investigation
	// ---------------------------------------------------------------------

	// List returns audit events matching the supplied filter together with the
	// total number of matching records.
	//
	// Implementations should return events in deterministic reverse
	// chronological order:
	//
	//	occurred_at DESC, id DESC
	List(
		ctx context.Context,
		db database.Querier,
		filter ListFilter,
		page pagination.Params,
	) ([]Event, int64, error)

	// ---------------------------------------------------------------------
	// Correlation / Request Tracing
	// ---------------------------------------------------------------------

	// ListByRequestID returns all audit events associated with one request.
	//
	// This method is intentionally unpaginated because a request trace is
	// treated as one bounded operational unit. Implementations should return
	// events in chronological order.
	ListByRequestID(
		ctx context.Context,
		db database.Querier,
		requestID string,
	) ([]Event, error)

	// ListByCorrelationID returns all events carrying one correlation
	// identity.
	//
	// Implementations should return events in chronological order.
	ListByCorrelationID(
		ctx context.Context,
		db database.Querier,
		correlationID string,
		page pagination.Params,
	) ([]Event, int64, error)

	// ---------------------------------------------------------------------
	// Resource History
	// ---------------------------------------------------------------------

	// ListResourceHistory returns the immutable history of one resource
	// within one property.
	ListResourceHistory(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		resourceType string,
		resourceID string,
		page pagination.Params,
	) ([]Event, int64, error)

	// ---------------------------------------------------------------------
	// Actor History
	// ---------------------------------------------------------------------

	// ListActorHistory returns events associated with one historical actor
	// identity inside one property.
	ListActorHistory(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		actorType ActorType,
		actorID string,
		page pagination.Params,
	) ([]Event, int64, error)
}
