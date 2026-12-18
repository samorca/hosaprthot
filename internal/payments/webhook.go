package payments

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/samorca/gcirh/internal/platform/identifiers"
)

// -------------------------------------------------------------------------
// Webhook Event Type
// -------------------------------------------------------------------------

// WebhookEventType identifies the normalized kind of provider event.
//
// Provider adapters translate their provider-specific event names into these
// domain-neutral event types.
type WebhookEventType string

const (
	WebhookEventPaymentPending WebhookEventType = "PAYMENT_PENDING"

	WebhookEventPaymentProcessing WebhookEventType = "PAYMENT_PROCESSING"

	WebhookEventPaymentSucceeded WebhookEventType = "PAYMENT_SUCCEEDED"

	WebhookEventPaymentFailed WebhookEventType = "PAYMENT_FAILED"

	WebhookEventPaymentCancelled WebhookEventType = "PAYMENT_CANCELLED"

	WebhookEventRefundPending WebhookEventType = "REFUND_PENDING"

	WebhookEventRefundProcessing WebhookEventType = "REFUND_PROCESSING"

	WebhookEventRefundSucceeded WebhookEventType = "REFUND_SUCCEEDED"

	WebhookEventRefundFailed WebhookEventType = "REFUND_FAILED"

	WebhookEventRefundCancelled WebhookEventType = "REFUND_CANCELLED"
)

// Valid reports whether the normalized webhook event type is supported.
func (t WebhookEventType) Valid() bool {
	switch t {
	case WebhookEventPaymentPending,
		WebhookEventPaymentProcessing,
		WebhookEventPaymentSucceeded,
		WebhookEventPaymentFailed,
		WebhookEventPaymentCancelled,
		WebhookEventRefundPending,
		WebhookEventRefundProcessing,
		WebhookEventRefundSucceeded,
		WebhookEventRefundFailed,
		WebhookEventRefundCancelled:
		return true

	default:
		return false
	}
}

// String returns the canonical representation.
func (t WebhookEventType) String() string {
	return string(t)
}

// IsPayment reports whether this event concerns a payment.
func (t WebhookEventType) IsPayment() bool {
	switch t {
	case WebhookEventPaymentPending,
		WebhookEventPaymentProcessing,
		WebhookEventPaymentSucceeded,
		WebhookEventPaymentFailed,
		WebhookEventPaymentCancelled:
		return true

	default:
		return false
	}
}

// IsRefund reports whether this event concerns a refund.
func (t WebhookEventType) IsRefund() bool {
	switch t {
	case WebhookEventRefundPending,
		WebhookEventRefundProcessing,
		WebhookEventRefundSucceeded,
		WebhookEventRefundFailed,
		WebhookEventRefundCancelled:
		return true

	default:
		return false
	}
}

// -------------------------------------------------------------------------
// Verified Webhook Event
// -------------------------------------------------------------------------

// WebhookEvent is a provider-neutral, already-authenticated event.
//
// Raw provider payloads and signatures should not be trusted directly by the
// core payments service. A WebhookVerifier must authenticate and normalize
// them first.
type WebhookEvent struct {
	// EventID is the provider's webhook/event identifier.
	EventID string

	Provider string

	Type WebhookEventType

	// PropertyID identifies the local property when the adapter can recover
	// it from trusted provider metadata.
	PropertyID identifiers.ID

	// PaymentID is the local payment identifier recovered from trusted
	// provider metadata.
	PaymentID identifiers.ID

	// RefundID is required for normalized refund events.
	RefundID *identifiers.ID

	ProviderPaymentID string

	ProviderRefundID *string

	AmountMinor int64

	Currency string

	FailureCode *string

	FailureMessage *string

	Metadata map[string]string
}

// -------------------------------------------------------------------------
// Raw Webhook Request
// -------------------------------------------------------------------------

// WebhookRequest contains the information required by a provider-specific
// webhook verifier.
//
// Body contains the original unmodified request body. Provider signature
// implementations commonly require the exact received bytes.
//
// Headers are copied by the HTTP integration layer before verification.
type WebhookRequest struct {
	Provider string

	Body []byte

	Headers map[string][]string
}

// -------------------------------------------------------------------------
// Webhook Verification
// -------------------------------------------------------------------------

