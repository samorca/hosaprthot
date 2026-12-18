package notifications

import (
	"context"
	"encoding/json"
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
	notificationsSQLStateUniqueViolation = "23505"

	constraintTemplateGlobalName = "notification_templates_global_name_uidx"

	constraintTemplatePropertyName = "notification_templates_property_name_uidx"

	constraintNotificationPropertyIdempotency = "notifications_property_idempotency_uidx"

	constraintNotificationGlobalIdempotency = "notifications_global_idempotency_uidx"

	constraintNotificationProviderReference = "notifications_provider_reference_uidx"
)

const notificationColumns = `
	id,
	property_id,
	template_id,
	channel,
	status,
	recipient_name,
	recipient_address,
	subject,
	text_body,
	html_body,
	resource_type,
	resource_id,
	idempotency_key,
	provider,
	provider_message_id,
	metadata,
	attempt_count,
	max_attempts,
	scheduled_at,
	processing_at,
	sent_at,
	failed_at,
	cancelled_at,
	next_attempt_at,
	failure_code,
	failure_message,
	created_at,
	updated_at,
	deleted_at
`

const notificationTemplateColumns = `
	id,
	property_id,
	name,
	channel,
	subject_template,
	text_template,
	html_template,
	active,
	created_at,
	updated_at,
	deleted_at
`

// PostgresRepository implements Repository using PostgreSQL and pgx.
type PostgresRepository struct{}

// NewPostgresRepository creates the PostgreSQL notification repository.
func NewPostgresRepository() *PostgresRepository {
	return &PostgresRepository{}
}

var _ Repository = (*PostgresRepository)(nil)

// -------------------------------------------------------------------------
// Template Creation
// -------------------------------------------------------------------------

func (r *PostgresRepository) CreateTemplate(
	ctx context.Context,
	db database.Querier,
	template *Template,
) error {
	if template == nil {
		return ErrTemplateCreatePersistence(
			errors.New(
				"notification template must not be nil",
			),
		)
	}

	const query = `
		INSERT INTO notification_templates (
			id,
			property_id,
			name,
			channel,
			subject_template,
			text_template,
			html_template,
			active,
			created_at,
			updated_at,
			deleted_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, $11
		)
	`

	_, err := db.Exec(
		ctx,
		query,
		template.ID.String(),
		notificationsOptionalIdentifier(
			template.PropertyID,
		),
		NormalizeTemplateName(
			template.Name,
		),
		template.Channel.String(),
		notificationsOptionalString(
			template.SubjectTemplate,
		),
		template.TextTemplate,
		notificationsOptionalString(
			template.HTMLTemplate,
		),
		template.Active,
		template.CreatedAt,
		template.UpdatedAt,
		template.DeletedAt,
	)
	if err != nil {
		return translateTemplateWriteError(
			err,
			template,
		)
	}

	return nil
}

func (r *PostgresRepository) ExistsTemplateName(
	ctx context.Context,
	db database.Querier,
	propertyID *identifiers.ID,
	channel Channel,
	name string,
	excludeTemplateID *identifiers.ID,
) (bool, error) {
	args := make([]any, 0, 4)

	query := `
		SELECT EXISTS (
			SELECT 1
			FROM notification_templates
			WHERE channel = $1
			  AND name = $2
			  AND deleted_at IS NULL
	`

	args = append(
		args,
		channel.String(),
		NormalizeTemplateName(name),
	)

	next := 3

	if propertyID == nil {
		query += `
			  AND property_id IS NULL
		`
	} else {
		query += fmt.Sprintf(
			" AND property_id = $%d",
			next,
		)

		args = append(
			args,
			propertyID.String(),
		)

		next++
	}

	if excludeTemplateID != nil {
		query += fmt.Sprintf(
			" AND id <> $%d",
			next,
		)

		args = append(
			args,
			excludeTemplateID.String(),
		)
	}

	query += ")"

	var exists bool

	if err := db.QueryRow(
		ctx,
		query,
		args...,
	).Scan(&exists); err != nil {
		return false,
			ErrTemplateGetPersistence(err)
	}

	return exists, nil
}

// -------------------------------------------------------------------------
// Template Retrieval
// -------------------------------------------------------------------------

func (r *PostgresRepository) GetTemplateByID(
	ctx context.Context,
	db database.Querier,
	templateID identifiers.ID,
) (*Template, error) {
	query := `
		SELECT
			` + notificationTemplateColumns + `
		FROM notification_templates
		WHERE id = $1
	`

	template, err := scanNotificationTemplate(
		db.QueryRow(
			ctx,
			query,
			templateID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTemplateNotFound(
				templateID,
			)
		}

		return nil, ErrTemplateGetPersistence(err)
	}

	return template, nil
}

func (r *PostgresRepository) GetTemplateByPropertyAndID(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	templateID identifiers.ID,
) (*Template, error) {
	query := `
		SELECT
			` + notificationTemplateColumns + `
		FROM notification_templates
		WHERE property_id = $1
		  AND id = $2
	`

	template, err := scanNotificationTemplate(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			templateID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTemplatePropertyMismatch()
		}

		return nil, ErrTemplateGetPersistence(err)
	}

	return template, nil
}

