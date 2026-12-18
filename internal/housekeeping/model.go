package housekeeping

import (
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/platform/identifiers"
)

// -------------------------------------------------------------------------
// Room Housekeeping Status
// -------------------------------------------------------------------------

// RoomStatus represents the current housekeeping state of a physical room.
type RoomStatus string

const (
	RoomStatusClean              RoomStatus = "CLEAN"
	RoomStatusDirty              RoomStatus = "DIRTY"
	RoomStatusCleaning           RoomStatus = "CLEANING"
	RoomStatusInspectionRequired RoomStatus = "INSPECTION_REQUIRED"
)

// Valid reports whether the housekeeping room status is supported.
func (s RoomStatus) Valid() bool {
	switch s {
	case RoomStatusClean,
		RoomStatusDirty,
		RoomStatusCleaning,
		RoomStatusInspectionRequired:
		return true

	default:
		return false
	}
}

// String returns the canonical persistence representation.
func (s RoomStatus) String() string {
	return string(s)
}

// ParseRoomStatus normalizes an externally supplied room status.
func ParseRoomStatus(
	value string,
) RoomStatus {
	return RoomStatus(
		strings.ToUpper(
			strings.TrimSpace(value),
		),
	)
}

// OccupancyReady reports whether housekeeping considers a room ready to
// receive a guest.
//
// Physical-room lifecycle and maintenance availability remain separate
// concerns. CLEAN means housekeeping itself does not block occupancy.
func (s RoomStatus) OccupancyReady() bool {
	return s == RoomStatusClean
}

// CanStartCleaning reports whether cleaning may begin from this state.
func (s RoomStatus) CanStartCleaning() bool {
	return s == RoomStatusDirty
}

// CanCompleteCleaning reports whether active cleaning may be completed.
func (s RoomStatus) CanCompleteCleaning() bool {
	return s == RoomStatusCleaning
}

// CanInspect reports whether the room is waiting for inspection.
func (s RoomStatus) CanInspect() bool {
	return s == RoomStatusInspectionRequired
}

// -------------------------------------------------------------------------
// Current Room State
// -------------------------------------------------------------------------

