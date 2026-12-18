package payments

import (
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/platform/identifiers"
)

// -------------------------------------------------------------------------
// Money
// -------------------------------------------------------------------------

// Money represents an exact monetary amount using minor currency units.
//
// Examples:
//
//	ZAR 123.45 -> Minor = 12345
//	USD  10.00 -> Minor = 1000
//
// Payment arithmetic must not use binary floating-point values.
type Money struct {
	Currency string `json:"currency"`
	Minor    int64  `json:"minor"`
}

// NewMoney creates a normalized Money value.
func NewMoney(
	currency string,
	minor int64,
) Money {
	return Money{
		Currency: NormalizeCurrency(currency),
		Minor:    minor,
	}
}

// IsZero reports whether the amount is zero.
func (m Money) IsZero() bool {
	return m.Minor == 0
}

// IsPositive reports whether the amount is greater than zero.
func (m Money) IsPositive() bool {
	return m.Minor > 0
}

// IsNegative reports whether the amount is negative.
func (m Money) IsNegative() bool {
	return m.Minor < 0
}

// SameCurrency reports whether both values use the same normalized currency.
func (m Money) SameCurrency(
	other Money,
) bool {
	return NormalizeCurrency(m.Currency) ==
		NormalizeCurrency(other.Currency)
}

// -------------------------------------------------------------------------
// Payment Status
// -------------------------------------------------------------------------

// Status represents the collection lifecycle of a payment.
type Status string

const (
	StatusPending    Status = "PENDING"
	StatusProcessing Status = "PROCESSING"
	StatusSucceeded  Status = "SUCCEEDED"
	StatusFailed     Status = "FAILED"
	StatusCancelled  Status = "CANCELLED"
)

// Valid reports whether the payment status is supported.
func (s Status) Valid() bool {
	switch s {
	case StatusPending,
		StatusProcessing,
		StatusSucceeded,
		StatusFailed,
		StatusCancelled:
		return true

	default:
		return false
	}
}

// String returns the canonical persistence representation.
func (s Status) String() string {
	return string(s)
}

// ParseStatus normalizes an externally supplied payment status.
func ParseStatus(
	value string,
) Status {
	return Status(
		strings.ToUpper(
			strings.TrimSpace(value),
		),
	)
}

// CanStart reports whether processing can begin.
func (s Status) CanStart() bool {
	return s == StatusPending
}

// CanSucceed reports whether collection may be marked successful.
func (s Status) CanSucceed() bool {
	return s == StatusProcessing
}

// CanFail reports whether payment processing may fail.
func (s Status) CanFail() bool {
	return s == StatusPending ||
		s == StatusProcessing
}

// CanCancel reports whether the payment can still be cancelled.
func (s Status) CanCancel() bool {
	return s == StatusPending ||
		s == StatusProcessing
}

// IsTerminal reports whether the collection lifecycle has ended.
func (s Status) IsTerminal() bool {
	return s == StatusSucceeded ||
		s == StatusFailed ||
		s == StatusCancelled
}

// -------------------------------------------------------------------------
// Payment Method
// -------------------------------------------------------------------------

// Method identifies the broad mechanism used to collect money.
//
// Provider-specific method details remain in provider adapters and should not
// leak sensitive credentials or raw card data into this model.
type Method string

const (
	MethodCard         Method = "CARD"
	MethodCash         Method = "CASH"
	MethodBankTransfer Method = "BANK_TRANSFER"
	MethodMobileMoney  Method = "MOBILE_MONEY"
	MethodOther        Method = "OTHER"
)

// Valid reports whether the payment method is supported.
func (m Method) Valid() bool {
	switch m {
	case MethodCard,
		MethodCash,
		MethodBankTransfer,
		MethodMobileMoney,
		MethodOther:
		return true

	default:
		return false
	}
}

// String returns the canonical persistence representation.
func (m Method) String() string {
	return string(m)
}

// ParseMethod normalizes an externally supplied payment method.
func ParseMethod(
	value string,
) Method {
	return Method(
		strings.ToUpper(
			strings.TrimSpace(value),
		),
	)
}

// -------------------------------------------------------------------------
// Provider Reference
// -------------------------------------------------------------------------

// ProviderReference identifies the payment inside an external payment
// provider.
//
// It deliberately contains no credentials, card numbers, CVVs, or tokens.
type ProviderReference struct {
	Provider string `json:"provider"`

	PaymentID string `json:"payment_id"`
}