func (r *PostgresRepository) GetTemplateForProperty(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	templateID identifiers.ID,
) (*Template, error) {
	query := `
		SELECT
			` + notificationTemplateColumns + `
		FROM notification_templates
		WHERE id = $1
		  AND (
				property_id = $2
				OR property_id IS NULL
		  )
		ORDER BY
			CASE
				WHEN property_id = $2 THEN 0
				ELSE 1
			END
		LIMIT 1
	`

	template, err := scanNotificationTemplate(
		db.QueryRow(
			ctx,
			query,
			templateID.String(),
			propertyID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTemplatePropertyMismatch()
		}

		return nil, ErrTemplateGetPersistence(err)
	}

	return template, nil
}

func (r *PostgresRepository) GetTemplateByName(
	ctx context.Context,
	db database.Querier,
	propertyID *identifiers.ID,
	channel Channel,
	name string,
) (*Template, error) {
	args := []any{
		channel.String(),
		NormalizeTemplateName(name),
	}

	query := `
		SELECT
			` + notificationTemplateColumns + `
		FROM notification_templates
		WHERE channel = $1
		  AND name = $2
		  AND active = true
		  AND deleted_at IS NULL
	`

	if propertyID == nil {
		query += `
		  AND property_id IS NULL
		  LIMIT 1
		`
	} else {
		query += `
		  AND (
				property_id = $3
				OR property_id IS NULL
		  )
		  ORDER BY
			CASE
				WHEN property_id = $3 THEN 0
				ELSE 1
			END
		  LIMIT 1
		`

		args = append(
			args,
			propertyID.String(),
		)
	}

	template, err := scanNotificationTemplate(
		db.QueryRow(
			ctx,
			query,
			args...,
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTemplateNotFound(
				identifiers.ID(""),
			)
		}

		return nil, ErrTemplateGetPersistence(err)
	}

	return template, nil
}

// -------------------------------------------------------------------------
// Template Listing
// -------------------------------------------------------------------------

func (r *PostgresRepository) ListTemplates(
	ctx context.Context,
	db database.Querier,
	filter TemplateListFilter,
	page pagination.Params,
) ([]Template, int64, error) {
	where, args :=
		buildTemplateWhere(filter)

	var total int64

	if err := db.QueryRow(
		ctx,
		"SELECT COUNT(*) FROM notification_templates "+where,
		args...,
	).Scan(&total); err != nil {
		return nil, 0,
			ErrTemplateListPersistence(err)
	}

	if total == 0 {
		return []Template{}, 0, nil
	}

	query := fmt.Sprintf(
		`
			SELECT %s
			FROM notification_templates
			%s
			ORDER BY name ASC, created_at DESC, id DESC
			LIMIT $%d OFFSET $%d
		`,
		notificationTemplateColumns,
		where,
		len(args)+1,
		len(args)+2,
	)

	queryArgs := append(
		append([]any(nil), args...),
		page.Limit(),
		page.Offset(),
	)

	templates, err :=
		queryNotificationTemplates(
			ctx,
			db,
			query,
			queryArgs...,
		)
	if err != nil {
		return nil, 0, err
	}

	return templates, total, nil
}

// -------------------------------------------------------------------------
// Template Mutation
// -------------------------------------------------------------------------

func (r *PostgresRepository) UpdateTemplate(
	ctx context.Context,
	db database.Querier,
	templateID identifiers.ID,
	input UpdateTemplateInput,
	updatedAt time.Time,
) error {
	const query = `
		UPDATE notification_templates
		SET
			subject_template = $2,
			text_template = $3,
			html_template = $4,
			active = $5,
			updated_at = $6
		WHERE id = $1
		  AND deleted_at IS NULL
	`

	tag, err := db.Exec(
		ctx,
		query,
		templateID.String(),
		notificationsOptionalString(
			input.SubjectTemplate,
		),
		input.TextTemplate,
		notificationsOptionalString(
			input.HTMLTemplate,
		),
		input.Active,
		updatedAt,
	)
	if err != nil {
		return ErrTemplateUpdatePersistence(err)
	}

	if tag.RowsAffected() == 0 {
		return ErrTemplateNotFound(templateID)
	}

	return nil
}

func (r *PostgresRepository) SoftDeleteTemplate(
	ctx context.Context,
	db database.Querier,
	templateID identifiers.ID,
	deletedAt time.Time,
) error {
	const query = `
		UPDATE notification_templates
		SET
			deleted_at = $2,
			updated_at = $2,
			active = false
		WHERE id = $1
		  AND deleted_at IS NULL
	`

	tag, err := db.Exec(
		ctx,
		query,
		templateID.String(),
		deletedAt,
	)
	if err != nil {
		return ErrTemplateDeletePersistence(err)
	}

	if tag.RowsAffected() == 0 {
		return ErrTemplateNotFound(templateID)
	}

	return nil
}

// -------------------------------------------------------------------------
// Notification Creation / Identity
// -------------------------------------------------------------------------

