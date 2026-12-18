package availability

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
	maxAvailabilityRequestBodyBytes int64 = 128 * 1024

	availabilityDateLayout = "2006-01-02"
)

// Handler exposes availability checks, inventory overrides, and room-type
// restriction operations.
//
// Authentication and authorization remain the responsibility of routes.
type Handler struct {
	service *Service
	logger  *slog.Logger
}

// HandlerConfig contains Handler dependencies.
type HandlerConfig struct {
	Service *Service
	Logger  *slog.Logger
}

// NewHandler creates the availability HTTP handler.
func NewHandler(
	cfg HandlerConfig,
) (*Handler, error) {
	if cfg.Service == nil {
		return nil, errors.New(
			"availability service must not be nil",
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
			"availability_handler",
		),
	}, nil
}

// -------------------------------------------------------------------------
// Availability Checks
// -------------------------------------------------------------------------

// PublicCheck calculates guest-facing room-type availability.
//
// A valid but unavailable stay returns HTTP 200 with:
//
//	{
//	  "available": false
//	}
//
// Expected route:
//
//	POST /api/v1/public/properties/{propertyID}/availability/check
func (h *Handler) PublicCheck(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := availabilityPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	var request availabilityCheckRequest

	if err := decodeAvailabilityJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	query, err := request.query(
		propertyID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	result, err := h.service.Check(
		r.Context(),
		query,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPublicAvailabilityResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		result,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// PublicSearch compares published room types across an organization's
// published properties for the requested stay.
//
// Expected route:
//
//	POST /api/v1/public/organizations/{organizationSlug}/availability/search
func (h *Handler) PublicSearch(
	w http.ResponseWriter,
	r *http.Request,
) {
	organizationSlug := strings.TrimSpace(
		r.PathValue("organizationSlug"),
	)
	if organizationSlug == "" {
		httpserver.WriteError(
			w,
			r,
			apperrors.InvalidArgument("organization slug is required"),
		)
		return
	}

	var request publicSearchRequest
	if err := decodeAvailabilityJSON(w, r, &request); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	input, err := request.input(organizationSlug)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	page, err := pagination.ParseQuery(r.URL.Query())
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	result, err := h.service.SearchPublic(r.Context(), input, page)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPublicAvailabilityResponseHeaders(w)
	if err := httpserver.WriteJSON(w, http.StatusOK, result); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// StaffCheck calculates availability for authenticated operational users.
//
// It returns the same Result representation as PublicCheck, including
// per-night inventory details.
//
// Expected route:
//
//	POST /api/v1/properties/{propertyID}/availability/check
func (h *Handler) StaffCheck(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := availabilityPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	var request availabilityCheckRequest

	if err := decodeAvailabilityJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	query, err := request.query(
		propertyID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	result, err := h.service.Check(
		r.Context(),
		query,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		result,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Inventory Overrides
// -------------------------------------------------------------------------

// CreateInventoryOverride creates one room-type/date inventory override.
//
// Expected route:
//
//	POST /api/v1/properties/{propertyID}/availability/inventory-overrides
func (h *Handler) CreateInventoryOverride(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := availabilityPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	var request inventoryOverrideCreateRequest

	if err := decodeAvailabilityJSON(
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

	override, err := h.service.CreateInventoryOverride(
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
		override,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// GetInventoryOverride returns one inventory override.
func (h *Handler) GetInventoryOverride(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, overrideID, ok :=
		inventoryOverrideIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	override, err := h.service.GetInventoryOverride(
		r.Context(),
		propertyID,
		overrideID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		override,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// ListInventoryOverrides returns paginated inventory configuration.
func (h *Handler) ListInventoryOverrides(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := availabilityPathID(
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

	filter, err := parseInventoryOverrideListFilter(
		r,
		propertyID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	overrides, meta, err :=
		h.service.ListInventoryOverrides(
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
		overrides,
		meta,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// UpdateInventoryOverride updates sellable inventory and its operational
// reason.
//
// Expected route:
//
//	PUT /api/v1/properties/{propertyID}/availability/inventory-overrides/{overrideID}
func (h *Handler) UpdateInventoryOverride(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, overrideID, ok :=
		inventoryOverrideIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request inventoryOverrideUpdateRequest

	if err := decodeAvailabilityJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	override, err :=
		h.service.UpdateInventoryOverride(
			r.Context(),
			propertyID,
			overrideID,
			UpdateInventoryOverride{
				SellableInventory: request.SellableInventory,

				Reason: request.Reason,
			},
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		override,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// DeleteInventoryOverride soft-deletes an inventory override.
func (h *Handler) DeleteInventoryOverride(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, overrideID, ok :=
		inventoryOverrideIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	if err := h.service.DeleteInventoryOverride(
		r.Context(),
		propertyID,
		overrideID,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	httpserver.WriteNoContent(w)
}

// -------------------------------------------------------------------------
// Availability Restrictions
// -------------------------------------------------------------------------

// CreateRestriction creates a room-type/date sales restriction.
//
// Expected route:
//
//	POST /api/v1/properties/{propertyID}/availability/restrictions
func (h *Handler) CreateRestriction(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := availabilityPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	var request restrictionCreateRequest

	if err := decodeAvailabilityJSON(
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

	restriction, err :=
		h.service.CreateRestriction(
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
		restriction,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// GetRestriction returns one availability restriction.
func (h *Handler) GetRestriction(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, restrictionID, ok :=
		restrictionIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	restriction, err := h.service.GetRestriction(
		r.Context(),
		propertyID,
		restrictionID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		restriction,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// ListRestrictions returns paginated availability restrictions.
func (h *Handler) ListRestrictions(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := availabilityPathID(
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

	filter, err := parseRestrictionListFilter(
		r,
		propertyID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	restrictions, meta, err :=
		h.service.ListRestrictions(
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
		restrictions,
		meta,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// UpdateRestriction updates a restriction's reason.
//
// Date and restriction type remain immutable business identity.
func (h *Handler) UpdateRestriction(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, restrictionID, ok :=
		restrictionIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request restrictionUpdateRequest

	if err := decodeAvailabilityJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	restriction, err :=
		h.service.UpdateRestriction(
			r.Context(),
			propertyID,
			restrictionID,
			UpdateRestriction{
				Reason: request.Reason,
			},
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		restriction,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// DeleteRestriction soft-deletes an availability restriction.
func (h *Handler) DeleteRestriction(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, restrictionID, ok :=
		restrictionIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	if err := h.service.DeleteRestriction(
		r.Context(),
		propertyID,
		restrictionID,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	httpserver.WriteNoContent(w)
}

// -------------------------------------------------------------------------
// Request DTOs
// -------------------------------------------------------------------------

type availabilityCheckRequest struct {
	RoomTypeID string `json:"room_type_id"`

	CheckIn  string `json:"check_in"`
	CheckOut string `json:"check_out"`

	Adults   int `json:"adults"`
	Children int `json:"children"`
}

type publicSearchRequest struct {
	PropertySlug string `json:"property_slug"`
	Location     string `json:"location"`
	CheckIn      string `json:"check_in"`
	CheckOut     string `json:"check_out"`
	Adults       int    `json:"adults"`
	Children     int    `json:"children"`
	Rooms        int    `json:"rooms"`
}

type inventoryOverrideCreateRequest struct {
	RoomTypeID string `json:"room_type_id"`

	Date string `json:"date"`

	SellableInventory int `json:"sellable_inventory"`

	Reason *string `json:"reason"`
}

type inventoryOverrideUpdateRequest struct {
	SellableInventory int `json:"sellable_inventory"`

	Reason *string `json:"reason"`
}

type restrictionCreateRequest struct {
	RoomTypeID string `json:"room_type_id"`

	Date string `json:"date"`

	Type string `json:"restriction_type"`

	Reason *string `json:"reason"`
}

type restrictionUpdateRequest struct {
	Reason *string `json:"reason"`
}

func (r availabilityCheckRequest) query(
	propertyID identifiers.ID,
) (Query, error) {
	roomTypeID, err := parseAvailabilityID(
		r.RoomTypeID,
		"room_type_id",
		"room type",
	)
	if err != nil {
		return Query{}, err
	}

	stay, err := parseAvailabilityPeriod(
		r.CheckIn,
		r.CheckOut,
		"check_in",
		"check_out",
	)
	if err != nil {
		return Query{}, err
	}

	query := Query{
		PropertyID: propertyID,
		RoomTypeID: roomTypeID,

		Stay: stay,

		Adults:   r.Adults,
		Children: r.Children,
	}

	if err := ValidateQuery(query); err != nil {
		return Query{}, err
	}

	return query, nil
}

func (r publicSearchRequest) input(
	organizationSlug string,
) (PublicSearchInput, error) {
	stay, err := parseAvailabilityPeriod(
		r.CheckIn,
		r.CheckOut,
		"check_in",
		"check_out",
	)
	if err != nil {
		return PublicSearchInput{}, err
	}

	input := PublicSearchInput{
		OrganizationSlug: organizationSlug,
		PropertySlug:     r.PropertySlug,
		Location:         r.Location,
		Stay:             stay,
		Adults:           r.Adults,
		Children:         r.Children,
		Rooms:            r.Rooms,
	}
	if err := validatePublicSearchInput(input); err != nil {
		return PublicSearchInput{}, err
	}
	return input, nil
}

func (r inventoryOverrideCreateRequest) input() (
	CreateInventoryOverrideInput,
	error,
) {
	roomTypeID, err := parseAvailabilityID(
		r.RoomTypeID,
		"room_type_id",
		"room type",
	)
	if err != nil {
		return CreateInventoryOverrideInput{}, err
	}

	date, err := parseAvailabilityDate(
		r.Date,
		"date",
	)
	if err != nil {
		return CreateInventoryOverrideInput{}, err
	}

	return CreateInventoryOverrideInput{
		RoomTypeID: roomTypeID,

		Date: date,

		SellableInventory: r.SellableInventory,

		Reason: r.Reason,
	}, nil
}

func (r restrictionCreateRequest) input() (
	CreateRestrictionInput,
	error,
) {
	roomTypeID, err := parseAvailabilityID(
		r.RoomTypeID,
		"room_type_id",
		"room type",
	)
	if err != nil {
		return CreateRestrictionInput{}, err
	}

	date, err := parseAvailabilityDate(
		r.Date,
		"date",
	)
	if err != nil {
		return CreateRestrictionInput{}, err
	}

	restrictionType := ParseRestrictionType(
		r.Type,
	)

	if !restrictionType.Valid() {
		return CreateRestrictionInput{},
			ErrInvalidRestrictionType(
				restrictionType,
			)
	}

	return CreateRestrictionInput{
		RoomTypeID: roomTypeID,

		Date: date,

		Type: restrictionType,

		Reason: r.Reason,
	}, nil
}

// -------------------------------------------------------------------------
// Filters
// -------------------------------------------------------------------------

func parseInventoryOverrideListFilter(
	r *http.Request,
	propertyID identifiers.ID,
) (InventoryOverrideListFilter, error) {
	query := r.URL.Query()

	filter := InventoryOverrideListFilter{
		PropertyID: propertyID,
	}

	if rawRoomTypeID := strings.TrimSpace(
		query.Get("room_type_id"),
	); rawRoomTypeID != "" {
		roomTypeID, err := parseAvailabilityID(
			rawRoomTypeID,
			"room_type_id",
			"room type",
		)
		if err != nil {
			return InventoryOverrideListFilter{},
				err
		}

		filter.RoomTypeID = &roomTypeID
	}

	period, present, err :=
		parseOptionalAvailabilityPeriod(
			query.Get("start_date"),
			query.Get("end_date"),
		)
	if err != nil {
		return InventoryOverrideListFilter{}, err
	}

	if present {
		filter.Period = &period
	}

	filter.IncludeDeleted, err =
		parseAvailabilityOptionalBool(
			query.Get("include_deleted"),
			"include_deleted",
		)
	if err != nil {
		return InventoryOverrideListFilter{}, err
	}

	if err := ValidateInventoryOverrideListFilter(
		filter,
	); err != nil {
		return InventoryOverrideListFilter{}, err
	}

	return filter, nil
}

func parseRestrictionListFilter(
	r *http.Request,
	propertyID identifiers.ID,
) (RestrictionListFilter, error) {
	query := r.URL.Query()

	filter := RestrictionListFilter{
		PropertyID: propertyID,
	}

	if rawRoomTypeID := strings.TrimSpace(
		query.Get("room_type_id"),
	); rawRoomTypeID != "" {
		roomTypeID, err := parseAvailabilityID(
			rawRoomTypeID,
			"room_type_id",
			"room type",
		)
		if err != nil {
			return RestrictionListFilter{}, err
		}

		filter.RoomTypeID = &roomTypeID
	}

	if rawType := strings.TrimSpace(
		query.Get("restriction_type"),
	); rawType != "" {
		restrictionType := ParseRestrictionType(
			rawType,
		)

		if err := ValidateRestrictionType(
			restrictionType,
		); err != nil {
			return RestrictionListFilter{}, err
		}

		filter.Type = &restrictionType
	}

	period, present, err :=
		parseOptionalAvailabilityPeriod(
			query.Get("start_date"),
			query.Get("end_date"),
		)
	if err != nil {
		return RestrictionListFilter{}, err
	}

	if present {
		filter.Period = &period
	}

	filter.IncludeDeleted, err =
		parseAvailabilityOptionalBool(
			query.Get("include_deleted"),
			"include_deleted",
		)
	if err != nil {
		return RestrictionListFilter{}, err
	}

	if err := ValidateRestrictionListFilter(
		filter,
	); err != nil {
		return RestrictionListFilter{}, err
	}

	return filter, nil
}

// -------------------------------------------------------------------------
// Path Helpers
// -------------------------------------------------------------------------

func inventoryOverrideIDsFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (
	identifiers.ID,
	identifiers.ID,
	bool,
) {
	propertyID, ok := availabilityPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return "", "", false
	}

	overrideID, ok := availabilityPathID(
		w,
		r,
		"overrideID",
		"inventory override",
	)
	if !ok {
		return "", "", false
	}

	return propertyID, overrideID, true
}

func restrictionIDsFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (
	identifiers.ID,
	identifiers.ID,
	bool,
) {
	propertyID, ok := availabilityPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return "", "", false
	}

	restrictionID, ok := availabilityPathID(
		w,
		r,
		"restrictionID",
		"availability restriction",
	)
	if !ok {
		return "", "", false
	}

	return propertyID, restrictionID, true
}

func availabilityPathID(
	w http.ResponseWriter,
	r *http.Request,
	pathName string,
	resource string,
) (identifiers.ID, bool) {
	id, err := parseAvailabilityID(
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

func parseAvailabilityID(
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

// -------------------------------------------------------------------------
// Date Helpers
// -------------------------------------------------------------------------

func parseAvailabilityDate(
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
		availabilityDateLayout,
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

func parseAvailabilityPeriod(
	startValue string,
	endValue string,
	startField string,
	endField string,
) (DatePeriod, error) {
	start, err := parseAvailabilityDate(
		startValue,
		startField,
	)
	if err != nil {
		return DatePeriod{}, err
	}

	end, err := parseAvailabilityDate(
		endValue,
		endField,
	)
	if err != nil {
		return DatePeriod{}, err
	}

	period := NormalizeDatePeriod(
		DatePeriod{
			StartDate: start,
			EndDate:   end,
		},
	)

	if !period.Valid() {
		return DatePeriod{},
			ErrInvalidStayPeriod(period)
	}

	return period, nil
}

func parseOptionalAvailabilityPeriod(
	startValue string,
	endValue string,
) (DatePeriod, bool, error) {
	startValue = strings.TrimSpace(
		startValue,
	)

	endValue = strings.TrimSpace(
		endValue,
	)

	if startValue == "" &&
		endValue == "" {
		return DatePeriod{}, false, nil
	}

	period, err := parseAvailabilityPeriod(
		startValue,
		endValue,
		"start_date",
		"end_date",
	)
	if err != nil {
		return DatePeriod{}, false, err
	}

	return period, true, nil
}

// -------------------------------------------------------------------------
// Boolean Query Parsing
// -------------------------------------------------------------------------

func parseAvailabilityOptionalBool(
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
// JSON Helpers
// -------------------------------------------------------------------------

func decodeAvailabilityJSON(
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
		maxAvailabilityRequestBodyBytes,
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

// -------------------------------------------------------------------------
// Response Helpers
// -------------------------------------------------------------------------

func setPublicAvailabilityResponseHeaders(
	w http.ResponseWriter,
) {
	// Availability is volatile. Permit only very short shared caching.
	w.Header().Set(
		"Cache-Control",
		"public, max-age=15",
	)
}

func (h *Handler) writeResponseFailure(
	r *http.Request,
	err error,
) {
	h.logger.ErrorContext(
		r.Context(),
		"failed to encode availability response",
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
