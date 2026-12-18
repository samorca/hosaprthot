package billing

import (
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/platform/identifiers"
)

// -------------------------------------------------------------------------
// Money
// -------------------------------------------------------------------------

// Money represents an exact monetary amount in the currency's minor units.
//
// Examples:
//
//	ZAR 123.45 -> Minor = 12345
//	USD  10.00 -> Minor = 1000
//
// Money intentionally does not use float64.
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
		Currency: NormalizeCurrency(
			currency,
		),
		Minor: minor,
	}
}

// IsZero reports whether the monetary amount is zero.
func (m Money) IsZero() bool {
	return m.Minor == 0
}

// IsNegative reports whether the monetary amount is negative.
func (m Money) IsNegative() bool {
	return m.Minor < 0
}

// SameCurrency reports whether two amounts use the same normalized currency.
func (m Money) SameCurrency(
	other Money,
) bool {
	return NormalizeCurrency(
		m.Currency,
	) == NormalizeCurrency(
		other.Currency,
	)
}

// -------------------------------------------------------------------------
// Invoice Status
// -------------------------------------------------------------------------

// InvoiceStatus represents the invoice billing lifecycle.
type InvoiceStatus string

const (
	InvoiceStatusDraft         InvoiceStatus = "DRAFT"
	InvoiceStatusIssued        InvoiceStatus = "ISSUED"
	InvoiceStatusPartiallyPaid InvoiceStatus = "PARTIALLY_PAID"
	InvoiceStatusPaid          InvoiceStatus = "PAID"
	InvoiceStatusVoid          InvoiceStatus = "VOID"
)

// Valid reports whether the invoice status is supported.
func (s InvoiceStatus) Valid() bool {
	switch s {
	case InvoiceStatusDraft,
		InvoiceStatusIssued,
		InvoiceStatusPartiallyPaid,
		InvoiceStatusPaid,
		InvoiceStatusVoid:
		return true

	default:
		return false
	}
}

// String returns the canonical persistence representation.
func (s InvoiceStatus) String() string {
	return string(s)
}

// ParseInvoiceStatus normalizes an externally supplied status.
func ParseInvoiceStatus(
	value string,
) InvoiceStatus {
	return InvoiceStatus(
		strings.ToUpper(
			strings.TrimSpace(value),
		),
	)
}

// IsIssued reports whether the invoice has entered the issued lifecycle.
func (s InvoiceStatus) IsIssued() bool {
	switch s {
	case InvoiceStatusIssued,
		InvoiceStatusPartiallyPaid,
		InvoiceStatusPaid:
		return true

	default:
		return false
	}
}

// IsTerminal reports whether normal invoice mutation has ended.
func (s InvoiceStatus) IsTerminal() bool {
	return s == InvoiceStatusPaid ||
		s == InvoiceStatusVoid
}

// CanIssue reports whether the invoice may be issued.
func (s InvoiceStatus) CanIssue() bool {
	return s == InvoiceStatusDraft
}

// CanVoid reports whether the invoice may be voided by the billing workflow.
func (s InvoiceStatus) CanVoid() bool {
	switch s {
	case InvoiceStatusDraft,
		InvoiceStatusIssued:
		return true

	default:
		return false
	}
}

// -------------------------------------------------------------------------
// Invoice
// -------------------------------------------------------------------------

