package notifications

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/platform/identifiers"
)

// -------------------------------------------------------------------------
// Channel
// -------------------------------------------------------------------------

// Channel identifies the delivery mechanism.
//
// EMAIL is currently the only supported channel, but keeping this explicit
// prevents email-specific concepts from taking over the whole domain.
type Channel string

const (
	ChannelEmail Channel = "EMAIL"
)

// Valid reports whether the notification channel is supported.
func (c Channel) Valid() bool {
	switch c {
	case ChannelEmail:
		return true

	default:
		return false
	}
}

func (c Channel) String() string {
	return string(c)
}

func ParseChannel(
	value string,
) Channel {
	return Channel(
		strings.ToUpper(
			strings.TrimSpace(value),
		),
	)
}

// -------------------------------------------------------------------------
// Status
// -------------------------------------------------------------------------

// Status represents the durable notification delivery lifecycle.
type Status string

const (
	StatusPending    Status = "PENDING"
	StatusProcessing Status = "PROCESSING"
	StatusSent       Status = "SENT"
	StatusFailed     Status = "FAILED"
	StatusCancelled  Status = "CANCELLED"
)

func (s Status) Valid() bool {
	switch s {
	case StatusPending,
		StatusProcessing,
		StatusSent,
		StatusFailed,
		StatusCancelled:
		return true

	default:
		return false
	}
}

func (s Status) String() string {
	return string(s)
}

func ParseStatus(
	value string,
) Status {
	return Status(
		strings.ToUpper(
			strings.TrimSpace(value),
		),
	)
}

func (s Status) CanStart() bool {
	return s == StatusPending ||
		s == StatusFailed
}

func (s Status) CanSend() bool {
	return s == StatusProcessing
}

func (s Status) CanFail() bool {
	return s == StatusProcessing
}

func (s Status) CanCancel() bool {
	return s == StatusPending ||
		s == StatusFailed
}

func (s Status) IsTerminal() bool {
	return s == StatusSent ||
		s == StatusCancelled
}

// -------------------------------------------------------------------------
// Metadata
// -------------------------------------------------------------------------

// Metadata contains non-secret structured notification context.
//
// Credentials, authorization data, password values, provider API keys, and raw
// payment credentials must never be placed here.
type Metadata map[string]any

func (m Metadata) Clone() Metadata {
	if m == nil {
		return nil
	}

	encoded, err := json.Marshal(m)
	if err != nil {
		return cloneMetadataShallow(m)
	}

	var cloned Metadata

	if err := json.Unmarshal(
		encoded,
		&cloned,
	); err != nil {
		return cloneMetadataShallow(m)
	}

	return cloned
}

func (m Metadata) Empty() bool {
	return len(m) == 0
}

func cloneMetadataShallow(
	value Metadata,
) Metadata {
	if value == nil {
		return nil
	}

	result := make(
		Metadata,
		len(value),
	)

	for key, item := range value {
		result[key] = item
	}

	return result
}

// -------------------------------------------------------------------------
// Recipient
// -------------------------------------------------------------------------

// Recipient identifies the destination of a notification.
//
// Address means the channel-specific delivery destination. For EMAIL it is an
// email address.
type Recipient struct {
	Name *string `json:"name,omitempty"`

	Address string `json:"address"`
}

// -------------------------------------------------------------------------
// Resource Reference
// -------------------------------------------------------------------------

// Resource identifies the business entity responsible for the notification.
//
// Examples may include a reservation, invoice, payment, stay, or maintenance
// request.
//
// The notification domain deliberately does not depend on those packages.
type Resource struct {
	Type string `json:"type"`

	ID string `json:"id"`
}

// Empty reports whether neither side of the resource relationship is set.
func (r Resource) Empty() bool {
	return strings.TrimSpace(r.Type) == "" &&
		strings.TrimSpace(r.ID) == ""
}

// Complete reports whether both sides are populated.
func (r Resource) Complete() bool {
	return strings.TrimSpace(r.Type) != "" &&
		strings.TrimSpace(r.ID) != ""
}

// -------------------------------------------------------------------------
// Template
// -------------------------------------------------------------------------

