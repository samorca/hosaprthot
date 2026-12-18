package rooms

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/httpserver"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/logging"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

const (
	maxRoomRequestBodyBytes int64 = 128 * 1024
)

// Handler exposes room types, room amenities, amenity assignments, and
// physical-room HTTP operations.
//
// Authentication and authorization are applied by routes rather than being
// embedded here.
type Handler struct {
	service *Service
	logger  *slog.Logger
}

// HandlerConfig contains dependencies required by Handler.
type HandlerConfig struct {
	Service *Service
	Logger  *slog.Logger
}

// NewHandler creates the rooms HTTP handler.
func NewHandler(
	cfg HandlerConfig,
) (*Handler, error) {
	if cfg.Service == nil {
		return nil, errors.New(
			"rooms service must not be nil",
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
			"rooms_handler",
		),
	}, nil
}

// -------------------------------------------------------------------------
// Public Room Types
// -------------------------------------------------------------------------

// PublicGetRoomTypeByCode returns one public room type and its public
// amenities.
//
// Expected route:
//
//	GET /api/v1/public/properties/{propertyID}/room-types/{code}
func (h *Handler) PublicGetRoomTypeByCode(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := roomsPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	code := strings.TrimSpace(
		r.PathValue("code"),
	)

	if code == "" {
		httpserver.WriteError(
			w,
			r,
			apperrors.InvalidArgument(
				"room type code is required",
			).WithDetails(
				map[string]any{
					"code": "is required",
				},
			),
		)
		return
	}

	roomType, err := h.service.GetPublicRoomTypeByCode(
		r.Context(),
		propertyID,
		code,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPublicRoomResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		roomType,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Room Types
// -------------------------------------------------------------------------

// CreateRoomType creates a room type.
//
// Expected route:
//
//	POST /api/v1/properties/{propertyID}/room-types
func (h *Handler) CreateRoomType(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := roomsPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	var request roomTypeWriteRequest

	if err := decodeRoomJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input, err := request.createInput()
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	roomType, err := h.service.CreateRoomType(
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
		roomType,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// GetRoomType returns one staff-facing room type.
//
// Expected route:
//
//	GET /api/v1/properties/{propertyID}/room-types/{roomTypeID}
func (h *Handler) GetRoomType(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, roomTypeID, ok := roomTypeIDsFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	roomType, err := h.service.GetRoomType(
		r.Context(),
		propertyID,
		roomTypeID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		roomType,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// ListRoomTypes returns a paginated property room-type directory.
//
// Expected route:
//
//	GET /api/v1/properties/{propertyID}/room-types
func (h *Handler) ListRoomTypes(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := roomsPathID(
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

	filter, err := parseRoomTypeListFilter(
		r,
		propertyID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	roomTypes, meta, err := h.service.ListRoomTypes(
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
		roomTypes,
		meta,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// UpdateRoomType updates mutable room-type configuration.
//
// Expected route:
//
//	PUT /api/v1/properties/{propertyID}/room-types/{roomTypeID}
func (h *Handler) UpdateRoomType(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, roomTypeID, ok := roomTypeIDsFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	var request roomTypeWriteRequest

	if err := decodeRoomJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input, err := request.updateInput()
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	roomType, err := h.service.UpdateRoomType(
		r.Context(),
		propertyID,
		roomTypeID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		roomType,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// ActivateRoomType activates a room type.
func (h *Handler) ActivateRoomType(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleRoomTypeMutation(
		w,
		r,
		h.service.ActivateRoomType,
	)
}

// SetRoomTypeInactive makes a room type inactive.
func (h *Handler) SetRoomTypeInactive(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleRoomTypeMutation(
		w,
		r,
		h.service.SetRoomTypeInactive,
	)
}

// PublishRoomType exposes a room type publicly.
func (h *Handler) PublishRoomType(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleRoomTypeMutation(
		w,
		r,
		h.service.PublishRoomType,
	)
}

// UnpublishRoomType removes public visibility.
func (h *Handler) UnpublishRoomType(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleRoomTypeMutation(
		w,
		r,
		h.service.UnpublishRoomType,
	)
}

// DeactivateRoomType administratively deactivates a room type.
func (h *Handler) DeactivateRoomType(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleRoomTypeMutation(
		w,
		r,
		h.service.DeactivateRoomType,
	)
}

// ReactivateRoomType clears room-type deactivation.
func (h *Handler) ReactivateRoomType(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleRoomTypeMutation(
		w,
		r,
		h.service.ReactivateRoomType,
	)
}

// DeleteRoomType soft-deletes a room type.
func (h *Handler) DeleteRoomType(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, roomTypeID, ok := roomTypeIDsFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	if err := h.service.SoftDeleteRoomType(
		r.Context(),
		propertyID,
		roomTypeID,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	httpserver.WriteNoContent(w)
}

// -------------------------------------------------------------------------
// Room Amenities
// -------------------------------------------------------------------------

// CreateAmenity creates a reusable room amenity.
//
// Expected route:
//
//	POST /api/v1/properties/{propertyID}/room-amenities
func (h *Handler) CreateAmenity(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := roomsPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	var request amenityWriteRequest

	if err := decodeRoomJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	amenity, err := h.service.CreateAmenity(
		r.Context(),
		propertyID,
		NewAmenity{
			Name: request.Name,
			Code: request.Code,

			Description: request.Description,

			PublicVisible: request.PublicVisible,
		},
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusCreated,
		amenity,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// ListAmenities returns the property's reusable room-amenity vocabulary.
func (h *Handler) ListAmenities(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := roomsPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	publicOnly, err := parseRoomsOptionalBool(
		r.URL.Query().Get("public_only"),
		"public_only",
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	amenities, err := h.service.ListAmenities(
		r.Context(),
		propertyID,
		publicOnly,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		amenities,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// UpdateAmenity updates a room amenity.
func (h *Handler) UpdateAmenity(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, amenityID, ok := amenityIDsFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	var request amenityWriteRequest

	if err := decodeRoomJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	amenity, err := h.service.UpdateAmenity(
		r.Context(),
		propertyID,
		amenityID,
		UpdateAmenity{
			Name: request.Name,
			Code: request.Code,

			Description: request.Description,

			PublicVisible: request.PublicVisible,
		},
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		amenity,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// DeleteAmenity removes an unassigned room amenity.
func (h *Handler) DeleteAmenity(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, amenityID, ok := amenityIDsFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	if err := h.service.DeleteAmenity(
		r.Context(),
		propertyID,
		amenityID,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	httpserver.WriteNoContent(w)
}

// AssignAmenity assigns an amenity to a room type.
//
// Expected route:
//
//	POST /api/v1/properties/{propertyID}/room-types/{roomTypeID}/amenities/{amenityID}
func (h *Handler) AssignAmenity(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, roomTypeID, amenityID, ok :=
		roomTypeAmenityIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	if err := h.service.AssignAmenity(
		r.Context(),
		propertyID,
		roomTypeID,
		amenityID,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	httpserver.WriteNoContent(w)
}

// UnassignAmenity removes an amenity from a room type.
func (h *Handler) UnassignAmenity(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, roomTypeID, amenityID, ok :=
		roomTypeAmenityIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	if err := h.service.UnassignAmenity(
		r.Context(),
		propertyID,
		roomTypeID,
		amenityID,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	httpserver.WriteNoContent(w)
}

// ListRoomTypeAmenities returns amenities assigned to one room type.
func (h *Handler) ListRoomTypeAmenities(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, roomTypeID, ok := roomTypeIDsFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	publicOnly, err := parseRoomsOptionalBool(
		r.URL.Query().Get("public_only"),
		"public_only",
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	amenities, err := h.service.ListRoomTypeAmenities(
		r.Context(),
		propertyID,
		roomTypeID,
		publicOnly,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		amenities,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Physical Rooms
// -------------------------------------------------------------------------

// CreateRoom creates a physical room.
//
// Expected route:
//
//	POST /api/v1/properties/{propertyID}/rooms
func (h *Handler) CreateRoom(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := roomsPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	var request roomWriteRequest

	if err := decodeRoomJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input, err := request.createInput()
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	room, err := h.service.CreateRoom(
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
		room,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// GetRoom returns one physical room.
func (h *Handler) GetRoom(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, roomID, ok := roomIDsFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	room, err := h.service.GetRoom(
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
		room,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// ListRooms returns the property's physical-room directory.
func (h *Handler) ListRooms(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := roomsPathID(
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

	filter, err := parseRoomListFilter(
		r,
		propertyID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	roomList, meta, err := h.service.ListRooms(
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
		roomList,
		meta,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// UpdateRoom updates physical-room configuration.
func (h *Handler) UpdateRoom(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, roomID, ok := roomIDsFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	var request roomWriteRequest

	if err := decodeRoomJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input, err := request.updateInput()
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	room, err := h.service.UpdateRoom(
		r.Context(),
		propertyID,
		roomID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		room,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// ActivateRoom activates a physical room.
func (h *Handler) ActivateRoom(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleRoomMutation(
		w,
		r,
		h.service.ActivateRoom,
	)
}

// SetRoomInactive makes a physical room inactive.
func (h *Handler) SetRoomInactive(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleRoomMutation(
		w,
		r,
		h.service.SetRoomInactive,
	)
}

// ChangeOperationalStatus changes a physical room's operational state.
//
// Expected route:
//
//	POST /api/v1/properties/{propertyID}/rooms/{roomID}/status
func (h *Handler) ChangeOperationalStatus(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, roomID, ok := roomIDsFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	var request operationalStatusRequest

	if err := decodeRoomJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	status := ParseOperationalStatus(
		request.Status,
	)

	room, err := h.service.ChangeOperationalStatus(
		r.Context(),
		propertyID,
		roomID,
		status,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		room,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// DeactivateRoom administratively deactivates a room.
func (h *Handler) DeactivateRoom(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleRoomMutation(
		w,
		r,
		h.service.DeactivateRoom,
	)
}

// ReactivateRoom clears physical-room deactivation.
func (h *Handler) ReactivateRoom(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleRoomMutation(
		w,
		r,
		h.service.ReactivateRoom,
	)
}

// DeleteRoom soft-deletes a physical room.
func (h *Handler) DeleteRoom(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, roomID, ok := roomIDsFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	if err := h.service.SoftDeleteRoom(
		r.Context(),
		propertyID,
		roomID,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	httpserver.WriteNoContent(w)
}

// -------------------------------------------------------------------------
// Request DTOs
// -------------------------------------------------------------------------

type roomTypeWriteRequest struct {
	Name        string  `json:"name"`
	Code        string  `json:"code"`
	Description *string `json:"description"`

	Status string `json:"status"`

	MaxOccupancy int `json:"max_occupancy"`
	MaxAdults    int `json:"max_adults"`
	MaxChildren  int `json:"max_children"`

	BedType  *string `json:"bed_type"`
	BedCount *int    `json:"bed_count"`

	SizeValue *float64 `json:"size_value"`
	SizeUnit  *string  `json:"size_unit"`

	PublicVisible bool `json:"public_visible"`

	SortOrder int `json:"sort_order"`
}

type amenityWriteRequest struct {
	Name string `json:"name"`
	Code string `json:"code"`

	Description *string `json:"description"`

	PublicVisible bool `json:"public_visible"`
}

type roomWriteRequest struct {
	RoomTypeID string `json:"room_type_id"`

	Number string  `json:"number"`
	Name   *string `json:"name"`

	Floor    *string `json:"floor"`
	Building *string `json:"building"`

	Status string `json:"status"`

	OperationalStatus string `json:"operational_status"`

	Notes *string `json:"notes"`
}

type operationalStatusRequest struct {
	Status string `json:"status"`
}

func (r roomTypeWriteRequest) createInput() (
	CreateRoomTypeInput,
	error,
) {
	size, err := requestSize(
		r.SizeValue,
		r.SizeUnit,
	)
	if err != nil {
		return CreateRoomTypeInput{}, err
	}

	return CreateRoomTypeInput{
		Name:        r.Name,
		Code:        r.Code,
		Description: r.Description,

		Status: ParseStatus(
			r.Status,
		),

		Occupancy: Occupancy{
			MaxOccupancy: r.MaxOccupancy,
			MaxAdults:    r.MaxAdults,
			MaxChildren:  r.MaxChildren,
		},

		Bed: BedConfiguration{
			Type:  r.BedType,
			Count: r.BedCount,
		},

		Size: size,

		PublicVisible: r.PublicVisible,

		SortOrder: r.SortOrder,
	}, nil
}

func (r roomTypeWriteRequest) updateInput() (
	UpdateRoomType,
	error,
) {
	size, err := requestSize(
		r.SizeValue,
		r.SizeUnit,
	)
	if err != nil {
		return UpdateRoomType{}, err
	}

	return UpdateRoomType{
		Name:        r.Name,
		Code:        r.Code,
		Description: r.Description,

		Occupancy: Occupancy{
			MaxOccupancy: r.MaxOccupancy,
			MaxAdults:    r.MaxAdults,
			MaxChildren:  r.MaxChildren,
		},

		Bed: BedConfiguration{
			Type:  r.BedType,
			Count: r.BedCount,
		},

		Size: size,

		SortOrder: r.SortOrder,
	}, nil
}

func (r roomWriteRequest) createInput() (
	CreateRoomInput,
	error,
) {
	roomTypeID, err := identifiers.Parse(
		strings.TrimSpace(
			r.RoomTypeID,
		),
	)
	if err != nil {
		return CreateRoomInput{},
			invalidRoomTypeIDError()
	}

	return CreateRoomInput{
		RoomTypeID: roomTypeID,

		Number: r.Number,
		Name:   r.Name,

		Floor:    r.Floor,
		Building: r.Building,

		Status: ParseStatus(
			r.Status,
		),

		OperationalStatus: ParseOperationalStatus(
			r.OperationalStatus,
		),

		Notes: r.Notes,
	}, nil
}

func (r roomWriteRequest) updateInput() (
	UpdateRoom,
	error,
) {
	roomTypeID, err := identifiers.Parse(
		strings.TrimSpace(
			r.RoomTypeID,
		),
	)
	if err != nil {
		return UpdateRoom{},
			invalidRoomTypeIDError()
	}

	return UpdateRoom{
		RoomTypeID: roomTypeID,

		Number: r.Number,
		Name:   r.Name,

		Floor:    r.Floor,
		Building: r.Building,

		Notes: r.Notes,
	}, nil
}

func requestSize(
	value *float64,
	unitValue *string,
) (Size, error) {
	size := Size{
		Value: cloneFloatPointer(
			value,
		),
	}

	if unitValue == nil {
		return size, nil
	}

	rawUnit := strings.TrimSpace(
		*unitValue,
	)

	if rawUnit == "" {
		return size, nil
	}

	unit := ParseSizeUnit(rawUnit)

	if !unit.Valid() {
		return Size{},
			apperrors.InvalidArgument(
				"size_unit is invalid",
			).WithDetails(
				map[string]any{
					"size_unit": "must be SQM or SQFT",
				},
			)
	}

	size.Unit = &unit

	return size, nil
}

// -------------------------------------------------------------------------
// Filters
// -------------------------------------------------------------------------

func parseRoomTypeListFilter(
	r *http.Request,
	propertyID identifiers.ID,
) (RoomTypeListFilter, error) {
	query := r.URL.Query()

	filter := RoomTypeListFilter{
		PropertyID: propertyID,

		Search: strings.TrimSpace(
			query.Get("search"),
		),
	}

	rawStatus := strings.TrimSpace(
		query.Get("status"),
	)

	if rawStatus != "" {
		status := ParseStatus(rawStatus)

		if err := ValidateStatus(status); err != nil {
			return RoomTypeListFilter{}, err
		}

		filter.Status = &status
	}

	var err error

	filter.PublicOnly, err = parseRoomsOptionalBool(
		query.Get("public_only"),
		"public_only",
	)
	if err != nil {
		return RoomTypeListFilter{}, err
	}

	filter.IncludeDeactivated, err =
		parseRoomsOptionalBool(
			query.Get("include_deactivated"),
			"include_deactivated",
		)
	if err != nil {
		return RoomTypeListFilter{}, err
	}

	filter.IncludeDeleted, err =
		parseRoomsOptionalBool(
			query.Get("include_deleted"),
			"include_deleted",
		)
	if err != nil {
		return RoomTypeListFilter{}, err
	}

	return filter, nil
}

func parseRoomListFilter(
	r *http.Request,
	propertyID identifiers.ID,
) (RoomListFilter, error) {
	query := r.URL.Query()

	filter := RoomListFilter{
		PropertyID: propertyID,

		Search: strings.TrimSpace(
			query.Get("search"),
		),
	}

	rawRoomTypeID := strings.TrimSpace(
		query.Get("room_type_id"),
	)

	if rawRoomTypeID != "" {
		roomTypeID, err := identifiers.Parse(
			rawRoomTypeID,
		)
		if err != nil {
			return RoomListFilter{},
				invalidRoomTypeIDError()
		}

		filter.RoomTypeID = &roomTypeID
	}

	rawStatus := strings.TrimSpace(
		query.Get("status"),
	)

	if rawStatus != "" {
		status := ParseStatus(rawStatus)

		if err := ValidateStatus(status); err != nil {
			return RoomListFilter{}, err
		}

		filter.Status = &status
	}

	rawOperationalStatus := strings.TrimSpace(
		query.Get("operational_status"),
	)

	if rawOperationalStatus != "" {
		status := ParseOperationalStatus(
			rawOperationalStatus,
		)

		if err := ValidateOperationalStatus(
			status,
		); err != nil {
			return RoomListFilter{}, err
		}

		filter.OperationalStatus = &status
	}

	if floor := strings.TrimSpace(
		query.Get("floor"),
	); floor != "" {
		filter.Floor = &floor
	}

	if building := strings.TrimSpace(
		query.Get("building"),
	); building != "" {
		filter.Building = &building
	}

	var err error

	filter.IncludeDeactivated, err =
		parseRoomsOptionalBool(
			query.Get("include_deactivated"),
			"include_deactivated",
		)
	if err != nil {
		return RoomListFilter{}, err
	}

	filter.IncludeDeleted, err =
		parseRoomsOptionalBool(
			query.Get("include_deleted"),
			"include_deleted",
		)
	if err != nil {
		return RoomListFilter{}, err
	}

	return filter, nil
}

func parseRoomsOptionalBool(
	value string,
	field string,
) (bool, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return false, nil
	}

	switch strings.ToLower(value) {
	case "true", "1":
		return true, nil

	case "false", "0":
		return false, nil

	default:
		return false, apperrors.InvalidArgument(
			field + " must be a boolean",
		).WithDetails(
			map[string]any{
				field: "must be true or false",
			},
		)
	}
}

// -------------------------------------------------------------------------
// Path Helpers
// -------------------------------------------------------------------------

func roomTypeIDsFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (
	identifiers.ID,
	identifiers.ID,
	bool,
) {
	propertyID, ok := roomsPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return "", "", false
	}

	roomTypeID, ok := roomsPathID(
		w,
		r,
		"roomTypeID",
		"room type",
	)
	if !ok {
		return "", "", false
	}

	return propertyID, roomTypeID, true
}

func amenityIDsFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (
	identifiers.ID,
	identifiers.ID,
	bool,
) {
	propertyID, ok := roomsPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return "", "", false
	}

	amenityID, ok := roomsPathID(
		w,
		r,
		"amenityID",
		"room amenity",
	)
	if !ok {
		return "", "", false
	}

	return propertyID, amenityID, true
}

func roomIDsFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (
	identifiers.ID,
	identifiers.ID,
	bool,
) {
	propertyID, ok := roomsPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return "", "", false
	}

	roomID, ok := roomsPathID(
		w,
		r,
		"roomID",
		"room",
	)
	if !ok {
		return "", "", false
	}

	return propertyID, roomID, true
}

func roomTypeAmenityIDsFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (
	identifiers.ID,
	identifiers.ID,
	identifiers.ID,
	bool,
) {
	propertyID, roomTypeID, ok :=
		roomTypeIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return "", "", "", false
	}

	amenityID, ok := roomsPathID(
		w,
		r,
		"amenityID",
		"room amenity",
	)
	if !ok {
		return "", "", "", false
	}

	return propertyID,
		roomTypeID,
		amenityID,
		true
}

func roomsPathID(
	w http.ResponseWriter,
	r *http.Request,
	pathName string,
	resource string,
) (identifiers.ID, bool) {
	raw := strings.TrimSpace(
		r.PathValue(pathName),
	)

	id, err := identifiers.Parse(raw)
	if err != nil {
		httpserver.WriteError(
			w,
			r,
			apperrors.InvalidArgument(
				resource+" id is invalid",
			).WithDetails(
				map[string]any{
					pathName: "must be a valid identifier",
				},
			),
		)

		return "", false
	}

	return id, true
}

func invalidRoomTypeIDError() error {
	return apperrors.InvalidArgument(
		"room type id is invalid",
	).WithDetails(
		map[string]any{
			"room_type_id": "must be a valid identifier",
		},
	)
}

// -------------------------------------------------------------------------
// Shared Mutation Helpers
// -------------------------------------------------------------------------

type roomTypeMutation func(
	context.Context,
	identifiers.ID,
	identifiers.ID,
) (*RoomType, error)

func (h *Handler) handleRoomTypeMutation(
	w http.ResponseWriter,
	r *http.Request,
	mutation roomTypeMutation,
) {
	propertyID, roomTypeID, ok :=
		roomTypeIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	roomType, err := mutation(
		r.Context(),
		propertyID,
		roomTypeID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		roomType,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

type roomMutation func(
	context.Context,
	identifiers.ID,
	identifiers.ID,
) (*Room, error)

func (h *Handler) handleRoomMutation(
	w http.ResponseWriter,
	r *http.Request,
	mutation roomMutation,
) {
	propertyID, roomID, ok := roomIDsFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	room, err := mutation(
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
		room,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// JSON Helpers
// -------------------------------------------------------------------------

func decodeRoomJSON(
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
		maxRoomRequestBodyBytes,
	)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(destination); err != nil {
		var maxBytesErr *http.MaxBytesError

		switch {
		case errors.As(err, &maxBytesErr):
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
		).WithDetails(
			map[string]any{
				"body": "must contain exactly one JSON object",
			},
		)
	}

	return nil
}

func setPublicRoomResponseHeaders(
	w http.ResponseWriter,
) {
	w.Header().Set(
		"Cache-Control",
		"public, max-age=60",
	)
}

func (h *Handler) writeResponseFailure(
	r *http.Request,
	err error,
) {
	h.logger.ErrorContext(
		r.Context(),
		"failed to encode rooms response",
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