// RoomState represents the current housekeeping projection for one physical
// room.
//
// There should be one non-deleted state per property/room pair.
type RoomState struct {
	ID identifiers.ID `json:"id"`

	PropertyID identifiers.ID `json:"property_id"`
	RoomID     identifiers.ID `json:"room_id"`

	Status RoomStatus `json:"status"`

	Notes *string `json:"notes,omitempty"`

	StartedAt   *time.Time `json:"started_at,omitempty"`
	CleanedAt   *time.Time `json:"cleaned_at,omitempty"`
	InspectedAt *time.Time `json:"inspected_at,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	DeletedAt *time.Time `json:"-"`
}

// IsDeleted reports whether the current-state record has been soft deleted.
func (s RoomState) IsDeleted() bool {
	return s.DeletedAt != nil
}

// IsClean reports whether housekeeping marks the room clean.
func (s RoomState) IsClean() bool {
	return !s.IsDeleted() &&
		s.Status == RoomStatusClean
}

// IsDirty reports whether the room is waiting for cleaning.
func (s RoomState) IsDirty() bool {
	return !s.IsDeleted() &&
		s.Status == RoomStatusDirty
}

// IsCleaning reports whether cleaning is actively in progress.
func (s RoomState) IsCleaning() bool {
	return !s.IsDeleted() &&
		s.Status == RoomStatusCleaning
}

// RequiresInspection reports whether cleaning has completed and inspection is
// required.
func (s RoomState) RequiresInspection() bool {
	return !s.IsDeleted() &&
		s.Status ==
			RoomStatusInspectionRequired
}

// OccupancyReady reports the housekeeping portion of room readiness.
//
// The stays domain must still combine this with physical-room lifecycle and
// eventually maintenance availability.
func (s RoomState) OccupancyReady() bool {
	return !s.IsDeleted() &&
		s.Status.OccupancyReady()
}

// -------------------------------------------------------------------------
// Room State Creation / Mutation
// -------------------------------------------------------------------------

// NewRoomState contains values required to create a room-state projection.
type NewRoomState struct {
	ID identifiers.ID

	PropertyID identifiers.ID
	RoomID     identifiers.ID

	Status RoomStatus

	Notes *string
}

// CreateRoomStateInput contains caller-supplied room-state creation data.
type CreateRoomStateInput struct {
	RoomID identifiers.ID

	Status RoomStatus

	Notes *string
}

// UpdateRoomState contains mutable persistence values.
//
// Normal housekeeping transitions should use dedicated service operations.
// This type exists for administrative metadata updates.
type UpdateRoomState struct {
	Notes *string
}

// UpdateRoomStateInput contains caller-supplied state metadata updates.
type UpdateRoomStateInput struct {
	Notes *string
}

// MarkDirtyInput contains metadata for making a room dirty.
type MarkDirtyInput struct {
	Notes *string
}

// StartCleaningInput contains metadata for beginning cleaning.
type StartCleaningInput struct {
	Notes *string
}

// CompleteCleaningInput contains metadata for completing cleaning.
//
// RequireInspection controls whether completion transitions to:
//
//	INSPECTION_REQUIRED
//
// or directly to:
//
//	CLEAN
//
// according to property/service policy.
type CompleteCleaningInput struct {
	RequireInspection bool

	Notes *string
}

// InspectRoomInput contains the inspection outcome.
//
// Passing true transitions the room to CLEAN.
// A failed inspection transitions back to DIRTY so corrective work can begin
// again.
type InspectRoomInput struct {
	Passed bool

	Notes *string
}

// -------------------------------------------------------------------------
// Task Status
// -------------------------------------------------------------------------

// TaskStatus represents a housekeeping work item's lifecycle.
type TaskStatus string

const (
	TaskStatusOpen       TaskStatus = "OPEN"
	TaskStatusInProgress TaskStatus = "IN_PROGRESS"
	TaskStatusCompleted  TaskStatus = "COMPLETED"
	TaskStatusCancelled  TaskStatus = "CANCELLED"
)

// Valid reports whether the task status is supported.
func (s TaskStatus) Valid() bool {
	switch s {
	case TaskStatusOpen,
		TaskStatusInProgress,
		TaskStatusCompleted,
		TaskStatusCancelled:
		return true

	default:
		return false
	}
}

// String returns the canonical persistence representation.
func (s TaskStatus) String() string {
	return string(s)
}

// ParseTaskStatus normalizes an externally supplied task status.
func ParseTaskStatus(
	value string,
) TaskStatus {
	return TaskStatus(
		strings.ToUpper(
			strings.TrimSpace(value),
		),
	)
}

// CanStart reports whether work can begin.
func (s TaskStatus) CanStart() bool {
	return s == TaskStatusOpen
}

// CanComplete reports whether the task can be completed.
func (s TaskStatus) CanComplete() bool {
	return s == TaskStatusInProgress
}

// CanCancel reports whether the task is still cancellable.
func (s TaskStatus) CanCancel() bool {
	switch s {
	case TaskStatusOpen,
		TaskStatusInProgress:
		return true

	default:
		return false
	}
}

// IsTerminal reports whether normal task workflow has ended.
func (s TaskStatus) IsTerminal() bool {
	return s == TaskStatusCompleted ||
		s == TaskStatusCancelled
}

// -------------------------------------------------------------------------
// Task Type
// -------------------------------------------------------------------------

// TaskType describes the housekeeping work being performed.
type TaskType string

const (
	TaskTypeTurnover   TaskType = "TURNOVER"
	TaskTypeService    TaskType = "SERVICE"
	TaskTypeDeepClean  TaskType = "DEEP_CLEAN"
	TaskTypeInspection TaskType = "INSPECTION"
)

// Valid reports whether the task type is supported.
func (t TaskType) Valid() bool {
	switch t {
	case TaskTypeTurnover,
		TaskTypeService,
		TaskTypeDeepClean,
		TaskTypeInspection:
		return true

	default:
		return false
	}
}

// String returns the canonical persistence representation.
func (t TaskType) String() string {
	return string(t)
}

// ParseTaskType normalizes an externally supplied task type.
func ParseTaskType(
	value string,
) TaskType {
	return TaskType(
		strings.ToUpper(
			strings.TrimSpace(value),
		),
	)
}

// -------------------------------------------------------------------------
// Housekeeping Task
// -------------------------------------------------------------------------

// Task represents historical/operational housekeeping work for a physical
// room.
//
// RoomState answers "what state is this room in now?"
// Task answers "what work is or was performed?"
type Task struct {
	ID identifiers.ID `json:"id"`

	PropertyID identifiers.ID `json:"property_id"`
	RoomID     identifiers.ID `json:"room_id"`

	Status TaskStatus `json:"status"`
	Type   TaskType   `json:"task_type"`

	// StayID optionally identifies the stay that generated a turnover task.
	StayID *identifiers.ID `json:"stay_id,omitempty"`

	// AssignedTo remains an opaque staff/user identifier until the staff
	// ownership model is finalized.
	AssignedTo *identifiers.ID `json:"assigned_to,omitempty"`

	Notes *string `json:"notes,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	StartedAt   *time.Time `json:"started_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	CancelledAt *time.Time `json:"cancelled_at,omitempty"`

	DeletedAt *time.Time `json:"-"`
}

