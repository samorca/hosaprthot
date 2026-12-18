package maintenance

import (
	"fmt"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

const (
	resourceMaintenanceRoomState = "maintenance_room_state"
	resourceMaintenanceWorkOrder = "maintenance_work_order"

	operationRoomStateCreate = "maintenance.room_state.create"

	operationRoomStateGet = "maintenance.room_state.get"

	operationRoomStateList = "maintenance.room_state.list"

	operationRoomStateUpdate = "maintenance.room_state.update"

	operationRoomStateBlock = "maintenance.room_state.block"

	operationRoomStateRestore = "maintenance.room_state.restore"

	operationRoomStateDelete = "maintenance.room_state.delete"

	operationWorkOrderCreate = "maintenance.work_order.create"

	operationWorkOrderGet = "maintenance.work_order.get"

	operationWorkOrderList = "maintenance.work_order.list"

	operationWorkOrderUpdate = "maintenance.work_order.update"

	operationWorkOrderStart = "maintenance.work_order.start"

	operationWorkOrderResolve = "maintenance.work_order.resolve"

	operationWorkOrderCancel = "maintenance.work_order.cancel"

	operationWorkOrderDelete = "maintenance.work_order.delete"
)

// -------------------------------------------------------------------------
// Room State Retrieval
// -------------------------------------------------------------------------

func ErrRoomStateNotFound(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.NotFound(
		resourceMaintenanceRoomState,
		id.String(),
	).WithOperation(
		operationRoomStateGet,
	)
}

// ErrRoomStatePropertyMismatch hides the existence of a maintenance state
// belonging to another property.
func ErrRoomStatePropertyMismatch() *apperrors.AppError {
	return apperrors.NotFound(
		resourceMaintenanceRoomState,
		"",
	).WithOperation(
		operationRoomStateGet,
	)
}

// ErrRoomStateForRoomNotFound reports that the physical room has no current
// maintenance projection.
func ErrRoomStateForRoomNotFound(
	roomID identifiers.ID,
) *apperrors.AppError {
	return apperrors.NotFound(
		resourceMaintenanceRoomState,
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
// Physical Room Relationship
// -------------------------------------------------------------------------

func ErrRoomPropertyMismatch() *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"maintenance room must belong to the same property",
	).WithOperation(
		operationRoomStateUpdate,
	).WithResource(
		resourceMaintenanceRoomState,
	)
}

func ErrRoomUnavailable(
	roomID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"physical room is not available for maintenance operations",
	).WithOperation(
		operationRoomStateUpdate,
	).WithResource(
		resourceMaintenanceRoomState,
	).WithDetails(
		map[string]any{
			"room_id": roomID.String(),
		},
	)
}

// -------------------------------------------------------------------------
// Room State Identity
// -------------------------------------------------------------------------

func ErrRoomStateAlreadyExists(
	propertyID identifiers.ID,
	roomID identifiers.ID,
) *apperrors.AppError {
	return apperrors.AlreadyExists(
		resourceMaintenanceRoomState,
	).WithOperation(
		operationRoomStateCreate,
	).WithResource(
		resourceMaintenanceRoomState,
	).WithResourceID(
		roomID.String(),
	).WithDetails(
		map[string]any{
			"property_id": propertyID.String(),

			"room_id": roomID.String(),
		},
	)
}

func ErrRoomStateDeleted(
	stateID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"maintenance room state has been deleted",
	).WithOperation(
		operationRoomStateUpdate,
	).WithResource(
		resourceMaintenanceRoomState,
	).WithResourceID(
		stateID.String(),
	)
}

// -------------------------------------------------------------------------
// Room State Lifecycle
// -------------------------------------------------------------------------

func ErrInvalidRoomStatus(
	status RoomStatus,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"maintenance room state contains invalid fields",
		map[string]any{
			"status": fmt.Sprintf(
				"%q is not a supported maintenance room status",
				status,
			),
		},
	).WithOperation(
		operationRoomStateUpdate,
	).WithResource(
		resourceMaintenanceRoomState,
	)
}

