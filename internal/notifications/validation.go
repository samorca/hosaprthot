package notifications

import (
	"encoding/json"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/validation"
)

const (
	maxTemplateNameLength = 128

	maxTemplateSubjectLength = 998
	maxTemplateTextLength    = 256 * 1024
	maxTemplateHTMLLength    = 512 * 1024

	maxRecipientNameLength    = 255
	maxRecipientAddressLength = 512

	maxSubjectLength  = 998
	maxTextBodyLength = 256 * 1024
	maxHTMLBodyLength = 512 * 1024

	maxResourceTypeLength = 64
	maxResourceIDLength   = 64

	maxIdempotencyKeyLength = 255

	maxProviderLength          = 64
	maxProviderMessageIDLength = 255

	maxFailureCodeLength    = 128
	maxFailureMessageLength = 10000

	maxNotificationMetadataBytes = 64 * 1024
	maxNotificationDataDepth     = 16

	maxQueueBatchSize = 500

	defaultMaxAttempts = 5
)

var sensitiveNotificationKeys = map[string]struct{}{
	"password": {},

	"passwd": {},

	"pwd": {},

	"secret": {},

	"client_secret": {},

	"api_secret": {},

	"api_key": {},

	"apikey": {},

	"authorization": {},

	"proxy_authorization": {},

	"access_token": {},

	"refresh_token": {},

	"id_token": {},

	"cookie": {},

	"set_cookie": {},

	"session": {},

	"session_id": {},

	"session_token": {},

	"private_key": {},

	"smtp_password": {},

	"smtp_secret": {},

	"card_number": {},

	"cvv": {},

	"cvc": {},

	"pin": {},
}

// -------------------------------------------------------------------------
// Channel
// -------------------------------------------------------------------------

func ValidateChannel(
	channel Channel,
) error {
	var v validation.Validator

	validateChannel(
		&v,
		channel,
	)

	return v.Error()
}

func validateChannel(
	v *validation.Validator,
	channel Channel,
) {
	v.Check(
		channel.Valid(),
		"channel",
		"contains an unsupported value",
	)
}

// -------------------------------------------------------------------------
// Status
// -------------------------------------------------------------------------

func ValidateStatus(
	status Status,
) error {
	var v validation.Validator

	validateStatus(
		&v,
		status,
	)

	return v.Error()
}

func validateStatus(
	v *validation.Validator,
	status Status,
) {
	v.Check(
		status.Valid(),
		"status",
		"contains an unsupported value",
	)
}

// -------------------------------------------------------------------------
// Recipient
// -------------------------------------------------------------------------

func ValidateRecipient(
	channel Channel,
	recipient Recipient,
) error {
	var v validation.Validator

	validateRecipient(
		&v,
		channel,
		recipient,
	)

	return v.Error()
}

func validateRecipient(
	v *validation.Validator,
	channel Channel,
	recipient Recipient,
) {
	validateOptionalText(
		v,
		"recipient_name",
		recipient.Name,
		maxRecipientNameLength,
	)

	validateRequiredText(
		v,
		"recipient_address",
		recipient.Address,
		maxRecipientAddressLength,
	)

	if strings.TrimSpace(
		recipient.Address,
	) == "" {
		return
	}

	switch channel {
	case ChannelEmail:
		address, err := mail.ParseAddress(
			recipient.Address,
		)
		if err != nil ||
			address.Address !=
				recipient.Address {
			v.Add(
				"recipient_address",
				"must contain one valid email address without a display-name wrapper",
			)
		}
	}
}

// -------------------------------------------------------------------------
// Resource
// -------------------------------------------------------------------------

func ValidateResource(
	resource Resource,
) error {
	var v validation.Validator

	validateResource(
		&v,
		resource,
	)

	return v.Error()
}

