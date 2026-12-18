package notifications

import (
	"fmt"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

const (
	resourceNotification = "notification"

	resourceNotificationTemplate = "notification_template"

	operationNotificationCreate = "notifications.notification.create"

	operationNotificationGet = "notifications.notification.get"

	operationNotificationList = "notifications.notification.list"

	operationNotificationLock = "notifications.notification.lock"

	operationNotificationStart = "notifications.notification.start"

	operationNotificationSend = "notifications.notification.send"

	operationNotificationFail = "notifications.notification.fail"

	operationNotificationRetry = "notifications.notification.retry"

	operationNotificationCancel = "notifications.notification.cancel"

	operationNotificationQueue = "notifications.notification.queue"

	operationTemplateCreate = "notifications.template.create"

	operationTemplateGet = "notifications.template.get"

	operationTemplateList = "notifications.template.list"

	operationTemplateUpdate = "notifications.template.update"

	operationTemplateDelete = "notifications.template.delete"

	operationTemplateRender = "notifications.template.render"
)

// -------------------------------------------------------------------------
// Notification Retrieval
// -------------------------------------------------------------------------

func ErrNotificationNotFound(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.NotFound(
		resourceNotification,
		id.String(),
	).WithOperation(
		operationNotificationGet,
	)
}

func ErrNotificationPropertyMismatch() *apperrors.AppError {
	return apperrors.NotFound(
		resourceNotification,
		"",
	).WithOperation(
		operationNotificationGet,
	)
}

func ErrNotificationDeleted(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"notification has been deleted",
	).WithOperation(
		operationNotificationGet,
	).WithResource(
		resourceNotification,
	).WithResourceID(
		id.String(),
	)
}

// -------------------------------------------------------------------------
// Notification Identity
// -------------------------------------------------------------------------

func ErrNotificationIdempotencyConflict(
	propertyID *identifiers.ID,
	key string,
) *apperrors.AppError {
	details := map[string]any{
		"idempotency_key": key,
	}

	if propertyID != nil {
		details["property_id"] =
			propertyID.String()
	}

	return apperrors.AlreadyExists(
		resourceNotification,
	).WithOperation(
		operationNotificationCreate,
	).WithResource(
		resourceNotification,
	).WithDetails(
		details,
	)
}

func ErrProviderMessageAlreadyExists(
	provider string,
	messageID string,
) *apperrors.AppError {
	return apperrors.AlreadyExists(
		resourceNotification,
	).WithOperation(
		operationNotificationSend,
	).WithResource(
		resourceNotification,
	).WithDetails(
		map[string]any{
			"provider": NormalizeProvider(provider),

			"provider_message_id": messageID,
		},
	)
}

// -------------------------------------------------------------------------
// Notification Fields
// -------------------------------------------------------------------------

func ErrInvalidChannel(
	channel Channel,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"notification contains invalid fields",
		map[string]any{
			"channel": fmt.Sprintf(
				"%q is not a supported notification channel",
				channel,
			),
		},
	).WithOperation(
		operationNotificationCreate,
	).WithResource(
		resourceNotification,
	)
}

func ErrInvalidStatus(
	status Status,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"notification contains invalid fields",
		map[string]any{
			"status": fmt.Sprintf(
				"%q is not a supported notification status",
				status,
			),
		},
	).WithOperation(
		operationNotificationCreate,
	).WithResource(
		resourceNotification,
	)
}

func ErrInvalidRecipient(
	reason string,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"notification recipient is invalid",
		map[string]any{
			"recipient": reason,
		},
	).WithOperation(
		operationNotificationCreate,
	).WithResource(
		resourceNotification,
	)
}

func ErrInvalidEmailAddress(
	address string,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"notification recipient is invalid",
		map[string]any{
			"recipient_address": fmt.Sprintf(
				"%q is not a valid email address",
				address,
			),
		},
	).WithOperation(
		operationNotificationCreate,
	).WithResource(
		resourceNotification,
	)
}

func ErrInvalidRenderedMessage(
	field string,
	reason string,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"rendered notification is invalid",
		map[string]any{
			field: reason,
		},
	).WithOperation(
		operationNotificationCreate,
	).WithResource(
		resourceNotification,
	)
}

func ErrInvalidResourceReference() *apperrors.AppError {
	return apperrors.ValidationFailed(
		"notification resource reference is invalid",
		map[string]any{
			"resource": "resource type and resource id must be supplied together",
		},
	).WithOperation(
		operationNotificationCreate,
	).WithResource(
		resourceNotification,
	)
}

func ErrInvalidAttemptConfiguration(
	attemptCount int,
	maxAttempts int,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"notification attempt configuration is invalid",
		map[string]any{
			"attempt_count": attemptCount,

			"max_attempts": maxAttempts,
		},
	).WithOperation(
		operationNotificationCreate,
	).WithResource(
		resourceNotification,
	)
}

