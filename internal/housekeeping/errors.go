package housekeeping

import (
	"fmt"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

const (
	resourceHousekeepingRoomState = "housekeeping_room_state"
	resourceHousekeepingTask      = "housekeeping_task"

	operationRoomStateCreate = "housekeeping.room_state.create"

	operationRoomStateGet = "housekeeping.room_state.get"

	operationRoomStateList = "housekeeping.room_state.list"

	operationRoomStateUpdate = "housekeeping.room_state.update"

	operationRoomStateMarkDirty = "housekeeping.room_state.mark_dirty"

	operationRoomStateStartCleaning = "housekeeping.room_state.start_cleaning"

	operationRoomStateCompleteCleaning = "housekeeping.room_state.complete_cleaning"

	operationRoomStateInspect = "housekeeping.room_state.inspect"

	operationRoomStateDelete = "housekeeping.room_state.delete"

	operationTaskCreate = "housekeeping.task.create"

	operationTaskGet = "housekeeping.task.get"

	operationTaskList = "housekeeping.task.list"

	operationTaskUpdate = "housekeeping.task.update"

	operationTaskStart = "housekeeping.task.start"

	operationTaskComplete = "housekeeping.task.complete"

	operationTaskCancel = "housekeeping.task.cancel"

	operationTaskDelete = "housekeeping.task.delete"
)

// -------------------------------------------------------------------------
// Room State Retrieval
// -------------------------------------------------------------------------

// ErrRoomStateNotFound reports a missing housekeeping room-state projection.
func ErrRoomStateNotFound(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.NotFound(
		resourceHousekeepingRoomState,
		id.String(),
	).WithOperation(
		operationRoomStateGet,
	)
}

// ErrRoomStatePropertyMismatch hides a room-state record belonging to another
// property.
func ErrRoomStatePropertyMismatch() *apperrors.AppError {
	return apperrors.NotFound(
		resourceHousekeepingRoomState,
		"",
	).WithOperation(
		operationRoomStateGet,
	)
}

// ErrRoomStateForRoomNotFound reports that a physical room does not currently
// have a housekeeping state projection.
func ErrRoomStateForRoomNotFound(
	roomID identifiers.ID,
) *apperrors.AppError {
	return apperrors.NotFound(
		resourceHousekeepingRoomState,
		roomID.String(),
	).WithOperation(
		operationRoomStateGet,
	).WithDetails(
		map[string]any{
			"room_id": roomID.String(),
		},
	)
}

// -------------------------------------------------------------------------
// Room Relationships
// -------------------------------------------------------------------------

// ErrRoomPropertyMismatch reports a housekeeping operation involving a
// physical room outside the requested property.
func ErrRoomPropertyMismatch() *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"housekeeping room must belong to the same property",
	).WithOperation(
		operationRoomStateUpdate,
	).WithResource(
		resourceHousekeepingRoomState,
	)
}

// ErrRoomUnavailable reports a physical room that cannot participate in the
// requested housekeeping workflow.
func ErrRoomUnavailable(
	roomID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"physical room is not available for housekeeping",
	).WithOperation(
		operationRoomStateUpdate,
	).WithResource(
		resourceHousekeepingRoomState,
	).WithDetails(
		map[string]any{
			"room_id": roomID.String(),
		},
	)
}

// -------------------------------------------------------------------------
// Room-State Identity
// -------------------------------------------------------------------------

// ErrRoomStateAlreadyExists reports an attempted second current state for the
// same property/room pair.
func ErrRoomStateAlreadyExists(
	propertyID identifiers.ID,
	roomID identifiers.ID,
) *apperrors.AppError {
	return apperrors.AlreadyExists(
		resourceHousekeepingRoomState,
	).WithOperation(
		operationRoomStateCreate,
	).WithResource(
		resourceHousekeepingRoomState,
	).WithResourceID(
		roomID.String(),
	).WithDetails(
		map[string]any{
			"property_id": propertyID.String(),

			"room_id": roomID.String(),
		},
	)
}

