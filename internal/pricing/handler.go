package pricing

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
	maxPricingRequestBodyBytes int64 = 128 * 1024

	pricingDateLayout = "2006-01-02"
)

// Handler exposes rate-plan, room-type-rate, and stay-pricing operations.
//
// Authentication and authorization are applied by routes rather than being
// hard-coded here.
type Handler struct {
	service *Service
	logger  *slog.Logger
}

// HandlerConfig contains dependencies required by Handler.
type HandlerConfig struct {
	Service *Service
	Logger  *slog.Logger
}

// NewHandler creates the pricing HTTP handler.
func NewHandler(
	cfg HandlerConfig,
) (*Handler, error) {
	if cfg.Service == nil {
		return nil, errors.New(
			"pricing service must not be nil",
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
			"pricing_handler",
		),
	}, nil
}

// -------------------------------------------------------------------------
// Public Pricing
// -------------------------------------------------------------------------

// PublicGetRatePlanByCode returns one publicly visible rate plan.
//
// Expected route:
//
//	GET /api/v1/public/properties/{propertyID}/rate-plans/{code}
func (h *Handler) PublicGetRatePlanByCode(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := pricingPathID(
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
				"rate plan code is required",
			).WithDetails(
				map[string]any{
					"code": "is required",
				},
			),
		)
		return
	}

	ratePlan, err :=
		h.service.GetPublicRatePlanByCode(
			r.Context(),
			propertyID,
			code,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPublicPricingResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		ratePlan,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// PublicPriceStay calculates accommodation pricing.
//
// This endpoint prices the requested stay but does not claim that inventory is
// available.
//
// Expected route:
//
//	POST /api/v1/public/properties/{propertyID}/pricing/stay
func (h *Handler) PublicPriceStay(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := pricingPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	var request stayPriceRequest

	if err := decodePricingJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input, err := request.input(
		propertyID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	// Public callers do not supply an authoritative server timestamp.
	input.BookedAt = time.Now().UTC()

	price, err := h.service.PriceStay(
		r.Context(),
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPublicPricingResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		price,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Rate Plans
// -------------------------------------------------------------------------

// CreateRatePlan creates a property rate plan.
//
// Expected route:
//
//	POST /api/v1/properties/{propertyID}/rate-plans
func (h *Handler) CreateRatePlan(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := pricingPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	var request ratePlanWriteRequest

	if err := decodePricingJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	ratePlan, err := h.service.CreateRatePlan(
		r.Context(),
		propertyID,
		request.createInput(),
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusCreated,
		ratePlan,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// GetRatePlan returns one staff-facing rate plan.
func (h *Handler) GetRatePlan(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ratePlanID, ok :=
		ratePlanIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	ratePlan, err := h.service.GetRatePlan(
		r.Context(),
		propertyID,
		ratePlanID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		ratePlan,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// ListRatePlans returns property rate plans.
func (h *Handler) ListRatePlans(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := pricingPathID(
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

	filter, err := parseRatePlanListFilter(
		r,
		propertyID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	ratePlans, meta, err :=
		h.service.ListRatePlans(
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
		ratePlans,
		meta,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// UpdateRatePlan replaces mutable rate-plan configuration.
func (h *Handler) UpdateRatePlan(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ratePlanID, ok :=
		ratePlanIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request ratePlanWriteRequest

	if err := decodePricingJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	ratePlan, err := h.service.UpdateRatePlan(
		r.Context(),
		propertyID,
		ratePlanID,
		request.updateInput(),
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		ratePlan,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// ActivateRatePlan activates a rate plan.
func (h *Handler) ActivateRatePlan(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleRatePlanMutation(
		w,
		r,
		h.service.ActivateRatePlan,
	)
}

// SetRatePlanInactive makes a rate plan inactive.
func (h *Handler) SetRatePlanInactive(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleRatePlanMutation(
		w,
		r,
		h.service.SetRatePlanInactive,
	)
}

// PublishRatePlan makes a rate plan public.
func (h *Handler) PublishRatePlan(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleRatePlanMutation(
		w,
		r,
		h.service.PublishRatePlan,
	)
}

// UnpublishRatePlan removes public visibility.
func (h *Handler) UnpublishRatePlan(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleRatePlanMutation(
		w,
		r,
		h.service.UnpublishRatePlan,
	)
}

// DeactivateRatePlan administratively deactivates a rate plan.
func (h *Handler) DeactivateRatePlan(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleRatePlanMutation(
		w,
		r,
		h.service.DeactivateRatePlan,
	)
}

// ReactivateRatePlan clears administrative deactivation.
func (h *Handler) ReactivateRatePlan(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleRatePlanMutation(
		w,
		r,
		h.service.ReactivateRatePlan,
	)
}

// DeleteRatePlan soft-deletes a rate plan.
func (h *Handler) DeleteRatePlan(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ratePlanID, ok :=
		ratePlanIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	if err := h.service.SoftDeleteRatePlan(
		r.Context(),
		propertyID,
		ratePlanID,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	httpserver.WriteNoContent(w)
}

// -------------------------------------------------------------------------
// Room-Type Rates
// -------------------------------------------------------------------------

// CreateRoomTypeRate creates one pricing interval.
//
// Expected route:
//
//	POST /api/v1/properties/{propertyID}/room-type-rates
func (h *Handler) CreateRoomTypeRate(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := pricingPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	var request roomTypeRateCreateRequest

	if err := decodePricingJSON(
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

	rate, err := h.service.CreateRoomTypeRate(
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
		rate,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// GetRoomTypeRate returns one price record.
func (h *Handler) GetRoomTypeRate(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, rateID, ok :=
		roomTypeRateIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	rate, err := h.service.GetRoomTypeRate(
		r.Context(),
		propertyID,
		rateID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		rate,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// ListRoomTypeRates returns pricing intervals.
func (h *Handler) ListRoomTypeRates(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := pricingPathID(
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

	filter, err := parseRoomTypeRateListFilter(
		r,
		propertyID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	rates, meta, err :=
		h.service.ListRoomTypeRates(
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
		rates,
		meta,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// UpdateRoomTypeRate updates a pricing interval.
func (h *Handler) UpdateRoomTypeRate(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, rateID, ok :=
		roomTypeRateIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request roomTypeRateUpdateRequest

	if err := decodePricingJSON(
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

	rate, err := h.service.UpdateRoomTypeRate(
		r.Context(),
		propertyID,
		rateID,
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		rate,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// ActivateRoomTypeRate activates a price interval.
func (h *Handler) ActivateRoomTypeRate(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleRoomTypeRateMutation(
		w,
		r,
		h.service.ActivateRoomTypeRate,
	)
}

// SetRoomTypeRateInactive makes a price interval inactive.
func (h *Handler) SetRoomTypeRateInactive(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleRoomTypeRateMutation(
		w,
		r,
		h.service.SetRoomTypeRateInactive,
	)
}

// DeactivateRoomTypeRate deactivates a price interval.
func (h *Handler) DeactivateRoomTypeRate(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleRoomTypeRateMutation(
		w,
		r,
		h.service.DeactivateRoomTypeRate,
	)
}

// ReactivateRoomTypeRate clears rate deactivation.
func (h *Handler) ReactivateRoomTypeRate(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleRoomTypeRateMutation(
		w,
		r,
		h.service.ReactivateRoomTypeRate,
	)
}

// DeleteRoomTypeRate soft-deletes a price interval.
func (h *Handler) DeleteRoomTypeRate(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, rateID, ok :=
		roomTypeRateIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	if err := h.service.SoftDeleteRoomTypeRate(
		r.Context(),
		propertyID,
		rateID,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	httpserver.WriteNoContent(w)
}

// -------------------------------------------------------------------------
// Request DTOs
// -------------------------------------------------------------------------

type ratePlanWriteRequest struct {
	Name        string  `json:"name"`
	Code        string  `json:"code"`
	Description *string `json:"description"`

	Status string `json:"status"`

	Currency string `json:"currency"`

	MinimumNights int  `json:"minimum_nights"`
	MaximumNights *int `json:"maximum_nights"`

	MinimumAdvanceDays int  `json:"minimum_advance_days"`
	MaximumAdvanceDays *int `json:"maximum_advance_days"`

	BreakfastIncluded bool `json:"breakfast_included"`
	Refundable        bool `json:"refundable"`

	CancellationPolicy *string `json:"cancellation_policy"`

	PublicVisible bool `json:"public_visible"`

	SortOrder int `json:"sort_order"`
}

type roomTypeRateCreateRequest struct {
	RoomTypeID string `json:"room_type_id"`
	RatePlanID string `json:"rate_plan_id"`

	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`

	NightlyRate string `json:"nightly_rate"`

	Currency string `json:"currency"`

	AdditionalAdultRate string `json:"additional_adult_rate"`
	AdditionalChildRate string `json:"additional_child_rate"`

	IncludedAdults   int `json:"included_adults"`
	IncludedChildren int `json:"included_children"`

	Status string `json:"status"`
}

type roomTypeRateUpdateRequest struct {
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`

	NightlyRate string `json:"nightly_rate"`

	Currency string `json:"currency"`

	AdditionalAdultRate string `json:"additional_adult_rate"`
	AdditionalChildRate string `json:"additional_child_rate"`

	IncludedAdults   int `json:"included_adults"`
	IncludedChildren int `json:"included_children"`
}

type stayPriceRequest struct {
	RoomTypeID string `json:"room_type_id"`
	RatePlanID string `json:"rate_plan_id"`

	CheckIn  string `json:"check_in"`
	CheckOut string `json:"check_out"`

	Adults   int `json:"adults"`
	Children int `json:"children"`
}

func (r ratePlanWriteRequest) createInput() CreateRatePlanInput {
	return CreateRatePlanInput{
		Name:        r.Name,
		Code:        r.Code,
		Description: r.Description,

		Status: ParseStatus(
			r.Status,
		),

		Currency: r.Currency,

		StayRestrictions: StayRestrictions{
			MinimumNights: r.MinimumNights,
			MaximumNights: r.MaximumNights,
		},

		BookingWindow: BookingWindow{
			MinimumAdvanceDays: r.MinimumAdvanceDays,

			MaximumAdvanceDays: r.MaximumAdvanceDays,
		},

		BreakfastIncluded: r.BreakfastIncluded,

		Refundable: r.Refundable,

		CancellationPolicy: r.CancellationPolicy,

		PublicVisible: r.PublicVisible,

		SortOrder: r.SortOrder,
	}
}

func (r ratePlanWriteRequest) updateInput() UpdateRatePlan {
	return UpdateRatePlan{
		Name:        r.Name,
		Code:        r.Code,
		Description: r.Description,

		Currency: r.Currency,

		StayRestrictions: StayRestrictions{
			MinimumNights: r.MinimumNights,
			MaximumNights: r.MaximumNights,
		},

		BookingWindow: BookingWindow{
			MinimumAdvanceDays: r.MinimumAdvanceDays,

			MaximumAdvanceDays: r.MaximumAdvanceDays,
		},

		BreakfastIncluded: r.BreakfastIncluded,

		Refundable: r.Refundable,

		CancellationPolicy: r.CancellationPolicy,

		SortOrder: r.SortOrder,
	}
}

func (r roomTypeRateCreateRequest) input() (
	CreateRoomTypeRateInput,
	error,
) {
	roomTypeID, err := identifiers.Parse(
		strings.TrimSpace(
			r.RoomTypeID,
		),
	)
	if err != nil {
		return CreateRoomTypeRateInput{},
			invalidPricingID(
				"room_type_id",
				"room type",
			)
	}

	ratePlanID, err := identifiers.Parse(
		strings.TrimSpace(
			r.RatePlanID,
		),
	)
	if err != nil {
		return CreateRoomTypeRateInput{},
			invalidPricingID(
				"rate_plan_id",
				"rate plan",
			)
	}

	period, err := parsePricingPeriod(
		r.StartDate,
		r.EndDate,
	)
	if err != nil {
		return CreateRoomTypeRateInput{}, err
	}

	nightlyRate, adultRate, childRate, err :=
		parsePricingMoneySet(
			r.NightlyRate,
			r.AdditionalAdultRate,
			r.AdditionalChildRate,
		)
	if err != nil {
		return CreateRoomTypeRateInput{}, err
	}

	return CreateRoomTypeRateInput{
		RoomTypeID: roomTypeID,
		RatePlanID: ratePlanID,

		Period: period,

		NightlyRate: nightlyRate,

		Currency: r.Currency,

		OccupancyPricing: OccupancyPricing{
			IncludedAdults: r.IncludedAdults,

			IncludedChildren: r.IncludedChildren,

			AdditionalAdultRate: adultRate,

			AdditionalChildRate: childRate,
		},

		Status: ParseStatus(
			r.Status,
		),
	}, nil
}

func (r roomTypeRateUpdateRequest) input() (
	UpdateRoomTypeRate,
	error,
) {
	period, err := parsePricingPeriod(
		r.StartDate,
		r.EndDate,
	)
	if err != nil {
		return UpdateRoomTypeRate{}, err
	}

	nightlyRate, adultRate, childRate, err :=
		parsePricingMoneySet(
			r.NightlyRate,
			r.AdditionalAdultRate,
			r.AdditionalChildRate,
		)
	if err != nil {
		return UpdateRoomTypeRate{}, err
	}

	return UpdateRoomTypeRate{
		Period: period,

		NightlyRate: nightlyRate,

		Currency: r.Currency,

		OccupancyPricing: OccupancyPricing{
			IncludedAdults: r.IncludedAdults,

			IncludedChildren: r.IncludedChildren,

			AdditionalAdultRate: adultRate,

			AdditionalChildRate: childRate,
		},
	}, nil
}

func (r stayPriceRequest) input(
	propertyID identifiers.ID,
) (StayPriceInput, error) {
	roomTypeID, err := identifiers.Parse(
		strings.TrimSpace(
			r.RoomTypeID,
		),
	)
	if err != nil {
		return StayPriceInput{},
			invalidPricingID(
				"room_type_id",
				"room type",
			)
	}

	ratePlanID, err := identifiers.Parse(
		strings.TrimSpace(
			r.RatePlanID,
		),
	)
	if err != nil {
		return StayPriceInput{},
			invalidPricingID(
				"rate_plan_id",
				"rate plan",
			)
	}

	checkIn, err := parsePricingDate(
		r.CheckIn,
		"check_in",
	)
	if err != nil {
		return StayPriceInput{}, err
	}

	checkOut, err := parsePricingDate(
		r.CheckOut,
		"check_out",
	)
	if err != nil {
		return StayPriceInput{}, err
	}

	return StayPriceInput{
		PropertyID: propertyID,

		RoomTypeID: roomTypeID,
		RatePlanID: ratePlanID,

		CheckIn:  checkIn,
		CheckOut: checkOut,

		Adults:   r.Adults,
		Children: r.Children,
	}, nil
}

// -------------------------------------------------------------------------
// Filters
// -------------------------------------------------------------------------

func parseRatePlanListFilter(
	r *http.Request,
	propertyID identifiers.ID,
) (RatePlanListFilter, error) {
	query := r.URL.Query()

	filter := RatePlanListFilter{
		PropertyID: propertyID,

		Search: strings.TrimSpace(
			query.Get("search"),
		),
	}

	if rawStatus := strings.TrimSpace(
		query.Get("status"),
	); rawStatus != "" {
		status := ParseStatus(rawStatus)

		if err := ValidateStatus(status); err != nil {
			return RatePlanListFilter{}, err
		}

		filter.Status = &status
	}

	if rawCurrency := strings.TrimSpace(
		query.Get("currency"),
	); rawCurrency != "" {
		currency := NormalizeCurrency(
			rawCurrency,
		)

		filter.Currency = &currency
	}

	var err error

	filter.PublicOnly, err =
		parsePricingOptionalBool(
			query.Get("public_only"),
			"public_only",
		)
	if err != nil {
		return RatePlanListFilter{}, err
	}

	filter.IncludeDeactivated, err =
		parsePricingOptionalBool(
			query.Get("include_deactivated"),
			"include_deactivated",
		)
	if err != nil {
		return RatePlanListFilter{}, err
	}

	filter.IncludeDeleted, err =
		parsePricingOptionalBool(
			query.Get("include_deleted"),
			"include_deleted",
		)
	if err != nil {
		return RatePlanListFilter{}, err
	}

	return filter, nil
}

func parseRoomTypeRateListFilter(
	r *http.Request,
	propertyID identifiers.ID,
) (RoomTypeRateListFilter, error) {
	query := r.URL.Query()

	filter := RoomTypeRateListFilter{
		PropertyID: propertyID,
	}

	if rawRoomTypeID := strings.TrimSpace(
		query.Get("room_type_id"),
	); rawRoomTypeID != "" {
		id, err := identifiers.Parse(
			rawRoomTypeID,
		)
		if err != nil {
			return RoomTypeRateListFilter{},
				invalidPricingID(
					"room_type_id",
					"room type",
				)
		}

		filter.RoomTypeID = &id
	}

	if rawRatePlanID := strings.TrimSpace(
		query.Get("rate_plan_id"),
	); rawRatePlanID != "" {
		id, err := identifiers.Parse(
			rawRatePlanID,
		)
		if err != nil {
			return RoomTypeRateListFilter{},
				invalidPricingID(
					"rate_plan_id",
					"rate plan",
				)
		}

		filter.RatePlanID = &id
	}

	if rawStatus := strings.TrimSpace(
		query.Get("status"),
	); rawStatus != "" {
		status := ParseStatus(rawStatus)

		if err := ValidateStatus(status); err != nil {
			return RoomTypeRateListFilter{}, err
		}

		filter.Status = &status
	}

	if rawCurrency := strings.TrimSpace(
		query.Get("currency"),
	); rawCurrency != "" {
		currency := NormalizeCurrency(
			rawCurrency,
		)

		filter.Currency = &currency
	}

	startDate := strings.TrimSpace(
		query.Get("start_date"),
	)

	endDate := strings.TrimSpace(
		query.Get("end_date"),
	)

	if startDate != "" || endDate != "" {
		period, err := parsePricingPeriod(
			startDate,
			endDate,
		)
		if err != nil {
			return RoomTypeRateListFilter{}, err
		}

		filter.OverlappingPeriod = &period
	}

	var err error

	filter.IncludeDeactivated, err =
		parsePricingOptionalBool(
			query.Get("include_deactivated"),
			"include_deactivated",
		)
	if err != nil {
		return RoomTypeRateListFilter{}, err
	}

	filter.IncludeDeleted, err =
		parsePricingOptionalBool(
			query.Get("include_deleted"),
			"include_deleted",
		)
	if err != nil {
		return RoomTypeRateListFilter{}, err
	}

	if err := ValidateRateListFilter(
		filter,
	); err != nil {
		return RoomTypeRateListFilter{}, err
	}

	return filter, nil
}

// -------------------------------------------------------------------------
// Date / Money Parsing
// -------------------------------------------------------------------------

func parsePricingPeriod(
	startText string,
	endText string,
) (RatePeriod, error) {
	start, err := parsePricingDate(
		startText,
		"start_date",
	)
	if err != nil {
		return RatePeriod{}, err
	}

	end, err := parsePricingDate(
		endText,
		"end_date",
	)
	if err != nil {
		return RatePeriod{}, err
	}

	period := NormalizeRatePeriod(
		RatePeriod{
			StartDate: start,
			EndDate:   end,
		},
	)

	if !period.Valid() {
		return RatePeriod{},
			ErrInvalidRatePeriod(period)
	}

	return period, nil
}

func parsePricingDate(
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
		pricingDateLayout,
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

func parsePricingMoneySet(
	nightlyText string,
	adultText string,
	childText string,
) (
	Money,
	Money,
	Money,
	error,
) {
	nightly, err := parseRequiredPricingMoney(
		nightlyText,
		"nightly_rate",
	)
	if err != nil {
		return Money{}, Money{}, Money{}, err
	}

	adult, err := parseOptionalPricingMoney(
		adultText,
		"additional_adult_rate",
	)
	if err != nil {
		return Money{}, Money{}, Money{}, err
	}

	child, err := parseOptionalPricingMoney(
		childText,
		"additional_child_rate",
	)
	if err != nil {
		return Money{}, Money{}, Money{}, err
	}

	return nightly, adult, child, nil
}

func parseRequiredPricingMoney(
	value string,
	field string,
) (Money, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return Money{},
			apperrors.InvalidArgument(
				field + " is required",
			).WithDetails(
				map[string]any{
					field: "is required",
				},
			)
	}

	amount, err := ParseMoney(value)
	if err != nil {
		return Money{},
			invalidMoneyError(
				field,
			)
	}

	return amount, nil
}

func parseOptionalPricingMoney(
	value string,
	field string,
) (Money, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return Money{}, nil
	}

	amount, err := ParseMoney(value)
	if err != nil {
		return Money{},
			invalidMoneyError(
				field,
			)
	}

	return amount, nil
}

func invalidMoneyError(
	field string,
) error {
	return apperrors.InvalidArgument(
		field + " is invalid",
	).WithDetails(
		map[string]any{
			field: "must be an exact decimal string with at most two decimal places",
		},
	)
}

// -------------------------------------------------------------------------
// Path Helpers
// -------------------------------------------------------------------------

func ratePlanIDsFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (
	identifiers.ID,
	identifiers.ID,
	bool,
) {
	propertyID, ok := pricingPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return "", "", false
	}

	ratePlanID, ok := pricingPathID(
		w,
		r,
		"ratePlanID",
		"rate plan",
	)
	if !ok {
		return "", "", false
	}

	return propertyID, ratePlanID, true
}

func roomTypeRateIDsFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (
	identifiers.ID,
	identifiers.ID,
	bool,
) {
	propertyID, ok := pricingPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return "", "", false
	}

	rateID, ok := pricingPathID(
		w,
		r,
		"rateID",
		"room type rate",
	)
	if !ok {
		return "", "", false
	}

	return propertyID, rateID, true
}

func pricingPathID(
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
			invalidPricingID(
				pathName,
				resource,
			),
		)

		return "", false
	}

	return id, true
}

func invalidPricingID(
	field string,
	resource string,
) error {
	return apperrors.InvalidArgument(
		resource + " id is invalid",
	).WithDetails(
		map[string]any{
			field: "must be a valid identifier",
		},
	)
}

// -------------------------------------------------------------------------
// Mutation Helpers
// -------------------------------------------------------------------------

type ratePlanMutation func(
	context.Context,
	identifiers.ID,
	identifiers.ID,
) (*RatePlan, error)

func (h *Handler) handleRatePlanMutation(
	w http.ResponseWriter,
	r *http.Request,
	mutation ratePlanMutation,
) {
	propertyID, ratePlanID, ok :=
		ratePlanIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	ratePlan, err := mutation(
		r.Context(),
		propertyID,
		ratePlanID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		ratePlan,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

type roomTypeRateMutation func(
	context.Context,
	identifiers.ID,
	identifiers.ID,
) (*RoomTypeRate, error)

func (h *Handler) handleRoomTypeRateMutation(
	w http.ResponseWriter,
	r *http.Request,
	mutation roomTypeRateMutation,
) {
	propertyID, rateID, ok :=
		roomTypeRateIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	rate, err := mutation(
		r.Context(),
		propertyID,
		rateID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		rate,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Query Helpers
// -------------------------------------------------------------------------

func parsePricingOptionalBool(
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

func decodePricingJSON(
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
		maxPricingRequestBodyBytes,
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

func setPublicPricingResponseHeaders(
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
		"failed to encode pricing response",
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
