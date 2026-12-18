package billing

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

const (
	billingSQLStateUniqueViolation     = "23505"
	billingSQLStateForeignKeyViolation = "23503"

	constraintInvoiceNumberUnique = "invoices_property_number_uidx"

	constraintLineItemInvoiceProperty = "invoice_line_items_invoice_property_fk"

	constraintAdjustmentInvoiceProperty = "invoice_adjustments_invoice_property_fk"

	operationInvoiceNumberExists = "billing.invoice.number_exists"

	operationInvoiceLock = "billing.invoice.lock"
)

const invoiceColumns = `
	id,
	property_id,
	reservation_id,
	stay_id,
	guest_id,
	invoice_number,
	status,
	currency,
	subtotal_minor,
	discount_minor,
	tax_minor,
	total_minor,
	paid_minor,
	balance_minor,
	notes,
	issued_at,
	due_at,
	voided_at,
	created_at,
	updated_at,
	deleted_at
`

const lineItemColumns = `
	id,
	invoice_id,
	property_id,
	line_type,
	description,
	quantity::text,
	unit_amount_minor,
	amount_minor,
	discount_minor,
	tax_minor,
	total_minor,
	source_type,
	source_id,
	service_date,
	created_at,
	updated_at,
	deleted_at
`

const adjustmentColumns = `
	id,
	invoice_id,
	property_id,
	adjustment_type,
	amount_minor,
	reason,
	created_at,
	deleted_at
`

// PostgresRepository implements Repository with PostgreSQL and pgx.
type PostgresRepository struct{}

// NewPostgresRepository creates the PostgreSQL billing repository.
func NewPostgresRepository() *PostgresRepository {
	return &PostgresRepository{}
}

var _ Repository = (*PostgresRepository)(nil)

// -------------------------------------------------------------------------
// Invoice Creation
// -------------------------------------------------------------------------

func (r *PostgresRepository) CreateInvoice(
	ctx context.Context,
	db database.Querier,
	invoice *Invoice,
) error {
	if invoice == nil {
		return ErrInvoiceCreatePersistence(
			errors.New("invoice must not be nil"),
		)
	}

	const query = `
		INSERT INTO invoices (
			id,
			property_id,
			reservation_id,
			stay_id,
			guest_id,
			invoice_number,
			status,
			currency,
			subtotal_minor,
			discount_minor,
			tax_minor,
			total_minor,
			paid_minor,
			balance_minor,
			notes,
			issued_at,
			due_at,
			voided_at,
			created_at,
			updated_at,
			deleted_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $12, $13, $14,
			$15, $16, $17, $18, $19, $20, $21
		)
	`

	_, err := db.Exec(
		ctx,
		query,
		invoice.ID.String(),
		invoice.PropertyID.String(),
		billingOptionalIdentifier(
			invoice.ReservationID,
		),
		billingOptionalIdentifier(
			invoice.StayID,
		),
		billingOptionalIdentifier(
			invoice.GuestID,
		),
		NormalizeInvoiceNumber(
			invoice.Number,
		),
		invoice.Status.String(),
		NormalizeCurrency(
			invoice.Currency,
		),
		invoice.SubtotalMinor,
		invoice.DiscountMinor,
		invoice.TaxMinor,
		invoice.TotalMinor,
		invoice.PaidMinor,
		invoice.BalanceMinor,
		billingOptionalString(
			invoice.Notes,
		),
		invoice.IssuedAt,
		invoice.DueAt,
		invoice.VoidedAt,
		invoice.CreatedAt,
		invoice.UpdatedAt,
		invoice.DeletedAt,
	)
	if err != nil {
		return translateInvoiceWriteError(
			err,
			invoice.PropertyID,
			invoice.Number,
			operationInvoiceCreate,
		)
	}

	return nil
}