// Template contains reusable notification rendering instructions.
type Template struct {
	ID identifiers.ID `json:"id"`

	PropertyID *identifiers.ID `json:"property_id,omitempty"`

	Name string `json:"name"`

	Channel Channel `json:"channel"`

	SubjectTemplate *string `json:"subject_template,omitempty"`

	TextTemplate string `json:"text_template"`

	HTMLTemplate *string `json:"html_template,omitempty"`

	Active bool `json:"active"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	DeletedAt *time.Time `json:"-"`
}

func (t Template) IsDeleted() bool {
	return t.DeletedAt != nil
}

func (t Template) IsAvailable() bool {
	return !t.IsDeleted() &&
		t.Active
}

func (t Template) IsGlobal() bool {
	return t.PropertyID == nil
}

// -------------------------------------------------------------------------
// Template Creation / Update
// -------------------------------------------------------------------------

type CreateTemplateInput struct {
	PropertyID *identifiers.ID

	Name string

	Channel Channel

	SubjectTemplate *string

	TextTemplate string

	HTMLTemplate *string

	Active bool
}

type UpdateTemplateInput struct {
	SubjectTemplate *string

	TextTemplate string

	HTMLTemplate *string

	Active bool
}

// -------------------------------------------------------------------------
// Rendered Message
// -------------------------------------------------------------------------

// RenderedMessage is the stable result of applying template data.
//
// This is persisted onto Notification before delivery so template changes do
// not alter messages that are already queued.
type RenderedMessage struct {
	Subject *string `json:"subject,omitempty"`

	TextBody string `json:"text_body"`

	HTMLBody *string `json:"html_body,omitempty"`
}

// -------------------------------------------------------------------------
// Notification
// -------------------------------------------------------------------------

// Notification is the durable delivery intent and historical delivery record.
type Notification struct {
	ID identifiers.ID `json:"id"`

	PropertyID *identifiers.ID `json:"property_id,omitempty"`

	TemplateID *identifiers.ID `json:"template_id,omitempty"`

	Channel Channel `json:"channel"`

	Status Status `json:"status"`

	Recipient Recipient `json:"recipient"`

	Subject *string `json:"subject,omitempty"`

	TextBody string `json:"text_body"`

	HTMLBody *string `json:"html_body,omitempty"`

	ResourceType *string `json:"resource_type,omitempty"`
	ResourceID   *string `json:"resource_id,omitempty"`

	IdempotencyKey *string `json:"idempotency_key,omitempty"`

	Provider *string `json:"provider,omitempty"`

	ProviderMessageID *string `json:"provider_message_id,omitempty"`

	Metadata Metadata `json:"metadata"`

	AttemptCount int `json:"attempt_count"`

	MaxAttempts int `json:"max_attempts"`

	ScheduledAt time.Time `json:"scheduled_at"`

	ProcessingAt *time.Time `json:"processing_at,omitempty"`

	SentAt *time.Time `json:"sent_at,omitempty"`

	FailedAt *time.Time `json:"failed_at,omitempty"`

	CancelledAt *time.Time `json:"cancelled_at,omitempty"`

	NextAttemptAt *time.Time `json:"next_attempt_at,omitempty"`

	FailureCode *string `json:"failure_code,omitempty"`

	FailureMessage *string `json:"failure_message,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	DeletedAt *time.Time `json:"-"`
}

func (n Notification) IsDeleted() bool {
	return n.DeletedAt != nil
}

func (n Notification) IsPending() bool {
	return !n.IsDeleted() &&
		n.Status == StatusPending
}

func (n Notification) IsProcessing() bool {
	return !n.IsDeleted() &&
		n.Status == StatusProcessing
}

func (n Notification) IsSent() bool {
	return !n.IsDeleted() &&
		n.Status == StatusSent &&
		n.SentAt != nil
}

func (n Notification) IsFailed() bool {
	return !n.IsDeleted() &&
		n.Status == StatusFailed &&
		n.FailedAt != nil
}

func (n Notification) IsCancelled() bool {
	return !n.IsDeleted() &&
		n.Status == StatusCancelled &&
		n.CancelledAt != nil
}

// AttemptsRemaining reports whether another delivery attempt is available.
func (n Notification) AttemptsRemaining() bool {
	return n.AttemptCount <
		n.MaxAttempts
}

// Retryable reports whether a failed notification can be attempted again.
func (n Notification) Retryable() bool {
	return n.IsFailed() &&
		n.AttemptsRemaining() &&
		n.NextAttemptAt != nil
}

