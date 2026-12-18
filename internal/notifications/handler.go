package notifications

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/httpserver"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/logging"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

const maxNotificationsRequestBodyBytes int64 = 768 * 1024

// Handler exposes notification-domain HTTP operations.
//
// Authentication, authorization, worker/service authentication, and provider
// credentials remain outside this type.
type Handler struct {
	service *Service
	logger  *slog.Logger
}

// HandlerConfig contains Handler dependencies.
type HandlerConfig struct {
	Service *Service
	Logger  *slog.Logger
}

// NewHandler creates the notifications HTTP handler.
func NewHandler(
	cfg HandlerConfig,
) (*Handler, error) {
	if cfg.Service == nil {
		return nil, errors.New(
			"notifications service must not be nil",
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
			"notifications_handler",
		),
	}, nil
}

// ========================================================================
// Notification Creation
// ========================================================================

// CreateNotification creates a property-scoped notification from already
// rendered content.
func (h *Handler) CreateNotification(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := notificationPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	var request createNotificationRequest

	if err := decodeNotificationJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input, err :=
		request.input(propertyID)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	notification, err :=
		h.service.CreateNotification(
			r.Context(),
			input,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setNotificationResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusCreated,
		notification,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// CreateFromTemplate renders a stored property/global template exactly once
// and creates the durable property notification.
func (h *Handler) CreateFromTemplate(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := notificationPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	var request createTemplateNotificationRequest

	if err := decodeNotificationJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input, err :=
		request.input(propertyID)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	notification, err :=
		h.service.CreateFromTemplate(
			r.Context(),
			input,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setNotificationResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusCreated,
		notification,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// ========================================================================
// Notification Reads
// ========================================================================

func (h *Handler) GetNotification(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, notificationID, ok :=
		notificationIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	notification, err :=
		h.service.GetPropertyNotification(
			r.Context(),
			propertyID,
			notificationID,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeNotification(
		w,
		r,
		notification,
	)
}

func (h *Handler) ListNotifications(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := notificationPathID(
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
		parseNotificationListFilter(
			r,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	notifications, meta, err :=
		h.service.ListPropertyNotifications(
			r.Context(),
			propertyID,
			filter,
			page,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setNotificationResponseHeaders(w)

	if err := httpserver.WriteJSONWithMeta(
		w,
		http.StatusOK,
		notifications,
		meta,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// ========================================================================
// Notification Lifecycle
// ========================================================================

func (h *Handler) CancelNotification(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, notificationID, ok :=
		notificationIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	// Enforce the property boundary before invoking the system-level lifecycle
	// operation.
	if _, err :=
		h.service.GetPropertyNotification(
			r.Context(),
			propertyID,
			notificationID,
		); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	var request cancelNotificationRequest

	if err := decodeNotificationJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input := NormalizeCancelInput(
		CancelInput{
			Reason: request.Reason,
		},
	)

	if err := ValidateCancelInput(
		input,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	notification, err :=
		h.service.Cancel(
			r.Context(),
			notificationID,
			input,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeNotification(
		w,
		r,
		notification,
	)
}

func (h *Handler) DeleteNotification(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, notificationID, ok :=
		notificationIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	if _, err :=
		h.service.GetPropertyNotification(
			r.Context(),
			propertyID,
			notificationID,
		); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if err := h.service.DeleteNotification(
		r.Context(),
		notificationID,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	httpserver.WriteNoContent(w)
}

// ========================================================================
// Explicit/Internal Delivery Operations
// ========================================================================

// StartDelivery transitions one notification to PROCESSING.
//
// This handler should be exposed only through trusted worker/internal
// authorization.
func (h *Handler) StartDelivery(
	w http.ResponseWriter,
	r *http.Request,
) {
	notificationID, ok :=
		systemNotificationIDFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request deliveryProviderRequest

	if err := decodeNotificationJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input := NormalizeStartDeliveryInput(
		StartDeliveryInput{
			Provider: request.Provider,

			ProviderMessageID: request.ProviderMessageID,
		},
	)

	if err := ValidateStartDeliveryInput(
		input,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	notification, err :=
		h.service.StartDelivery(
			r.Context(),
			notificationID,
			input,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeNotification(
		w,
		r,
		notification,
	)
}

// MarkSent is a trusted lifecycle endpoint used by internal integrations.
func (h *Handler) MarkSent(
	w http.ResponseWriter,
	r *http.Request,
) {
	notificationID, ok :=
		systemNotificationIDFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request deliveryProviderRequest

	if err := decodeNotificationJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input := NormalizeMarkSentInput(
		MarkSentInput{
			Provider: request.Provider,

			ProviderMessageID: request.ProviderMessageID,
		},
	)

	if err := ValidateMarkSentInput(
		input,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	notification, err :=
		h.service.MarkSent(
			r.Context(),
			notificationID,
			input,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeNotification(
		w,
		r,
		notification,
	)
}

// MarkFailed records a trusted external/internal delivery failure.
//
// Retry timing should normally be determined by Service.DeliverEmail. This
// endpoint exists for integrations that own their own delivery attempt.
func (h *Handler) MarkFailed(
	w http.ResponseWriter,
	r *http.Request,
) {
	notificationID, ok :=
		systemNotificationIDFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request markFailedRequest

	if err := decodeNotificationJSON(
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

	notification, err :=
		h.service.MarkFailed(
			r.Context(),
			notificationID,
			input,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeNotification(
		w,
		r,
		notification,
	)
}

// ProcessEmail performs start + external email delivery for one notification.
//
// This route must be protected for trusted worker/service use.
func (h *Handler) ProcessEmail(
	w http.ResponseWriter,
	r *http.Request,
) {
	notificationID, ok :=
		systemNotificationIDFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	notification, err :=
		h.service.ProcessEmail(
			r.Context(),
			notificationID,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeNotification(
		w,
		r,
		notification,
	)
}

// AcquireReady reserves a bounded batch and transitions the rows to
// PROCESSING.
//
// It does not contact the external email provider.
func (h *Handler) AcquireReady(
	w http.ResponseWriter,
	r *http.Request,
) {
	filter, err :=
		parseQueueFilter(r)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	notifications, err :=
		h.service.AcquireReady(
			r.Context(),
			filter,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setNotificationResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		notifications,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// ========================================================================
// Template Creation
// ========================================================================

// CreatePropertyTemplate creates a property-scoped notification template.
func (h *Handler) CreatePropertyTemplate(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := notificationPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	var request createTemplateRequest

	if err := decodeNotificationJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input := request.input()
	input.PropertyID = &propertyID

	input =
		NormalizeCreateTemplateInput(
			input,
		)

	if err := ValidateCreateTemplateInput(
		input,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	template, err :=
		h.service.CreateTemplate(
			r.Context(),
			input,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setNotificationResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusCreated,
		template,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// CreateGlobalTemplate creates a system/global template.
//
// This should be exposed only through system-level authorization.
func (h *Handler) CreateGlobalTemplate(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request createTemplateRequest

	if err := decodeNotificationJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input :=
		NormalizeCreateTemplateInput(
			request.input(),
		)

	input.PropertyID = nil

	if err := ValidateCreateTemplateInput(
		input,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	template, err :=
		h.service.CreateTemplate(
			r.Context(),
			input,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setNotificationResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusCreated,
		template,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// ========================================================================
// Template Retrieval
// ========================================================================

func (h *Handler) GetPropertyTemplate(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, templateID, ok :=
		templateIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	template, err :=
		h.service.GetPropertyTemplate(
			r.Context(),
			propertyID,
			templateID,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeTemplate(w, r, template)
}

func (h *Handler) ListPropertyTemplates(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := notificationPathID(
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
		parseTemplateListFilter(r)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	filter.PropertyID = &propertyID

	templates, meta, err :=
		h.service.ListTemplates(
			r.Context(),
			filter,
			page,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setNotificationResponseHeaders(w)

	if err := httpserver.WriteJSONWithMeta(
		w,
		http.StatusOK,
		templates,
		meta,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// ========================================================================
// System Template Reads
// ========================================================================

func (h *Handler) GetTemplate(
	w http.ResponseWriter,
	r *http.Request,
) {
	templateID, ok := notificationPathID(
		w,
		r,
		"templateID",
		"notification template",
	)
	if !ok {
		return
	}

	template, err := h.service.GetTemplate(
		r.Context(),
		templateID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeTemplate(w, r, template)
}

func (h *Handler) ListTemplates(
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

	filter, err :=
		parseTemplateListFilter(r)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if value := strings.TrimSpace(
		r.URL.Query().Get("property_id"),
	); value != "" {
		propertyID, err :=
			parseNotificationRequestID(
				value,
				"property_id",
				"property",
			)
		if err != nil {
			httpserver.WriteError(w, r, err)
			return
		}

		filter.PropertyID = &propertyID
	}

	templates, meta, err :=
		h.service.ListTemplates(
			r.Context(),
			filter,
			page,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setNotificationResponseHeaders(w)

	if err := httpserver.WriteJSONWithMeta(
		w,
		http.StatusOK,
		templates,
		meta,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// ========================================================================
// Template Mutation
// ========================================================================

func (h *Handler) UpdatePropertyTemplate(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, templateID, ok :=
		templateIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	// Prevent property administration from mutating a global template that was
	// merely resolved as readable fallback.
	existing, err :=
		h.service.GetTemplate(
			r.Context(),
			templateID,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if existing.PropertyID == nil ||
		*existing.PropertyID != propertyID {
		httpserver.WriteError(
			w,
			r,
			ErrTemplatePropertyMismatch(),
		)
		return
	}

	var request updateTemplateRequest

	if err := decodeNotificationJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input :=
		NormalizeUpdateTemplateInput(
			request.input(),
		)

	template, err :=
		h.service.UpdateTemplate(
			r.Context(),
			templateID,
			input,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeTemplate(w, r, template)
}

func (h *Handler) DeletePropertyTemplate(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, templateID, ok :=
		templateIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	existing, err :=
		h.service.GetTemplate(
			r.Context(),
			templateID,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	if existing.PropertyID == nil ||
		*existing.PropertyID != propertyID {
		httpserver.WriteError(
			w,
			r,
			ErrTemplatePropertyMismatch(),
		)
		return
	}

	if err := h.service.DeleteTemplate(
		r.Context(),
		templateID,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	httpserver.WriteNoContent(w)
}

func (h *Handler) UpdateTemplate(
	w http.ResponseWriter,
	r *http.Request,
) {
	templateID, ok := notificationPathID(
		w,
		r,
		"templateID",
		"notification template",
	)
	if !ok {
		return
	}

	var request updateTemplateRequest

	if err := decodeNotificationJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input :=
		NormalizeUpdateTemplateInput(
			request.input(),
		)

	template, err :=
		h.service.UpdateTemplate(
			r.Context(),
			templateID,
			input,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeTemplate(w, r, template)
}

func (h *Handler) DeleteTemplate(
	w http.ResponseWriter,
	r *http.Request,
) {
	templateID, ok := notificationPathID(
		w,
		r,
		"templateID",
		"notification template",
	)
	if !ok {
		return
	}

	if err := h.service.DeleteTemplate(
		r.Context(),
		templateID,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	httpserver.WriteNoContent(w)
}

// ========================================================================
// Request DTOs
// ========================================================================

type notificationRecipientRequest struct {
	Name *string `json:"name"`

	Address string `json:"address"`
}

type notificationResourceRequest struct {
	Type string `json:"type"`

	ID string `json:"id"`
}

type renderedMessageRequest struct {
	Subject *string `json:"subject"`

	TextBody string `json:"text_body"`

	HTMLBody *string `json:"html_body"`
}

type createNotificationRequest struct {
	TemplateID *string `json:"template_id"`

	Channel string `json:"channel"`

	Recipient notificationRecipientRequest `json:"recipient"`

	Message renderedMessageRequest `json:"message"`

	Resource *notificationResourceRequest `json:"resource"`

	IdempotencyKey *string `json:"idempotency_key"`

	Metadata Metadata `json:"metadata"`

	ScheduledAt *string `json:"scheduled_at"`

	MaxAttempts int `json:"max_attempts"`
}

type createTemplateNotificationRequest struct {
	TemplateID string `json:"template_id"`

	Recipient notificationRecipientRequest `json:"recipient"`

	Resource *notificationResourceRequest `json:"resource"`

	IdempotencyKey *string `json:"idempotency_key"`

	Data map[string]any `json:"data"`

	Metadata Metadata `json:"metadata"`

	ScheduledAt *string `json:"scheduled_at"`

	MaxAttempts int `json:"max_attempts"`
}

type cancelNotificationRequest struct {
	Reason *string `json:"reason"`
}

type deliveryProviderRequest struct {
	Provider *string `json:"provider"`

	ProviderMessageID *string `json:"provider_message_id"`
}

type markFailedRequest struct {
	FailureCode *string `json:"failure_code"`

	FailureMessage *string `json:"failure_message"`

	NextAttemptAt *string `json:"next_attempt_at"`
}

type createTemplateRequest struct {
	Name string `json:"name"`

	Channel string `json:"channel"`

	SubjectTemplate *string `json:"subject_template"`

	TextTemplate string `json:"text_template"`

	HTMLTemplate *string `json:"html_template"`

	Active *bool `json:"active"`
}

type updateTemplateRequest struct {
	SubjectTemplate *string `json:"subject_template"`

	TextTemplate string `json:"text_template"`

	HTMLTemplate *string `json:"html_template"`

	Active *bool `json:"active"`
}

// ========================================================================
// Request Conversion
// ========================================================================

func (request createNotificationRequest) input(
	propertyID identifiers.ID,
) (CreateNotificationInput, error) {
	var templateID *identifiers.ID

	if request.TemplateID != nil {
		parsed, err :=
			parseOptionalNotificationRequestID(
				request.TemplateID,
				"template_id",
				"notification template",
			)
		if err != nil {
			return CreateNotificationInput{}, err
		}

		templateID = parsed
	}

	scheduledAt, err :=
		parseOptionalNotificationTime(
			request.ScheduledAt,
			"scheduled_at",
		)
	if err != nil {
		return CreateNotificationInput{}, err
	}

	var scheduled time.Time

	if scheduledAt != nil {
		scheduled = *scheduledAt
	}

	var resource *Resource

	if request.Resource != nil {
		value := NormalizeResource(
			Resource{
				Type: request.Resource.Type,

				ID: request.Resource.ID,
			},
		)

		resource = &value
	}

	input :=
		NormalizeCreateNotificationInput(
			CreateNotificationInput{
				PropertyID: &propertyID,

				TemplateID: templateID,

				Channel: ParseChannel(
					request.Channel,
				),

				Recipient: Recipient{
					Name: request.Recipient.Name,

					Address: request.Recipient.Address,
				},

				Message: RenderedMessage{
					Subject: request.Message.Subject,

					TextBody: request.Message.TextBody,

					HTMLBody: request.Message.HTMLBody,
				},

				Resource: resource,

				IdempotencyKey: request.IdempotencyKey,

				Metadata: request.Metadata,

				ScheduledAt: scheduled,

				MaxAttempts: request.MaxAttempts,
			},
		)

	if err := ValidateCreateNotificationInput(
		input,
	); err != nil {
		return CreateNotificationInput{}, err
	}

	return input, nil
}

func (request createTemplateNotificationRequest) input(
	propertyID identifiers.ID,
) (TemplateNotificationInput, error) {
	templateID, err :=
		parseNotificationRequestID(
			request.TemplateID,
			"template_id",
			"notification template",
		)
	if err != nil {
		return TemplateNotificationInput{}, err
	}

	scheduledAt, err :=
		parseOptionalNotificationTime(
			request.ScheduledAt,
			"scheduled_at",
		)
	if err != nil {
		return TemplateNotificationInput{}, err
	}

	var scheduled time.Time

	if scheduledAt != nil {
		scheduled = *scheduledAt
	}

	var resource *Resource

	if request.Resource != nil {
		value := NormalizeResource(
			Resource{
				Type: request.Resource.Type,

				ID: request.Resource.ID,
			},
		)

		resource = &value
	}

	input :=
		NormalizeTemplateNotificationInput(
			TemplateNotificationInput{
				PropertyID: &propertyID,

				TemplateID: templateID,

				Recipient: Recipient{
					Name: request.Recipient.Name,

					Address: request.Recipient.Address,
				},

				Resource: resource,

				IdempotencyKey: request.IdempotencyKey,

				Data: request.Data,

				Metadata: request.Metadata,

				ScheduledAt: scheduled,

				MaxAttempts: request.MaxAttempts,
			},
		)

	if err := ValidateTemplateNotificationInput(
		input,
	); err != nil {
		return TemplateNotificationInput{}, err
	}

	return input, nil
}

func (request markFailedRequest) input() (
	MarkFailedInput,
	error,
) {
	nextAttempt, err :=
		parseOptionalNotificationTime(
			request.NextAttemptAt,
			"next_attempt_at",
		)
	if err != nil {
		return MarkFailedInput{}, err
	}

	input := NormalizeMarkFailedInput(
		MarkFailedInput{
			FailureCode: request.FailureCode,

			FailureMessage: request.FailureMessage,

			NextAttemptAt: nextAttempt,
		},
	)

	if err := ValidateMarkFailedInput(
		input,
	); err != nil {
		return MarkFailedInput{}, err
	}

	return input, nil
}

func (request createTemplateRequest) input() CreateTemplateInput {
	active := true

	if request.Active != nil {
		active = *request.Active
	}

	return CreateTemplateInput{
		Name: request.Name,

		Channel: ParseChannel(
			request.Channel,
		),

		SubjectTemplate: request.SubjectTemplate,

		TextTemplate: request.TextTemplate,

		HTMLTemplate: request.HTMLTemplate,

		Active: active,
	}
}

func (request updateTemplateRequest) input() UpdateTemplateInput {
	active := true

	if request.Active != nil {
		active = *request.Active
	}

	return UpdateTemplateInput{
		SubjectTemplate: request.SubjectTemplate,

		TextTemplate: request.TextTemplate,

		HTMLTemplate: request.HTMLTemplate,

		Active: active,
	}
}

// ========================================================================
// Notification Filters
// ========================================================================

func parseNotificationListFilter(
	r *http.Request,
) (NotificationListFilter, error) {
	query := r.URL.Query()

	filter := NotificationListFilter{}

	if value := strings.TrimSpace(
		query.Get("channel"),
	); value != "" {
		channel := ParseChannel(value)

		if err := ValidateChannel(
			channel,
		); err != nil {
			return NotificationListFilter{}, err
		}

		filter.Channel = &channel
	}

	if value := strings.TrimSpace(
		query.Get("status"),
	); value != "" {
		status := ParseStatus(value)

		if err := ValidateStatus(
			status,
		); err != nil {
			return NotificationListFilter{}, err
		}

		filter.Status = &status
	}

	if value := strings.TrimSpace(
		query.Get("recipient_address"),
	); value != "" {
		filter.RecipientAddress =
			&value
	}

	if value := strings.TrimSpace(
		query.Get("resource_type"),
	); value != "" {
		filter.ResourceType = &value
	}

	if value := strings.TrimSpace(
		query.Get("resource_id"),
	); value != "" {
		filter.ResourceID = &value
	}

	if value := strings.TrimSpace(
		query.Get("provider"),
	); value != "" {
		filter.Provider = &value
	}

	if value := strings.TrimSpace(
		query.Get("scheduled_from"),
	); value != "" {
		parsed, err :=
			parseNotificationTime(
				value,
				"scheduled_from",
			)
		if err != nil {
			return NotificationListFilter{}, err
		}

		filter.ScheduledFrom = &parsed
	}

	if value := strings.TrimSpace(
		query.Get("scheduled_to"),
	); value != "" {
		parsed, err :=
			parseNotificationTime(
				value,
				"scheduled_to",
			)
		if err != nil {
			return NotificationListFilter{}, err
		}

		filter.ScheduledTo = &parsed
	}

	includeDeleted, err :=
		parseNotificationBool(
			query.Get("include_deleted"),
			"include_deleted",
			false,
		)
	if err != nil {
		return NotificationListFilter{}, err
	}

	filter.IncludeDeleted =
		includeDeleted

	filter =
		NormalizeNotificationListFilter(
			filter,
		)

	if err := ValidateNotificationListFilter(
		filter,
	); err != nil {
		return NotificationListFilter{}, err
	}

	return filter, nil
}

// ========================================================================
// Template Filters
// ========================================================================

func parseTemplateListFilter(
	r *http.Request,
) (TemplateListFilter, error) {
	query := r.URL.Query()

	filter := TemplateListFilter{}

	if value := strings.TrimSpace(
		query.Get("channel"),
	); value != "" {
		channel := ParseChannel(value)

		if err := ValidateChannel(
			channel,
		); err != nil {
			return TemplateListFilter{}, err
		}

		filter.Channel = &channel
	}

	if value := strings.TrimSpace(
		query.Get("name"),
	); value != "" {
		filter.Name = &value
	}

	if value := strings.TrimSpace(
		query.Get("active"),
	); value != "" {
		active, err :=
			parseNotificationBool(
				value,
				"active",
				false,
			)
		if err != nil {
			return TemplateListFilter{}, err
		}

		filter.Active = &active
	}

	var err error

	filter.IncludeGlobal, err =
		parseNotificationBool(
			query.Get("include_global"),
			"include_global",
			false,
		)
	if err != nil {
		return TemplateListFilter{}, err
	}

	filter.IncludeDeleted, err =
		parseNotificationBool(
			query.Get("include_deleted"),
			"include_deleted",
			false,
		)
	if err != nil {
		return TemplateListFilter{}, err
	}

	filter =
		NormalizeTemplateListFilter(
			filter,
		)

	if err := ValidateTemplateListFilter(
		filter,
	); err != nil {
		return TemplateListFilter{}, err
	}

	return filter, nil
}

// ========================================================================
// Queue Filter
// ========================================================================

func parseQueueFilter(
	r *http.Request,
) (QueueFilter, error) {
	query := r.URL.Query()

	channel := ChannelEmail

	if value := strings.TrimSpace(
		query.Get("channel"),
	); value != "" {
		channel = ParseChannel(value)
	}

	readyAt := time.Time{}

	if value := strings.TrimSpace(
		query.Get("ready_at"),
	); value != "" {
		parsed, err :=
			parseNotificationTime(
				value,
				"ready_at",
			)
		if err != nil {
			return QueueFilter{}, err
		}

		readyAt = parsed
	}

	limit := 0

	if value := strings.TrimSpace(
		query.Get("limit"),
	); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return QueueFilter{},
				apperrors.InvalidArgument(
					"limit is invalid",
				).WithDetails(
					map[string]any{
						"limit": "must be an integer",
					},
				)
		}

		limit = parsed
	}

	filter := QueueFilter{
		Channel: channel,

		ReadyAt: readyAt,

		Limit: limit,
	}

	if filter.ReadyAt.IsZero() {
		filter.ReadyAt =
			time.Now().UTC()
	}

	if filter.Limit == 0 {
		filter.Limit =
			defaultQueueBatchSize
	}

	if err := ValidateQueueFilter(
		filter,
	); err != nil {
		return QueueFilter{}, err
	}

	return filter, nil
}

// ========================================================================
// Path IDs
// ========================================================================

func notificationIDsFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (
	identifiers.ID,
	identifiers.ID,
	bool,
) {
	propertyID, ok := notificationPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return "", "", false
	}

	notificationID, ok :=
		notificationPathID(
			w,
			r,
			"notificationID",
			"notification",
		)
	if !ok {
		return "", "", false
	}

	return propertyID,
		notificationID,
		true
}

func templateIDsFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (
	identifiers.ID,
	identifiers.ID,
	bool,
) {
	propertyID, ok := notificationPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return "", "", false
	}

	templateID, ok :=
		notificationPathID(
			w,
			r,
			"templateID",
			"notification template",
		)
	if !ok {
		return "", "", false
	}

	return propertyID,
		templateID,
		true
}

func systemNotificationIDFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (identifiers.ID, bool) {
	return notificationPathID(
		w,
		r,
		"notificationID",
		"notification",
	)
}

func notificationPathID(
	w http.ResponseWriter,
	r *http.Request,
	pathName string,
	resource string,
) (identifiers.ID, bool) {
	id, err := parseNotificationRequestID(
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

func parseNotificationRequestID(
	value string,
	field string,
	resource string,
) (identifiers.ID, error) {
	id, err := identifiers.Parse(
		strings.TrimSpace(value),
	)
	if err != nil {
		return "",
			apperrors.InvalidArgument(
				resource + " id is invalid",
			).WithDetails(
				map[string]any{
					field: "must be a valid identifier",
				},
			)
	}

	return id, nil
}

func parseOptionalNotificationRequestID(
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

	id, err := parseNotificationRequestID(
		normalized,
		field,
		resource,
	)
	if err != nil {
		return nil, err
	}

	return &id, nil
}

// ========================================================================
// Time Parsing
// ========================================================================

func parseNotificationTime(
	value string,
	field string,
) (time.Time, error) {
	parsed, err := time.Parse(
		time.RFC3339,
		strings.TrimSpace(value),
	)
	if err != nil {
		return time.Time{},
			apperrors.InvalidArgument(
				field + " is invalid",
			).WithDetails(
				map[string]any{
					field: "must use RFC3339 format",
				},
			)
	}

	return parsed.UTC(), nil
}

func parseOptionalNotificationTime(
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

	parsed, err := parseNotificationTime(
		normalized,
		field,
	)
	if err != nil {
		return nil, err
	}

	return &parsed, nil
}

// ========================================================================
// Boolean Parsing
// ========================================================================

func parseNotificationBool(
	value string,
	field string,
	defaultValue bool,
) (bool, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return defaultValue, nil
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

// ========================================================================
// Strict JSON
// ========================================================================

func decodeNotificationJSON(
	w http.ResponseWriter,
	r *http.Request,
	destination any,
) error {
	if r == nil ||
		r.Body == nil {
		return apperrors.InvalidArgument(
			"request body is required",
		)
	}

	r.Body = http.MaxBytesReader(
		w,
		r.Body,
		maxNotificationsRequestBodyBytes,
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
					"body": "must not exceed 768 KiB",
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

// ========================================================================
// Response Helpers
// ========================================================================

func setNotificationResponseHeaders(
	w http.ResponseWriter,
) {
	w.Header().Set(
		"Cache-Control",
		"private, no-store",
	)
}

func (h *Handler) writeNotification(
	w http.ResponseWriter,
	r *http.Request,
	notification *Notification,
) {
	setNotificationResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		notification,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

func (h *Handler) writeTemplate(
	w http.ResponseWriter,
	r *http.Request,
	template *Template,
) {
	setNotificationResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		template,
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
		"failed to encode notifications response",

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
