package billing

import (
	"context"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

// Repository defines persistence operations required by the billing domain.
//
// Every method accepts database.Querier so multi-step billing operations can
// execute against either the database pool or an existing transaction.
type Repository interface {
	// ---------------------------------------------------------------------
	// Invoice Creation
	// ---------------------------------------------------------------------

	CreateInvoice(
		ctx context.Context,
		db database.Querier,
		invoice *Invoice,
	) error

	// ExistsInvoiceNumber reports whether the property already has a
	// non-deleted invoice with the supplied invoice number.
	ExistsInvoiceNumber(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		number string,
		excludeInvoiceID *identifiers.ID,
	) (bool, error)

	// ---------------------------------------------------------------------
	// Invoice Retrieval
	// ---------------------------------------------------------------------

	GetInvoiceByID(
		ctx context.Context,
		db database.Querier,
		invoiceID identifiers.ID,
	) (*Invoice, error)

	GetInvoiceByPropertyAndID(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		invoiceID identifiers.ID,
	) (*Invoice, error)

	// GetInvoiceForUpdate retrieves and locks one invoice for a billing
	// lifecycle or structural mutation.
	//
	// PostgreSQL implementations should use a row-level lock such as:
	//
	//	SELECT ... FOR UPDATE
	GetInvoiceForUpdate(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		invoiceID identifiers.ID,
	) (*Invoice, error)

	// ---------------------------------------------------------------------
	// Invoice Listing
	// ---------------------------------------------------------------------

	ListInvoices(
		ctx context.Context,
		db database.Querier,
		filter InvoiceListFilter,
		page pagination.Params,
	) ([]Invoice, int64, error)

	// ---------------------------------------------------------------------
	// Invoice Metadata
	// ---------------------------------------------------------------------

	// UpdateInvoice changes mutable administrative metadata.
	//
	// Lifecycle fields and monetary totals use dedicated operations.
	UpdateInvoice(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		invoiceID identifiers.ID,
		input UpdateInvoice,
		updatedAt time.Time,
	) error

	// ---------------------------------------------------------------------
	// Invoice Totals
	// ---------------------------------------------------------------------

	// UpdateInvoiceTotals persists authoritative calculated invoice totals.
	//
	// The caller should hold the invoice row lock while recalculating totals
	// from its line items and adjustments.
	UpdateInvoiceTotals(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		invoiceID identifiers.ID,
		totals Totals,
		updatedAt time.Time,
	) error

	// ---------------------------------------------------------------------
	// Invoice Lifecycle
	// ---------------------------------------------------------------------

	// IssueInvoice performs:
	//
	//	DRAFT -> ISSUED
	//
	// and records issued_at.
	IssueInvoice(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		invoiceID identifiers.ID,
		input IssueInvoiceInput,
		issuedAt time.Time,
	) error

	// VoidInvoice transitions an eligible invoice to VOID.
	VoidInvoice(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		invoiceID identifiers.ID,
		input VoidInvoiceInput,
		voidedAt time.Time,
	) error

	// SoftDeleteInvoice marks an invoice administratively deleted.
	SoftDeleteInvoice(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		invoiceID identifiers.ID,
		deletedAt time.Time,
	) error

	// ---------------------------------------------------------------------
	// Payment Projection
	// ---------------------------------------------------------------------

	// AllocatePayment increments the invoice's paid amount and updates its
	// balance/status projection.
	//
	// The payments domain remains responsible for the underlying payment,
	// provider transaction, refund, and settlement records.
	//
	// The caller must lock the invoice and validate that the resulting paid
	// amount does not exceed total_minor.
	AllocatePayment(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		invoiceID identifiers.ID,
		allocation PaymentAllocation,
		status InvoiceStatus,
		newPaidMinor int64,
		newBalanceMinor int64,
		updatedAt time.Time,
	) error

	// ---------------------------------------------------------------------
	// Line Item Creation
	// ---------------------------------------------------------------------

	CreateLineItem(
		ctx context.Context,
		db database.Querier,
		item *LineItem,
	) error

	// ---------------------------------------------------------------------
	// Line Item Retrieval
	// ---------------------------------------------------------------------

	GetLineItemByID(
		ctx context.Context,
		db database.Querier,
		lineItemID identifiers.ID,
	) (*LineItem, error)

	GetLineItemByInvoiceAndID(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		invoiceID identifiers.ID,
		lineItemID identifiers.ID,
	) (*LineItem, error)

	// ---------------------------------------------------------------------
	// Line Item Listing
	// ---------------------------------------------------------------------

	ListLineItems(
		ctx context.Context,
		db database.Querier,
		filter LineItemListFilter,
		page pagination.Params,
	) ([]LineItem, int64, error)

	// ListAllLineItems returns every non-deleted line item required for
	// authoritative invoice-total recalculation.
	//
	// This method intentionally does not paginate.
	ListAllLineItems(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		invoiceID identifiers.ID,
	) ([]LineItem, error)

	// ---------------------------------------------------------------------
	// Line Item Mutation
	// ---------------------------------------------------------------------

	UpdateLineItem(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		invoiceID identifiers.ID,
		lineItemID identifiers.ID,
		input UpdateLineItem,
		updatedAt time.Time,
	) error

	SoftDeleteLineItem(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		invoiceID identifiers.ID,
		lineItemID identifiers.ID,
		deletedAt time.Time,
	) error

	// ---------------------------------------------------------------------
	// Adjustment Creation
	// ---------------------------------------------------------------------

	CreateAdjustment(
		ctx context.Context,
		db database.Querier,
		adjustment *Adjustment,
	) error

	// ---------------------------------------------------------------------
	// Adjustment Retrieval
	// ---------------------------------------------------------------------

	GetAdjustmentByID(
		ctx context.Context,
		db database.Querier,
		adjustmentID identifiers.ID,
	) (*Adjustment, error)

	GetAdjustmentByInvoiceAndID(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		invoiceID identifiers.ID,
		adjustmentID identifiers.ID,
	) (*Adjustment, error)

	// ---------------------------------------------------------------------
	// Adjustment Listing
	// ---------------------------------------------------------------------

	ListAdjustments(
		ctx context.Context,
		db database.Querier,
		filter AdjustmentListFilter,
		page pagination.Params,
	) ([]Adjustment, int64, error)

	// ListAllAdjustments returns all non-deleted invoice adjustments used for
	// authoritative total calculation.
	ListAllAdjustments(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		invoiceID identifiers.ID,
	) ([]Adjustment, error)

	// ---------------------------------------------------------------------
	// Adjustment Mutation
	// ---------------------------------------------------------------------

	// Adjustments are append-oriented billing records. They are not updated
	// in place. Administrative removal uses soft deletion.
	SoftDeleteAdjustment(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		invoiceID identifiers.ID,
		adjustmentID identifiers.ID,
		deletedAt time.Time,
	) error
}