func ErrInvalidRoomStatusTransition(
	from RoomStatus,
	to RoomStatus,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		fmt.Sprintf(
			"maintenance room cannot transition from %s to %s",
			from,
			to,
		),
	).WithOperation(
		operationRoomStateUpdate,
	).WithResource(
		resourceMaintenanceRoomState,
	).WithDetails(
		map[string]any{
			"current_status": from.String(),

			"requested_status": to.String(),
		},
	)
}

func ErrRoomAlreadyBlocked(
	roomID identifiers.ID,
	status RoomStatus,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		fmt.Sprintf(
			"room is already blocked with maintenance status %s",
			status,
		),
	).WithOperation(
		operationRoomStateBlock,
	).WithResource(
		resourceMaintenanceRoomState,
	).WithDetails(
		map[string]any{
			"room_id": roomID.String(),

			"status": status.String(),
		},
	)
}

func ErrRoomAlreadyAvailable(
	roomID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"room is already available from the maintenance perspective",
	).WithOperation(
		operationRoomStateRestore,
	).WithResource(
		resourceMaintenanceRoomState,
	).WithDetails(
		map[string]any{
			"room_id": roomID.String(),
		},
	)
}

func ErrRoomNotOccupancyReady(
	roomID identifiers.ID,
	status RoomStatus,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"room is not maintenance-ready for occupancy",
	).WithOperation(
		operationRoomStateGet,
	).WithResource(
		resourceMaintenanceRoomState,
	).WithDetails(
		map[string]any{
			"room_id": roomID.String(),

			"status": status.String(),
		},
	)
}

// -------------------------------------------------------------------------
// Work Order Retrieval
// -------------------------------------------------------------------------

func ErrWorkOrderNotFound(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.NotFound(
		resourceMaintenanceWorkOrder,
		id.String(),
	).WithOperation(
		operationWorkOrderGet,
	)
}

func ErrWorkOrderPropertyMismatch() *apperrors.AppError {
	return apperrors.NotFound(
		resourceMaintenanceWorkOrder,
		"",
	).WithOperation(
		operationWorkOrderGet,
	)
}

func ErrWorkOrderDeleted(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"maintenance work order has been deleted",
	).WithOperation(
		operationWorkOrderUpdate,
	).WithResource(
		resourceMaintenanceWorkOrder,
	).WithResourceID(
		id.String(),
	)
}

// -------------------------------------------------------------------------
// Work Order Relationships
// -------------------------------------------------------------------------

func ErrWorkOrderRoomPropertyMismatch() *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"maintenance work-order room must belong to the same property",
	).WithOperation(
		operationWorkOrderCreate,
	).WithResource(
		resourceMaintenanceWorkOrder,
	)
}

func ErrStayPropertyMismatch() *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"maintenance work-order stay must belong to the same property",
	).WithOperation(
		operationWorkOrderCreate,
	).WithResource(
		resourceMaintenanceWorkOrder,
	)
}

func ErrStayRoomMismatch(
	roomID identifiers.ID,
	stayID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"maintenance work-order room does not match the stay room",
	).WithOperation(
		operationWorkOrderCreate,
	).WithResource(
		resourceMaintenanceWorkOrder,
	).WithDetails(
		map[string]any{
			"room_id": roomID.String(),

			"stay_id": stayID.String(),
		},
	)
}

// -------------------------------------------------------------------------
// Work Order Fields
// -------------------------------------------------------------------------

func ErrInvalidWorkOrderStatus(
	status WorkOrderStatus,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"maintenance work order contains invalid fields",
		map[string]any{
			"status": fmt.Sprintf(
				"%q is not a supported maintenance work-order status",
				status,
			),
		},
	).WithOperation(
		operationWorkOrderUpdate,
	).WithResource(
		resourceMaintenanceWorkOrder,
	)
}

func ErrInvalidPriority(
	priority Priority,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"maintenance work order contains invalid fields",
		map[string]any{
			"priority": fmt.Sprintf(
				"%q is not a supported maintenance priority",
				priority,
			),
		},
	).WithOperation(
		operationWorkOrderCreate,
	).WithResource(
		resourceMaintenanceWorkOrder,
	)
}

