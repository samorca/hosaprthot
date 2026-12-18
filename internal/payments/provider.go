package payments

import (
	"context"
	"errors"
	"strings"

	"github.com/samorca/gcirh/internal/platform/identifiers"
)

// -------------------------------------------------------------------------
// Provider Operation Status
// -------------------------------------------------------------------------

// ProviderStatus is the normalized result returned by a payment provider.
//
// Provider adapters must translate provider-specific states into these values
// before returning control to the payments domain.
type ProviderStatus string

const (
	ProviderStatusPending    ProviderStatus = "PENDING"
	ProviderStatusProcessing ProviderStatus = "PROCESSING"
	ProviderStatusSucceeded  ProviderStatus = "SUCCEEDED"
	ProviderStatusFailed     ProviderStatus = "FAILED"
	ProviderStatusCancelled  ProviderStatus = "CANCELLED"
)

// Valid reports whether the normalized provider status is supported.
func (s ProviderStatus) Valid() bool {
	switch s {
	case ProviderStatusPending,
		ProviderStatusProcessing,
		ProviderStatusSucceeded,
		ProviderStatusFailed,
		ProviderStatusCancelled:
		return true

	default:
		return false
	}
}

// String returns the normalized provider representation.
func (s ProviderStatus) String() string {
	return string(s)
}

// ParseProviderStatus normalizes an external provider status.
func ParseProviderStatus(
	value string,
) ProviderStatus {
	return ProviderStatus(
		strings.ToUpper(
			strings.TrimSpace(value),
		),
	)
}

// -------------------------------------------------------------------------
// Provider Registry
// -------------------------------------------------------------------------

// ProviderRegistry resolves configured payment providers by canonical name.
//
// The registry allows the payments service to support multiple integrations
// without importing provider-specific implementations.
type ProviderRegistry interface {
	Get(
		name string,
	) (Provider, error)
}

// -------------------------------------------------------------------------
// Provider
// -------------------------------------------------------------------------

// Provider defines the payment-provider capabilities required by the core
// payments domain.
//
// Implementations may wrap provider SDKs or HTTP clients, but those
// implementation details must remain outside this package's core model.
type Provider interface {
	// Name returns the stable canonical provider identifier.
	//
	// Examples may include:
	//
	//	STRIPE
	//	PAYSTACK
	//	ADYEN
	//
	// The exact supported set comes from application configuration.
	Name() string

	// CreatePayment starts or creates collection with the external provider.
	CreatePayment(
		ctx context.Context,
		request ProviderPaymentRequest,
	) (*ProviderPaymentResult, error)

	// GetPayment retrieves the provider's current authoritative state for a
	// previously created provider payment.
	GetPayment(
		ctx context.Context,
		providerPaymentID string,
	) (*ProviderPaymentResult, error)

	// CancelPayment requests cancellation of a provider payment when the
	// provider supports cancellation for its current state.
	CancelPayment(
		ctx context.Context,
		providerPaymentID string,
	) (*ProviderPaymentResult, error)

	// CreateRefund starts a refund against a successful provider payment.
	CreateRefund(
		ctx context.Context,
		request ProviderRefundRequest,
	) (*ProviderRefundResult, error)

	// GetRefund retrieves the provider's current authoritative refund state.
	GetRefund(
		ctx context.Context,
		providerRefundID string,
	) (*ProviderRefundResult, error)

	// CancelRefund requests cancellation of a provider refund when supported
	// by the provider and current refund state.
	CancelRefund(
		ctx context.Context,
		providerRefundID string,
	) (*ProviderRefundResult, error)
}

// -------------------------------------------------------------------------
// Payment Request
// -------------------------------------------------------------------------

