package billing

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/validation"
)

const (
	maxInvoiceNumberLength      = 64
	maxInvoiceNotesLength       = 10000
	maxLineDescriptionLength    = 500
	maxLineSourceTypeLength     = 64
	maxLineSourceIDLength       = 64
	maxAdjustmentReasonLength   = 500
	maxQuantityIntegerDigits    = 8
	maxQuantityFractionalDigits = 4
)

var (
	billingCurrencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)

	billingQuantityPattern = regexp.MustCompile(`^[0-9]{1,8}(\.[0-9]{1,4})?$`)
)

// -------------------------------------------------------------------------
// Invoice Creation
// -------------------------------------------------------------------------

func ValidateCreateInvoiceInput(
	input CreateInvoiceInput,
) error {
	var v validation.Validator

	validateOptionalIdentifier(
		&v,
		"reservation_id",
		input.ReservationID,
	)

	validateOptionalIdentifier(
		&v,
		"stay_id",
		input.StayID,
	)

	validateOptionalIdentifier(
		&v,
		"guest_id",
		input.GuestID,
	)

	validateInvoiceNumber(
		&v,
		input.Number,
	)

	validateCurrency(
		&v,
		input.Currency,
	)

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxInvoiceNotesLength,
	)

	return v.Error()
}

func ValidateNewInvoice(
	input NewInvoice,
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
		"reservation_id",
		input.ReservationID,
	)

	validateOptionalIdentifier(
		&v,
		"stay_id",
		input.StayID,
	)

	validateOptionalIdentifier(
		&v,
		"guest_id",
		input.GuestID,
	)

	validateInvoiceNumber(
		&v,
		input.Number,
	)

	validateInvoiceStatus(
		&v,
		input.Status,
	)

	validateCurrency(
		&v,
		input.Currency,
	)

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxInvoiceNotesLength,
	)

	if input.Status != InvoiceStatusDraft {
		v.Add(
			"status",
			"new invoice must start in DRAFT status",
		)
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Materialized Invoice
// -------------------------------------------------------------------------

func ValidateInvoice(
	invoice Invoice,
) error {
	var v validation.Validator

	v.Check(
		!invoice.ID.IsZero(),
		"id",
		"is required",
	)

	v.Check(
		!invoice.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	validateOptionalIdentifier(
		&v,
		"reservation_id",
		invoice.ReservationID,
	)

	validateOptionalIdentifier(
		&v,
		"stay_id",
		invoice.StayID,
	)

	validateOptionalIdentifier(
		&v,
		"guest_id",
		invoice.GuestID,
	)

	validateInvoiceNumber(
		&v,
		invoice.Number,
	)

	validateInvoiceStatus(
		&v,
		invoice.Status,
	)

	validateCurrency(
		&v,
		invoice.Currency,
	)

	validateOptionalText(
		&v,
		"notes",
		invoice.Notes,
		maxInvoiceNotesLength,
	)

	validateNonnegativeAmount(
		&v,
		"subtotal_minor",
		invoice.SubtotalMinor,
	)

	validateNonnegativeAmount(
		&v,
		"discount_minor",
		invoice.DiscountMinor,
	)

	validateNonnegativeAmount(
		&v,
		"tax_minor",
		invoice.TaxMinor,
	)

	validateNonnegativeAmount(
		&v,
		"total_minor",
		invoice.TotalMinor,
	)

	validateNonnegativeAmount(
		&v,
		"paid_minor",
		invoice.PaidMinor,
	)

	validateNonnegativeAmount(
		&v,
		"balance_minor",
		invoice.BalanceMinor,
	)

	validateInvoiceArithmetic(
		&v,
		invoice,
	)

	validateInvoiceLifecycle(
		&v,
		invoice,
	)

	return v.Error()
}

func validateInvoiceArithmetic(
	v *validation.Validator,
	invoice Invoice,
) {
	if invoice.DiscountMinor >
		invoice.SubtotalMinor {
		v.Add(
			"discount_minor",
			"must not exceed subtotal_minor",
		)
	}

	expectedTotal :=
		invoice.SubtotalMinor -
			invoice.DiscountMinor +
			invoice.TaxMinor

	if expectedTotal != invoice.TotalMinor {
		v.Add(
			"total_minor",
			"must equal subtotal_minor - discount_minor + tax_minor",
		)
	}

	if invoice.PaidMinor >
		invoice.TotalMinor {
		v.Add(
			"paid_minor",
			"must not exceed total_minor",
		)
	}

	expectedBalance :=
		invoice.TotalMinor -
			invoice.PaidMinor

	if expectedBalance != invoice.BalanceMinor {
		v.Add(
			"balance_minor",
			"must equal total_minor - paid_minor",
		)
	}
}

func validateInvoiceLifecycle(
	v *validation.Validator,
	invoice Invoice,
) {
	switch invoice.Status {
	case InvoiceStatusDraft:
		if invoice.IssuedAt != nil {
			v.Add(
				"issued_at",
				"must be empty for a draft invoice",
			)
		}

		if invoice.VoidedAt != nil {
			v.Add(
				"voided_at",
				"must be empty for a draft invoice",
			)
		}

	case InvoiceStatusIssued:
		if invoice.IssuedAt == nil {
			v.Add(
				"issued_at",
				"is required for an issued invoice",
			)
		}

		if invoice.VoidedAt != nil {
			v.Add(
				"voided_at",
				"must be empty for an issued invoice",
			)
		}

	case InvoiceStatusPartiallyPaid:
		if invoice.IssuedAt == nil {
			v.Add(
				"issued_at",
				"is required for a partially paid invoice",
			)
		}

		if invoice.PaidMinor <= 0 {
			v.Add(
				"paid_minor",
				"must be greater than zero for a partially paid invoice",
			)
		}

		if invoice.PaidMinor >=
			invoice.TotalMinor {
			v.Add(
				"paid_minor",
				"must be less than total_minor for a partially paid invoice",
			)
		}

		if invoice.BalanceMinor <= 0 {
			v.Add(
				"balance_minor",
				"must be greater than zero for a partially paid invoice",
			)
		}

		if invoice.VoidedAt != nil {
			v.Add(
				"voided_at",
				"must be empty for a partially paid invoice",
			)
		}

	case InvoiceStatusPaid:
		if invoice.IssuedAt == nil {
			v.Add(
				"issued_at",
				"is required for a paid invoice",
			)
		}

		if invoice.PaidMinor !=
			invoice.TotalMinor {
			v.Add(
				"paid_minor",
				"must equal total_minor for a paid invoice",
			)
		}

		if invoice.BalanceMinor != 0 {
			v.Add(
				"balance_minor",
				"must be zero for a paid invoice",
			)
		}

		if invoice.VoidedAt != nil {
			v.Add(
				"voided_at",
				"must be empty for a paid invoice",
			)
		}

	case InvoiceStatusVoid:
		if invoice.VoidedAt == nil {
			v.Add(
				"voided_at",
				"is required for a void invoice",
			)
		}
	}

	if invoice.IssuedAt != nil &&
		invoice.DueAt != nil &&
		invoice.DueAt.Before(
			*invoice.IssuedAt,
		) {
		v.Add(
			"due_at",
			"must not be before issued_at",
		)
	}
}

// -------------------------------------------------------------------------
// Invoice Metadata
// -------------------------------------------------------------------------

func ValidateUpdateInvoiceInput(
	input UpdateInvoiceInput,
) error {
	var v validation.Validator

	validateOptionalIdentifier(
		&v,
		"guest_id",
		input.GuestID,
	)

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxInvoiceNotesLength,
	)

	return v.Error()
}

func ValidateUpdateInvoice(
	input UpdateInvoice,
) error {
	var v validation.Validator

	validateOptionalIdentifier(
		&v,
		"guest_id",
		input.GuestID,
	)

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxInvoiceNotesLength,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Invoice Lifecycle Inputs
// -------------------------------------------------------------------------

func ValidateIssueInvoiceInput(
	input IssueInvoiceInput,
) error {
	var v validation.Validator

	validateOptionalText(
		&v,
		"notes",
		input.Notes,
		maxInvoiceNotesLength,
	)

	return v.Error()
}

func ValidateVoidInvoiceInput(
	input VoidInvoiceInput,
) error {
	var v validation.Validator

	validateOptionalText(
		&v,
		"reason",
		input.Reason,
		maxInvoiceNotesLength,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Invoice Status
// -------------------------------------------------------------------------

func ValidateInvoiceStatus(
	status InvoiceStatus,
) error {
	var v validation.Validator

	validateInvoiceStatus(
		&v,
		status,
	)

	return v.Error()
}

func validateInvoiceStatus(
	v *validation.Validator,
	status InvoiceStatus,
) {
	v.Check(
		status.Valid(),
		"status",
		"contains an unsupported value",
	)
}

// -------------------------------------------------------------------------
// Totals
// -------------------------------------------------------------------------

func ValidateTotals(
	totals Totals,
) error {
	var v validation.Validator

	validateNonnegativeAmount(
		&v,
		"subtotal_minor",
		totals.SubtotalMinor,
	)

	validateNonnegativeAmount(
		&v,
		"discount_minor",
		totals.DiscountMinor,
	)

	validateNonnegativeAmount(
		&v,
		"tax_minor",
		totals.TaxMinor,
	)

	validateNonnegativeAmount(
		&v,
		"total_minor",
		totals.TotalMinor,
	)

	validateNonnegativeAmount(
		&v,
		"paid_minor",
		totals.PaidMinor,
	)

	validateNonnegativeAmount(
		&v,
		"balance_minor",
		totals.BalanceMinor,
	)

	if totals.DiscountMinor >
		totals.SubtotalMinor {
		v.Add(
			"discount_minor",
			"must not exceed subtotal_minor",
		)
	}

	expectedTotal :=
		totals.SubtotalMinor -
			totals.DiscountMinor +
			totals.TaxMinor

	if totals.TotalMinor != expectedTotal {
		v.Add(
			"total_minor",
			"contains an invalid calculated value",
		)
	}

	if totals.PaidMinor >
		totals.TotalMinor {
		v.Add(
			"paid_minor",
			"must not exceed total_minor",
		)
	}

	if totals.BalanceMinor !=
		totals.TotalMinor-
			totals.PaidMinor {
		v.Add(
			"balance_minor",
			"contains an invalid calculated value",
		)
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Payment Allocation
// -------------------------------------------------------------------------

func ValidatePaymentAllocation(
	allocation PaymentAllocation,
) error {
	var v validation.Validator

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
// Line Item Creation
// -------------------------------------------------------------------------

func ValidateCreateLineItemInput(
	input CreateLineItemInput,
) error {
	var v validation.Validator

	validateLineType(
		&v,
		input.Type,
	)

	validateLineDescription(
		&v,
		input.Description,
	)

	validateQuantity(
		&v,
		input.Quantity,
	)

	validateLineAmounts(
		&v,
		input.AmountMinor,
		input.UnitAmountMinor,
		input.DiscountMinor,
		input.TaxMinor,
		CalculateLineTotal(
			input.AmountMinor,
			input.DiscountMinor,
			input.TaxMinor,
		),
	)

	validateLineSource(
		&v,
		input.SourceType,
		input.SourceID,
	)

	return v.Error()
}

func ValidateNewLineItem(
	input NewLineItem,
) error {
	var v validation.Validator

	v.Check(
		!input.ID.IsZero(),
		"id",
		"is required",
	)

	v.Check(
		!input.InvoiceID.IsZero(),
		"invoice_id",
		"is required",
	)

	v.Check(
		!input.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	validateLineType(
		&v,
		input.Type,
	)

	validateLineDescription(
		&v,
		input.Description,
	)

	validateQuantity(
		&v,
		input.Quantity,
	)

	validateLineAmounts(
		&v,
		input.AmountMinor,
		input.UnitAmountMinor,
		input.DiscountMinor,
		input.TaxMinor,
		input.TotalMinor,
	)

	validateLineSource(
		&v,
		input.SourceType,
		input.SourceID,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Materialized Line Item
// -------------------------------------------------------------------------

func ValidateLineItem(
	item LineItem,
) error {
	var v validation.Validator

	v.Check(
		!item.ID.IsZero(),
		"id",
		"is required",
	)

	v.Check(
		!item.InvoiceID.IsZero(),
		"invoice_id",
		"is required",
	)

	v.Check(
		!item.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	validateLineType(
		&v,
		item.Type,
	)

	validateLineDescription(
		&v,
		item.Description,
	)

	validateQuantity(
		&v,
		item.Quantity,
	)

	validateLineAmounts(
		&v,
		item.AmountMinor,
		item.UnitAmountMinor,
		item.DiscountMinor,
		item.TaxMinor,
		item.TotalMinor,
	)

	validateLineSource(
		&v,
		item.SourceType,
		item.SourceID,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Line Item Update
// -------------------------------------------------------------------------

func ValidateUpdateLineItemInput(
	input UpdateLineItemInput,
) error {
	var v validation.Validator

	validateLineType(
		&v,
		input.Type,
	)

	validateLineDescription(
		&v,
		input.Description,
	)

	validateQuantity(
		&v,
		input.Quantity,
	)

	validateLineAmounts(
		&v,
		input.AmountMinor,
		input.UnitAmountMinor,
		input.DiscountMinor,
		input.TaxMinor,
		CalculateLineTotal(
			input.AmountMinor,
			input.DiscountMinor,
			input.TaxMinor,
		),
	)

	validateLineSource(
		&v,
		input.SourceType,
		input.SourceID,
	)

	return v.Error()
}

func ValidateUpdateLineItem(
	input UpdateLineItem,
) error {
	var v validation.Validator

	validateLineType(
		&v,
		input.Type,
	)

	validateLineDescription(
		&v,
		input.Description,
	)

	validateQuantity(
		&v,
		input.Quantity,
	)

	validateLineAmounts(
		&v,
		input.AmountMinor,
		input.UnitAmountMinor,
		input.DiscountMinor,
		input.TaxMinor,
		input.TotalMinor,
	)

	validateLineSource(
		&v,
		input.SourceType,
		input.SourceID,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Line Type
// -------------------------------------------------------------------------

func ValidateLineType(
	lineType LineType,
) error {
	var v validation.Validator

	validateLineType(
		&v,
		lineType,
	)

	return v.Error()
}

func validateLineType(
	v *validation.Validator,
	lineType LineType,
) {
	v.Check(
		lineType.Valid(),
		"line_type",
		"contains an unsupported value",
	)
}

// -------------------------------------------------------------------------
// Line Arithmetic
// -------------------------------------------------------------------------

func validateLineAmounts(
	v *validation.Validator,
	amountMinor int64,
	unitAmountMinor int64,
	discountMinor int64,
	taxMinor int64,
	totalMinor int64,
) {
	validateNonnegativeAmount(
		v,
		"unit_amount_minor",
		unitAmountMinor,
	)

	validateNonnegativeAmount(
		v,
		"amount_minor",
		amountMinor,
	)

	validateNonnegativeAmount(
		v,
		"discount_minor",
		discountMinor,
	)

	validateNonnegativeAmount(
		v,
		"tax_minor",
		taxMinor,
	)

	validateNonnegativeAmount(
		v,
		"total_minor",
		totalMinor,
	)

	if discountMinor > amountMinor {
		v.Add(
			"discount_minor",
			"must not exceed amount_minor",
		)
	}

	expected :=
		amountMinor -
			discountMinor +
			taxMinor

	if totalMinor != expected {
		v.Add(
			"total_minor",
			"must equal amount_minor - discount_minor + tax_minor",
		)
	}
}

// -------------------------------------------------------------------------
// Quantity
// -------------------------------------------------------------------------

func ValidateQuantity(
	quantity string,
) error {
	var v validation.Validator

	validateQuantity(
		&v,
		quantity,
	)

	return v.Error()
}

func validateQuantity(
	v *validation.Validator,
	quantity string,
) {
	quantity = NormalizeQuantity(quantity)

	if quantity == "" {
		v.Add(
			"quantity",
			"is required",
		)

		return
	}

	if !billingQuantityPattern.MatchString(
		quantity,
	) {
		v.Add(
			"quantity",
			"must be a positive decimal with up to 8 integer digits and 4 fractional digits",
		)

		return
	}

	parsed, err := strconv.ParseFloat(
		quantity,
		64,
	)
	if err != nil || parsed <= 0 {
		v.Add(
			"quantity",
			"must be greater than zero",
		)
	}
}

// -------------------------------------------------------------------------
// Line Source
// -------------------------------------------------------------------------

func validateLineSource(
	v *validation.Validator,
	sourceType *string,
	sourceID *string,
) {
	if sourceType == nil &&
		sourceID == nil {
		return
	}

	if sourceType == nil ||
		sourceID == nil {
		v.Add(
			"source",
			"source_type and source_id must be supplied together",
		)

		return
	}

	validateOptionalText(
		v,
		"source_type",
		sourceType,
		maxLineSourceTypeLength,
	)

	validateOptionalText(
		v,
		"source_id",
		sourceID,
		maxLineSourceIDLength,
	)
}

// -------------------------------------------------------------------------
// Adjustment
// -------------------------------------------------------------------------

func ValidateCreateAdjustmentInput(
	input CreateAdjustmentInput,
) error {
	var v validation.Validator

	validateAdjustmentType(
		&v,
		input.Type,
	)

	v.Check(
		input.AmountMinor > 0,
		"amount_minor",
		"must be greater than zero",
	)

	validateRequiredText(
		&v,
		"reason",
		input.Reason,
		maxAdjustmentReasonLength,
	)

	return v.Error()
}

func ValidateNewAdjustment(
	input NewAdjustment,
) error {
	var v validation.Validator

	v.Check(
		!input.ID.IsZero(),
		"id",
		"is required",
	)

	v.Check(
		!input.InvoiceID.IsZero(),
		"invoice_id",
		"is required",
	)

	v.Check(
		!input.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	validateAdjustmentType(
		&v,
		input.Type,
	)

	v.Check(
		input.AmountMinor > 0,
		"amount_minor",
		"must be greater than zero",
	)

	validateRequiredText(
		&v,
		"reason",
		input.Reason,
		maxAdjustmentReasonLength,
	)

	return v.Error()
}

func ValidateAdjustment(
	adjustment Adjustment,
) error {
	var v validation.Validator

	v.Check(
		!adjustment.ID.IsZero(),
		"id",
		"is required",
	)

	v.Check(
		!adjustment.InvoiceID.IsZero(),
		"invoice_id",
		"is required",
	)

	v.Check(
		!adjustment.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	validateAdjustmentType(
		&v,
		adjustment.Type,
	)

	v.Check(
		adjustment.AmountMinor > 0,
		"amount_minor",
		"must be greater than zero",
	)

	validateRequiredText(
		&v,
		"reason",
		adjustment.Reason,
		maxAdjustmentReasonLength,
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Adjustment Type
// -------------------------------------------------------------------------

func ValidateAdjustmentType(
	adjustmentType AdjustmentType,
) error {
	var v validation.Validator

	validateAdjustmentType(
		&v,
		adjustmentType,
	)

	return v.Error()
}

func validateAdjustmentType(
	v *validation.Validator,
	adjustmentType AdjustmentType,
) {
	v.Check(
		adjustmentType.Valid(),
		"adjustment_type",
		"contains an unsupported value",
	)
}

// -------------------------------------------------------------------------
// Filters
// -------------------------------------------------------------------------

func ValidateInvoiceListFilter(
	filter InvoiceListFilter,
) error {
	var v validation.Validator

	v.Check(
		!filter.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	validateOptionalIdentifier(
		&v,
		"reservation_id",
		filter.ReservationID,
	)

	validateOptionalIdentifier(
		&v,
		"stay_id",
		filter.StayID,
	)

	validateOptionalIdentifier(
		&v,
		"guest_id",
		filter.GuestID,
	)

	if filter.Status != nil {
		validateInvoiceStatus(
			&v,
			*filter.Status,
		)
	}

	if filter.Currency != nil {
		validateCurrency(
			&v,
			*filter.Currency,
		)
	}

	return v.Error()
}

func ValidateLineItemListFilter(
	filter LineItemListFilter,
) error {
	var v validation.Validator

	v.Check(
		!filter.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!filter.InvoiceID.IsZero(),
		"invoice_id",
		"is required",
	)

	if filter.Type != nil {
		validateLineType(
			&v,
			*filter.Type,
		)
	}

	return v.Error()
}

func ValidateAdjustmentListFilter(
	filter AdjustmentListFilter,
) error {
	var v validation.Validator

	v.Check(
		!filter.PropertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!filter.InvoiceID.IsZero(),
		"invoice_id",
		"is required",
	)

	if filter.Type != nil {
		validateAdjustmentType(
			&v,
			*filter.Type,
		)
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Lookup
// -------------------------------------------------------------------------

func ValidateInvoiceLookup(
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
) error {
	var v validation.Validator

	v.Check(
		!propertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!invoiceID.IsZero(),
		"invoice_id",
		"is required",
	)

	return v.Error()
}

func ValidateLineItemLookup(
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
	lineItemID identifiers.ID,
) error {
	var v validation.Validator

	v.Check(
		!propertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!invoiceID.IsZero(),
		"invoice_id",
		"is required",
	)

	v.Check(
		!lineItemID.IsZero(),
		"line_item_id",
		"is required",
	)

	return v.Error()
}

func ValidateAdjustmentLookup(
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
	adjustmentID identifiers.ID,
) error {
	var v validation.Validator

	v.Check(
		!propertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!invoiceID.IsZero(),
		"invoice_id",
		"is required",
	)

	v.Check(
		!adjustmentID.IsZero(),
		"adjustment_id",
		"is required",
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Currency
// -------------------------------------------------------------------------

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
		billingCurrencyPattern.MatchString(
			currency,
		),
		"currency",
		"must be a three-letter uppercase currency code",
	)
}

// -------------------------------------------------------------------------
// Invoice Number
// -------------------------------------------------------------------------

func validateInvoiceNumber(
	v *validation.Validator,
	number string,
) {
	number = NormalizeInvoiceNumber(number)

	validateRequiredText(
		v,
		"invoice_number",
		number,
		maxInvoiceNumberLength,
	)
}

// -------------------------------------------------------------------------
// Description
// -------------------------------------------------------------------------

func validateLineDescription(
	v *validation.Validator,
	description string,
) {
	description =
		NormalizeDescription(description)

	validateRequiredText(
		v,
		"description",
		description,
		maxLineDescriptionLength,
	)
}

// -------------------------------------------------------------------------
// Common Helpers
// -------------------------------------------------------------------------

func validateNonnegativeAmount(
	v *validation.Validator,
	field string,
	amount int64,
) {
	v.Check(
		amount >= 0,
		field,
		"must not be negative",
	)
}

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