// ErrRoomStateDeleted reports an operation against a deleted room-state
// projection.
func ErrRoomStateDeleted(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"housekeeping room state has been deleted",
	).WithOperation(
		operationRoomStateUpdate,
	).WithResource(
		resourceHousekeepingRoomState,
	).WithResourceID(
		id.String(),
	)
}

// -------------------------------------------------------------------------
// Room-State Lifecycle
// -------------------------------------------------------------------------

// ErrInvalidRoomStatus reports an unsupported housekeeping room status.
func ErrInvalidRoomStatus(
	status RoomStatus,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"housekeeping room state contains invalid fields",
		map[string]any{
			"status": fmt.Sprintf(
				"%q is not a supported housekeeping room status",
				status,
			),
		},
	).WithOperation(
		operationRoomStateUpdate,
	).WithResource(
		resourceHousekeepingRoomState,
	)
}

// ErrInvalidRoomStatusTransition reports an illegal housekeeping transition.
func ErrInvalidRoomStatusTransition(
	from RoomStatus,
	to RoomStatus,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		fmt.Sprintf(
			"housekeeping room cannot transition from %s to %s",
			from,
			to,
		),
	).WithOperation(
		operationRoomStateUpdate,
	).WithResource(
		resourceHousekeepingRoomState,
	).WithDetails(
		map[string]any{
			"current_status": from.String(),

			"requested_status": to.String(),
		},
	)
}

// ErrRoomAlreadyDirty reports a repeated dirty transition.
func ErrRoomAlreadyDirty(
	roomID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"room is already marked dirty",
	).WithOperation(
		operationRoomStateMarkDirty,
	).WithResource(
		resourceHousekeepingRoomState,
	).WithDetails(
		map[string]any{
			"room_id": roomID.String(),
		},
	)
}

// ErrCleaningAlreadyStarted reports a repeated start-cleaning operation.
func ErrCleaningAlreadyStarted(
	roomID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"cleaning has already started for this room",
	).WithOperation(
		operationRoomStateStartCleaning,
	).WithResource(
		resourceHousekeepingRoomState,
	).WithDetails(
		map[string]any{
			"room_id": roomID.String(),
		},
	)
}

// ErrCleaningNotInProgress reports completion attempted outside CLEANING.
func ErrCleaningNotInProgress(
	roomID identifiers.ID,
	status RoomStatus,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"room is not currently being cleaned",
	).WithOperation(
		operationRoomStateCompleteCleaning,
	).WithResource(
		resourceHousekeepingRoomState,
	).WithDetails(
		map[string]any{
			"room_id": roomID.String(),

			"status": status.String(),
		},
	)
}

// ErrInspectionNotRequired reports an inspection against a room that is not
// awaiting inspection.
func ErrInspectionNotRequired(
	roomID identifiers.ID,
	status RoomStatus,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"room is not awaiting housekeeping inspection",
	).WithOperation(
		operationRoomStateInspect,
	).WithResource(
		resourceHousekeepingRoomState,
	).WithDetails(
		map[string]any{
			"room_id": roomID.String(),

			"status": status.String(),
		},
	)
}

// ErrRoomNotOccupancyReady reports housekeeping readiness blocking occupancy.
func ErrRoomNotOccupancyReady(
	roomID identifiers.ID,
	status RoomStatus,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"room is not housekeeping-ready for occupancy",
	).WithOperation(
		operationRoomStateGet,
	).WithResource(
		resourceHousekeepingRoomState,
	).WithDetails(
		map[string]any{
			"room_id": roomID.String(),

			"status": status.String(),
		},
	)
}

// -------------------------------------------------------------------------
// Task Retrieval
// -------------------------------------------------------------------------

// ErrTaskNotFound reports a missing housekeeping task.
func ErrTaskNotFound(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.NotFound(
		resourceHousekeepingTask,
		id.String(),
	).WithOperation(
		operationTaskGet,
	)
}