// WebhookVerifier authenticates provider-specific webhook requests and
// converts them into normalized events.
//
// Implementations own all provider-specific details including:
//
//   - signature extraction
//   - signature verification
//   - provider event parsing
//   - provider event-name mapping
//   - extraction of trusted local identifiers
//
// The core payments package never decides whether an unverified payload is
// authentic.
type WebhookVerifier interface {
	ProviderName() string

	VerifyAndParse(
		ctx context.Context,
		request WebhookRequest,
	) (*WebhookEvent, error)
}

// WebhookVerifierRegistry resolves the verifier for a configured provider.
type WebhookVerifierRegistry interface {
	GetWebhookVerifier(
		provider string,
	) (WebhookVerifier, error)
}

// -------------------------------------------------------------------------
// Webhook Result
// -------------------------------------------------------------------------

// WebhookResult records the normalized outcome of webhook processing.
type WebhookResult struct {
	EventID string `json:"event_id"`

	Provider string `json:"provider"`

	EventType WebhookEventType `json:"event_type"`

	Accepted bool `json:"accepted"`

	Payment *Payment `json:"payment,omitempty"`

	Refund *Refund `json:"refund,omitempty"`
}

// -------------------------------------------------------------------------
// Webhook Processor
// -------------------------------------------------------------------------

// WebhookProcessor coordinates verification and domain reconciliation.
//
// It deliberately does not understand provider-specific signatures or raw
// provider event schemas.
type WebhookProcessor struct {
	service *Service

	verifiers WebhookVerifierRegistry
}

// WebhookProcessorConfig contains webhook processing dependencies.
type WebhookProcessorConfig struct {
	Service *Service

	Verifiers WebhookVerifierRegistry
}

// NewWebhookProcessor creates the provider-neutral webhook processor.
func NewWebhookProcessor(
	cfg WebhookProcessorConfig,
) (*WebhookProcessor, error) {
	if cfg.Service == nil {
		return nil, errors.New(
			"payments webhook service must not be nil",
		)
	}

	if cfg.Verifiers == nil {
		return nil, errors.New(
			"payments webhook verifier registry must not be nil",
		)
	}

	return &WebhookProcessor{
		service: cfg.Service,

		verifiers: cfg.Verifiers,
	}, nil
}

// Process authenticates and applies one provider webhook.
//
// Verification always occurs before any payment-domain mutation.
func (p *WebhookProcessor) Process(
	ctx context.Context,
	request WebhookRequest,
) (*WebhookResult, error) {
	if p == nil {
		return nil, errors.New(
			"payments webhook processor is not initialized",
		)
	}

	providerName := NormalizeProvider(
		request.Provider,
	)

	if providerName == "" {
		return nil, errors.New(
			"payments webhook provider is required",
		)
	}

	verifier, err :=
		p.verifiers.GetWebhookVerifier(
			providerName,
		)
	if err != nil {
		return nil, ErrProviderFailure(
			"payments.webhook.verifier",
			err,
		)
	}

	if verifier == nil {
		return nil, ErrProviderFailure(
			"payments.webhook.verifier",
			errors.New(
				"webhook verifier registry returned nil verifier",
			),
		)
	}

	event, err := verifier.VerifyAndParse(
		ctx,
		cloneWebhookRequest(request),
	)
	if err != nil {
		return nil, ErrProviderFailure(
			"payments.webhook.verify",
			err,
		)
	}

	if event == nil {
		return nil, ErrProviderFailure(
			"payments.webhook.verify",
			errors.New(
				"webhook verifier returned nil event",
			),
		)
	}

	normalized := normalizeWebhookEvent(
		*event,
	)

	if err := ValidateWebhookEvent(
		normalized,
	); err != nil {
		return nil, ErrProviderFailure(
			"payments.webhook.validate",
			err,
		)
	}

	if normalized.Provider != providerName {
		return nil, ErrProviderFailure(
			"payments.webhook.validate",
			errors.New(
				"verified webhook provider does not match requested provider",
			),
		)
	}

	if normalized.Type.IsPayment() {
		return p.processPaymentEvent(
			ctx,
			normalized,
		)
	}

	if normalized.Type.IsRefund() {
		return p.processRefundEvent(
			ctx,
			normalized,
		)
	}

	return nil, ErrProviderFailure(
		"payments.webhook.process",
		errors.New(
			"unsupported normalized webhook event",
		),
	)
}

// -------------------------------------------------------------------------
// Payment Webhooks
// -------------------------------------------------------------------------

