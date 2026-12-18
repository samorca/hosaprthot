package billing

import (
	"fmt"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

const (
	resourceInvoice    = "invoice"
	resourceLineItem   = "invoice_line_item"
	resourceAdjustment = "invoice_adjustment"

	operationInvoiceCreate = "billing.invoice.create"

	operationInvoiceGet = "billing.invoice.get"

	operationInvoiceList = "billing.invoice.list"

	operationInvoiceUpdate = "billing.invoice.update"

	operationInvoiceIssue = "billing.invoice.issue"

	operationInvoiceVoid = "billing.invoice.void"

	operationInvoiceRecalculate = "billing.invoice.recalculate"

	operationInvoiceAllocatePayment = "billing.invoice.allocate_payment"

	operationInvoiceDelete = "billing.invoice.delete"

	operationLineItemCreate = "billing.line_item.create"

	operationLineItemGet = "billing.line_item.get"

	operationLineItemList = "billing.line_item.list"

	operationLineItemUpdate = "billing.line_item.update"

	operationLineItemDelete = "billing.line_item.delete"

	operationAdjustmentCreate = "billing.adjustment.create"

	operationAdjustmentGet = "billing.adjustment.get"

	operationAdjustmentList = "billing.adjustment.list"

	operationAdjustmentDelete = "billing.adjustment.delete"
)

// -------------------------------------------------------------------------
// Invoice Retrieval
// -------------------------------------------------------------------------

// ErrInvoiceNotFound reports a missing invoice.
func ErrInvoiceNotFound(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.NotFound(
		resourceInvoice,
		id.String(),
	).WithOperation(
		operationInvoiceGet,
	)
}

// ErrInvoicePropertyMismatch hides an invoice belonging to another property.
func ErrInvoicePropertyMismatch() *apperrors.AppError {
	return apperrors.NotFound(
		resourceInvoice,
		"",
	).WithOperation(
		operationInvoiceGet,
	)
}

// ErrInvoiceDeleted reports an operation against a deleted invoice.
func ErrInvoiceDeleted(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"invoice has been deleted",
	).WithOperation(
		operationInvoiceUpdate,
	).WithResource(
		resourceInvoice,
	).WithResourceID(
		id.String(),
	)
}

// -------------------------------------------------------------------------
// Invoice Identity
// -------------------------------------------------------------------------

// ErrInvoiceNumberAlreadyExists reports duplicate invoice numbering within one
// property.
func ErrInvoiceNumberAlreadyExists(
	propertyID identifiers.ID,
	number string,
) *apperrors.AppError {
	return apperrors.AlreadyExists(
		resourceInvoice,
	).WithOperation(
		operationInvoiceCreate,
	).WithResource(
		resourceInvoice,
	).WithDetails(
		map[string]any{
			"property_id": propertyID.String(),

			"invoice_number": NormalizeInvoiceNumber(number),
		},
	)
}

// -------------------------------------------------------------------------
// Invoice Relationships
// -------------------------------------------------------------------------

func ErrReservationPropertyMismatch() *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"invoice reservation must belong to the same property",
	).WithOperation(
		operationInvoiceCreate,
	).WithResource(
		resourceInvoice,
	)
}

func ErrStayPropertyMismatch() *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"invoice stay must belong to the same property",
	).WithOperation(
		operationInvoiceCreate,
	).WithResource(
		resourceInvoice,
	)
}

func ErrGuestPropertyMismatch() *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"invoice guest must belong to the same property",
	).WithOperation(
		operationInvoiceCreate,
	).WithResource(
		resourceInvoice,
	)
}

// ErrReservationStayMismatch reports an invoice whose reservation and stay do
// not describe the same booking.
func ErrReservationStayMismatch(
	reservationID identifiers.ID,
	stayID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"invoice reservation does not match the stay reservation",
	).WithOperation(
		operationInvoiceCreate,
	).WithResource(
		resourceInvoice,
	).WithDetails(
		map[string]any{
			"reservation_id": reservationID.String(),

			"stay_id": stayID.String(),
		},
	)
}

// -------------------------------------------------------------------------
// Invoice Lifecycle
// -------------------------------------------------------------------------

func ErrInvalidInvoiceStatus(
	status InvoiceStatus,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"invoice contains invalid fields",
		map[string]any{
			"status": fmt.Sprintf(
				"%q is not a supported invoice status",
				status,
			),
		},
	).WithOperation(
		operationInvoiceUpdate,
	).WithResource(
		resourceInvoice,
	)
}