func (r *PostgresRepository) ExistsInvoiceNumber(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	number string,
	excludeInvoiceID *identifiers.ID,
) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM invoices
			WHERE property_id = $1
			  AND invoice_number = $2
			  AND deleted_at IS NULL
	`

	args := []any{
		propertyID.String(),
		NormalizeInvoiceNumber(number),
	}

	if excludeInvoiceID != nil {
		query += " AND id <> $3"

		args = append(
			args,
			excludeInvoiceID.String(),
		)
	}

	query += ")"

	var exists bool

	if err := db.QueryRow(
		ctx,
		query,
		args...,
	).Scan(&exists); err != nil {
		return false, ErrInvoicePersistence(
			operationInvoiceNumberExists,
			err,
		)
	}

	return exists, nil
}

// -------------------------------------------------------------------------
// Invoice Retrieval
// -------------------------------------------------------------------------

func (r *PostgresRepository) GetInvoiceByID(
	ctx context.Context,
	db database.Querier,
	invoiceID identifiers.ID,
) (*Invoice, error) {
	query := `
		SELECT
			` + invoiceColumns + `
		FROM invoices
		WHERE id = $1
	`

	invoice, err := scanInvoice(
		db.QueryRow(
			ctx,
			query,
			invoiceID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInvoiceNotFound(
				invoiceID,
			)
		}

		return nil, ErrInvoiceGetPersistence(err)
	}

	return invoice, nil
}

func (r *PostgresRepository) GetInvoiceByPropertyAndID(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
) (*Invoice, error) {
	query := `
		SELECT
			` + invoiceColumns + `
		FROM invoices
		WHERE property_id = $1
		  AND id = $2
	`

	invoice, err := scanInvoice(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			invoiceID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInvoicePropertyMismatch()
		}

		return nil, ErrInvoiceGetPersistence(err)
	}

	return invoice, nil
}

func (r *PostgresRepository) GetInvoiceForUpdate(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
) (*Invoice, error) {
	query := `
		SELECT
			` + invoiceColumns + `
		FROM invoices
		WHERE property_id = $1
		  AND id = $2
		FOR UPDATE
	`

	invoice, err := scanInvoice(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			invoiceID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInvoicePropertyMismatch()
		}

		return nil, ErrInvoicePersistence(
			operationInvoiceLock,
			err,
		)
	}

	return invoice, nil
}

// -------------------------------------------------------------------------
// Invoice Listing
// -------------------------------------------------------------------------

func (r *PostgresRepository) ListInvoices(
	ctx context.Context,
	db database.Querier,
	filter InvoiceListFilter,
	page pagination.Params,
) ([]Invoice, int64, error) {
	where, args := buildInvoiceWhere(filter)

	countQuery := `
		SELECT COUNT(*)
		FROM invoices
	` + where

	var total int64

	if err := db.QueryRow(
		ctx,
		countQuery,
		args...,
	).Scan(&total); err != nil {
		return nil, 0,
			ErrInvoiceListPersistence(err)
	}

	if total == 0 {
		return []Invoice{}, 0, nil
	}

	query := fmt.Sprintf(
		`
			SELECT
				%s
			FROM invoices
			%s
			ORDER BY
				created_at DESC,
				id DESC
			LIMIT $%d
			OFFSET $%d
		`,
		invoiceColumns,
		where,
		len(args)+1,
		len(args)+2,
	)

	queryArgs := append(
		append([]any(nil), args...),
		page.Limit(),
		page.Offset(),
	)

	rows, err := db.Query(
		ctx,
		query,
		queryArgs...,
	)
	if err != nil {
		return nil, 0,
			ErrInvoiceListPersistence(err)
	}
	defer rows.Close()

	invoices := make(
		[]Invoice,
		0,
		page.Limit(),
	)

	for rows.Next() {
		invoice, scanErr := scanInvoice(rows)
		if scanErr != nil {
			return nil, 0,
				ErrInvoiceListPersistence(
					scanErr,
				)
		}

		invoices = append(
			invoices,
			*invoice,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, 0,
			ErrInvoiceListPersistence(err)
	}

	return invoices, total, nil
}

// -------------------------------------------------------------------------
// Invoice Metadata / Totals
// -------------------------------------------------------------------------

func (r *PostgresRepository) UpdateInvoice(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
	input UpdateInvoice,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE invoices
		SET
			guest_id = $3,
			notes = $4,
			due_at = $5,
			updated_at = $6
		WHERE property_id = $1
		  AND id = $2
		  AND status IN (
			'DRAFT',
			'ISSUED',
			'PARTIALLY_PAID'
		  )
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		invoiceID.String(),
		billingOptionalIdentifier(
			input.GuestID,
		),
		billingOptionalString(
			input.Notes,
		),
		input.DueAt,
		updatedAt,
	)
	if err != nil {
		return ErrInvoiceUpdatePersistence(err)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	return r.invoiceMutationStateError(
		ctx,
		db,
		propertyID,
		invoiceID,
		InvoiceStatusDraft,
	)
}

func (r *PostgresRepository) UpdateInvoiceTotals(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
	totals Totals,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE invoices
		SET
			subtotal_minor = $3,
			discount_minor = $4,
			tax_minor = $5,
			total_minor = $6,
			paid_minor = $7,
			balance_minor = $8,
			updated_at = $9
		WHERE property_id = $1
		  AND id = $2
		  AND status = 'DRAFT'
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		invoiceID.String(),
		totals.SubtotalMinor,
		totals.DiscountMinor,
		totals.TaxMinor,
		totals.TotalMinor,
		totals.PaidMinor,
		totals.BalanceMinor,
		updatedAt,
	)
	if err != nil {
		return ErrInvoicePersistence(
			operationInvoiceRecalculate,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	return r.invoiceMutationStateError(
		ctx,
		db,
		propertyID,
		invoiceID,
		InvoiceStatusDraft,
	)
}

// -------------------------------------------------------------------------
// Invoice Lifecycle
// -------------------------------------------------------------------------

func (r *PostgresRepository) IssueInvoice(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
	input IssueInvoiceInput,
	issuedAt time.Time,
) error {
	const query = `
		UPDATE invoices
		SET
			status = 'ISSUED',
			notes = COALESCE($3, notes),
			issued_at = $4,
			due_at = $5,
			voided_at = NULL,
			updated_at = $4
		WHERE property_id = $1
		  AND id = $2
		  AND status = 'DRAFT'
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		invoiceID.String(),
		billingOptionalString(input.Notes),
		issuedAt,
		input.DueAt,
	)
	if err != nil {
		return ErrInvoicePersistence(
			operationInvoiceIssue,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	invoice, err := r.GetInvoiceByPropertyAndID(
		ctx,
		db,
		propertyID,
		invoiceID,
	)
	if err != nil {
		return err
	}

	if invoice.IsDeleted() {
		return ErrInvoiceDeleted(invoiceID)
	}

	if invoice.Status != InvoiceStatusDraft {
		return ErrInvoiceAlreadyIssued(invoiceID)
	}

	return ErrInvalidInvoiceTransition(
		invoice.Status,
		InvoiceStatusIssued,
	)
}

func (r *PostgresRepository) VoidInvoice(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
	input VoidInvoiceInput,
	voidedAt time.Time,
) error {
	const query = `
		UPDATE invoices
		SET
			status = 'VOID',
			notes = COALESCE($3, notes),
			voided_at = $4,
			updated_at = $4
		WHERE property_id = $1
		  AND id = $2
		  AND status IN (
			'DRAFT',
			'ISSUED'
		  )
		  AND paid_minor = 0
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		invoiceID.String(),
		billingOptionalString(input.Reason),
		voidedAt,
	)
	if err != nil {
		return ErrInvoicePersistence(
			operationInvoiceVoid,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	invoice, err := r.GetInvoiceByPropertyAndID(
		ctx,
		db,
		propertyID,
		invoiceID,
	)
	if err != nil {
		return err
	}

	if invoice.IsDeleted() {
		return ErrInvoiceDeleted(invoiceID)
	}

	switch invoice.Status {
	case InvoiceStatusVoid:
		return ErrInvoiceAlreadyVoid(invoiceID)

	case InvoiceStatusPaid,
		InvoiceStatusPartiallyPaid:
		return ErrInvoiceCannotVoidPaid(
			invoiceID,
		)

	default:
		return ErrInvalidInvoiceTransition(
			invoice.Status,
			InvoiceStatusVoid,
		)
	}
}

func (r *PostgresRepository) SoftDeleteInvoice(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
	deletedAt time.Time,
) error {
	const query = `
		UPDATE invoices
		SET
			deleted_at = $3,
			updated_at = $3
		WHERE property_id = $1
		  AND id = $2
		  AND status IN (
			'DRAFT',
			'VOID'
		  )
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		invoiceID.String(),
		deletedAt,
	)
	if err != nil {
		return ErrInvoicePersistence(
			operationInvoiceDelete,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	return r.invoiceMutationStateError(
		ctx,
		db,
		propertyID,
		invoiceID,
		InvoiceStatusVoid,
	)
}

// -------------------------------------------------------------------------
// Payment Projection
// -------------------------------------------------------------------------

func (r *PostgresRepository) AllocatePayment(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
	allocation PaymentAllocation,
	status InvoiceStatus,
	newPaidMinor int64,
	newBalanceMinor int64,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE invoices
		SET
			status = $3,
			paid_minor = $4,
			balance_minor = $5,
			updated_at = $6
		WHERE property_id = $1
		  AND id = $2
		  AND status IN (
			'ISSUED',
			'PARTIALLY_PAID'
		  )
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		invoiceID.String(),
		status.String(),
		newPaidMinor,
		newBalanceMinor,
		updatedAt,
	)
	if err != nil {
		return ErrInvoicePersistence(
			operationInvoiceAllocatePayment,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	invoice, err := r.GetInvoiceByPropertyAndID(
		ctx,
		db,
		propertyID,
		invoiceID,
	)
	if err != nil {
		return err
	}

	if invoice.IsDeleted() {
		return ErrInvoiceDeleted(invoiceID)
	}

	switch invoice.Status {
	case InvoiceStatusDraft:
		return ErrCannotAllocatePaymentToDraft(
			invoiceID,
		)

	case InvoiceStatusVoid:
		return ErrCannotAllocatePaymentToVoid(
			invoiceID,
		)

	case InvoiceStatusPaid:
		return ErrInvoiceAlreadyPaid(invoiceID)

	default:
		return ErrInvalidInvoiceTransition(
			invoice.Status,
			status,
		)
	}
}

// -------------------------------------------------------------------------
// Line Items
// -------------------------------------------------------------------------

func (r *PostgresRepository) CreateLineItem(
	ctx context.Context,
	db database.Querier,
	item *LineItem,
) error {
	if item == nil {
		return ErrLineItemCreatePersistence(
			errors.New("invoice line item must not be nil"),
		)
	}

	const query = `
		INSERT INTO invoice_line_items (
			id,
			invoice_id,
			property_id,
			line_type,
			description,
			quantity,
			unit_amount_minor,
			amount_minor,
			discount_minor,
			tax_minor,
			total_minor,
			source_type,
			source_id,
			service_date,
			created_at,
			updated_at,
			deleted_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6::numeric,
			$7, $8, $9, $10, $11, $12,
			$13, $14, $15, $16, $17
		)
	`

	_, err := db.Exec(
		ctx,
		query,
		item.ID.String(),
		item.InvoiceID.String(),
		item.PropertyID.String(),
		item.Type.String(),
		NormalizeDescription(item.Description),
		NormalizeQuantity(item.Quantity),
		item.UnitAmountMinor,
		item.AmountMinor,
		item.DiscountMinor,
		item.TaxMinor,
		item.TotalMinor,
		billingOptionalString(item.SourceType),
		billingOptionalString(item.SourceID),
		billingOptionalDate(item.ServiceDate),
		item.CreatedAt,
		item.UpdatedAt,
		item.DeletedAt,
	)
	if err != nil {
		return translateLineItemWriteError(err)
	}

	return nil
}

func (r *PostgresRepository) GetLineItemByID(
	ctx context.Context,
	db database.Querier,
	lineItemID identifiers.ID,
) (*LineItem, error) {
	query := `
		SELECT
			` + lineItemColumns + `
		FROM invoice_line_items
		WHERE id = $1
	`

	item, err := scanLineItem(
		db.QueryRow(
			ctx,
			query,
			lineItemID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrLineItemNotFound(
				lineItemID,
			)
		}

		return nil, ErrLineItemGetPersistence(err)
	}

	return item, nil
}

func (r *PostgresRepository) GetLineItemByInvoiceAndID(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
	lineItemID identifiers.ID,
) (*LineItem, error) {
	query := `
		SELECT
			` + lineItemColumns + `
		FROM invoice_line_items
		WHERE property_id = $1
		  AND invoice_id = $2
		  AND id = $3
	`

	item, err := scanLineItem(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			invoiceID.String(),
			lineItemID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil,
				ErrLineItemInvoiceMismatch()
		}

		return nil, ErrLineItemGetPersistence(err)
	}

	return item, nil
}

func (r *PostgresRepository) ListLineItems(
	ctx context.Context,
	db database.Querier,
	filter LineItemListFilter,
	page pagination.Params,
) ([]LineItem, int64, error) {
	where, args := buildLineItemWhere(filter)

	countQuery := `
		SELECT COUNT(*)
		FROM invoice_line_items
	` + where

	var total int64

	if err := db.QueryRow(
		ctx,
		countQuery,
		args...,
	).Scan(&total); err != nil {
		return nil, 0,
			ErrLineItemListPersistence(err)
	}

	if total == 0 {
		return []LineItem{}, 0, nil
	}

	query := fmt.Sprintf(
		`
			SELECT
				%s
			FROM invoice_line_items
			%s
			ORDER BY
				created_at ASC,
				id ASC
			LIMIT $%d
			OFFSET $%d
		`,
		lineItemColumns,
		where,
		len(args)+1,
		len(args)+2,
	)

	queryArgs := append(
		append([]any(nil), args...),
		page.Limit(),
		page.Offset(),
	)

	items, err := queryLineItems(
		ctx,
		db,
		query,
		queryArgs...,
	)
	if err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

func (r *PostgresRepository) ListAllLineItems(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
) ([]LineItem, error) {
	query := `
		SELECT
			` + lineItemColumns + `
		FROM invoice_line_items
		WHERE property_id = $1
		  AND invoice_id = $2
		  AND deleted_at IS NULL
		ORDER BY
			created_at ASC,
			id ASC
	`

	return queryLineItems(
		ctx,
		db,
		query,
		propertyID.String(),
		invoiceID.String(),
	)
}

func (r *PostgresRepository) UpdateLineItem(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
	lineItemID identifiers.ID,
	input UpdateLineItem,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE invoice_line_items
		SET
			line_type = $4,
			description = $5,
			quantity = $6::numeric,
			unit_amount_minor = $7,
			amount_minor = $8,
			discount_minor = $9,
			tax_minor = $10,
			total_minor = $11,
			source_type = $12,
			source_id = $13,
			service_date = $14,
			updated_at = $15
		WHERE property_id = $1
		  AND invoice_id = $2
		  AND id = $3
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		invoiceID.String(),
		lineItemID.String(),
		input.Type.String(),
		NormalizeDescription(input.Description),
		NormalizeQuantity(input.Quantity),
		input.UnitAmountMinor,
		input.AmountMinor,
		input.DiscountMinor,
		input.TaxMinor,
		input.TotalMinor,
		billingOptionalString(input.SourceType),
		billingOptionalString(input.SourceID),
		billingOptionalDate(input.ServiceDate),
		updatedAt,
	)
	if err != nil {
		return translateLineItemWriteError(err)
	}

	if result.RowsAffected() == 0 {
		return ErrLineItemInvoiceMismatch()
	}

	return nil
}

func (r *PostgresRepository) SoftDeleteLineItem(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
	lineItemID identifiers.ID,
	deletedAt time.Time,
) error {
	const query = `
		UPDATE invoice_line_items
		SET
			deleted_at = $4,
			updated_at = $4
		WHERE property_id = $1
		  AND invoice_id = $2
		  AND id = $3
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		invoiceID.String(),
		lineItemID.String(),
		deletedAt,
	)
	if err != nil {
		return ErrLineItemPersistence(
			operationLineItemDelete,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrLineItemInvoiceMismatch()
	}

	return nil
}

// -------------------------------------------------------------------------
// Adjustments
// -------------------------------------------------------------------------

func (r *PostgresRepository) CreateAdjustment(
	ctx context.Context,
	db database.Querier,
	adjustment *Adjustment,
) error {
	if adjustment == nil {
		return ErrAdjustmentCreatePersistence(
			errors.New("invoice adjustment must not be nil"),
		)
	}

	const query = `
		INSERT INTO invoice_adjustments (
			id,
			invoice_id,
			property_id,
			adjustment_type,
			amount_minor,
			reason,
			created_at,
			deleted_at
		)
		VALUES (
			$1, $2, $3, $4,
			$5, $6, $7, $8
		)
	`

	_, err := db.Exec(
		ctx,
		query,
		adjustment.ID.String(),
		adjustment.InvoiceID.String(),
		adjustment.PropertyID.String(),
		adjustment.Type.String(),
		adjustment.AmountMinor,
		NormalizeReason(adjustment.Reason),
		adjustment.CreatedAt,
		adjustment.DeletedAt,
	)
	if err != nil {
		return translateAdjustmentWriteError(err)
	}

	return nil
}

func (r *PostgresRepository) GetAdjustmentByID(
	ctx context.Context,
	db database.Querier,
	adjustmentID identifiers.ID,
) (*Adjustment, error) {
	query := `
		SELECT
			` + adjustmentColumns + `
		FROM invoice_adjustments
		WHERE id = $1
	`

	adjustment, err := scanAdjustment(
		db.QueryRow(
			ctx,
			query,
			adjustmentID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAdjustmentNotFound(
				adjustmentID,
			)
		}

		return nil, ErrAdjustmentGetPersistence(
			err,
		)
	}

	return adjustment, nil
}

func (r *PostgresRepository) GetAdjustmentByInvoiceAndID(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
	adjustmentID identifiers.ID,
) (*Adjustment, error) {
	query := `
		SELECT
			` + adjustmentColumns + `
		FROM invoice_adjustments
		WHERE property_id = $1
		  AND invoice_id = $2
		  AND id = $3
	`

	adjustment, err := scanAdjustment(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			invoiceID.String(),
			adjustmentID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil,
				ErrAdjustmentInvoiceMismatch()
		}

		return nil, ErrAdjustmentGetPersistence(
			err,
		)
	}

	return adjustment, nil
}

func (r *PostgresRepository) ListAdjustments(
	ctx context.Context,
	db database.Querier,
	filter AdjustmentListFilter,
	page pagination.Params,
) ([]Adjustment, int64, error) {
	where, args := buildAdjustmentWhere(filter)

	countQuery := `
		SELECT COUNT(*)
		FROM invoice_adjustments
	` + where

	var total int64

	if err := db.QueryRow(
		ctx,
		countQuery,
		args...,
	).Scan(&total); err != nil {
		return nil, 0,
			ErrAdjustmentListPersistence(err)
	}

	if total == 0 {
		return []Adjustment{}, 0, nil
	}

	query := fmt.Sprintf(
		`
			SELECT
				%s
			FROM invoice_adjustments
			%s
			ORDER BY
				created_at ASC,
				id ASC
			LIMIT $%d
			OFFSET $%d
		`,
		adjustmentColumns,
		where,
		len(args)+1,
		len(args)+2,
	)

	queryArgs := append(
		append([]any(nil), args...),
		page.Limit(),
		page.Offset(),
	)

	adjustments, err := queryAdjustments(
		ctx,
		db,
		query,
		queryArgs...,
	)
	if err != nil {
		return nil, 0, err
	}

	return adjustments, total, nil
}

func (r *PostgresRepository) ListAllAdjustments(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
) ([]Adjustment, error) {
	query := `
		SELECT
			` + adjustmentColumns + `
		FROM invoice_adjustments
		WHERE property_id = $1
		  AND invoice_id = $2
		  AND deleted_at IS NULL
		ORDER BY
			created_at ASC,
			id ASC
	`

	return queryAdjustments(
		ctx,
		db,
		query,
		propertyID.String(),
		invoiceID.String(),
	)
}

func (r *PostgresRepository) SoftDeleteAdjustment(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
	adjustmentID identifiers.ID,
	deletedAt time.Time,
) error {
	const query = `
		UPDATE invoice_adjustments
		SET
			deleted_at = $4
		WHERE property_id = $1
		  AND invoice_id = $2
		  AND id = $3
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		invoiceID.String(),
		adjustmentID.String(),
		deletedAt,
	)
	if err != nil {
		return ErrAdjustmentPersistence(
			operationAdjustmentDelete,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrAdjustmentInvoiceMismatch()
	}

	return nil
}

// -------------------------------------------------------------------------
// Query Builders
// -------------------------------------------------------------------------

func buildInvoiceWhere(
	filter InvoiceListFilter,
) (string, []any) {
	conditions := make([]string, 0, 10)
	args := make([]any, 0, 8)

	add := func(value any) string {
		args = append(args, value)

		return fmt.Sprintf(
			"$%d",
			len(args),
		)
	}

	if !filter.PropertyID.IsZero() {
		conditions = append(
			conditions,
			"property_id = "+
				add(filter.PropertyID.String()),
		)
	}

	if !filter.IncludeDeleted {
		conditions = append(
			conditions,
			"deleted_at IS NULL",
		)
	}

	if filter.ReservationID != nil {
		conditions = append(
			conditions,
			"reservation_id = "+
				add(filter.ReservationID.String()),
		)
	}

	if filter.StayID != nil {
		conditions = append(
			conditions,
			"stay_id = "+
				add(filter.StayID.String()),
		)
	}

	if filter.GuestID != nil {
		conditions = append(
			conditions,
			"guest_id = "+
				add(filter.GuestID.String()),
		)
	}

	if filter.Status != nil {
		conditions = append(
			conditions,
			"status = "+
				add(filter.Status.String()),
		)
	}

	if filter.Currency != nil {
		conditions = append(
			conditions,
			"currency = "+
				add(
					NormalizeCurrency(
						*filter.Currency,
					),
				),
		)
	}

	if filter.OutstandingOnly {
		conditions = append(
			conditions,
			"balance_minor > 0",
			"status IN ('ISSUED', 'PARTIALLY_PAID')",
		)
	}

	return billingWhere(
		conditions,
		args,
	)
}

func buildLineItemWhere(
	filter LineItemListFilter,
) (string, []any) {
	conditions := []string{
		"property_id = $1",
		"invoice_id = $2",
	}

	args := []any{
		filter.PropertyID.String(),
		filter.InvoiceID.String(),
	}

	if !filter.IncludeDeleted {
		conditions = append(
			conditions,
			"deleted_at IS NULL",
		)
	}

	if filter.Type != nil {
		args = append(
			args,
			filter.Type.String(),
		)

		conditions = append(
			conditions,
			fmt.Sprintf(
				"line_type = $%d",
				len(args),
			),
		)
	}

	return billingWhere(
		conditions,
		args,
	)
}

func buildAdjustmentWhere(
	filter AdjustmentListFilter,
) (string, []any) {
	conditions := []string{
		"property_id = $1",
		"invoice_id = $2",
	}

	args := []any{
		filter.PropertyID.String(),
		filter.InvoiceID.String(),
	}

	if !filter.IncludeDeleted {
		conditions = append(
			conditions,
			"deleted_at IS NULL",
		)
	}

	if filter.Type != nil {
		args = append(
			args,
			filter.Type.String(),
		)

		conditions = append(
			conditions,
			fmt.Sprintf(
				"adjustment_type = $%d",
				len(args),
			),
		)
	}

	return billingWhere(
		conditions,
		args,
	)
}

func billingWhere(
	conditions []string,
	args []any,
) (string, []any) {
	if len(conditions) == 0 {
		return "", args
	}

	return "WHERE " + strings.Join(
		conditions,
		" AND ",
	), args
}

// -------------------------------------------------------------------------
// Collection Queries
// -------------------------------------------------------------------------

func queryLineItems(
	ctx context.Context,
	db database.Querier,
	query string,
	args ...any,
) ([]LineItem, error) {
	rows, err := db.Query(ctx, query, args...)
	if err != nil {
		return nil, ErrLineItemListPersistence(
			err,
		)
	}
	defer rows.Close()

	items := make([]LineItem, 0)

	for rows.Next() {
		item, scanErr := scanLineItem(rows)
		if scanErr != nil {
			return nil, ErrLineItemListPersistence(
				scanErr,
			)
		}

		items = append(items, *item)
	}

	if err := rows.Err(); err != nil {
		return nil, ErrLineItemListPersistence(
			err,
		)
	}

	return items, nil
}

func queryAdjustments(
	ctx context.Context,
	db database.Querier,
	query string,
	args ...any,
) ([]Adjustment, error) {
	rows, err := db.Query(ctx, query, args...)
	if err != nil {
		return nil,
			ErrAdjustmentListPersistence(err)
	}
	defer rows.Close()

	adjustments := make([]Adjustment, 0)

	for rows.Next() {
		adjustment, scanErr :=
			scanAdjustment(rows)
		if scanErr != nil {
			return nil,
				ErrAdjustmentListPersistence(
					scanErr,
				)
		}

		adjustments = append(
			adjustments,
			*adjustment,
		)
	}

	if err := rows.Err(); err != nil {
		return nil,
			ErrAdjustmentListPersistence(err)
	}

	return adjustments, nil
}

// -------------------------------------------------------------------------
// Scanners
// -------------------------------------------------------------------------

func scanInvoice(
	row pgx.Row,
) (*Invoice, error) {
	var invoice Invoice

	var id string
	var propertyID string

	var reservationID *string
	var stayID *string
	var guestID *string

	var status string

	if err := row.Scan(
		&id,
		&propertyID,
		&reservationID,
		&stayID,
		&guestID,
		&invoice.Number,
		&status,
		&invoice.Currency,
		&invoice.SubtotalMinor,
		&invoice.DiscountMinor,
		&invoice.TaxMinor,
		&invoice.TotalMinor,
		&invoice.PaidMinor,
		&invoice.BalanceMinor,
		&invoice.Notes,
		&invoice.IssuedAt,
		&invoice.DueAt,
		&invoice.VoidedAt,
		&invoice.CreatedAt,
		&invoice.UpdatedAt,
		&invoice.DeletedAt,
	); err != nil {
		return nil, err
	}

	parsedID, err := billingParseID(
		id,
		"invoice",
	)
	if err != nil {
		return nil, err
	}

	parsedPropertyID, err := billingParseID(
		propertyID,
		"property",
	)
	if err != nil {
		return nil, err
	}

	parsedReservationID, err :=
		billingParseOptionalID(
			reservationID,
			"reservation",
		)
	if err != nil {
		return nil, err
	}

	parsedStayID, err :=
		billingParseOptionalID(
			stayID,
			"stay",
		)
	if err != nil {
		return nil, err
	}

	parsedGuestID, err :=
		billingParseOptionalID(
			guestID,
			"guest",
		)
	if err != nil {
		return nil, err
	}

	parsedStatus := ParseInvoiceStatus(status)
	if !parsedStatus.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored invoice status %q",
			status,
		)
	}

	invoice.ID = parsedID
	invoice.PropertyID = parsedPropertyID
	invoice.ReservationID = parsedReservationID
	invoice.StayID = parsedStayID
	invoice.GuestID = parsedGuestID

	invoice.Number =
		NormalizeInvoiceNumber(
			invoice.Number,
		)

	invoice.Status = parsedStatus

	invoice.Currency =
		NormalizeCurrency(
			invoice.Currency,
		)

	invoice.Notes =
		NormalizeOptionalString(
			invoice.Notes,
		)

	return &invoice, nil
}