func (p *WebhookProcessor) processPaymentEvent(
	ctx context.Context,
	event WebhookEvent,
) (*WebhookResult, error) {
	payment, err := p.service.GetPayment(
		ctx,
		event.PropertyID,
		event.PaymentID,
	)
	if err != nil {
		return nil, err
	}

	if payment.IsDeleted() {
		return nil, ErrPaymentDeleted(
			payment.ID,
		)
	}

	if err := validatePaymentWebhookIdentity(
		payment,
		event,
	); err != nil {
		return nil, err
	}

	result := ProviderPaymentResult{
		Provider: event.Provider,

		ProviderPaymentID: event.ProviderPaymentID,

		Status: providerStatusForPaymentWebhook(
			event.Type,
		),

		AmountMinor: event.AmountMinor,

		Currency: event.Currency,

		FailureCode: cloneStringPointer(
			event.FailureCode,
		),

		FailureMessage: cloneStringPointer(
			event.FailureMessage,
		),

		Metadata: CloneProviderMetadata(
			event.Metadata,
		),
	}

	if err := ValidateProviderPaymentResult(
		result,
	); err != nil {
		return nil, ErrProviderFailure(
			"payments.webhook.payment",
			err,
		)
	}

	if payment.AmountMinor !=
		result.AmountMinor {
		return nil, ErrProviderFailure(
			"payments.webhook.payment",
			errors.New(
				"webhook payment amount does not match local payment",
			),
		)
	}

	if NormalizeCurrency(payment.Currency) !=
		NormalizeCurrency(result.Currency) {
		return nil, ErrProviderFailure(
			"payments.webhook.payment",
			errors.New(
				"webhook payment currency does not match local payment",
			),
		)
	}

	if ProviderStatus(payment.Status.String()) == result.Status {
		return &WebhookResult{
			EventID:   event.EventID,
			Provider:  event.Provider,
			EventType: event.Type,
			Accepted:  true,
			Payment:   payment,
		}, nil
	}

	// A provider may asynchronously report a transaction before the initiating
	// request finished persisting PROCESSING locally.
	//
	// Bring PENDING into PROCESSING first so the normal lifecycle remains:
	//
	//	PENDING -> PROCESSING -> terminal
	if payment.Status == StatusPending {
		provider := event.Provider
		providerPaymentID :=
			event.ProviderPaymentID

		payment, err = p.service.StartPayment(
			ctx,
			event.PropertyID,
			event.PaymentID,
			StartPaymentInput{
				Provider: &provider,

				ProviderPaymentID: &providerPaymentID,
			},
		)
		if err != nil {
			return nil, err
		}
	}

	updated, err :=
		p.service.applyProviderPaymentResult(
			ctx,
			payment,
			result,
		)
	if err != nil {
		return nil, err
	}

	return &WebhookResult{
		EventID: event.EventID,

		Provider: event.Provider,

		EventType: event.Type,

		Accepted: true,

		Payment: updated,
	}, nil
}

func validatePaymentWebhookIdentity(
	payment *Payment,
	event WebhookEvent,
) error {
	if payment == nil {
		return errors.New(
			"webhook payment must not be nil",
		)
	}

	if payment.PropertyID !=
		event.PropertyID {
		return ErrPaymentPropertyMismatch()
	}

	if payment.ID != event.PaymentID {
		return ErrPaymentNotFound(
			event.PaymentID,
		)
	}

	if reference :=
		payment.ProviderReference(); reference != nil {
		if reference.Provider !=
			event.Provider {
			return ErrProviderFailure(
				"payments.webhook.payment",
				errors.New(
					"webhook provider does not match local payment provider",
				),
			)
		}

		if reference.PaymentID !=
			event.ProviderPaymentID {
			return ErrProviderFailure(
				"payments.webhook.payment",
				errors.New(
					"webhook provider payment id does not match local payment",
				),
			)
		}
	}

	return nil
}

func providerStatusForPaymentWebhook(
	eventType WebhookEventType,
) ProviderStatus {
	switch eventType {
	case WebhookEventPaymentPending:
		return ProviderStatusPending

	case WebhookEventPaymentProcessing:
		return ProviderStatusProcessing

	case WebhookEventPaymentSucceeded:
		return ProviderStatusSucceeded

	case WebhookEventPaymentFailed:
		return ProviderStatusFailed

	case WebhookEventPaymentCancelled:
		return ProviderStatusCancelled

	default:
		return ""
	}
}

// -------------------------------------------------------------------------
// Refund Webhooks
// -------------------------------------------------------------------------