// ProviderPaymentRequest contains the non-secret business information a
// provider adapter needs to create a payment.
//
// Payment credentials/tokens are intentionally represented by PaymentMethodRef
// rather than raw card/bank details.
type ProviderPaymentRequest struct {
	PaymentID identifiers.ID

	PropertyID identifiers.ID

	AmountMinor int64

	Currency string

	Method Method

	// PaymentMethodRef is an opaque provider-safe reference to a previously
	// tokenized or otherwise externally managed payment method.
	//
	// The payments domain must never interpret this value as raw card or bank
	// account data.
	PaymentMethodRef *string

	// IdempotencyKey may be passed through to a provider that supports
	// provider-side idempotency.
	IdempotencyKey *string

	Description *string

	Metadata map[string]string
}

// -------------------------------------------------------------------------
// Payment Result
// -------------------------------------------------------------------------

// ProviderPaymentResult is the normalized result of a provider payment
// operation.
type ProviderPaymentResult struct {
	Provider string

	ProviderPaymentID string

	Status ProviderStatus

	AmountMinor int64

	Currency string

	FailureCode *string

	FailureMessage *string

	Metadata map[string]string
}

// Reference returns the normalized provider reference.
func (r ProviderPaymentResult) Reference() ProviderReference {
	return ProviderReference{
		Provider: NormalizeProvider(
			r.Provider,
		),

		PaymentID: strings.TrimSpace(
			r.ProviderPaymentID,
		),
	}
}

// -------------------------------------------------------------------------
// Refund Request
// -------------------------------------------------------------------------

// ProviderRefundRequest contains the business data required to request a
// refund.
type ProviderRefundRequest struct {
	RefundID identifiers.ID

	PaymentID identifiers.ID

	PropertyID identifiers.ID

	ProviderPaymentID string

	AmountMinor int64

	Currency string

	IdempotencyKey *string

	Reason *string

	Metadata map[string]string
}

// -------------------------------------------------------------------------
// Refund Result
// -------------------------------------------------------------------------

// ProviderRefundResult is the provider-neutral refund response.
type ProviderRefundResult struct {
	Provider string

	ProviderRefundID string

	ProviderPaymentID string

	Status ProviderStatus

	AmountMinor int64

	Currency string

	FailureCode *string

	FailureMessage *string

	Metadata map[string]string
}

// -------------------------------------------------------------------------
// Provider Validation
// -------------------------------------------------------------------------

// ValidateProviderPaymentRequest performs structural validation before an
// adapter receives a payment request.
func ValidateProviderPaymentRequest(
	request ProviderPaymentRequest,
) error {
	if request.PaymentID.IsZero() {
		return errors.New(
			"provider payment request requires payment id",
		)
	}

	if request.PropertyID.IsZero() {
		return errors.New(
			"provider payment request requires property id",
		)
	}

	if request.AmountMinor <= 0 {
		return ErrInvalidPaymentAmount(
			request.AmountMinor,
		)
	}

	if err := ValidateCurrency(
		request.Currency,
	); err != nil {
		return err
	}

	if err := ValidatePaymentMethod(
		request.Method,
	); err != nil {
		return err
	}

	if request.PaymentMethodRef != nil &&
		strings.TrimSpace(
			*request.PaymentMethodRef,
		) == "" {
		return errors.New(
			"provider payment method reference must not be blank",
		)
	}

	return nil
}

// ValidateProviderPaymentResult validates normalized provider output.
//
// This catches malformed adapters before provider data reaches persistence.
func ValidateProviderPaymentResult(
	result ProviderPaymentResult,
) error {
	reference := result.Reference()

	if err := ValidateProviderReference(
		reference,
	); err != nil {
		return err
	}

	if !result.Status.Valid() {
		return errors.New(
			"provider returned unsupported payment status",
		)
	}

	if result.AmountMinor <= 0 {
		return ErrInvalidPaymentAmount(
			result.AmountMinor,
		)
	}

	if err := ValidateCurrency(
		result.Currency,
	); err != nil {
		return err
	}

	return nil
}

