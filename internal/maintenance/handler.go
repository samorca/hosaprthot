package maintenance

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/httpserver"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/logging"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

const (
	maxMaintenanceRequestBodyBytes int64 = 128 * 1024
)

// Handler exposes maintenance-domain HTTP operations.
type Handler struct {
	service *Service
	logger  *slog.Logger
}

// HandlerConfig contains dependencies required by Handler.
type HandlerConfig struct {
	Service *Service
	Logger  *slog.Logger
}

// NewHandler creates the maintenance HTTP handler.
func NewHandler(
	cfg HandlerConfig,
) (*Handler, error) {
	if cfg.Service == nil {
		return nil, errors.New(
			"maintenance service must not be nil",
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
			"maintenance_handler",
		),
	}, nil
}

// -------------------------------------------------------------------------
// Room State Creation
// -------------------------------------------------------------------------

func (h *Handler) CreateRoomState(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := maintenancePathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	var request maintenanceCreateRoomStateRequest

	if err := decodeMaintenanceJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	roomID, err := parseMaintenanceID(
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
		status = RoomStatusAvailable
	}

	expectedReturnAt, err :=
		parseOptionalMaintenanceTime(
			request.ExpectedReturnAt,
			"expected_return_at",
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	state, err := h.service.CreateRoomState(
		r.Context(),
		propertyID,
		CreateRoomStateInput{
			RoomID: roomID,

			Status: status,

			Reason: request.Reason,

			ExpectedReturnAt: expectedReturnAt,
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
		maintenanceStateIDsFromRequest(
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

	h.writeRoomState(w, r, state)
}

func (h *Handler) GetRoomStateByRoom(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := maintenancePathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	roomID, ok := maintenancePathID(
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

	h.writeRoomState(w, r, state)
}

// GetReadiness returns only the narrow cross-domain maintenance readiness
// projection.
func (h *Handler) GetReadiness(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := maintenancePathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	roomID, ok := maintenancePathID(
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
	propertyID, ok := maintenancePathID(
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

	filter, err :=
		parseMaintenanceRoomStateFilter(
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
		maintenanceStateIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request maintenanceUpdateRoomStateRequest

	if err := decodeMaintenanceJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	expectedReturnAt, err :=
		parseOptionalMaintenanceTime(
			request.ExpectedReturnAt,
			"expected_return_at",
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	state, err := h.service.UpdateRoomState(
		r.Context(),
		propertyID,
		stateID,
		UpdateRoomStateInput{
			Reason: request.Reason,

			ExpectedReturnAt: expectedReturnAt,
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

func (h *Handler) BlockRoom(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, stateID, ok :=
		maintenanceStateIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request maintenanceBlockRoomRequest

	if err := decodeMaintenanceJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	status := ParseRoomStatus(
		request.Status,
	)

	expectedReturnAt, err :=
		parseOptionalMaintenanceTime(
			request.ExpectedReturnAt,
			"expected_return_at",
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	state, err := h.service.BlockRoom(
		r.Context(),
		propertyID,
		stateID,
		BlockRoomInput{
			Status: status,

			Reason: request.Reason,

			ExpectedReturnAt: expectedReturnAt,
		},
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeRoomState(w, r, state)
}

func (h *Handler) RestoreRoom(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, stateID, ok :=
		maintenanceStateIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request maintenanceRestoreRoomRequest

	if err := decodeMaintenanceJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	state, err := h.service.RestoreRoom(
		r.Context(),
		propertyID,
		stateID,
		RestoreRoomInput{
			Reason: request.Reason,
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
		maintenanceStateIDsFromRequest(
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
// Work Order Creation
// -------------------------------------------------------------------------

func (h *Handler) CreateWorkOrder(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := maintenancePathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	var request maintenanceCreateWorkOrderRequest

	if err := decodeMaintenanceJSON(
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

	order, err := h.service.CreateWorkOrder(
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
		order,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Work Order Retrieval
// -------------------------------------------------------------------------

func (h *Handler) GetWorkOrder(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, workOrderID, ok :=
		maintenanceWorkOrderIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	order, err := h.service.GetWorkOrder(
		r.Context(),
		propertyID,
		workOrderID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeWorkOrder(w, r, order)
}

func (h *Handler) ListWorkOrders(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := maintenancePathID(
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

	filter, err :=
		parseMaintenanceWorkOrderFilter(
			r,
			propertyID,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	orders, meta, err :=
		h.service.ListWorkOrders(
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
		orders,
		meta,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Work Order Update
// -------------------------------------------------------------------------

func (h *Handler) UpdateWorkOrder(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, workOrderID, ok :=
		maintenanceWorkOrderIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request maintenanceUpdateWorkOrderRequest

	if err := decodeMaintenanceJSON(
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

	order, err := h.service.UpdateWorkOrder(
		r.Context(),
		propertyID,
		workOrderID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeWorkOrder(w, r, order)
}

// -------------------------------------------------------------------------
// Work Order Lifecycle
// -------------------------------------------------------------------------

func (h *Handler) StartWorkOrder(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, workOrderID, ok :=
		maintenanceWorkOrderIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request maintenanceStartWorkOrderRequest

	if err := decodeMaintenanceJSON(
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

	order, err := h.service.StartWorkOrder(
		r.Context(),
		propertyID,
		workOrderID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeWorkOrder(w, r, order)
}

func (h *Handler) ResolveWorkOrder(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, workOrderID, ok :=
		maintenanceWorkOrderIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request maintenanceResolveWorkOrderRequest

	if err := decodeMaintenanceJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	order, err := h.service.ResolveWorkOrder(
		r.Context(),
		propertyID,
		workOrderID,
		ResolveWorkOrderInput{
			Description: request.Description,

			RestoreRoom: request.RestoreRoom,
		},
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeWorkOrder(w, r, order)
}

func (h *Handler) CancelWorkOrder(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, workOrderID, ok :=
		maintenanceWorkOrderIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request maintenanceCancelWorkOrderRequest

	if err := decodeMaintenanceJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	order, err := h.service.CancelWorkOrder(
		r.Context(),
		propertyID,
		workOrderID,
		CancelWorkOrderInput{
			Description: request.Description,
		},
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeWorkOrder(w, r, order)
}

func (h *Handler) DeleteWorkOrder(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, workOrderID, ok :=
		maintenanceWorkOrderIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	if err := h.service.SoftDeleteWorkOrder(
		r.Context(),
		propertyID,
		workOrderID,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	httpserver.WriteNoContent(w)
}

// -------------------------------------------------------------------------
// Request DTOs
// -------------------------------------------------------------------------

type maintenanceCreateRoomStateRequest struct {
	RoomID string `json:"room_id"`

	Status string `json:"status"`

	Reason *string `json:"reason"`

	ExpectedReturnAt *string `json:"expected_return_at"`
}

type maintenanceUpdateRoomStateRequest struct {
	Reason *string `json:"reason"`

	ExpectedReturnAt *string `json:"expected_return_at"`
}

type maintenanceBlockRoomRequest struct {
	Status string `json:"status"`

	Reason *string `json:"reason"`

	ExpectedReturnAt *string `json:"expected_return_at"`
}

type maintenanceRestoreRoomRequest struct {
	Reason *string `json:"reason"`
}

type maintenanceCreateWorkOrderRequest struct {
	RoomID string `json:"room_id"`

	Priority string `json:"priority"`
	Category string `json:"category"`

	Title string `json:"title"`

	Description *string `json:"description"`

	BlocksOccupancy bool `json:"blocks_occupancy"`

	AssignedTo *string `json:"assigned_to"`
	StayID     *string `json:"stay_id"`
}

type maintenanceUpdateWorkOrderRequest struct {
	Priority string `json:"priority"`
	Category string `json:"category"`

	Title string `json:"title"`

	Description *string `json:"description"`

	BlocksOccupancy bool `json:"blocks_occupancy"`

	AssignedTo *string `json:"assigned_to"`
}

type maintenanceStartWorkOrderRequest struct {
	AssignedTo *string `json:"assigned_to"`

	Description *string `json:"description"`
}

type maintenanceResolveWorkOrderRequest struct {
	Description *string `json:"description"`

	RestoreRoom bool `json:"restore_room"`
}

type maintenanceCancelWorkOrderRequest struct {
	Description *string `json:"description"`
}

// -------------------------------------------------------------------------
// Request Conversion
// -------------------------------------------------------------------------

func (r maintenanceCreateWorkOrderRequest) input() (
	CreateWorkOrderInput,
	error,
) {
	roomID, err := parseMaintenanceID(
		r.RoomID,
		"room_id",
		"room",
	)
	if err != nil {
		return CreateWorkOrderInput{}, err
	}

	priority := ParsePriority(r.Priority)
	if priority == "" {
		priority = PriorityNormal
	}

	category := ParseCategory(r.Category)
	if category == "" {
		category = CategoryGeneral
	}

	assignedTo, err :=
		parseOptionalMaintenanceID(
			r.AssignedTo,
			"assigned_to",
			"assignee",
		)
	if err != nil {
		return CreateWorkOrderInput{}, err
	}

	stayID, err :=
		parseOptionalMaintenanceID(
			r.StayID,
			"stay_id",
			"stay",
		)
	if err != nil {
		return CreateWorkOrderInput{}, err
	}

	input := NormalizeCreateWorkOrderInput(
		CreateWorkOrderInput{
			RoomID: roomID,

			Priority: priority,
			Category: category,

			Title: r.Title,

			Description: r.Description,

			BlocksOccupancy: r.BlocksOccupancy,

			AssignedTo: assignedTo,

			StayID: stayID,
		},
	)

	if err := ValidateCreateWorkOrderInput(
		input,
	); err != nil {
		return CreateWorkOrderInput{}, err
	}

	return input, nil
}

func (r maintenanceUpdateWorkOrderRequest) input() (
	UpdateWorkOrderInput,
	error,
) {
	priority := ParsePriority(r.Priority)
	category := ParseCategory(r.Category)

	assignedTo, err :=
		parseOptionalMaintenanceID(
			r.AssignedTo,
			"assigned_to",
			"assignee",
		)
	if err != nil {
		return UpdateWorkOrderInput{}, err
	}

	input := NormalizeUpdateWorkOrderInput(
		UpdateWorkOrderInput{
			Priority: priority,
			Category: category,

			Title: r.Title,

			Description: r.Description,

			BlocksOccupancy: r.BlocksOccupancy,

			AssignedTo: assignedTo,
		},
	)

	if err := ValidateUpdateWorkOrderInput(
		input,
	); err != nil {
		return UpdateWorkOrderInput{}, err
	}

	return input, nil
}

func (r maintenanceStartWorkOrderRequest) input() (
	StartWorkOrderInput,
	error,
) {
	assignedTo, err :=
		parseOptionalMaintenanceID(
			r.AssignedTo,
			"assigned_to",
			"assignee",
		)
	if err != nil {
		return StartWorkOrderInput{}, err
	}

	input := NormalizeStartWorkOrderInput(
		StartWorkOrderInput{
			AssignedTo: assignedTo,

			Description: r.Description,
		},
	)

	if err := ValidateStartWorkOrderInput(
		input,
	); err != nil {
		return StartWorkOrderInput{}, err
	}

	return input, nil
}

// -------------------------------------------------------------------------
// Room State Filters
// -------------------------------------------------------------------------

func parseMaintenanceRoomStateFilter(
	r *http.Request,
	propertyID identifiers.ID,
) (RoomStateListFilter, error) {
	query := r.URL.Query()

	filter := RoomStateListFilter{
		PropertyID: propertyID,
	}

	var err error

	filter.RoomID, err =
		parseOptionalMaintenanceQueryID(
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
			parseMaintenanceBool(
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
		parseMaintenanceOptionalBool(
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
// Work Order Filters
// -------------------------------------------------------------------------

func parseMaintenanceWorkOrderFilter(
	r *http.Request,
	propertyID identifiers.ID,
) (WorkOrderListFilter, error) {
	query := r.URL.Query()

	filter := WorkOrderListFilter{
		PropertyID: propertyID,
	}

	var err error

	filter.RoomID, err =
		parseOptionalMaintenanceQueryID(
			query.Get("room_id"),
			"room_id",
			"room",
		)
	if err != nil {
		return WorkOrderListFilter{}, err
	}

	filter.StayID, err =
		parseOptionalMaintenanceQueryID(
			query.Get("stay_id"),
			"stay_id",
			"stay",
		)
	if err != nil {
		return WorkOrderListFilter{}, err
	}

	filter.AssignedTo, err =
		parseOptionalMaintenanceQueryID(
			query.Get("assigned_to"),
			"assigned_to",
			"assignee",
		)
	if err != nil {
		return WorkOrderListFilter{}, err
	}

	if value := strings.TrimSpace(
		query.Get("status"),
	); value != "" {
		status := ParseWorkOrderStatus(value)

		if err := ValidateWorkOrderStatus(
			status,
		); err != nil {
			return WorkOrderListFilter{}, err
		}

		filter.Status = &status
	}

	if value := strings.TrimSpace(
		query.Get("priority"),
	); value != "" {
		priority := ParsePriority(value)

		if err := ValidatePriority(
			priority,
		); err != nil {
			return WorkOrderListFilter{}, err
		}

		filter.Priority = &priority
	}

	if value := strings.TrimSpace(
		query.Get("category"),
	); value != "" {
		category := ParseCategory(value)

		if err := ValidateCategory(
			category,
		); err != nil {
			return WorkOrderListFilter{}, err
		}

		filter.Category = &category
	}

	if value := strings.TrimSpace(
		query.Get("blocks_occupancy"),
	); value != "" {
		parsed, parseErr :=
			parseMaintenanceBool(
				value,
				"blocks_occupancy",
			)
		if parseErr != nil {
			return WorkOrderListFilter{},
				parseErr
		}

		filter.BlocksOccupancy = &parsed
	}

	filter.IncludeDeleted, err =
		parseMaintenanceOptionalBool(
			query.Get("include_deleted"),
			"include_deleted",
		)
	if err != nil {
		return WorkOrderListFilter{}, err
	}

	filter = NormalizeWorkOrderListFilter(
		filter,
	)

	if err := ValidateWorkOrderListFilter(
		filter,
	); err != nil {
		return WorkOrderListFilter{}, err
	}

	return filter, nil
}

// -------------------------------------------------------------------------
// Identifier Helpers
// -------------------------------------------------------------------------

func maintenanceStateIDsFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (
	identifiers.ID,
	identifiers.ID,
	bool,
) {
	propertyID, ok := maintenancePathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return "", "", false
	}

	stateID, ok := maintenancePathID(
		w,
		r,
		"stateID",
		"maintenance state",
	)
	if !ok {
		return "", "", false
	}

	return propertyID, stateID, true
}

func maintenanceWorkOrderIDsFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (
	identifiers.ID,
	identifiers.ID,
	bool,
) {
	propertyID, ok := maintenancePathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return "", "", false
	}

	workOrderID, ok := maintenancePathID(
		w,
		r,
		"workOrderID",
		"maintenance work order",
	)
	if !ok {
		return "", "", false
	}

	return propertyID, workOrderID, true
}

func maintenancePathID(
	w http.ResponseWriter,
	r *http.Request,
	pathName string,
	resource string,
) (identifiers.ID, bool) {
	id, err := parseMaintenanceID(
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

func parseMaintenanceID(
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

func parseOptionalMaintenanceID(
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

	id, err := parseMaintenanceID(
		normalized,
		field,
		resource,
	)
	if err != nil {
		return nil, err
	}

	return &id, nil
}

func parseOptionalMaintenanceQueryID(
	value string,
	field string,
	resource string,
) (*identifiers.ID, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return nil, nil
	}

	id, err := parseMaintenanceID(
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
// Time Parsing
// -------------------------------------------------------------------------

func parseOptionalMaintenanceTime(
	value *string,
	field string,
) (*time.Time, error) {
	if value == nil {
		return nil, nil
	}

	normalized := strings.TrimSpace(
		*value,
	)

	if normalized == "" {
		return nil, nil
	}

	parsed, err := time.Parse(
		time.RFC3339,
		normalized,
	)
	if err != nil {
		return nil,
			apperrors.InvalidArgument(
				field + " is invalid",
			).WithDetails(
				map[string]any{
					field: "must use RFC3339 format",
				},
			)
	}

	parsed = parsed.UTC()

	return &parsed, nil
}

// -------------------------------------------------------------------------
// Boolean Parsing
// -------------------------------------------------------------------------

func parseMaintenanceBool(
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

func parseMaintenanceOptionalBool(
	value string,
	field string,
) (bool, error) {
	if strings.TrimSpace(value) == "" {
		return false, nil
	}

	return parseMaintenanceBool(
		value,
		field,
	)
}

// -------------------------------------------------------------------------
// Strict JSON
// -------------------------------------------------------------------------

func decodeMaintenanceJSON(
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
		maxMaintenanceRequestBodyBytes,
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
			).WithDetails(
				map[string]any{
					"body": "must not exceed 128 KiB",
				},
			)

		case errors.Is(err, io.EOF):
			return apperrors.InvalidArgument(
				"request body is required",
			)

		default:
			return apperrors.InvalidArgument(
				"request body contains invalid JSON",
			).WithDetails(
				map[string]any{
					"body": "must contain a valid JSON object",
				},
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
// Response Helpers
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

func (h *Handler) writeWorkOrder(
	w http.ResponseWriter,
	r *http.Request,
	order *WorkOrder,
) {
	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		order,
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
		"failed to encode maintenance response",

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
