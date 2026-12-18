package payments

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
	paymentsSQLStateUniqueViolation     = "23505"
	paymentsSQLStateForeignKeyViolation = "23503"

	constraintPaymentIdempotency = "payments_property_idempotency_uidx"

	constraintPaymentProviderReference = "payments_provider_reference_uidx"

	constraintAllocationPaymentInvoice = "payment_allocations_payment_invoice_uidx"

	constraintAllocationPaymentProperty = "payment_allocations_payment_property_fk"

	constraintAllocationInvoiceProperty = "payment_allocations_invoice_property_fk"

	constraintRefundIdempotency = "payment_refunds_property_idempotency_uidx"

	constraintRefundProviderReference = "payment_refunds_provider_reference_uidx"

	constraintRefundPaymentProperty = "payment_refunds_payment_property_fk"

	operationPaymentIdempotencyLookup = "payments.payment.idempotency_lookup"

	operationPaymentProviderExists = "payments.payment.provider_exists"

	operationPaymentLock = "payments.payment.lock"

	operationAllocationExists = "payments.allocation.exists"

	operationAllocationSum = "payments.allocation.sum"

	operationRefundIdempotencyLookup = "payments.refund.idempotency_lookup"

	operationRefundProviderExists = "payments.refund.provider_exists"

	operationRefundLock = "payments.refund.lock"

	operationRefundSum = "payments.refund.sum"
)

const paymentColumns = `
	id,
	property_id,
	guest_id,
	reservation_id,
	status,
	method,
	currency,
	amount_minor,
	refunded_minor,
	net_minor,
	provider,
	provider_payment_id,
	provider_checkout_url,
	idempotency_key,
	description,
	failure_code,
	failure_message,
	created_at,
	updated_at,
	processing_at,
	succeeded_at,
	failed_at,
	cancelled_at,
	deleted_at
`

const allocationColumns = `
	id,
	property_id,
	payment_id,
	invoice_id,
	amount_minor,
	created_at,
	deleted_at
`

const refundColumns = `
	id,
	property_id,
	payment_id,
	status,
	amount_minor,
	reason,
	provider_refund_id,
	idempotency_key,
	failure_code,
	failure_message,
	created_at,
	updated_at,
	processing_at,
	succeeded_at,
	failed_at,
	cancelled_at,
	deleted_at
`

// PostgresRepository implements Repository using PostgreSQL and pgx.
type PostgresRepository struct{}

// NewPostgresRepository creates the PostgreSQL payments repository.
func NewPostgresRepository() *PostgresRepository {
	return &PostgresRepository{}
}

var _ Repository = (*PostgresRepository)(nil)

// -------------------------------------------------------------------------
// Payment Creation / Identity
// -------------------------------------------------------------------------

func (r *PostgresRepository) CreatePayment(
	ctx context.Context,
	db database.Querier,
	payment *Payment,
) error {
	if payment == nil {
		return ErrPaymentCreatePersistence(
			errors.New("payment must not be nil"),
		)
	}

	const query = `
		INSERT INTO payments (
			id,
			property_id,
			guest_id,
			reservation_id,
			status,
			method,
			currency,
			amount_minor,
			refunded_minor,
			net_minor,
			provider,
			provider_payment_id,
			provider_checkout_url,
			idempotency_key,
			description,
			failure_code,
			failure_message,
			created_at,
			updated_at,
			processing_at,
			succeeded_at,
			failed_at,
			cancelled_at,
			deleted_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9,
			$10, $11, $12, $13, $14, $15, $16, $17,
			$18, $19, $20, $21, $22, $23, $24
		)
	`

	_, err := db.Exec(
		ctx,
		query,
		payment.ID.String(),
		payment.PropertyID.String(),
		paymentsOptionalIdentifier(payment.GuestID),
		paymentsOptionalIdentifier(payment.ReservationID),
		payment.Status.String(),
		payment.Method.String(),
		NormalizeCurrency(payment.Currency),
		payment.AmountMinor,
		payment.RefundedMinor,
		payment.NetMinor,
		paymentsOptionalProvider(payment.Provider),
		paymentsOptionalString(payment.ProviderPaymentID),
		paymentsOptionalString(payment.CheckoutURL),
		paymentsOptionalString(payment.IdempotencyKey),
		paymentsOptionalString(payment.Description),
		paymentsOptionalString(payment.FailureCode),
		paymentsOptionalString(payment.FailureMessage),
		payment.CreatedAt,
		payment.UpdatedAt,
		payment.ProcessingAt,
		payment.SucceededAt,
		payment.FailedAt,
		payment.CancelledAt,
		payment.DeletedAt,
	)
	if err != nil {
		return translatePaymentWriteError(
			err,
			payment,
			operationPaymentCreate,
		)
	}

	return nil
}

func (r *PostgresRepository) GetPaymentByIdempotencyKey(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	idempotencyKey string,
) (*Payment, error) {
	query := `
		SELECT
			` + paymentColumns + `
		FROM payments
		WHERE property_id = $1
		  AND idempotency_key = $2
		  AND deleted_at IS NULL
	`

	payment, err := scanPayment(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			strings.TrimSpace(idempotencyKey),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPaymentNotFound(
				identifiers.ID(""),
			)
		}

		return nil, ErrPaymentPersistence(
			operationPaymentIdempotencyLookup,
			err,
		)
	}

	return payment, nil
}