// ErrTaskPropertyMismatch hides a task belonging to another property.
func ErrTaskPropertyMismatch() *apperrors.AppError {
	return apperrors.NotFound(
		resourceHousekeepingTask,
		"",
	).WithOperation(
		operationTaskGet,
	)
}

// ErrTaskDeleted reports an operation against a deleted task.
func ErrTaskDeleted(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"housekeeping task has been deleted",
	).WithOperation(
		operationTaskUpdate,
	).WithResource(
		resourceHousekeepingTask,
	).WithResourceID(
		id.String(),
	)
}

// -------------------------------------------------------------------------
// Task Identity / Relationships
// -------------------------------------------------------------------------

// ErrTurnoverTaskAlreadyExists reports another live turnover task for the same
// property/room/stay identity.
func ErrTurnoverTaskAlreadyExists(
	propertyID identifiers.ID,
	roomID identifiers.ID,
	stayID identifiers.ID,
) *apperrors.AppError {
	return apperrors.AlreadyExists(
		resourceHousekeepingTask,
	).WithOperation(
		operationTaskCreate,
	).WithResource(
		resourceHousekeepingTask,
	).WithDetails(
		map[string]any{
			"property_id": propertyID.String(),

			"room_id": roomID.String(),

			"stay_id": stayID.String(),
		},
	)
}

// ErrTaskRoomPropertyMismatch reports a task associated with a physical room
// outside the task's property.
func ErrTaskRoomPropertyMismatch() *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"housekeeping task room must belong to the same property",
	).WithOperation(
		operationTaskCreate,
	).WithResource(
		resourceHousekeepingTask,
	)
}

// ErrStayPropertyMismatch reports a turnover task linked to a stay outside the
// task property.
func ErrStayPropertyMismatch() *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"housekeeping task stay must belong to the same property",
	).WithOperation(
		operationTaskCreate,
	).WithResource(
		resourceHousekeepingTask,
	)
}

// ErrStayRoomMismatch reports a turnover task whose room differs from the room
// actually associated with the stay.
func ErrStayRoomMismatch(
	roomID identifiers.ID,
	stayID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"housekeeping task room does not match the stay room",
	).WithOperation(
		operationTaskCreate,
	).WithResource(
		resourceHousekeepingTask,
	).WithDetails(
		map[string]any{
			"room_id": roomID.String(),

			"stay_id": stayID.String(),
		},
	)
}

// -------------------------------------------------------------------------
// Task Type / Status
// -------------------------------------------------------------------------

// ErrInvalidTaskStatus reports an unsupported task lifecycle status.
func ErrInvalidTaskStatus(
	status TaskStatus,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"housekeeping task contains invalid fields",
		map[string]any{
			"status": fmt.Sprintf(
				"%q is not a supported housekeeping task status",
				status,
			),
		},
	).WithOperation(
		operationTaskUpdate,
	).WithResource(
		resourceHousekeepingTask,
	)
}

// ErrInvalidTaskType reports an unsupported housekeeping task type.
func ErrInvalidTaskType(
	taskType TaskType,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"housekeeping task contains invalid fields",
		map[string]any{
			"task_type": fmt.Sprintf(
				"%q is not a supported housekeeping task type",
				taskType,
			),
		},
	).WithOperation(
		operationTaskCreate,
	).WithResource(
		resourceHousekeepingTask,
	)
}

// ErrInvalidTaskTransition reports an illegal task lifecycle transition.
func ErrInvalidTaskTransition(
	from TaskStatus,
	to TaskStatus,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		fmt.Sprintf(
			"housekeeping task cannot transition from %s to %s",
			from,
			to,
		),
	).WithOperation(
		operationTaskUpdate,
	).WithResource(
		resourceHousekeepingTask,
	).WithDetails(
		map[string]any{
			"current_status": from.String(),

			"requested_status": to.String(),
		},
	)
}