func (r *PostgresRepository) CreateNotification(
	ctx context.Context,
	db database.Querier,
	notification *Notification,
) error {
	if notification == nil {
		return ErrNotificationCreatePersistence(
			errors.New(
				"notification must not be nil",
			),
		)
	}

	metadata, err :=
		marshalNotificationMetadata(
			notification.Metadata,
		)
	if err != nil {
		return ErrNotificationCreatePersistence(
			err,
		)
	}

	const query = `
		INSERT INTO notifications (
			id,
			property_id,
			template_id,
			channel,
			status,
			recipient_name,
			recipient_address,
			subject,
			text_body,
			html_body,
			resource_type,
			resource_id,
			idempotency_key,
			provider,
			provider_message_id,
			metadata,
			attempt_count,
			max_attempts,
			scheduled_at,
			processing_at,
			sent_at,
			failed_at,
			cancelled_at,
			next_attempt_at,
			failure_code,
			failure_message,
			created_at,
			updated_at,
			deleted_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $12, $13,
			$14, $15, $16::jsonb, $17, $18,
			$19, $20, $21, $22, $23, $24,
			$25, $26, $27, $28, $29
		)
	`

	_, err = db.Exec(
		ctx,
		query,
		notification.ID.String(),
		notificationsOptionalIdentifier(
			notification.PropertyID,
		),
		notificationsOptionalIdentifier(
			notification.TemplateID,
		),
		notification.Channel.String(),
		notification.Status.String(),
		notificationsOptionalString(
			notification.Recipient.Name,
		),
		notification.Recipient.Address,
		notificationsOptionalString(
			notification.Subject,
		),
		notification.TextBody,
		notificationsOptionalString(
			notification.HTMLBody,
		),
		notificationsOptionalString(
			notification.ResourceType,
		),
		notificationsOptionalString(
			notification.ResourceID,
		),
		notificationsOptionalString(
			notification.IdempotencyKey,
		),
		notificationsOptionalProvider(
			notification.Provider,
		),
		notificationsOptionalString(
			notification.ProviderMessageID,
		),
		metadata,
		notification.AttemptCount,
		notification.MaxAttempts,
		notification.ScheduledAt,
		notification.ProcessingAt,
		notification.SentAt,
		notification.FailedAt,
		notification.CancelledAt,
		notification.NextAttemptAt,
		notificationsOptionalString(
			notification.FailureCode,
		),
		notificationsOptionalString(
			notification.FailureMessage,
		),
		notification.CreatedAt,
		notification.UpdatedAt,
		notification.DeletedAt,
	)
	if err != nil {
		return translateNotificationWriteError(
			err,
			notification,
		)
	}

	return nil
}

func (r *PostgresRepository) GetNotificationByIdempotencyKey(
	ctx context.Context,
	db database.Querier,
	propertyID *identifiers.ID,
	idempotencyKey string,
) (*Notification, error) {
	args := []any{
		strings.TrimSpace(idempotencyKey),
	}

	query := `
		SELECT
			` + notificationColumns + `
		FROM notifications
		WHERE idempotency_key = $1
		  AND deleted_at IS NULL
	`

	if propertyID == nil {
		query += `
		  AND property_id IS NULL
		`
	} else {
		query += `
		  AND property_id = $2
		`

		args = append(
			args,
			propertyID.String(),
		)
	}

	notification, err :=
		scanNotification(
			db.QueryRow(
				ctx,
				query,
				args...,
			),
		)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotificationNotFound(
				identifiers.ID(""),
			)
		}

		return nil,
			ErrNotificationGetPersistence(err)
	}

	return notification, nil
}