// Empty reports whether neither provider field is populated.
func (p ProviderReference) Empty() bool {
	return strings.TrimSpace(p.Provider) == "" &&
		strings.TrimSpace(p.PaymentID) == ""
}

// Complete reports whether both provider fields are populated.
func (p ProviderReference) Complete() bool {
	return strings.TrimSpace(p.Provider) != "" &&
		strings.TrimSpace(p.PaymentID) != ""
}

// -------------------------------------------------------------------------
// Payment
// -------------------------------------------------------------------------

// Payment represents one money-collection lifecycle.
//
// A successful payment remains SUCCEEDED even when later refunded. Refunds are
// separate records that reduce RefundedMinor and NetMinor.
type Payment struct {
	ID identifiers.ID `json:"id"`

	PropertyID identifiers.ID `json:"property_id"`

	GuestID       *identifiers.ID `json:"guest_id,omitempty"`
	ReservationID *identifiers.ID `json:"reservation_id,omitempty"`

	Status Status `json:"status"`

	Method Method `json:"method"`

	Currency string `json:"currency"`

	AmountMinor int64 `json:"amount_minor"`

	RefundedMinor int64 `json:"refunded_minor"`
	NetMinor      int64 `json:"net_minor"`

	Provider *string `json:"provider,omitempty"`

	ProviderPaymentID *string `json:"provider_payment_id,omitempty"`

	IdempotencyKey *string `json:"idempotency_key,omitempty"`

	Description *string `json:"description,omitempty"`

	// CheckoutURL is a credential-like hosted-payment URL. It is returned only
	// by the explicit provider-processing response.
	CheckoutURL *string `json:"-"`

	FailureCode    *string `json:"failure_code,omitempty"`
	FailureMessage *string `json:"failure_message,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	ProcessingAt *time.Time `json:"processing_at,omitempty"`
	SucceededAt  *time.Time `json:"succeeded_at,omitempty"`
	FailedAt     *time.Time `json:"failed_at,omitempty"`
	CancelledAt  *time.Time `json:"cancelled_at,omitempty"`

	DeletedAt *time.Time `json:"-"`
}

// IsDeleted reports whether the payment is soft deleted.
func (p Payment) IsDeleted() bool {
	return p.DeletedAt != nil
}

// IsPending reports whether processing has not begun.
func (p Payment) IsPending() bool {
	return !p.IsDeleted() &&
		p.Status == StatusPending
}

// IsProcessing reports whether collection is currently being processed.
func (p Payment) IsProcessing() bool {
	return !p.IsDeleted() &&
		p.Status == StatusProcessing
}

// IsSucceeded reports whether collection succeeded.
func (p Payment) IsSucceeded() bool {
	return !p.IsDeleted() &&
		p.Status == StatusSucceeded &&
		p.SucceededAt != nil
}

// IsFailed reports whether collection failed.
func (p Payment) IsFailed() bool {
	return p.Status == StatusFailed &&
		p.FailedAt != nil
}

// IsCancelled reports whether collection was cancelled.
func (p Payment) IsCancelled() bool {
	return p.Status == StatusCancelled &&
		p.CancelledAt != nil
}

// IsFullyRefunded reports whether all collected money has subsequently been
// refunded.
func (p Payment) IsFullyRefunded() bool {
	return p.IsSucceeded() &&
		p.AmountMinor > 0 &&
		p.RefundedMinor == p.AmountMinor &&
		p.NetMinor == 0
}

// IsPartiallyRefunded reports whether some but not all collected money has
// been refunded.
func (p Payment) IsPartiallyRefunded() bool {
	return p.IsSucceeded() &&
		p.RefundedMinor > 0 &&
		p.RefundedMinor < p.AmountMinor
}

// Amount returns the original payment amount.
func (p Payment) Amount() Money {
	return NewMoney(
		p.Currency,
		p.AmountMinor,
	)
}

// Refunded returns the aggregate successful refund amount.
func (p Payment) Refunded() Money {
	return NewMoney(
		p.Currency,
		p.RefundedMinor,
	)
}

// Net returns the collected amount remaining after successful refunds.
func (p Payment) Net() Money {
	return NewMoney(
		p.Currency,
		p.NetMinor,
	)
}

// ProviderReference returns the external provider identity when complete.
func (p Payment) ProviderReference() *ProviderReference {
	if p.Provider == nil ||
		p.ProviderPaymentID == nil {
		return nil
	}

	reference := ProviderReference{
		Provider: NormalizeProvider(
			*p.Provider,
		),

		PaymentID: strings.TrimSpace(
			*p.ProviderPaymentID,
		),
	}

	if !reference.Complete() {
		return nil
	}

	return &reference
}

// -------------------------------------------------------------------------
// Payment Creation / Metadata
// -------------------------------------------------------------------------

// NewPayment contains fully materialized payment creation values.
type NewPayment struct {
	ID identifiers.ID

	PropertyID identifiers.ID

	GuestID *identifiers.ID

	Status Status

	Method Method

	Currency string

	AmountMinor int64

	RefundedMinor int64
	NetMinor      int64

	Provider *string

	ProviderPaymentID *string

	IdempotencyKey *string

	Description *string
}

// CreatePaymentInput contains caller-supplied payment creation data.
type CreatePaymentInput struct {
	GuestID       *identifiers.ID
	ReservationID *identifiers.ID

	Method Method

	Currency string

	AmountMinor int64

	Provider *string

	ProviderPaymentID *string

	IdempotencyKey *string

	Description *string
}

// UpdatePayment contains mutable administrative payment metadata.
//
// Payment amount, currency, status, provider identity, and lifecycle times are
// not mutable through this type.
type UpdatePayment struct {
	Description *string
}

// UpdatePaymentInput contains caller-supplied mutable metadata.
type UpdatePaymentInput struct {
	Description *string
}

// -------------------------------------------------------------------------
// Payment Lifecycle Inputs
// -------------------------------------------------------------------------

// StartPaymentInput contains provider identity established when processing
// begins.
type StartPaymentInput struct {
	Provider *string

	ProviderPaymentID *string
}

// SucceedPaymentInput contains an optional provider identity returned by the
// successful provider operation.
type SucceedPaymentInput struct {
	Provider *string

	ProviderPaymentID *string
}

// FailPaymentInput records safe provider failure information.
//
// Do not put secrets or payment credentials in these fields.
type FailPaymentInput struct {
	FailureCode *string

	FailureMessage *string
}

// CancelPaymentInput contains an optional cancellation description.
type CancelPaymentInput struct {
	Description *string
}

// -------------------------------------------------------------------------
// Payment Allocation
// -------------------------------------------------------------------------

// Allocation records how much of a successful payment was applied to an
// invoice.
type Allocation struct {
	ID identifiers.ID `json:"id"`

	PropertyID identifiers.ID `json:"property_id"`

	PaymentID identifiers.ID `json:"payment_id"`
	InvoiceID identifiers.ID `json:"invoice_id"`

	AmountMinor int64 `json:"amount_minor"`

	CreatedAt time.Time `json:"created_at"`

	DeletedAt *time.Time `json:"-"`
}

// IsDeleted reports whether the allocation is soft deleted.
func (a Allocation) IsDeleted() bool {
	return a.DeletedAt != nil
}

// Amount returns the allocation using the supplied payment/invoice currency.
func (a Allocation) Amount(
	currency string,
) Money {
	return NewMoney(
		currency,
		a.AmountMinor,
	)
}

// NewAllocation contains fully materialized persistence values.
type NewAllocation struct {
	ID identifiers.ID

	PropertyID identifiers.ID

	PaymentID identifiers.ID
	InvoiceID identifiers.ID

	AmountMinor int64
}

// CreateAllocationInput contains caller-supplied invoice allocation data.
//
// PaymentID is provided by the parent route/service operation.
type CreateAllocationInput struct {
	InvoiceID identifiers.ID

	AmountMinor int64
}

// BillingAllocation is the narrow projection sent to the billing domain after
// an allocation has been committed successfully.
type BillingAllocation struct {
	InvoiceID identifiers.ID

	AmountMinor int64
}

// -------------------------------------------------------------------------
// Refund Status
// -------------------------------------------------------------------------

// RefundStatus represents the lifecycle of a refund request.
type RefundStatus string

const (
	RefundStatusPending    RefundStatus = "PENDING"
	RefundStatusProcessing RefundStatus = "PROCESSING"
	RefundStatusSucceeded  RefundStatus = "SUCCEEDED"
	RefundStatusFailed     RefundStatus = "FAILED"
	RefundStatusCancelled  RefundStatus = "CANCELLED"
)

// Valid reports whether the refund status is supported.
func (s RefundStatus) Valid() bool {
	switch s {
	case RefundStatusPending,
		RefundStatusProcessing,
		RefundStatusSucceeded,
		RefundStatusFailed,
		RefundStatusCancelled:
		return true

	default:
		return false
	}
}

// String returns the canonical persistence representation.
func (s RefundStatus) String() string {
	return string(s)
}

// ParseRefundStatus normalizes an externally supplied refund status.
func ParseRefundStatus(
	value string,
) RefundStatus {
	return RefundStatus(
		strings.ToUpper(
			strings.TrimSpace(value),
		),
	)
}

// CanStart reports whether refund processing can begin.
func (s RefundStatus) CanStart() bool {
	return s == RefundStatusPending
}

// CanSucceed reports whether a refund may become successful.
func (s RefundStatus) CanSucceed() bool {
	return s == RefundStatusProcessing
}

// CanFail reports whether refund processing may fail.
func (s RefundStatus) CanFail() bool {
	return s == RefundStatusPending ||
		s == RefundStatusProcessing
}

// CanCancel reports whether the refund remains cancellable.
func (s RefundStatus) CanCancel() bool {
	return s == RefundStatusPending ||
		s == RefundStatusProcessing
}

// IsTerminal reports whether the refund lifecycle has ended.
func (s RefundStatus) IsTerminal() bool {
	return s == RefundStatusSucceeded ||
		s == RefundStatusFailed ||
		s == RefundStatusCancelled
}

// -------------------------------------------------------------------------
// Refund
// -------------------------------------------------------------------------

// Refund represents a refund against one successful payment.
//
// Successful refunds reduce Payment.NetMinor but do not rewrite the original
// payment's SUCCEEDED status.
type Refund struct {
	ID identifiers.ID `json:"id"`

	PropertyID identifiers.ID `json:"property_id"`
	PaymentID  identifiers.ID `json:"payment_id"`

	Status RefundStatus `json:"status"`

	AmountMinor int64 `json:"amount_minor"`

	Reason *string `json:"reason,omitempty"`

	ProviderRefundID *string `json:"provider_refund_id,omitempty"`

	IdempotencyKey *string `json:"idempotency_key,omitempty"`

	FailureCode    *string `json:"failure_code,omitempty"`
	FailureMessage *string `json:"failure_message,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	ProcessingAt *time.Time `json:"processing_at,omitempty"`
	SucceededAt  *time.Time `json:"succeeded_at,omitempty"`
	FailedAt     *time.Time `json:"failed_at,omitempty"`
	CancelledAt  *time.Time `json:"cancelled_at,omitempty"`

	DeletedAt *time.Time `json:"-"`
}

