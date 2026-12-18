package notifications

import (
	"context"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

// Repository defines persistence operations required by notifications.
//
// Every operation accepts database.Querier so lifecycle mutations can
// participate in an existing transaction.
type Repository interface {
	// ---------------------------------------------------------------------
	// Template Creation
	// ---------------------------------------------------------------------

	CreateTemplate(
		ctx context.Context,
		db database.Querier,
		template *Template,
	) error

	// ExistsTemplateName reports whether a live template already exists with
	// the same scope, channel, and name.
	//
	// A nil propertyID represents the global template scope.
	ExistsTemplateName(
		ctx context.Context,
		db database.Querier,
		propertyID *identifiers.ID,
		channel Channel,
		name string,
		excludeTemplateID *identifiers.ID,
	) (bool, error)

	// ---------------------------------------------------------------------
	// Template Retrieval
	// ---------------------------------------------------------------------

	GetTemplateByID(
		ctx context.Context,
		db database.Querier,
		templateID identifiers.ID,
	) (*Template, error)

	// GetTemplateByPropertyAndID retrieves a property-owned template.
	GetTemplateByPropertyAndID(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		templateID identifiers.ID,
	) (*Template, error)

	// GetTemplateForProperty resolves a usable template for a property.
	//
	// Implementations should prefer the property-specific template when both
	// property and global templates are potentially relevant.
	GetTemplateForProperty(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		templateID identifiers.ID,
	) (*Template, error)

	// GetTemplateByName resolves an active template using channel/name and
	// optional property scope.
	//
	// When propertyID is non-nil, implementations should prefer:
	//
	//	property template
	//
	// over:
	//
	//	global template
	GetTemplateByName(
		ctx context.Context,
		db database.Querier,
		propertyID *identifiers.ID,
		channel Channel,
		name string,
	) (*Template, error)

	// ---------------------------------------------------------------------
	// Template Listing
	// ---------------------------------------------------------------------

	ListTemplates(
		ctx context.Context,
		db database.Querier,
		filter TemplateListFilter,
		page pagination.Params,
	) ([]Template, int64, error)

	// ---------------------------------------------------------------------
	// Template Mutation
	// ---------------------------------------------------------------------

	UpdateTemplate(
		ctx context.Context,
		db database.Querier,
		templateID identifiers.ID,
		input UpdateTemplateInput,
		updatedAt time.Time,
	) error

	SoftDeleteTemplate(
		ctx context.Context,
		db database.Querier,
		templateID identifiers.ID,
		deletedAt time.Time,
	) error

	// ---------------------------------------------------------------------
	// Notification Creation / Identity
	// ---------------------------------------------------------------------

	CreateNotification(
		ctx context.Context,
		db database.Querier,
		notification *Notification,
	) error

	// GetNotificationByIdempotencyKey retrieves a live notification associated
	// with an idempotency key in the supplied scope.
	//
	// A nil propertyID represents the global/system scope.
	GetNotificationByIdempotencyKey(
		ctx context.Context,
		db database.Querier,
		propertyID *identifiers.ID,
		idempotencyKey string,
	) (*Notification, error)

	// ExistsProviderMessage reports whether an external provider message
	// reference is already attached to another live notification.
	ExistsProviderMessage(
		ctx context.Context,
		db database.Querier,
		provider string,
		providerMessageID string,
		excludeNotificationID *identifiers.ID,
	) (bool, error)

	// ---------------------------------------------------------------------
	// Notification Retrieval / Locking
	// ---------------------------------------------------------------------

	GetNotificationByID(
		ctx context.Context,
		db database.Querier,
		notificationID identifiers.ID,
	) (*Notification, error)

	GetNotificationByPropertyAndID(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		notificationID identifiers.ID,
	) (*Notification, error)

	// GetNotificationForUpdate obtains a row-level lock for lifecycle
	// transitions.
	GetNotificationForUpdate(
		ctx context.Context,
		db database.Querier,
		notificationID identifiers.ID,
	) (*Notification, error)

	// GetPropertyNotificationForUpdate obtains a row-level lock while also
	// enforcing the property boundary.
	GetPropertyNotificationForUpdate(
		ctx context.Context,
		db database.Querier,
		propertyID identifiers.ID,
		notificationID identifiers.ID,
	) (*Notification, error)

	// ---------------------------------------------------------------------
	// Notification Listing
	// ---------------------------------------------------------------------

	ListNotifications(
		ctx context.Context,
		db database.Querier,
		filter NotificationListFilter,
		page pagination.Params,
	) ([]Notification, int64, error)

	// ---------------------------------------------------------------------
	// Queue Acquisition
	// ---------------------------------------------------------------------

	// AcquireReady locks and returns notifications that are currently eligible
	// for processing.
	//
	// Implementations intended for concurrent PostgreSQL workers should use
	// row locking with SKIP LOCKED so workers do not acquire the same rows.
	//
	// Eligible rows include:
	//
	//	PENDING:
	//	    scheduled_at <= ReadyAt
	//
	//	FAILED:
	//	    next_attempt_at <= ReadyAt
	//	    attempt_count < max_attempts
	//
	// The caller must keep the transaction open while transitioning acquired
	// rows to PROCESSING.
	AcquireReady(
		ctx context.Context,
		db database.Querier,
		filter QueueFilter,
	) ([]Notification, error)

	// ---------------------------------------------------------------------
	// Delivery Lifecycle
	// ---------------------------------------------------------------------

	// StartDelivery transitions an eligible notification to PROCESSING and
	// increments attempt_count exactly once for the new attempt.
	//
	// Expected transitions:
	//
	//	PENDING -> PROCESSING
	//
	//	FAILED  -> PROCESSING
	//
	// A FAILED notification is eligible only while attempts remain and
	// next_attempt_at has become due.
	StartDelivery(
		ctx context.Context,
		db database.Querier,
		notificationID identifiers.ID,
		input StartDeliveryInput,
		processingAt time.Time,
	) error

	// MarkSent transitions:
	//
	//	PROCESSING -> SENT
	//
	// and persists the final provider reference.
	MarkSent(
		ctx context.Context,
		db database.Querier,
		notificationID identifiers.ID,
		input MarkSentInput,
		sentAt time.Time,
	) error

	// MarkFailed transitions:
	//
	//	PROCESSING -> FAILED
	//
	// next_attempt_at is set only when another attempt should be scheduled.
	MarkFailed(
		ctx context.Context,
		db database.Querier,
		notificationID identifiers.ID,
		input MarkFailedInput,
		failedAt time.Time,
	) error

	// Cancel transitions a PENDING or FAILED notification to CANCELLED.
	Cancel(
		ctx context.Context,
		db database.Querier,
		notificationID identifiers.ID,
		input CancelInput,
		cancelledAt time.Time,
	) error

	// ---------------------------------------------------------------------
	// Administrative Deletion
	// ---------------------------------------------------------------------

	// SoftDeleteNotification is intended only for eligible terminal records
	// according to service policy.
	SoftDeleteNotification(
		ctx context.Context,
		db database.Querier,
		notificationID identifiers.ID,
		deletedAt time.Time,
	) error
}
