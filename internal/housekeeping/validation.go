package housekeeping

import (
	"strings"
	"unicode/utf8"

	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/validation"
)

const (
	maxHousekeepingNotesLength = 10000
)

// -------------------------------------------------------------------------
// Room State Creation
// -------------------------------------------------------------------------

// ValidateCreateRoomStateInput validates caller-supplied room-state data.
//
// Room existence and property ownership belong to the service layer.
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
		"notes",
		input.Notes,
		maxHousekeepingNotesLength,
	)

	return v.Error()
}

// ValidateNewRoomState validates a fully materialized room-state record.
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
		"notes",
		input.Notes,
		maxHousekeepingNotesLength,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Materialized Room State
// -------------------------------------------------------------------------

// ValidateRoomState validates a persisted/current housekeeping room state.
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
		"notes",
		state.Notes,
		maxHousekeepingNotesLength,
	)

	validateRoomStateLifecycle(
		&v,
		state,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Room State Metadata Update
// -------------------------------------------------------------------------

func ValidateUpdateRoomStateInput(
	input UpdateRoomStateInput,
) error {
	var v validation.Validator

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxHousekeepingNotesLength,
	)

	return v.Error()
}

func ValidateUpdateRoomState(
	input UpdateRoomState,
) error {
	var v validation.Validator

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxHousekeepingNotesLength,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Room Status
// -------------------------------------------------------------------------

// ValidateRoomStatus validates a housekeeping room status.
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

func validateRoomStateLifecycle(
	v *validation.Validator,
	state RoomState,
) {
	switch state.Status {
	case RoomStatusClean:
		// The migration requires CLEAN state to have a successful inspection
		// timestamp.
		if state.InspectedAt == nil {
			v.Add(
				"inspected_at",
				"is required when room status is CLEAN",
			)
		}

	case RoomStatusDirty:
		// Dirty is the neutral state for upcoming work. Previous lifecycle
		// timestamps may remain as historical markers.

	case RoomStatusCleaning:
		if state.StartedAt == nil {
			v.Add(
				"started_at",
				"is required when room status is CLEANING",
			)
		}

	case RoomStatusInspectionRequired:
		if state.CleanedAt == nil {
			v.Add(
				"cleaned_at",
				"is required when inspection is required",
			)
		}
	}
}

// -------------------------------------------------------------------------
// Room Transitions
// -------------------------------------------------------------------------

func ValidateMarkDirtyInput(
	input MarkDirtyInput,
) error {
	var v validation.Validator

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxHousekeepingNotesLength,
	)

	return v.Error()
}

func ValidateStartCleaningInput(
	input StartCleaningInput,
) error {
	var v validation.Validator

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxHousekeepingNotesLength,
	)

	return v.Error()
}

func ValidateCompleteCleaningInput(
	input CompleteCleaningInput,
) error {
	var v validation.Validator

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxHousekeepingNotesLength,
	)

	return v.Error()
}

func ValidateInspectRoomInput(
	input InspectRoomInput,
) error {
	var v validation.Validator

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxHousekeepingNotesLength,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Task Creation
// -------------------------------------------------------------------------

// ValidateCreateTaskInput validates caller-supplied task creation data.
func ValidateCreateTaskInput(
	input CreateTaskInput,
) error {
	var v validation.Validator

	v.Check(
		!input.RoomID.IsZero(),
		"room_id",
		"is required",
	)

	validateTaskType(
		&v,
		input.Type,
	)

	validateOptionalIdentifier(
		&v,
		"stay_id",
		input.StayID,
	)

	validateOptionalIdentifier(
		&v,
		"assigned_to",
		input.AssignedTo,
	)

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxHousekeepingNotesLength,
	)

	if input.Type == TaskTypeTurnover &&
		input.StayID == nil {
		v.Add(
			"stay_id",
			"is required for a turnover task",
		)
	}

	return v.Error()
}