// IsDeleted reports whether the refund is soft deleted.
func (r Refund) IsDeleted() bool {
	return r.DeletedAt != nil
}

// IsPending reports whether refund processing has not begun.
func (r Refund) IsPending() bool {
	return !r.IsDeleted() &&
		r.Status == RefundStatusPending
}

// IsProcessing reports whether the refund is in progress.
func (r Refund) IsProcessing() bool {
	return !r.IsDeleted() &&
		r.Status == RefundStatusProcessing
}

// IsSucceeded reports whether the refund completed successfully.
func (r Refund) IsSucceeded() bool {
	return !r.IsDeleted() &&
		r.Status == RefundStatusSucceeded &&
		r.SucceededAt != nil
}

// IsFailed reports whether refund processing failed.
func (r Refund) IsFailed() bool {
	return r.Status == RefundStatusFailed &&
		r.FailedAt != nil
}

// IsCancelled reports whether the refund was cancelled.
func (r Refund) IsCancelled() bool {
	return r.Status == RefundStatusCancelled &&
		r.CancelledAt != nil
}

// Amount returns the refund amount in the parent payment currency.
func (r Refund) Amount(
	currency string,
) Money {
	return NewMoney(
		currency,
		r.AmountMinor,
	)
}

// -------------------------------------------------------------------------
// Refund Creation / Lifecycle Inputs
// -------------------------------------------------------------------------

