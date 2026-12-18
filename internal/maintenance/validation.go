package maintenance

import (
	"strings"
	"unicode/utf8"

	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/validation"
)

const (
	maxMaintenanceTitleLength       = 255
	maxMaintenanceDescriptionLength = 10000
	maxMaintenanceReasonLength      = 5000
)

// -------------------------------------------------------------------------
// Room State Creation
// -------------------------------------------------------------------------

func ValidateCreateRoomStateInput(
	input CreateRoomStateInput,
) error {
	var v validation.Validator

	v.Check(
		!input.RoomID.IsZero(),
		"room_id",
		"is required",
	)

	validateRoomStatus(
		&v,
		input.Status,
	)

	validateOptionalText(
		&v,
		"reason",
		input.Reason,
		maxMaintenanceReasonLength,
	)

	validateRoomBlockingInput(
		&v,
		input.Status,
		input.ExpectedReturnAt,
	)

	return v.Error()
}

func ValidateNewRoomState(
	input NewRoomState,
) error {
	var v validation.Validator

	v.Check(
		!input.ID.IsZero(),
		"id",
		"is required",
	)

	v.Check(
		!input.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!input.RoomID.IsZero(),
		"room_id",
		"is required",
	)

	validateRoomStatus(
		&v,
		input.Status,
	)

	validateOptionalText(
		&v,
		"reason",
		input.Reason,
		maxMaintenanceReasonLength,
	)

	if input.Status.BlocksOccupancy() {
		v.Check(
			input.BlockedAt != nil,
			"blocked_at",
			"is required when maintenance blocks occupancy",
		)
	}

	if input.Status == RoomStatusAvailable {
		v.Check(
			input.BlockedAt == nil,
			"blocked_at",
			"must be empty when room is available",
		)

		v.Check(
			input.ExpectedReturnAt == nil,
			"expected_return_at",
			"must be empty when room is available",
		)
	}

	if input.BlockedAt != nil &&
		input.ExpectedReturnAt != nil {
		v.Check(
			input.ExpectedReturnAt.After(
				*input.BlockedAt,
			),
			"expected_return_at",
			"must be after blocked_at",
		)
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Materialized Room State
// -------------------------------------------------------------------------

func ValidateRoomState(
	state RoomState,
) error {
	var v validation.Validator

	v.Check(
		!state.ID.IsZero(),
		"id",
		"is required",
	)

	v.Check(
		!state.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!state.RoomID.IsZero(),
		"room_id",
		"is required",
	)

	validateRoomStatus(
		&v,
		state.Status,
	)

	validateOptionalText(
		&v,
		"reason",
		state.Reason,
		maxMaintenanceReasonLength,
	)

	if state.Status == RoomStatusAvailable {
		if state.BlockedAt != nil {
			v.Add(
				"blocked_at",
				"must be empty when room is available",
			)
		}

		if state.ExpectedReturnAt != nil {
			v.Add(
				"expected_return_at",
				"must be empty when room is available",
			)
		}
	}

	if state.Status.BlocksOccupancy() &&
		state.BlockedAt == nil {
		v.Add(
			"blocked_at",
			"is required while maintenance blocks occupancy",
		)
	}

	if state.BlockedAt != nil &&
		state.ExpectedReturnAt != nil &&
		!state.ExpectedReturnAt.After(
			*state.BlockedAt,
		) {
		v.Add(
			"expected_return_at",
			"must be after blocked_at",
		)
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Room State Metadata
// -------------------------------------------------------------------------

func ValidateUpdateRoomStateInput(
	input UpdateRoomStateInput,
) error {
	var v validation.Validator

	validateOptionalText(
		&v,
		"reason",
		input.Reason,
		maxMaintenanceReasonLength,
	)

	return v.Error()
}

func ValidateUpdateRoomState(
	input UpdateRoomState,
) error {
	var v validation.Validator

	validateOptionalText(
		&v,
		"reason",
		input.Reason,
		maxMaintenanceReasonLength,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Room Blocking / Restoration
// -------------------------------------------------------------------------

func ValidateBlockRoomInput(
	input BlockRoomInput,
) error {
	var v validation.Validator

	validateRoomStatus(
		&v,
		input.Status,
	)

	if input.Status.Valid() &&
		!input.Status.BlocksOccupancy() {
		v.Add(
			"status",
			"must be OUT_OF_SERVICE or OUT_OF_ORDER",
		)
	}

	validateOptionalText(
		&v,
		"reason",
		input.Reason,
		maxMaintenanceReasonLength,
	)

	return v.Error()
}

func ValidateRestoreRoomInput(
	input RestoreRoomInput,
) error {
	var v validation.Validator

	validateOptionalText(
		&v,
		"reason",
		input.Reason,
		maxMaintenanceReasonLength,
	)

	return v.Error()
}

func validateRoomBlockingInput(
	v *validation.Validator,
	status RoomStatus,
	expectedReturnAt interface{},
) {
	// This helper deliberately handles only status validity here.
	// Timestamp chronology requires the actual blocked timestamp, which is
	// supplied by the service when the state is materialized.
	if status == RoomStatusAvailable &&
		expectedReturnAt != nil {
		v.Add(
			"expected_return_at",
			"must be empty when room is available",
		)
	}
}

// -------------------------------------------------------------------------
// Room Status
// -------------------------------------------------------------------------

func ValidateRoomStatus(
	status RoomStatus,
) error {
	var v validation.Validator

	validateRoomStatus(
		&v,
		status,
	)

	return v.Error()
}

func validateRoomStatus(
	v *validation.Validator,
	status RoomStatus,
) {
	v.Check(
		status.Valid(),
		"status",
		"contains an unsupported value",
	)
}

// -------------------------------------------------------------------------
// Work Order Creation
// -------------------------------------------------------------------------

func ValidateCreateWorkOrderInput(
	input CreateWorkOrderInput,
) error {
	var v validation.Validator

	v.Check(
		!input.RoomID.IsZero(),
		"room_id",
		"is required",
	)

	validatePriority(
		&v,
		input.Priority,
	)

	validateCategory(
		&v,
		input.Category,
	)

	validateTitle(
		&v,
		input.Title,
	)

	validateOptionalText(
		&v,
		"description",
		input.Description,
		maxMaintenanceDescriptionLength,
	)

	validateOptionalIdentifier(
		&v,
		"assigned_to",
		input.AssignedTo,
	)

	validateOptionalIdentifier(
		&v,
		"stay_id",
		input.StayID,
	)

	return v.Error()
}

func ValidateNewWorkOrder(
	input NewWorkOrder,
) error {
	var v validation.Validator

	v.Check(
		!input.ID.IsZero(),
		"id",
		"is required",
	)

	v.Check(
		!input.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!input.RoomID.IsZero(),
		"room_id",
		"is required",
	)

	validateWorkOrderStatus(
		&v,
		input.Status,
	)

	validatePriority(
		&v,
		input.Priority,
	)

	validateCategory(
		&v,
		input.Category,
	)

	validateTitle(
		&v,
		input.Title,
	)

	validateOptionalText(
		&v,
		"description",
		input.Description,
		maxMaintenanceDescriptionLength,
	)

	validateOptionalIdentifier(
		&v,
		"assigned_to",
		input.AssignedTo,
	)

	validateOptionalIdentifier(
		&v,
		"stay_id",
		input.StayID,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Materialized Work Order
// -------------------------------------------------------------------------

func ValidateWorkOrder(
	order WorkOrder,
) error {
	var v validation.Validator

	v.Check(
		!order.ID.IsZero(),
		"id",
		"is required",
	)

	v.Check(
		!order.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!order.RoomID.IsZero(),
		"room_id",
		"is required",
	)

	validateWorkOrderStatus(
		&v,
		order.Status,
	)

	validatePriority(
		&v,
		order.Priority,
	)

	validateCategory(
		&v,
		order.Category,
	)

	validateTitle(
		&v,
		order.Title,
	)

	validateOptionalText(
		&v,
		"description",
		order.Description,
		maxMaintenanceDescriptionLength,
	)

	validateOptionalIdentifier(
		&v,
		"assigned_to",
		order.AssignedTo,
	)

	validateOptionalIdentifier(
		&v,
		"stay_id",
		order.StayID,
	)

	validateWorkOrderLifecycle(
		&v,
		order,
	)

	return v.Error()
}

func validateWorkOrderLifecycle(
	v *validation.Validator,
	order WorkOrder,
) {
	switch order.Status {
	case WorkOrderStatusOpen:
		if order.StartedAt != nil {
			v.Add(
				"started_at",
				"must be empty for an open work order",
			)
		}

		if order.ResolvedAt != nil {
			v.Add(
				"resolved_at",
				"must be empty for an open work order",
			)
		}

		if order.CancelledAt != nil {
			v.Add(
				"cancelled_at",
				"must be empty for an open work order",
			)
		}

	case WorkOrderStatusInProgress:
		if order.StartedAt == nil {
			v.Add(
				"started_at",
				"is required for an in-progress work order",
			)
		}

		if order.ResolvedAt != nil {
			v.Add(
				"resolved_at",
				"must be empty for an in-progress work order",
			)
		}

		if order.CancelledAt != nil {
			v.Add(
				"cancelled_at",
				"must be empty for an in-progress work order",
			)
		}

	case WorkOrderStatusResolved:
		if order.StartedAt == nil {
			v.Add(
				"started_at",
				"is required for a resolved work order",
			)
		}

		if order.ResolvedAt == nil {
			v.Add(
				"resolved_at",
				"is required for a resolved work order",
			)
		}

		if order.CancelledAt != nil {
			v.Add(
				"cancelled_at",
				"must be empty for a resolved work order",
			)
		}

	case WorkOrderStatusCancelled:
		if order.ResolvedAt != nil {
			v.Add(
				"resolved_at",
				"must be empty for a cancelled work order",
			)
		}

		if order.CancelledAt == nil {
			v.Add(
				"cancelled_at",
				"is required for a cancelled work order",
			)
		}
	}

	if order.StartedAt != nil &&
		order.ResolvedAt != nil &&
		order.ResolvedAt.Before(
			*order.StartedAt,
		) {
		v.Add(
			"resolved_at",
			"must not be before started_at",
		)
	}
}

// -------------------------------------------------------------------------
// Work Order Update
// -------------------------------------------------------------------------

func ValidateUpdateWorkOrderInput(
	input UpdateWorkOrderInput,
) error {
	var v validation.Validator

	validatePriority(
		&v,
		input.Priority,
	)

	validateCategory(
		&v,
		input.Category,
	)

	validateTitle(
		&v,
		input.Title,
	)

	validateOptionalText(
		&v,
		"description",
		input.Description,
		maxMaintenanceDescriptionLength,
	)

	validateOptionalIdentifier(
		&v,
		"assigned_to",
		input.AssignedTo,
	)

	return v.Error()
}

func ValidateUpdateWorkOrder(
	input UpdateWorkOrder,
) error {
	var v validation.Validator

	validatePriority(
		&v,
		input.Priority,
	)

	validateCategory(
		&v,
		input.Category,
	)

	validateTitle(
		&v,
		input.Title,
	)

	validateOptionalText(
		&v,
		"description",
		input.Description,
		maxMaintenanceDescriptionLength,
	)

	validateOptionalIdentifier(
		&v,
		"assigned_to",
		input.AssignedTo,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Work Order Transitions
// -------------------------------------------------------------------------

func ValidateStartWorkOrderInput(
	input StartWorkOrderInput,
) error {
	var v validation.Validator

	validateOptionalIdentifier(
		&v,
		"assigned_to",
		input.AssignedTo,
	)

	validateOptionalText(
		&v,
		"description",
		input.Description,
		maxMaintenanceDescriptionLength,
	)

	return v.Error()
}

func ValidateResolveWorkOrderInput(
	input ResolveWorkOrderInput,
) error {
	var v validation.Validator

	validateOptionalText(
		&v,
		"description",
		input.Description,
		maxMaintenanceDescriptionLength,
	)

	return v.Error()
}

func ValidateCancelWorkOrderInput(
	input CancelWorkOrderInput,
) error {
	var v validation.Validator

	validateOptionalText(
		&v,
		"description",
		input.Description,
		maxMaintenanceDescriptionLength,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Work Order Status
// -------------------------------------------------------------------------

func ValidateWorkOrderStatus(
	status WorkOrderStatus,
) error {
	var v validation.Validator

	validateWorkOrderStatus(
		&v,
		status,
	)

	return v.Error()
}

func validateWorkOrderStatus(
	v *validation.Validator,
	status WorkOrderStatus,
) {
	v.Check(
		status.Valid(),
		"status",
		"contains an unsupported value",
	)
}

// -------------------------------------------------------------------------
// Priority
// -------------------------------------------------------------------------

func ValidatePriority(
	priority Priority,
) error {
	var v validation.Validator

	validatePriority(
		&v,
		priority,
	)

	return v.Error()
}

func validatePriority(
	v *validation.Validator,
	priority Priority,
) {
	v.Check(
		priority.Valid(),
		"priority",
		"contains an unsupported value",
	)
}

// -------------------------------------------------------------------------
// Category
// -------------------------------------------------------------------------

func ValidateCategory(
	category Category,
) error {
	var v validation.Validator

	validateCategory(
		&v,
		category,
	)

	return v.Error()
}

func validateCategory(
	v *validation.Validator,
	category Category,
) {
	v.Check(
		category.Valid(),
		"category",
		"contains an unsupported value",
	)
}

// -------------------------------------------------------------------------
// Title
// -------------------------------------------------------------------------

func validateTitle(
	v *validation.Validator,
	value string,
) {
	value = NormalizeTitle(value)

	v.Required(
		"title",
		value,
	)

	if value == "" {
		return
	}

	v.MaxLength(
		"title",
		value,
		maxMaintenanceTitleLength,
	)

	if !utf8.ValidString(value) {
		v.Add(
			"title",
			"must contain valid UTF-8 text",
		)
	}
}

// -------------------------------------------------------------------------
// Room-State Listing
// -------------------------------------------------------------------------

func ValidateRoomStateListFilter(
	filter RoomStateListFilter,
) error {
	var v validation.Validator

	v.Check(
		!filter.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	validateOptionalIdentifier(
		&v,
		"room_id",
		filter.RoomID,
	)

	if filter.Status != nil {
		validateRoomStatus(
			&v,
			*filter.Status,
		)
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Work-Order Listing
// -------------------------------------------------------------------------

func ValidateWorkOrderListFilter(
	filter WorkOrderListFilter,
) error {
	var v validation.Validator

	v.Check(
		!filter.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	validateOptionalIdentifier(
		&v,
		"room_id",
		filter.RoomID,
	)

	validateOptionalIdentifier(
		&v,
		"stay_id",
		filter.StayID,
	)

	validateOptionalIdentifier(
		&v,
		"assigned_to",
		filter.AssignedTo,
	)

	if filter.Status != nil {
		validateWorkOrderStatus(
			&v,
			*filter.Status,
		)
	}

	if filter.Priority != nil {
		validatePriority(
			&v,
			*filter.Priority,
		)
	}

	if filter.Category != nil {
		validateCategory(
			&v,
			*filter.Category,
		)
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Lookup
// -------------------------------------------------------------------------

func ValidateRoomStateLookup(
	propertyID identifiers.ID,
	stateID identifiers.ID,
) error {
	var v validation.Validator

	v.Check(
		!propertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!stateID.IsZero(),
		"state_id",
		"is required",
	)

	return v.Error()
}

func ValidateRoomStateRoomLookup(
	propertyID identifiers.ID,
	roomID identifiers.ID,
) error {
	var v validation.Validator

	v.Check(
		!propertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!roomID.IsZero(),
		"room_id",
		"is required",
	)

	return v.Error()
}

func ValidateWorkOrderLookup(
	propertyID identifiers.ID,
	workOrderID identifiers.ID,
) error {
	var v validation.Validator

	v.Check(
		!propertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!workOrderID.IsZero(),
		"work_order_id",
		"is required",
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Common Helpers
// -------------------------------------------------------------------------

func validateOptionalIdentifier(
	v *validation.Validator,
	field string,
	value *identifiers.ID,
) {
	if value == nil {
		return
	}

	v.Check(
		!value.IsZero(),
		field,
		"must be a valid identifier",
	)
}

func validateOptionalText(
	v *validation.Validator,
	field string,
	value *string,
	maximum int,
) {
	if value == nil {
		return
	}

	normalized := strings.TrimSpace(
		*value,
	)

	if normalized == "" {
		return
	}

	v.MaxLength(
		field,
		normalized,
		maximum,
	)

	if !utf8.ValidString(normalized) {
		v.Add(
			field,
			"must contain valid UTF-8 text",
		)
	}
}