func (r *PostgresRepository) ExistsProviderPayment(
	ctx context.Context,
	db database.Querier,
	provider string,
	providerPaymentID string,
	excludePaymentID *identifiers.ID,
) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM payments
			WHERE provider = $1
			  AND provider_payment_id = $2
			  AND deleted_at IS NULL
	`

	args := []any{
		NormalizeProvider(provider),
		strings.TrimSpace(providerPaymentID),
	}

	if excludePaymentID != nil {
		query += " AND id <> $3"
		args = append(args, excludePaymentID.String())
	}

	query += ")"

	var exists bool

	if err := db.QueryRow(
		ctx,
		query,
		args...,
	).Scan(&exists); err != nil {
		return false, ErrPaymentPersistence(
			operationPaymentProviderExists,
			err,
		)
	}

	return exists, nil
}

// -------------------------------------------------------------------------
// Payment Retrieval / Locking
// -------------------------------------------------------------------------

func (r *PostgresRepository) GetPaymentByID(
	ctx context.Context,
	db database.Querier,
	paymentID identifiers.ID,
) (*Payment, error) {
	query := `
		SELECT
			` + paymentColumns + `
		FROM payments
		WHERE id = $1
	`

	payment, err := scanPayment(
		db.QueryRow(ctx, query, paymentID.String()),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPaymentNotFound(paymentID)
		}

		return nil, ErrPaymentGetPersistence(err)
	}

	return payment, nil
}

func (r *PostgresRepository) GetPaymentByPropertyAndID(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
) (*Payment, error) {
	return r.getPaymentByPropertyAndID(
		ctx,
		db,
		propertyID,
		paymentID,
		false,
	)
}

func (r *PostgresRepository) GetPaymentForUpdate(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
) (*Payment, error) {
	return r.getPaymentByPropertyAndID(
		ctx,
		db,
		propertyID,
		paymentID,
		true,
	)
}

func (r *PostgresRepository) getPaymentByPropertyAndID(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	lock bool,
) (*Payment, error) {
	query := `
		SELECT
			` + paymentColumns + `
		FROM payments
		WHERE property_id = $1
		  AND id = $2
	`

	if lock {
		query += " FOR UPDATE"
	}

	payment, err := scanPayment(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			paymentID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPaymentPropertyMismatch()
		}

		if lock {
			return nil, ErrPaymentPersistence(
				operationPaymentLock,
				err,
			)
		}

		return nil, ErrPaymentGetPersistence(err)
	}

	return payment, nil
}

// -------------------------------------------------------------------------
// Payment Listing
// -------------------------------------------------------------------------

func (r *PostgresRepository) ListPayments(
	ctx context.Context,
	db database.Querier,
	filter PaymentListFilter,
	page pagination.Params,
) ([]Payment, int64, error) {
	where, args := buildPaymentWhere(filter)

	var total int64

	if err := db.QueryRow(
		ctx,
		"SELECT COUNT(*) FROM payments "+where,
		args...,
	).Scan(&total); err != nil {
		return nil, 0, ErrPaymentListPersistence(err)
	}

	if total == 0 {
		return []Payment{}, 0, nil
	}

	query := fmt.Sprintf(
		`
			SELECT %s
			FROM payments
			%s
			ORDER BY created_at DESC, id DESC
			LIMIT $%d OFFSET $%d
		`,
		paymentColumns,
		where,
		len(args)+1,
		len(args)+2,
	)

	queryArgs := append(
		append([]any(nil), args...),
		page.Limit(),
		page.Offset(),
	)

	payments, err := queryPayments(
		ctx,
		db,
		query,
		queryArgs...,
	)
	if err != nil {
		return nil, 0, err
	}

	return payments, total, nil
}

// -------------------------------------------------------------------------
// Payment Metadata / Lifecycle
// -------------------------------------------------------------------------

func (r *PostgresRepository) UpdatePayment(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	input UpdatePayment,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE payments
		SET
			description = $3,
			updated_at = $4
		WHERE property_id = $1
		  AND id = $2
		  AND deleted_at IS NULL
	`

	return paymentsExecOne(
		ctx,
		db,
		query,
		ErrPaymentPropertyMismatch(),
		propertyID.String(),
		paymentID.String(),
		paymentsOptionalString(input.Description),
		updatedAt,
	)
}

func (r *PostgresRepository) StartPayment(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	input StartPaymentInput,
	processingAt time.Time,
) error {
	const query = `
		UPDATE payments
		SET
			status = 'PROCESSING',
			provider = COALESCE($3, provider),
			provider_payment_id = COALESCE($4, provider_payment_id),
			processing_at = $5,
			succeeded_at = NULL,
			failed_at = NULL,
			cancelled_at = NULL,
			failure_code = NULL,
			failure_message = NULL,
			updated_at = $5
		WHERE property_id = $1
		  AND id = $2
		  AND status = 'PENDING'
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		paymentID.String(),
		paymentsOptionalProvider(input.Provider),
		paymentsOptionalString(input.ProviderPaymentID),
		processingAt,
	)
	if err != nil {
		return translatePaymentTransitionError(
			err,
			operationPaymentStart,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	return r.paymentTransitionStateError(
		ctx,
		db,
		propertyID,
		paymentID,
		StatusProcessing,
	)
}

func (r *PostgresRepository) UpdateProviderCheckoutURL(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	checkoutURL string,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE payments
		SET
			provider_checkout_url = $3,
			updated_at = $4
		WHERE property_id = $1
		  AND id = $2
		  AND status = 'PROCESSING'
		  AND deleted_at IS NULL
	`
	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		paymentID.String(),
		strings.TrimSpace(checkoutURL),
		updatedAt.UTC(),
	)
	if err != nil {
		return ErrPaymentPersistence(
			operationPaymentUpdate,
			err,
		)
	}
	if result.RowsAffected() == 0 {
		return ErrPaymentNotFound(paymentID)
	}
	return nil
}