func ErrInvalidCategory(
	category Category,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"maintenance work order contains invalid fields",
		map[string]any{
			"category": fmt.Sprintf(
				"%q is not a supported maintenance category",
				category,
			),
		},
	).WithOperation(
		operationWorkOrderCreate,
	).WithResource(
		resourceMaintenanceWorkOrder,
	)
}

// -------------------------------------------------------------------------
// Work Order Lifecycle
// -------------------------------------------------------------------------

func ErrInvalidWorkOrderTransition(
	from WorkOrderStatus,
	to WorkOrderStatus,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		fmt.Sprintf(
			"maintenance work order cannot transition from %s to %s",
			from,
			to,
		),
	).WithOperation(
		operationWorkOrderUpdate,
	).WithResource(
		resourceMaintenanceWorkOrder,
	).WithDetails(
		map[string]any{
			"current_status": from.String(),

			"requested_status": to.String(),
		},
	)
}

func ErrWorkOrderAlreadyStarted(
	workOrderID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"maintenance work order has already started",
	).WithOperation(
		operationWorkOrderStart,
	).WithResource(
		resourceMaintenanceWorkOrder,
	).WithResourceID(
		workOrderID.String(),
	)
}

func ErrWorkOrderNotInProgress(
	workOrderID identifiers.ID,
	status WorkOrderStatus,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"maintenance work order is not in progress",
	).WithOperation(
		operationWorkOrderResolve,
	).WithResource(
		resourceMaintenanceWorkOrder,
	).WithResourceID(
		workOrderID.String(),
	).WithDetails(
		map[string]any{
			"status": status.String(),
		},
	)
}

func ErrWorkOrderAlreadyResolved(
	workOrderID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"maintenance work order is already resolved",
	).WithOperation(
		operationWorkOrderResolve,
	).WithResource(
		resourceMaintenanceWorkOrder,
	).WithResourceID(
		workOrderID.String(),
	)
}

func ErrWorkOrderAlreadyCancelled(
	workOrderID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"maintenance work order is already cancelled",
	).WithOperation(
		operationWorkOrderCancel,
	).WithResource(
		resourceMaintenanceWorkOrder,
	).WithResourceID(
		workOrderID.String(),
	)
}

func ErrWorkOrderCannotCancel(
	workOrderID identifiers.ID,
	status WorkOrderStatus,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		fmt.Sprintf(
			"maintenance work order in %s status cannot be cancelled",
			status,
		),
	).WithOperation(
		operationWorkOrderCancel,
	).WithResource(
		resourceMaintenanceWorkOrder,
	).WithResourceID(
		workOrderID.String(),
	)
}

// -------------------------------------------------------------------------
// Occupancy Blocking
// -------------------------------------------------------------------------

func ErrBlockingWorkOrdersRemain(
	roomID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"room still has active maintenance work that blocks occupancy",
	).WithOperation(
		operationRoomStateRestore,
	).WithResource(
		resourceMaintenanceRoomState,
	).WithDetails(
		map[string]any{
			"room_id": roomID.String(),
		},
	)
}

// -------------------------------------------------------------------------
// Persistence
// -------------------------------------------------------------------------

func ErrRoomStatePersistence(
	operation string,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operation,
	).WithResource(
		resourceMaintenanceRoomState,
	)
}

func ErrWorkOrderPersistence(
	operation string,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operation,
	).WithResource(
		resourceMaintenanceWorkOrder,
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

func ErrWorkOrderCreatePersistence(
	err error,
) *apperrors.AppError {
	return ErrWorkOrderPersistence(
		operationWorkOrderCreate,
		err,
	)
}

func ErrWorkOrderGetPersistence(
	err error,
) *apperrors.AppError {
	return ErrWorkOrderPersistence(
		operationWorkOrderGet,
		err,
	)
}

func ErrWorkOrderListPersistence(
	err error,
) *apperrors.AppError {
	return ErrWorkOrderPersistence(
		operationWorkOrderList,
		err,
	)
}

func ErrWorkOrderUpdatePersistence(
	err error,
) *apperrors.AppError {
	return ErrWorkOrderPersistence(
		operationWorkOrderUpdate,
		err,
	)
}
