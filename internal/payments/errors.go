package payments

import (
	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

const (
	operationPaymentCreate    = "payments.payment.create"
	operationPaymentCancel    = "payments.payment.cancel"
	operationRefundCreate     = "payments.refund.create"
	operationRefundCancel     = "payments.refund.cancel"
	operationPaymentFail      = "payments.payment.fail"
	operationPaymentStart     = "payments.payment.start"
	operationPaymentSucceed   = "payments.payment.succeed"
	operationPaymentGet       = "payments.payment.get"
	operationPaymentUpdate    = "payments.payment.update"
	operationPaymentList      = "payments.payment.list"
	operationAllocationGet    = "payments.allocation.get"
	operationAllocationList   = "payments.allocation.list"
	operationAllocationCreate = "payments.allocation.create"
	operationRefundFail       = "payments.refund.fail"
	operationRefundStart      = "payments.refund.start"
	operationRefundSucceed    = "payments.refund.succeed"
	operationRefundGet        = "payments.refund.get"
	operationRefundList       = "payments.refund.list"
)

func ErrPaymentPersistence(operation string, err error) *apperrors.AppError {
	return apperrors.Internal(err).WithOperation(operation).WithResource("payment")
}

func ErrPaymentCreatePersistence(err error) *apperrors.AppError {
	return ErrPaymentPersistence(operationPaymentCreate, err)
}

func ErrAllocationPersistence(operation string, err error) *apperrors.AppError {
	return apperrors.Internal(err).WithOperation(operation).WithResource("payment_allocation")
}

func ErrAllocationCreatePersistence(err error) *apperrors.AppError {
	return ErrAllocationPersistence("payments.allocation.create", err)
}

func ErrRefundPersistence(operation string, err error) *apperrors.AppError {
	return apperrors.Internal(err).WithOperation(operation).WithResource("payment_refund")
}

func ErrRefundCreatePersistence(err error) *apperrors.AppError {
	return ErrRefundPersistence(operationRefundCreate, err)
}

func ErrPaymentNotFound(id identifiers.ID) *apperrors.AppError {
	return apperrors.NotFound("payment", id.String())
}

func ErrPaymentGetPersistence(err error) *apperrors.AppError {
	return ErrPaymentPersistence(operationPaymentGet, err)
}

func ErrPaymentListPersistence(err error) *apperrors.AppError {
	return ErrPaymentPersistence(operationPaymentList, err)
}

func ErrPaymentPropertyMismatch() *apperrors.AppError {
	return apperrors.Conflict("payment does not belong to this property")
}

func ErrPaymentIdempotencyConflict(_ ...interface{}) *apperrors.AppError {
	return apperrors.Conflict("payment idempotency key conflicts")
}

func ErrProviderPaymentAlreadyExists(_ ...interface{}) *apperrors.AppError {
	return apperrors.Conflict("provider payment already exists")
}

func ErrAllocationNotFound(id identifiers.ID) *apperrors.AppError {
	return apperrors.NotFound("payment allocation", id.String())
}

func ErrAllocationGetPersistence(err error) *apperrors.AppError {
	return ErrAllocationPersistence(operationAllocationGet, err)
}

func ErrAllocationListPersistence(err error) *apperrors.AppError {
	return ErrAllocationPersistence(operationAllocationList, err)
}

func ErrAllocationPaymentMismatch() *apperrors.AppError {
	return apperrors.Conflict("allocation does not belong to this payment")
}

func ErrAllocationAlreadyExists(_ ...interface{}) *apperrors.AppError {
	return apperrors.AlreadyExists("payment allocation")
}

func ErrRefundNotFound(id identifiers.ID) *apperrors.AppError {
	return apperrors.NotFound("payment refund", id.String())
}

func ErrRefundGetPersistence(err error) *apperrors.AppError {
	return ErrRefundPersistence(operationRefundGet, err)
}

func ErrRefundListPersistence(err error) *apperrors.AppError {
	return ErrRefundPersistence(operationRefundList, err)
}

func ErrRefundPaymentMismatch() *apperrors.AppError {
	return apperrors.Conflict("refund does not belong to this payment")
}

func ErrRefundIdempotencyConflict(_ ...interface{}) *apperrors.AppError {
	return apperrors.Conflict("refund idempotency key conflicts")
}

func ErrProviderRefundAlreadyExists(string) *apperrors.AppError {
	return apperrors.Conflict("provider refund already exists")
}

func ErrInvoicePropertyMismatch() *apperrors.AppError {
	return apperrors.Conflict("invoice does not belong to this property")
}

func ErrInvalidPaymentAmount(_ ...interface{}) *apperrors.AppError {
	return apperrors.InvalidArgument("payment amount must be positive")
}
func ErrInvalidRefundAmount(_ ...interface{}) *apperrors.AppError {
	return apperrors.InvalidArgument("refund amount must be positive")
}
func ErrProviderFailure(_ ...interface{}) *apperrors.AppError {
	return apperrors.Unavailable("payment provider unavailable")
}
func ErrProviderReferenceIncomplete() *apperrors.AppError {
	return apperrors.ValidationFailed("provider payment reference is incomplete", nil)
}
func ErrPaymentUpdatePersistence(err error) *apperrors.AppError {
	return ErrPaymentPersistence(operationPaymentUpdate, err)
}
func ErrRefundUpdatePersistence(err error) *apperrors.AppError {
	return ErrRefundPersistence("payments.refund.update", err)
}
func ErrAllocationExceedsInvoiceBalance(_ ...interface{}) *apperrors.AppError {
	return apperrors.Conflict("allocation exceeds invoice balance")
}
func ErrAllocationCurrencyMismatch(_ ...interface{}) *apperrors.AppError {
	return apperrors.Conflict("allocation currency mismatch")
}
func ErrAllocationExceedsPayment(_ ...interface{}) *apperrors.AppError {
	return apperrors.Conflict("allocation exceeds payment amount")
}
func ErrPaymentNotSuccessfulForAllocation(_ ...interface{}) *apperrors.AppError {
	return apperrors.Conflict("payment is not successful")
}
func ErrRefundExceedsPayment(_ ...interface{}) *apperrors.AppError {
	return apperrors.Conflict("refund exceeds payment amount")
}
func ErrPaymentNotRefundable(_ ...interface{}) *apperrors.AppError {
	return apperrors.Conflict("payment is not refundable")
}
func ErrGuestPropertyMismatch() *apperrors.AppError {
	return apperrors.Conflict("guest does not belong to this property")
}

func ErrPaymentDeleted(id identifiers.ID) *apperrors.AppError {
	return apperrors.Conflict("payment is deleted").WithResourceID(id.String())
}
func ErrPaymentAlreadyProcessing(id identifiers.ID) *apperrors.AppError {
	return apperrors.Conflict("payment is already processing").WithResourceID(id.String())
}
func ErrPaymentAlreadySucceeded(id identifiers.ID) *apperrors.AppError {
	return apperrors.Conflict("payment already succeeded").WithResourceID(id.String())
}
func ErrPaymentAlreadyFailed(id identifiers.ID) *apperrors.AppError {
	return apperrors.Conflict("payment already failed").WithResourceID(id.String())
}
func ErrPaymentAlreadyCancelled(id identifiers.ID) *apperrors.AppError {
	return apperrors.Conflict("payment already cancelled").WithResourceID(id.String())
}
func ErrPaymentNotProcessing(id identifiers.ID, _ ...interface{}) *apperrors.AppError {
	return apperrors.Conflict("payment is not processing").WithResourceID(id.String())
}
func ErrPaymentCannotCancel(id identifiers.ID, _ ...interface{}) *apperrors.AppError {
	return apperrors.Conflict("payment cannot be cancelled").WithResourceID(id.String())
}
func ErrInvalidPaymentTransition(_ ...interface{}) *apperrors.AppError {
	return apperrors.Conflict("invalid payment status transition")
}

func ErrRefundDeleted(id identifiers.ID) *apperrors.AppError {
	return apperrors.Conflict("refund is deleted").WithResourceID(id.String())
}
func ErrRefundAlreadyProcessing(id identifiers.ID) *apperrors.AppError {
	return apperrors.Conflict("refund is already processing").WithResourceID(id.String())
}
func ErrRefundAlreadySucceeded(id identifiers.ID) *apperrors.AppError {
	return apperrors.Conflict("refund already succeeded").WithResourceID(id.String())
}
func ErrRefundAlreadyFailed(id identifiers.ID) *apperrors.AppError {
	return apperrors.Conflict("refund already failed").WithResourceID(id.String())
}
func ErrRefundAlreadyCancelled(id identifiers.ID) *apperrors.AppError {
	return apperrors.Conflict("refund already cancelled").WithResourceID(id.String())
}
func ErrRefundNotProcessing(id identifiers.ID, _ ...interface{}) *apperrors.AppError {
	return apperrors.Conflict("refund is not processing").WithResourceID(id.String())
}
func ErrRefundCannotCancel(id identifiers.ID, _ ...interface{}) *apperrors.AppError {
	return apperrors.Conflict("refund cannot be cancelled").WithResourceID(id.String())
}
func ErrInvalidRefundTransition(_ ...interface{}) *apperrors.AppError {
	return apperrors.Conflict("invalid refund status transition")
}