func (r *PostgresRepository) SucceedPayment(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	input SucceedPaymentInput,
	succeededAt time.Time,
) error {
	const query = `
		UPDATE payments
		SET
			status = 'SUCCEEDED',
			provider = COALESCE($3, provider),
			provider_payment_id = COALESCE($4, provider_payment_id),
			succeeded_at = $5,
			failed_at = NULL,
			cancelled_at = NULL,
			failure_code = NULL,
			failure_message = NULL,
			updated_at = $5
		WHERE property_id = $1
		  AND id = $2
		  AND status = 'PROCESSING'
		  AND processing_at IS NOT NULL
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		paymentID.String(),
		paymentsOptionalProvider(input.Provider),
		paymentsOptionalString(input.ProviderPaymentID),
		succeededAt,
	)
	if err != nil {
		return translatePaymentTransitionError(
			err,
			operationPaymentSucceed,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	return r.paymentTransitionStateError(
		ctx,
		db,
		propertyID,
		paymentID,
		StatusSucceeded,
	)
}

func (r *PostgresRepository) FailPayment(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	input FailPaymentInput,
	failedAt time.Time,
) error {
	const query = `
		UPDATE payments
		SET
			status = 'FAILED',
			failure_code = $3,
			failure_message = $4,
			failed_at = $5,
			succeeded_at = NULL,
			cancelled_at = NULL,
			updated_at = $5
		WHERE property_id = $1
		  AND id = $2
		  AND status IN ('PENDING', 'PROCESSING')
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		paymentID.String(),
		paymentsOptionalString(input.FailureCode),
		paymentsOptionalString(input.FailureMessage),
		failedAt,
	)
	if err != nil {
		return ErrPaymentPersistence(
			operationPaymentFail,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	return r.paymentTransitionStateError(
		ctx,
		db,
		propertyID,
		paymentID,
		StatusFailed,
	)
}

func (r *PostgresRepository) CancelPayment(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	input CancelPaymentInput,
	cancelledAt time.Time,
) error {
	const query = `
		UPDATE payments
		SET
			status = 'CANCELLED',
			description = COALESCE($3, description),
			cancelled_at = $4,
			succeeded_at = NULL,
			failed_at = NULL,
			failure_code = NULL,
			failure_message = NULL,
			updated_at = $4
		WHERE property_id = $1
		  AND id = $2
		  AND status IN ('PENDING', 'PROCESSING')
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		paymentID.String(),
		paymentsOptionalString(input.Description),
		cancelledAt,
	)
	if err != nil {
		return ErrPaymentPersistence(
			operationPaymentCancel,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	return r.paymentTransitionStateError(
		ctx,
		db,
		propertyID,
		paymentID,
		StatusCancelled,
	)
}

func (r *PostgresRepository) UpdateRefundedAmounts(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	refundedMinor int64,
	netMinor int64,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE payments
		SET
			refunded_minor = $3,
			net_minor = $4,
			updated_at = $5
		WHERE property_id = $1
		  AND id = $2
		  AND status = 'SUCCEEDED'
		  AND deleted_at IS NULL
	`

	return paymentsExecOne(
		ctx,
		db,
		query,
		ErrPaymentPropertyMismatch(),
		propertyID.String(),
		paymentID.String(),
		refundedMinor,
		netMinor,
		updatedAt,
	)
}

func (r *PostgresRepository) SoftDeletePayment(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	deletedAt time.Time,
) error {
	const query = `
		UPDATE payments
		SET deleted_at = $3, updated_at = $3
		WHERE property_id = $1
		  AND id = $2
		  AND status IN ('FAILED', 'CANCELLED')
		  AND deleted_at IS NULL
	`

	return paymentsExecOne(
		ctx,
		db,
		query,
		ErrPaymentPropertyMismatch(),
		propertyID.String(),
		paymentID.String(),
		deletedAt,
	)
}

// -------------------------------------------------------------------------
// Allocations
// -------------------------------------------------------------------------

func (r *PostgresRepository) CreateAllocation(
	ctx context.Context,
	db database.Querier,
	allocation *Allocation,
) error {
	if allocation == nil {
		return ErrAllocationCreatePersistence(
			errors.New("payment allocation must not be nil"),
		)
	}

	const query = `
		INSERT INTO payment_allocations (
			id,
			property_id,
			payment_id,
			invoice_id,
			amount_minor,
			created_at,
			deleted_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := db.Exec(
		ctx,
		query,
		allocation.ID.String(),
		allocation.PropertyID.String(),
		allocation.PaymentID.String(),
		allocation.InvoiceID.String(),
		allocation.AmountMinor,
		allocation.CreatedAt,
		allocation.DeletedAt,
	)
	if err != nil {
		return translateAllocationWriteError(
			err,
			allocation,
		)
	}

	return nil
}

func (r *PostgresRepository) ExistsAllocation(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	invoiceID identifiers.ID,
	excludeAllocationID *identifiers.ID,
) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM payment_allocations
			WHERE property_id = $1
			  AND payment_id = $2
			  AND invoice_id = $3
			  AND deleted_at IS NULL
	`

	args := []any{
		propertyID.String(),
		paymentID.String(),
		invoiceID.String(),
	}

	if excludeAllocationID != nil {
		query += " AND id <> $4"
		args = append(args, excludeAllocationID.String())
	}

	query += ")"

	var exists bool

	if err := db.QueryRow(
		ctx,
		query,
		args...,
	).Scan(&exists); err != nil {
		return false, ErrAllocationPersistence(
			operationAllocationExists,
			err,
		)
	}

	return exists, nil
}

func (r *PostgresRepository) GetAllocationByID(
	ctx context.Context,
	db database.Querier,
	allocationID identifiers.ID,
) (*Allocation, error) {
	query := `
		SELECT ` + allocationColumns + `
		FROM payment_allocations
		WHERE id = $1
	`

	allocation, err := scanAllocation(
		db.QueryRow(ctx, query, allocationID.String()),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAllocationNotFound(
				allocationID,
			)
		}

		return nil, ErrAllocationGetPersistence(err)
	}

	return allocation, nil
}

func (r *PostgresRepository) GetAllocationByPaymentAndID(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	allocationID identifiers.ID,
) (*Allocation, error) {
	query := `
		SELECT ` + allocationColumns + `
		FROM payment_allocations
		WHERE property_id = $1
		  AND payment_id = $2
		  AND id = $3
	`

	allocation, err := scanAllocation(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			paymentID.String(),
			allocationID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAllocationPaymentMismatch()
		}

		return nil, ErrAllocationGetPersistence(err)
	}

	return allocation, nil
}

func (r *PostgresRepository) ListAllocations(
	ctx context.Context,
	db database.Querier,
	filter AllocationListFilter,
	page pagination.Params,
) ([]Allocation, int64, error) {
	where, args := buildAllocationWhere(filter)

	var total int64

	if err := db.QueryRow(
		ctx,
		"SELECT COUNT(*) FROM payment_allocations "+where,
		args...,
	).Scan(&total); err != nil {
		return nil, 0,
			ErrAllocationListPersistence(err)
	}

	if total == 0 {
		return []Allocation{}, 0, nil
	}

	query := fmt.Sprintf(
		`
			SELECT %s
			FROM payment_allocations
			%s
			ORDER BY created_at ASC, id ASC
			LIMIT $%d OFFSET $%d
		`,
		allocationColumns,
		where,
		len(args)+1,
		len(args)+2,
	)

	queryArgs := append(
		append([]any(nil), args...),
		page.Limit(),
		page.Offset(),
	)

	allocations, err := queryAllocations(
		ctx,
		db,
		query,
		queryArgs...,
	)
	if err != nil {
		return nil, 0, err
	}

	return allocations, total, nil
}

