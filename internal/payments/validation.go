package payments

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/validation"
)

const (
	maxPaymentProviderLength       = 64
	maxProviderPaymentIDLength     = 255
	maxProviderRefundIDLength      = 255
	maxPaymentIdempotencyKeyLength = 255
	maxRefundIdempotencyKeyLength  = 255
	maxPaymentDescriptionLength    = 10000
	maxRefundReasonLength          = 10000
	maxPaymentFailureCodeLength    = 128
	maxPaymentFailureMessageLength = 10000
)

var paymentCurrencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)

// -------------------------------------------------------------------------
// Payment Creation
// -------------------------------------------------------------------------

func ValidateCreatePaymentInput(
	input CreatePaymentInput,
) error {
	var v validation.Validator

	validateOptionalIdentifier(
		&v,
		"guest_id",
		input.GuestID,
	)
	validateOptionalIdentifier(
		&v,
		"reservation_id",
		input.ReservationID,
	)

	validatePaymentMethod(
		&v,
		input.Method,
	)

	validateCurrency(
		&v,
		input.Currency,
	)

	v.Check(
		input.AmountMinor > 0,
		"amount_minor",
		"must be greater than zero",
	)

	validateProviderPair(
		&v,
		input.Provider,
		input.ProviderPaymentID,
	)

	validateOptionalText(
		&v,
		"idempotency_key",
		input.IdempotencyKey,
		maxPaymentIdempotencyKeyLength,
	)

	validateOptionalText(
		&v,
		"description",
		input.Description,
		maxPaymentDescriptionLength,
	)

	return v.Error()
}