// Invoice represents what is owed for a reservation/stay.
//
// Payment-provider transactions remain outside this model.
type Invoice struct {
	ID identifiers.ID `json:"id"`

	PropertyID identifiers.ID `json:"property_id"`

	ReservationID *identifiers.ID `json:"reservation_id,omitempty"`
	StayID        *identifiers.ID `json:"stay_id,omitempty"`
	GuestID       *identifiers.ID `json:"guest_id,omitempty"`

	Number string `json:"invoice_number"`

	Status InvoiceStatus `json:"status"`

	Currency string `json:"currency"`

	SubtotalMinor int64 `json:"subtotal_minor"`
	DiscountMinor int64 `json:"discount_minor"`
	TaxMinor      int64 `json:"tax_minor"`
	TotalMinor    int64 `json:"total_minor"`

	PaidMinor    int64 `json:"paid_minor"`
	BalanceMinor int64 `json:"balance_minor"`

	Notes *string `json:"notes,omitempty"`

	IssuedAt *time.Time `json:"issued_at,omitempty"`
	DueAt    *time.Time `json:"due_at,omitempty"`

	VoidedAt *time.Time `json:"voided_at,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	DeletedAt *time.Time `json:"-"`
}

// IsDeleted reports whether the invoice is soft deleted.
func (i Invoice) IsDeleted() bool {
	return i.DeletedAt != nil
}

// IsDraft reports whether the invoice can still be edited freely.
func (i Invoice) IsDraft() bool {
	return !i.IsDeleted() &&
		i.Status == InvoiceStatusDraft
}

// IsOutstanding reports whether the invoice has a balance still due.
func (i Invoice) IsOutstanding() bool {
	return !i.IsDeleted() &&
		i.Status != InvoiceStatusVoid &&
		i.BalanceMinor > 0
}

// IsPaid reports whether the invoice is fully paid.
func (i Invoice) IsPaid() bool {
	return !i.IsDeleted() &&
		i.Status == InvoiceStatusPaid &&
		i.BalanceMinor == 0 &&
		i.PaidMinor == i.TotalMinor
}

// IsVoid reports whether the invoice was voided.
func (i Invoice) IsVoid() bool {
	return i.Status == InvoiceStatusVoid &&
		i.VoidedAt != nil
}

// Subtotal returns invoice subtotal as Money.
func (i Invoice) Subtotal() Money {
	return NewMoney(
		i.Currency,
		i.SubtotalMinor,
	)
}

// Discount returns invoice-level discount as Money.
func (i Invoice) Discount() Money {
	return NewMoney(
		i.Currency,
		i.DiscountMinor,
	)
}

// Tax returns total invoice tax as Money.
func (i Invoice) Tax() Money {
	return NewMoney(
		i.Currency,
		i.TaxMinor,
	)
}

// Total returns invoice total as Money.
func (i Invoice) Total() Money {
	return NewMoney(
		i.Currency,
		i.TotalMinor,
	)
}

// Paid returns the amount allocated as paid.
func (i Invoice) Paid() Money {
	return NewMoney(
		i.Currency,
		i.PaidMinor,
	)
}

// Balance returns the outstanding invoice balance.
func (i Invoice) Balance() Money {
	return NewMoney(
		i.Currency,
		i.BalanceMinor,
	)
}

// -------------------------------------------------------------------------
// Invoice Totals
// -------------------------------------------------------------------------

// Totals represents exact invoice arithmetic in minor currency units.
type Totals struct {
	SubtotalMinor int64 `json:"subtotal_minor"`
	DiscountMinor int64 `json:"discount_minor"`
	TaxMinor      int64 `json:"tax_minor"`
	TotalMinor    int64 `json:"total_minor"`

	PaidMinor    int64 `json:"paid_minor"`
	BalanceMinor int64 `json:"balance_minor"`
}

// NewTotals computes derived invoice totals.
func NewTotals(
	subtotalMinor int64,
	discountMinor int64,
	taxMinor int64,
	paidMinor int64,
) Totals {
	totalMinor :=
		subtotalMinor -
			discountMinor +
			taxMinor

	return Totals{
		SubtotalMinor: subtotalMinor,

		DiscountMinor: discountMinor,

		TaxMinor: taxMinor,

		TotalMinor: totalMinor,

		PaidMinor: paidMinor,

		BalanceMinor: totalMinor - paidMinor,
	}
}

// -------------------------------------------------------------------------
// Invoice Creation / Update
// -------------------------------------------------------------------------

// NewInvoice contains fully materialized values required to create an invoice.
type NewInvoice struct {
	ID identifiers.ID

	PropertyID identifiers.ID

	ReservationID *identifiers.ID
	StayID        *identifiers.ID
	GuestID       *identifiers.ID

	Number string

	Status InvoiceStatus

	Currency string

	Notes *string

	DueAt *time.Time
}

// CreateInvoiceInput contains caller-supplied invoice creation data.
type CreateInvoiceInput struct {
	ReservationID *identifiers.ID
	StayID        *identifiers.ID
	GuestID       *identifiers.ID

	Number string

	Currency string

	Notes *string

	DueAt *time.Time
}

// UpdateInvoice contains mutable invoice metadata.
//
// Monetary totals and lifecycle fields use dedicated operations.
type UpdateInvoice struct {
	GuestID *identifiers.ID

	Notes *string

	DueAt *time.Time
}

// UpdateInvoiceInput contains caller-supplied mutable metadata.
type UpdateInvoiceInput struct {
	GuestID *identifiers.ID

	Notes *string

	DueAt *time.Time
}

// IssueInvoiceInput contains invoice issuance metadata.
type IssueInvoiceInput struct {
	DueAt *time.Time

	Notes *string
}

// VoidInvoiceInput contains the reason or administrative note for voiding.
type VoidInvoiceInput struct {
	Reason *string
}

// -------------------------------------------------------------------------
// Line Item
// -------------------------------------------------------------------------

// LineType describes invoice-line behavior.
type LineType string

const (
	LineTypeCharge     LineType = "CHARGE"
	LineTypeAdjustment LineType = "ADJUSTMENT"
)

// Valid reports whether the line type is supported.
func (t LineType) Valid() bool {
	switch t {
	case LineTypeCharge,
		LineTypeAdjustment:
		return true

	default:
		return false
	}
}

// String returns the canonical persistence representation.
func (t LineType) String() string {
	return string(t)
}

// ParseLineType normalizes an externally supplied line type.
func ParseLineType(
	value string,
) LineType {
	return LineType(
		strings.ToUpper(
			strings.TrimSpace(value),
		),
	)
}

// LineItem represents one invoice charge or adjustment line.
//
// Quantity is represented as a decimal string at this boundary so the billing
// domain does not introduce float arithmetic. Persistence can map it into the
// database numeric(12,4) column.
type LineItem struct {
	ID identifiers.ID `json:"id"`

	InvoiceID  identifiers.ID `json:"invoice_id"`
	PropertyID identifiers.ID `json:"property_id"`

	Type LineType `json:"line_type"`

	Description string `json:"description"`

	Quantity string `json:"quantity"`

	UnitAmountMinor int64 `json:"unit_amount_minor"`
	AmountMinor     int64 `json:"amount_minor"`

	DiscountMinor int64 `json:"discount_minor"`
	TaxMinor      int64 `json:"tax_minor"`

	TotalMinor int64 `json:"total_minor"`

	SourceType *string `json:"source_type,omitempty"`
	SourceID   *string `json:"source_id,omitempty"`

	ServiceDate *time.Time `json:"service_date,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	DeletedAt *time.Time `json:"-"`
}