func (p *WebhookProcessor) processRefundEvent(
	ctx context.Context,
	event WebhookEvent,
) (*WebhookResult, error) {
	if event.RefundID == nil {
		return nil, ErrProviderFailure(
			"payments.webhook.refund",
			errors.New(
				"refund webhook does not contain local refund id",
			),
		)
	}

	payment, err := p.service.GetPayment(
		ctx,
		event.PropertyID,
		event.PaymentID,
	)
	if err != nil {
		return nil, err
	}

	refund, err := p.service.GetRefund(
		ctx,
		event.PropertyID,
		event.PaymentID,
		*event.RefundID,
	)
	if err != nil {
		return nil, err
	}

	if payment.IsDeleted() {
		return nil, ErrPaymentDeleted(
			payment.ID,
		)
	}

	if refund.IsDeleted() {
		return nil, ErrRefundDeleted(
			refund.ID,
		)
	}

	if err := validateRefundWebhookIdentity(
		payment,
		refund,
		event,
	); err != nil {
		return nil, err
	}

	providerRefundID := ""

	if event.ProviderRefundID != nil {
		providerRefundID =
			*event.ProviderRefundID
	}

	result := ProviderRefundResult{
		Provider: event.Provider,

		ProviderRefundID: providerRefundID,

		ProviderPaymentID: event.ProviderPaymentID,

		Status: providerStatusForRefundWebhook(
			event.Type,
		),

		AmountMinor: event.AmountMinor,

		Currency: event.Currency,

		FailureCode: cloneStringPointer(
			event.FailureCode,
		),

		FailureMessage: cloneStringPointer(
			event.FailureMessage,
		),

		Metadata: CloneProviderMetadata(
			event.Metadata,
		),
	}

	if err := ValidateProviderRefundResult(
		result,
	); err != nil {
		return nil, ErrProviderFailure(
			"payments.webhook.refund",
			err,
		)
	}

	if refund.AmountMinor !=
		result.AmountMinor {
		return nil, ErrProviderFailure(
			"payments.webhook.refund",
			errors.New(
				"webhook refund amount does not match local refund",
			),
		)
	}

	if NormalizeCurrency(payment.Currency) !=
		NormalizeCurrency(result.Currency) {
		return nil, ErrProviderFailure(
			"payments.webhook.refund",
			errors.New(
				"webhook refund currency does not match payment currency",
			),
		)
	}

	// As with payments, asynchronous provider delivery may race the initiating
	// request. Establish PROCESSING before applying a terminal result.
	if refund.Status == RefundStatusPending {
		refundID :=
			result.ProviderRefundID

		refund, err = p.service.StartRefund(
			ctx,
			event.PropertyID,
			event.PaymentID,
			refund.ID,
			StartRefundInput{
				ProviderRefundID: &refundID,
			},
		)
		if err != nil {
			return nil, err
		}
	}

	updated, err :=
		p.service.applyProviderRefundResult(
			ctx,
			payment,
			refund,
			result,
		)
	if err != nil {
		return nil, err
	}

	return &WebhookResult{
		EventID: event.EventID,

		Provider: event.Provider,

		EventType: event.Type,

		Accepted: true,

		Refund: updated,
	}, nil
}

func validateRefundWebhookIdentity(
	payment *Payment,
	refund *Refund,
	event WebhookEvent,
) error {
	if payment == nil || refund == nil {
		return errors.New(
			"webhook payment and refund must not be nil",
		)
	}

	if payment.PropertyID !=
		event.PropertyID {
		return ErrPaymentPropertyMismatch()
	}

	if payment.ID != event.PaymentID {
		return ErrPaymentNotFound(
			event.PaymentID,
		)
	}

	if refund.PropertyID !=
		event.PropertyID ||
		refund.PaymentID !=
			event.PaymentID {
		return ErrRefundPaymentMismatch()
	}

	if event.RefundID == nil ||
		refund.ID != *event.RefundID {
		return ErrRefundPaymentMismatch()
	}

	paymentReference :=
		payment.ProviderReference()

	if paymentReference == nil {
		return ErrProviderReferenceIncomplete()
	}

	if paymentReference.Provider !=
		event.Provider {
		return ErrProviderFailure(
			"payments.webhook.refund",
			errors.New(
				"webhook provider does not match local payment provider",
			),
		)
	}

	if paymentReference.PaymentID !=
		event.ProviderPaymentID {
		return ErrProviderFailure(
			"payments.webhook.refund",
			errors.New(
				"webhook provider payment id does not match local payment",
			),
		)
	}

	if refund.ProviderRefundID != nil &&
		event.ProviderRefundID != nil &&
		*refund.ProviderRefundID !=
			*event.ProviderRefundID {
		return ErrProviderFailure(
			"payments.webhook.refund",
			errors.New(
				"webhook provider refund id does not match local refund",
			),
		)
	}

	return nil
}