// NewRefund contains fully materialized refund creation values.
type NewRefund struct {
	ID identifiers.ID

	PropertyID identifiers.ID
	PaymentID  identifiers.ID

	Status RefundStatus

	AmountMinor int64

	Reason *string

	IdempotencyKey *string
}

// CreateRefundInput contains caller-supplied refund creation data.
type CreateRefundInput struct {
	AmountMinor int64

	Reason *string

	IdempotencyKey *string
}

// StartRefundInput contains optional provider refund identity established when
// refund processing starts.
type StartRefundInput struct {
	ProviderRefundID *string
}

// SucceedRefundInput contains the provider refund identity returned by a
// successful provider operation.
type SucceedRefundInput struct {
	ProviderRefundID *string
}

// FailRefundInput records safe refund failure metadata.
type FailRefundInput struct {
	FailureCode *string

	FailureMessage *string
}

// CancelRefundInput contains optional cancellation context.
type CancelRefundInput struct {
	Reason *string
}

// -------------------------------------------------------------------------
// Filters
// -------------------------------------------------------------------------

// PaymentListFilter controls payment directory queries.
type PaymentListFilter struct {
	PropertyID identifiers.ID

	GuestID *identifiers.ID

	Status *Status
	Method *Method

	Currency *string

	Provider *string

	IncludeDeleted bool
}

