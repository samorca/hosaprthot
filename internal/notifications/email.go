package notifications

import (
	"context"
	"errors"
	"strings"
)

// -------------------------------------------------------------------------
// Email Sender
// -------------------------------------------------------------------------

// EmailSender is the provider-neutral outbound email transport.
//
// Implementations may wrap SMTP, an HTTP email API, or another delivery
// mechanism. Provider credentials remain inside those adapters/configuration
// and must not enter EmailMessage or Notification.
type EmailSender interface {
	// Name returns the stable provider/transport identifier.
	Name() string

	// Send delivers one already-rendered email.
	//
	// A successful call must return a complete provider reference.
	Send(
		ctx context.Context,
		message EmailMessage,
	) (*EmailResult, error)
}

// -------------------------------------------------------------------------
// Sender Registry
// -------------------------------------------------------------------------

// EmailSenderRegistry resolves configured email senders.
//
// This allows properties or application configuration to choose a sender
// without coupling the core notifications service to provider SDKs.
type EmailSenderRegistry interface {
	GetEmailSender(
		name string,
	) (EmailSender, error)
}

// -------------------------------------------------------------------------
// Default Sender Resolver
// -------------------------------------------------------------------------

// EmailSenderResolver selects the sender for one notification.
//
// Implementations can use application configuration, property configuration,
// or another trusted source to choose the provider.
type EmailSenderResolver interface {
	ResolveEmailSender(
		ctx context.Context,
		notification Notification,
	) (EmailSender, error)
}

// StaticEmailSenderResolver always returns the same sender.
//
// It is useful when the deployment has one configured outbound email
// transport.
type StaticEmailSenderResolver struct {
	sender EmailSender
}

// NewStaticEmailSenderResolver creates a resolver backed by one sender.
func NewStaticEmailSenderResolver(
	sender EmailSender,
) (*StaticEmailSenderResolver, error) {
	if sender == nil {
		return nil, errors.New(
			"notification email sender must not be nil",
		)
	}

	if NormalizeProvider(
		sender.Name(),
	) == "" {
		return nil, errors.New(
			"notification email sender name must not be empty",
		)
	}

	return &StaticEmailSenderResolver{
		sender: sender,
	}, nil
}

func (r *StaticEmailSenderResolver) ResolveEmailSender(
	_ context.Context,
	_ Notification,
) (EmailSender, error) {
	if r == nil || r.sender == nil {
		return nil, errors.New(
			"notification email sender resolver is not initialized",
		)
	}

	return r.sender, nil
}

// -------------------------------------------------------------------------
// Delivery Failure Classification
// -------------------------------------------------------------------------

// DeliveryErrorClass describes whether a transport failure may reasonably be
// retried.
//
// An adapter, not the core service, determines the correct classification for
// provider-specific errors.
type DeliveryErrorClass string

const (
	DeliveryErrorTransient DeliveryErrorClass = "TRANSIENT"

	DeliveryErrorPermanent DeliveryErrorClass = "PERMANENT"
)

func (c DeliveryErrorClass) Valid() bool {
	switch c {
	case DeliveryErrorTransient,
		DeliveryErrorPermanent:
		return true

	default:
		return false
	}
}

func (c DeliveryErrorClass) String() string {
	return string(c)
}

// DeliveryError is the normalized failure returned by email adapters.
//
// Code should contain a stable, non-secret classification suitable for
// persistence.
//
// Message must likewise contain only safe diagnostic information.
type DeliveryError struct {
	Class DeliveryErrorClass

	Code string

	Message string

	Cause error
}

func (e *DeliveryError) Error() string {
	if e == nil {
		return ""
	}

	message := strings.TrimSpace(
		e.Message,
	)

	if message != "" {
		return message
	}

	code := strings.TrimSpace(e.Code)

	if code != "" {
		return code
	}

	if e.Cause != nil {
		return "email delivery failed"
	}

	return "email delivery failed"
}

func (e *DeliveryError) Unwrap() error {
	if e == nil {
		return nil
	}

	return e.Cause
}

// Retryable reports whether the provider classified the failure as
// transient.
func (e *DeliveryError) Retryable() bool {
	return e != nil &&
		e.Class == DeliveryErrorTransient
}

