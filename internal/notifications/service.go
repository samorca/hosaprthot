package notifications

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/demo"
	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

const (
	defaultQueueBatchSize = 50

	defaultInitialRetryDelay = time.Minute
	defaultMaximumRetryDelay = 24 * time.Hour
)

// Clock returns the current time.
type Clock func() time.Time

// IDGenerator creates notification-domain identifiers.
type IDGenerator func() (identifiers.ID, error)

// TransactionManager executes a callback within one database transaction.
type TransactionManager interface {
	WithinTransaction(
		ctx context.Context,
		fn func(database.Querier) error,
	) error
}

// RetryPolicy calculates whether and when another delivery attempt should
// occur.
type RetryPolicy interface {
	NextAttempt(
		notification Notification,
		failure *DeliveryError,
		failedAt time.Time,
	) (*time.Time, bool)
}

// ExponentialRetryPolicy schedules bounded exponential retries.
//
// AttemptCount is incremented when delivery enters PROCESSING. Therefore, the
// first failure has AttemptCount == 1.
type ExponentialRetryPolicy struct {
	InitialDelay time.Duration

	MaximumDelay time.Duration
}

// NewExponentialRetryPolicy creates the default retry policy.
func NewExponentialRetryPolicy(
	initialDelay time.Duration,
	maximumDelay time.Duration,
) (*ExponentialRetryPolicy, error) {
	if initialDelay <= 0 {
		return nil, errors.New(
			"notification retry initial delay must be positive",
		)
	}

	if maximumDelay <= 0 {
		return nil, errors.New(
			"notification retry maximum delay must be positive",
		)
	}

	if maximumDelay < initialDelay {
		return nil, errors.New(
			"notification retry maximum delay must not be less than initial delay",
		)
	}

	return &ExponentialRetryPolicy{
		InitialDelay: initialDelay,

		MaximumDelay: maximumDelay,
	}, nil
}

// NextAttempt calculates the next retry time.
//
// Permanent delivery errors and exhausted notifications are not retried.
func (p *ExponentialRetryPolicy) NextAttempt(
	notification Notification,
	failure *DeliveryError,
	failedAt time.Time,
) (*time.Time, bool) {
	if p == nil {
		return nil, false
	}

	if failure == nil ||
		!failure.Retryable() {
		return nil, false
	}

	if notification.AttemptCount >=
		notification.MaxAttempts {
		return nil, false
	}

	delay := p.InitialDelay

	// Attempt 1 uses InitialDelay. Each later attempt doubles the prior delay.
	for attempt := 1; attempt < notification.AttemptCount; attempt++ {
		if delay >= p.MaximumDelay {
			delay = p.MaximumDelay
			break
		}

		if delay > p.MaximumDelay/2 {
			delay = p.MaximumDelay
			break
		}

		delay *= 2
	}

	if delay > p.MaximumDelay {
		delay = p.MaximumDelay
	}

	next := failedAt.UTC().Add(delay)

	return &next, true
}

// ServiceConfig contains notification service dependencies.
type ServiceConfig struct {
	Repository Repository
	Database   database.Querier

	Transactions TransactionManager

	Renderer TemplateRenderer

	EmailSenders EmailSenderResolver

	RetryPolicy RetryPolicy

	Clock Clock

	IDGenerator IDGenerator
}

// Service coordinates template management, notification queueing, and
// delivery.
type Service struct {
	repository Repository
	db         database.Querier

	transactions TransactionManager

	renderer TemplateRenderer

	emailSenders EmailSenderResolver

	retryPolicy RetryPolicy

	clock Clock

	generateID IDGenerator
}

// NewService creates the notification service.
func NewService(
	cfg ServiceConfig,
) (*Service, error) {
	if cfg.Repository == nil {
		return nil, errors.New(
			"notifications repository must not be nil",
		)
	}

	if cfg.Database == nil {
		return nil, errors.New(
			"notifications database must not be nil",
		)
	}

	if cfg.Transactions == nil {
		return nil, errors.New(
			"notifications transaction manager must not be nil",
		)
	}

	if cfg.Renderer == nil {
		return nil, errors.New(
			"notifications template renderer must not be nil",
		)
	}

	if cfg.EmailSenders == nil {
		return nil, errors.New(
			"notifications email sender resolver must not be nil",
		)
	}

	retryPolicy := cfg.RetryPolicy

	if retryPolicy == nil {
		var err error

		retryPolicy, err =
			NewExponentialRetryPolicy(
				defaultInitialRetryDelay,
				defaultMaximumRetryDelay,
			)
		if err != nil {
			return nil, err
		}
	}

	clock := cfg.Clock

	if clock == nil {
		clock = time.Now
	}

	generateID := cfg.IDGenerator

	if generateID == nil {
		generateID = identifiers.New
	}

	return &Service{
		repository: cfg.Repository,
		db:         cfg.Database,

		transactions: cfg.Transactions,

		renderer: cfg.Renderer,

		emailSenders: cfg.EmailSenders,

		retryPolicy: retryPolicy,

		clock: clock,

		generateID: generateID,
	}, nil
}