func (r *PostgresRepository) ListAllAllocations(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
) ([]Allocation, error) {
	query := `
		SELECT ` + allocationColumns + `
		FROM payment_allocations
		WHERE property_id = $1
		  AND payment_id = $2
		  AND deleted_at IS NULL
		ORDER BY created_at ASC, id ASC
	`

	return queryAllocations(
		ctx,
		db,
		query,
		propertyID.String(),
		paymentID.String(),
	)
}

func (r *PostgresRepository) SumAllocatedMinor(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
) (int64, error) {
	const query = `
		SELECT COALESCE(SUM(amount_minor), 0)
		FROM payment_allocations
		WHERE property_id = $1
		  AND payment_id = $2
		  AND deleted_at IS NULL
	`

	var total int64

	if err := db.QueryRow(
		ctx,
		query,
		propertyID.String(),
		paymentID.String(),
	).Scan(&total); err != nil {
		return 0, ErrAllocationPersistence(
			operationAllocationSum,
			err,
		)
	}

	return total, nil
}

func (r *PostgresRepository) SoftDeleteAllocation(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	allocationID identifiers.ID,
	deletedAt time.Time,
) error {
	const query = `
		UPDATE payment_allocations
		SET deleted_at = $4
		WHERE property_id = $1
		  AND payment_id = $2
		  AND id = $3
		  AND deleted_at IS NULL
	`

	return paymentsExecOne(
		ctx,
		db,
		query,
		ErrAllocationPaymentMismatch(),
		propertyID.String(),
		paymentID.String(),
		allocationID.String(),
		deletedAt,
	)
}

// -------------------------------------------------------------------------
// Refund Creation / Identity
// -------------------------------------------------------------------------

func (r *PostgresRepository) CreateRefund(
	ctx context.Context,
	db database.Querier,
	refund *Refund,
) error {
	if refund == nil {
		return ErrRefundCreatePersistence(
			errors.New("payment refund must not be nil"),
		)
	}

	const query = `
		INSERT INTO payment_refunds (
			id,
			property_id,
			payment_id,
			status,
			amount_minor,
			reason,
			provider_refund_id,
			idempotency_key,
			failure_code,
			failure_message,
			created_at,
			updated_at,
			processing_at,
			succeeded_at,
			failed_at,
			cancelled_at,
			deleted_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8,
			$9, $10, $11, $12, $13, $14, $15,
			$16, $17
		)
	`

	_, err := db.Exec(
		ctx,
		query,
		refund.ID.String(),
		refund.PropertyID.String(),
		refund.PaymentID.String(),
		refund.Status.String(),
		refund.AmountMinor,
		paymentsOptionalString(refund.Reason),
		paymentsOptionalString(refund.ProviderRefundID),
		paymentsOptionalString(refund.IdempotencyKey),
		paymentsOptionalString(refund.FailureCode),
		paymentsOptionalString(refund.FailureMessage),
		refund.CreatedAt,
		refund.UpdatedAt,
		refund.ProcessingAt,
		refund.SucceededAt,
		refund.FailedAt,
		refund.CancelledAt,
		refund.DeletedAt,
	)
	if err != nil {
		return translateRefundWriteError(err, refund)
	}

	return nil
}

func (r *PostgresRepository) GetRefundByIdempotencyKey(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	idempotencyKey string,
) (*Refund, error) {
	query := `
		SELECT ` + refundColumns + `
		FROM payment_refunds
		WHERE property_id = $1
		  AND idempotency_key = $2
		  AND deleted_at IS NULL
	`

	refund, err := scanRefund(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			strings.TrimSpace(idempotencyKey),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRefundNotFound(
				identifiers.ID(""),
			)
		}

		return nil, ErrRefundPersistence(
			operationRefundIdempotencyLookup,
			err,
		)
	}

	return refund, nil
}