func ErrInvalidInvoiceTransition(
	from InvoiceStatus,
	to InvoiceStatus,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		fmt.Sprintf(
			"invoice cannot transition from %s to %s",
			from,
			to,
		),
	).WithOperation(
		operationInvoiceUpdate,
	).WithResource(
		resourceInvoice,
	).WithDetails(
		map[string]any{
			"current_status": from.String(),

			"requested_status": to.String(),
		},
	)
}

// ErrInvoiceAlreadyIssued reports repeated issuance.
func ErrInvoiceAlreadyIssued(
	invoiceID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"invoice has already been issued",
	).WithOperation(
		operationInvoiceIssue,
	).WithResource(
		resourceInvoice,
	).WithResourceID(
		invoiceID.String(),
	)
}

// ErrInvoiceAlreadyPaid reports a mutation that is incompatible with a fully
// paid invoice.
func ErrInvoiceAlreadyPaid(
	invoiceID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"invoice is already fully paid",
	).WithOperation(
		operationInvoiceUpdate,
	).WithResource(
		resourceInvoice,
	).WithResourceID(
		invoiceID.String(),
	)
}

// ErrInvoiceAlreadyVoid reports repeated voiding.
func ErrInvoiceAlreadyVoid(
	invoiceID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"invoice is already void",
	).WithOperation(
		operationInvoiceVoid,
	).WithResource(
		resourceInvoice,
	).WithResourceID(
		invoiceID.String(),
	)
}

// ErrInvoiceNotDraft protects invoice structure after issuance.
//
// Line-item and adjustment mutation should normally happen only while the
// invoice is still DRAFT.
func ErrInvoiceNotDraft(
	invoiceID identifiers.ID,
	status InvoiceStatus,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"invoice billing structure can only be changed while the invoice is draft",
	).WithOperation(
		operationInvoiceUpdate,
	).WithResource(
		resourceInvoice,
	).WithResourceID(
		invoiceID.String(),
	).WithDetails(
		map[string]any{
			"status": status.String(),
		},
	)
}

// ErrInvoiceCannotVoidPaid reports an attempt to void a paid invoice.
//
// Refund/payment reversal remains a payments-domain workflow.
func ErrInvoiceCannotVoidPaid(
	invoiceID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"paid invoice cannot be voided directly",
	).WithOperation(
		operationInvoiceVoid,
	).WithResource(
		resourceInvoice,
	).WithResourceID(
		invoiceID.String(),
	)
}

// -------------------------------------------------------------------------
// Currency / Monetary Invariants
// -------------------------------------------------------------------------

func ErrInvalidCurrency(
	currency string,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"invoice contains invalid fields",
		map[string]any{
			"currency": fmt.Sprintf(
				"%q is not a valid billing currency code",
				NormalizeCurrency(currency),
			),
		},
	).WithOperation(
		operationInvoiceCreate,
	).WithResource(
		resourceInvoice,
	)
}

func ErrNegativeAmount(
	field string,
	amount int64,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"billing amount is invalid",
		map[string]any{
			field: fmt.Sprintf(
				"must not be negative; received %d minor units",
				amount,
			),
		},
	).WithOperation(
		operationInvoiceRecalculate,
	).WithResource(
		resourceInvoice,
	)
}

func ErrDiscountExceedsSubtotal(
	subtotalMinor int64,
	discountMinor int64,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"invoice discount cannot exceed subtotal",
	).WithOperation(
		operationInvoiceRecalculate,
	).WithResource(
		resourceInvoice,
	).WithDetails(
		map[string]any{
			"subtotal_minor": subtotalMinor,

			"discount_minor": discountMinor,
		},
	)
}

func ErrPaymentExceedsTotal(
	invoiceID identifiers.ID,
	totalMinor int64,
	paidMinor int64,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"allocated payment cannot exceed invoice total",
	).WithOperation(
		operationInvoiceAllocatePayment,
	).WithResource(
		resourceInvoice,
	).WithResourceID(
		invoiceID.String(),
	).WithDetails(
		map[string]any{
			"total_minor": totalMinor,

			"paid_minor": paidMinor,
		},
	)
}

// ErrInvoiceCurrencyMismatch protects billing calculations from combining
// values belonging to different currencies.
func ErrInvoiceCurrencyMismatch(
	expected string,
	actual string,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"billing currency does not match invoice currency",
	).WithOperation(
		operationInvoiceRecalculate,
	).WithResource(
		resourceInvoice,
	).WithDetails(
		map[string]any{
			"expected_currency": NormalizeCurrency(expected),

			"actual_currency": NormalizeCurrency(actual),
		},
	)
}