// AllocationListFilter controls allocation queries.
type AllocationListFilter struct {
	PropertyID identifiers.ID

	PaymentID *identifiers.ID
	InvoiceID *identifiers.ID

	IncludeDeleted bool
}

// RefundListFilter controls refund directory queries.
type RefundListFilter struct {
	PropertyID identifiers.ID

	PaymentID *identifiers.ID

	Status *RefundStatus

	IncludeDeleted bool
}

// -------------------------------------------------------------------------
// Aggregate Read View
// -------------------------------------------------------------------------

// PaymentView provides a payment together with its allocations and refunds.
//
// This is a read representation only. Payment lifecycle, allocations, and
// refunds retain their separate persistence boundaries.
type PaymentView struct {
	Payment Payment `json:"payment"`

	Allocations []Allocation `json:"allocations"`

	Refunds []Refund `json:"refunds"`
}

// -------------------------------------------------------------------------
// Normalization
// -------------------------------------------------------------------------

// NormalizeCurrency returns the canonical currency representation.
func NormalizeCurrency(
	value string,
) string {
	return strings.ToUpper(
		strings.TrimSpace(value),
	)
}

// NormalizeProvider returns a stable provider identifier.
//
// This remains intentionally generic so adapters can use values such as:
//
//	STRIPE
//	PAYSTACK
//	ADYEN
//	MANUAL
func NormalizeProvider(
	value string,
) string {
	return strings.ToUpper(
		strings.TrimSpace(value),
	)
}

// NormalizeOptionalString trims optional strings and turns blank values into
// nil.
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

// NormalizeCreatePaymentInput returns canonical payment creation data.
func NormalizeCreatePaymentInput(
	input CreatePaymentInput,
) CreatePaymentInput {
	input.GuestID =
		cloneIdentifierPointer(
			input.GuestID,
		)
	input.ReservationID =
		cloneIdentifierPointer(
			input.ReservationID,
		)

	input.Currency =
		NormalizeCurrency(
			input.Currency,
		)

	input.Provider =
		normalizeOptionalProvider(
			input.Provider,
		)

	input.ProviderPaymentID =
		NormalizeOptionalString(
			input.ProviderPaymentID,
		)

	input.IdempotencyKey =
		NormalizeOptionalString(
			input.IdempotencyKey,
		)

	input.Description =
		NormalizeOptionalString(
			input.Description,
		)

	return input
}

// NormalizeUpdatePaymentInput returns canonical mutable payment metadata.
func NormalizeUpdatePaymentInput(
	input UpdatePaymentInput,
) UpdatePaymentInput {
	input.Description =
		NormalizeOptionalString(
			input.Description,
		)

	return input
}

// NormalizeStartPaymentInput returns canonical provider metadata.
func NormalizeStartPaymentInput(
	input StartPaymentInput,
) StartPaymentInput {
	input.Provider =
		normalizeOptionalProvider(
			input.Provider,
		)

	input.ProviderPaymentID =
		NormalizeOptionalString(
			input.ProviderPaymentID,
		)

	return input
}

// NormalizeSucceedPaymentInput returns canonical provider metadata.
func NormalizeSucceedPaymentInput(
	input SucceedPaymentInput,
) SucceedPaymentInput {
	input.Provider =
		normalizeOptionalProvider(
			input.Provider,
		)

	input.ProviderPaymentID =
		NormalizeOptionalString(
			input.ProviderPaymentID,
		)

	return input
}