// ValidateNewTask validates a fully prepared task before persistence.
func ValidateNewTask(
	input NewTask,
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

	validateTaskStatus(
		&v,
		input.Status,
	)

	validateTaskType(
		&v,
		input.Type,
	)

	validateOptionalIdentifier(
		&v,
		"stay_id",
		input.StayID,
	)

	validateOptionalIdentifier(
		&v,
		"assigned_to",
		input.AssignedTo,
	)

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxHousekeepingNotesLength,
	)

	if input.Type == TaskTypeTurnover &&
		input.StayID == nil {
		v.Add(
			"stay_id",
			"is required for a turnover task",
		)
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Materialized Task
// -------------------------------------------------------------------------

// ValidateTask validates one fully materialized housekeeping task.
func ValidateTask(
	task Task,
) error {
	var v validation.Validator

	v.Check(
		!task.ID.IsZero(),
		"id",
		"is required",
	)

	v.Check(
		!task.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!task.RoomID.IsZero(),
		"room_id",
		"is required",
	)

	validateTaskStatus(
		&v,
		task.Status,
	)

	validateTaskType(
		&v,
		task.Type,
	)

	validateOptionalIdentifier(
		&v,
		"stay_id",
		task.StayID,
	)

	validateOptionalIdentifier(
		&v,
		"assigned_to",
		task.AssignedTo,
	)

	validateOptionalText(
		&v,
		"notes",
		task.Notes,
		maxHousekeepingNotesLength,
	)

	if task.Type == TaskTypeTurnover &&
		task.StayID == nil {
		v.Add(
			"stay_id",
			"is required for a turnover task",
		)
	}

	validateTaskLifecycle(
		&v,
		task,
	)

	return v.Error()
}

func validateTaskLifecycle(
	v *validation.Validator,
	task Task,
) {
	switch task.Status {
	case TaskStatusOpen:
		if task.StartedAt != nil {
			v.Add(
				"started_at",
				"must be empty for an open task",
			)
		}

		if task.CompletedAt != nil {
			v.Add(
				"completed_at",
				"must be empty for an open task",
			)
		}

		if task.CancelledAt != nil {
			v.Add(
				"cancelled_at",
				"must be empty for an open task",
			)
		}

	case TaskStatusInProgress:
		if task.StartedAt == nil {
			v.Add(
				"started_at",
				"is required for an in-progress task",
			)
		}

		if task.CompletedAt != nil {
			v.Add(
				"completed_at",
				"must be empty for an in-progress task",
			)
		}

		if task.CancelledAt != nil {
			v.Add(
				"cancelled_at",
				"must be empty for an in-progress task",
			)
		}

	case TaskStatusCompleted:
		if task.StartedAt == nil {
			v.Add(
				"started_at",
				"is required for a completed task",
			)
		}

		if task.CompletedAt == nil {
			v.Add(
				"completed_at",
				"is required for a completed task",
			)
		}

		if task.CancelledAt != nil {
			v.Add(
				"cancelled_at",
				"must be empty for a completed task",
			)
		}

	case TaskStatusCancelled:
		if task.CancelledAt == nil {
			v.Add(
				"cancelled_at",
				"is required for a cancelled task",
			)
		}

		if task.CompletedAt != nil {
			v.Add(
				"completed_at",
				"must be empty for a cancelled task",
			)
		}
	}

	if task.StartedAt != nil &&
		task.CompletedAt != nil &&
		task.CompletedAt.Before(
			*task.StartedAt,
		) {
		v.Add(
			"completed_at",
			"must not be before started_at",
		)
	}
}

// -------------------------------------------------------------------------
// Task Metadata
// -------------------------------------------------------------------------

func ValidateUpdateTaskInput(
	input UpdateTaskInput,
) error {
	var v validation.Validator

	validateOptionalIdentifier(
		&v,
		"assigned_to",
		input.AssignedTo,
	)

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxHousekeepingNotesLength,
	)

	return v.Error()
}

func ValidateUpdateTask(
	input UpdateTask,
) error {
	var v validation.Validator

	validateOptionalIdentifier(
		&v,
		"assigned_to",
		input.AssignedTo,
	)

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxHousekeepingNotesLength,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Task Transitions
// -------------------------------------------------------------------------

func ValidateStartTaskInput(
	input StartTaskInput,
) error {
	var v validation.Validator

	validateOptionalIdentifier(
		&v,
		"assigned_to",
		input.AssignedTo,
	)

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxHousekeepingNotesLength,
	)

	return v.Error()
}

func ValidateCompleteTaskInput(
	input CompleteTaskInput,
) error {
	var v validation.Validator

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxHousekeepingNotesLength,
	)

	return v.Error()
}

func ValidateCancelTaskInput(
	input CancelTaskInput,
) error {
	var v validation.Validator

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxHousekeepingNotesLength,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Task Status / Type
// -------------------------------------------------------------------------

func ValidateTaskStatus(
	status TaskStatus,
) error {
	var v validation.Validator

	validateTaskStatus(
		&v,
		status,
	)

	return v.Error()
}

func validateTaskStatus(
	v *validation.Validator,
	status TaskStatus,
) {
	v.Check(
		status.Valid(),
		"status",
		"contains an unsupported value",
	)
}

func ValidateTaskType(
	taskType TaskType,
) error {
	var v validation.Validator

	validateTaskType(
		&v,
		taskType,
	)

	return v.Error()
}

func validateTaskType(
	v *validation.Validator,
	taskType TaskType,
) {
	v.Check(
		taskType.Valid(),
		"task_type",
		"contains an unsupported value",
	)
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
// Task Listing
// -------------------------------------------------------------------------

func ValidateTaskListFilter(
	filter TaskListFilter,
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
		validateTaskStatus(
			&v,
			*filter.Status,
		)
	}

	if filter.Type != nil {
		validateTaskType(
			&v,
			*filter.Type,
		)
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Property-Scoped Lookup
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

func ValidateTaskLookup(
	propertyID identifiers.ID,
	taskID identifiers.ID,
) error {
	var v validation.Validator

	v.Check(
		!propertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!taskID.IsZero(),
		"task_id",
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
