package reservations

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
	maxReservationRequestBodyBytes int64 = 128 * 1024
	reservationDateLayout                = "2006-01-02"
)

// Handler exposes public and staff reservation operations.
//
// Authentication, authorization, throttling, and other access policy remain
// the responsibility of routes and application middleware.
type Handler struct {
	service  *Service
	checkout PublicCheckout
	logger   *slog.Logger
}

type PublicCheckout interface {
	StartPublicCheckout(context.Context, identifiers.ID, identifiers.ID) (PublicCheckoutResult, error)
}

type PublicCheckoutResult struct {
	Status      string `json:"status"`
	CheckoutURL string `json:"checkout_url,omitempty"`
}

// HandlerConfig contains Handler dependencies.
type HandlerConfig struct {
	Service  *Service
	Checkout PublicCheckout
	Logger   *slog.Logger
}

// NewHandler creates the reservations HTTP handler.
func NewHandler(
	cfg HandlerConfig,
) (*Handler, error) {
	if cfg.Service == nil {
		return nil, errors.New(
			"reservations service must not be nil",
		)
	}

	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}

	return &Handler{
		service:  cfg.Service,
		checkout: cfg.Checkout,

		logger: logging.Component(
			logger,
			"reservations_handler",
		),
	}, nil
}

// -------------------------------------------------------------------------
// Public Operations
// -------------------------------------------------------------------------