// ValidateNewPayment validates fully materialized payment creation data.
func ValidateNewPayment(
	input NewPayment,
) error {
	var v validation.Validator

	v.Check(
		!input.ID.IsZero(),
		"id",
		"is required",
	)

	v.Check(
		!input.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	validateOptionalIdentifier(
		&v,
		"guest_id",
		input.GuestID,
	)

	validatePaymentStatus(
		&v,
		input.Status,
	)

	validatePaymentMethod(
		&v,
		input.Method,
	)

	validateCurrency(
		&v,
		input.Currency,
	)

	v.Check(
		input.AmountMinor > 0,
		"amount_minor",
		"must be greater than zero",
	)

	v.Check(
		input.RefundedMinor >= 0,
		"refunded_minor",
		"must not be negative",
	)

	v.Check(
		input.RefundedMinor <=
			input.AmountMinor,
		"refunded_minor",
		"must not exceed amount_minor",
	)

	v.Check(
		input.NetMinor ==
			input.AmountMinor-
				input.RefundedMinor,
		"net_minor",
		"must equal amount_minor - refunded_minor",
	)

	validateProviderPair(
		&v,
		input.Provider,
		input.ProviderPaymentID,
	)

	validateOptionalText(
		&v,
		"idempotency_key",
		input.IdempotencyKey,
		maxPaymentIdempotencyKeyLength,
	)

	validateOptionalText(
		&v,
		"description",
		input.Description,
		maxPaymentDescriptionLength,
	)

	if input.Status != StatusPending {
		v.Add(
			"status",
			"new payment must start in PENDING status",
		)
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Materialized Payment
// -------------------------------------------------------------------------

func ValidatePayment(
	payment Payment,
) error {
	var v validation.Validator

	v.Check(
		!payment.ID.IsZero(),
		"id",
		"is required",
	)

	v.Check(
		!payment.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	validateOptionalIdentifier(
		&v,
		"guest_id",
		payment.GuestID,
	)
	validateOptionalIdentifier(
		&v,
		"reservation_id",
		payment.ReservationID,
	)

	validatePaymentStatus(
		&v,
		payment.Status,
	)

	validatePaymentMethod(
		&v,
		payment.Method,
	)

	validateCurrency(
		&v,
		payment.Currency,
	)

	v.Check(
		payment.AmountMinor > 0,
		"amount_minor",
		"must be greater than zero",
	)

	v.Check(
		payment.RefundedMinor >= 0,
		"refunded_minor",
		"must not be negative",
	)

	v.Check(
		payment.RefundedMinor <=
			payment.AmountMinor,
		"refunded_minor",
		"must not exceed amount_minor",
	)

	v.Check(
		payment.NetMinor ==
			payment.AmountMinor-
				payment.RefundedMinor,
		"net_minor",
		"must equal amount_minor - refunded_minor",
	)

	validateProviderPair(
		&v,
		payment.Provider,
		payment.ProviderPaymentID,
	)

	validateOptionalText(
		&v,
		"idempotency_key",
		payment.IdempotencyKey,
		maxPaymentIdempotencyKeyLength,
	)

	validateOptionalText(
		&v,
		"description",
		payment.Description,
		maxPaymentDescriptionLength,
	)

	validatePaymentLifecycle(
		&v,
		payment,
	)

	return v.Error()
}

func validatePaymentLifecycle(
	v *validation.Validator,
	payment Payment,
) {
	switch payment.Status {
	case StatusPending:
		if payment.ProcessingAt != nil {
			v.Add(
				"processing_at",
				"must be empty for a pending payment",
			)
		}

		if payment.SucceededAt != nil {
			v.Add(
				"succeeded_at",
				"must be empty for a pending payment",
			)
		}

		if payment.FailedAt != nil {
			v.Add(
				"failed_at",
				"must be empty for a pending payment",
			)
		}

		if payment.CancelledAt != nil {
			v.Add(
				"cancelled_at",
				"must be empty for a pending payment",
			)
		}

	case StatusProcessing:
		if payment.ProcessingAt == nil {
			v.Add(
				"processing_at",
				"is required for a processing payment",
			)
		}

		if payment.SucceededAt != nil {
			v.Add(
				"succeeded_at",
				"must be empty for a processing payment",
			)
		}

		if payment.FailedAt != nil {
			v.Add(
				"failed_at",
				"must be empty for a processing payment",
			)
		}

		if payment.CancelledAt != nil {
			v.Add(
				"cancelled_at",
				"must be empty for a processing payment",
			)
		}

	case StatusSucceeded:
		if payment.ProcessingAt == nil {
			v.Add(
				"processing_at",
				"is required for a successful payment",
			)
		}

		if payment.SucceededAt == nil {
			v.Add(
				"succeeded_at",
				"is required for a successful payment",
			)
		}

		if payment.FailedAt != nil {
			v.Add(
				"failed_at",
				"must be empty for a successful payment",
			)
		}

		if payment.CancelledAt != nil {
			v.Add(
				"cancelled_at",
				"must be empty for a successful payment",
			)
		}

	case StatusFailed:
		if payment.FailedAt == nil {
			v.Add(
				"failed_at",
				"is required for a failed payment",
			)
		}

		if payment.SucceededAt != nil {
			v.Add(
				"succeeded_at",
				"must be empty for a failed payment",
			)
		}

		if payment.CancelledAt != nil {
			v.Add(
				"cancelled_at",
				"must be empty for a failed payment",
			)
		}

	case StatusCancelled:
		if payment.CancelledAt == nil {
			v.Add(
				"cancelled_at",
				"is required for a cancelled payment",
			)
		}

		if payment.SucceededAt != nil {
			v.Add(
				"succeeded_at",
				"must be empty for a cancelled payment",
			)
		}

		if payment.FailedAt != nil {
			v.Add(
				"failed_at",
				"must be empty for a cancelled payment",
			)
		}
	}

	if payment.Status == StatusFailed {
		if payment.FailureCode == nil &&
			payment.FailureMessage == nil {
			v.Add(
				"failure",
				"failure_code or failure_message is required for a failed payment",
			)
		}
	} else {
		if payment.FailureCode != nil {
			v.Add(
				"failure_code",
				"must be empty unless payment is failed",
			)
		}

		if payment.FailureMessage != nil {
			v.Add(
				"failure_message",
				"must be empty unless payment is failed",
			)
		}
	}

	validateOptionalText(
		v,
		"failure_code",
		payment.FailureCode,
		maxPaymentFailureCodeLength,
	)

	validateOptionalText(
		v,
		"failure_message",
		payment.FailureMessage,
		maxPaymentFailureMessageLength,
	)

	if payment.ProcessingAt != nil &&
		payment.ProcessingAt.Before(
			payment.CreatedAt,
		) {
		v.Add(
			"processing_at",
			"must not be before created_at",
		)
	}

	if payment.ProcessingAt != nil &&
		payment.SucceededAt != nil &&
		payment.SucceededAt.Before(
			*payment.ProcessingAt,
		) {
		v.Add(
			"succeeded_at",
			"must not be before processing_at",
		)
	}
}

// -------------------------------------------------------------------------
// Payment Metadata
// -------------------------------------------------------------------------

func ValidateUpdatePaymentInput(
	input UpdatePaymentInput,
) error {
	var v validation.Validator

	validateOptionalText(
		&v,
		"description",
		input.Description,
		maxPaymentDescriptionLength,
	)

	return v.Error()
}

func ValidateUpdatePayment(
	input UpdatePayment,
) error {
	var v validation.Validator

	validateOptionalText(
		&v,
		"description",
		input.Description,
		maxPaymentDescriptionLength,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Payment Lifecycle Inputs
// -------------------------------------------------------------------------

func ValidateStartPaymentInput(
	input StartPaymentInput,
) error {
	var v validation.Validator

	validateProviderPair(
		&v,
		input.Provider,
		input.ProviderPaymentID,
	)

	return v.Error()
}

func ValidateSucceedPaymentInput(
	input SucceedPaymentInput,
) error {
	var v validation.Validator

	validateProviderPair(
		&v,
		input.Provider,
		input.ProviderPaymentID,
	)

	return v.Error()
}

func ValidateFailPaymentInput(
	input FailPaymentInput,
) error {
	var v validation.Validator

	validateOptionalText(
		&v,
		"failure_code",
		input.FailureCode,
		maxPaymentFailureCodeLength,
	)

	validateOptionalText(
		&v,
		"failure_message",
		input.FailureMessage,
		maxPaymentFailureMessageLength,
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

func ValidateCancelPaymentInput(
	input CancelPaymentInput,
) error {
	var v validation.Validator

	validateOptionalText(
		&v,
		"description",
		input.Description,
		maxPaymentDescriptionLength,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Payment Status / Method / Currency
// -------------------------------------------------------------------------

func ValidatePaymentStatus(
	status Status,
) error {
	var v validation.Validator

	validatePaymentStatus(
		&v,
		status,
	)

	return v.Error()
}

func validatePaymentStatus(
	v *validation.Validator,
	status Status,
) {
	v.Check(
		status.Valid(),
		"status",
		"contains an unsupported value",
	)
}

func ValidatePaymentMethod(
	method Method,
) error {
	var v validation.Validator

	validatePaymentMethod(
		&v,
		method,
	)

	return v.Error()
}

func validatePaymentMethod(
	v *validation.Validator,
	method Method,
) {
	v.Check(
		method.Valid(),
		"method",
		"contains an unsupported value",
	)
}

func ValidateCurrency(
	currency string,
) error {
	var v validation.Validator

	validateCurrency(
		&v,
		currency,
	)

	return v.Error()
}

func validateCurrency(
	v *validation.Validator,
	currency string,
) {
	currency = NormalizeCurrency(currency)

	v.Check(
		paymentCurrencyPattern.MatchString(
			currency,
		),
		"currency",
		"must be a three-letter uppercase currency code",
	)
}

// -------------------------------------------------------------------------
// Provider Reference
// -------------------------------------------------------------------------

func ValidateProviderReference(
	reference ProviderReference,
) error {
	var v validation.Validator

	provider := NormalizeProvider(
		reference.Provider,
	)

	paymentID := strings.TrimSpace(
		reference.PaymentID,
	)

	validateRequiredText(
		&v,
		"provider",
		provider,
		maxPaymentProviderLength,
	)

	validateRequiredText(
		&v,
		"provider_payment_id",
		paymentID,
		maxProviderPaymentIDLength,
	)

	return v.Error()
}

func validateProviderPair(
	v *validation.Validator,
	provider *string,
	providerPaymentID *string,
) {
	if provider == nil &&
		providerPaymentID == nil {
		return
	}

	if provider == nil ||
		providerPaymentID == nil {
		v.Add(
			"provider",
			"provider and provider_payment_id must be supplied together",
		)

		return
	}

	validateOptionalText(
		v,
		"provider",
		provider,
		maxPaymentProviderLength,
	)

	validateOptionalText(
		v,
		"provider_payment_id",
		providerPaymentID,
		maxProviderPaymentIDLength,
	)
}

// -------------------------------------------------------------------------
// Allocation
// -------------------------------------------------------------------------

func ValidateCreateAllocationInput(
	input CreateAllocationInput,
) error {
	var v validation.Validator

	v.Check(
		!input.InvoiceID.IsZero(),
		"invoice_id",
		"is required",
	)

	v.Check(
		input.AmountMinor > 0,
		"amount_minor",
		"must be greater than zero",
	)

	return v.Error()
}

func ValidateNewAllocation(
	input NewAllocation,
) error {
	var v validation.Validator

	v.Check(
		!input.ID.IsZero(),
		"id",
		"is required",
	)

	v.Check(
		!input.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!input.PaymentID.IsZero(),
		"payment_id",
		"is required",
	)

	v.Check(
		!input.InvoiceID.IsZero(),
		"invoice_id",
		"is required",
	)

	v.Check(
		input.AmountMinor > 0,
		"amount_minor",
		"must be greater than zero",
	)

	return v.Error()
}

func ValidateAllocation(
	allocation Allocation,
) error {
	var v validation.Validator

	v.Check(
		!allocation.ID.IsZero(),
		"id",
		"is required",
	)

	v.Check(
		!allocation.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!allocation.PaymentID.IsZero(),
		"payment_id",
		"is required",
	)

	v.Check(
		!allocation.InvoiceID.IsZero(),
		"invoice_id",
		"is required",
	)

	v.Check(
		allocation.AmountMinor > 0,
		"amount_minor",
		"must be greater than zero",
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Refund Creation
// -------------------------------------------------------------------------

func ValidateCreateRefundInput(
	input CreateRefundInput,
) error {
	var v validation.Validator

	v.Check(
		input.AmountMinor > 0,
		"amount_minor",
		"must be greater than zero",
	)

	validateOptionalText(
		&v,
		"reason",
		input.Reason,
		maxRefundReasonLength,
	)

	validateOptionalText(
		&v,
		"idempotency_key",
		input.IdempotencyKey,
		maxRefundIdempotencyKeyLength,
	)

	return v.Error()
}

func ValidateNewRefund(
	input NewRefund,
) error {
	var v validation.Validator

	v.Check(
		!input.ID.IsZero(),
		"id",
		"is required",
	)

	v.Check(
		!input.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!input.PaymentID.IsZero(),
		"payment_id",
		"is required",
	)

	validateRefundStatus(
		&v,
		input.Status,
	)

	v.Check(
		input.AmountMinor > 0,
		"amount_minor",
		"must be greater than zero",
	)

	validateOptionalText(
		&v,
		"reason",
		input.Reason,
		maxRefundReasonLength,
	)

	validateOptionalText(
		&v,
		"idempotency_key",
		input.IdempotencyKey,
		maxRefundIdempotencyKeyLength,
	)

	if input.Status != RefundStatusPending {
		v.Add(
			"status",
			"new refund must start in PENDING status",
		)
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Materialized Refund
// -------------------------------------------------------------------------

func ValidateRefund(
	refund Refund,
) error {
	var v validation.Validator

	v.Check(
		!refund.ID.IsZero(),
		"id",
		"is required",
	)

	v.Check(
		!refund.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!refund.PaymentID.IsZero(),
		"payment_id",
		"is required",
	)

	validateRefundStatus(
		&v,
		refund.Status,
	)

	v.Check(
		refund.AmountMinor > 0,
		"amount_minor",
		"must be greater than zero",
	)

	validateOptionalText(
		&v,
		"reason",
		refund.Reason,
		maxRefundReasonLength,
	)

	validateOptionalText(
		&v,
		"provider_refund_id",
		refund.ProviderRefundID,
		maxProviderRefundIDLength,
	)

	validateOptionalText(
		&v,
		"idempotency_key",
		refund.IdempotencyKey,
		maxRefundIdempotencyKeyLength,
	)

	validateRefundLifecycle(
		&v,
		refund,
	)

	return v.Error()
}

func validateRefundLifecycle(
	v *validation.Validator,
	refund Refund,
) {
	switch refund.Status {
	case RefundStatusPending:
		if refund.ProcessingAt != nil {
			v.Add(
				"processing_at",
				"must be empty for a pending refund",
			)
		}

		if refund.SucceededAt != nil {
			v.Add(
				"succeeded_at",
				"must be empty for a pending refund",
			)
		}

		if refund.FailedAt != nil {
			v.Add(
				"failed_at",
				"must be empty for a pending refund",
			)
		}

		if refund.CancelledAt != nil {
			v.Add(
				"cancelled_at",
				"must be empty for a pending refund",
			)
		}

	case RefundStatusProcessing:
		if refund.ProcessingAt == nil {
			v.Add(
				"processing_at",
				"is required for a processing refund",
			)
		}

		if refund.SucceededAt != nil {
			v.Add(
				"succeeded_at",
				"must be empty for a processing refund",
			)
		}

		if refund.FailedAt != nil {
			v.Add(
				"failed_at",
				"must be empty for a processing refund",
			)
		}

		if refund.CancelledAt != nil {
			v.Add(
				"cancelled_at",
				"must be empty for a processing refund",
			)
		}

	case RefundStatusSucceeded:
		if refund.ProcessingAt == nil {
			v.Add(
				"processing_at",
				"is required for a successful refund",
			)
		}

		if refund.SucceededAt == nil {
			v.Add(
				"succeeded_at",
				"is required for a successful refund",
			)
		}

		if refund.FailedAt != nil {
			v.Add(
				"failed_at",
				"must be empty for a successful refund",
			)
		}

		if refund.CancelledAt != nil {
			v.Add(
				"cancelled_at",
				"must be empty for a successful refund",
			)
		}

	case RefundStatusFailed:
		if refund.FailedAt == nil {
			v.Add(
				"failed_at",
				"is required for a failed refund",
			)
		}

		if refund.SucceededAt != nil {
			v.Add(
				"succeeded_at",
				"must be empty for a failed refund",
			)
		}

		if refund.CancelledAt != nil {
			v.Add(
				"cancelled_at",
				"must be empty for a failed refund",
			)
		}

	case RefundStatusCancelled:
		if refund.CancelledAt == nil {
			v.Add(
				"cancelled_at",
				"is required for a cancelled refund",
			)
		}

		if refund.SucceededAt != nil {
			v.Add(
				"succeeded_at",
				"must be empty for a cancelled refund",
			)
		}

		if refund.FailedAt != nil {
			v.Add(
				"failed_at",
				"must be empty for a cancelled refund",
			)
		}
	}

	if refund.Status == RefundStatusFailed {
		if refund.FailureCode == nil &&
			refund.FailureMessage == nil {
			v.Add(
				"failure",
				"failure_code or failure_message is required for a failed refund",
			)
		}
	} else {
		if refund.FailureCode != nil {
			v.Add(
				"failure_code",
				"must be empty unless refund is failed",
			)
		}

		if refund.FailureMessage != nil {
			v.Add(
				"failure_message",
				"must be empty unless refund is failed",
			)
		}
	}

	validateOptionalText(
		v,
		"failure_code",
		refund.FailureCode,
		maxPaymentFailureCodeLength,
	)

	validateOptionalText(
		v,
		"failure_message",
		refund.FailureMessage,
		maxPaymentFailureMessageLength,
	)

	if refund.ProcessingAt != nil &&
		refund.ProcessingAt.Before(
			refund.CreatedAt,
		) {
		v.Add(
			"processing_at",
			"must not be before created_at",
		)
	}

	if refund.ProcessingAt != nil &&
		refund.SucceededAt != nil &&
		refund.SucceededAt.Before(
			*refund.ProcessingAt,
		) {
		v.Add(
			"succeeded_at",
			"must not be before processing_at",
		)
	}
}

// -------------------------------------------------------------------------
// Refund Lifecycle Inputs
// -------------------------------------------------------------------------

func ValidateStartRefundInput(
	input StartRefundInput,
) error {
	var v validation.Validator

	validateOptionalText(
		&v,
		"provider_refund_id",
		input.ProviderRefundID,
		maxProviderRefundIDLength,
	)

	return v.Error()
}

func ValidateSucceedRefundInput(
	input SucceedRefundInput,
) error {
	var v validation.Validator

	validateOptionalText(
		&v,
		"provider_refund_id",
		input.ProviderRefundID,
		maxProviderRefundIDLength,
	)

	return v.Error()
}

func ValidateFailRefundInput(
	input FailRefundInput,
) error {
	var v validation.Validator

	validateOptionalText(
		&v,
		"failure_code",
		input.FailureCode,
		maxPaymentFailureCodeLength,
	)

	validateOptionalText(
		&v,
		"failure_message",
		input.FailureMessage,
		maxPaymentFailureMessageLength,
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

func ValidateCancelRefundInput(
	input CancelRefundInput,
) error {
	var v validation.Validator

	validateOptionalText(
		&v,
		"reason",
		input.Reason,
		maxRefundReasonLength,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Refund Status
// -------------------------------------------------------------------------

func ValidateRefundStatus(
	status RefundStatus,
) error {
	var v validation.Validator

	validateRefundStatus(
		&v,
		status,
	)

	return v.Error()
}

func validateRefundStatus(
	v *validation.Validator,
	status RefundStatus,
) {
	v.Check(
		status.Valid(),
		"status",
		"contains an unsupported value",
	)
}

// -------------------------------------------------------------------------
// List Filters
// -------------------------------------------------------------------------

func ValidatePaymentListFilter(
	filter PaymentListFilter,
) error {
	var v validation.Validator

	v.Check(
		!filter.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	validateOptionalIdentifier(
		&v,
		"guest_id",
		filter.GuestID,
	)

	if filter.Status != nil {
		validatePaymentStatus(
			&v,
			*filter.Status,
		)
	}

	if filter.Method != nil {
		validatePaymentMethod(
			&v,
			*filter.Method,
		)
	}

	if filter.Currency != nil {
		validateCurrency(
			&v,
			*filter.Currency,
		)
	}

	if filter.Provider != nil {
		validateRequiredText(
			&v,
			"provider",
			NormalizeProvider(
				*filter.Provider,
			),
			maxPaymentProviderLength,
		)
	}

	return v.Error()
}

func ValidateAllocationListFilter(
	filter AllocationListFilter,
) error {
	var v validation.Validator

	v.Check(
		!filter.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	validateOptionalIdentifier(
		&v,
		"payment_id",
		filter.PaymentID,
	)

	validateOptionalIdentifier(
		&v,
		"invoice_id",
		filter.InvoiceID,
	)

	return v.Error()
}

func ValidateRefundListFilter(
	filter RefundListFilter,
) error {
	var v validation.Validator

	v.Check(
		!filter.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	validateOptionalIdentifier(
		&v,
		"payment_id",
		filter.PaymentID,
	)

	if filter.Status != nil {
		validateRefundStatus(
			&v,
			*filter.Status,
		)
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Lookup Validation
// -------------------------------------------------------------------------

func ValidatePaymentLookup(
	propertyID identifiers.ID,
	paymentID identifiers.ID,
) error {
	var v validation.Validator

	v.Check(
		!propertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!paymentID.IsZero(),
		"payment_id",
		"is required",
	)

	return v.Error()
}

func ValidateAllocationLookup(
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	allocationID identifiers.ID,
) error {
	var v validation.Validator

	v.Check(
		!propertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!paymentID.IsZero(),
		"payment_id",
		"is required",
	)

	v.Check(
		!allocationID.IsZero(),
		"allocation_id",
		"is required",
	)

	return v.Error()
}

func ValidateRefundLookup(
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	refundID identifiers.ID,
) error {
	var v validation.Validator

	v.Check(
		!propertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!paymentID.IsZero(),
		"payment_id",
		"is required",
	)

	v.Check(
		!refundID.IsZero(),
		"refund_id",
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