// -------------------------------------------------------------------------
// Invoice Issue Requirements
// -------------------------------------------------------------------------

// ErrInvoiceHasNoLineItems prevents issuing an empty invoice.
func ErrInvoiceHasNoLineItems(
	invoiceID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"invoice must contain at least one line item before it can be issued",
	).WithOperation(
		operationInvoiceIssue,
	).WithResource(
		resourceInvoice,
	).WithResourceID(
		invoiceID.String(),
	)
}

// ErrInvoiceTotalInvalid prevents issuing an invoice whose calculated total is
// not valid for issuance.
func ErrInvoiceTotalInvalid(
	invoiceID identifiers.ID,
	totalMinor int64,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"invoice total is invalid for issuance",
	).WithOperation(
		operationInvoiceIssue,
	).WithResource(
		resourceInvoice,
	).WithResourceID(
		invoiceID.String(),
	).WithDetails(
		map[string]any{
			"total_minor": totalMinor,
		},
	)
}

// -------------------------------------------------------------------------
// Payment Allocation
// -------------------------------------------------------------------------

// ErrPaymentAllocationInvalid reports a non-positive allocation from the
// payments domain.
func ErrPaymentAllocationInvalid(
	amountMinor int64,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"payment allocation is invalid",
		map[string]any{
			"amount_minor": fmt.Sprintf(
				"must be positive; received %d",
				amountMinor,
			),
		},
	).WithOperation(
		operationInvoiceAllocatePayment,
	).WithResource(
		resourceInvoice,
	)
}

func ErrCannotAllocatePaymentToDraft(
	invoiceID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"payment cannot be allocated to a draft invoice",
	).WithOperation(
		operationInvoiceAllocatePayment,
	).WithResource(
		resourceInvoice,
	).WithResourceID(
		invoiceID.String(),
	)
}

func ErrCannotAllocatePaymentToVoid(
	invoiceID identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"payment cannot be allocated to a void invoice",
	).WithOperation(
		operationInvoiceAllocatePayment,
	).WithResource(
		resourceInvoice,
	).WithResourceID(
		invoiceID.String(),
	)
}

// -------------------------------------------------------------------------
// Line Item Retrieval
// -------------------------------------------------------------------------

func ErrLineItemNotFound(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.NotFound(
		resourceLineItem,
		id.String(),
	).WithOperation(
		operationLineItemGet,
	)
}

func ErrLineItemPropertyMismatch() *apperrors.AppError {
	return apperrors.NotFound(
		resourceLineItem,
		"",
	).WithOperation(
		operationLineItemGet,
	)
}

func ErrLineItemInvoiceMismatch() *apperrors.AppError {
	return apperrors.NotFound(
		resourceLineItem,
		"",
	).WithOperation(
		operationLineItemGet,
	)
}

func ErrLineItemDeleted(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"invoice line item has been deleted",
	).WithOperation(
		operationLineItemUpdate,
	).WithResource(
		resourceLineItem,
	).WithResourceID(
		id.String(),
	)
}

// -------------------------------------------------------------------------
// Line Item Validation
// -------------------------------------------------------------------------

func ErrInvalidLineType(
	lineType LineType,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"invoice line item contains invalid fields",
		map[string]any{
			"line_type": fmt.Sprintf(
				"%q is not a supported invoice line type",
				lineType,
			),
		},
	).WithOperation(
		operationLineItemCreate,
	).WithResource(
		resourceLineItem,
	)
}

func ErrInvalidQuantity(
	quantity string,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"invoice line item contains invalid fields",
		map[string]any{
			"quantity": fmt.Sprintf(
				"%q is not a valid positive decimal quantity",
				NormalizeQuantity(quantity),
			),
		},
	).WithOperation(
		operationLineItemCreate,
	).WithResource(
		resourceLineItem,
	)
}

func ErrLineDiscountExceedsAmount(
	amountMinor int64,
	discountMinor int64,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"line-item discount cannot exceed line amount",
	).WithOperation(
		operationLineItemCreate,
	).WithResource(
		resourceLineItem,
	).WithDetails(
		map[string]any{
			"amount_minor": amountMinor,

			"discount_minor": discountMinor,
		},
	)
}

func ErrLineSourceIncomplete() *apperrors.AppError {
	return apperrors.ValidationFailed(
		"invoice line item contains invalid fields",
		map[string]any{
			"source": "source_type and source_id must be supplied together",
		},
	).WithOperation(
		operationLineItemCreate,
	).WithResource(
		resourceLineItem,
	)
}