// PublicCreate creates a pending reservation.
//
// Pricing and availability are calculated authoritatively by the service.
// Callers cannot submit their own price.
//
// Expected route:
//
//	POST /api/v1/public/properties/{propertyID}/reservations
func (h *Handler) PublicCreate(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := reservationPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	var request reservationCreateRequest

	if err := decodeReservationJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if request.PaymentChoice != "" && request.PaymentChoice != "reserve" && request.PaymentChoice != "online" {
		httpserver.WriteError(w, r, apperrors.InvalidArgument("payment_choice must be reserve or online"))
		return
	}
	if request.PaymentChoice == "online" && h.checkout == nil {
		httpserver.WriteError(w, r, errors.New("online checkout is not configured"))
		return
	}

	input, err := request.input(
		SourceDirect,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	aggregate, err := h.service.CreatePublic(
		r.Context(),
		propertyID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	public := aggregate.Reservation.Public()
	var checkout *PublicCheckoutResult
	if request.PaymentChoice == "reserve" {
		confirmed, confirmErr := h.service.Confirm(r.Context(), propertyID, public.ID)
		if confirmErr != nil {
			h.logger.ErrorContext(r.Context(), "could not confirm unpaid reservation", logging.Error(confirmErr))
			checkout = &PublicCheckoutResult{Status: "confirmation_failed"}
		} else {
			public = confirmed.Public()
			checkout = &PublicCheckoutResult{Status: "unpaid"}
		}
	} else if request.PaymentChoice == "online" {
		result, checkoutErr := h.checkout.StartPublicCheckout(r.Context(), propertyID, public.ID)
		if checkoutErr != nil {
			h.logger.ErrorContext(r.Context(), "public checkout failed", logging.Error(checkoutErr))
			checkout = &PublicCheckoutResult{Status: "failed"}
		} else {
			checkout = &result
			if result.Status == "simulated" {
				confirmed, getErr := h.service.Get(r.Context(), propertyID, public.ID)
				if getErr != nil {
					h.logger.ErrorContext(r.Context(), "could not retrieve simulated reservation", logging.Error(getErr))
					checkout = &PublicCheckoutResult{Status: "failed"}
				} else {
					public = confirmed.Public()
				}
			}
		}
	}

	setPrivateReservationResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusCreated,
		struct {
			PublicReservation
			Checkout *PublicCheckoutResult `json:"checkout,omitempty"`
		}{public, checkout},
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// PublicGetByConfirmationCode retrieves a guest-facing reservation.
//
// This handler only provides the representation boundary. Routes should attach
// appropriate guest verification or signed-reference middleware before
// exposing this endpoint publicly.
//
// Expected route:
//
//	GET /api/v1/public/properties/{propertyID}/reservations/{confirmationCode}
func (h *Handler) PublicGetByConfirmationCode(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := reservationPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	confirmationCode := NormalizeConfirmationCode(
		r.PathValue("confirmationCode"),
	)

	if confirmationCode == "" {
		httpserver.WriteError(
			w,
			r,
			apperrors.InvalidArgument(
				"confirmation code is required",
			).WithDetails(
				map[string]any{
					"confirmationCode": "is required",
				},
			),
		)
		return
	}

	reservation, err :=
		h.service.GetPublicByConfirmationCode(
			r.Context(),
			propertyID,
			confirmationCode,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivateReservationResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		reservation,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Staff Reservation Creation
// -------------------------------------------------------------------------

// StaffCreate creates a reservation through an authenticated staff workflow.
//
// Expected route:
//
//	POST /api/v1/properties/{propertyID}/reservations
func (h *Handler) StaffCreate(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := reservationPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	var request reservationCreateRequest

	if err := decodeReservationJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	source := ParseSource(
		request.Source,
	)

	if source == "" {
		source = SourceStaff
	}

	input, err := request.input(source)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	aggregate, err := h.service.Create(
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
		aggregate,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Staff Retrieval
// -------------------------------------------------------------------------

// GetReservation returns one staff-facing reservation.
func (h *Handler) GetReservation(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, reservationID, ok :=
		reservationIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	reservation, err := h.service.Get(
		r.Context(),
		propertyID,
		reservationID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		reservation,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// GetAggregate returns a reservation with inventory and nightly price
// snapshots.
func (h *Handler) GetAggregate(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, reservationID, ok :=
		reservationIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	aggregate, err := h.service.GetAggregate(
		r.Context(),
		propertyID,
		reservationID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		aggregate,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// ListReservations returns the property reservation directory.
func (h *Handler) ListReservations(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := reservationPathID(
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

	filter, err := parseReservationListFilter(
		r,
		propertyID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	reservations, meta, err := h.service.List(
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
		reservations,
		meta,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Staff Updates
// -------------------------------------------------------------------------

// UpdateReservation updates guest/contact metadata.
func (h *Handler) UpdateReservation(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, reservationID, ok :=
		reservationIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request reservationUpdateRequest

	if err := decodeReservationJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	reservation, err := h.service.Update(
		r.Context(),
		propertyID,
		reservationID,
		request.input(),
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		reservation,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// ChangeStay changes dates, occupancy, and units.
//
// The service reruns availability and pricing before committing the change.
func (h *Handler) ChangeStay(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, reservationID, ok :=
		reservationIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request reservationChangeStayRequest

	if err := decodeReservationJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	change, err := request.input()
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	aggregate, err := h.service.ChangeStay(
		r.Context(),
		propertyID,
		reservationID,
		change,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		aggregate,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// ConfirmReservation confirms a pending reservation.
func (h *Handler) ConfirmReservation(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, reservationID, ok :=
		reservationIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	reservation, err := h.service.Confirm(
		r.Context(),
		propertyID,
		reservationID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		reservation,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// CancelReservation cancels a reservation and releases its inventory.
func (h *Handler) CancelReservation(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, reservationID, ok :=
		reservationIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request reservationCancellationRequest

	if err := decodeReservationJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	reservation, err := h.service.Cancel(
		r.Context(),
		propertyID,
		reservationID,
		Cancellation{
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
		reservation,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// DeleteReservation soft-deletes an already-cancelled reservation.
func (h *Handler) DeleteReservation(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, reservationID, ok :=
		reservationIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	if err := h.service.SoftDelete(
		r.Context(),
		propertyID,
		reservationID,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	httpserver.WriteNoContent(w)
}

// -------------------------------------------------------------------------
// Request DTOs
// -------------------------------------------------------------------------

type reservationCreateRequest struct {
	PaymentChoice string `json:"payment_choice"`
	RoomTypeID    string `json:"room_type_id"`
	RatePlanID    string `json:"rate_plan_id"`

	CheckIn  string `json:"check_in"`
	CheckOut string `json:"check_out"`

	Adults   int `json:"adults"`
	Children int `json:"children"`

	Units int `json:"units"`

	GuestFirstName         string  `json:"guest_first_name"`
	GuestLastName          string  `json:"guest_last_name"`
	GuestEmail             *string `json:"guest_email"`
	GuestPhone             *string `json:"guest_phone"`
	GuestTravelFromCountry *string `json:"guest_travel_from_country"`
	GuestTravelToCountry   *string `json:"guest_travel_to_country"`

	SpecialRequests *string `json:"special_requests"`

	Source string `json:"source"`

	ExternalReference *string `json:"external_reference"`
}

type reservationUpdateRequest struct {
	GuestFirstName         string  `json:"guest_first_name"`
	GuestLastName          string  `json:"guest_last_name"`
	GuestEmail             *string `json:"guest_email"`
	GuestPhone             *string `json:"guest_phone"`
	GuestTravelFromCountry *string `json:"guest_travel_from_country"`
	GuestTravelToCountry   *string `json:"guest_travel_to_country"`

	SpecialRequests *string `json:"special_requests"`

	ExternalReference *string `json:"external_reference"`
}

type reservationChangeStayRequest struct {
	CheckIn  string `json:"check_in"`
	CheckOut string `json:"check_out"`

	Adults   int `json:"adults"`
	Children int `json:"children"`

	Units int `json:"units"`
}

type reservationCancellationRequest struct {
	Reason *string `json:"reason"`
}

func (r reservationCreateRequest) input(
	defaultSource Source,
) (CreateReservationInput, error) {
	roomTypeID, err := parseReservationID(
		r.RoomTypeID,
		"room_type_id",
		"room type",
	)
	if err != nil {
		return CreateReservationInput{}, err
	}

	ratePlanID, err := parseReservationID(
		r.RatePlanID,
		"rate_plan_id",
		"rate plan",
	)
	if err != nil {
		return CreateReservationInput{}, err
	}

	stay, err := parseReservationStay(
		r.CheckIn,
		r.CheckOut,
	)
	if err != nil {
		return CreateReservationInput{}, err
	}

	source := ParseSource(r.Source)
	if source == "" {
		source = defaultSource
	}

	if !source.Valid() {
		return CreateReservationInput{},
			apperrors.InvalidArgument(
				"reservation source is invalid",
			).WithDetails(
				map[string]any{
					"source": "contains an unsupported value",
				},
			)
	}

	input := CreateReservationInput{
		RoomTypeID: roomTypeID,
		RatePlanID: ratePlanID,

		Stay: stay,

		Occupancy: Occupancy{
			Adults:   r.Adults,
			Children: r.Children,
		},

		Units: r.Units,

		Guest: Guest{
			FirstName:         r.GuestFirstName,
			LastName:          r.GuestLastName,
			Email:             r.GuestEmail,
			Phone:             r.GuestPhone,
			TravelFromCountry: r.GuestTravelFromCountry,
			TravelToCountry:   r.GuestTravelToCountry,
		},

		SpecialRequests: r.SpecialRequests,

		Source: source,

		ExternalReference: r.ExternalReference,
	}

	if input.Units == 0 {
		input.Units = 1
	}

	return input, nil
}

func (r reservationUpdateRequest) input() UpdateReservation {
	return UpdateReservation{
		Guest: Guest{
			FirstName:         r.GuestFirstName,
			LastName:          r.GuestLastName,
			Email:             r.GuestEmail,
			Phone:             r.GuestPhone,
			TravelFromCountry: r.GuestTravelFromCountry,
			TravelToCountry:   r.GuestTravelToCountry,
		},

		SpecialRequests: r.SpecialRequests,

		ExternalReference: r.ExternalReference,
	}
}

func (r reservationChangeStayRequest) input() (
	ChangeStay,
	error,
) {
	stay, err := parseReservationStay(
		r.CheckIn,
		r.CheckOut,
	)
	if err != nil {
		return ChangeStay{}, err
	}

	units := r.Units
	if units == 0 {
		units = 1
	}

	change := ChangeStay{
		Stay: stay,

		Occupancy: Occupancy{
			Adults:   r.Adults,
			Children: r.Children,
		},

		Units: units,
	}

	if err := ValidateChangeStay(change); err != nil {
		return ChangeStay{}, err
	}

	return change, nil
}

// -------------------------------------------------------------------------
// List Filters
// -------------------------------------------------------------------------

func parseReservationListFilter(
	r *http.Request,
	propertyID identifiers.ID,
) (ListFilter, error) {
	query := r.URL.Query()

	filter := ListFilter{
		PropertyID: propertyID,

		Search: strings.TrimSpace(
			query.Get("search"),
		),
	}

	if rawRoomTypeID := strings.TrimSpace(
		query.Get("room_type_id"),
	); rawRoomTypeID != "" {
		roomTypeID, err := parseReservationID(
			rawRoomTypeID,
			"room_type_id",
			"room type",
		)
		if err != nil {
			return ListFilter{}, err
		}

		filter.RoomTypeID = &roomTypeID
	}

	if rawRatePlanID := strings.TrimSpace(
		query.Get("rate_plan_id"),
	); rawRatePlanID != "" {
		ratePlanID, err := parseReservationID(
			rawRatePlanID,
			"rate_plan_id",
			"rate plan",
		)
		if err != nil {
			return ListFilter{}, err
		}

		filter.RatePlanID = &ratePlanID
	}

	if rawStatus := strings.TrimSpace(
		query.Get("status"),
	); rawStatus != "" {
		status := ParseStatus(rawStatus)

		if err := ValidateStatus(status); err != nil {
			return ListFilter{}, err
		}

		filter.Status = &status
	}

	if rawSource := strings.TrimSpace(
		query.Get("source"),
	); rawSource != "" {
		source := ParseSource(rawSource)

		if err := ValidateSource(source); err != nil {
			return ListFilter{}, err
		}

		filter.Source = &source
	}

	checkIn := strings.TrimSpace(
		query.Get("check_in"),
	)

	checkOut := strings.TrimSpace(
		query.Get("check_out"),
	)

	if checkIn != "" || checkOut != "" {
		stay, err := parseReservationStay(
			checkIn,
			checkOut,
		)
		if err != nil {
			return ListFilter{}, err
		}

		filter.StayOverlapping = &stay
	}

	if value := strings.TrimSpace(
		query.Get("confirmation_code"),
	); value != "" {
		value = NormalizeConfirmationCode(value)
		filter.ConfirmationCode = &value
	}

	if value := strings.TrimSpace(
		query.Get("guest_email"),
	); value != "" {
		value = NormalizeEmail(value)
		filter.GuestEmail = &value
	}

	includeDeleted, err :=
		parseReservationOptionalBool(
			query.Get("include_deleted"),
			"include_deleted",
		)
	if err != nil {
		return ListFilter{}, err
	}

	filter.IncludeDeleted = includeDeleted

	if err := ValidateListFilter(filter); err != nil {
		return ListFilter{}, err
	}

	return filter, nil
}

// -------------------------------------------------------------------------
// Path Helpers
// -------------------------------------------------------------------------

func reservationIDsFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (
	identifiers.ID,
	identifiers.ID,
	bool,
) {
	propertyID, ok := reservationPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return "", "", false
	}

	reservationID, ok := reservationPathID(
		w,
		r,
		"reservationID",
		"reservation",
	)
	if !ok {
		return "", "", false
	}

	return propertyID, reservationID, true
}

func reservationPathID(
	w http.ResponseWriter,
	r *http.Request,
	pathName string,
	resource string,
) (identifiers.ID, bool) {
	id, err := parseReservationID(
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

func parseReservationID(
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
// Date Parsing
// -------------------------------------------------------------------------

func parseReservationStay(
	checkInValue string,
	checkOutValue string,
) (Stay, error) {
	checkIn, err := parseReservationDate(
		checkInValue,
		"check_in",
	)
	if err != nil {
		return Stay{}, err
	}

	checkOut, err := parseReservationDate(
		checkOutValue,
		"check_out",
	)
	if err != nil {
		return Stay{}, err
	}

	stay := NormalizeStay(
		Stay{
			CheckIn:  checkIn,
			CheckOut: checkOut,
		},
	)

	if !stay.Valid() {
		return Stay{}, ErrInvalidStay(stay)
	}

	return stay, nil
}

func parseReservationDate(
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
		reservationDateLayout,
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

func parseReservationOptionalBool(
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
// JSON Decoding
// -------------------------------------------------------------------------

func decodeReservationJSON(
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
		maxReservationRequestBodyBytes,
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

func setPrivateReservationResponseHeaders(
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
		"failed to encode reservation response",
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