// -------------------------------------------------------------------------
// Template Creation
// -------------------------------------------------------------------------

func (s *Service) CreateTemplate(
	ctx context.Context,
	input CreateTemplateInput,
) (*Template, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	input = NormalizeCreateTemplateInput(input)

	if err := ValidateCreateTemplateInput(
		input,
	); err != nil {
		return nil, err
	}

	exists, err :=
		s.repository.ExistsTemplateName(
			ctx,
			s.db,
			input.PropertyID,
			input.Channel,
			input.Name,
			nil,
		)
	if err != nil {
		return nil, err
	}

	if exists {
		return nil, ErrTemplateAlreadyExists(
			input.PropertyID,
			input.Channel,
			input.Name,
		)
	}

	id, err := s.generateID()
	if err != nil {
		return nil, ErrTemplateCreatePersistence(
			err,
		)
	}

	now := s.now()

	template := &Template{
		ID: id,

		PropertyID: cloneIdentifierPointer(
			input.PropertyID,
		),

		Name: input.Name,

		Channel: input.Channel,

		SubjectTemplate: cloneStringPointer(
			input.SubjectTemplate,
		),

		TextTemplate: input.TextTemplate,

		HTMLTemplate: cloneStringPointer(
			input.HTMLTemplate,
		),

		Active: input.Active,

		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := ValidateTemplate(
		*template,
	); err != nil {
		return nil, err
	}

	if err := ValidateTemplateSyntax(
		*template,
	); err != nil {
		return nil, err
	}

	if err := s.repository.CreateTemplate(
		ctx,
		s.db,
		template,
	); err != nil {
		return nil, err
	}

	return cloneTemplate(template), nil
}

// -------------------------------------------------------------------------
// Template Retrieval
// -------------------------------------------------------------------------

func (s *Service) GetTemplate(
	ctx context.Context,
	templateID identifiers.ID,
) (*Template, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if err := ValidateTemplateLookup(
		templateID,
	); err != nil {
		return nil, err
	}

	template, err :=
		s.repository.GetTemplateByID(
			ctx,
			s.db,
			templateID,
		)
	if err != nil {
		return nil, err
	}

	return cloneTemplate(template), nil
}

func (s *Service) GetPropertyTemplate(
	ctx context.Context,
	propertyID identifiers.ID,
	templateID identifiers.ID,
) (*Template, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if propertyID.IsZero() {
		return nil, ErrTemplatePropertyMismatch()
	}

	if err := ValidateTemplateLookup(
		templateID,
	); err != nil {
		return nil, err
	}

	template, err :=
		s.repository.GetTemplateForProperty(
			ctx,
			s.db,
			propertyID,
			templateID,
		)
	if err != nil {
		return nil, err
	}

	return cloneTemplate(template), nil
}

func (s *Service) GetTemplateByName(
	ctx context.Context,
	propertyID *identifiers.ID,
	channel Channel,
	name string,
) (*Template, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if err := ValidateChannel(channel); err != nil {
		return nil, err
	}

	name = NormalizeTemplateName(name)

	if name == "" {
		return nil, ErrInvalidTemplate(
			"name",
			"is required",
		)
	}

	template, err :=
		s.repository.GetTemplateByName(
			ctx,
			s.db,
			propertyID,
			channel,
			name,
		)
	if err != nil {
		return nil, err
	}

	return cloneTemplate(template), nil
}

func (s *Service) ListTemplates(
	ctx context.Context,
	filter TemplateListFilter,
	page pagination.Params,
) ([]Template, pagination.Meta, error) {
	if err := s.ensureReady(); err != nil {
		return nil, pagination.Meta{}, err
	}

	filter = NormalizeTemplateListFilter(
		filter,
	)

	if err := ValidateTemplateListFilter(
		filter,
	); err != nil {
		return nil, pagination.Meta{}, err
	}

	templates, total, err :=
		s.repository.ListTemplates(
			ctx,
			s.db,
			filter,
			page,
		)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	return cloneTemplates(templates),
		pagination.NewMeta(page, total),
		nil
}

// -------------------------------------------------------------------------
// Template Mutation
// -------------------------------------------------------------------------

func (s *Service) UpdateTemplate(
	ctx context.Context,
	templateID identifiers.ID,
	input UpdateTemplateInput,
) (*Template, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if err := ValidateTemplateLookup(
		templateID,
	); err != nil {
		return nil, err
	}

	current, err :=
		s.repository.GetTemplateByID(
			ctx,
			s.db,
			templateID,
		)
	if err != nil {
		return nil, err
	}

	if current.IsDeleted() {
		return nil, ErrTemplateDeleted(templateID)
	}

	input = NormalizeUpdateTemplateInput(input)

	if err := ValidateUpdateTemplateInput(
		current.Channel,
		input,
	); err != nil {
		return nil, err
	}

	candidate := cloneTemplate(current)

	candidate.SubjectTemplate =
		cloneStringPointer(
			input.SubjectTemplate,
		)

	candidate.TextTemplate =
		input.TextTemplate

	candidate.HTMLTemplate =
		cloneStringPointer(
			input.HTMLTemplate,
		)

	candidate.Active = input.Active
	candidate.UpdatedAt = s.now()

	if err := ValidateTemplate(
		*candidate,
	); err != nil {
		return nil, err
	}

	if err := ValidateTemplateSyntax(
		*candidate,
	); err != nil {
		return nil, err
	}

	if err := s.repository.UpdateTemplate(
		ctx,
		s.db,
		templateID,
		input,
		candidate.UpdatedAt,
	); err != nil {
		return nil, err
	}

	return s.GetTemplate(ctx, templateID)
}

func (s *Service) DeleteTemplate(
	ctx context.Context,
	templateID identifiers.ID,
) error {
	if err := s.ensureReady(); err != nil {
		return err
	}

	if err := ValidateTemplateLookup(
		templateID,
	); err != nil {
		return err
	}

	template, err :=
		s.repository.GetTemplateByID(
			ctx,
			s.db,
			templateID,
		)
	if err != nil {
		return err
	}

	if template.IsDeleted() {
		return ErrTemplateDeleted(templateID)
	}

	return s.repository.SoftDeleteTemplate(
		ctx,
		s.db,
		templateID,
		s.now(),
	)
}

// -------------------------------------------------------------------------
// Notification Creation
// -------------------------------------------------------------------------

// CreateNotification creates a durable notification from already-rendered
// content.
func (s *Service) CreateNotification(
	ctx context.Context,
	input CreateNotificationInput,
) (*Notification, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	input = NormalizeCreateNotificationInput(
		input,
	)

	if input.MaxAttempts == 0 {
		input.MaxAttempts =
			defaultMaxAttempts
	}

	if err := ValidateCreateNotificationInput(
		input,
	); err != nil {
		return nil, err
	}

	if input.IdempotencyKey != nil {
		existing, err :=
			s.repository.GetNotificationByIdempotencyKey(
				ctx,
				s.db,
				input.PropertyID,
				*input.IdempotencyKey,
			)

		if err == nil && existing != nil {
			return cloneNotification(existing), nil
		}
	}

	id, err := s.generateID()
	if err != nil {
		return nil,
			ErrNotificationCreatePersistence(
				err,
			)
	}

	now := s.now()

	scheduledAt := input.ScheduledAt

	if scheduledAt.IsZero() {
		scheduledAt = now
	}

	var resourceType *string
	var resourceID *string

	if input.Resource != nil {
		resourceType =
			cloneStringPointer(
				&input.Resource.Type,
			)

		resourceID =
			cloneStringPointer(
				&input.Resource.ID,
			)
	}

	notification := &Notification{
		ID: id,

		PropertyID: cloneIdentifierPointer(
			input.PropertyID,
		),

		TemplateID: cloneIdentifierPointer(
			input.TemplateID,
		),

		Channel: input.Channel,

		Status: StatusPending,

		Recipient: cloneRecipient(
			input.Recipient,
		),

		Subject: cloneStringPointer(
			input.Message.Subject,
		),

		TextBody: input.Message.TextBody,

		HTMLBody: cloneStringPointer(
			input.Message.HTMLBody,
		),

		ResourceType: resourceType,

		ResourceID: resourceID,

		IdempotencyKey: cloneStringPointer(
			input.IdempotencyKey,
		),

		Metadata: cloneMetadataOrEmpty(
			input.Metadata,
		),

		AttemptCount: 0,

		MaxAttempts: input.MaxAttempts,

		ScheduledAt: scheduledAt.UTC(),

		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := ValidateNotification(
		*notification,
	); err != nil {
		return nil, err
	}

	if err := s.repository.CreateNotification(
		ctx,
		s.db,
		notification,
	); err != nil {
		return nil, err
	}

	return cloneNotification(notification), nil
}

// CreateFromTemplate resolves and renders a template exactly once, then stores
// the rendered message in a durable notification.
func (s *Service) CreateFromTemplate(
	ctx context.Context,
	input TemplateNotificationInput,
) (*Notification, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	input = NormalizeTemplateNotificationInput(
		input,
	)

	if input.MaxAttempts == 0 {
		input.MaxAttempts =
			defaultMaxAttempts
	}

	if err := ValidateTemplateNotificationInput(
		input,
	); err != nil {
		return nil, err
	}

	if input.IdempotencyKey != nil {
		existing, err :=
			s.repository.GetNotificationByIdempotencyKey(
				ctx,
				s.db,
				input.PropertyID,
				*input.IdempotencyKey,
			)

		if err == nil && existing != nil {
			return cloneNotification(existing), nil
		}
	}

	var template *Template
	var err error

	if input.PropertyID == nil {
		template, err =
			s.repository.GetTemplateByID(
				ctx,
				s.db,
				input.TemplateID,
			)
	} else {
		template, err =
			s.repository.GetTemplateForProperty(
				ctx,
				s.db,
				*input.PropertyID,
				input.TemplateID,
			)
	}

	if err != nil {
		return nil, err
	}

	if template.IsDeleted() {
		return nil, ErrTemplateDeleted(
			template.ID,
		)
	}

	if !template.Active {
		return nil, ErrTemplateInactive(
			template.ID,
		)
	}

	input.Recipient =
		NormalizeRecipient(
			input.Recipient,
		)

	if err := ValidateRecipient(
		template.Channel,
		input.Recipient,
	); err != nil {
		return nil, err
	}

	rendered, err := s.renderer.Render(
		*template,
		TemplateData(input.Data),
	)
	if err != nil {
		return nil, err
	}

	if rendered == nil {
		return nil, ErrTemplateRender(
			template.ID,
			"template",
			errors.New(
				"template renderer returned nil result",
			),
		)
	}

	return s.CreateNotification(
		ctx,
		CreateNotificationInput{
			PropertyID: cloneIdentifierPointer(
				input.PropertyID,
			),

			TemplateID: &template.ID,

			Channel: template.Channel,

			Recipient: input.Recipient,

			Message: rendered.Message,

			Resource: input.Resource,

			IdempotencyKey: input.IdempotencyKey,

			Metadata: input.Metadata,

			ScheduledAt: input.ScheduledAt,

			MaxAttempts: input.MaxAttempts,
		},
	)
}

// -------------------------------------------------------------------------
// Notification Retrieval
// -------------------------------------------------------------------------

func (s *Service) GetNotification(
	ctx context.Context,
	notificationID identifiers.ID,
) (*Notification, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if err := ValidateNotificationLookup(
		notificationID,
	); err != nil {
		return nil, err
	}

	notification, err :=
		s.repository.GetNotificationByID(
			ctx,
			s.db,
			notificationID,
		)
	if err != nil {
		return nil, err
	}

	return cloneNotification(notification), nil
}

func (s *Service) GetPropertyNotification(
	ctx context.Context,
	propertyID identifiers.ID,
	notificationID identifiers.ID,
) (*Notification, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if err := ValidatePropertyNotificationLookup(
		propertyID,
		notificationID,
	); err != nil {
		return nil, err
	}

	notification, err :=
		s.repository.GetNotificationByPropertyAndID(
			ctx,
			s.db,
			propertyID,
			notificationID,
		)
	if err != nil {
		return nil, err
	}

	return cloneNotification(notification), nil
}

func (s *Service) ListNotifications(
	ctx context.Context,
	filter NotificationListFilter,
	page pagination.Params,
) ([]Notification, pagination.Meta, error) {
	if err := s.ensureReady(); err != nil {
		return nil, pagination.Meta{}, err
	}

	filter =
		NormalizeNotificationListFilter(
			filter,
		)

	if err := ValidateNotificationListFilter(
		filter,
	); err != nil {
		return nil, pagination.Meta{}, err
	}

	notifications, total, err :=
		s.repository.ListNotifications(
			ctx,
			s.db,
			filter,
			page,
		)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	return cloneNotifications(notifications),
		pagination.NewMeta(page, total),
		nil
}

func (s *Service) ListPropertyNotifications(
	ctx context.Context,
	propertyID identifiers.ID,
	filter NotificationListFilter,
	page pagination.Params,
) ([]Notification, pagination.Meta, error) {
	if propertyID.IsZero() {
		return nil,
			pagination.Meta{},
			ErrNotificationPropertyMismatch()
	}

	filter.PropertyID = &propertyID

	return s.ListNotifications(
		ctx,
		filter,
		page,
	)
}

// -------------------------------------------------------------------------
// Queue Acquisition
// -------------------------------------------------------------------------

// AcquireReady starts a batch of ready notifications.
//
// It locks eligible rows and marks each one PROCESSING in the same transaction.
// The returned rows are ready for delivery after the transaction commits.
func (s *Service) AcquireReady(
	ctx context.Context,
	filter QueueFilter,
) ([]Notification, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if filter.Channel == "" {
		filter.Channel = ChannelEmail
	}

	if filter.ReadyAt.IsZero() {
		filter.ReadyAt = s.now()
	} else {
		filter.ReadyAt =
			filter.ReadyAt.UTC()
	}

	if filter.Limit == 0 {
		filter.Limit =
			defaultQueueBatchSize
	}

	if err := ValidateQueueFilter(
		filter,
	); err != nil {
		return nil, err
	}

	acquired := make(
		[]Notification,
		0,
		filter.Limit,
	)

	err := s.transactions.WithinTransaction(
		ctx,
		func(tx database.Querier) error {
			ready, err :=
				s.repository.AcquireReady(
					ctx,
					tx,
					filter,
				)
			if err != nil {
				return err
			}

			for index := range ready {
				notification :=
					&ready[index]

				if err := s.repository.StartDelivery(
					ctx,
					tx,
					notification.ID,
					StartDeliveryInput{},
					filter.ReadyAt,
				); err != nil {
					return err
				}

				updated, err :=
					s.repository.GetNotificationForUpdate(
						ctx,
						tx,
						notification.ID,
					)
				if err != nil {
					return err
				}

				if err := ValidateNotification(
					*updated,
				); err != nil {
					return err
				}

				acquired = append(
					acquired,
					*cloneNotification(updated),
				)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return acquired, nil
}

// -------------------------------------------------------------------------
// Explicit Delivery Lifecycle
// -------------------------------------------------------------------------

func (s *Service) StartDelivery(
	ctx context.Context,
	notificationID identifiers.ID,
	input StartDeliveryInput,
) (*Notification, error) {
	input = NormalizeStartDeliveryInput(input)

	if err := ValidateStartDeliveryInput(
		input,
	); err != nil {
		return nil, err
	}

	return s.transitionNotification(
		ctx,
		notificationID,
		func(
			tx database.Querier,
			notification *Notification,
			now time.Time,
		) error {
			if notification.Status ==
				StatusProcessing {
				return ErrNotificationAlreadyProcessing(
					notificationID,
				)
			}

			if notification.Status ==
				StatusSent {
				return ErrNotificationAlreadySent(
					notificationID,
				)
			}

			if notification.Status ==
				StatusCancelled {
				return ErrNotificationAlreadyCancelled(
					notificationID,
				)
			}

			if !notification.Status.CanStart() {
				return ErrInvalidNotificationTransition(
					notification.Status,
					StatusProcessing,
				)
			}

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

			return s.repository.StartDelivery(
				ctx,
				tx,
				notificationID,
				input,
				now,
			)
		},
	)
}

func (s *Service) MarkSent(
	ctx context.Context,
	notificationID identifiers.ID,
	input MarkSentInput,
) (*Notification, error) {
	input = NormalizeMarkSentInput(input)

	if err := ValidateMarkSentInput(
		input,
	); err != nil {
		return nil, err
	}

	return s.transitionNotification(
		ctx,
		notificationID,
		func(
			tx database.Querier,
			notification *Notification,
			now time.Time,
		) error {
			if notification.Status ==
				StatusSent {
				return ErrNotificationAlreadySent(
					notificationID,
				)
			}

			if notification.Status !=
				StatusProcessing {
				return ErrNotificationNotProcessing(
					notificationID,
					notification.Status,
				)
			}

			return s.repository.MarkSent(
				ctx,
				tx,
				notificationID,
				input,
				now,
			)
		},
	)
}

func (s *Service) MarkFailed(
	ctx context.Context,
	notificationID identifiers.ID,
	input MarkFailedInput,
) (*Notification, error) {
	input = NormalizeMarkFailedInput(input)

	if err := ValidateMarkFailedInput(
		input,
	); err != nil {
		return nil, err
	}

	return s.transitionNotification(
		ctx,
		notificationID,
		func(
			tx database.Querier,
			notification *Notification,
			now time.Time,
		) error {
			if notification.Status !=
				StatusProcessing {
				return ErrNotificationNotProcessing(
					notificationID,
					notification.Status,
				)
			}

			if notification.AttemptCount >=
				notification.MaxAttempts {
				input.NextAttemptAt = nil
			}

			return s.repository.MarkFailed(
				ctx,
				tx,
				notificationID,
				input,
				now,
			)
		},
	)
}

func (s *Service) Cancel(
	ctx context.Context,
	notificationID identifiers.ID,
	input CancelInput,
) (*Notification, error) {
	input = NormalizeCancelInput(input)

	if err := ValidateCancelInput(
		input,
	); err != nil {
		return nil, err
	}

	return s.transitionNotification(
		ctx,
		notificationID,
		func(
			tx database.Querier,
			notification *Notification,
			now time.Time,
		) error {
			if notification.Status ==
				StatusCancelled {
				return ErrNotificationAlreadyCancelled(
					notificationID,
				)
			}

			if notification.Status ==
				StatusSent {
				return ErrNotificationAlreadySent(
					notificationID,
				)
			}

			if !notification.Status.CanCancel() {
				return ErrNotificationCannotCancel(
					notificationID,
					notification.Status,
				)
			}

			return s.repository.Cancel(
				ctx,
				tx,
				notificationID,
				input,
				now,
			)
		},
	)
}

// -------------------------------------------------------------------------
// Email Delivery
// -------------------------------------------------------------------------

// DeliverEmail sends one notification that is already PROCESSING.
//
// The provider call happens outside any database transaction.
func (s *Service) DeliverEmail(
	ctx context.Context,
	notificationID identifiers.ID,
) (*Notification, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	notification, err := s.GetNotification(
		ctx,
		notificationID,
	)
	if err != nil {
		return nil, err
	}

	if notification.IsDeleted() {
		return nil, ErrNotificationDeleted(
			notificationID,
		)
	}

	if notification.Status !=
		StatusProcessing {
		return nil, ErrNotificationNotProcessing(
			notificationID,
			notification.Status,
		)
	}

	if notification.Channel !=
		ChannelEmail {
		return nil, ErrInvalidChannel(
			notification.Channel,
		)
	}

	if notification.PropertyID != nil {
		if err := demo.RequireExternalServicesAllowed(ctx, s.db, *notification.PropertyID); err != nil {
			if errors.Is(err, demo.ErrExternalServiceDisabled) {
				return s.handleDeliveryFailure(ctx, notification, NewPermanentDeliveryError(
					"DEMO_DELIVERY_DISABLED", "Email delivery is disabled for this demo property.", err,
				))
			}
			return s.handleDeliveryFailure(ctx, notification, NewTransientDeliveryError(
				"DEMO_CHECK_FAILED", "Could not verify whether email delivery is allowed.", err,
			))
		}
	}

	message, err :=
		EmailMessageFromNotification(
			*notification,
		)
	if err != nil {
		return nil, err
	}

	sender, err :=
		s.emailSenders.ResolveEmailSender(
			ctx,
			*notification,
		)
	if err != nil {
		return s.handleDeliveryFailure(
			ctx,
			notification,
			NewTransientDeliveryError(
				"SENDER_RESOLUTION_FAILED",
				"email sender could not be resolved",
				err,
			),
		)
	}

	if sender == nil {
		return s.handleDeliveryFailure(
			ctx,
			notification,
			NewTransientDeliveryError(
				"SENDER_UNAVAILABLE",
				"email sender is unavailable",
				errors.New(
					"email sender resolver returned nil sender",
				),
			),
		)
	}

	providerName := NormalizeProvider(
		sender.Name(),
	)

	if providerName == "" {
		return s.handleDeliveryFailure(
			ctx,
			notification,
			NewPermanentDeliveryError(
				"INVALID_SENDER",
				"email sender has no provider name",
				nil,
			),
		)
	}

	result, sendErr := sender.Send(
		ctx,
		message,
	)
	if sendErr != nil {
		deliveryErr, ok :=
			AsDeliveryError(sendErr)

		if !ok {
			deliveryErr =
				NewTransientDeliveryError(
					"DELIVERY_FAILED",
					"email delivery failed",
					sendErr,
				)
		}

		return s.handleDeliveryFailure(
			ctx,
			notification,
			deliveryErr,
		)
	}

	if result == nil {
		return s.handleDeliveryFailure(
			ctx,
			notification,
			NewTransientDeliveryError(
				"EMPTY_PROVIDER_RESULT",
				"email sender returned no delivery result",
				nil,
			),
		)
	}

	result.Provider =
		NormalizeProvider(
			result.Provider,
		)

	result.MessageID =
		strings.TrimSpace(
			result.MessageID,
		)

	if result.Provider == "" {
		result.Provider = providerName
	}

	if err := ValidateEmailResult(
		*result,
	); err != nil {
		return s.handleDeliveryFailure(
			ctx,
			notification,
			NewPermanentDeliveryError(
				"INVALID_PROVIDER_RESULT",
				"email sender returned an invalid delivery result",
				err,
			),
		)
	}

	if result.Provider != providerName {
		return s.handleDeliveryFailure(
			ctx,
			notification,
			NewPermanentDeliveryError(
				"PROVIDER_MISMATCH",
				"email delivery provider does not match the selected sender",
				nil,
			),
		)
	}

	exists, err :=
		s.repository.ExistsProviderMessage(
			ctx,
			s.db,
			result.Provider,
			result.MessageID,
			&notification.ID,
		)
	if err != nil {
		return nil, err
	}

	if exists {
		return nil,
			ErrProviderMessageAlreadyExists(
				result.Provider,
				result.MessageID,
			)
	}

	provider := result.Provider
	messageID := result.MessageID

	return s.MarkSent(
		ctx,
		notificationID,
		MarkSentInput{
			Provider: &provider,

			ProviderMessageID: &messageID,
		},
	)
}

// ProcessEmail starts and delivers one EMAIL notification.
func (s *Service) ProcessEmail(
	ctx context.Context,
	notificationID identifiers.ID,
) (*Notification, error) {
	notification, err := s.StartDelivery(
		ctx,
		notificationID,
		StartDeliveryInput{},
	)
	if err != nil {
		return nil, err
	}

	return s.DeliverEmail(
		ctx,
		notification.ID,
	)
}

// DeliverAcquiredEmailBatch delivers notifications returned by AcquireReady.
//
// Each provider call is independent. Processing continues after individual
// delivery failures, and each notification's durable status is updated by
// DeliverEmail.
func (s *Service) DeliverAcquiredEmailBatch(
	ctx context.Context,
	notifications []Notification,
) ([]Notification, []error) {
	results := make(
		[]Notification,
		0,
		len(notifications),
	)

	deliveryErrors := make(
		[]error,
		0,
	)

	for index := range notifications {
		notification :=
			notifications[index]

		if notification.Channel !=
			ChannelEmail {
			deliveryErrors = append(
				deliveryErrors,
				ErrInvalidChannel(
					notification.Channel,
				),
			)

			continue
		}

		result, err := s.DeliverEmail(
			ctx,
			notification.ID,
		)
		if result != nil {
			results = append(
				results,
				*cloneNotification(result),
			)
		}

		if err != nil {
			deliveryErrors = append(
				deliveryErrors,
				err,
			)
		}
	}

	return results, deliveryErrors
}

func (s *Service) handleDeliveryFailure(
	ctx context.Context,
	notification *Notification,
	deliveryErr *DeliveryError,
) (*Notification, error) {
	if notification == nil {
		return nil, errors.New(
			"notification must not be nil",
		)
	}

	if deliveryErr == nil {
		deliveryErr =
			NewTransientDeliveryError(
				"DELIVERY_FAILED",
				"email delivery failed",
				nil,
			)
	}

	failedAt := s.now()

	nextAttemptAt, retry :=
		s.retryPolicy.NextAttempt(
			*notification,
			deliveryErr,
			failedAt,
		)

	if !retry ||
		notification.AttemptCount >=
			notification.MaxAttempts {
		nextAttemptAt = nil
	}

	code := strings.TrimSpace(
		deliveryErr.Code,
	)

	if code == "" {
		code = "DELIVERY_FAILED"
	}

	message := strings.TrimSpace(
		deliveryErr.Message,
	)

	if message == "" {
		message = "email delivery failed"
	}

	failed, err := s.MarkFailed(
		ctx,
		notification.ID,
		MarkFailedInput{
			FailureCode: &code,

			FailureMessage: &message,

			NextAttemptAt: nextAttemptAt,
		},
	)
	if err != nil {
		return nil, err
	}

	return failed, ErrDeliveryFailure(
		notificationProviderName(
			notification,
		),
		deliveryErr,
	)
}

// -------------------------------------------------------------------------
// Deletion
// -------------------------------------------------------------------------

func (s *Service) DeleteNotification(
	ctx context.Context,
	notificationID identifiers.ID,
) error {
	if err := s.ensureReady(); err != nil {
		return err
	}

	if err := ValidateNotificationLookup(
		notificationID,
	); err != nil {
		return err
	}

	notification, err :=
		s.repository.GetNotificationByID(
			ctx,
			s.db,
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

	if notification.Status != StatusSent &&
		notification.Status !=
			StatusCancelled {
		return ErrInvalidNotificationTransition(
			notification.Status,
			notification.Status,
		)
	}

	return s.repository.SoftDeleteNotification(
		ctx,
		s.db,
		notificationID,
		s.now(),
	)
}

// -------------------------------------------------------------------------
// Transition Helper
// -------------------------------------------------------------------------

type notificationTransition func(
	tx database.Querier,
	notification *Notification,
	now time.Time,
) error

func (s *Service) transitionNotification(
	ctx context.Context,
	notificationID identifiers.ID,
	transition notificationTransition,
) (*Notification, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if err := ValidateNotificationLookup(
		notificationID,
	); err != nil {
		return nil, err
	}

	if transition == nil {
		return nil, errors.New(
			"notification transition must not be nil",
		)
	}

	var updated *Notification

	err := s.transactions.WithinTransaction(
		ctx,
		func(tx database.Querier) error {
			notification, err :=
				s.repository.GetNotificationForUpdate(
					ctx,
					tx,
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

			if err := transition(
				tx,
				notification,
				s.now(),
			); err != nil {
				return err
			}

			updated, err =
				s.repository.GetNotificationByID(
					ctx,
					tx,
					notificationID,
				)
			if err != nil {
				return err
			}

			return ValidateNotification(*updated)
		},
	)
	if err != nil {
		return nil, err
	}

	if updated == nil {
		return nil,
			ErrNotificationSendPersistence(
				errors.New(
					"notification transition completed without a result",
				),
			)
	}

	return cloneNotification(updated), nil
}

// -------------------------------------------------------------------------
// Defensive Copies
// -------------------------------------------------------------------------

func cloneTemplate(
	template *Template,
) *Template {
	if template == nil {
		return nil
	}

	result := *template

	result.PropertyID =
		cloneIdentifierPointer(
			template.PropertyID,
		)

	result.SubjectTemplate =
		cloneStringPointer(
			template.SubjectTemplate,
		)

	result.HTMLTemplate =
		cloneStringPointer(
			template.HTMLTemplate,
		)

	result.DeletedAt =
		cloneTimePointer(
			template.DeletedAt,
		)

	return &result
}

func cloneTemplates(
	templates []Template,
) []Template {
	if len(templates) == 0 {
		return []Template{}
	}

	result := make(
		[]Template,
		0,
		len(templates),
	)

	for index := range templates {
		cloned := cloneTemplate(
			&templates[index],
		)

		if cloned != nil {
			result = append(
				result,
				*cloned,
			)
		}
	}

	return result
}

func cloneNotification(
	notification *Notification,
) *Notification {
	if notification == nil {
		return nil
	}

	result := *notification

	result.PropertyID =
		cloneIdentifierPointer(
			notification.PropertyID,
		)

	result.TemplateID =
		cloneIdentifierPointer(
			notification.TemplateID,
		)

	result.Recipient =
		cloneRecipient(
			notification.Recipient,
		)

	result.Subject =
		cloneStringPointer(
			notification.Subject,
		)

	result.HTMLBody =
		cloneStringPointer(
			notification.HTMLBody,
		)

	result.ResourceType =
		cloneStringPointer(
			notification.ResourceType,
		)

	result.ResourceID =
		cloneStringPointer(
			notification.ResourceID,
		)

	result.IdempotencyKey =
		cloneStringPointer(
			notification.IdempotencyKey,
		)

	result.Provider =
		cloneStringPointer(
			notification.Provider,
		)

	result.ProviderMessageID =
		cloneStringPointer(
			notification.ProviderMessageID,
		)

	result.Metadata =
		cloneMetadataOrEmpty(
			notification.Metadata,
		)

	result.ProcessingAt =
		cloneTimePointer(
			notification.ProcessingAt,
		)

	result.SentAt =
		cloneTimePointer(
			notification.SentAt,
		)

	result.FailedAt =
		cloneTimePointer(
			notification.FailedAt,
		)

	result.CancelledAt =
		cloneTimePointer(
			notification.CancelledAt,
		)

	result.NextAttemptAt =
		cloneTimePointer(
			notification.NextAttemptAt,
		)

	result.FailureCode =
		cloneStringPointer(
			notification.FailureCode,
		)

	result.FailureMessage =
		cloneStringPointer(
			notification.FailureMessage,
		)

	result.DeletedAt =
		cloneTimePointer(
			notification.DeletedAt,
		)

	return &result
}

func cloneNotifications(
	notifications []Notification,
) []Notification {
	if len(notifications) == 0 {
		return []Notification{}
	}

	result := make(
		[]Notification,
		0,
		len(notifications),
	)

	for index := range notifications {
		cloned := cloneNotification(
			&notifications[index],
		)

		if cloned != nil {
			result = append(
				result,
				*cloned,
			)
		}
	}

	return result
}

func cloneRecipient(
	recipient Recipient,
) Recipient {
	return Recipient{
		Name: cloneStringPointer(
			recipient.Name,
		),

		Address: recipient.Address,
	}
}

func cloneMetadataOrEmpty(
	metadata Metadata,
) Metadata {
	if len(metadata) == 0 {
		return Metadata{}
	}

	return metadata.Clone()
}

// -------------------------------------------------------------------------
// Helpers
// -------------------------------------------------------------------------

func notificationProviderName(
	notification *Notification,
) string {
	if notification == nil ||
		notification.Provider == nil {
		return ""
	}

	return NormalizeProvider(
		*notification.Provider,
	)
}

// safeNotificationMultiply guards duration calculations used by future custom
// retry policies.
func safeNotificationMultiply(
	value int64,
	multiplier int64,
) (int64, error) {
	if value == 0 ||
		multiplier == 0 {
		return 0, nil
	}

	if value == math.MinInt64 &&
		multiplier == -1 {
		return 0, errors.New(
			"notification arithmetic overflow",
		)
	}

	if multiplier == math.MinInt64 &&
		value == -1 {
		return 0, errors.New(
			"notification arithmetic overflow",
		)
	}

	result := value * multiplier

	if result/multiplier != value {
		return 0, errors.New(
			"notification arithmetic overflow",
		)
	}

	return result, nil
}

// -------------------------------------------------------------------------
// Infrastructure
// -------------------------------------------------------------------------

func (s *Service) ensureReady() error {
	if s == nil {
		return errors.New(
			"notifications service is not initialized",
		)
	}

	if s.repository == nil {
		return errors.New(
			"notifications repository is not initialized",
		)
	}

	if s.db == nil {
		return errors.New(
			"notifications database is not initialized",
		)
	}

	if s.transactions == nil {
		return errors.New(
			"notifications transaction manager is not initialized",
		)
	}

	if s.renderer == nil {
		return errors.New(
			"notifications template renderer is not initialized",
		)
	}

	if s.emailSenders == nil {
		return errors.New(
			"notifications email sender resolver is not initialized",
		)
	}

	if s.retryPolicy == nil {
		return errors.New(
			"notifications retry policy is not initialized",
		)
	}

	if s.clock == nil {
		return errors.New(
			"notifications clock is not initialized",
		)
	}

	if s.generateID == nil {
		return errors.New(
			"notifications identifier generator is not initialized",
		)
	}

	return nil
}

func (s *Service) now() time.Time {
	return s.clock().UTC()
}