// NormalizeFailPaymentInput returns canonical failure metadata.
func NormalizeFailPaymentInput(
	input FailPaymentInput,
) FailPaymentInput {
	input.FailureCode =
		NormalizeOptionalString(
			input.FailureCode,
		)

	input.FailureMessage =
		NormalizeOptionalString(
			input.FailureMessage,
		)

	return input
}

// NormalizeCancelPaymentInput returns canonical cancellation metadata.
func NormalizeCancelPaymentInput(
	input CancelPaymentInput,
) CancelPaymentInput {
	input.Description =
		NormalizeOptionalString(
			input.Description,
		)

	return input
}

// NormalizeCreateRefundInput returns canonical refund creation data.
func NormalizeCreateRefundInput(
	input CreateRefundInput,
) CreateRefundInput {
	input.Reason =
		NormalizeOptionalString(
			input.Reason,
		)

	input.IdempotencyKey =
		NormalizeOptionalString(
			input.IdempotencyKey,
		)

	return input
}

// NormalizeStartRefundInput returns canonical refund provider metadata.
func NormalizeStartRefundInput(
	input StartRefundInput,
) StartRefundInput {
	input.ProviderRefundID =
		NormalizeOptionalString(
			input.ProviderRefundID,
		)

	return input
}

// NormalizeSucceedRefundInput returns canonical provider refund metadata.
func NormalizeSucceedRefundInput(
	input SucceedRefundInput,
) SucceedRefundInput {
	input.ProviderRefundID =
		NormalizeOptionalString(
			input.ProviderRefundID,
		)

	return input
}

// NormalizeFailRefundInput returns canonical refund failure metadata.
func NormalizeFailRefundInput(
	input FailRefundInput,
) FailRefundInput {
	input.FailureCode =
		NormalizeOptionalString(
			input.FailureCode,
		)

	input.FailureMessage =
		NormalizeOptionalString(
			input.FailureMessage,
		)

	return input
}

// NormalizeCancelRefundInput returns canonical cancellation metadata.
func NormalizeCancelRefundInput(
	input CancelRefundInput,
) CancelRefundInput {
	input.Reason =
		NormalizeOptionalString(
			input.Reason,
		)

	return input
}

// NormalizePaymentListFilter returns canonical payment filters.
func NormalizePaymentListFilter(
	filter PaymentListFilter,
) PaymentListFilter {
	filter.GuestID =
		cloneIdentifierPointer(
			filter.GuestID,
		)

	filter.Status =
		cloneStatusPointer(
			filter.Status,
		)

	filter.Method =
		cloneMethodPointer(
			filter.Method,
		)

	if filter.Currency != nil {
		currency := NormalizeCurrency(
			*filter.Currency,
		)

		if currency == "" {
			filter.Currency = nil
		} else {
			filter.Currency = &currency
		}
	}

	if filter.Provider != nil {
		provider := NormalizeProvider(
			*filter.Provider,
		)

		if provider == "" {
			filter.Provider = nil
		} else {
			filter.Provider = &provider
		}
	}

	return filter
}

// NormalizeAllocationListFilter returns canonical allocation filters.
func NormalizeAllocationListFilter(
	filter AllocationListFilter,
) AllocationListFilter {
	filter.PaymentID =
		cloneIdentifierPointer(
			filter.PaymentID,
		)

	filter.InvoiceID =
		cloneIdentifierPointer(
			filter.InvoiceID,
		)

	return filter
}

// NormalizeRefundListFilter returns canonical refund filters.
func NormalizeRefundListFilter(
	filter RefundListFilter,
) RefundListFilter {
	filter.PaymentID =
		cloneIdentifierPointer(
			filter.PaymentID,
		)

	filter.Status =
		cloneRefundStatusPointer(
			filter.Status,
		)

	return filter
}

func normalizeOptionalProvider(
	value *string,
) *string {
	if value == nil {
		return nil
	}

	normalized := NormalizeProvider(
		*value,
	)

	if normalized == "" {
		return nil
	}

	return &normalized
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

func cloneTimePointer(
	value *time.Time,
) *time.Time {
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

func cloneStatusPointer(
	value *Status,
) *Status {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}

func cloneMethodPointer(
	value *Method,
) *Method {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}

func cloneRefundStatusPointer(
	value *RefundStatus,
) *RefundStatus {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}
