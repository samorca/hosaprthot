package housekeeping

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/samorca/gcirh/internal/auth"
	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/httpserver"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/logging"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

const maxHousekeepingRequestBodyBytes int64 = 128 * 1024

// Handler exposes housekeeping HTTP operations.
type Handler struct {
	service *Service
	logger  *slog.Logger
}

// HandlerConfig contains Handler dependencies.
type HandlerConfig struct {
	Service *Service
	Logger  *slog.Logger
}

// NewHandler creates the housekeeping HTTP handler.
func NewHandler(
	cfg HandlerConfig,
) (*Handler, error) {
	if cfg.Service == nil {
		return nil, errors.New(
			"housekeeping service must not be nil",
		)
	}

	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}

	return &Handler{
		service: cfg.Service,

		logger: logging.Component(
			logger,
			"housekeeping_handler",
		),
	}, nil
}

// -------------------------------------------------------------------------
// Room State Creation
// -------------------------------------------------------------------------

// CreateRoomState creates housekeeping state for one physical room.
func (h *Handler) CreateRoomState(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := housekeepingPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	var request housekeepingCreateRoomStateRequest

	if err := decodeHousekeepingJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	roomID, err := parseHousekeepingID(
		request.RoomID,
		"room_id",
		"room",
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	status := ParseRoomStatus(
		request.Status,
	)

	if status == "" {
		status = RoomStatusDirty
	}

	state, err := h.service.CreateRoomState(
		r.Context(),
		propertyID,
		CreateRoomStateInput{
			RoomID: roomID,
			Status: status,
			Notes:  request.Notes,
		},
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusCreated,
		state,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Room State Retrieval
// -------------------------------------------------------------------------

func (h *Handler) GetRoomState(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, stateID, ok :=
		housekeepingStateIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	state, err := h.service.GetRoomState(
		r.Context(),
		propertyID,
		stateID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		state,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// GetRoomStateByRoom returns the current housekeeping projection for a
// physical room.
func (h *Handler) GetRoomStateByRoom(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := housekeepingPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	roomID, ok := housekeepingPathID(
		w,
		r,
		"roomID",
		"room",
	)
	if !ok {
		return
	}

	state, err := h.service.GetRoomStateByRoom(
		r.Context(),
		propertyID,
		roomID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		state,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// GetReadiness returns only the cross-domain housekeeping readiness
// projection.
func (h *Handler) GetReadiness(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := housekeepingPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	roomID, ok := housekeepingPathID(
		w,
		r,
		"roomID",
		"room",
	)
	if !ok {
		return
	}

	readiness, err := h.service.GetReadiness(
		r.Context(),
		propertyID,
		roomID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		readiness,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

func (h *Handler) ListRoomStates(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := housekeepingPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	page, err := pagination.ParseQuery(
		r.URL.Query(),
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	filter, err := parseRoomStateListFilter(
		r,
		propertyID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	states, meta, err :=
		h.service.ListRoomStates(
			r.Context(),
			filter,
			page,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSONWithMeta(
		w,
		http.StatusOK,
		states,
		meta,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Room State Metadata
// -------------------------------------------------------------------------

func (h *Handler) UpdateRoomState(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, stateID, ok :=
		housekeepingStateIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request housekeepingNotesRequest

	if err := decodeHousekeepingJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	state, err := h.service.UpdateRoomState(
		r.Context(),
		propertyID,
		stateID,
		UpdateRoomStateInput{
			Notes: request.Notes,
		},
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeRoomState(w, r, state)
}

// -------------------------------------------------------------------------
// Room State Lifecycle
// -------------------------------------------------------------------------

func (h *Handler) MarkRoomDirty(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleRoomStateNotesTransition(
		w,
		r,
		func(
			propertyID identifiers.ID,
			stateID identifiers.ID,
			notes *string,
		) (*RoomState, error) {
			return h.service.MarkRoomDirty(
				r.Context(),
				propertyID,
				stateID,
				MarkDirtyInput{
					Notes: notes,
				},
			)
		},
	)
}

func (h *Handler) StartRoomCleaning(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleRoomStateNotesTransition(
		w,
		r,
		func(
			propertyID identifiers.ID,
			stateID identifiers.ID,
			notes *string,
		) (*RoomState, error) {
			return h.service.StartRoomCleaning(
				r.Context(),
				propertyID,
				stateID,
				StartCleaningInput{
					Notes: notes,
				},
			)
		},
	)
}

func (h *Handler) CompleteRoomCleaning(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, stateID, ok :=
		housekeepingStateIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request housekeepingCompleteCleaningRequest

	if err := decodeHousekeepingJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	state, err :=
		h.service.CompleteRoomCleaning(
			r.Context(),
			propertyID,
			stateID,
			CompleteCleaningInput{
				RequireInspection: request.RequireInspection,

				Notes: request.Notes,
			},
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeRoomState(w, r, state)
}

func (h *Handler) InspectRoom(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, stateID, ok :=
		housekeepingStateIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request housekeepingInspectRequest

	if err := decodeHousekeepingJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	state, err := h.service.InspectRoom(
		r.Context(),
		propertyID,
		stateID,
		InspectRoomInput{
			Passed: request.Passed,
			Notes:  request.Notes,
		},
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeRoomState(w, r, state)
}

func (h *Handler) DeleteRoomState(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, stateID, ok :=
		housekeepingStateIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	if err := h.service.SoftDeleteRoomState(
		r.Context(),
		propertyID,
		stateID,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	httpserver.WriteNoContent(w)
}

// -------------------------------------------------------------------------
// Task Creation
// -------------------------------------------------------------------------

func (h *Handler) CreateTask(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := housekeepingPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	var request housekeepingCreateTaskRequest

	if err := decodeHousekeepingJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input, err := request.input()
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	task, err := h.service.CreateTask(
		r.Context(),
		propertyID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusCreated,
		task,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Task Retrieval
// -------------------------------------------------------------------------

func (h *Handler) GetTask(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, taskID, ok :=
		housekeepingTaskIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	task, err := h.service.GetTask(
		r.Context(),
		propertyID,
		taskID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeTask(w, r, task)
}

func (h *Handler) ListTasks(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.listTasks(w, r, nil)
}

// ListMyTasks returns housekeeping tasks assigned to the authenticated user.
func (h *Handler) ListMyTasks(
	w http.ResponseWriter,
	r *http.Request,
) {
	principal, err := auth.RequirePrincipal(r)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.listTasks(w, r, &principal.UserID)
}

func (h *Handler) listTasks(
	w http.ResponseWriter,
	r *http.Request,
	assignedTo *identifiers.ID,
) {
	propertyID, ok := housekeepingPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	page, err := pagination.ParseQuery(
		r.URL.Query(),
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	filter, err := parseTaskListFilter(
		r,
		propertyID,
		assignedTo,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	tasks, meta, err := h.service.ListTasks(
		r.Context(),
		filter,
		page,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSONWithMeta(
		w,
		http.StatusOK,
		tasks,
		meta,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Task Metadata
// -------------------------------------------------------------------------

func (h *Handler) UpdateTask(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, taskID, ok :=
		housekeepingTaskIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request housekeepingUpdateTaskRequest

	if err := decodeHousekeepingJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input, err := request.input()
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	task, err := h.service.UpdateTask(
		r.Context(),
		propertyID,
		taskID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeTask(w, r, task)
}

// -------------------------------------------------------------------------
// Task Lifecycle
// -------------------------------------------------------------------------

func (h *Handler) StartTask(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, taskID, ok :=
		housekeepingTaskIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request housekeepingStartTaskRequest

	if err := decodeHousekeepingJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input, err := request.input()
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	task, err := h.service.StartTask(
		r.Context(),
		propertyID,
		taskID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeTask(w, r, task)
}

func (h *Handler) CompleteTask(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, taskID, ok :=
		housekeepingTaskIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request housekeepingNotesRequest

	if err := decodeHousekeepingJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	task, err := h.service.CompleteTask(
		r.Context(),
		propertyID,
		taskID,
		CompleteTaskInput{
			Notes: request.Notes,
		},
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeTask(w, r, task)
}

func (h *Handler) CancelTask(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, taskID, ok :=
		housekeepingTaskIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request housekeepingNotesRequest

	if err := decodeHousekeepingJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	task, err := h.service.CancelTask(
		r.Context(),
		propertyID,
		taskID,
		CancelTaskInput{
			Notes: request.Notes,
		},
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeTask(w, r, task)
}

func (h *Handler) DeleteTask(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, taskID, ok :=
		housekeepingTaskIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	if err := h.service.SoftDeleteTask(
		r.Context(),
		propertyID,
		taskID,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	httpserver.WriteNoContent(w)
}

// -------------------------------------------------------------------------
// DTOs
// -------------------------------------------------------------------------

type housekeepingCreateRoomStateRequest struct {
	RoomID string `json:"room_id"`

	Status string `json:"status"`

	Notes *string `json:"notes"`
}

type housekeepingNotesRequest struct {
	Notes *string `json:"notes"`
}

type housekeepingCompleteCleaningRequest struct {
	RequireInspection bool `json:"require_inspection"`

	Notes *string `json:"notes"`
}

type housekeepingInspectRequest struct {
	Passed bool `json:"passed"`

	Notes *string `json:"notes"`
}

type housekeepingCreateTaskRequest struct {
	RoomID string `json:"room_id"`

	TaskType string `json:"task_type"`

	StayID *string `json:"stay_id"`

	AssignedTo *string `json:"assigned_to"`

	Notes *string `json:"notes"`
}

type housekeepingUpdateTaskRequest struct {
	AssignedTo *string `json:"assigned_to"`

	Notes *string `json:"notes"`
}

type housekeepingStartTaskRequest struct {
	AssignedTo *string `json:"assigned_to"`

	Notes *string `json:"notes"`
}

func (r housekeepingCreateTaskRequest) input() (
	CreateTaskInput,
	error,
) {
	roomID, err := parseHousekeepingID(
		r.RoomID,
		"room_id",
		"room",
	)
	if err != nil {
		return CreateTaskInput{}, err
	}

	taskType := ParseTaskType(
		r.TaskType,
	)

	if err := ValidateTaskType(
		taskType,
	); err != nil {
		return CreateTaskInput{}, err
	}

	stayID, err := parseOptionalHousekeepingID(
		r.StayID,
		"stay_id",
		"stay",
	)
	if err != nil {
		return CreateTaskInput{}, err
	}

	assignedTo, err :=
		parseOptionalHousekeepingID(
			r.AssignedTo,
			"assigned_to",
			"assignee",
		)
	if err != nil {
		return CreateTaskInput{}, err
	}

	input := NormalizeCreateTaskInput(
		CreateTaskInput{
			RoomID: roomID,

			Type: taskType,

			StayID: stayID,

			AssignedTo: assignedTo,

			Notes: r.Notes,
		},
	)

	if err := ValidateCreateTaskInput(
		input,
	); err != nil {
		return CreateTaskInput{}, err
	}

	return input, nil
}

func (r housekeepingUpdateTaskRequest) input() (
	UpdateTaskInput,
	error,
) {
	assignedTo, err :=
		parseOptionalHousekeepingID(
			r.AssignedTo,
			"assigned_to",
			"assignee",
		)
	if err != nil {
		return UpdateTaskInput{}, err
	}

	input := NormalizeUpdateTaskInput(
		UpdateTaskInput{
			AssignedTo: assignedTo,

			Notes: r.Notes,
		},
	)

	if err := ValidateUpdateTaskInput(
		input,
	); err != nil {
		return UpdateTaskInput{}, err
	}

	return input, nil
}

func (r housekeepingStartTaskRequest) input() (
	StartTaskInput,
	error,
) {
	assignedTo, err :=
		parseOptionalHousekeepingID(
			r.AssignedTo,
			"assigned_to",
			"assignee",
		)
	if err != nil {
		return StartTaskInput{}, err
	}

	input := NormalizeStartTaskInput(
		StartTaskInput{
			AssignedTo: assignedTo,

			Notes: r.Notes,
		},
	)

	if err := ValidateStartTaskInput(
		input,
	); err != nil {
		return StartTaskInput{}, err
	}

	return input, nil
}

// -------------------------------------------------------------------------
// Room State Filters
// -------------------------------------------------------------------------

func parseRoomStateListFilter(
	r *http.Request,
	propertyID identifiers.ID,
) (RoomStateListFilter, error) {
	query := r.URL.Query()

	filter := RoomStateListFilter{
		PropertyID: propertyID,
	}

	var err error

	filter.RoomID, err =
		parseOptionalHousekeepingQueryID(
			query.Get("room_id"),
			"room_id",
			"room",
		)
	if err != nil {
		return RoomStateListFilter{}, err
	}

	if value := strings.TrimSpace(
		query.Get("status"),
	); value != "" {
		status := ParseRoomStatus(value)

		if err := ValidateRoomStatus(
			status,
		); err != nil {
			return RoomStateListFilter{}, err
		}

		filter.Status = &status
	}

	if value := strings.TrimSpace(
		query.Get("occupancy_ready"),
	); value != "" {
		parsed, parseErr :=
			parseHousekeepingBool(
				value,
				"occupancy_ready",
			)
		if parseErr != nil {
			return RoomStateListFilter{},
				parseErr
		}

		filter.OccupancyReady = &parsed
	}

	filter.IncludeDeleted, err =
		parseHousekeepingOptionalBool(
			query.Get("include_deleted"),
			"include_deleted",
		)
	if err != nil {
		return RoomStateListFilter{}, err
	}

	filter = NormalizeRoomStateListFilter(
		filter,
	)

	if err := ValidateRoomStateListFilter(
		filter,
	); err != nil {
		return RoomStateListFilter{}, err
	}

	return filter, nil
}

// -------------------------------------------------------------------------
// Task Filters
// -------------------------------------------------------------------------

func parseTaskListFilter(
	r *http.Request,
	propertyID identifiers.ID,
	assignedTo *identifiers.ID,
) (TaskListFilter, error) {
	query := r.URL.Query()

	filter := TaskListFilter{
		PropertyID: propertyID,
	}

	var err error

	filter.RoomID, err =
		parseOptionalHousekeepingQueryID(
			query.Get("room_id"),
			"room_id",
			"room",
		)
	if err != nil {
		return TaskListFilter{}, err
	}

	filter.StayID, err =
		parseOptionalHousekeepingQueryID(
			query.Get("stay_id"),
			"stay_id",
			"stay",
		)
	if err != nil {
		return TaskListFilter{}, err
	}

	if assignedTo == nil {
		filter.AssignedTo, err =
			parseOptionalHousekeepingQueryID(
				query.Get("assigned_to"),
				"assigned_to",
				"assignee",
			)
		if err != nil {
			return TaskListFilter{}, err
		}
	} else {
		filter.AssignedTo = assignedTo
	}

	if value := strings.TrimSpace(
		query.Get("status"),
	); value != "" {
		status := ParseTaskStatus(value)

		if err := ValidateTaskStatus(
			status,
		); err != nil {
			return TaskListFilter{}, err
		}

		filter.Status = &status
	}

	if value := strings.TrimSpace(
		query.Get("task_type"),
	); value != "" {
		taskType := ParseTaskType(value)

		if err := ValidateTaskType(
			taskType,
		); err != nil {
			return TaskListFilter{}, err
		}

		filter.Type = &taskType
	}

	filter.IncludeDeleted, err =
		parseHousekeepingOptionalBool(
			query.Get("include_deleted"),
			"include_deleted",
		)
	if err != nil {
		return TaskListFilter{}, err
	}

	filter = NormalizeTaskListFilter(
		filter,
	)

	if err := ValidateTaskListFilter(
		filter,
	); err != nil {
		return TaskListFilter{}, err
	}

	return filter, nil
}

// -------------------------------------------------------------------------
// Identifier Helpers
// -------------------------------------------------------------------------

func housekeepingStateIDsFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (
	identifiers.ID,
	identifiers.ID,
	bool,
) {
	propertyID, ok := housekeepingPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return "", "", false
	}

	stateID, ok := housekeepingPathID(
		w,
		r,
		"stateID",
		"housekeeping state",
	)
	if !ok {
		return "", "", false
	}

	return propertyID, stateID, true
}

func housekeepingTaskIDsFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (
	identifiers.ID,
	identifiers.ID,
	bool,
) {
	propertyID, ok := housekeepingPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return "", "", false
	}

	taskID, ok := housekeepingPathID(
		w,
		r,
		"taskID",
		"housekeeping task",
	)
	if !ok {
		return "", "", false
	}

	return propertyID, taskID, true
}

func housekeepingPathID(
	w http.ResponseWriter,
	r *http.Request,
	pathName string,
	resource string,
) (identifiers.ID, bool) {
	id, err := parseHousekeepingID(
		r.PathValue(pathName),
		pathName,
		resource,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return "", false
	}

	return id, true
}

func parseHousekeepingID(
	value string,
	field string,
	resource string,
) (identifiers.ID, error) {
	id, err := identifiers.Parse(
		strings.TrimSpace(value),
	)
	if err != nil {
		return "", apperrors.InvalidArgument(
			resource + " id is invalid",
		).WithDetails(
			map[string]any{
				field: "must be a valid identifier",
			},
		)
	}

	return id, nil
}

func parseOptionalHousekeepingID(
	value *string,
	field string,
	resource string,
) (*identifiers.ID, error) {
	if value == nil {
		return nil, nil
	}

	normalized := strings.TrimSpace(
		*value,
	)

	if normalized == "" {
		return nil, nil
	}

	id, err := parseHousekeepingID(
		normalized,
		field,
		resource,
	)
	if err != nil {
		return nil, err
	}

	return &id, nil
}

func parseOptionalHousekeepingQueryID(
	value string,
	field string,
	resource string,
) (*identifiers.ID, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return nil, nil
	}

	id, err := parseHousekeepingID(
		value,
		field,
		resource,
	)
	if err != nil {
		return nil, err
	}

	return &id, nil
}

// -------------------------------------------------------------------------
// Boolean Parsing
// -------------------------------------------------------------------------

func parseHousekeepingBool(
	value string,
	field string,
) (bool, error) {
	switch strings.ToLower(
		strings.TrimSpace(value),
	) {
	case "true", "1":
		return true, nil

	case "false", "0":
		return false, nil

	default:
		return false,
			apperrors.InvalidArgument(
				field + " must be a boolean",
			).WithDetails(
				map[string]any{
					field: "must be true or false",
				},
			)
	}
}

func parseHousekeepingOptionalBool(
	value string,
	field string,
) (bool, error) {
	if strings.TrimSpace(value) == "" {
		return false, nil
	}

	return parseHousekeepingBool(
		value,
		field,
	)
}

// -------------------------------------------------------------------------
// JSON
// -------------------------------------------------------------------------

func decodeHousekeepingJSON(
	w http.ResponseWriter,
	r *http.Request,
	destination any,
) error {
	if r == nil || r.Body == nil {
		return apperrors.InvalidArgument(
			"request body is required",
		)
	}

	r.Body = http.MaxBytesReader(
		w,
		r.Body,
		maxHousekeepingRequestBodyBytes,
	)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(
		destination,
	); err != nil {
		var maxBytesErr *http.MaxBytesError

		switch {
		case errors.As(
			err,
			&maxBytesErr,
		):
			return apperrors.InvalidArgument(
				"request body is too large",
			)

		case errors.Is(err, io.EOF):
			return apperrors.InvalidArgument(
				"request body is required",
			)

		default:
			return apperrors.InvalidArgument(
				"request body contains invalid JSON",
			)
		}
	}

	if err := decoder.Decode(
		&struct{}{},
	); !errors.Is(err, io.EOF) {
		return apperrors.InvalidArgument(
			"request body must contain exactly one JSON object",
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Transition Helper
// -------------------------------------------------------------------------

type housekeepingRoomStateNotesTransition func(
	propertyID identifiers.ID,
	stateID identifiers.ID,
	notes *string,
) (*RoomState, error)

func (h *Handler) handleRoomStateNotesTransition(
	w http.ResponseWriter,
	r *http.Request,
	transition housekeepingRoomStateNotesTransition,
) {
	propertyID, stateID, ok :=
		housekeepingStateIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request housekeepingNotesRequest

	if err := decodeHousekeepingJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	state, err := transition(
		propertyID,
		stateID,
		request.Notes,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeRoomState(w, r, state)
}

// -------------------------------------------------------------------------
// Responses
// -------------------------------------------------------------------------

func (h *Handler) writeRoomState(
	w http.ResponseWriter,
	r *http.Request,
	state *RoomState,
) {
	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		state,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

func (h *Handler) writeTask(
	w http.ResponseWriter,
	r *http.Request,
	task *Task,
) {
	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		task,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

func (h *Handler) writeResponseFailure(
	r *http.Request,
	err error,
) {
	h.logger.ErrorContext(
		r.Context(),
		"failed to encode housekeeping response",

		slog.String(
			logging.FieldRequestID,
			httpserver.RequestIDFromRequest(r),
		),

		slog.String(
			logging.FieldMethod,
			r.Method,
		),

		slog.String(
			logging.FieldPath,
			r.URL.Path,
		),

		logging.Error(err),
	)
}