// IsDeleted reports whether the line item is soft deleted.
func (l LineItem) IsDeleted() bool {
	return l.DeletedAt != nil
}

// Total returns the line total in invoice currency.
func (l LineItem) Total(
	currency string,
) Money {
	return NewMoney(
		currency,
		l.TotalMinor,
	)
}

// -------------------------------------------------------------------------
// Line Item Creation / Update
// -------------------------------------------------------------------------

// NewLineItem contains fully materialized line-item creation values.
type NewLineItem struct {
	ID identifiers.ID

	InvoiceID  identifiers.ID
	PropertyID identifiers.ID

	Type LineType

	Description string

	Quantity string

	UnitAmountMinor int64
	AmountMinor     int64

	DiscountMinor int64
	TaxMinor      int64

	TotalMinor int64

	SourceType *string
	SourceID   *string

	ServiceDate *time.Time
}

// CreateLineItemInput contains caller-supplied line-item values.
type CreateLineItemInput struct {
	Type LineType

	Description string

	Quantity string

	UnitAmountMinor int64
	AmountMinor     int64

	DiscountMinor int64
	TaxMinor      int64

	SourceType *string
	SourceID   *string

	ServiceDate *time.Time
}

// UpdateLineItem contains mutable persistence values.
type UpdateLineItem struct {
	Type LineType

	Description string

	Quantity string

	UnitAmountMinor int64
	AmountMinor     int64

	DiscountMinor int64
	TaxMinor      int64

	TotalMinor int64

	SourceType *string
	SourceID   *string

	ServiceDate *time.Time
}

// UpdateLineItemInput contains caller-supplied mutable line-item values.
type UpdateLineItemInput struct {
	Type LineType

	Description string

	Quantity string

	UnitAmountMinor int64
	AmountMinor     int64

	DiscountMinor int64
	TaxMinor      int64

	SourceType *string
	SourceID   *string

	ServiceDate *time.Time
}

// CalculateLineTotal returns:
//
//	amount - discount + tax
func CalculateLineTotal(
	amountMinor int64,
	discountMinor int64,
	taxMinor int64,
) int64 {
	return amountMinor -
		discountMinor +
		taxMinor
}

// -------------------------------------------------------------------------
// Adjustment
// -------------------------------------------------------------------------

// AdjustmentType describes an explicit invoice-level billing adjustment.
type AdjustmentType string

const (
	AdjustmentTypeDiscount AdjustmentType = "DISCOUNT"
	AdjustmentTypeCredit   AdjustmentType = "CREDIT"
	AdjustmentTypeDebit    AdjustmentType = "DEBIT"
)