// ReadyAt reports the earliest currently known time at which delivery may be
// attempted.
func (n Notification) ReadyAt() time.Time {
	if n.Status == StatusFailed &&
		n.NextAttemptAt != nil {
		return n.NextAttemptAt.UTC()
	}

	return n.ScheduledAt.UTC()
}

// Resource returns the related business resource when complete.
func (n Notification) Resource() *Resource {
	if n.ResourceType == nil ||
		n.ResourceID == nil {
		return nil
	}

	resource := NormalizeResource(
		Resource{
			Type: *n.ResourceType,
			ID:   *n.ResourceID,
		},
	)

	if !resource.Complete() {
		return nil
	}

	return &resource
}

// -------------------------------------------------------------------------
// Notification Creation
// -------------------------------------------------------------------------

// CreateNotificationInput creates a durable notification directly from
// already-rendered content.
type CreateNotificationInput struct {
	PropertyID *identifiers.ID

	TemplateID *identifiers.ID

	Channel Channel

	Recipient Recipient

	Message RenderedMessage

	Resource *Resource

	IdempotencyKey *string

	Metadata Metadata

	ScheduledAt time.Time

	MaxAttempts int
}

// TemplateNotificationInput creates a notification by rendering a stored
// template.
type TemplateNotificationInput struct {
	PropertyID *identifiers.ID

	TemplateID identifiers.ID

	Recipient Recipient

	Resource *Resource

	IdempotencyKey *string

	// Data is supplied to the template renderer.
	Data map[string]any

	Metadata Metadata

	ScheduledAt time.Time

	MaxAttempts int
}

// -------------------------------------------------------------------------
// Provider Reference
// -------------------------------------------------------------------------

// ProviderReference identifies the delivered message inside the external email
// delivery provider.
type ProviderReference struct {
	Provider string

	MessageID string
}

func (r ProviderReference) Complete() bool {
	return strings.TrimSpace(r.Provider) != "" &&
		strings.TrimSpace(r.MessageID) != ""
}

// -------------------------------------------------------------------------
// Delivery Lifecycle Inputs
// -------------------------------------------------------------------------

type StartDeliveryInput struct {
	Provider *string

	ProviderMessageID *string
}

type MarkSentInput struct {
	Provider *string

	ProviderMessageID *string
}

type MarkFailedInput struct {
	FailureCode *string

	FailureMessage *string

	NextAttemptAt *time.Time
}

type CancelInput struct {
	Reason *string
}

// -------------------------------------------------------------------------
// Email Delivery Request / Result
// -------------------------------------------------------------------------

// EmailMessage is the provider-neutral message passed to the EmailSender.
//
// No SMTP/API credentials belong in this structure.
type EmailMessage struct {
	NotificationID identifiers.ID

	PropertyID *identifiers.ID

	To Recipient

	Subject string

	TextBody string

	HTMLBody *string

	Metadata map[string]string
}

// EmailResult is the normalized result returned by the email delivery
// mechanism.
type EmailResult struct {
	Provider string

	MessageID string
}

// -------------------------------------------------------------------------
// Template Rendering
// -------------------------------------------------------------------------

// TemplateData contains values exposed to the renderer.
type TemplateData map[string]any

// TemplateRenderResult contains stable rendered notification content.
type TemplateRenderResult struct {
	Message RenderedMessage
}

// -------------------------------------------------------------------------
// List Filters
// -------------------------------------------------------------------------

type NotificationListFilter struct {
	PropertyID *identifiers.ID

	Channel *Channel

	Status *Status

	RecipientAddress *string

	ResourceType *string

	ResourceID *string

	Provider *string

	ScheduledFrom *time.Time

	ScheduledTo *time.Time

	IncludeDeleted bool
}

type TemplateListFilter struct {
	PropertyID *identifiers.ID

	Channel *Channel

	Name *string

	Active *bool

	IncludeGlobal bool

	IncludeDeleted bool
}

// -------------------------------------------------------------------------
// Queue Selection
// -------------------------------------------------------------------------

// QueueFilter controls worker acquisition.
type QueueFilter struct {
	Channel Channel

	ReadyAt time.Time

	Limit int
}

// -------------------------------------------------------------------------
// Normalization
// -------------------------------------------------------------------------

