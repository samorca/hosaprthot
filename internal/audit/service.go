package audit

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

// Clock returns the current time.
type Clock func() time.Time

// IDGenerator creates audit-event identifiers.
type IDGenerator func() (identifiers.ID, error)

// ServiceConfig contains audit service dependencies.
type ServiceConfig struct {
	Repository Repository
	Database   database.Querier

	Clock Clock

	IDGenerator IDGenerator

	// AllowedFutureSkew controls how far ahead of the service clock a
	// caller-supplied occurred_at value may be.
	//
	// A zero value uses the default audit validation skew.
	AllowedFutureSkew time.Duration
}

// Service records and retrieves immutable audit events.
type Service struct {
	repository Repository
	db         database.Querier

	clock Clock

	generateID IDGenerator

	allowedFutureSkew time.Duration
}

// NewService creates the audit service.
func NewService(
	cfg ServiceConfig,
) (*Service, error) {
	if cfg.Repository == nil {
		return nil, errors.New(
			"audit repository must not be nil",
		)
	}

	if cfg.Database == nil {
		return nil, errors.New(
			"audit database must not be nil",
		)
	}

	clock := cfg.Clock
	if clock == nil {
		clock = time.Now
	}

	generateID := cfg.IDGenerator
	if generateID == nil {
		generateID = identifiers.New
	}

	allowedFutureSkew :=
		cfg.AllowedFutureSkew

	if allowedFutureSkew == 0 {
		allowedFutureSkew =
			defaultFutureClockSkew
	}

	if allowedFutureSkew < 0 {
		return nil, errors.New(
			"audit allowed future clock skew must not be negative",
		)
	}

	return &Service{
		repository: cfg.Repository,
		db:         cfg.Database,

		clock: clock,

		generateID: generateID,

		allowedFutureSkew: allowedFutureSkew,
	}, nil
}

// -------------------------------------------------------------------------
// Recording
// -------------------------------------------------------------------------

// Record validates and persists one immutable audit event using the service's
// normal database connection.
func (s *Service) Record(
	ctx context.Context,
	input RecordInput,
) (*Event, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	return s.record(
		ctx,
		s.db,
		input,
	)
}

// RecordWithQuerier records an audit event using a caller-supplied database
// querier.
//
// This enables a business-domain service to write its state change and audit
// evidence inside the same database transaction:
//
//	err := transactions.WithinTransaction(
//	    ctx,
//	    func(tx database.Querier) error {
//	        if err := repository.Update(...); err != nil {
//	            return err
//	        }
//
//	        _, err := auditService.RecordWithQuerier(
//	            ctx,
//	            tx,
//	            auditInput,
//	        )
//
//	        return err
//	    },
//	)
func (s *Service) RecordWithQuerier(
	ctx context.Context,
	db database.Querier,
	input RecordInput,
) (*Event, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if db == nil {
		return nil, errors.New(
			"audit database querier must not be nil",
		)
	}

	return s.record(
		ctx,
		db,
		input,
	)
}