func validateResource(
	v *validation.Validator,
	resource Resource,
) {
	if resource.Empty() {
		return
	}

	if !resource.Complete() {
		v.Add(
			"resource",
			"resource type and resource id must be supplied together",
		)

		return
	}

	validateRequiredText(
		v,
		"resource_type",
		resource.Type,
		maxResourceTypeLength,
	)

	validateRequiredText(
		v,
		"resource_id",
		resource.ID,
		maxResourceIDLength,
	)
}

// -------------------------------------------------------------------------
// Rendered Message
// -------------------------------------------------------------------------

func ValidateRenderedMessage(
	channel Channel,
	message RenderedMessage,
) error {
	var v validation.Validator

	validateRenderedMessage(
		&v,
		channel,
		message,
	)

	return v.Error()
}

func validateRenderedMessage(
	v *validation.Validator,
	channel Channel,
	message RenderedMessage,
) {
	if channel == ChannelEmail {
		if message.Subject == nil ||
			strings.TrimSpace(
				*message.Subject,
			) == "" {
			v.Add(
				"subject",
				"is required for email notifications",
			)
		}
	}

	validateOptionalText(
		v,
		"subject",
		message.Subject,
		maxSubjectLength,
	)

	validateRequiredText(
		v,
		"text_body",
		message.TextBody,
		maxTextBodyLength,
	)

	validateOptionalText(
		v,
		"html_body",
		message.HTMLBody,
		maxHTMLBodyLength,
	)

	if message.Subject != nil {
		validateNoHeaderInjection(
			v,
			"subject",
			*message.Subject,
		)
	}
}

// -------------------------------------------------------------------------
// Template Creation
// -------------------------------------------------------------------------

func ValidateCreateTemplateInput(
	input CreateTemplateInput,
) error {
	var v validation.Validator

	validateOptionalIdentifier(
		&v,
		"property_id",
		input.PropertyID,
	)

	validateRequiredText(
		&v,
		"name",
		input.Name,
		maxTemplateNameLength,
	)

	validateChannel(
		&v,
		input.Channel,
	)

	validateTemplateContent(
		&v,
		input.Channel,
		input.SubjectTemplate,
		input.TextTemplate,
		input.HTMLTemplate,
	)

	return v.Error()
}

func ValidateTemplate(
	template Template,
) error {
	var v validation.Validator

	v.Check(
		!template.ID.IsZero(),
		"id",
		"is required",
	)

	validateOptionalIdentifier(
		&v,
		"property_id",
		template.PropertyID,
	)

	validateRequiredText(
		&v,
		"name",
		template.Name,
		maxTemplateNameLength,
	)

	validateChannel(
		&v,
		template.Channel,
	)

	validateTemplateContent(
		&v,
		template.Channel,
		template.SubjectTemplate,
		template.TextTemplate,
		template.HTMLTemplate,
	)

	v.Check(
		!template.CreatedAt.IsZero(),
		"created_at",
		"is required",
	)

	v.Check(
		!template.UpdatedAt.IsZero(),
		"updated_at",
		"is required",
	)

	return v.Error()
}

func ValidateUpdateTemplateInput(
	channel Channel,
	input UpdateTemplateInput,
) error {
	var v validation.Validator

	validateChannel(
		&v,
		channel,
	)

	validateTemplateContent(
		&v,
		channel,
		input.SubjectTemplate,
		input.TextTemplate,
		input.HTMLTemplate,
	)

	return v.Error()
}

func validateTemplateContent(
	v *validation.Validator,
	channel Channel,
	subject *string,
	textBody string,
	htmlBody *string,
) {
	if channel == ChannelEmail {
		if subject == nil ||
			strings.TrimSpace(
				*subject,
			) == "" {
			v.Add(
				"subject_template",
				"is required for email templates",
			)
		}
	}

	validateOptionalText(
		v,
		"subject_template",
		subject,
		maxTemplateSubjectLength,
	)

	validateRequiredText(
		v,
		"text_template",
		textBody,
		maxTemplateTextLength,
	)

	validateOptionalText(
		v,
		"html_template",
		htmlBody,
		maxTemplateHTMLLength,
	)

	if subject != nil {
		validateNoHeaderInjection(
			v,
			"subject_template",
			*subject,
		)
	}
}

