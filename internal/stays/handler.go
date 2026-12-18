package stays

import (
	"context"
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
	maxStayRequestBodyBytes int64 = 128 * 1024

	stayDateLayout = "2006-01-02"
)

// Handler exposes stay-management HTTP operations.
//
// Authentication, authorization, property access, and guest identity
// verification remain route/middleware responsibilities.
type Handler struct {
	service *Service
	logger  *slog.Logger
}

// HandlerConfig contains Handler dependencies.
type HandlerConfig struct {
	Service *Service
	Logger  *slog.Logger
}

// NewHandler creates the stay HTTP handler.
func NewHandler(
	cfg HandlerConfig,
) (*Handler, error) {
	if cfg.Service == nil {
		return nil, errors.New(
			"stay service must not be nil",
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
			"stays_handler",
		),
	}, nil
}

// -------------------------------------------------------------------------
// Creation
// -------------------------------------------------------------------------

// Create creates an EXPECTED stay from a confirmed reservation.
//
// Expected route:
//
//	POST /api/v1/properties/{propertyID}/stays
func (h *Handler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := stayPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	var request stayCreateRequest

	if err := decodeStayJSON(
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

	stay, err := h.service.Create(
		r.Context(),
		propertyID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivateStayResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusCreated,
		stay,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Retrieval
// -------------------------------------------------------------------------

// Get returns one staff-facing operational stay.
//
// Expected route:
//
//	GET /api/v1/properties/{propertyID}/stays/{stayID}
func (h *Handler) Get(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, stayID, ok :=
		stayIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	stay, err := h.service.Get(
		r.Context(),
		propertyID,
		stayID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivateStayResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		stay,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// GetByReservation returns the operational stay for one reservation.
//
// Expected route:
//
//	GET /api/v1/properties/{propertyID}/reservations/{reservationID}/stay
func (h *Handler) GetByReservation(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := stayPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	reservationID, ok := stayPathID(
		w,
		r,
		"reservationID",
		"reservation",
	)
	if !ok {
		return
	}

	stay, err := h.service.GetByReservation(
		r.Context(),
		propertyID,
		reservationID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivateStayResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		stay,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// GetProfile returns the guest-safe stay representation.
//
// This must be protected by authenticated guest/profile authorization.
//
// Expected route:
//
//	GET /api/v1/properties/{propertyID}/stays/{stayID}/profile
func (h *Handler) GetProfile(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, stayID, ok :=
		stayIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	stay, err := h.service.GetPublic(
		r.Context(),
		propertyID,
		stayID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivateStayResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		stay,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// List returns the property stay directory.
func (h *Handler) List(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := stayPathID(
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

	filter, err := parseStayListFilter(
		r,
		propertyID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	stays, meta, err := h.service.List(
		r.Context(),
		filter,
		page,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivateStayResponseHeaders(w)

	if err := httpserver.WriteJSONWithMeta(
		w,
		http.StatusOK,
		stays,
		meta,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Administrative Update
// -------------------------------------------------------------------------

// Update replaces mutable administrative stay information.
//
// Room assignment and lifecycle transitions have dedicated handlers.
func (h *Handler) Update(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, stayID, ok :=
		stayIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request stayUpdateRequest

	if err := decodeStayJSON(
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

	stay, err := h.service.Update(
		r.Context(),
		propertyID,
		stayID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivateStayResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		stay,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Room Assignment
// -------------------------------------------------------------------------

// AssignRoom preassigns a physical room to an EXPECTED stay.
//
// Expected route:
//
//	PUT /api/v1/properties/{propertyID}/stays/{stayID}/room
func (h *Handler) AssignRoom(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, stayID, ok :=
		stayIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request stayAssignRoomRequest

	if err := decodeStayJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	roomID, err := parseStayID(
		request.RoomID,
		"room_id",
		"room",
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	stay, err := h.service.AssignRoom(
		r.Context(),
		propertyID,
		stayID,
		AssignRoomInput{
			RoomID: roomID,
		},
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivateStayResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		stay,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// ClearRoomAssignment removes a room assignment from an EXPECTED stay.
//
// Expected route:
//
//	DELETE /api/v1/properties/{propertyID}/stays/{stayID}/room
func (h *Handler) ClearRoomAssignment(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, stayID, ok :=
		stayIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	stay, err := h.service.ClearRoomAssignment(
		r.Context(),
		propertyID,
		stayID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivateStayResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		stay,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Check-In / Check-Out
// -------------------------------------------------------------------------

// CheckIn performs the EXPECTED -> CHECKED_IN transition.
//
// The room may be supplied here when it was not preassigned.
//
// Expected route:
//
//	POST /api/v1/properties/{propertyID}/stays/{stayID}/check-in
func (h *Handler) CheckIn(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, stayID, ok :=
		stayIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request stayCheckInRequest

	if err := decodeStayJSON(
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

	stay, err := h.service.CheckIn(
		r.Context(),
		propertyID,
		stayID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivateStayResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		stay,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// CheckOut performs the CHECKED_IN -> CHECKED_OUT transition.
//
// Financial settlement is not accepted through this request. Billing and
// payment workflows remain separate domains.
//
// Expected route:
//
//	POST /api/v1/properties/{propertyID}/stays/{stayID}/check-out
func (h *Handler) CheckOut(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, stayID, ok :=
		stayIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request stayCheckOutRequest

	if err := decodeStayJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	stay, err := h.service.CheckOut(
		r.Context(),
		propertyID,
		stayID,
		CheckOutInput{
			Notes: request.Notes,
		},
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivateStayResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		stay,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Administrative Deletion
// -------------------------------------------------------------------------

// Delete soft-deletes a CHECKED_OUT stay.
func (h *Handler) Delete(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, stayID, ok :=
		stayIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	if err := h.service.SoftDelete(
		r.Context(),
		propertyID,
		stayID,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	httpserver.WriteNoContent(w)
}

// -------------------------------------------------------------------------
// Request DTOs
// -------------------------------------------------------------------------

type stayCreateRequest struct {
	ReservationID string `json:"reservation_id"`

	Notes *string `json:"notes"`
}

type stayUpdateRequest struct {
	GuestID *string `json:"guest_id"`

	Notes *string `json:"notes"`
}

type stayAssignRoomRequest struct {
	RoomID string `json:"room_id"`
}

type stayCheckInRequest struct {
	RoomID *string `json:"room_id"`

	Notes *string `json:"notes"`
}

type stayCheckOutRequest struct {
	Notes *string `json:"notes"`
}

func (r stayCreateRequest) input() (
	CreateInput,
	error,
) {
	reservationID, err := parseStayID(
		r.ReservationID,
		"reservation_id",
		"reservation",
	)
	if err != nil {
		return CreateInput{}, err
	}

	input := NormalizeCreateInput(
		CreateInput{
			ReservationID: reservationID,

			Notes: r.Notes,
		},
	)

	if err := ValidateCreateInput(
		input,
	); err != nil {
		return CreateInput{}, err
	}

	return input, nil
}

func (r stayUpdateRequest) input() (
	UpdateInput,
	error,
) {
	var guestID *identifiers.ID

	if r.GuestID != nil {
		value := strings.TrimSpace(
			*r.GuestID,
		)

		if value != "" {
			parsed, err := parseStayID(
				value,
				"guest_id",
				"guest",
			)
			if err != nil {
				return UpdateInput{}, err
			}

			guestID = &parsed
		}
	}

	input := NormalizeUpdateInput(
		UpdateInput{
			GuestID: guestID,
			Notes:   r.Notes,
		},
	)

	if err := ValidateUpdateInput(
		input,
	); err != nil {
		return UpdateInput{}, err
	}

	return input, nil
}

func (r stayCheckInRequest) input() (
	CheckInInput,
	error,
) {
	var roomID *identifiers.ID

	if r.RoomID != nil {
		value := strings.TrimSpace(
			*r.RoomID,
		)

		if value != "" {
			parsed, err := parseStayID(
				value,
				"room_id",
				"room",
			)
			if err != nil {
				return CheckInInput{}, err
			}

			roomID = &parsed
		}
	}

	input := NormalizeCheckInInput(
		CheckInInput{
			RoomID: roomID,
			Notes:  r.Notes,
		},
	)

	if err := ValidateCheckInInput(
		input,
	); err != nil {
		return CheckInInput{}, err
	}

	return input, nil
}

// -------------------------------------------------------------------------
// List Filters
// -------------------------------------------------------------------------

func parseStayListFilter(
	r *http.Request,
	propertyID identifiers.ID,
) (ListFilter, error) {
	query := r.URL.Query()

	filter := ListFilter{
		PropertyID: propertyID,
	}

	var err error

	filter.ReservationID, err =
		parseOptionalStayQueryID(
			query.Get("reservation_id"),
			"reservation_id",
			"reservation",
		)
	if err != nil {
		return ListFilter{}, err
	}

	filter.RoomTypeID, err =
		parseOptionalStayQueryID(
			query.Get("room_type_id"),
			"room_type_id",
			"room type",
		)
	if err != nil {
		return ListFilter{}, err
	}

	filter.RoomID, err =
		parseOptionalStayQueryID(
			query.Get("room_id"),
			"room_id",
			"room",
		)
	if err != nil {
		return ListFilter{}, err
	}

	filter.GuestID, err =
		parseOptionalStayQueryID(
			query.Get("guest_id"),
			"guest_id",
			"guest",
		)
	if err != nil {
		return ListFilter{}, err
	}

	if rawStatus := strings.TrimSpace(
		query.Get("status"),
	); rawStatus != "" {
		status := ParseStatus(rawStatus)

		if err := ValidateStatus(
			status,
		); err != nil {
			return ListFilter{}, err
		}

		filter.Status = &status
	}

	startDate := strings.TrimSpace(
		query.Get("start_date"),
	)

	endDate := strings.TrimSpace(
		query.Get("end_date"),
	)

	if startDate != "" ||
		endDate != "" {
		period, parseErr :=
			parseStayCalendarPeriod(
				startDate,
				endDate,
			)
		if parseErr != nil {
			return ListFilter{}, parseErr
		}

		filter.ScheduledOverlapping =
			&period
	}

	filter.IncludeDeleted, err =
		parseStayOptionalBool(
			query.Get("include_deleted"),
			"include_deleted",
		)
	if err != nil {
		return ListFilter{}, err
	}

	filter = NormalizeListFilter(filter)

	if err := ValidateListFilter(
		filter,
	); err != nil {
		return ListFilter{}, err
	}

	return filter, nil
}

// -------------------------------------------------------------------------
// Path / Identifier Helpers
// -------------------------------------------------------------------------

func stayIDsFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (
	identifiers.ID,
	identifiers.ID,
	bool,
) {
	propertyID, ok := stayPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return "", "", false
	}

	stayID, ok := stayPathID(
		w,
		r,
		"stayID",
		"stay",
	)
	if !ok {
		return "", "", false
	}

	return propertyID, stayID, true
}

func stayPathID(
	w http.ResponseWriter,
	r *http.Request,
	pathName string,
	resource string,
) (identifiers.ID, bool) {
	id, err := parseStayID(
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

func parseStayID(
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

func parseOptionalStayQueryID(
	value string,
	field string,
	resource string,
) (*identifiers.ID, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return nil, nil
	}

	id, err := parseStayID(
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
// Date Parsing
// -------------------------------------------------------------------------

func parseStayCalendarPeriod(
	startValue string,
	endValue string,
) (CalendarPeriod, error) {
	start, err := parseStayDate(
		startValue,
		"start_date",
	)
	if err != nil {
		return CalendarPeriod{}, err
	}

	end, err := parseStayDate(
		endValue,
		"end_date",
	)
	if err != nil {
		return CalendarPeriod{}, err
	}

	period := NormalizeCalendarPeriod(
		CalendarPeriod{
			StartDate: start,
			EndDate:   end,
		},
	)

	if err := ValidateCalendarPeriod(
		period,
	); err != nil {
		return CalendarPeriod{}, err
	}

	return period, nil
}

func parseStayDate(
	value string,
	field string,
) (time.Time, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return time.Time{},
			apperrors.InvalidArgument(
				field + " is required",
			).WithDetails(
				map[string]any{
					field: "is required",
				},
			)
	}

	parsed, err := time.Parse(
		stayDateLayout,
		value,
	)
	if err != nil {
		return time.Time{},
			apperrors.InvalidArgument(
				field + " is invalid",
			).WithDetails(
				map[string]any{
					field: "must use YYYY-MM-DD format",
				},
			)
	}

	return NormalizeDate(parsed), nil
}

// -------------------------------------------------------------------------
// Boolean Query Parsing
// -------------------------------------------------------------------------

func parseStayOptionalBool(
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

// -------------------------------------------------------------------------
// Strict JSON
// -------------------------------------------------------------------------

func decodeStayJSON(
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
		maxStayRequestBodyBytes,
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
		).WithDetails(
			map[string]any{
				"body": "must contain exactly one JSON object",
			},
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Response Helpers
// -------------------------------------------------------------------------

func setPrivateStayResponseHeaders(
	w http.ResponseWriter,
) {
	w.Header().Set(
		"Cache-Control",
		"private, no-store",
	)
}

func (h *Handler) writeResponseFailure(
	r *http.Request,
	err error,
) {
	h.logger.ErrorContext(
		r.Context(),
		"failed to encode stay response",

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

// -------------------------------------------------------------------------
// Compile-Time Helper Check
// -------------------------------------------------------------------------

var _ = context.Canceled