func scanLineItem(
	row pgx.Row,
) (*LineItem, error) {
	var item LineItem

	var id string
	var invoiceID string
	var propertyID string

	var lineType string

	var serviceDate *time.Time

	if err := row.Scan(
		&id,
		&invoiceID,
		&propertyID,
		&lineType,
		&item.Description,
		&item.Quantity,
		&item.UnitAmountMinor,
		&item.AmountMinor,
		&item.DiscountMinor,
		&item.TaxMinor,
		&item.TotalMinor,
		&item.SourceType,
		&item.SourceID,
		&serviceDate,
		&item.CreatedAt,
		&item.UpdatedAt,
		&item.DeletedAt,
	); err != nil {
		return nil, err
	}

	parsedID, err := billingParseID(
		id,
		"line item",
	)
	if err != nil {
		return nil, err
	}

	parsedInvoiceID, err := billingParseID(
		invoiceID,
		"invoice",
	)
	if err != nil {
		return nil, err
	}

	parsedPropertyID, err := billingParseID(
		propertyID,
		"property",
	)
	if err != nil {
		return nil, err
	}

	parsedType := ParseLineType(lineType)
	if !parsedType.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored invoice line type %q",
			lineType,
		)
	}

	item.ID = parsedID
	item.InvoiceID = parsedInvoiceID
	item.PropertyID = parsedPropertyID
	item.Type = parsedType

	item.Description =
		NormalizeDescription(
			item.Description,
		)

	item.Quantity =
		NormalizeQuantity(
			item.Quantity,
		)

	item.SourceType =
		NormalizeOptionalString(
			item.SourceType,
		)

	item.SourceID =
		NormalizeOptionalString(
			item.SourceID,
		)

	if serviceDate != nil {
		normalized := time.Date(
			serviceDate.Year(),
			serviceDate.Month(),
			serviceDate.Day(),
			0,
			0,
			0,
			0,
			time.UTC,
		)

		item.ServiceDate = &normalized
	}

	return &item, nil
}