func NormalizeRecipient(
	recipient Recipient,
) Recipient {
	recipient.Name =
		NormalizeOptionalString(
			recipient.Name,
		)

	recipient.Address =
		strings.TrimSpace(
			recipient.Address,
		)

	if strings.Contains(
		recipient.Address,
		"@",
	) {
		recipient.Address =
			strings.ToLower(
				recipient.Address,
			)
	}

	return recipient
}

func NormalizeResource(
	resource Resource,
) Resource {
	resource.Type =
		strings.ToLower(
			strings.TrimSpace(
				resource.Type,
			),
		)

	resource.ID =
		strings.TrimSpace(
			resource.ID,
		)

	return resource
}

func NormalizeProvider(
	value string,
) string {
	return strings.ToUpper(
		strings.TrimSpace(value),
	)
}

func NormalizeTemplateName(
	value string,
) string {
	return strings.TrimSpace(value)
}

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

func NormalizeRenderedMessage(
	message RenderedMessage,
) RenderedMessage {
	message.Subject =
		NormalizeOptionalString(
			message.Subject,
		)

	message.TextBody =
		strings.TrimSpace(
			message.TextBody,
		)

	message.HTMLBody =
		NormalizeOptionalString(
			message.HTMLBody,
		)

	return message
}

func NormalizeCreateTemplateInput(
	input CreateTemplateInput,
) CreateTemplateInput {
	input.PropertyID =
		cloneIdentifierPointer(
			input.PropertyID,
		)

	input.Name =
		NormalizeTemplateName(
			input.Name,
		)

	input.SubjectTemplate =
		NormalizeOptionalString(
			input.SubjectTemplate,
		)

	input.TextTemplate =
		strings.TrimSpace(
			input.TextTemplate,
		)

	input.HTMLTemplate =
		NormalizeOptionalString(
			input.HTMLTemplate,
		)

	return input
}

func NormalizeUpdateTemplateInput(
	input UpdateTemplateInput,
) UpdateTemplateInput {
	input.SubjectTemplate =
		NormalizeOptionalString(
			input.SubjectTemplate,
		)

	input.TextTemplate =
		strings.TrimSpace(
			input.TextTemplate,
		)

	input.HTMLTemplate =
		NormalizeOptionalString(
			input.HTMLTemplate,
		)

	return input
}

func NormalizeCreateNotificationInput(
	input CreateNotificationInput,
) CreateNotificationInput {
	input.PropertyID =
		cloneIdentifierPointer(
			input.PropertyID,
		)

	input.TemplateID =
		cloneIdentifierPointer(
			input.TemplateID,
		)

	input.Recipient =
		NormalizeRecipient(
			input.Recipient,
		)

	input.Message =
		NormalizeRenderedMessage(
			input.Message,
		)

	if input.Resource != nil {
		resource :=
			NormalizeResource(
				*input.Resource,
			)

		input.Resource = &resource
	}

	input.IdempotencyKey =
		NormalizeOptionalString(
			input.IdempotencyKey,
		)

	input.Metadata =
		normalizeMetadata(
			input.Metadata,
		)

	if !input.ScheduledAt.IsZero() {
		input.ScheduledAt =
			input.ScheduledAt.UTC()
	}

	return input
}

func NormalizeTemplateNotificationInput(
	input TemplateNotificationInput,
) TemplateNotificationInput {
	input.PropertyID =
		cloneIdentifierPointer(
			input.PropertyID,
		)

	input.Recipient =
		NormalizeRecipient(
			input.Recipient,
		)

	if input.Resource != nil {
		resource :=
			NormalizeResource(
				*input.Resource,
			)

		input.Resource = &resource
	}

	input.IdempotencyKey =
		NormalizeOptionalString(
			input.IdempotencyKey,
		)

	input.Data =
		cloneTemplateData(
			input.Data,
		)

	input.Metadata =
		normalizeMetadata(
			input.Metadata,
		)

	if !input.ScheduledAt.IsZero() {
		input.ScheduledAt =
			input.ScheduledAt.UTC()
	}

	return input
}

func NormalizeStartDeliveryInput(
	input StartDeliveryInput,
) StartDeliveryInput {
	input.Provider =
		normalizeOptionalProvider(
			input.Provider,
		)

	input.ProviderMessageID =
		NormalizeOptionalString(
			input.ProviderMessageID,
		)

	return input
}