// Valid reports whether the adjustment type is supported.
func (t AdjustmentType) Valid() bool {
	switch t {
	case AdjustmentTypeDiscount,
		AdjustmentTypeCredit,
		AdjustmentTypeDebit:
		return true

	default:
		return false
	}
}

// String returns the canonical persistence representation.
func (t AdjustmentType) String() string {
	return string(t)
}

// ParseAdjustmentType normalizes an externally supplied adjustment type.
func ParseAdjustmentType(
	value string,
) AdjustmentType {
	return AdjustmentType(
		strings.ToUpper(
			strings.TrimSpace(value),
		),
	)
}

// Adjustment records an invoice-level billing correction.
type Adjustment struct {
	ID identifiers.ID `json:"id"`

	InvoiceID  identifiers.ID `json:"invoice_id"`
	PropertyID identifiers.ID `json:"property_id"`

	Type AdjustmentType `json:"adjustment_type"`

	AmountMinor int64 `json:"amount_minor"`

	Reason string `json:"reason"`

	CreatedAt time.Time `json:"created_at"`

	DeletedAt *time.Time `json:"-"`
}

// IsDeleted reports whether the adjustment is soft deleted.
func (a Adjustment) IsDeleted() bool {
	return a.DeletedAt != nil
}

// NewAdjustment contains fully materialized adjustment values.
type NewAdjustment struct {
	ID identifiers.ID

	InvoiceID  identifiers.ID
	PropertyID identifiers.ID

	Type AdjustmentType

	AmountMinor int64

	Reason string
}

// CreateAdjustmentInput contains caller-supplied adjustment values.
type CreateAdjustmentInput struct {
	Type AdjustmentType

	AmountMinor int64

	Reason string
}

// -------------------------------------------------------------------------
// Payment Projection
// -------------------------------------------------------------------------

// PaymentAllocation represents an authoritative amount that the payment domain
// has allocated to an invoice.
//
// This is a projection into billing, not a payment-provider transaction.
type PaymentAllocation struct {
	InvoiceID identifiers.ID

	AmountMinor int64
}

// -------------------------------------------------------------------------
// Filters
// -------------------------------------------------------------------------

// InvoiceListFilter controls invoice directory queries.
type InvoiceListFilter struct {
	PropertyID identifiers.ID

	ReservationID *identifiers.ID
	StayID        *identifiers.ID
	GuestID       *identifiers.ID

	Status *InvoiceStatus

	Currency *string

	OutstandingOnly bool

	IncludeDeleted bool
}

// LineItemListFilter controls invoice-line queries.
type LineItemListFilter struct {
	PropertyID identifiers.ID
	InvoiceID  identifiers.ID

	Type *LineType

	IncludeDeleted bool
}

// AdjustmentListFilter controls invoice-adjustment queries.
type AdjustmentListFilter struct {
	PropertyID identifiers.ID
	InvoiceID  identifiers.ID

	Type *AdjustmentType

	IncludeDeleted bool
}

// -------------------------------------------------------------------------
// Invoice View
// -------------------------------------------------------------------------

// InvoiceView is the aggregate representation used when callers require the
// invoice together with its billing detail.
type InvoiceView struct {
	Invoice Invoice `json:"invoice"`

	LineItems []LineItem `json:"line_items"`

	Adjustments []Adjustment `json:"adjustments"`
}

// -------------------------------------------------------------------------
// Normalization
// -------------------------------------------------------------------------

// NormalizeCurrency returns the canonical uppercase currency representation.
func NormalizeCurrency(
	value string,
) string {
	return strings.ToUpper(
		strings.TrimSpace(value),
	)
}

// NormalizeInvoiceNumber trims an invoice number without changing its case.
func NormalizeInvoiceNumber(
	value string,
) string {
	return strings.TrimSpace(value)
}

// NormalizeDescription trims invoice-line descriptions.
func NormalizeDescription(
	value string,
) string {
	return strings.TrimSpace(value)
}

// NormalizeReason trims required reason text.
func NormalizeReason(
	value string,
) string {
	return strings.TrimSpace(value)
}

// NormalizeQuantity trims a decimal quantity representation.
func NormalizeQuantity(
	value string,
) string {
	return strings.TrimSpace(value)
}

// NormalizeOptionalString trims optional text and converts blank strings to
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