func scanAdjustment(
	row pgx.Row,
) (*Adjustment, error) {
	var adjustment Adjustment

	var id string
	var invoiceID string
	var propertyID string

	var adjustmentType string

	if err := row.Scan(
		&id,
		&invoiceID,
		&propertyID,
		&adjustmentType,
		&adjustment.AmountMinor,
		&adjustment.Reason,
		&adjustment.CreatedAt,
		&adjustment.DeletedAt,
	); err != nil {
		return nil, err
	}

	parsedID, err := billingParseID(
		id,
		"adjustment",
	)
	if err != nil {
		return nil, err
	}

	parsedInvoiceID, err := billingParseID(
		invoiceID,
		"invoice",
	)
	if err != nil {
		return nil, err
	}

	parsedPropertyID, err := billingParseID(
		propertyID,
		"property",
	)
	if err != nil {
		return nil, err
	}

	parsedType :=
		ParseAdjustmentType(
			adjustmentType,
		)
	if !parsedType.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored invoice adjustment type %q",
			adjustmentType,
		)
	}

	adjustment.ID = parsedID
	adjustment.InvoiceID = parsedInvoiceID
	adjustment.PropertyID = parsedPropertyID
	adjustment.Type = parsedType
	adjustment.Reason =
		NormalizeReason(
			adjustment.Reason,
		)

	return &adjustment, nil
}

