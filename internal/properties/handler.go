package properties

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/configuration"
	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/httpserver"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/logging"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

const (
	maxPropertyRequestBodyBytes int64 = 128 * 1024

	wallClockLayout = "15:04"
)

// Handler exposes property, property-amenity, and property-image HTTP
// operations.
//
// Authentication and permission middleware are applied during route
// registration. Public handlers expose only publicly visible property data.
type Handler struct {
	service *Service
	logger  *slog.Logger
}

// HandlerConfig contains dependencies required by Handler.
type HandlerConfig struct {
	Service *Service
	Logger  *slog.Logger
}

// NewHandler creates the properties HTTP handler.
func NewHandler(
	cfg HandlerConfig,
) (*Handler, error) {
	if cfg.Service == nil {
		return nil, errors.New(
			"properties service must not be nil",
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
			"properties_handler",
		),
	}, nil
}

// -------------------------------------------------------------------------
// Public properties
// -------------------------------------------------------------------------

// PublicGetBySlug returns one publicly visible property.
//
// Expected route:
//
//	GET /api/v1/public/properties/{slug}
func (h *Handler) PublicGetBySlug(
	w http.ResponseWriter,
	r *http.Request,
) {
	slug := strings.TrimSpace(
		r.PathValue("slug"),
	)

	if slug == "" {
		httpserver.WriteError(
			w,
			r,
			apperrors.InvalidArgument(
				"property slug is required",
			).WithDetails(
				map[string]any{
					"slug": "is required",
				},
			),
		)
		return
	}

	property, err := h.service.GetPublicBySlug(
		r.Context(),
		slug,
	)
	if err != nil {
		httpserver.WriteError(
			w,
			r,
			err,
		)
		return
	}

	setPublicPropertyResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		property,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// PublicListByOrganization returns published properties in one active group.
//
// Expected route:
//
//	GET /api/v1/public/organizations/{organizationSlug}/properties
func (h *Handler) PublicListByOrganization(
	w http.ResponseWriter,
	r *http.Request,
) {
	organizationSlug := NormalizeSlug(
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

	page, err := pagination.ParseQuery(r.URL.Query())
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	location := strings.TrimSpace(r.URL.Query().Get("location"))
	if len(location) > 200 {
		httpserver.WriteError(
			w,
			r,
			apperrors.InvalidArgument("location must be 200 characters or fewer"),
		)
		return
	}

	items, meta, err := h.service.List(
		r.Context(),
		ListFilter{
			Search:           location,
			PublicOnly:       true,
			OrganizationSlug: organizationSlug,
		},
		page,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	publicItems := make([]PublicProperty, 0, len(items))
	for _, item := range items {
		publicItems = append(publicItems, item.Public(nil, nil))
	}

	setPublicPropertyResponseHeaders(w)
	if err := httpserver.WriteJSONWithMeta(
		w,
		http.StatusOK,
		publicItems,
		meta,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Property management
// -------------------------------------------------------------------------

// Create creates a property.
//
// Expected route:
//
//	POST /api/v1/properties
func (h *Handler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request propertyWriteRequest

	if err := decodePropertyJSON(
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

	property, err := h.service.Create(
		r.Context(),
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusCreated,
		property,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// Get returns one property for administrative/staff use.
//
// Expected route:
//
//	GET /api/v1/properties/{id}
func (h *Handler) Get(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := propertyIDFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	property, err := h.service.GetByID(
		r.Context(),
		propertyID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		property,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

func (h *Handler) GetConfiguration(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := propertyIDFromRequest(w, r)
	if !ok {
		return
	}
	result, err := h.service.GetConfiguration(r.Context(), propertyID)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	if err := httpserver.WriteJSON(w, http.StatusOK, result); err != nil {
		h.writeResponseFailure(r, err)
	}
}

func (h *Handler) UpdateConfiguration(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request struct {
		Overrides configuration.Settings `json:"overrides"`
	}
	if err := decodePropertyJSON(w, r, &request); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	propertyID, ok := propertyIDFromRequest(w, r)
	if !ok {
		return
	}
	result, err := h.service.UpdateConfigurationOverrides(
		r.Context(),
		propertyID,
		request.Overrides,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	if err := httpserver.WriteJSON(w, http.StatusOK, result); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// List returns a paginated property directory.
//
// Expected route:
//
//	GET /api/v1/properties
func (h *Handler) List(
	w http.ResponseWriter,
	r *http.Request,
) {
	page, err := pagination.ParseQuery(
		r.URL.Query(),
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	filter, err := parsePropertyListFilter(r)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	userID, ok := ListUserIDFromContext(r.Context())
	if !ok {
		httpserver.WriteError(
			w,
			r,
			apperrors.Internal(
				errors.New("property directory user scope is missing"),
			).WithOperation("properties.list"),
		)
		return
	}
	filter.UserID = userID

	properties, meta, err := h.service.List(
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
		properties,
		meta,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// Update updates mutable property configuration.
//
// Expected route:
//
//	PUT /api/v1/properties/{id}
func (h *Handler) Update(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := propertyIDFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	var request propertyWriteRequest

	if err := decodePropertyJSON(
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

	property, err := h.service.Update(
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
		http.StatusOK,
		property,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// Activate activates a property.
//
// Expected route:
//
//	POST /api/v1/properties/{id}/activate
func (h *Handler) Activate(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handlePropertyMutation(
		w,
		r,
		h.service.Activate,
	)
}

// SetInactive makes a property operationally inactive.
//
// Expected route:
//
//	POST /api/v1/properties/{id}/set-inactive
func (h *Handler) SetInactive(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handlePropertyMutation(
		w,
		r,
		h.service.SetInactive,
	)
}

// Publish makes an eligible property publicly visible.
//
// Expected route:
//
//	POST /api/v1/properties/{id}/publish
func (h *Handler) Publish(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handlePropertyMutation(
		w,
		r,
		h.service.Publish,
	)
}

// Unpublish removes public visibility.
//
// Expected route:
//
//	POST /api/v1/properties/{id}/unpublish
func (h *Handler) Unpublish(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handlePropertyMutation(
		w,
		r,
		h.service.Unpublish,
	)
}

// Deactivate administratively deactivates a property.
//
// Expected route:
//
//	POST /api/v1/properties/{id}/deactivate
func (h *Handler) Deactivate(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handlePropertyMutation(
		w,
		r,
		h.service.Deactivate,
	)
}

// Reactivate clears administrative deactivation.
//
// Expected route:
//
//	POST /api/v1/properties/{id}/reactivate
func (h *Handler) Reactivate(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handlePropertyMutation(
		w,
		r,
		h.service.Reactivate,
	)
}

// Delete soft-deletes a property.
//
// Expected route:
//
//	DELETE /api/v1/properties/{id}
func (h *Handler) Delete(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := propertyIDFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	if err := h.service.SoftDelete(
		r.Context(),
		propertyID,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	httpserver.WriteNoContent(w)
}

// -------------------------------------------------------------------------
// Amenities
// -------------------------------------------------------------------------

// CreateAmenity creates a property-level amenity.
//
// Expected route:
//
//	POST /api/v1/properties/{id}/amenities
func (h *Handler) CreateAmenity(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := propertyIDFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	var request amenityWriteRequest

	if err := decodePropertyJSON(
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

// ListAmenities returns amenities for one property.
//
// Expected route:
//
//	GET /api/v1/properties/{id}/amenities
func (h *Handler) ListAmenities(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := propertyIDFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	publicOnly, err := parseOptionalBool(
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

// UpdateAmenity updates a nested property amenity.
//
// Expected route:
//
//	PUT /api/v1/properties/{id}/amenities/{amenityID}
func (h *Handler) UpdateAmenity(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := propertyIDFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	amenityID, ok := nestedIDFromRequest(
		w,
		r,
		"amenityID",
		"amenity",
	)
	if !ok {
		return
	}

	var request amenityWriteRequest

	if err := decodePropertyJSON(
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

// DeleteAmenity deletes a nested property amenity.
//
// Expected route:
//
//	DELETE /api/v1/properties/{id}/amenities/{amenityID}
func (h *Handler) DeleteAmenity(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := propertyIDFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	amenityID, ok := nestedIDFromRequest(
		w,
		r,
		"amenityID",
		"amenity",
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

// -------------------------------------------------------------------------
// Images
// -------------------------------------------------------------------------

// CreateImage registers property-image metadata.
//
// The actual file upload/object-storage operation is not performed here.
//
// Expected route:
//
//	POST /api/v1/properties/{id}/images
func (h *Handler) CreateImage(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := propertyIDFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	var request imageCreateRequest

	if err := decodePropertyJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	image, err := h.service.CreateImage(
		r.Context(),
		propertyID,
		NewImage{
			ObjectKey: request.ObjectKey,

			AltText: request.AltText,

			SortOrder: request.SortOrder,

			IsCover: request.IsCover,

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
		image,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// ListImages returns image metadata for one property.
//
// Expected route:
//
//	GET /api/v1/properties/{id}/images
func (h *Handler) ListImages(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := propertyIDFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	publicOnly, err := parseOptionalBool(
		r.URL.Query().Get("public_only"),
		"public_only",
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	images, err := h.service.ListImages(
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
		images,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// UpdateImage updates image metadata.
//
// Expected route:
//
//	PUT /api/v1/properties/{id}/images/{imageID}
func (h *Handler) UpdateImage(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := propertyIDFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	imageID, ok := nestedIDFromRequest(
		w,
		r,
		"imageID",
		"image",
	)
	if !ok {
		return
	}

	var request imageUpdateRequest

	if err := decodePropertyJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	image, err := h.service.UpdateImage(
		r.Context(),
		propertyID,
		imageID,
		UpdateImage{
			AltText: request.AltText,

			SortOrder: request.SortOrder,

			IsCover: request.IsCover,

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
		image,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// SetCoverImage selects a property image as the cover.
//
// Expected route:
//
//	POST /api/v1/properties/{id}/images/{imageID}/cover
func (h *Handler) SetCoverImage(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := propertyIDFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	imageID, ok := nestedIDFromRequest(
		w,
		r,
		"imageID",
		"image",
	)
	if !ok {
		return
	}

	image, err := h.service.SetCoverImage(
		r.Context(),
		propertyID,
		imageID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		image,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// DeleteImage deletes image metadata.
//
// Expected route:
//
//	DELETE /api/v1/properties/{id}/images/{imageID}
func (h *Handler) DeleteImage(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := propertyIDFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	imageID, ok := nestedIDFromRequest(
		w,
		r,
		"imageID",
		"image",
	)
	if !ok {
		return
	}

	if err := h.service.DeleteImage(
		r.Context(),
		propertyID,
		imageID,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	httpserver.WriteNoContent(w)
}

// -------------------------------------------------------------------------
// Request DTOs
// -------------------------------------------------------------------------

type propertyWriteRequest struct {
	Name        string  `json:"name"`
	Slug        string  `json:"slug"`
	Description *string `json:"description"`

	Status string `json:"status"`

	Contact contactRequest `json:"contact"`
	Address addressRequest `json:"address"`

	Timezone string `json:"timezone"`
	Currency string `json:"currency"`

	CheckInTime  string `json:"check_in_time"`
	CheckOutTime string `json:"check_out_time"`

	Policies policiesRequest `json:"policies"`

	MinimumGuestAge *int `json:"minimum_guest_age"`

	PublicVisible bool `json:"public_visible"`
}

type contactRequest struct {
	Email      *string `json:"email"`
	Phone      *string `json:"phone"`
	WebsiteURL *string `json:"website_url"`
}

type addressRequest struct {
	Line1       *string `json:"line1"`
	Line2       *string `json:"line2"`
	City        *string `json:"city"`
	Region      *string `json:"region"`
	PostalCode  *string `json:"postal_code"`
	CountryCode *string `json:"country_code"`
}

type policiesRequest struct {
	CheckIn      *string `json:"check_in"`
	CheckOut     *string `json:"check_out"`
	Cancellation *string `json:"cancellation"`
}

type amenityWriteRequest struct {
	Name string `json:"name"`
	Code string `json:"code"`

	Description *string `json:"description"`

	PublicVisible bool `json:"public_visible"`
}

type imageCreateRequest struct {
	ObjectKey string `json:"object_key"`

	AltText *string `json:"alt_text"`

	SortOrder int `json:"sort_order"`

	IsCover bool `json:"is_cover"`

	PublicVisible bool `json:"public_visible"`
}

type imageUpdateRequest struct {
	AltText *string `json:"alt_text"`

	SortOrder int `json:"sort_order"`

	IsCover bool `json:"is_cover"`

	PublicVisible bool `json:"public_visible"`
}

func (r propertyWriteRequest) createInput() (
	CreatePropertyInput,
	error,
) {
	checkInTime, err := parseWallClock(
		r.CheckInTime,
		"check_in_time",
	)
	if err != nil {
		return CreatePropertyInput{}, err
	}

	checkOutTime, err := parseWallClock(
		r.CheckOutTime,
		"check_out_time",
	)
	if err != nil {
		return CreatePropertyInput{}, err
	}

	status := ParseStatus(r.Status)

	return CreatePropertyInput{
		Name:        r.Name,
		Slug:        r.Slug,
		Description: r.Description,

		Status: status,

		Contact: Contact{
			Email:      r.Contact.Email,
			Phone:      r.Contact.Phone,
			WebsiteURL: r.Contact.WebsiteURL,
		},

		Address: Address{
			Line1:       r.Address.Line1,
			Line2:       r.Address.Line2,
			City:        r.Address.City,
			Region:      r.Address.Region,
			PostalCode:  r.Address.PostalCode,
			CountryCode: r.Address.CountryCode,
		},

		Timezone: r.Timezone,
		Currency: r.Currency,

		CheckInTime:  checkInTime,
		CheckOutTime: checkOutTime,

		Policies: Policies{
			CheckIn:      r.Policies.CheckIn,
			CheckOut:     r.Policies.CheckOut,
			Cancellation: r.Policies.Cancellation,
		},

		MinimumGuestAge: r.MinimumGuestAge,

		PublicVisible: r.PublicVisible,
	}, nil
}

func (r propertyWriteRequest) updateInput() (
	UpdateProperty,
	error,
) {
	checkInTime, err := parseWallClock(
		r.CheckInTime,
		"check_in_time",
	)
	if err != nil {
		return UpdateProperty{}, err
	}

	checkOutTime, err := parseWallClock(
		r.CheckOutTime,
		"check_out_time",
	)
	if err != nil {
		return UpdateProperty{}, err
	}

	return UpdateProperty{
		Name:        r.Name,
		Slug:        r.Slug,
		Description: r.Description,

		Contact: Contact{
			Email:      r.Contact.Email,
			Phone:      r.Contact.Phone,
			WebsiteURL: r.Contact.WebsiteURL,
		},

		Address: Address{
			Line1:       r.Address.Line1,
			Line2:       r.Address.Line2,
			City:        r.Address.City,
			Region:      r.Address.Region,
			PostalCode:  r.Address.PostalCode,
			CountryCode: r.Address.CountryCode,
		},

		Timezone: r.Timezone,
		Currency: r.Currency,

		CheckInTime:  checkInTime,
		CheckOutTime: checkOutTime,

		Policies: Policies{
			CheckIn:      r.Policies.CheckIn,
			CheckOut:     r.Policies.CheckOut,
			Cancellation: r.Policies.Cancellation,
		},

		MinimumGuestAge: r.MinimumGuestAge,
	}, nil
}

// -------------------------------------------------------------------------
// Helpers
// -------------------------------------------------------------------------

type propertyMutation func(
	context.Context,
	identifiers.ID,
) (*Property, error)

func (h *Handler) handlePropertyMutation(
	w http.ResponseWriter,
	r *http.Request,
	mutation propertyMutation,
) {
	propertyID, ok := propertyIDFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	property, err := mutation(
		r.Context(),
		propertyID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		property,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

func propertyIDFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (identifiers.ID, bool) {
	return nestedIDFromRequest(
		w,
		r,
		"id",
		"property",
	)
}

func nestedIDFromRequest(
	w http.ResponseWriter,
	r *http.Request,
	pathName string,
	resource string,
) (identifiers.ID, bool) {
	rawID := strings.TrimSpace(
		r.PathValue(pathName),
	)

	id, err := identifiers.Parse(rawID)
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

func parsePropertyListFilter(
	r *http.Request,
) (ListFilter, error) {
	query := r.URL.Query()

	filter := ListFilter{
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
			return ListFilter{}, err
		}

		filter.Status = &status
	}

	var err error

	filter.PublicOnly, err = parseOptionalBool(
		query.Get("public_only"),
		"public_only",
	)
	if err != nil {
		return ListFilter{}, err
	}

	filter.IncludeDeactivated, err = parseOptionalBool(
		query.Get("include_deactivated"),
		"include_deactivated",
	)
	if err != nil {
		return ListFilter{}, err
	}

	filter.IncludeDeleted, err = parseOptionalBool(
		query.Get("include_deleted"),
		"include_deleted",
	)
	if err != nil {
		return ListFilter{}, err
	}

	return filter, nil
}

func parseOptionalBool(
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

func parseWallClock(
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
		wallClockLayout,
		value,
	)
	if err != nil {
		return time.Time{},
			apperrors.InvalidArgument(
				field + " is invalid",
			).WithDetails(
				map[string]any{
					field: "must use HH:MM format",
				},
			)
	}

	return parsed, nil
}

// decodePropertyJSON strictly decodes one bounded JSON object.
func decodePropertyJSON(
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
		maxPropertyRequestBodyBytes,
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

func setPublicPropertyResponseHeaders(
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
		"failed to encode properties response",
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