// -------------------------------------------------------------------------
// Adjustment Retrieval
// -------------------------------------------------------------------------

func ErrAdjustmentNotFound(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.NotFound(
		resourceAdjustment,
		id.String(),
	).WithOperation(
		operationAdjustmentGet,
	)
}

func ErrAdjustmentPropertyMismatch() *apperrors.AppError {
	return apperrors.NotFound(
		resourceAdjustment,
		"",
	).WithOperation(
		operationAdjustmentGet,
	)
}

func ErrAdjustmentInvoiceMismatch() *apperrors.AppError {
	return apperrors.NotFound(
		resourceAdjustment,
		"",
	).WithOperation(
		operationAdjustmentGet,
	)
}

func ErrAdjustmentDeleted(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"invoice adjustment has been deleted",
	).WithOperation(
		operationAdjustmentDelete,
	).WithResource(
		resourceAdjustment,
	).WithResourceID(
		id.String(),
	)
}

// -------------------------------------------------------------------------
// Adjustment Validation
// -------------------------------------------------------------------------

func ErrInvalidAdjustmentType(
	adjustmentType AdjustmentType,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"invoice adjustment contains invalid fields",
		map[string]any{
			"adjustment_type": fmt.Sprintf(
				"%q is not a supported adjustment type",
				adjustmentType,
			),
		},
	).WithOperation(
		operationAdjustmentCreate,
	).WithResource(
		resourceAdjustment,
	)
}

func ErrAdjustmentAmountInvalid(
	amountMinor int64,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"invoice adjustment contains invalid fields",
		map[string]any{
			"amount_minor": fmt.Sprintf(
				"must be greater than zero; received %d",
				amountMinor,
			),
		},
	).WithOperation(
		operationAdjustmentCreate,
	).WithResource(
		resourceAdjustment,
	)
}

// -------------------------------------------------------------------------
// Persistence
// -------------------------------------------------------------------------

func ErrInvoicePersistence(
	operation string,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operation,
	).WithResource(
		resourceInvoice,
	)
}

func ErrLineItemPersistence(
	operation string,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operation,
	).WithResource(
		resourceLineItem,
	)
}

func ErrAdjustmentPersistence(
	operation string,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operation,
	).WithResource(
		resourceAdjustment,
	)
}

// -------------------------------------------------------------------------
// Convenience Persistence Errors
// -------------------------------------------------------------------------

func ErrInvoiceCreatePersistence(
	err error,
) *apperrors.AppError {
	return ErrInvoicePersistence(
		operationInvoiceCreate,
		err,
	)
}

func ErrInvoiceGetPersistence(
	err error,
) *apperrors.AppError {
	return ErrInvoicePersistence(
		operationInvoiceGet,
		err,
	)
}

func ErrInvoiceListPersistence(
	err error,
) *apperrors.AppError {
	return ErrInvoicePersistence(
		operationInvoiceList,
		err,
	)
}

func ErrInvoiceUpdatePersistence(
	err error,
) *apperrors.AppError {
	return ErrInvoicePersistence(
		operationInvoiceUpdate,
		err,
	)
}

func ErrLineItemCreatePersistence(
	err error,
) *apperrors.AppError {
	return ErrLineItemPersistence(
		operationLineItemCreate,
		err,
	)
}

func ErrLineItemGetPersistence(
	err error,
) *apperrors.AppError {
	return ErrLineItemPersistence(
		operationLineItemGet,
		err,
	)
}

func ErrLineItemListPersistence(
	err error,
) *apperrors.AppError {
	return ErrLineItemPersistence(
		operationLineItemList,
		err,
	)
}

func ErrLineItemUpdatePersistence(
	err error,
) *apperrors.AppError {
	return ErrLineItemPersistence(
		operationLineItemUpdate,
		err,
	)
}

func ErrAdjustmentCreatePersistence(
	err error,
) *apperrors.AppError {
	return ErrAdjustmentPersistence(
		operationAdjustmentCreate,
		err,
	)
}

func ErrAdjustmentGetPersistence(
	err error,
) *apperrors.AppError {
	return ErrAdjustmentPersistence(
		operationAdjustmentGet,
		err,
	)
}

func ErrAdjustmentListPersistence(
	err error,
) *apperrors.AppError {
	return ErrAdjustmentPersistence(
		operationAdjustmentList,
		err,
	)
}