func NormalizeMarkSentInput(
	input MarkSentInput,
) MarkSentInput {
	input.Provider =
		normalizeOptionalProvider(
			input.Provider,
		)

	input.ProviderMessageID =
		NormalizeOptionalString(
			input.ProviderMessageID,
		)

	return input
}

func NormalizeMarkFailedInput(
	input MarkFailedInput,
) MarkFailedInput {
	input.FailureCode =
		NormalizeOptionalString(
			input.FailureCode,
		)

	input.FailureMessage =
		NormalizeOptionalString(
			input.FailureMessage,
		)

	input.NextAttemptAt =
		cloneTimePointer(
			input.NextAttemptAt,
		)

	if input.NextAttemptAt != nil {
		normalized :=
			input.NextAttemptAt.UTC()

		input.NextAttemptAt =
			&normalized
	}

	return input
}

func NormalizeCancelInput(
	input CancelInput,
) CancelInput {
	input.Reason =
		NormalizeOptionalString(
			input.Reason,
		)

	return input
}

func NormalizeNotificationListFilter(
	filter NotificationListFilter,
) NotificationListFilter {
	filter.PropertyID =
		cloneIdentifierPointer(
			filter.PropertyID,
		)

	filter.Channel =
		cloneChannelPointer(
			filter.Channel,
		)

	filter.Status =
		cloneStatusPointer(
			filter.Status,
		)

	filter.RecipientAddress =
		NormalizeOptionalString(
			filter.RecipientAddress,
		)

	if filter.RecipientAddress != nil &&
		strings.Contains(
			*filter.RecipientAddress,
			"@",
		) {
		normalized :=
			strings.ToLower(
				*filter.RecipientAddress,
			)

		filter.RecipientAddress =
			&normalized
	}

	if filter.ResourceType != nil {
		value := strings.ToLower(
			strings.TrimSpace(
				*filter.ResourceType,
			),
		)

		if value == "" {
			filter.ResourceType = nil
		} else {
			filter.ResourceType = &value
		}
	}

	filter.ResourceID =
		NormalizeOptionalString(
			filter.ResourceID,
		)

	if filter.Provider != nil {
		value := NormalizeProvider(
			*filter.Provider,
		)

		if value == "" {
			filter.Provider = nil
		} else {
			filter.Provider = &value
		}
	}

	filter.ScheduledFrom =
		normalizeTimePointerUTC(
			filter.ScheduledFrom,
		)

	filter.ScheduledTo =
		normalizeTimePointerUTC(
			filter.ScheduledTo,
		)

	return filter
}

func NormalizeTemplateListFilter(
	filter TemplateListFilter,
) TemplateListFilter {
	filter.PropertyID =
		cloneIdentifierPointer(
			filter.PropertyID,
		)

	filter.Channel =
		cloneChannelPointer(
			filter.Channel,
		)

	filter.Name =
		NormalizeOptionalString(
			filter.Name,
		)

	filter.Active =
		cloneBoolPointer(
			filter.Active,
		)

	return filter
}

func normalizeOptionalProvider(
	value *string,
) *string {
	if value == nil {
		return nil
	}

	normalized :=
		NormalizeProvider(*value)

	if normalized == "" {
		return nil
	}

	return &normalized
}

func normalizeMetadata(
	value Metadata,
) Metadata {
	if len(value) == 0 {
		return Metadata{}
	}

	return value.Clone()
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

func cloneIdentifierPointer(
	value *identifiers.ID,
) *identifiers.ID {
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

func normalizeTimePointerUTC(
	value *time.Time,
) *time.Time {
	value = cloneTimePointer(value)

	if value == nil {
		return nil
	}

	normalized := value.UTC()

	return &normalized
}

func cloneChannelPointer(
	value *Channel,
) *Channel {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}

func cloneStatusPointer(
	value *Status,
) *Status {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}

func cloneBoolPointer(
	value *bool,
) *bool {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}

func cloneTemplateData(
	value map[string]any,
) map[string]any {
	if value == nil {
		return nil
	}

	encoded, err := json.Marshal(value)
	if err != nil {
		result := make(
			map[string]any,
			len(value),
		)

		for key, item := range value {
			result[key] = item
		}

		return result
	}

	var result map[string]any

	if err := json.Unmarshal(
		encoded,
		&result,
	); err != nil {
		result = make(
			map[string]any,
			len(value),
		)

		for key, item := range value {
			result[key] = item
		}
	}

	return result
}