// ErrTaskAlreadyStarted reports repeated start.
func ErrTaskAlreadyStarted(
	taskID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"housekeeping task has already started",
	).WithOperation(
		operationTaskStart,
	).WithResource(
		resourceHousekeepingTask,
	).WithResourceID(
		taskID.String(),
	)
}

// ErrTaskNotInProgress reports completion attempted before work started.
func ErrTaskNotInProgress(
	taskID identifiers.ID,
	status TaskStatus,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"housekeeping task is not in progress",
	).WithOperation(
		operationTaskComplete,
	).WithResource(
		resourceHousekeepingTask,
	).WithResourceID(
		taskID.String(),
	).WithDetails(
		map[string]any{
			"status": status.String(),
		},
	)
}

// ErrTaskAlreadyCompleted reports an operation against completed work.
func ErrTaskAlreadyCompleted(
	taskID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"housekeeping task is already completed",
	).WithOperation(
		operationTaskComplete,
	).WithResource(
		resourceHousekeepingTask,
	).WithResourceID(
		taskID.String(),
	)
}

// ErrTaskAlreadyCancelled reports an operation against an already cancelled
// task.
func ErrTaskAlreadyCancelled(
	taskID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"housekeeping task is already cancelled",
	).WithOperation(
		operationTaskCancel,
	).WithResource(
		resourceHousekeepingTask,
	).WithResourceID(
		taskID.String(),
	)
}

// ErrTaskCannotCancel reports a terminal task that cannot be cancelled.
func ErrTaskCannotCancel(
	taskID identifiers.ID,
	status TaskStatus,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		fmt.Sprintf(
			"housekeeping task in %s status cannot be cancelled",
			status,
		),
	).WithOperation(
		operationTaskCancel,
	).WithResource(
		resourceHousekeepingTask,
	).WithResourceID(
		taskID.String(),
	)
}

// -------------------------------------------------------------------------
// Persistence
// -------------------------------------------------------------------------

// ErrRoomStatePersistence wraps unexpected room-state persistence failures.
func ErrRoomStatePersistence(
	operation string,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operation,
	).WithResource(
		resourceHousekeepingRoomState,
	)
}

// ErrTaskPersistence wraps unexpected task persistence failures.
func ErrTaskPersistence(
	operation string,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operation,
	).WithResource(
		resourceHousekeepingTask,
	)
}

// -------------------------------------------------------------------------
// Convenience Persistence Errors
// -------------------------------------------------------------------------

func ErrRoomStateCreatePersistence(
	err error,
) *apperrors.AppError {
	return ErrRoomStatePersistence(
		operationRoomStateCreate,
		err,
	)
}

func ErrRoomStateGetPersistence(
	err error,
) *apperrors.AppError {
	return ErrRoomStatePersistence(
		operationRoomStateGet,
		err,
	)
}

func ErrRoomStateListPersistence(
	err error,
) *apperrors.AppError {
	return ErrRoomStatePersistence(
		operationRoomStateList,
		err,
	)
}

func ErrRoomStateUpdatePersistence(
	err error,
) *apperrors.AppError {
	return ErrRoomStatePersistence(
		operationRoomStateUpdate,
		err,
	)
}

func ErrTaskCreatePersistence(
	err error,
) *apperrors.AppError {
	return ErrTaskPersistence(
		operationTaskCreate,
		err,
	)
}

func ErrTaskGetPersistence(
	err error,
) *apperrors.AppError {
	return ErrTaskPersistence(
		operationTaskGet,
		err,
	)
}

func ErrTaskListPersistence(
	err error,
) *apperrors.AppError {
	return ErrTaskPersistence(
		operationTaskList,
		err,
	)
}

func ErrTaskUpdatePersistence(
	err error,
) *apperrors.AppError {
	return ErrTaskPersistence(
		operationTaskUpdate,
		err,
	)
}