// NewTransientDeliveryError creates a retryable transport failure.
func NewTransientDeliveryError(
	code string,
	message string,
	cause error,
) *DeliveryError {
	return &DeliveryError{
		Class: DeliveryErrorTransient,

		Code: strings.TrimSpace(code),

		Message: strings.TrimSpace(
			message,
		),

		Cause: cause,
	}
}

// NewPermanentDeliveryError creates a non-retryable transport failure.
func NewPermanentDeliveryError(
	code string,
	message string,
	cause error,
) *DeliveryError {
	return &DeliveryError{
		Class: DeliveryErrorPermanent,

		Code: strings.TrimSpace(code),

		Message: strings.TrimSpace(
			message,
		),

		Cause: cause,
	}
}

// -------------------------------------------------------------------------
// Delivery Result
// -------------------------------------------------------------------------

// ValidateEmailResult validates the normalized response from an email sender.
func ValidateEmailResult(
	result EmailResult,
) error {
	reference := ProviderReference{
		Provider: NormalizeProvider(
			result.Provider,
		),

		MessageID: strings.TrimSpace(
			result.MessageID,
		),
	}

	if !reference.Complete() {
		return ErrProviderReferenceIncomplete()
	}

	return ValidateProviderReference(
		reference,
	)
}

// -------------------------------------------------------------------------
// Email Message Construction
// -------------------------------------------------------------------------

// EmailMessageFromNotification converts a persisted EMAIL notification into
// the provider-neutral transport request.
//
// Delivery always uses the rendered content stored on the notification. It
// never renders the source template again.
func EmailMessageFromNotification(
	notification Notification,
) (EmailMessage, error) {
	if notification.Channel !=
		ChannelEmail {
		return EmailMessage{},
			ErrInvalidChannel(
				notification.Channel,
			)
	}

	if notification.Subject == nil {
		return EmailMessage{},
			ErrInvalidRenderedMessage(
				"subject",
				"is required for email delivery",
			)
	}

	message := EmailMessage{
		NotificationID: notification.ID,

		PropertyID: cloneIdentifierPointer(
			notification.PropertyID,
		),

		To: NormalizeRecipient(
			notification.Recipient,
		),

		Subject: strings.TrimSpace(
			*notification.Subject,
		),

		TextBody: notification.TextBody,

		HTMLBody: cloneStringPointer(
			notification.HTMLBody,
		),

		Metadata: emailMetadata(
			notification,
		),
	}

	if err := ValidateEmailMessage(
		message,
	); err != nil {
		return EmailMessage{}, err
	}

	return message, nil
}

// -------------------------------------------------------------------------
// Safe Transport Metadata
// -------------------------------------------------------------------------

// emailMetadata builds a deliberately small transport metadata set.
//
// We do not forward arbitrary Notification.Metadata to external providers.
// That data may be useful internally but does not automatically belong in a
// third-party email system.
func emailMetadata(
	notification Notification,
) map[string]string {
	result := map[string]string{
		"notification_id": notification.ID.String(),
	}

	if notification.PropertyID != nil {
		result["property_id"] =
			notification.PropertyID.String()
	}

	if notification.ResourceType != nil &&
		notification.ResourceID != nil {
		resourceType :=
			strings.TrimSpace(
				*notification.ResourceType,
			)

		resourceID :=
			strings.TrimSpace(
				*notification.ResourceID,
			)

		if resourceType != "" &&
			resourceID != "" {
			result["resource_type"] =
				resourceType

			result["resource_id"] =
				resourceID
		}
	}

	if notification.TemplateID != nil {
		result["template_id"] =
			notification.TemplateID.String()
	}

	return result
}

// -------------------------------------------------------------------------
// Delivery Error Inspection
// -------------------------------------------------------------------------

// AsDeliveryError extracts a normalized DeliveryError from an adapter error.
func AsDeliveryError(
	err error,
) (*DeliveryError, bool) {
	if err == nil {
		return nil, false
	}

	var deliveryErr *DeliveryError

	if !errors.As(
		err,
		&deliveryErr,
	) {
		return nil, false
	}

	if deliveryErr == nil {
		return nil, false
	}

	return deliveryErr, true
}