// IsOpen reports whether the task is waiting to begin.
func (t Task) IsOpen() bool {
	return !t.IsDeleted() &&
		t.Status == TaskStatusOpen
}

// IsInProgress reports whether housekeeping work is underway.
func (t Task) IsInProgress() bool {
	return !t.IsDeleted() &&
		t.Status == TaskStatusInProgress
}

// IsCompleted reports whether the task completed successfully.
func (t Task) IsCompleted() bool {
	return t.Status == TaskStatusCompleted &&
		t.CompletedAt != nil
}

// IsCancelled reports whether the task was cancelled.
func (t Task) IsCancelled() bool {
	return t.Status == TaskStatusCancelled &&
		t.CancelledAt != nil
}

// IsDeleted reports whether the task is administratively soft deleted.
func (t Task) IsDeleted() bool {
	return t.DeletedAt != nil
}

// -------------------------------------------------------------------------
// Task Creation / Updates
// -------------------------------------------------------------------------

// NewTask contains fully materialized values required to create a task.
type NewTask struct {
	ID identifiers.ID

	PropertyID identifiers.ID
	RoomID     identifiers.ID

	Status TaskStatus
	Type   TaskType

	StayID *identifiers.ID

	AssignedTo *identifiers.ID

	Notes *string
}

// CreateTaskInput contains caller-supplied task data.
type CreateTaskInput struct {
	RoomID identifiers.ID

	Type TaskType

	StayID *identifiers.ID

	AssignedTo *identifiers.ID

	Notes *string
}

// UpdateTask contains mutable task metadata.
//
// Lifecycle transitions remain dedicated operations.
type UpdateTask struct {
	AssignedTo *identifiers.ID

	Notes *string
}

// UpdateTaskInput contains caller-supplied mutable task metadata.
type UpdateTaskInput struct {
	AssignedTo *identifiers.ID

	Notes *string
}

// StartTaskInput contains optional metadata applied when work starts.
type StartTaskInput struct {
	AssignedTo *identifiers.ID

	Notes *string
}

// CompleteTaskInput contains optional completion notes.
type CompleteTaskInput struct {
	Notes *string
}

// CancelTaskInput contains optional cancellation notes.
type CancelTaskInput struct {
	Notes *string
}

// -------------------------------------------------------------------------
// Filters
// -------------------------------------------------------------------------

// RoomStateListFilter controls current-state directory queries.
type RoomStateListFilter struct {
	PropertyID identifiers.ID

	RoomID *identifiers.ID

	Status *RoomStatus

	OccupancyReady *bool

	IncludeDeleted bool
}

// TaskListFilter controls housekeeping task queries.
type TaskListFilter struct {
	PropertyID identifiers.ID

	RoomID *identifiers.ID
	StayID *identifiers.ID

	AssignedTo *identifiers.ID

	Status *TaskStatus
	Type   *TaskType

	IncludeDeleted bool
}

// -------------------------------------------------------------------------
// Readiness Projection
// -------------------------------------------------------------------------

// Readiness is the small cross-domain representation required by stays.
//
// It intentionally exposes no task history or internal housekeeping notes.
type Readiness struct {
	PropertyID identifiers.ID `json:"property_id"`
	RoomID     identifiers.ID `json:"room_id"`

	Status RoomStatus `json:"status"`

	OccupancyReady bool `json:"occupancy_ready"`
}

// Readiness returns the current cross-domain housekeeping projection.
func (s RoomState) Readiness() Readiness {
	return Readiness{
		PropertyID: s.PropertyID,
		RoomID:     s.RoomID,

		Status: s.Status,

		OccupancyReady: s.OccupancyReady(),
	}
}