func (r *PostgresRepository) ExistsProviderMessage(
	ctx context.Context,
	db database.Querier,
	provider string,
	providerMessageID string,
	excludeNotificationID *identifiers.ID,
) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM notifications
			WHERE provider = $1
			  AND provider_message_id = $2
			  AND deleted_at IS NULL
	`

	args := []any{
		NormalizeProvider(provider),
		strings.TrimSpace(
			providerMessageID,
		),
	}

	if excludeNotificationID != nil {
		query += `
			  AND id <> $3
		`

		args = append(
			args,
			excludeNotificationID.String(),
		)
	}

	query += ")"

	var exists bool

	if err := db.QueryRow(
		ctx,
		query,
		args...,
	).Scan(&exists); err != nil {
		return false,
			ErrNotificationGetPersistence(err)
	}

	return exists, nil
}

// -------------------------------------------------------------------------
// Notification Retrieval / Locking
// -------------------------------------------------------------------------

func (r *PostgresRepository) GetNotificationByID(
	ctx context.Context,
	db database.Querier,
	notificationID identifiers.ID,
) (*Notification, error) {
	return r.getNotification(
		ctx,
		db,
		nil,
		notificationID,
		false,
	)
}

func (r *PostgresRepository) GetNotificationByPropertyAndID(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	notificationID identifiers.ID,
) (*Notification, error) {
	return r.getNotification(
		ctx,
		db,
		&propertyID,
		notificationID,
		false,
	)
}

func (r *PostgresRepository) GetNotificationForUpdate(
	ctx context.Context,
	db database.Querier,
	notificationID identifiers.ID,
) (*Notification, error) {
	return r.getNotification(
		ctx,
		db,
		nil,
		notificationID,
		true,
	)
}

func (r *PostgresRepository) GetPropertyNotificationForUpdate(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	notificationID identifiers.ID,
) (*Notification, error) {
	return r.getNotification(
		ctx,
		db,
		&propertyID,
		notificationID,
		true,
	)
}

func (r *PostgresRepository) getNotification(
	ctx context.Context,
	db database.Querier,
	propertyID *identifiers.ID,
	notificationID identifiers.ID,
	lock bool,
) (*Notification, error) {
	query := `
		SELECT
			` + notificationColumns + `
		FROM notifications
		WHERE id = $1
	`

	args := []any{
		notificationID.String(),
	}

	if propertyID != nil {
		query += `
		  AND property_id = $2
		`

		args = append(
			args,
			propertyID.String(),
		)
	}

	if lock {
		query += " FOR UPDATE"
	}

	notification, err :=
		scanNotification(
			db.QueryRow(
				ctx,
				query,
				args...,
			),
		)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			if propertyID != nil {
				return nil,
					ErrNotificationPropertyMismatch()
			}

			return nil,
				ErrNotificationNotFound(
					notificationID,
				)
		}

		if lock {
			return nil,
				ErrNotificationLockPersistence(
					err,
				)
		}

		return nil,
			ErrNotificationGetPersistence(err)
	}

	return notification, nil
}

// -------------------------------------------------------------------------
// Notification Listing
// -------------------------------------------------------------------------

func (r *PostgresRepository) ListNotifications(
	ctx context.Context,
	db database.Querier,
	filter NotificationListFilter,
	page pagination.Params,
) ([]Notification, int64, error) {
	where, args :=
		buildNotificationWhere(filter)

	var total int64

	if err := db.QueryRow(
		ctx,
		"SELECT COUNT(*) FROM notifications "+where,
		args...,
	).Scan(&total); err != nil {
		return nil, 0,
			ErrNotificationListPersistence(err)
	}

	if total == 0 {
		return []Notification{}, 0, nil
	}

	query := fmt.Sprintf(
		`
			SELECT %s
			FROM notifications
			%s
			ORDER BY created_at DESC, id DESC
			LIMIT $%d OFFSET $%d
		`,
		notificationColumns,
		where,
		len(args)+1,
		len(args)+2,
	)

	queryArgs := append(
		append([]any(nil), args...),
		page.Limit(),
		page.Offset(),
	)

	notifications, err :=
		queryNotifications(
			ctx,
			db,
			query,
			queryArgs...,
		)
	if err != nil {
		return nil, 0, err
	}

	return notifications, total, nil
}

// -------------------------------------------------------------------------
// Queue Acquisition
// -------------------------------------------------------------------------

func (r *PostgresRepository) AcquireReady(
	ctx context.Context,
	db database.Querier,
	filter QueueFilter,
) ([]Notification, error) {
	const query = `
		SELECT
			` + notificationColumns + `
		FROM notifications
		WHERE channel = $1
		  AND deleted_at IS NULL
		  AND (
				(
					status = 'PENDING'
					AND scheduled_at <= $2
				)
				OR
				(
					status = 'FAILED'
					AND next_attempt_at IS NOT NULL
					AND next_attempt_at <= $2
					AND attempt_count < max_attempts
				)
		  )
		ORDER BY
			CASE
				WHEN status = 'FAILED'
					THEN next_attempt_at
				ELSE scheduled_at
			END ASC,
			created_at ASC,
			id ASC
		LIMIT $3
		FOR UPDATE SKIP LOCKED
	`

	notifications, err :=
		queryNotifications(
			ctx,
			db,
			query,
			filter.Channel.String(),
			filter.ReadyAt.UTC(),
			filter.Limit,
		)
	if err != nil {
		return nil,
			ErrNotificationQueuePersistence(err)
	}

	return notifications, nil
}

// -------------------------------------------------------------------------
// Delivery Lifecycle
// -------------------------------------------------------------------------

func (r *PostgresRepository) StartDelivery(
	ctx context.Context,
	db database.Querier,
	notificationID identifiers.ID,
	input StartDeliveryInput,
	processingAt time.Time,
) error {
	const query = `
		UPDATE notifications
		SET
			status = 'PROCESSING',

			provider =
				COALESCE($2, provider),

			provider_message_id =
				COALESCE(
					$3,
					provider_message_id
				),

			attempt_count =
				attempt_count + 1,

			processing_at = $4,

			sent_at = NULL,
			failed_at = NULL,
			cancelled_at = NULL,
			next_attempt_at = NULL,

			failure_code = NULL,
			failure_message = NULL,

			updated_at = $4

		WHERE id = $1
		  AND deleted_at IS NULL

		  AND attempt_count < max_attempts

		  AND (
				(
					status = 'PENDING'
					AND scheduled_at <= $4
				)
				OR
				(
					status = 'FAILED'
					AND next_attempt_at IS NOT NULL
					AND next_attempt_at <= $4
				)
		  )
	`

	tag, err := db.Exec(
		ctx,
		query,
		notificationID.String(),
		notificationsOptionalProvider(
			input.Provider,
		),
		notificationsOptionalString(
			input.ProviderMessageID,
		),
		processingAt,
	)
	if err != nil {
		return translateNotificationTransitionError(
			err,
			operationNotificationStart,
		)
	}

	if tag.RowsAffected() != 0 {
		return nil
	}

	return r.notificationTransitionStateError(
		ctx,
		db,
		notificationID,
		StatusProcessing,
		processingAt,
	)
}

func (r *PostgresRepository) MarkSent(
	ctx context.Context,
	db database.Querier,
	notificationID identifiers.ID,
	input MarkSentInput,
	sentAt time.Time,
) error {
	const query = `
		UPDATE notifications
		SET
			status = 'SENT',

			provider =
				COALESCE($2, provider),

			provider_message_id =
				COALESCE(
					$3,
					provider_message_id
				),

			sent_at = $4,

			failed_at = NULL,
			cancelled_at = NULL,
			next_attempt_at = NULL,

			failure_code = NULL,
			failure_message = NULL,

			updated_at = $4

		WHERE id = $1
		  AND status = 'PROCESSING'
		  AND deleted_at IS NULL
	`

	tag, err := db.Exec(
		ctx,
		query,
		notificationID.String(),
		notificationsOptionalProvider(
			input.Provider,
		),
		notificationsOptionalString(
			input.ProviderMessageID,
		),
		sentAt,
	)
	if err != nil {
		return translateNotificationTransitionError(
			err,
			operationNotificationSend,
		)
	}

	if tag.RowsAffected() != 0 {
		return nil
	}

	return r.notificationTransitionStateError(
		ctx,
		db,
		notificationID,
		StatusSent,
		sentAt,
	)
}

func (r *PostgresRepository) MarkFailed(
	ctx context.Context,
	db database.Querier,
	notificationID identifiers.ID,
	input MarkFailedInput,
	failedAt time.Time,
) error {
	const query = `
		UPDATE notifications
		SET
			status = 'FAILED',

			failed_at = $4,

			sent_at = NULL,
			cancelled_at = NULL,

			next_attempt_at = $3,

			failure_code = $2,
			failure_message = $5,

			updated_at = $4

		WHERE id = $1
		  AND status = 'PROCESSING'
		  AND deleted_at IS NULL
	`

	tag, err := db.Exec(
		ctx,
		query,
		notificationID.String(),
		notificationsOptionalString(
			input.FailureCode,
		),
		input.NextAttemptAt,
		failedAt,
		notificationsOptionalString(
			input.FailureMessage,
		),
	)
	if err != nil {
		return ErrNotificationFailPersistence(
			err,
		)
	}

	if tag.RowsAffected() != 0 {
		return nil
	}

	return r.notificationTransitionStateError(
		ctx,
		db,
		notificationID,
		StatusFailed,
		failedAt,
	)
}

func (r *PostgresRepository) Cancel(
	ctx context.Context,
	db database.Querier,
	notificationID identifiers.ID,
	input CancelInput,
	cancelledAt time.Time,
) error {
	const query = `
		UPDATE notifications
		SET
			status = 'CANCELLED',

			cancelled_at = $3,

			sent_at = NULL,
			failed_at = NULL,
			next_attempt_at = NULL,

			failure_code = NULL,

			failure_message =
				COALESCE(
					$2,
					failure_message
				),

			updated_at = $3

		WHERE id = $1
		  AND status IN (
				'PENDING',
				'FAILED'
		  )
		  AND deleted_at IS NULL
	`

	tag, err := db.Exec(
		ctx,
		query,
		notificationID.String(),
		notificationsOptionalString(
			input.Reason,
		),
		cancelledAt,
	)
	if err != nil {
		return ErrNotificationCancelPersistence(
			err,
		)
	}

	if tag.RowsAffected() != 0 {
		return nil
	}

	return r.notificationTransitionStateError(
		ctx,
		db,
		notificationID,
		StatusCancelled,
		cancelledAt,
	)
}

// -------------------------------------------------------------------------
// Administrative Deletion
// -------------------------------------------------------------------------

func (r *PostgresRepository) SoftDeleteNotification(
	ctx context.Context,
	db database.Querier,
	notificationID identifiers.ID,
	deletedAt time.Time,
) error {
	const query = `
		UPDATE notifications
		SET
			deleted_at = $2,
			updated_at = $2

		WHERE id = $1
		  AND status IN (
				'SENT',
				'CANCELLED'
		  )
		  AND deleted_at IS NULL
	`

	tag, err := db.Exec(
		ctx,
		query,
		notificationID.String(),
		deletedAt,
	)
	if err != nil {
		return ErrNotificationPersistence(
			operationNotificationCancel,
			err,
		)
	}

	if tag.RowsAffected() == 0 {
		return ErrNotificationNotFound(
			notificationID,
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Notification Transition Diagnosis
// -------------------------------------------------------------------------

func (r *PostgresRepository) notificationTransitionStateError(
	ctx context.Context,
	db database.Querier,
	notificationID identifiers.ID,
	target Status,
	now time.Time,
) error {
	notification, err :=
		r.GetNotificationByID(
			ctx,
			db,
			notificationID,
		)
	if err != nil {
		return err
	}

	if notification.IsDeleted() {
		return ErrNotificationDeleted(
			notificationID,
		)
	}

	switch notification.Status {
	case StatusProcessing:
		if target == StatusProcessing {
			return ErrNotificationAlreadyProcessing(
				notificationID,
			)
		}

	case StatusSent:
		return ErrNotificationAlreadySent(
			notificationID,
		)

	case StatusCancelled:
		return ErrNotificationAlreadyCancelled(
			notificationID,
		)
	}

	if target == StatusProcessing {
		if notification.AttemptCount >=
			notification.MaxAttempts {
			return ErrNotificationRetryExhausted(
				notificationID,
				notification.AttemptCount,
				notification.MaxAttempts,
			)
		}

		readyAt := notification.ReadyAt()

		if readyAt.After(now) {
			return ErrNotificationNotReady(
				notificationID,
				readyAt.Format(
					time.RFC3339,
				),
			)
		}
	}

	if target == StatusSent &&
		notification.Status !=
			StatusProcessing {
		return ErrNotificationNotProcessing(
			notificationID,
			notification.Status,
		)
	}

	if target == StatusFailed &&
		notification.Status !=
			StatusProcessing {
		return ErrNotificationNotProcessing(
			notificationID,
			notification.Status,
		)
	}

	if target == StatusCancelled {
		return ErrNotificationCannotCancel(
			notificationID,
			notification.Status,
		)
	}

	return ErrInvalidNotificationTransition(
		notification.Status,
		target,
	)
}

// -------------------------------------------------------------------------
// Notification Filters
// -------------------------------------------------------------------------

func buildNotificationWhere(
	filter NotificationListFilter,
) (string, []any) {
	conditions := make(
		[]string,
		0,
		12,
	)

	args := make(
		[]any,
		0,
		10,
	)

	add := func(value any) string {
		args = append(args, value)

		return fmt.Sprintf(
			"$%d",
			len(args),
		)
	}

	if filter.PropertyID != nil {
		conditions = append(
			conditions,
			"property_id = "+
				add(
					filter.PropertyID.String(),
				),
		)
	}

	if !filter.IncludeDeleted {
		conditions = append(
			conditions,
			"deleted_at IS NULL",
		)
	}

	if filter.Channel != nil {
		conditions = append(
			conditions,
			"channel = "+
				add(
					filter.Channel.String(),
				),
		)
	}

	if filter.Status != nil {
		conditions = append(
			conditions,
			"status = "+
				add(
					filter.Status.String(),
				),
		)
	}

	if filter.RecipientAddress != nil {
		conditions = append(
			conditions,
			"recipient_address = "+
				add(
					*filter.RecipientAddress,
				),
		)
	}

	if filter.ResourceType != nil {
		conditions = append(
			conditions,
			"resource_type = "+
				add(
					*filter.ResourceType,
				),
		)
	}

	if filter.ResourceID != nil {
		conditions = append(
			conditions,
			"resource_id = "+
				add(
					*filter.ResourceID,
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

	if filter.ScheduledFrom != nil {
		conditions = append(
			conditions,
			"scheduled_at >= "+
				add(
					filter.ScheduledFrom.UTC(),
				),
		)
	}

	if filter.ScheduledTo != nil {
		conditions = append(
			conditions,
			"scheduled_at <= "+
				add(
					filter.ScheduledTo.UTC(),
				),
		)
	}

	return notificationsWhere(
		conditions,
		args,
	)
}

// -------------------------------------------------------------------------
// Template Filters
// -------------------------------------------------------------------------

func buildTemplateWhere(
	filter TemplateListFilter,
) (string, []any) {
	conditions := make(
		[]string,
		0,
		8,
	)

	args := make(
		[]any,
		0,
		6,
	)

	add := func(value any) string {
		args = append(args, value)

		return fmt.Sprintf(
			"$%d",
			len(args),
		)
	}

	if filter.PropertyID != nil {
		if filter.IncludeGlobal {
			placeholder :=
				add(
					filter.PropertyID.String(),
				)

			conditions = append(
				conditions,
				"("+
					"property_id = "+
					placeholder+
					" OR property_id IS NULL)",
			)
		} else {
			conditions = append(
				conditions,
				"property_id = "+
					add(
						filter.PropertyID.String(),
					),
			)
		}
	} else if !filter.IncludeGlobal {
		conditions = append(
			conditions,
			"property_id IS NULL",
		)
	}

	if !filter.IncludeDeleted {
		conditions = append(
			conditions,
			"deleted_at IS NULL",
		)
	}

	if filter.Channel != nil {
		conditions = append(
			conditions,
			"channel = "+
				add(
					filter.Channel.String(),
				),
		)
	}

	if filter.Name != nil {
		conditions = append(
			conditions,
			"name = "+
				add(
					NormalizeTemplateName(
						*filter.Name,
					),
				),
		)
	}

	if filter.Active != nil {
		conditions = append(
			conditions,
			"active = "+
				add(
					*filter.Active,
				),
		)
	}

	return notificationsWhere(
		conditions,
		args,
	)
}

func notificationsWhere(
	conditions []string,
	args []any,
) (string, []any) {
	if len(conditions) == 0 {
		return "", args
	}

	return "WHERE " +
			strings.Join(
				conditions,
				" AND ",
			),
		args
}

// -------------------------------------------------------------------------
// Query Collections
// -------------------------------------------------------------------------

func queryNotifications(
	ctx context.Context,
	db database.Querier,
	query string,
	args ...any,
) ([]Notification, error) {
	rows, err := db.Query(
		ctx,
		query,
		args...,
	)
	if err != nil {
		return nil,
			ErrNotificationListPersistence(
				err,
			)
	}
	defer rows.Close()

	result := make(
		[]Notification,
		0,
	)

	for rows.Next() {
		notification, scanErr :=
			scanNotification(rows)
		if scanErr != nil {
			return nil,
				ErrNotificationListPersistence(
					scanErr,
				)
		}

		result = append(
			result,
			*notification,
		)
	}

	if err := rows.Err(); err != nil {
		return nil,
			ErrNotificationListPersistence(err)
	}

	return result, nil
}

func queryNotificationTemplates(
	ctx context.Context,
	db database.Querier,
	query string,
	args ...any,
) ([]Template, error) {
	rows, err := db.Query(
		ctx,
		query,
		args...,
	)
	if err != nil {
		return nil,
			ErrTemplateListPersistence(err)
	}
	defer rows.Close()

	result := make(
		[]Template,
		0,
	)

	for rows.Next() {
		template, scanErr :=
			scanNotificationTemplate(rows)
		if scanErr != nil {
			return nil,
				ErrTemplateListPersistence(
					scanErr,
				)
		}

		result = append(
			result,
			*template,
		)
	}

	if err := rows.Err(); err != nil {
		return nil,
			ErrTemplateListPersistence(err)
	}

	return result, nil
}

// -------------------------------------------------------------------------
// Notification Scanner
// -------------------------------------------------------------------------

func scanNotification(
	row pgx.Row,
) (*Notification, error) {
	var notification Notification

	var id string

	var propertyID *string
	var templateID *string

	var channel string
	var status string

	var metadataJSON []byte

	if err := row.Scan(
		&id,
		&propertyID,
		&templateID,
		&channel,
		&status,
		&notification.Recipient.Name,
		&notification.Recipient.Address,
		&notification.Subject,
		&notification.TextBody,
		&notification.HTMLBody,
		&notification.ResourceType,
		&notification.ResourceID,
		&notification.IdempotencyKey,
		&notification.Provider,
		&notification.ProviderMessageID,
		&metadataJSON,
		&notification.AttemptCount,
		&notification.MaxAttempts,
		&notification.ScheduledAt,
		&notification.ProcessingAt,
		&notification.SentAt,
		&notification.FailedAt,
		&notification.CancelledAt,
		&notification.NextAttemptAt,
		&notification.FailureCode,
		&notification.FailureMessage,
		&notification.CreatedAt,
		&notification.UpdatedAt,
		&notification.DeletedAt,
	); err != nil {
		return nil, err
	}

	parsedID, err :=
		parseNotificationID(
			id,
			"notification",
		)
	if err != nil {
		return nil, err
	}

	parsedPropertyID, err :=
		parseOptionalNotificationID(
			propertyID,
			"property",
		)
	if err != nil {
		return nil, err
	}

	parsedTemplateID, err :=
		parseOptionalNotificationID(
			templateID,
			"template",
		)
	if err != nil {
		return nil, err
	}

	parsedChannel :=
		ParseChannel(channel)

	if !parsedChannel.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored notification channel %q",
			channel,
		)
	}

	parsedStatus :=
		ParseStatus(status)

	if !parsedStatus.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored notification status %q",
			status,
		)
	}

	metadata, err :=
		unmarshalNotificationMetadata(
			metadataJSON,
		)
	if err != nil {
		return nil, fmt.Errorf(
			"decode stored notification metadata: %w",
			err,
		)
	}

	notification.ID = parsedID

	notification.PropertyID =
		parsedPropertyID

	notification.TemplateID =
		parsedTemplateID

	notification.Channel =
		parsedChannel

	notification.Status =
		parsedStatus

	notification.Recipient =
		NormalizeRecipient(
			notification.Recipient,
		)

	notification.Subject =
		NormalizeOptionalString(
			notification.Subject,
		)

	notification.HTMLBody =
		NormalizeOptionalString(
			notification.HTMLBody,
		)

	notification.ResourceType =
		NormalizeOptionalString(
			notification.ResourceType,
		)

	if notification.ResourceType != nil {
		value := strings.ToLower(
			strings.TrimSpace(
				*notification.ResourceType,
			),
		)

		notification.ResourceType =
			&value
	}

	notification.ResourceID =
		NormalizeOptionalString(
			notification.ResourceID,
		)

	notification.IdempotencyKey =
		NormalizeOptionalString(
			notification.IdempotencyKey,
		)

	notification.Provider =
		normalizeOptionalProvider(
			notification.Provider,
		)

	notification.ProviderMessageID =
		NormalizeOptionalString(
			notification.ProviderMessageID,
		)

	notification.FailureCode =
		NormalizeOptionalString(
			notification.FailureCode,
		)

	notification.FailureMessage =
		NormalizeOptionalString(
			notification.FailureMessage,
		)

	notification.Metadata =
		metadata

	notification.ScheduledAt =
		notification.ScheduledAt.UTC()

	notification.CreatedAt =
		notification.CreatedAt.UTC()

	notification.UpdatedAt =
		notification.UpdatedAt.UTC()

	notification.ProcessingAt =
		notificationTimeUTC(
			notification.ProcessingAt,
		)

	notification.SentAt =
		notificationTimeUTC(
			notification.SentAt,
		)

	notification.FailedAt =
		notificationTimeUTC(
			notification.FailedAt,
		)

	notification.CancelledAt =
		notificationTimeUTC(
			notification.CancelledAt,
		)

	notification.NextAttemptAt =
		notificationTimeUTC(
			notification.NextAttemptAt,
		)

	notification.DeletedAt =
		notificationTimeUTC(
			notification.DeletedAt,
		)

	return &notification, nil
}

// -------------------------------------------------------------------------
// Template Scanner
// -------------------------------------------------------------------------

func scanNotificationTemplate(
	row pgx.Row,
) (*Template, error) {
	var template Template

	var id string
	var propertyID *string
	var channel string

	if err := row.Scan(
		&id,
		&propertyID,
		&template.Name,
		&channel,
		&template.SubjectTemplate,
		&template.TextTemplate,
		&template.HTMLTemplate,
		&template.Active,
		&template.CreatedAt,
		&template.UpdatedAt,
		&template.DeletedAt,
	); err != nil {
		return nil, err
	}

	parsedID, err :=
		parseNotificationID(
			id,
			"template",
		)
	if err != nil {
		return nil, err
	}

	parsedPropertyID, err :=
		parseOptionalNotificationID(
			propertyID,
			"property",
		)
	if err != nil {
		return nil, err
	}

	parsedChannel :=
		ParseChannel(channel)

	if !parsedChannel.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored notification template channel %q",
			channel,
		)
	}

	template.ID = parsedID

	template.PropertyID =
		parsedPropertyID

	template.Name =
		NormalizeTemplateName(
			template.Name,
		)

	template.Channel =
		parsedChannel

	template.SubjectTemplate =
		NormalizeOptionalString(
			template.SubjectTemplate,
		)

	template.TextTemplate =
		strings.TrimSpace(
			template.TextTemplate,
		)

	template.HTMLTemplate =
		NormalizeOptionalString(
			template.HTMLTemplate,
		)

	template.CreatedAt =
		template.CreatedAt.UTC()

	template.UpdatedAt =
		template.UpdatedAt.UTC()

	template.DeletedAt =
		notificationTimeUTC(
			template.DeletedAt,
		)

	return &template, nil
}

// -------------------------------------------------------------------------
// Constraint Translation
// -------------------------------------------------------------------------

func translateTemplateWriteError(
	err error,
	template *Template,
) error {
	constraint :=
		notificationConstraintName(err)

	switch constraint {
	case constraintTemplateGlobalName,
		constraintTemplatePropertyName:
		return ErrTemplateAlreadyExists(
			template.PropertyID,
			template.Channel,
			template.Name,
		)

	default:
		return ErrTemplateCreatePersistence(err)
	}
}

func translateNotificationWriteError(
	err error,
	notification *Notification,
) error {
	switch notificationConstraintName(err) {
	case constraintNotificationPropertyIdempotency,
		constraintNotificationGlobalIdempotency:
		key := ""

		if notification.IdempotencyKey != nil {
			key = *notification.IdempotencyKey
		}

		return ErrNotificationIdempotencyConflict(
			notification.PropertyID,
			key,
		)

	case constraintNotificationProviderReference:
		provider := ""
		messageID := ""

		if notification.Provider != nil {
			provider =
				*notification.Provider
		}

		if notification.ProviderMessageID != nil {
			messageID =
				*notification.ProviderMessageID
		}

		return ErrProviderMessageAlreadyExists(
			provider,
			messageID,
		)

	default:
		return ErrNotificationCreatePersistence(
			err,
		)
	}
}

func translateNotificationTransitionError(
	err error,
	operation string,
) error {
	if notificationConstraintName(err) ==
		constraintNotificationProviderReference {
		return ErrProviderMessageAlreadyExists(
			"",
			"",
		)
	}

	return ErrNotificationPersistence(
		operation,
		err,
	)
}

func notificationConstraintName(
	err error,
) string {
	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		return ""
	}

	if pgErr.Code !=
		notificationsSQLStateUniqueViolation {
		return ""
	}

	return pgErr.ConstraintName
}

// -------------------------------------------------------------------------
// Metadata
// -------------------------------------------------------------------------

func marshalNotificationMetadata(
	metadata Metadata,
) ([]byte, error) {
	if metadata == nil {
		return []byte(`{}`), nil
	}

	encoded, err :=
		json.Marshal(metadata)
	if err != nil {
		return nil, fmt.Errorf(
			"marshal notification metadata: %w",
			err,
		)
	}

	return encoded, nil
}

func unmarshalNotificationMetadata(
	encoded []byte,
) (Metadata, error) {
	if len(encoded) == 0 ||
		string(encoded) == "null" {
		return Metadata{}, nil
	}

	var metadata Metadata

	if err := json.Unmarshal(
		encoded,
		&metadata,
	); err != nil {
		return nil, err
	}

	if metadata == nil {
		return Metadata{}, nil
	}

	return metadata, nil
}

// -------------------------------------------------------------------------
// Identifier Helpers
// -------------------------------------------------------------------------

func parseNotificationID(
	value string,
	resource string,
) (identifiers.ID, error) {
	id, err := identifiers.Parse(
		strings.TrimSpace(value),
	)
	if err != nil {
		return "", fmt.Errorf(
			"parse stored notification %s identifier: %w",
			resource,
			err,
		)
	}

	return id, nil
}

func parseOptionalNotificationID(
	value *string,
	resource string,
) (*identifiers.ID, error) {
	if value == nil {
		return nil, nil
	}

	parsed, err :=
		parseNotificationID(
			*value,
			resource,
		)
	if err != nil {
		return nil, err
	}

	return &parsed, nil
}

// -------------------------------------------------------------------------
// Argument Helpers
// -------------------------------------------------------------------------

func notificationsOptionalIdentifier(
	value *identifiers.ID,
) any {
	if value == nil ||
		value.IsZero() {
		return nil
	}

	return value.String()
}

func notificationsOptionalString(
	value *string,
) any {
	normalized :=
		NormalizeOptionalString(value)

	if normalized == nil {
		return nil
	}

	return *normalized
}

func notificationsOptionalProvider(
	value *string,
) any {
	normalized :=
		normalizeOptionalProvider(value)

	if normalized == nil {
		return nil
	}

	return *normalized
}

func notificationTimeUTC(
	value *time.Time,
) *time.Time {
	if value == nil {
		return nil
	}

	normalized := value.UTC()

	return &normalized
}