func (r *PostgresRepository) ExistsProviderRefund(
	ctx context.Context,
	db database.Querier,
	providerRefundID string,
	excludeRefundID *identifiers.ID,
) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM payment_refunds
			WHERE provider_refund_id = $1
			  AND deleted_at IS NULL
	`

	args := []any{
		strings.TrimSpace(providerRefundID),
	}

	if excludeRefundID != nil {
		query += " AND id <> $2"
		args = append(args, excludeRefundID.String())
	}

	query += ")"

	var exists bool

	if err := db.QueryRow(
		ctx,
		query,
		args...,
	).Scan(&exists); err != nil {
		return false, ErrRefundPersistence(
			operationRefundProviderExists,
			err,
		)
	}

	return exists, nil
}

// -------------------------------------------------------------------------
// Refund Retrieval / Locking
// -------------------------------------------------------------------------

func (r *PostgresRepository) GetRefundByID(
	ctx context.Context,
	db database.Querier,
	refundID identifiers.ID,
) (*Refund, error) {
	query := `
		SELECT ` + refundColumns + `
		FROM payment_refunds
		WHERE id = $1
	`

	refund, err := scanRefund(
		db.QueryRow(ctx, query, refundID.String()),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRefundNotFound(refundID)
		}

		return nil, ErrRefundGetPersistence(err)
	}

	return refund, nil
}

func (r *PostgresRepository) GetRefundByPaymentAndID(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	refundID identifiers.ID,
) (*Refund, error) {
	return r.getRefundByPaymentAndID(
		ctx,
		db,
		propertyID,
		paymentID,
		refundID,
		false,
	)
}

func (r *PostgresRepository) GetRefundForUpdate(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	refundID identifiers.ID,
) (*Refund, error) {
	return r.getRefundByPaymentAndID(
		ctx,
		db,
		propertyID,
		paymentID,
		refundID,
		true,
	)
}

func (r *PostgresRepository) getRefundByPaymentAndID(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	refundID identifiers.ID,
	lock bool,
) (*Refund, error) {
	query := `
		SELECT ` + refundColumns + `
		FROM payment_refunds
		WHERE property_id = $1
		  AND payment_id = $2
		  AND id = $3
	`

	if lock {
		query += " FOR UPDATE"
	}

	refund, err := scanRefund(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			paymentID.String(),
			refundID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRefundPaymentMismatch()
		}

		if lock {
			return nil, ErrRefundPersistence(
				operationRefundLock,
				err,
			)
		}

		return nil, ErrRefundGetPersistence(err)
	}

	return refund, nil
}

// -------------------------------------------------------------------------
// Refund Listing / Totals
// -------------------------------------------------------------------------

func (r *PostgresRepository) ListRefunds(
	ctx context.Context,
	db database.Querier,
	filter RefundListFilter,
	page pagination.Params,
) ([]Refund, int64, error) {
	where, args := buildRefundWhere(filter)

	var total int64

	if err := db.QueryRow(
		ctx,
		"SELECT COUNT(*) FROM payment_refunds "+where,
		args...,
	).Scan(&total); err != nil {
		return nil, 0, ErrRefundListPersistence(err)
	}

	if total == 0 {
		return []Refund{}, 0, nil
	}

	query := fmt.Sprintf(
		`
			SELECT %s
			FROM payment_refunds
			%s
			ORDER BY created_at DESC, id DESC
			LIMIT $%d OFFSET $%d
		`,
		refundColumns,
		where,
		len(args)+1,
		len(args)+2,
	)

	queryArgs := append(
		append([]any(nil), args...),
		page.Limit(),
		page.Offset(),
	)

	refunds, err := queryRefunds(
		ctx,
		db,
		query,
		queryArgs...,
	)
	if err != nil {
		return nil, 0, err
	}

	return refunds, total, nil
}

func (r *PostgresRepository) ListAllRefunds(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
) ([]Refund, error) {
	query := `
		SELECT ` + refundColumns + `
		FROM payment_refunds
		WHERE property_id = $1
		  AND payment_id = $2
		  AND deleted_at IS NULL
		ORDER BY created_at ASC, id ASC
	`

	return queryRefunds(
		ctx,
		db,
		query,
		propertyID.String(),
		paymentID.String(),
	)
}

func (r *PostgresRepository) SumSuccessfulRefundMinor(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	excludeRefundID *identifiers.ID,
) (int64, error) {
	query := `
		SELECT COALESCE(SUM(amount_minor), 0)
		FROM payment_refunds
		WHERE property_id = $1
		  AND payment_id = $2
		  AND status = 'SUCCEEDED'
		  AND deleted_at IS NULL
	`

	args := []any{
		propertyID.String(),
		paymentID.String(),
	}

	if excludeRefundID != nil {
		query += " AND id <> $3"
		args = append(args, excludeRefundID.String())
	}

	var total int64

	if err := db.QueryRow(
		ctx,
		query,
		args...,
	).Scan(&total); err != nil {
		return 0, ErrRefundPersistence(
			operationRefundSum,
			err,
		)
	}

	return total, nil
}

// -------------------------------------------------------------------------
// Refund Lifecycle
// -------------------------------------------------------------------------

func (r *PostgresRepository) StartRefund(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	refundID identifiers.ID,
	input StartRefundInput,
	processingAt time.Time,
) error {
	const query = `
		UPDATE payment_refunds
		SET
			status = 'PROCESSING',
			provider_refund_id =
				COALESCE($4, provider_refund_id),
			processing_at = $5,
			succeeded_at = NULL,
			failed_at = NULL,
			cancelled_at = NULL,
			failure_code = NULL,
			failure_message = NULL,
			updated_at = $5
		WHERE property_id = $1
		  AND payment_id = $2
		  AND id = $3
		  AND status = 'PENDING'
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		paymentID.String(),
		refundID.String(),
		paymentsOptionalString(
			input.ProviderRefundID,
		),
		processingAt,
	)
	if err != nil {
		return translateRefundTransitionError(
			err,
			operationRefundStart,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	return r.refundTransitionStateError(
		ctx,
		db,
		propertyID,
		paymentID,
		refundID,
		RefundStatusProcessing,
	)
}

func (r *PostgresRepository) SucceedRefund(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	refundID identifiers.ID,
	input SucceedRefundInput,
	succeededAt time.Time,
) error {
	const query = `
		UPDATE payment_refunds
		SET
			status = 'SUCCEEDED',
			provider_refund_id =
				COALESCE($4, provider_refund_id),
			succeeded_at = $5,
			failed_at = NULL,
			cancelled_at = NULL,
			failure_code = NULL,
			failure_message = NULL,
			updated_at = $5
		WHERE property_id = $1
		  AND payment_id = $2
		  AND id = $3
		  AND status = 'PROCESSING'
		  AND processing_at IS NOT NULL
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		paymentID.String(),
		refundID.String(),
		paymentsOptionalString(
			input.ProviderRefundID,
		),
		succeededAt,
	)
	if err != nil {
		return translateRefundTransitionError(
			err,
			operationRefundSucceed,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	return r.refundTransitionStateError(
		ctx,
		db,
		propertyID,
		paymentID,
		refundID,
		RefundStatusSucceeded,
	)
}

func (r *PostgresRepository) FailRefund(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	refundID identifiers.ID,
	input FailRefundInput,
	failedAt time.Time,
) error {
	const query = `
		UPDATE payment_refunds
		SET
			status = 'FAILED',
			failure_code = $4,
			failure_message = $5,
			failed_at = $6,
			succeeded_at = NULL,
			cancelled_at = NULL,
			updated_at = $6
		WHERE property_id = $1
		  AND payment_id = $2
		  AND id = $3
		  AND status IN ('PENDING', 'PROCESSING')
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		paymentID.String(),
		refundID.String(),
		paymentsOptionalString(input.FailureCode),
		paymentsOptionalString(input.FailureMessage),
		failedAt,
	)
	if err != nil {
		return ErrRefundPersistence(
			operationRefundFail,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	return r.refundTransitionStateError(
		ctx,
		db,
		propertyID,
		paymentID,
		refundID,
		RefundStatusFailed,
	)
}

func (r *PostgresRepository) CancelRefund(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	refundID identifiers.ID,
	input CancelRefundInput,
	cancelledAt time.Time,
) error {
	const query = `
		UPDATE payment_refunds
		SET
			status = 'CANCELLED',
			reason = COALESCE($4, reason),
			cancelled_at = $5,
			succeeded_at = NULL,
			failed_at = NULL,
			failure_code = NULL,
			failure_message = NULL,
			updated_at = $5
		WHERE property_id = $1
		  AND payment_id = $2
		  AND id = $3
		  AND status IN ('PENDING', 'PROCESSING')
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(
		ctx,
		query,
		propertyID.String(),
		paymentID.String(),
		refundID.String(),
		paymentsOptionalString(input.Reason),
		cancelledAt,
	)
	if err != nil {
		return ErrRefundPersistence(
			operationRefundCancel,
			err,
		)
	}

	if result.RowsAffected() > 0 {
		return nil
	}

	return r.refundTransitionStateError(
		ctx,
		db,
		propertyID,
		paymentID,
		refundID,
		RefundStatusCancelled,
	)
}

func (r *PostgresRepository) SoftDeleteRefund(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	refundID identifiers.ID,
	deletedAt time.Time,
) error {
	const query = `
		UPDATE payment_refunds
		SET deleted_at = $4, updated_at = $4
		WHERE property_id = $1
		  AND payment_id = $2
		  AND id = $3
		  AND status IN ('FAILED', 'CANCELLED')
		  AND deleted_at IS NULL
	`

	return paymentsExecOne(
		ctx,
		db,
		query,
		ErrRefundPaymentMismatch(),
		propertyID.String(),
		paymentID.String(),
		refundID.String(),
		deletedAt,
	)
}

// -------------------------------------------------------------------------
// Query Builders
// -------------------------------------------------------------------------

func buildPaymentWhere(
	filter PaymentListFilter,
) (string, []any) {
	conditions := make([]string, 0, 8)
	args := make([]any, 0, 6)

	add := func(value any) string {
		args = append(args, value)
		return fmt.Sprintf("$%d", len(args))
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

	if filter.Method != nil {
		conditions = append(
			conditions,
			"method = "+
				add(filter.Method.String()),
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

	if filter.Provider != nil {
		conditions = append(
			conditions,
			"provider = "+
				add(
					NormalizeProvider(
						*filter.Provider,
					),
				),
		)
	}

	return paymentsWhere(conditions, args)
}

func buildAllocationWhere(
	filter AllocationListFilter,
) (string, []any) {
	conditions := make([]string, 0, 5)
	args := make([]any, 0, 3)

	add := func(value any) string {
		args = append(args, value)
		return fmt.Sprintf("$%d", len(args))
	}

	conditions = append(
		conditions,
		"property_id = "+
			add(filter.PropertyID.String()),
	)

	if !filter.IncludeDeleted {
		conditions = append(
			conditions,
			"deleted_at IS NULL",
		)
	}

	if filter.PaymentID != nil {
		conditions = append(
			conditions,
			"payment_id = "+
				add(filter.PaymentID.String()),
		)
	}

	if filter.InvoiceID != nil {
		conditions = append(
			conditions,
			"invoice_id = "+
				add(filter.InvoiceID.String()),
		)
	}

	return paymentsWhere(conditions, args)
}

func buildRefundWhere(
	filter RefundListFilter,
) (string, []any) {
	conditions := make([]string, 0, 5)
	args := make([]any, 0, 3)

	add := func(value any) string {
		args = append(args, value)
		return fmt.Sprintf("$%d", len(args))
	}

	conditions = append(
		conditions,
		"property_id = "+
			add(filter.PropertyID.String()),
	)

	if !filter.IncludeDeleted {
		conditions = append(
			conditions,
			"deleted_at IS NULL",
		)
	}

	if filter.PaymentID != nil {
		conditions = append(
			conditions,
			"payment_id = "+
				add(filter.PaymentID.String()),
		)
	}

	if filter.Status != nil {
		conditions = append(
			conditions,
			"status = "+
				add(filter.Status.String()),
		)
	}

	return paymentsWhere(conditions, args)
}

func paymentsWhere(
	conditions []string,
	args []any,
) (string, []any) {
	if len(conditions) == 0 {
		return "", args
	}

	return "WHERE " +
			strings.Join(conditions, " AND "),
		args
}

// -------------------------------------------------------------------------
// Collection Queries
// -------------------------------------------------------------------------

func queryPayments(
	ctx context.Context,
	db database.Querier,
	query string,
	args ...any,
) ([]Payment, error) {
	rows, err := db.Query(ctx, query, args...)
	if err != nil {
		return nil, ErrPaymentListPersistence(err)
	}
	defer rows.Close()

	result := make([]Payment, 0)

	for rows.Next() {
		payment, scanErr := scanPayment(rows)
		if scanErr != nil {
			return nil,
				ErrPaymentListPersistence(
					scanErr,
				)
		}

		result = append(result, *payment)
	}

	if err := rows.Err(); err != nil {
		return nil, ErrPaymentListPersistence(err)
	}

	return result, nil
}

func queryAllocations(
	ctx context.Context,
	db database.Querier,
	query string,
	args ...any,
) ([]Allocation, error) {
	rows, err := db.Query(ctx, query, args...)
	if err != nil {
		return nil,
			ErrAllocationListPersistence(err)
	}
	defer rows.Close()

	result := make([]Allocation, 0)

	for rows.Next() {
		allocation, scanErr :=
			scanAllocation(rows)
		if scanErr != nil {
			return nil,
				ErrAllocationListPersistence(
					scanErr,
				)
		}

		result = append(result, *allocation)
	}

	if err := rows.Err(); err != nil {
		return nil,
			ErrAllocationListPersistence(err)
	}

	return result, nil
}

func queryRefunds(
	ctx context.Context,
	db database.Querier,
	query string,
	args ...any,
) ([]Refund, error) {
	rows, err := db.Query(ctx, query, args...)
	if err != nil {
		return nil, ErrRefundListPersistence(err)
	}
	defer rows.Close()

	result := make([]Refund, 0)

	for rows.Next() {
		refund, scanErr := scanRefund(rows)
		if scanErr != nil {
			return nil,
				ErrRefundListPersistence(
					scanErr,
				)
		}

		result = append(result, *refund)
	}

	if err := rows.Err(); err != nil {
		return nil, ErrRefundListPersistence(err)
	}

	return result, nil
}

// -------------------------------------------------------------------------
// Scanners
// -------------------------------------------------------------------------

func scanPayment(
	row pgx.Row,
) (*Payment, error) {
	var payment Payment

	var id string
	var propertyID string
	var guestID *string
	var reservationID *string

	var status string
	var method string

	if err := row.Scan(
		&id,
		&propertyID,
		&guestID,
		&reservationID,
		&status,
		&method,
		&payment.Currency,
		&payment.AmountMinor,
		&payment.RefundedMinor,
		&payment.NetMinor,
		&payment.Provider,
		&payment.ProviderPaymentID,
		&payment.CheckoutURL,
		&payment.IdempotencyKey,
		&payment.Description,
		&payment.FailureCode,
		&payment.FailureMessage,
		&payment.CreatedAt,
		&payment.UpdatedAt,
		&payment.ProcessingAt,
		&payment.SucceededAt,
		&payment.FailedAt,
		&payment.CancelledAt,
		&payment.DeletedAt,
	); err != nil {
		return nil, err
	}

	parsedID, err := paymentsParseID(id, "payment")
	if err != nil {
		return nil, err
	}

	parsedPropertyID, err :=
		paymentsParseID(propertyID, "property")
	if err != nil {
		return nil, err
	}

	parsedGuestID, err :=
		paymentsParseOptionalID(
			guestID,
			"guest",
		)
	if err != nil {
		return nil, err
	}

	parsedStatus := ParseStatus(status)
	if !parsedStatus.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored payment status %q",
			status,
		)
	}

	parsedMethod := ParseMethod(method)
	if !parsedMethod.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored payment method %q",
			method,
		)
	}

	payment.ID = parsedID
	payment.PropertyID = parsedPropertyID
	payment.GuestID = parsedGuestID
	parsedReservationID, err := paymentsParseOptionalID(
		reservationID,
		"reservation",
	)
	if err != nil {
		return nil, err
	}
	payment.ReservationID = parsedReservationID
	payment.Status = parsedStatus
	payment.Method = parsedMethod
	payment.Currency =
		NormalizeCurrency(payment.Currency)

	payment.Provider =
		normalizeOptionalProvider(
			payment.Provider,
		)

	payment.ProviderPaymentID =
		NormalizeOptionalString(
			payment.ProviderPaymentID,
		)

	payment.IdempotencyKey =
		NormalizeOptionalString(
			payment.IdempotencyKey,
		)

	payment.Description =
		NormalizeOptionalString(
			payment.Description,
		)

	payment.FailureCode =
		NormalizeOptionalString(
			payment.FailureCode,
		)

	payment.FailureMessage =
		NormalizeOptionalString(
			payment.FailureMessage,
		)

	return &payment, nil
}

func scanAllocation(
	row pgx.Row,
) (*Allocation, error) {
	var allocation Allocation

	var id string
	var propertyID string
	var paymentID string
	var invoiceID string

	if err := row.Scan(
		&id,
		&propertyID,
		&paymentID,
		&invoiceID,
		&allocation.AmountMinor,
		&allocation.CreatedAt,
		&allocation.DeletedAt,
	); err != nil {
		return nil, err
	}

	parsedID, err :=
		paymentsParseID(id, "allocation")
	if err != nil {
		return nil, err
	}

	parsedPropertyID, err :=
		paymentsParseID(propertyID, "property")
	if err != nil {
		return nil, err
	}

	parsedPaymentID, err :=
		paymentsParseID(paymentID, "payment")
	if err != nil {
		return nil, err
	}

	parsedInvoiceID, err :=
		paymentsParseID(invoiceID, "invoice")
	if err != nil {
		return nil, err
	}

	allocation.ID = parsedID
	allocation.PropertyID = parsedPropertyID
	allocation.PaymentID = parsedPaymentID
	allocation.InvoiceID = parsedInvoiceID

	return &allocation, nil
}

func scanRefund(
	row pgx.Row,
) (*Refund, error) {
	var refund Refund

	var id string
	var propertyID string
	var paymentID string
	var status string

	if err := row.Scan(
		&id,
		&propertyID,
		&paymentID,
		&status,
		&refund.AmountMinor,
		&refund.Reason,
		&refund.ProviderRefundID,
		&refund.IdempotencyKey,
		&refund.FailureCode,
		&refund.FailureMessage,
		&refund.CreatedAt,
		&refund.UpdatedAt,
		&refund.ProcessingAt,
		&refund.SucceededAt,
		&refund.FailedAt,
		&refund.CancelledAt,
		&refund.DeletedAt,
	); err != nil {
		return nil, err
	}

	parsedID, err := paymentsParseID(id, "refund")
	if err != nil {
		return nil, err
	}

	parsedPropertyID, err :=
		paymentsParseID(propertyID, "property")
	if err != nil {
		return nil, err
	}

	parsedPaymentID, err :=
		paymentsParseID(paymentID, "payment")
	if err != nil {
		return nil, err
	}

	parsedStatus := ParseRefundStatus(status)
	if !parsedStatus.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored refund status %q",
			status,
		)
	}

	refund.ID = parsedID
	refund.PropertyID = parsedPropertyID
	refund.PaymentID = parsedPaymentID
	refund.Status = parsedStatus

	refund.Reason =
		NormalizeOptionalString(refund.Reason)

	refund.ProviderRefundID =
		NormalizeOptionalString(
			refund.ProviderRefundID,
		)

	refund.IdempotencyKey =
		NormalizeOptionalString(
			refund.IdempotencyKey,
		)

	refund.FailureCode =
		NormalizeOptionalString(
			refund.FailureCode,
		)

	refund.FailureMessage =
		NormalizeOptionalString(
			refund.FailureMessage,
		)

	return &refund, nil
}

// -------------------------------------------------------------------------
// Transition-State Errors
// -------------------------------------------------------------------------

func (r *PostgresRepository) paymentTransitionStateError(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	target Status,
) error {
	payment, err :=
		r.GetPaymentByPropertyAndID(
			ctx,
			db,
			propertyID,
			paymentID,
		)
	if err != nil {
		return err
	}

	if payment.IsDeleted() {
		return ErrPaymentDeleted(paymentID)
	}

	switch payment.Status {
	case StatusProcessing:
		if target == StatusProcessing {
			return ErrPaymentAlreadyProcessing(
				paymentID,
			)
		}

	case StatusSucceeded:
		return ErrPaymentAlreadySucceeded(paymentID)

	case StatusFailed:
		return ErrPaymentAlreadyFailed(paymentID)

	case StatusCancelled:
		return ErrPaymentAlreadyCancelled(paymentID)
	}

	if target == StatusSucceeded {
		return ErrPaymentNotProcessing(
			paymentID,
			payment.Status,
		)
	}

	if target == StatusCancelled {
		return ErrPaymentCannotCancel(
			paymentID,
			payment.Status,
		)
	}

	return ErrInvalidPaymentTransition(
		payment.Status,
		target,
	)
}

func (r *PostgresRepository) refundTransitionStateError(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	paymentID identifiers.ID,
	refundID identifiers.ID,
	target RefundStatus,
) error {
	refund, err :=
		r.GetRefundByPaymentAndID(
			ctx,
			db,
			propertyID,
			paymentID,
			refundID,
		)
	if err != nil {
		return err
	}

	if refund.IsDeleted() {
		return ErrRefundDeleted(refundID)
	}

	switch refund.Status {
	case RefundStatusProcessing:
		if target == RefundStatusProcessing {
			return ErrRefundAlreadyProcessing(
				refundID,
			)
		}

	case RefundStatusSucceeded:
		return ErrRefundAlreadySucceeded(refundID)

	case RefundStatusFailed:
		return ErrRefundAlreadyFailed(refundID)

	case RefundStatusCancelled:
		return ErrRefundAlreadyCancelled(refundID)
	}

	if target == RefundStatusSucceeded {
		return ErrRefundNotProcessing(
			refundID,
			refund.Status,
		)
	}

	if target == RefundStatusCancelled {
		return ErrRefundCannotCancel(
			refundID,
			refund.Status,
		)
	}

	return ErrInvalidRefundTransition(
		refund.Status,
		target,
	)
}

// -------------------------------------------------------------------------
// Constraint Translation
// -------------------------------------------------------------------------

func translatePaymentWriteError(
	err error,
	payment *Payment,
	operation string,
) error {
	switch paymentsConstraintName(err) {
	case constraintPaymentIdempotency:
		key := ""

		if payment.IdempotencyKey != nil {
			key = *payment.IdempotencyKey
		}

		return ErrPaymentIdempotencyConflict(
			payment.PropertyID,
			key,
		)

	case constraintPaymentProviderReference:
		provider := ""
		providerPaymentID := ""

		if payment.Provider != nil {
			provider = *payment.Provider
		}

		if payment.ProviderPaymentID != nil {
			providerPaymentID =
				*payment.ProviderPaymentID
		}

		return ErrProviderPaymentAlreadyExists(
			provider,
			providerPaymentID,
		)

	default:
		return ErrPaymentPersistence(
			operation,
			err,
		)
	}
}

func translatePaymentTransitionError(
	err error,
	operation string,
) error {
	if paymentsConstraintName(err) ==
		constraintPaymentProviderReference {
		return ErrProviderPaymentAlreadyExists(
			"",
			"",
		)
	}

	return ErrPaymentPersistence(operation, err)
}

func translateAllocationWriteError(
	err error,
	allocation *Allocation,
) error {
	switch paymentsConstraintName(err) {
	case constraintAllocationPaymentInvoice:
		return ErrAllocationAlreadyExists(
			allocation.PaymentID,
			allocation.InvoiceID,
		)

	case constraintAllocationPaymentProperty:
		return ErrAllocationPaymentMismatch()

	case constraintAllocationInvoiceProperty:
		return ErrInvoicePropertyMismatch()

	default:
		return ErrAllocationCreatePersistence(err)
	}
}

func translateRefundWriteError(
	err error,
	refund *Refund,
) error {
	switch paymentsConstraintName(err) {
	case constraintRefundIdempotency:
		key := ""

		if refund.IdempotencyKey != nil {
			key = *refund.IdempotencyKey
		}

		return ErrRefundIdempotencyConflict(
			refund.PropertyID,
			key,
		)

	case constraintRefundProviderReference:
		reference := ""

		if refund.ProviderRefundID != nil {
			reference = *refund.ProviderRefundID
		}

		return ErrProviderRefundAlreadyExists(
			reference,
		)

	case constraintRefundPaymentProperty:
		return ErrRefundPaymentMismatch()

	default:
		return ErrRefundCreatePersistence(err)
	}
}

func translateRefundTransitionError(
	err error,
	operation string,
) error {
	if paymentsConstraintName(err) ==
		constraintRefundProviderReference {
		return ErrProviderRefundAlreadyExists("")
	}

	return ErrRefundPersistence(operation, err)
}

func paymentsConstraintName(
	err error,
) string {
	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		return ""
	}

	if pgErr.Code !=
		paymentsSQLStateUniqueViolation &&
		pgErr.Code !=
			paymentsSQLStateForeignKeyViolation {
		return ""
	}

	return pgErr.ConstraintName
}

// -------------------------------------------------------------------------
// Helpers
// -------------------------------------------------------------------------

func paymentsExecOne(
	ctx context.Context,
	db database.Querier,
	query string,
	notFound error,
	args ...any,
) error {
	result, err := db.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return notFound
	}

	return nil
}

func paymentsParseID(
	value string,
	resource string,
) (identifiers.ID, error) {
	id, err := identifiers.Parse(value)
	if err != nil {
		return "", fmt.Errorf(
			"parse stored payments %s identifier: %w",
			resource,
			err,
		)
	}

	return id, nil
}

func paymentsParseOptionalID(
	value *string,
	resource string,
) (*identifiers.ID, error) {
	if value == nil {
		return nil, nil
	}

	parsed, err := paymentsParseID(
		*value,
		resource,
	)
	if err != nil {
		return nil, err
	}

	return &parsed, nil
}

func paymentsOptionalIdentifier(
	value *identifiers.ID,
) any {
	if value == nil || value.IsZero() {
		return nil
	}

	return value.String()
}

func paymentsOptionalString(
	value *string,
) any {
	normalized := NormalizeOptionalString(value)

	if normalized == nil {
		return nil
	}

	return *normalized
}

func paymentsOptionalProvider(
	value *string,
) any {
	normalized := normalizeOptionalProvider(value)

	if normalized == nil {
		return nil
	}

	return *normalized
}