// -------------------------------------------------------------------------
// Normalization
// -------------------------------------------------------------------------

// NormalizeOptionalString trims an optional string and converts blank values
// to nil.
func NormalizeOptionalString(
	value *string,
) *string {
	if value == nil {
		return nil
	}

	normalized := strings.TrimSpace(
		*value,
	)

	if normalized == "" {
		return nil
	}

	return &normalized
}

// NormalizeCreateRoomStateInput returns canonical room-state creation values.
func NormalizeCreateRoomStateInput(
	input CreateRoomStateInput,
) CreateRoomStateInput {
	input.Notes = NormalizeOptionalString(
		input.Notes,
	)

	return input
}

// NormalizeUpdateRoomStateInput returns canonical state metadata.
func NormalizeUpdateRoomStateInput(
	input UpdateRoomStateInput,
) UpdateRoomStateInput {
	input.Notes = NormalizeOptionalString(
		input.Notes,
	)

	return input
}

// NormalizeCreateTaskInput returns canonical task creation values.
func NormalizeCreateTaskInput(
	input CreateTaskInput,
) CreateTaskInput {
	input.StayID = cloneIdentifierPointer(
		input.StayID,
	)

	input.AssignedTo =
		cloneIdentifierPointer(
			input.AssignedTo,
		)

	input.Notes = NormalizeOptionalString(
		input.Notes,
	)

	return input
}

// NormalizeUpdateTaskInput returns canonical task update values.
func NormalizeUpdateTaskInput(
	input UpdateTaskInput,
) UpdateTaskInput {
	input.AssignedTo =
		cloneIdentifierPointer(
			input.AssignedTo,
		)

	input.Notes = NormalizeOptionalString(
		input.Notes,
	)

	return input
}

// NormalizeStartTaskInput returns canonical task-start values.
func NormalizeStartTaskInput(
	input StartTaskInput,
) StartTaskInput {
	input.AssignedTo =
		cloneIdentifierPointer(
			input.AssignedTo,
		)

	input.Notes = NormalizeOptionalString(
		input.Notes,
	)

	return input
}

// NormalizeCompleteTaskInput returns canonical completion values.
func NormalizeCompleteTaskInput(
	input CompleteTaskInput,
) CompleteTaskInput {
	input.Notes = NormalizeOptionalString(
		input.Notes,
	)

	return input
}

// NormalizeCancelTaskInput returns canonical cancellation values.
func NormalizeCancelTaskInput(
	input CancelTaskInput,
) CancelTaskInput {
	input.Notes = NormalizeOptionalString(
		input.Notes,
	)

	return input
}

// NormalizeRoomStateListFilter returns canonical room-state filters.
func NormalizeRoomStateListFilter(
	filter RoomStateListFilter,
) RoomStateListFilter {
	filter.RoomID = cloneIdentifierPointer(
		filter.RoomID,
	)

	filter.Status = cloneRoomStatusPointer(
		filter.Status,
	)

	if filter.OccupancyReady != nil {
		value := *filter.OccupancyReady
		filter.OccupancyReady = &value
	}

	return filter
}

// NormalizeTaskListFilter returns canonical task filters.
func NormalizeTaskListFilter(
	filter TaskListFilter,
) TaskListFilter {
	filter.RoomID = cloneIdentifierPointer(
		filter.RoomID,
	)

	filter.StayID = cloneIdentifierPointer(
		filter.StayID,
	)

	filter.AssignedTo =
		cloneIdentifierPointer(
			filter.AssignedTo,
		)

	filter.Status = cloneTaskStatusPointer(
		filter.Status,
	)

	filter.Type = cloneTaskTypePointer(
		filter.Type,
	)

	return filter
}

// -------------------------------------------------------------------------
// Defensive Copy Helpers
// -------------------------------------------------------------------------

func cloneStringPointer(
	value *string,
) *string {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}

func cloneTimePointer(
	value *time.Time,
) *time.Time {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}

func cloneIdentifierPointer(
	value *identifiers.ID,
) *identifiers.ID {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}

func cloneRoomStatusPointer(
	value *RoomStatus,
) *RoomStatus {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}

func cloneTaskStatusPointer(
	value *TaskStatus,
) *TaskStatus {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}

func cloneTaskTypePointer(
	value *TaskType,
) *TaskType {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}