// NormalizeCreateInvoiceInput returns canonical invoice creation data.
func NormalizeCreateInvoiceInput(
	input CreateInvoiceInput,
) CreateInvoiceInput {
	input.ReservationID =
		cloneIdentifierPointer(
			input.ReservationID,
		)

	input.StayID =
		cloneIdentifierPointer(
			input.StayID,
		)

	input.GuestID =
		cloneIdentifierPointer(
			input.GuestID,
		)

	input.Number =
		NormalizeInvoiceNumber(
			input.Number,
		)

	input.Currency =
		NormalizeCurrency(
			input.Currency,
		)

	input.Notes =
		NormalizeOptionalString(
			input.Notes,
		)

	input.DueAt =
		cloneTimePointer(
			input.DueAt,
		)

	return input
}

// NormalizeUpdateInvoiceInput returns canonical invoice metadata.
func NormalizeUpdateInvoiceInput(
	input UpdateInvoiceInput,
) UpdateInvoiceInput {
	input.GuestID =
		cloneIdentifierPointer(
			input.GuestID,
		)

	input.Notes =
		NormalizeOptionalString(
			input.Notes,
		)

	input.DueAt =
		cloneTimePointer(
			input.DueAt,
		)

	return input
}

// NormalizeIssueInvoiceInput returns canonical issuance metadata.
func NormalizeIssueInvoiceInput(
	input IssueInvoiceInput,
) IssueInvoiceInput {
	input.DueAt =
		cloneTimePointer(
			input.DueAt,
		)

	input.Notes =
		NormalizeOptionalString(
			input.Notes,
		)

	return input
}

// NormalizeVoidInvoiceInput returns canonical void metadata.
func NormalizeVoidInvoiceInput(
	input VoidInvoiceInput,
) VoidInvoiceInput {
	input.Reason =
		NormalizeOptionalString(
			input.Reason,
		)

	return input
}

// NormalizeCreateLineItemInput returns canonical line-item values.
func NormalizeCreateLineItemInput(
	input CreateLineItemInput,
) CreateLineItemInput {
	input.Description =
		NormalizeDescription(
			input.Description,
		)

	input.Quantity =
		NormalizeQuantity(
			input.Quantity,
		)

	input.SourceType =
		NormalizeOptionalString(
			input.SourceType,
		)

	input.SourceID =
		NormalizeOptionalString(
			input.SourceID,
		)

	input.ServiceDate =
		cloneTimePointer(
			input.ServiceDate,
		)

	return input
}

// NormalizeUpdateLineItemInput returns canonical line-item updates.
func NormalizeUpdateLineItemInput(
	input UpdateLineItemInput,
) UpdateLineItemInput {
	input.Description =
		NormalizeDescription(
			input.Description,
		)

	input.Quantity =
		NormalizeQuantity(
			input.Quantity,
		)

	input.SourceType =
		NormalizeOptionalString(
			input.SourceType,
		)

	input.SourceID =
		NormalizeOptionalString(
			input.SourceID,
		)

	input.ServiceDate =
		cloneTimePointer(
			input.ServiceDate,
		)

	return input
}

// NormalizeCreateAdjustmentInput returns canonical adjustment values.
func NormalizeCreateAdjustmentInput(
	input CreateAdjustmentInput,
) CreateAdjustmentInput {
	input.Reason =
		NormalizeReason(
			input.Reason,
		)

	return input
}

// NormalizeInvoiceListFilter returns canonical invoice filters.
func NormalizeInvoiceListFilter(
	filter InvoiceListFilter,
) InvoiceListFilter {
	filter.ReservationID =
		cloneIdentifierPointer(
			filter.ReservationID,
		)

	filter.StayID =
		cloneIdentifierPointer(
			filter.StayID,
		)

	filter.GuestID =
		cloneIdentifierPointer(
			filter.GuestID,
		)

	filter.Status =
		cloneInvoiceStatusPointer(
			filter.Status,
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

	return filter
}

// NormalizeLineItemListFilter returns canonical line-item filters.
func NormalizeLineItemListFilter(
	filter LineItemListFilter,
) LineItemListFilter {
	filter.Type =
		cloneLineTypePointer(
			filter.Type,
		)

	return filter
}

// NormalizeAdjustmentListFilter returns canonical adjustment filters.
func NormalizeAdjustmentListFilter(
	filter AdjustmentListFilter,
) AdjustmentListFilter {
	filter.Type =
		cloneAdjustmentTypePointer(
			filter.Type,
		)

	return filter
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

func cloneInvoiceStatusPointer(
	value *InvoiceStatus,
) *InvoiceStatus {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}

func cloneLineTypePointer(
	value *LineType,
) *LineType {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}

func cloneAdjustmentTypePointer(
	value *AdjustmentType,
) *AdjustmentType {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}