func providerStatusForRefundWebhook(
	eventType WebhookEventType,
) ProviderStatus {
	switch eventType {
	case WebhookEventRefundPending:
		return ProviderStatusPending

	case WebhookEventRefundProcessing:
		return ProviderStatusProcessing

	case WebhookEventRefundSucceeded:
		return ProviderStatusSucceeded

	case WebhookEventRefundFailed:
		return ProviderStatusFailed

	case WebhookEventRefundCancelled:
		return ProviderStatusCancelled

	default:
		return ""
	}
}

// -------------------------------------------------------------------------
// Webhook Validation
// -------------------------------------------------------------------------

// ValidateWebhookEvent validates a normalized, verified event.
//
// Authentication has already occurred before this function is called.
func ValidateWebhookEvent(
	event WebhookEvent,
) error {
	if strings.TrimSpace(
		event.EventID,
	) == "" {
		return errors.New(
			"webhook event id is required",
		)
	}

	if NormalizeProvider(
		event.Provider,
	) == "" {
		return errors.New(
			"webhook provider is required",
		)
	}

	if !event.Type.Valid() {
		return fmt.Errorf(
			"unsupported webhook event type %q",
			event.Type,
		)
	}

	if event.PropertyID.IsZero() {
		return errors.New(
			"webhook property id is required",
		)
	}

	if event.PaymentID.IsZero() {
		return errors.New(
			"webhook payment id is required",
		)
	}

	if strings.TrimSpace(
		event.ProviderPaymentID,
	) == "" {
		return errors.New(
			"webhook provider payment id is required",
		)
	}

	if event.AmountMinor <= 0 {
		return ErrInvalidPaymentAmount(
			event.AmountMinor,
		)
	}

	if err := ValidateCurrency(
		event.Currency,
	); err != nil {
		return err
	}

	if event.Type.IsRefund() {
		if event.RefundID == nil ||
			event.RefundID.IsZero() {
			return errors.New(
				"refund webhook requires local refund id",
			)
		}

		if event.ProviderRefundID == nil ||
			strings.TrimSpace(
				*event.ProviderRefundID,
			) == "" {
			return errors.New(
				"refund webhook requires provider refund id",
			)
		}
	}

	switch event.Type {
	case WebhookEventPaymentFailed,
		WebhookEventRefundFailed:
		if event.FailureCode == nil &&
			event.FailureMessage == nil {
			return errors.New(
				"failed webhook event requires failure metadata",
			)
		}
	}

	return nil
}

// -------------------------------------------------------------------------
// Normalization / Defensive Copies
// -------------------------------------------------------------------------

func normalizeWebhookEvent(
	event WebhookEvent,
) WebhookEvent {
	event.EventID =
		strings.TrimSpace(
			event.EventID,
		)

	event.Provider =
		NormalizeProvider(
			event.Provider,
		)

	event.ProviderPaymentID =
		strings.TrimSpace(
			event.ProviderPaymentID,
		)

	event.ProviderRefundID =
		NormalizeOptionalString(
			event.ProviderRefundID,
		)

	event.Currency =
		NormalizeCurrency(
			event.Currency,
		)

	event.FailureCode =
		NormalizeOptionalString(
			event.FailureCode,
		)

	event.FailureMessage =
		NormalizeOptionalString(
			event.FailureMessage,
		)

	event.RefundID =
		cloneIdentifierPointer(
			event.RefundID,
		)

	event.Metadata =
		CloneProviderMetadata(
			event.Metadata,
		)

	return event
}

func cloneWebhookRequest(
	request WebhookRequest,
) WebhookRequest {
	result := WebhookRequest{
		Provider: NormalizeProvider(
			request.Provider,
		),
	}

	if len(request.Body) > 0 {
		result.Body = make(
			[]byte,
			len(request.Body),
		)

		copy(
			result.Body,
			request.Body,
		)
	}

	if len(request.Headers) > 0 {
		result.Headers = make(
			map[string][]string,
			len(request.Headers),
		)

		for key, values := range request.Headers {
			copied := make(
				[]string,
				len(values),
			)

			copy(copied, values)

			result.Headers[key] = copied
		}
	}

	return result
}
