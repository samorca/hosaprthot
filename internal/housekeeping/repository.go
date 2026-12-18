package housekeeping

import (
	"context"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

// Repository defines persistence operations for housekeeping room-state
// projections and housekeeping tasks.
//
// Every method accepts database.Querier so callers can use either the normal
// database connection or an existing transaction.
type Repository interface {
	// ---------------------------------------------------------------------
	// Room State Creation
	// ---------------------------------------------------------------------

	CreateRoomState(
		ctx context.Context,
		db database.Querier,
		state *RoomState,
	) error

	// ExistsRoomState reports whether a non-deleted current state already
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

	// GetRoomStateByRoom retrieves the current non-deleted housekeeping state
	// for one physical room.
	GetRoomStateByRoom(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomID identifiers.ID,
	) (*RoomState, error)

	// GetRoomStateForUpdate retrieves and locks one room-state projection.
	//
	// PostgreSQL implementations should use a row-level lock such as
	// SELECT ... FOR UPDATE.
	GetRoomStateForUpdate(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		stateID identifiers.ID,
	) (*RoomState, error)

	// GetRoomStateByRoomForUpdate retrieves and locks the current state for a
	// physical room.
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

	// MarkRoomDirty transitions a non-deleted room state to DIRTY.
	//
	// started_at is cleared because no cleaning operation is currently active.
	MarkRoomDirty(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		stateID identifiers.ID,
		notes *string,
		updatedAt time.Time,
	) error

	// StartRoomCleaning transitions:
	//
	//	DIRTY -> CLEANING
	//
	// and records started_at.
	StartRoomCleaning(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		stateID identifiers.ID,
		startedAt time.Time,
		notes *string,
	) error

	// CompleteRoomCleaning records cleaning completion and transitions:
	//
	//	CLEANING -> CLEAN
	//
	// or:
	//
	//	CLEANING -> INSPECTION_REQUIRED
	//
	// according to nextStatus.
	//
	// When nextStatus is CLEAN, inspectedAt must contain the successful
	// completion/inspection timestamp expected by the database state
	// invariant.
	CompleteRoomCleaning(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		stateID identifiers.ID,
		nextStatus RoomStatus,
		cleanedAt time.Time,
		inspectedAt *time.Time,
		notes *string,
	) error

	// InspectRoom completes an inspection workflow.
	//
	// A passing inspection transitions INSPECTION_REQUIRED -> CLEAN.
	// A failed inspection transitions INSPECTION_REQUIRED -> DIRTY.
	InspectRoom(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		stateID identifiers.ID,
		nextStatus RoomStatus,
		inspectedAt *time.Time,
		notes *string,
		updatedAt time.Time,
	) error

	// SoftDeleteRoomState administratively deletes the projection.
	SoftDeleteRoomState(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		stateID identifiers.ID,
		deletedAt time.Time,
	) error

	// ---------------------------------------------------------------------
	// Task Creation
	// ---------------------------------------------------------------------

	CreateTask(
		ctx context.Context,
		db database.Querier,
		task *Task,
	) error

	// ExistsLiveTurnoverTask reports whether OPEN or IN_PROGRESS turnover work
	// already exists for the property/room/stay combination.
	ExistsLiveTurnoverTask(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		roomID identifiers.ID,
		stayID identifiers.ID,
		excludeTaskID *identifiers.ID,
	) (bool, error)

	// ---------------------------------------------------------------------
	// Task Retrieval
	// ---------------------------------------------------------------------

	GetTaskByID(
		ctx context.Context,
		db database.Querier,
		taskID identifiers.ID,
	) (*Task, error)

	GetTaskByPropertyAndID(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		taskID identifiers.ID,
	) (*Task, error)

	// GetTaskForUpdate locks one task for a lifecycle mutation.
	GetTaskForUpdate(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		taskID identifiers.ID,
	) (*Task, error)

	// ---------------------------------------------------------------------
	// Task Listing
	// ---------------------------------------------------------------------

	ListTasks(
		ctx context.Context,
		db database.Querier,
		filter TaskListFilter,
		page pagination.Params,
	) ([]Task, int64, error)

	// ---------------------------------------------------------------------
	// Task Metadata
	// ---------------------------------------------------------------------

	UpdateTask(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		taskID identifiers.ID,
		input UpdateTask,
		updatedAt time.Time,
	) error

	// ---------------------------------------------------------------------
	// Task Lifecycle
	// ---------------------------------------------------------------------

	// StartTask transitions:
	//
	//	OPEN -> IN_PROGRESS
	//
	// and records started_at.
	StartTask(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		taskID identifiers.ID,
		input StartTaskInput,
		startedAt time.Time,
	) error

	// CompleteTask transitions:
	//
	//	IN_PROGRESS -> COMPLETED
	//
	// and records completed_at.
	CompleteTask(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		taskID identifiers.ID,
		input CompleteTaskInput,
		completedAt time.Time,
	) error

	// CancelTask transitions:
	//
	//	OPEN | IN_PROGRESS -> CANCELLED
	//
	// and records cancelled_at.
	CancelTask(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		taskID identifiers.ID,
		input CancelTaskInput,
		cancelledAt time.Time,
	) error

	// SoftDeleteTask administratively removes a terminal task from normal
	// directory queries.
	SoftDeleteTask(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		taskID identifiers.ID,
		deletedAt time.Time,
	) error
}