func ErrProviderReferenceIncomplete() *apperrors.AppError {
	return apperrors.ValidationFailed(
		"notification provider reference is incomplete",
		map[string]any{
			"provider": "provider and provider_message_id must be supplied together",
		},
	).WithOperation(
		operationNotificationSend,
	).WithResource(
		resourceNotification,
	)
}

// -------------------------------------------------------------------------
// Notification Structured Metadata
// -------------------------------------------------------------------------

func ErrSensitiveMetadataField(
	path string,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"notification metadata contains sensitive data that must not be recorded",
		map[string]any{
			"metadata." + path: "contains a prohibited sensitive field",
		},
	).WithOperation(
		operationNotificationCreate,
	).WithResource(
		resourceNotification,
	)
}

func ErrInvalidMetadata(
	reason string,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"notification metadata is invalid",
		map[string]any{
			"metadata": reason,
		},
	).WithOperation(
		operationNotificationCreate,
	).WithResource(
		resourceNotification,
	)
}

func ErrMetadataTooLarge(
	maximumBytes int,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"notification metadata is too large",
		map[string]any{
			"metadata": fmt.Sprintf(
				"must not exceed %d bytes",
				maximumBytes,
			),
		},
	).WithOperation(
		operationNotificationCreate,
	).WithResource(
		resourceNotification,
	)
}

// -------------------------------------------------------------------------
// Notification Lifecycle
// -------------------------------------------------------------------------

func ErrInvalidNotificationTransition(
	from Status,
	to Status,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		fmt.Sprintf(
			"notification cannot transition from %s to %s",
			from,
			to,
		),
	).WithOperation(
		operationNotificationSend,
	).WithResource(
		resourceNotification,
	).WithDetails(
		map[string]any{
			"current_status": from.String(),

			"requested_status": to.String(),
		},
	)
}

func ErrNotificationAlreadyProcessing(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"notification is already processing",
	).WithOperation(
		operationNotificationStart,
	).WithResource(
		resourceNotification,
	).WithResourceID(
		id.String(),
	)
}

func ErrNotificationAlreadySent(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"notification has already been sent",
	).WithOperation(
		operationNotificationSend,
	).WithResource(
		resourceNotification,
	).WithResourceID(
		id.String(),
	)
}

func ErrNotificationAlreadyCancelled(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"notification has already been cancelled",
	).WithOperation(
		operationNotificationCancel,
	).WithResource(
		resourceNotification,
	).WithResourceID(
		id.String(),
	)
}

func ErrNotificationNotProcessing(
	id identifiers.ID,
	status Status,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"notification is not currently processing",
	).WithOperation(
		operationNotificationSend,
	).WithResource(
		resourceNotification,
	).WithResourceID(
		id.String(),
	).WithDetails(
		map[string]any{
			"status": status.String(),
		},
	)
}

func ErrNotificationNotReady(
	id identifiers.ID,
	readyAt string,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"notification is not ready for delivery",
	).WithOperation(
		operationNotificationStart,
	).WithResource(
		resourceNotification,
	).WithResourceID(
		id.String(),
	).WithDetails(
		map[string]any{
			"ready_at": readyAt,
		},
	)
}

func ErrNotificationRetryExhausted(
	id identifiers.ID,
	attemptCount int,
	maxAttempts int,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"notification has exhausted its delivery attempts",
	).WithOperation(
		operationNotificationRetry,
	).WithResource(
		resourceNotification,
	).WithResourceID(
		id.String(),
	).WithDetails(
		map[string]any{
			"attempt_count": attemptCount,

			"max_attempts": maxAttempts,
		},
	)
}

func ErrNotificationCannotCancel(
	id identifiers.ID,
	status Status,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		fmt.Sprintf(
			"notification in %s status cannot be cancelled",
			status,
		),
	).WithOperation(
		operationNotificationCancel,
	).WithResource(
		resourceNotification,
	).WithResourceID(
		id.String(),
	)
}

// -------------------------------------------------------------------------
// Delivery Failure
// -------------------------------------------------------------------------

func ErrDeliveryFailure(
	provider string,
	err error,
) *apperrors.AppError {
	details := map[string]any{}

	if provider != "" {
		details["provider"] =
			NormalizeProvider(provider)
	}

	return apperrors.Internal(
		err,
	).WithOperation(
		operationNotificationSend,
	).WithResource(
		resourceNotification,
	).WithDetails(
		details,
	)
}

// -------------------------------------------------------------------------
// Template Retrieval
// -------------------------------------------------------------------------

func ErrTemplateNotFound(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.NotFound(
		resourceNotificationTemplate,
		id.String(),
	).WithOperation(
		operationTemplateGet,
	)
}

func ErrTemplatePropertyMismatch() *apperrors.AppError {
	return apperrors.NotFound(
		resourceNotificationTemplate,
		"",
	).WithOperation(
		operationTemplateGet,
	)
}

func ErrTemplateDeleted(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"notification template has been deleted",
	).WithOperation(
		operationTemplateGet,
	).WithResource(
		resourceNotificationTemplate,
	).WithResourceID(
		id.String(),
	)
}

