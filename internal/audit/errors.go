package audit

import (
	"fmt"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

const (
	resourceAuditEvent = "audit_event"

	operationAuditRecord = "audit.event.record"

	operationAuditGet = "audit.event.get"

	operationAuditList = "audit.event.list"

	operationAuditValidate = "audit.event.validate"
)

// -------------------------------------------------------------------------
// Retrieval
// -------------------------------------------------------------------------

// ErrEventNotFound reports a missing audit event.
func ErrEventNotFound(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.NotFound(
		resourceAuditEvent,
		id.String(),
	).WithOperation(
		operationAuditGet,
	)
}

// ErrEventPropertyMismatch hides an audit event belonging to another property.
func ErrEventPropertyMismatch() *apperrors.AppError {
	return apperrors.NotFound(
		resourceAuditEvent,
		"",
	).WithOperation(
		operationAuditGet,
	)
}

// -------------------------------------------------------------------------
// Actor
// -------------------------------------------------------------------------

// ErrInvalidActorType reports an unsupported audit actor type.
func ErrInvalidActorType(
	actorType ActorType,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"audit event contains invalid fields",
		map[string]any{
			"actor_type": fmt.Sprintf(
				"%q is not a supported actor type",
				actorType,
			),
		},
	).WithOperation(
		operationAuditValidate,
	).WithResource(
		resourceAuditEvent,
	)
}

// ErrActorIdentityRequired reports a non-system actor without an identity.
func ErrActorIdentityRequired(
	actorType ActorType,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"audit event contains invalid actor information",
		map[string]any{
			"actor_id": fmt.Sprintf(
				"is required for %s actors",
				actorType,
			),
		},
	).WithOperation(
		operationAuditValidate,
	).WithResource(
		resourceAuditEvent,
	)
}

// ErrSystemActorIdentityNotAllowed prevents contradictory SYSTEM actors.
func ErrSystemActorIdentityNotAllowed() *apperrors.AppError {
	return apperrors.ValidationFailed(
		"audit event contains invalid actor information",
		map[string]any{
			"actor_id": "must be empty for SYSTEM actors",
		},
	).WithOperation(
		operationAuditValidate,
	).WithResource(
		resourceAuditEvent,
	)
}

// -------------------------------------------------------------------------
// Outcome
// -------------------------------------------------------------------------

// ErrInvalidOutcome reports an unsupported audit outcome.
func ErrInvalidOutcome(
	outcome Outcome,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"audit event contains invalid fields",
		map[string]any{
			"outcome": fmt.Sprintf(
				"%q is not a supported audit outcome",
				outcome,
			),
		},
	).WithOperation(
		operationAuditValidate,
	).WithResource(
		resourceAuditEvent,
	)
}

// -------------------------------------------------------------------------
// Network Context
// -------------------------------------------------------------------------

// ErrInvalidIPAddress reports malformed network-origin metadata.
func ErrInvalidIPAddress(
	value string,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"audit event contains invalid fields",
		map[string]any{
			"ip_address": fmt.Sprintf(
				"%q is not a valid IP address",
				value,
			),
		},
	).WithOperation(
		operationAuditValidate,
	).WithResource(
		resourceAuditEvent,
	)
}

// -------------------------------------------------------------------------
// Structured Data Safety
// -------------------------------------------------------------------------

// ErrSensitiveField reports a field that must never be persisted into audit
// metadata or state snapshots.
//
// The field path may be nested, for example:
//
//	metadata.authorization
//	before_state.credentials.password
func ErrSensitiveField(
	container string,
	path string,
) *apperrors.AppError {
	field := path

	if container != "" {
		field = container + "." + path
	}

	return apperrors.ValidationFailed(
		"audit event contains sensitive data that must not be recorded",
		map[string]any{
			field: "contains a prohibited sensitive field",
		},
	).WithOperation(
		operationAuditValidate,
	).WithResource(
		resourceAuditEvent,
	)
}

// ErrInvalidStructuredData reports metadata/snapshot content that cannot be
// represented safely as a JSON object.
func ErrInvalidStructuredData(
	field string,
	reason string,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"audit event contains invalid structured data",
		map[string]any{
			field: reason,
		},
	).WithOperation(
		operationAuditValidate,
	).WithResource(
		resourceAuditEvent,
	)
}

// ErrStructuredDataTooLarge reports metadata or state snapshots exceeding the
// audit service's configured validation limit.
func ErrStructuredDataTooLarge(
	field string,
	maximumBytes int,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"audit event structured data is too large",
		map[string]any{
			field: fmt.Sprintf(
				"must not exceed %d bytes",
				maximumBytes,
			),
		},
	).WithOperation(
		operationAuditValidate,
	).WithResource(
		resourceAuditEvent,
	)
}

// -------------------------------------------------------------------------
// Temporal Rules
// -------------------------------------------------------------------------

// ErrOccurredAtTooFarInFuture protects the audit trail from events carrying
// timestamps substantially beyond the service clock.
//
// The validation/service layer determines the actual allowed clock-skew
// window.
func ErrOccurredAtTooFarInFuture() *apperrors.AppError {
	return apperrors.ValidationFailed(
		"audit event contains an invalid occurrence time",
		map[string]any{
			"occurred_at": "must not be beyond the allowed future clock skew",
		},
	).WithOperation(
		operationAuditValidate,
	).WithResource(
		resourceAuditEvent,
	)
}

// -------------------------------------------------------------------------
// Append-only Protection
// -------------------------------------------------------------------------

// ErrMutationNotAllowed represents an attempted application-level mutation of
// an existing audit event.
func ErrMutationNotAllowed() *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"audit events are append-only and cannot be modified or deleted",
	).WithOperation(
		operationAuditValidate,
	).WithResource(
		resourceAuditEvent,
	)
}

// -------------------------------------------------------------------------
// Persistence
// -------------------------------------------------------------------------

// ErrPersistence wraps an audit persistence failure.
func ErrPersistence(
	operation string,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operation,
	).WithResource(
		resourceAuditEvent,
	)
}

// ErrRecordPersistence wraps an event insertion failure.
func ErrRecordPersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationAuditRecord,
		err,
	)
}

// ErrGetPersistence wraps an audit-event retrieval failure.
func ErrGetPersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationAuditGet,
		err,
	)
}

// ErrListPersistence wraps an audit-history query failure.
func ErrListPersistence(
	err error,
) *apperrors.AppError {
	return ErrPersistence(
		operationAuditList,
		err,
	)
}