func (s *Service) record(
	ctx context.Context,
	db database.Querier,
	input RecordInput,
) (*Event, error) {
	input = NormalizeRecordInput(input)

	if err := ValidateRecordInput(
		input,
	); err != nil {
		return nil, err
	}

	now := s.now()

	occurredAt := input.OccurredAt

	if occurredAt.IsZero() {
		occurredAt = now
	} else {
		occurredAt = occurredAt.UTC()
	}

	if err := ValidateOccurrenceTimeWithSkew(
		occurredAt,
		now,
		s.allowedFutureSkew,
	); err != nil {
		return nil, err
	}

	id, err := s.generateID()
	if err != nil {
		return nil, ErrRecordPersistence(err)
	}

	event := &Event{
		ID: id,

		PropertyID: cloneIdentifierPointer(
			input.PropertyID,
		),

		Actor: cloneActor(
			input.Actor,
		),

		Action: input.Action,

		Resource: cloneResource(
			input.Resource,
		),

		Outcome: input.Outcome,

		Message: cloneStringPointer(
			input.Message,
		),

		RequestID: cloneStringPointer(
			input.RequestID,
		),

		CorrelationID: cloneStringPointer(
			input.CorrelationID,
		),

		Source: cloneStringPointer(
			input.Source,
		),

		IPAddress: cloneStringPointer(
			input.IPAddress,
		),

		UserAgent: cloneStringPointer(
			input.UserAgent,
		),

		Metadata: cloneAuditDataOrEmpty(
			input.Metadata,
		),

		BeforeState: cloneAuditDataNullable(
			input.BeforeState,
		),

		AfterState: cloneAuditDataNullable(
			input.AfterState,
		),

		OccurredAt: occurredAt,
		CreatedAt:  now,
	}

	newEvent := NewEvent{
		ID: event.ID,

		PropertyID: cloneIdentifierPointer(
			event.PropertyID,
		),

		Actor: cloneActor(
			event.Actor,
		),

		Action: event.Action,

		Resource: cloneResource(
			event.Resource,
		),

		Outcome: event.Outcome,

		Message: cloneStringPointer(
			event.Message,
		),

		RequestID: cloneStringPointer(
			event.RequestID,
		),

		CorrelationID: cloneStringPointer(
			event.CorrelationID,
		),

		Source: cloneStringPointer(
			event.Source,
		),

		IPAddress: cloneStringPointer(
			event.IPAddress,
		),

		UserAgent: cloneStringPointer(
			event.UserAgent,
		),

		Metadata: cloneAuditDataOrEmpty(
			event.Metadata,
		),

		BeforeState: cloneAuditDataNullable(
			event.BeforeState,
		),

		AfterState: cloneAuditDataNullable(
			event.AfterState,
		),

		OccurredAt: event.OccurredAt,
	}

	if err := ValidateNewEvent(
		newEvent,
	); err != nil {
		return nil, err
	}

	if err := ValidateEvent(*event); err != nil {
		return nil, err
	}

	if err := s.repository.Record(
		ctx,
		db,
		event,
	); err != nil {
		return nil, err
	}

	return cloneEvent(event), nil
}

// RecordSuccess records a successful audit event using a compact convenience
// API.
func (s *Service) RecordSuccess(
	ctx context.Context,
	propertyID *identifiers.ID,
	actor Actor,
	action string,
	resource Resource,
) (*Event, error) {
	input := Success(
		action,
		resource,
		actor,
	)

	input.PropertyID =
		cloneIdentifierPointer(
			propertyID,
		)

	return s.Record(ctx, input)
}

// RecordFailure records a failed audit event using a compact convenience API.
func (s *Service) RecordFailure(
	ctx context.Context,
	propertyID *identifiers.ID,
	actor Actor,
	action string,
	resource Resource,
	message string,
) (*Event, error) {
	input := Failure(
		action,
		resource,
		actor,
		message,
	)

	input.PropertyID =
		cloneIdentifierPointer(
			propertyID,
		)

	return s.Record(ctx, input)
}

// RecordDenied records a denied operation using a compact convenience API.
func (s *Service) RecordDenied(
	ctx context.Context,
	propertyID *identifiers.ID,
	actor Actor,
	action string,
	resource Resource,
	message string,
) (*Event, error) {
	input := Denied(
		action,
		resource,
		actor,
		message,
	)

	input.PropertyID =
		cloneIdentifierPointer(
			propertyID,
		)

	return s.Record(ctx, input)
}

// -------------------------------------------------------------------------
// Event Retrieval
// -------------------------------------------------------------------------

// GetEvent retrieves one audit event regardless of property scope.
//
// This method is intended for trusted system-level consumers. Property-facing
// APIs should use GetPropertyEvent.
func (s *Service) GetEvent(
	ctx context.Context,
	eventID identifiers.ID,
) (*Event, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if err := ValidateEventLookup(
		eventID,
	); err != nil {
		return nil, err
	}

	event, err := s.repository.GetByID(
		ctx,
		s.db,
		eventID,
	)
	if err != nil {
		return nil, err
	}

	return cloneEvent(event), nil
}

// GetPropertyEvent retrieves one audit event inside a property boundary.
func (s *Service) GetPropertyEvent(
	ctx context.Context,
	propertyID identifiers.ID,
	eventID identifiers.ID,
) (*Event, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	if err := ValidatePropertyEventLookup(
		propertyID,
		eventID,
	); err != nil {
		return nil, err
	}

	event, err :=
		s.repository.GetByPropertyAndID(
			ctx,
			s.db,
			propertyID,
			eventID,
		)
	if err != nil {
		return nil, err
	}

	return cloneEvent(event), nil
}