func ErrTemplateInactive(
	id identifiers.ID,
) *apperrors.AppError {
	return apperrors.PreconditionFailed(
		"notification template is inactive",
	).WithOperation(
		operationTemplateRender,
	).WithResource(
		resourceNotificationTemplate,
	).WithResourceID(
		id.String(),
	)
}

// -------------------------------------------------------------------------
// Template Identity
// -------------------------------------------------------------------------

func ErrTemplateAlreadyExists(
	propertyID *identifiers.ID,
	channel Channel,
	name string,
) *apperrors.AppError {
	details := map[string]any{
		"channel": channel.String(),

		"name": NormalizeTemplateName(name),
	}

	if propertyID != nil {
		details["property_id"] =
			propertyID.String()
	}

	return apperrors.AlreadyExists(
		resourceNotificationTemplate,
	).WithOperation(
		operationTemplateCreate,
	).WithResource(
		resourceNotificationTemplate,
	).WithDetails(
		details,
	)
}

// -------------------------------------------------------------------------
// Template Validation / Rendering
// -------------------------------------------------------------------------

func ErrInvalidTemplate(
	field string,
	reason string,
) *apperrors.AppError {
	return apperrors.ValidationFailed(
		"notification template contains invalid fields",
		map[string]any{
			field: reason,
		},
	).WithOperation(
		operationTemplateCreate,
	).WithResource(
		resourceNotificationTemplate,
	)
}

func ErrTemplateParse(
	templateID identifiers.ID,
	field string,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operationTemplateRender,
	).WithResource(
		resourceNotificationTemplate,
	).WithResourceID(
		templateID.String(),
	).WithDetails(
		map[string]any{
			"field": field,
		},
	)
}

func ErrTemplateRender(
	templateID identifiers.ID,
	field string,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operationTemplateRender,
	).WithResource(
		resourceNotificationTemplate,
	).WithResourceID(
		templateID.String(),
	).WithDetails(
		map[string]any{
			"field": field,
		},
	)
}

// -------------------------------------------------------------------------
// Persistence
// -------------------------------------------------------------------------

func ErrNotificationPersistence(
	operation string,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operation,
	).WithResource(
		resourceNotification,
	)
}

func ErrTemplatePersistence(
	operation string,
	err error,
) *apperrors.AppError {
	return apperrors.Internal(
		err,
	).WithOperation(
		operation,
	).WithResource(
		resourceNotificationTemplate,
	)
}

// -------------------------------------------------------------------------
// Notification Persistence Convenience
// -------------------------------------------------------------------------

func ErrNotificationCreatePersistence(
	err error,
) *apperrors.AppError {
	return ErrNotificationPersistence(
		operationNotificationCreate,
		err,
	)
}

func ErrNotificationGetPersistence(
	err error,
) *apperrors.AppError {
	return ErrNotificationPersistence(
		operationNotificationGet,
		err,
	)
}

func ErrNotificationListPersistence(
	err error,
) *apperrors.AppError {
	return ErrNotificationPersistence(
		operationNotificationList,
		err,
	)
}

func ErrNotificationLockPersistence(
	err error,
) *apperrors.AppError {
	return ErrNotificationPersistence(
		operationNotificationLock,
		err,
	)
}

func ErrNotificationStartPersistence(
	err error,
) *apperrors.AppError {
	return ErrNotificationPersistence(
		operationNotificationStart,
		err,
	)
}

func ErrNotificationSendPersistence(
	err error,
) *apperrors.AppError {
	return ErrNotificationPersistence(
		operationNotificationSend,
		err,
	)
}

func ErrNotificationFailPersistence(
	err error,
) *apperrors.AppError {
	return ErrNotificationPersistence(
		operationNotificationFail,
		err,
	)
}

func ErrNotificationCancelPersistence(
	err error,
) *apperrors.AppError {
	return ErrNotificationPersistence(
		operationNotificationCancel,
		err,
	)
}

func ErrNotificationQueuePersistence(
	err error,
) *apperrors.AppError {
	return ErrNotificationPersistence(
		operationNotificationQueue,
		err,
	)
}

// -------------------------------------------------------------------------
// Template Persistence Convenience
// -------------------------------------------------------------------------

func ErrTemplateCreatePersistence(
	err error,
) *apperrors.AppError {
	return ErrTemplatePersistence(
		operationTemplateCreate,
		err,
	)
}

func ErrTemplateGetPersistence(
	err error,
) *apperrors.AppError {
	return ErrTemplatePersistence(
		operationTemplateGet,
		err,
	)
}

func ErrTemplateListPersistence(
	err error,
) *apperrors.AppError {
	return ErrTemplatePersistence(
		operationTemplateList,
		err,
	)
}

func ErrTemplateUpdatePersistence(
	err error,
) *apperrors.AppError {
	return ErrTemplatePersistence(
		operationTemplateUpdate,
		err,
	)
}

func ErrTemplateDeletePersistence(
	err error,
) *apperrors.AppError {
	return ErrTemplatePersistence(
		operationTemplateDelete,
		err,
	)
}
