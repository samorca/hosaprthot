package maintenance

import (
	"context"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

// Repository defines persistence operations for maintenance room-state
// projections and maintenance work orders.
//
// Every method accepts database.Querier so callers may use either the normal
// database pool or a transaction-backed querier.
type Repository interface {
	// ---------------------------------------------------------------------
	// Room State Creation
	// ---------------------------------------------------------------------

	// CreateRoomState persists the current maintenance projection for a
	// physical room.
	CreateRoomState(
		ctx context.Context,
		db database.Querier,
		state *RoomState,
	) error

	// ExistsRoomState reports whether a non-deleted maintenance state already
	// exists for the property/room pair.
	//
	// excludeStateID supports defensive update workflows.
	ExistsRoomState(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomID identifiers.ID,
		excludeStateID *identifiers.ID,
	) (bool, error)

	// ---------------------------------------------------------------------
	// Room State Retrieval
	// ---------------------------------------------------------------------

	GetRoomStateByID(
		ctx context.Context,
		db database.Querier,
		stateID identifiers.ID,
	) (*RoomState, error)

	GetRoomStateByPropertyAndID(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		stateID identifiers.ID,
	) (*RoomState, error)

	// GetRoomStateByRoom retrieves the current non-deleted maintenance
	// projection for one physical room.
	GetRoomStateByRoom(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomID identifiers.ID,
	) (*RoomState, error)

	// GetRoomStateForUpdate retrieves and locks one maintenance room state for
	// lifecycle mutation.
	GetRoomStateForUpdate(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		stateID identifiers.ID,
	) (*RoomState, error)

	// GetRoomStateByRoomForUpdate retrieves and locks the current maintenance
	// projection by physical-room identity.
	GetRoomStateByRoomForUpdate(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomID identifiers.ID,
	) (*RoomState, error)

	// ---------------------------------------------------------------------
	// Room State Listing
	// ---------------------------------------------------------------------

	ListRoomStates(
		ctx context.Context,
		db database.Querier,
		filter RoomStateListFilter,
		page pagination.Params,
	) ([]RoomState, int64, error)

	// ---------------------------------------------------------------------
	// Room State Metadata
	// ---------------------------------------------------------------------

	// UpdateRoomState changes metadata for the current state without directly
	// changing lifecycle status.
	UpdateRoomState(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		stateID identifiers.ID,
		input UpdateRoomState,
		updatedAt time.Time,
	) error

	// ---------------------------------------------------------------------
	// Room State Lifecycle
	// ---------------------------------------------------------------------

	// BlockRoom transitions the current projection to OUT_OF_SERVICE or
	// OUT_OF_ORDER.
	//
	// blockedAt records when the restriction became active.
	BlockRoom(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		stateID identifiers.ID,
		status RoomStatus,
		reason *string,
		blockedAt time.Time,
		expectedReturnAt *time.Time,
	) error

	// RestoreRoom transitions the maintenance projection back to AVAILABLE.
	//
	// blocked_at and expected_return_at are cleared by the persistence
	// implementation.
	RestoreRoom(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		stateID identifiers.ID,
		reason *string,
		restoredAt time.Time,
	) error

	// SoftDeleteRoomState administratively deletes the current projection.
	SoftDeleteRoomState(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		stateID identifiers.ID,
		deletedAt time.Time,
	) error

	// ---------------------------------------------------------------------
	// Occupancy Blocking
	// ---------------------------------------------------------------------

	// HasLiveBlockingWorkOrders reports whether another OPEN or IN_PROGRESS
	// work order currently blocks occupancy of the room.
	//
	// excludeWorkOrderID is important when resolving one blocking work order
	// and deciding whether that same transaction may restore the room.
	HasLiveBlockingWorkOrders(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomID identifiers.ID,
		excludeWorkOrderID *identifiers.ID,
	) (bool, error)

	// ---------------------------------------------------------------------
	// Work Order Creation
	// ---------------------------------------------------------------------

	CreateWorkOrder(
		ctx context.Context,
		db database.Querier,
		order *WorkOrder,
	) error

	// ---------------------------------------------------------------------
	// Work Order Retrieval
	// ---------------------------------------------------------------------

	GetWorkOrderByID(
		ctx context.Context,
		db database.Querier,
		workOrderID identifiers.ID,
	) (*WorkOrder, error)

	GetWorkOrderByPropertyAndID(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		workOrderID identifiers.ID,
	) (*WorkOrder, error)

	// GetWorkOrderForUpdate retrieves and locks the work order for a lifecycle
	// transition.
	GetWorkOrderForUpdate(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		workOrderID identifiers.ID,
	) (*WorkOrder, error)

	// ---------------------------------------------------------------------
	// Work Order Listing
	// ---------------------------------------------------------------------

	ListWorkOrders(
		ctx context.Context,
		db database.Querier,
		filter WorkOrderListFilter,
		page pagination.Params,
	) ([]WorkOrder, int64, error)

	// ---------------------------------------------------------------------
	// Work Order Metadata
	// ---------------------------------------------------------------------

	// UpdateWorkOrder changes mutable work-order metadata.
	//
	// Status and lifecycle timestamps are owned by the dedicated transition
	// methods below.
	UpdateWorkOrder(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		workOrderID identifiers.ID,
		input UpdateWorkOrder,
		updatedAt time.Time,
	) error

	// ---------------------------------------------------------------------
	// Work Order Lifecycle
	// ---------------------------------------------------------------------

	// StartWorkOrder transitions:
	//
	//	OPEN -> IN_PROGRESS
	StartWorkOrder(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		workOrderID identifiers.ID,
		input StartWorkOrderInput,
		startedAt time.Time,
	) error

	// ResolveWorkOrder transitions:
	//
	//	IN_PROGRESS -> RESOLVED
	ResolveWorkOrder(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		workOrderID identifiers.ID,
		input ResolveWorkOrderInput,
		resolvedAt time.Time,
	) error

	// CancelWorkOrder transitions:
	//
	//	OPEN | IN_PROGRESS -> CANCELLED
	CancelWorkOrder(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		workOrderID identifiers.ID,
		input CancelWorkOrderInput,
		cancelledAt time.Time,
	) error

	// SoftDeleteWorkOrder removes a terminal work order from normal
	// operational queries while retaining the historical database record.
	SoftDeleteWorkOrder(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		workOrderID identifiers.ID,
		deletedAt time.Time,
	) error
}