// -------------------------------------------------------------------------
// State Helpers
// -------------------------------------------------------------------------

func (r *PostgresRepository) invoiceMutationStateError(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	invoiceID identifiers.ID,
	target InvoiceStatus,
) error {
	invoice, err :=
		r.GetInvoiceByPropertyAndID(
			ctx,
			db,
			propertyID,
			invoiceID,
		)
	if err != nil {
		return err
	}

	if invoice.IsDeleted() {
		return ErrInvoiceDeleted(invoiceID)
	}

	if invoice.Status == target {
		switch target {
		case InvoiceStatusIssued:
			return ErrInvoiceAlreadyIssued(
				invoiceID,
			)

		case InvoiceStatusPaid:
			return ErrInvoiceAlreadyPaid(
				invoiceID,
			)

		case InvoiceStatusVoid:
			return ErrInvoiceAlreadyVoid(
				invoiceID,
			)
		}
	}

	return ErrInvalidInvoiceTransition(
		invoice.Status,
		target,
	)
}

// -------------------------------------------------------------------------
// Constraint Translation
// -------------------------------------------------------------------------

func translateInvoiceWriteError(
	err error,
	propertyID identifiers.ID,
	number string,
	operation string,
) error {
	switch billingConstraintName(err) {
	case constraintInvoiceNumberUnique:
		return ErrInvoiceNumberAlreadyExists(
			propertyID,
			number,
		)

	default:
		return ErrInvoicePersistence(
			operation,
			err,
		)
	}
}