// -------------------------------------------------------------------------
// General History
// -------------------------------------------------------------------------

func (s *Service) ListEvents(
	ctx context.Context,
	filter ListFilter,
	page pagination.Params,
) ([]Event, pagination.Meta, error) {
	if err := s.ensureReady(); err != nil {
		return nil, pagination.Meta{}, err
	}

	filter = NormalizeListFilter(filter)

	if err := ValidateListFilter(
		filter,
	); err != nil {
		return nil, pagination.Meta{}, err
	}

	events, total, err :=
		s.repository.List(
			ctx,
			s.db,
			filter,
			page,
		)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	return cloneEvents(events),
		pagination.NewMeta(
			page,
			total,
		),
		nil
}

// ListPropertyEvents lists events within one property boundary.
func (s *Service) ListPropertyEvents(
	ctx context.Context,
	propertyID identifiers.ID,
	filter ListFilter,
	page pagination.Params,
) ([]Event, pagination.Meta, error) {
	if propertyID.IsZero() {
		return nil,
			pagination.Meta{},
			ErrEventPropertyMismatch()
	}

	filter.PropertyID = &propertyID

	return s.ListEvents(
		ctx,
		filter,
		page,
	)
}

// -------------------------------------------------------------------------
// Request Trace
// -------------------------------------------------------------------------

// ListRequestTrace returns all events associated with one request in
// chronological order.
func (s *Service) ListRequestTrace(
	ctx context.Context,
	requestID string,
) ([]Event, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	requestID = strings.TrimSpace(requestID)

	if requestID == "" {
		return nil, errors.New(
			"audit request id must not be empty",
		)
	}

	if len(requestID) >
		maxRequestIDLength {
		return nil, errors.New(
			"audit request id exceeds maximum length",
		)
	}

	events, err :=
		s.repository.ListByRequestID(
			ctx,
			s.db,
			requestID,
		)
	if err != nil {
		return nil, err
	}

	return cloneEvents(events), nil
}

// -------------------------------------------------------------------------
// Correlation Trace
// -------------------------------------------------------------------------

// ListCorrelationTrace returns events associated with one correlation ID in
// chronological order.
func (s *Service) ListCorrelationTrace(
	ctx context.Context,
	correlationID string,
	page pagination.Params,
) ([]Event, pagination.Meta, error) {
	if err := s.ensureReady(); err != nil {
		return nil, pagination.Meta{}, err
	}

	correlationID =
		strings.TrimSpace(correlationID)

	if correlationID == "" {
		return nil,
			pagination.Meta{},
			errors.New(
				"audit correlation id must not be empty",
			)
	}

	if len(correlationID) >
		maxCorrelationIDLength {
		return nil,
			pagination.Meta{},
			errors.New(
				"audit correlation id exceeds maximum length",
			)
	}

	events, total, err :=
		s.repository.ListByCorrelationID(
			ctx,
			s.db,
			correlationID,
			page,
		)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	return cloneEvents(events),
		pagination.NewMeta(
			page,
			total,
		),
		nil
}

// -------------------------------------------------------------------------
// Resource History
// -------------------------------------------------------------------------

func (s *Service) ListResourceHistory(
	ctx context.Context,
	propertyID identifiers.ID,
	resourceType string,
	resourceID string,
	page pagination.Params,
) ([]Event, pagination.Meta, error) {
	if err := s.ensureReady(); err != nil {
		return nil, pagination.Meta{}, err
	}

	resource := NormalizeResource(
		Resource{
			Type: resourceType,
			ID:   &resourceID,
		},
	)

	if err := ValidateResource(
		resource,
	); err != nil {
		return nil, pagination.Meta{}, err
	}

	if propertyID.IsZero() {
		return nil,
			pagination.Meta{},
			ErrEventPropertyMismatch()
	}

	events, total, err :=
		s.repository.ListResourceHistory(
			ctx,
			s.db,
			propertyID,
			resource.Type,
			*resource.ID,
			page,
		)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	return cloneEvents(events),
		pagination.NewMeta(
			page,
			total,
		),
		nil
}

