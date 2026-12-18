package payments

import (
	"context"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

// Repository defines persistence operations for payments, allocations, and
// refunds.
//
// Every method accepts database.Querier so lifecycle and cross-record
// invariants can execute against an existing transaction.
type Repository interface {
	// ---------------------------------------------------------------------
	// Payment Creation / Identity
	// ---------------------------------------------------------------------

	CreatePayment(
		ctx context.Context,
		db database.Querier,
		payment *Payment,
	) error

	// GetPaymentByIdempotencyKey retrieves the current non-deleted payment
	// associated with a property-scoped idempotency key.
	GetPaymentByIdempotencyKey(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		idempotencyKey string,
	) (*Payment, error)

	// ExistsProviderPayment reports whether the provider reference is already
	// associated with another non-deleted payment.
	ExistsProviderPayment(
		ctx context.Context,
		db database.Querier,
		provider string,
		providerPaymentID string,
		excludePaymentID *identifiers.ID,
	) (bool, error)

	// ---------------------------------------------------------------------
	// Payment Retrieval / Locking
	// ---------------------------------------------------------------------

	GetPaymentByID(
		ctx context.Context,
		db database.Querier,
		paymentID identifiers.ID,
	) (*Payment, error)

	GetPaymentByPropertyAndID(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		paymentID identifiers.ID,
	) (*Payment, error)

	// GetPaymentForUpdate locks the payment for lifecycle, allocation, or
	// refund calculations.
	//
	// PostgreSQL implementations should use SELECT ... FOR UPDATE.
	GetPaymentForUpdate(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		paymentID identifiers.ID,
	) (*Payment, error)

	// ---------------------------------------------------------------------
	// Payment Listing
	// ---------------------------------------------------------------------

	ListPayments(
		ctx context.Context,
		db database.Querier,
		filter PaymentListFilter,
		page pagination.Params,
	) ([]Payment, int64, error)

	// ---------------------------------------------------------------------
	// Payment Metadata
	// ---------------------------------------------------------------------

	UpdatePayment(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		paymentID identifiers.ID,
		input UpdatePayment,
		updatedAt time.Time,
	) error

	UpdateProviderCheckoutURL(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		paymentID identifiers.ID,
		checkoutURL string,
		updatedAt time.Time,
	) error

	// ---------------------------------------------------------------------
	// Payment Lifecycle
	// ---------------------------------------------------------------------

	// StartPayment transitions:
	//
	//	PENDING -> PROCESSING
	//
	// and may establish the external provider reference.
	StartPayment(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		paymentID identifiers.ID,
		input StartPaymentInput,
		processingAt time.Time,
	) error

	// SucceedPayment transitions:
	//
	//	PROCESSING -> SUCCEEDED
	//
	// and may finalize the provider reference.
	SucceedPayment(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		paymentID identifiers.ID,
		input SucceedPaymentInput,
		succeededAt time.Time,
	) error

	// FailPayment transitions PENDING or PROCESSING to FAILED.
	FailPayment(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		paymentID identifiers.ID,
		input FailPaymentInput,
		failedAt time.Time,
	) error

	// CancelPayment transitions PENDING or PROCESSING to CANCELLED.
	CancelPayment(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		paymentID identifiers.ID,
		input CancelPaymentInput,
		cancelledAt time.Time,
	) error

	// UpdateRefundedAmounts persists the aggregate successful refund
	// projection on the parent payment:
	//
	//	refunded_minor = value
	//	net_minor      = amount_minor - refunded_minor
	UpdateRefundedAmounts(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		paymentID identifiers.ID,
		refundedMinor int64,
		netMinor int64,
		updatedAt time.Time,
	) error

	// SoftDeletePayment administratively deletes only an eligible terminal
	// payment according to service policy.
	SoftDeletePayment(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		paymentID identifiers.ID,
		deletedAt time.Time,
	) error

	// ---------------------------------------------------------------------
	// Allocation Creation / Identity
	// ---------------------------------------------------------------------

	CreateAllocation(
		ctx context.Context,
		db database.Querier,
		allocation *Allocation,
	) error

	// ExistsAllocation reports whether one active payment/invoice allocation
	// already exists.
	ExistsAllocation(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		paymentID identifiers.ID,
		invoiceID identifiers.ID,
		excludeAllocationID *identifiers.ID,
	) (bool, error)

	// ---------------------------------------------------------------------
	// Allocation Retrieval
	// ---------------------------------------------------------------------

	GetAllocationByID(
		ctx context.Context,
		db database.Querier,
		allocationID identifiers.ID,
	) (*Allocation, error)

	GetAllocationByPaymentAndID(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		paymentID identifiers.ID,
		allocationID identifiers.ID,
	) (*Allocation, error)

	// ---------------------------------------------------------------------
	// Allocation Listing / Totals
	// ---------------------------------------------------------------------

	ListAllocations(
		ctx context.Context,
		db database.Querier,
		filter AllocationListFilter,
		page pagination.Params,
	) ([]Allocation, int64, error)

	// ListAllAllocations returns all non-deleted allocations associated with
	// one payment.
	ListAllAllocations(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		paymentID identifiers.ID,
	) ([]Allocation, error)

	// SumAllocatedMinor returns the current non-deleted amount allocated from
	// the payment.
	//
	// The parent payment should be locked before using this value to authorize
	// creation of another allocation.
	SumAllocatedMinor(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		paymentID identifiers.ID,
	) (int64, error)

	// ---------------------------------------------------------------------
	// Allocation Deletion
	// ---------------------------------------------------------------------

	SoftDeleteAllocation(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		paymentID identifiers.ID,
		allocationID identifiers.ID,
		deletedAt time.Time,
	) error

	// ---------------------------------------------------------------------
	// Refund Creation / Identity
	// ---------------------------------------------------------------------

	CreateRefund(
		ctx context.Context,
		db database.Querier,
		refund *Refund,
	) error

	// GetRefundByIdempotencyKey retrieves a non-deleted refund associated with
	// a property-scoped idempotency key.
	GetRefundByIdempotencyKey(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		idempotencyKey string,
	) (*Refund, error)

	// ExistsProviderRefund reports whether an external refund reference is
	// already associated with another non-deleted refund.
	ExistsProviderRefund(
		ctx context.Context,
		db database.Querier,
		providerRefundID string,
		excludeRefundID *identifiers.ID,
	) (bool, error)

	// ---------------------------------------------------------------------
	// Refund Retrieval / Locking
	// ---------------------------------------------------------------------

	GetRefundByID(
		ctx context.Context,
		db database.Querier,
		refundID identifiers.ID,
	) (*Refund, error)

	GetRefundByPaymentAndID(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		paymentID identifiers.ID,
		refundID identifiers.ID,
	) (*Refund, error)

	// GetRefundForUpdate locks one refund for a lifecycle mutation.
	GetRefundForUpdate(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		paymentID identifiers.ID,
		refundID identifiers.ID,
	) (*Refund, error)

	// ---------------------------------------------------------------------
	// Refund Listing / Totals
	// ---------------------------------------------------------------------

	ListRefunds(
		ctx context.Context,
		db database.Querier,
		filter RefundListFilter,
		page pagination.Params,
	) ([]Refund, int64, error)

	ListAllRefunds(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		paymentID identifiers.ID,
	) ([]Refund, error)

	// SumSuccessfulRefundMinor returns the total of non-deleted successful
	// refunds associated with the payment.
	//
	// The payment row should be locked while this result is used to authorize
	// or finalize another refund.
	SumSuccessfulRefundMinor(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		paymentID identifiers.ID,
		excludeRefundID *identifiers.ID,
	) (int64, error)

	// ---------------------------------------------------------------------
	// Refund Lifecycle
	// ---------------------------------------------------------------------

	StartRefund(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		paymentID identifiers.ID,
		refundID identifiers.ID,
		input StartRefundInput,
		processingAt time.Time,
	) error

	SucceedRefund(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		paymentID identifiers.ID,
		refundID identifiers.ID,
		input SucceedRefundInput,
		succeededAt time.Time,
	) error

	FailRefund(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		paymentID identifiers.ID,
		refundID identifiers.ID,
		input FailRefundInput,
		failedAt time.Time,
	) error

	CancelRefund(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		paymentID identifiers.ID,
		refundID identifiers.ID,
		input CancelRefundInput,
		cancelledAt time.Time,
	) error

	SoftDeleteRefund(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		paymentID identifiers.ID,
		refundID identifiers.ID,
		deletedAt time.Time,
	) error
}