func translateLineItemWriteError(
	err error,
) error {
	switch billingConstraintName(err) {
	case constraintLineItemInvoiceProperty:
		return ErrLineItemInvoiceMismatch()

	default:
		return ErrLineItemCreatePersistence(
			err,
		)
	}
}

func translateAdjustmentWriteError(
	err error,
) error {
	switch billingConstraintName(err) {
	case constraintAdjustmentInvoiceProperty:
		return ErrAdjustmentInvoiceMismatch()

	default:
		return ErrAdjustmentCreatePersistence(
			err,
		)
	}
}

func billingConstraintName(
	err error,
) string {
	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		return ""
	}

	if pgErr.Code !=
		billingSQLStateUniqueViolation &&
		pgErr.Code !=
			billingSQLStateForeignKeyViolation {
		return ""
	}

	return pgErr.ConstraintName
}

// -------------------------------------------------------------------------
// Identifier / Argument Helpers
// -------------------------------------------------------------------------

func billingParseID(
	value string,
	resource string,
) (identifiers.ID, error) {
	id, err := identifiers.Parse(value)
	if err != nil {
		return "", fmt.Errorf(
			"parse stored billing %s identifier: %w",
			resource,
			err,
		)
	}

	return id, nil
}

func billingParseOptionalID(
	value *string,
	resource string,
) (*identifiers.ID, error) {
	if value == nil {
		return nil, nil
	}

	id, err := billingParseID(
		*value,
		resource,
	)
	if err != nil {
		return nil, err
	}

	return &id, nil
}

func billingOptionalIdentifier(
	value *identifiers.ID,
) any {
	if value == nil || value.IsZero() {
		return nil
	}

	return value.String()
}

func billingOptionalString(
	value *string,
) any {
	normalized := NormalizeOptionalString(value)

	if normalized == nil {
		return nil
	}

	return *normalized
}

func billingOptionalDate(
	value *time.Time,
) any {
	if value == nil {
		return nil
	}

	return time.Date(
		value.Year(),
		value.Month(),
		value.Day(),
		0,
		0,
		0,
		0,
		time.UTC,
	)
}