// -------------------------------------------------------------------------
// Actor History
// -------------------------------------------------------------------------

func (s *Service) ListActorHistory(
	ctx context.Context,
	propertyID identifiers.ID,
	actorType ActorType,
	actorID string,
	page pagination.Params,
) ([]Event, pagination.Meta, error) {
	if err := s.ensureReady(); err != nil {
		return nil, pagination.Meta{}, err
	}

	actor := NormalizeActor(
		Actor{
			Type: actorType,
			ID:   &actorID,
		},
	)

	if actor.Type == ActorTypeSystem {
		return nil,
			pagination.Meta{},
			ErrSystemActorIdentityNotAllowed()
	}

	if err := ValidateActor(actor); err != nil {
		return nil, pagination.Meta{}, err
	}

	if propertyID.IsZero() {
		return nil,
			pagination.Meta{},
			ErrEventPropertyMismatch()
	}

	events, total, err :=
		s.repository.ListActorHistory(
			ctx,
			s.db,
			propertyID,
			actor.Type,
			*actor.ID,
			page,
		)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	return cloneEvents(events),
		pagination.NewMeta(
			page,
			total,
		),
		nil
}

// -------------------------------------------------------------------------
// Defensive Copies
// -------------------------------------------------------------------------

func cloneEvent(
	event *Event,
) *Event {
	if event == nil {
		return nil
	}

	result := *event

	result.PropertyID =
		cloneIdentifierPointer(
			event.PropertyID,
		)

	result.Actor =
		cloneActor(event.Actor)

	result.Resource =
		cloneResource(event.Resource)

	result.Message =
		cloneStringPointer(
			event.Message,
		)

	result.RequestID =
		cloneStringPointer(
			event.RequestID,
		)

	result.CorrelationID =
		cloneStringPointer(
			event.CorrelationID,
		)

	result.Source =
		cloneStringPointer(
			event.Source,
		)

	result.IPAddress =
		cloneStringPointer(
			event.IPAddress,
		)

	result.UserAgent =
		cloneStringPointer(
			event.UserAgent,
		)

	result.Metadata =
		cloneAuditDataOrEmpty(
			event.Metadata,
		)

	result.BeforeState =
		cloneAuditDataNullable(
			event.BeforeState,
		)

	result.AfterState =
		cloneAuditDataNullable(
			event.AfterState,
		)

	return &result
}

func cloneEvents(
	events []Event,
) []Event {
	if len(events) == 0 {
		return []Event{}
	}

	result := make(
		[]Event,
		0,
		len(events),
	)

	for index := range events {
		cloned := cloneEvent(
			&events[index],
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

func cloneActor(
	actor Actor,
) Actor {
	return Actor{
		Type: actor.Type,

		ID: cloneStringPointer(
			actor.ID,
		),

		Label: cloneStringPointer(
			actor.Label,
		),
	}
}

func cloneResource(
	resource Resource,
) Resource {
	return Resource{
		Type: resource.Type,

		ID: cloneStringPointer(
			resource.ID,
		),
	}
}

func cloneAuditDataOrEmpty(
	data Data,
) Data {
	if len(data) == 0 {
		return Data{}
	}

	return data.Clone()
}

func cloneAuditDataNullable(
	data Data,
) Data {
	if data == nil {
		return nil
	}

	return data.Clone()
}

// -------------------------------------------------------------------------
// Infrastructure
// -------------------------------------------------------------------------

func (s *Service) ensureReady() error {
	if s == nil {
		return errors.New(
			"audit service is not initialized",
		)
	}

	if s.repository == nil {
		return errors.New(
			"audit repository is not initialized",
		)
	}

	if s.db == nil {
		return errors.New(
			"audit database is not initialized",
		)
	}

	if s.clock == nil {
		return errors.New(
			"audit clock is not initialized",
		)
	}

	if s.generateID == nil {
		return errors.New(
			"audit identifier generator is not initialized",
		)
	}

	if s.allowedFutureSkew < 0 {
		return errors.New(
			"audit future clock skew is invalid",
		)
	}

	return nil
}

func (s *Service) now() time.Time {
	return s.clock().UTC()
}