// -------------------------------------------------------------------------
// Notification Creation
// -------------------------------------------------------------------------

func ValidateCreateNotificationInput(
	input CreateNotificationInput,
) error {
	var v validation.Validator

	validateOptionalIdentifier(
		&v,
		"property_id",
		input.PropertyID,
	)

	validateOptionalIdentifier(
		&v,
		"template_id",
		input.TemplateID,
	)

	validateChannel(
		&v,
		input.Channel,
	)

	validateRecipient(
		&v,
		input.Channel,
		input.Recipient,
	)

	validateRenderedMessage(
		&v,
		input.Channel,
		input.Message,
	)

	if input.Resource != nil {
		validateResource(
			&v,
			*input.Resource,
		)
	}

	validateOptionalText(
		&v,
		"idempotency_key",
		input.IdempotencyKey,
		maxIdempotencyKeyLength,
	)

	if input.MaxAttempts < 0 {
		v.Add(
			"max_attempts",
			"must not be negative",
		)
	}

	if err := validateMetadata(
		input.Metadata,
	); err != nil {
		return err
	}

	return v.Error()
}

func ValidateTemplateNotificationInput(
	input TemplateNotificationInput,
) error {
	var v validation.Validator

	validateOptionalIdentifier(
		&v,
		"property_id",
		input.PropertyID,
	)

	v.Check(
		!input.TemplateID.IsZero(),
		"template_id",
		"is required",
	)

	// The channel comes from the stored template, so only the common
	// recipient structure can be validated here.
	validateRequiredText(
		&v,
		"recipient_address",
		input.Recipient.Address,
		maxRecipientAddressLength,
	)

	validateOptionalText(
		&v,
		"recipient_name",
		input.Recipient.Name,
		maxRecipientNameLength,
	)

	if input.Resource != nil {
		validateResource(
			&v,
			*input.Resource,
		)
	}

	validateOptionalText(
		&v,
		"idempotency_key",
		input.IdempotencyKey,
		maxIdempotencyKeyLength,
	)

	if input.MaxAttempts < 0 {
		v.Add(
			"max_attempts",
			"must not be negative",
		)
	}

	if err := validateTemplateData(
		input.Data,
	); err != nil {
		return err
	}

	if err := validateMetadata(
		input.Metadata,
	); err != nil {
		return err
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Materialized Notification
// -------------------------------------------------------------------------

func ValidateNotification(
	notification Notification,
) error {
	var v validation.Validator

	v.Check(
		!notification.ID.IsZero(),
		"id",
		"is required",
	)

	validateOptionalIdentifier(
		&v,
		"property_id",
		notification.PropertyID,
	)

	validateOptionalIdentifier(
		&v,
		"template_id",
		notification.TemplateID,
	)

	validateChannel(
		&v,
		notification.Channel,
	)

	validateStatus(
		&v,
		notification.Status,
	)

	validateRecipient(
		&v,
		notification.Channel,
		notification.Recipient,
	)

	validateRenderedMessage(
		&v,
		notification.Channel,
		RenderedMessage{
			Subject: notification.Subject,

			TextBody: notification.TextBody,

			HTMLBody: notification.HTMLBody,
		},
	)

	validateNotificationResource(
		&v,
		notification,
	)

	validateOptionalText(
		&v,
		"idempotency_key",
		notification.IdempotencyKey,
		maxIdempotencyKeyLength,
	)

	validateProviderPair(
		&v,
		notification.Provider,
		notification.ProviderMessageID,
	)

	if err := validateMetadata(
		notification.Metadata,
	); err != nil {
		return err
	}

	validateAttempts(
		&v,
		notification.AttemptCount,
		notification.MaxAttempts,
	)

	v.Check(
		!notification.ScheduledAt.IsZero(),
		"scheduled_at",
		"is required",
	)

	v.Check(
		!notification.CreatedAt.IsZero(),
		"created_at",
		"is required",
	)

	v.Check(
		!notification.UpdatedAt.IsZero(),
		"updated_at",
		"is required",
	)

	validateNotificationLifecycle(
		&v,
		notification,
	)

	return v.Error()
}

func validateNotificationResource(
	v *validation.Validator,
	notification Notification,
) {
	if notification.ResourceType == nil &&
		notification.ResourceID == nil {
		return
	}

	if notification.ResourceType == nil ||
		notification.ResourceID == nil {
		v.Add(
			"resource",
			"resource type and resource id must be supplied together",
		)

		return
	}

	validateResource(
		v,
		Resource{
			Type: *notification.ResourceType,

			ID: *notification.ResourceID,
		},
	)
}

func validateNotificationLifecycle(
	v *validation.Validator,
	notification Notification,
) {
	switch notification.Status {
	case StatusPending:
		if notification.ProcessingAt != nil {
			v.Add(
				"processing_at",
				"must be empty for a pending notification",
			)
		}

		if notification.SentAt != nil {
			v.Add(
				"sent_at",
				"must be empty for a pending notification",
			)
		}

		if notification.FailedAt != nil {
			v.Add(
				"failed_at",
				"must be empty for a pending notification",
			)
		}

		if notification.CancelledAt != nil {
			v.Add(
				"cancelled_at",
				"must be empty for a pending notification",
			)
		}

		if notification.FailureCode != nil ||
			notification.FailureMessage != nil {
			v.Add(
				"failure",
				"must be empty for a pending notification",
			)
		}

	case StatusProcessing:
		if notification.ProcessingAt == nil {
			v.Add(
				"processing_at",
				"is required for a processing notification",
			)
		}

		if notification.SentAt != nil {
			v.Add(
				"sent_at",
				"must be empty for a processing notification",
			)
		}

		if notification.FailedAt != nil {
			v.Add(
				"failed_at",
				"must be empty for a processing notification",
			)
		}

		if notification.CancelledAt != nil {
			v.Add(
				"cancelled_at",
				"must be empty for a processing notification",
			)
		}

		if notification.FailureCode != nil ||
			notification.FailureMessage != nil {
			v.Add(
				"failure",
				"must be empty for a processing notification",
			)
		}

	case StatusSent:
		if notification.ProcessingAt == nil {
			v.Add(
				"processing_at",
				"is required for a sent notification",
			)
		}

		if notification.SentAt == nil {
			v.Add(
				"sent_at",
				"is required for a sent notification",
			)
		}

		if notification.FailedAt != nil {
			v.Add(
				"failed_at",
				"must be empty for a sent notification",
			)
		}

		if notification.CancelledAt != nil {
			v.Add(
				"cancelled_at",
				"must be empty for a sent notification",
			)
		}

		if notification.NextAttemptAt != nil {
			v.Add(
				"next_attempt_at",
				"must be empty for a sent notification",
			)
		}

		if notification.FailureCode != nil ||
			notification.FailureMessage != nil {
			v.Add(
				"failure",
				"must be empty for a sent notification",
			)
		}

	case StatusFailed:
		if notification.FailedAt == nil {
			v.Add(
				"failed_at",
				"is required for a failed notification",
			)
		}

		if notification.SentAt != nil {
			v.Add(
				"sent_at",
				"must be empty for a failed notification",
			)
		}

		if notification.CancelledAt != nil {
			v.Add(
				"cancelled_at",
				"must be empty for a failed notification",
			)
		}

		if notification.FailureCode == nil &&
			notification.FailureMessage == nil {
			v.Add(
				"failure",
				"failure_code or failure_message is required for a failed notification",
			)
		}

		if notification.AttemptCount >=
			notification.MaxAttempts &&
			notification.NextAttemptAt != nil {
			v.Add(
				"next_attempt_at",
				"must be empty when delivery attempts are exhausted",
			)
		}

	case StatusCancelled:
		if notification.CancelledAt == nil {
			v.Add(
				"cancelled_at",
				"is required for a cancelled notification",
			)
		}

		if notification.SentAt != nil {
			v.Add(
				"sent_at",
				"must be empty for a cancelled notification",
			)
		}

		if notification.FailedAt != nil {
			v.Add(
				"failed_at",
				"must be empty for a cancelled notification",
			)
		}

		if notification.NextAttemptAt != nil {
			v.Add(
				"next_attempt_at",
				"must be empty for a cancelled notification",
			)
		}
	}

	validateOptionalText(
		v,
		"failure_code",
		notification.FailureCode,
		maxFailureCodeLength,
	)

	validateOptionalText(
		v,
		"failure_message",
		notification.FailureMessage,
		maxFailureMessageLength,
	)

	if notification.ProcessingAt != nil &&
		notification.ProcessingAt.Before(
			notification.CreatedAt,
		) {
		v.Add(
			"processing_at",
			"must not be before created_at",
		)
	}

	if notification.SentAt != nil &&
		notification.ProcessingAt != nil &&
		notification.SentAt.Before(
			*notification.ProcessingAt,
		) {
		v.Add(
			"sent_at",
			"must not be before processing_at",
		)
	}

	if notification.FailedAt != nil &&
		notification.FailedAt.Before(
			notification.CreatedAt,
		) {
		v.Add(
			"failed_at",
			"must not be before created_at",
		)
	}

	if notification.CancelledAt != nil &&
		notification.CancelledAt.Before(
			notification.CreatedAt,
		) {
		v.Add(
			"cancelled_at",
			"must not be before created_at",
		)
	}
}

// -------------------------------------------------------------------------
// Attempt Configuration
// -------------------------------------------------------------------------

func validateAttempts(
	v *validation.Validator,
	attemptCount int,
	maxAttempts int,
) {
	v.Check(
		attemptCount >= 0,
		"attempt_count",
		"must not be negative",
	)

	v.Check(
		maxAttempts > 0,
		"max_attempts",
		"must be greater than zero",
	)

	if maxAttempts > 0 {
		v.Check(
			attemptCount <= maxAttempts,
			"attempt_count",
			"must not exceed max_attempts",
		)
	}
}

// -------------------------------------------------------------------------
// Provider Reference
// -------------------------------------------------------------------------

func ValidateProviderReference(
	reference ProviderReference,
) error {
	var v validation.Validator

	validateRequiredText(
		&v,
		"provider",
		NormalizeProvider(
			reference.Provider,
		),
		maxProviderLength,
	)

	validateRequiredText(
		&v,
		"provider_message_id",
		strings.TrimSpace(
			reference.MessageID,
		),
		maxProviderMessageIDLength,
	)

	return v.Error()
}

func validateProviderPair(
	v *validation.Validator,
	provider *string,
	messageID *string,
) {
	if provider == nil &&
		messageID == nil {
		return
	}

	if provider == nil ||
		messageID == nil {
		v.Add(
			"provider",
			"provider and provider_message_id must be supplied together",
		)

		return
	}

	validateOptionalText(
		v,
		"provider",
		provider,
		maxProviderLength,
	)

	validateOptionalText(
		v,
		"provider_message_id",
		messageID,
		maxProviderMessageIDLength,
	)
}

// -------------------------------------------------------------------------
// Delivery Lifecycle Inputs
// -------------------------------------------------------------------------

func ValidateStartDeliveryInput(
	input StartDeliveryInput,
) error {
	var v validation.Validator

	validateProviderPair(
		&v,
		input.Provider,
		input.ProviderMessageID,
	)

	return v.Error()
}

func ValidateMarkSentInput(
	input MarkSentInput,
) error {
	var v validation.Validator

	validateProviderPair(
		&v,
		input.Provider,
		input.ProviderMessageID,
	)

	return v.Error()
}

func ValidateMarkFailedInput(
	input MarkFailedInput,
) error {
	var v validation.Validator

	validateOptionalText(
		&v,
		"failure_code",
		input.FailureCode,
		maxFailureCodeLength,
	)

	validateOptionalText(
		&v,
		"failure_message",
		input.FailureMessage,
		maxFailureMessageLength,
	)

	if input.FailureCode == nil &&
		input.FailureMessage == nil {
		v.Add(
			"failure",
			"failure_code or failure_message is required",
		)
	}

	return v.Error()
}

func ValidateCancelInput(
	input CancelInput,
) error {
	var v validation.Validator

	validateOptionalText(
		&v,
		"reason",
		input.Reason,
		maxFailureMessageLength,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Email Message
// -------------------------------------------------------------------------

func ValidateEmailMessage(
	message EmailMessage,
) error {
	var v validation.Validator

	v.Check(
		!message.NotificationID.IsZero(),
		"notification_id",
		"is required",
	)

	validateOptionalIdentifier(
		&v,
		"property_id",
		message.PropertyID,
	)

	validateRecipient(
		&v,
		ChannelEmail,
		message.To,
	)

	validateRequiredText(
		&v,
		"subject",
		message.Subject,
		maxSubjectLength,
	)

	validateRequiredText(
		&v,
		"text_body",
		message.TextBody,
		maxTextBodyLength,
	)

	validateOptionalText(
		&v,
		"html_body",
		message.HTMLBody,
		maxHTMLBodyLength,
	)

	validateNoHeaderInjection(
		&v,
		"subject",
		message.Subject,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Queue Filter
// -------------------------------------------------------------------------

func ValidateQueueFilter(
	filter QueueFilter,
) error {
	var v validation.Validator

	validateChannel(
		&v,
		filter.Channel,
	)

	v.Check(
		!filter.ReadyAt.IsZero(),
		"ready_at",
		"is required",
	)

	v.Check(
		filter.Limit > 0,
		"limit",
		"must be greater than zero",
	)

	v.Check(
		filter.Limit <= maxQueueBatchSize,
		"limit",
		fmt.Sprintf(
			"must not exceed %d",
			maxQueueBatchSize,
		),
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Notification Filters
// -------------------------------------------------------------------------

func ValidateNotificationListFilter(
	filter NotificationListFilter,
) error {
	var v validation.Validator

	validateOptionalIdentifier(
		&v,
		"property_id",
		filter.PropertyID,
	)

	if filter.Channel != nil {
		validateChannel(
			&v,
			*filter.Channel,
		)
	}

	if filter.Status != nil {
		validateStatus(
			&v,
			*filter.Status,
		)
	}

	validateOptionalText(
		&v,
		"recipient_address",
		filter.RecipientAddress,
		maxRecipientAddressLength,
	)

	validateOptionalText(
		&v,
		"resource_type",
		filter.ResourceType,
		maxResourceTypeLength,
	)

	validateOptionalText(
		&v,
		"resource_id",
		filter.ResourceID,
		maxResourceIDLength,
	)

	if (filter.ResourceType == nil) !=
		(filter.ResourceID == nil) {
		v.Add(
			"resource",
			"resource_type and resource_id must be supplied together",
		)
	}

	validateOptionalText(
		&v,
		"provider",
		filter.Provider,
		maxProviderLength,
	)

	if filter.ScheduledFrom != nil &&
		filter.ScheduledTo != nil &&
		filter.ScheduledFrom.After(
			*filter.ScheduledTo,
		) {
		v.Add(
			"scheduled_from",
			"must not be after scheduled_to",
		)
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Template Filters
// -------------------------------------------------------------------------

func ValidateTemplateListFilter(
	filter TemplateListFilter,
) error {
	var v validation.Validator

	validateOptionalIdentifier(
		&v,
		"property_id",
		filter.PropertyID,
	)

	if filter.Channel != nil {
		validateChannel(
			&v,
			*filter.Channel,
		)
	}

	validateOptionalText(
		&v,
		"name",
		filter.Name,
		maxTemplateNameLength,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Lookups
// -------------------------------------------------------------------------

func ValidateNotificationLookup(
	notificationID identifiers.ID,
) error {
	var v validation.Validator

	v.Check(
		!notificationID.IsZero(),
		"notification_id",
		"is required",
	)

	return v.Error()
}

func ValidatePropertyNotificationLookup(
	propertyID identifiers.ID,
	notificationID identifiers.ID,
) error {
	var v validation.Validator

	v.Check(
		!propertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!notificationID.IsZero(),
		"notification_id",
		"is required",
	)

	return v.Error()
}

func ValidateTemplateLookup(
	templateID identifiers.ID,
) error {
	var v validation.Validator

	v.Check(
		!templateID.IsZero(),
		"template_id",
		"is required",
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Metadata Safety
// -------------------------------------------------------------------------

func ValidateMetadata(
	metadata Metadata,
) error {
	return validateMetadata(metadata)
}

func validateMetadata(
	metadata Metadata,
) error {
	if metadata == nil {
		return nil
	}

	encoded, err := json.Marshal(metadata)
	if err != nil {
		return ErrInvalidMetadata(
			"must contain JSON-compatible values",
		)
	}

	if len(encoded) >
		maxNotificationMetadataBytes {
		return ErrMetadataTooLarge(
			maxNotificationMetadataBytes,
		)
	}

	var value any

	if err := json.Unmarshal(
		encoded,
		&value,
	); err != nil {
		return ErrInvalidMetadata(
			"must contain valid JSON-compatible values",
		)
	}

	object, ok :=
		value.(map[string]any)
	if !ok {
		return ErrInvalidMetadata(
			"must be a JSON object",
		)
	}

	return inspectMetadataObject(
		object,
		"",
		0,
	)
}

// Template data gets the same credential-field screening as persisted
// metadata even though it is not necessarily persisted. This prevents a
// generic renderer from accidentally receiving obvious application secrets.
func validateTemplateData(
	data map[string]any,
) error {
	if data == nil {
		return nil
	}

	encoded, err := json.Marshal(data)
	if err != nil {
		return ErrInvalidMetadata(
			"template data must contain JSON-compatible values",
		)
	}

	if len(encoded) >
		maxNotificationMetadataBytes {
		return ErrMetadataTooLarge(
			maxNotificationMetadataBytes,
		)
	}

	var value any

	if err := json.Unmarshal(
		encoded,
		&value,
	); err != nil {
		return ErrInvalidMetadata(
			"template data must contain valid JSON-compatible values",
		)
	}

	object, ok :=
		value.(map[string]any)
	if !ok {
		return ErrInvalidMetadata(
			"template data must be a JSON object",
		)
	}

	return inspectMetadataObject(
		object,
		"",
		0,
	)
}

func inspectMetadataObject(
	object map[string]any,
	parentPath string,
	depth int,
) error {
	if depth >
		maxNotificationDataDepth {
		return ErrInvalidMetadata(
			fmt.Sprintf(
				"must not exceed %d nested levels",
				maxNotificationDataDepth,
			),
		)
	}

	for key, value := range object {
		path := key

		if parentPath != "" {
			path =
				parentPath +
					"." +
					key
		}

		if isSensitiveNotificationKey(
			key,
		) {
			return ErrSensitiveMetadataField(
				path,
			)
		}

		switch typed :=
			value.(type) {
		case map[string]any:
			if err :=
				inspectMetadataObject(
					typed,
					path,
					depth+1,
				); err != nil {
				return err
			}

		case []any:
			if err :=
				inspectMetadataArray(
					typed,
					path,
					depth+1,
				); err != nil {
				return err
			}
		}
	}

	return nil
}

func inspectMetadataArray(
	values []any,
	parentPath string,
	depth int,
) error {
	if depth >
		maxNotificationDataDepth {
		return ErrInvalidMetadata(
			fmt.Sprintf(
				"must not exceed %d nested levels",
				maxNotificationDataDepth,
			),
		)
	}

	for index, value := range values {
		path := fmt.Sprintf(
			"%s[%d]",
			parentPath,
			index,
		)

		switch typed :=
			value.(type) {
		case map[string]any:
			if err :=
				inspectMetadataObject(
					typed,
					path,
					depth+1,
				); err != nil {
				return err
			}

		case []any:
			if err :=
				inspectMetadataArray(
					typed,
					path,
					depth+1,
				); err != nil {
				return err
			}
		}
	}

	return nil
}

func isSensitiveNotificationKey(
	key string,
) bool {
	normalized :=
		normalizeNotificationKey(key)

	if _, exists := sensitiveNotificationKeys[normalized]; exists {
		return true
	}

	compact := strings.ReplaceAll(
		normalized,
		"_",
		"",
	)

	for candidate := range sensitiveNotificationKeys {
		candidateCompact :=
			strings.ReplaceAll(
				candidate,
				"_",
				"",
			)

		if compact == candidateCompact {
			return true
		}
	}

	return false
}

func normalizeNotificationKey(
	key string,
) string {
	key = strings.TrimSpace(key)

	if key == "" {
		return ""
	}

	var builder strings.Builder

	runes := []rune(key)

	previousUnderscore := false

	for index, current := range runes {
		switch current {
		case '-', ' ', '.', '/', '\\', ':':
			if builder.Len() > 0 &&
				!previousUnderscore {
				builder.WriteRune('_')
				previousUnderscore = true
			}

			continue
		}

		if current >= 'A' &&
			current <= 'Z' {
			if index > 0 &&
				builder.Len() > 0 &&
				!previousUnderscore {
				previous :=
					runes[index-1]

				if previous >= 'a' &&
					previous <= 'z' {
					builder.WriteRune('_')
				}
			}

			builder.WriteRune(
				current + ('a' - 'A'),
			)

			previousUnderscore = false

			continue
		}

		builder.WriteRune(current)

		previousUnderscore =
			current == '_'
	}

	return strings.Trim(
		builder.String(),
		"_",
	)
}

// -------------------------------------------------------------------------
// Header Injection Protection
// -------------------------------------------------------------------------

func validateNoHeaderInjection(
	v *validation.Validator,
	field string,
	value string,
) {
	if strings.ContainsAny(
		value,
		"\r\n",
	) {
		v.Add(
			field,
			"must not contain carriage-return or newline characters",
		)
	}
}

// -------------------------------------------------------------------------
// Scheduling
// -------------------------------------------------------------------------

func ValidateScheduledAt(
	scheduledAt time.Time,
) error {
	var v validation.Validator

	v.Check(
		!scheduledAt.IsZero(),
		"scheduled_at",
		"is required",
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Common Helpers
// -------------------------------------------------------------------------

func validateOptionalIdentifier(
	v *validation.Validator,
	field string,
	value *identifiers.ID,
) {
	if value == nil {
		return
	}

	v.Check(
		!value.IsZero(),
		field,
		"must be a valid identifier",
	)
}

func validateOptionalText(
	v *validation.Validator,
	field string,
	value *string,
	maximum int,
) {
	if value == nil {
		return
	}

	normalized := strings.TrimSpace(
		*value,
	)

	if normalized == "" {
		return
	}

	v.MaxLength(
		field,
		normalized,
		maximum,
	)

	if !utf8.ValidString(normalized) {
		v.Add(
			field,
			"must contain valid UTF-8 text",
		)
	}
}

func validateRequiredText(
	v *validation.Validator,
	field string,
	value string,
	maximum int,
) {
	value = strings.TrimSpace(value)

	v.Required(
		field,
		value,
	)

	if value == "" {
		return
	}

	v.MaxLength(
		field,
		value,
		maximum,
	)

	if !utf8.ValidString(value) {
		v.Add(
			field,
			"must contain valid UTF-8 text",
		)
	}
}