// ValidateProviderRefundRequest performs structural validation before the
// provider receives a refund request.
func ValidateProviderRefundRequest(
	request ProviderRefundRequest,
) error {
	if request.RefundID.IsZero() {
		return errors.New(
			"provider refund request requires refund id",
		)
	}

	if request.PaymentID.IsZero() {
		return errors.New(
			"provider refund request requires payment id",
		)
	}

	if request.PropertyID.IsZero() {
		return errors.New(
			"provider refund request requires property id",
		)
	}

	if strings.TrimSpace(
		request.ProviderPaymentID,
	) == "" {
		return errors.New(
			"provider refund request requires provider payment id",
		)
	}

	if request.AmountMinor <= 0 {
		return ErrInvalidRefundAmount(
			request.AmountMinor,
		)
	}

	if err := ValidateCurrency(
		request.Currency,
	); err != nil {
		return err
	}

	return nil
}

// ValidateProviderRefundResult validates normalized provider refund output.
func ValidateProviderRefundResult(
	result ProviderRefundResult,
) error {
	if strings.TrimSpace(
		result.Provider,
	) == "" {
		return errors.New(
			"provider refund result requires provider",
		)
	}

	if strings.TrimSpace(
		result.ProviderRefundID,
	) == "" {
		return errors.New(
			"provider refund result requires provider refund id",
		)
	}

	if strings.TrimSpace(
		result.ProviderPaymentID,
	) == "" {
		return errors.New(
			"provider refund result requires provider payment id",
		)
	}

	if !result.Status.Valid() {
		return errors.New(
			"provider returned unsupported refund status",
		)
	}

	if result.AmountMinor <= 0 {
		return ErrInvalidRefundAmount(
			result.AmountMinor,
		)
	}

	if err := ValidateCurrency(
		result.Currency,
	); err != nil {
		return err
	}

	return nil
}

// -------------------------------------------------------------------------
// Provider Result Mapping
// -------------------------------------------------------------------------

// PaymentStatusFromProvider converts a normalized provider state into the
// domain payment lifecycle state.
func PaymentStatusFromProvider(
	status ProviderStatus,
) (Status, error) {
	switch status {
	case ProviderStatusPending:
		return StatusPending, nil

	case ProviderStatusProcessing:
		return StatusProcessing, nil

	case ProviderStatusSucceeded:
		return StatusSucceeded, nil

	case ProviderStatusFailed:
		return StatusFailed, nil

	case ProviderStatusCancelled:
		return StatusCancelled, nil

	default:
		return "", errors.New(
			"unsupported provider payment status",
		)
	}
}

// RefundStatusFromProvider converts a normalized provider state into the
// refund lifecycle state.
func RefundStatusFromProvider(
	status ProviderStatus,
) (RefundStatus, error) {
	switch status {
	case ProviderStatusPending:
		return RefundStatusPending, nil

	case ProviderStatusProcessing:
		return RefundStatusProcessing, nil

	case ProviderStatusSucceeded:
		return RefundStatusSucceeded, nil

	case ProviderStatusFailed:
		return RefundStatusFailed, nil

	case ProviderStatusCancelled:
		return RefundStatusCancelled, nil

	default:
		return "", errors.New(
			"unsupported provider refund status",
		)
	}
}

// -------------------------------------------------------------------------
// Metadata Copy
// -------------------------------------------------------------------------

// CloneProviderMetadata defensively copies provider metadata.
//
// Provider responses may contain maps owned by SDKs or adapters, so callers
// should not retain those maps directly.
func CloneProviderMetadata(
	metadata map[string]string,
) map[string]string {
	if len(metadata) == 0 {
		return nil
	}

	result := make(
		map[string]string,
		len(metadata),
	)

	for key, value := range metadata {
		key = strings.TrimSpace(key)

		if key == "" {
			continue
		}

		result[key] = value
	}

	if len(result) == 0 {
		return nil
	}

	return result
}
