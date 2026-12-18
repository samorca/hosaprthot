package audit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

const auditEventColumns = `
	id,
	property_id,
	actor_type,
	actor_id,
	actor_label,
	action,
	resource_type,
	resource_id,
	outcome,
	message,
	request_id,
	correlation_id,
	source,
	ip_address::text,
	user_agent,
	metadata,
	before_state,
	after_state,
	occurred_at,
	created_at
`

// PostgresRepository implements the append-only audit repository using
// PostgreSQL and pgx.
type PostgresRepository struct{}

// NewPostgresRepository creates the PostgreSQL audit repository.
func NewPostgresRepository() *PostgresRepository {
	return &PostgresRepository{}
}

var _ Repository = (*PostgresRepository)(nil)

// -------------------------------------------------------------------------
// Recording
// -------------------------------------------------------------------------

func (r *PostgresRepository) Record(
	ctx context.Context,
	db database.Querier,
	event *Event,
) error {
	if event == nil {
		return ErrRecordPersistence(
			errors.New(
				"audit event must not be nil",
			),
		)
	}

	metadata, err := marshalAuditData(
		event.Metadata,
		false,
	)
	if err != nil {
		return ErrRecordPersistence(err)
	}

	beforeState, err := marshalAuditData(
		event.BeforeState,
		true,
	)
	if err != nil {
		return ErrRecordPersistence(err)
	}

	afterState, err := marshalAuditData(
		event.AfterState,
		true,
	)
	if err != nil {
		return ErrRecordPersistence(err)
	}

	const query = `
		INSERT INTO audit_events (
			id,
			property_id,
			actor_type,
			actor_id,
			actor_label,
			action,
			resource_type,
			resource_id,
			outcome,
			message,
			request_id,
			correlation_id,
			source,
			ip_address,
			user_agent,
			metadata,
			before_state,
			after_state,
			occurred_at,
			created_at
		)
		VALUES (
			$1,
			$2,
			$3,
			$4,
			$5,
			$6,
			$7,
			$8,
			$9,
			$10,
			$11,
			$12,
			$13,
			$14::inet,
			$15,
			$16::jsonb,
			$17::jsonb,
			$18::jsonb,
			$19,
			$20
		)
	`

	_, err = db.Exec(
		ctx,
		query,
		event.ID.String(),
		auditOptionalIdentifier(
			event.PropertyID,
		),
		event.Actor.Type.String(),
		auditOptionalString(
			event.Actor.ID,
		),
		auditOptionalString(
			event.Actor.Label,
		),
		NormalizeAction(
			event.Action,
		),
		NormalizeResourceType(
			event.Resource.Type,
		),
		auditOptionalString(
			event.Resource.ID,
		),
		event.Outcome.String(),
		auditOptionalString(
			event.Message,
		),
		auditOptionalString(
			event.RequestID,
		),
		auditOptionalString(
			event.CorrelationID,
		),
		auditOptionalSource(
			event.Source,
		),
		auditOptionalString(
			event.IPAddress,
		),
		auditOptionalString(
			event.UserAgent,
		),
		metadata,
		beforeState,
		afterState,
		event.OccurredAt,
		event.CreatedAt,
	)
	if err != nil {
		return ErrRecordPersistence(err)
	}

	return nil
}

// -------------------------------------------------------------------------
// Retrieval
// -------------------------------------------------------------------------

func (r *PostgresRepository) GetByID(
	ctx context.Context,
	db database.Querier,
	eventID identifiers.ID,
) (*Event, error) {
	query := `
		SELECT
			` + auditEventColumns + `
		FROM audit_events
		WHERE id = $1
	`

	event, err := scanAuditEvent(
		db.QueryRow(
			ctx,
			query,
			eventID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrEventNotFound(
				eventID,
			)
		}

		return nil, ErrGetPersistence(err)
	}

	return event, nil
}

func (r *PostgresRepository) GetByPropertyAndID(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	eventID identifiers.ID,
) (*Event, error) {
	query := `
		SELECT
			` + auditEventColumns + `
		FROM audit_events
		WHERE property_id = $1
		  AND id = $2
	`

	event, err := scanAuditEvent(
		db.QueryRow(
			ctx,
			query,
			propertyID.String(),
			eventID.String(),
		),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil,
				ErrEventPropertyMismatch()
		}

		return nil, ErrGetPersistence(err)
	}

	return event, nil
}

// -------------------------------------------------------------------------
// General Listing
// -------------------------------------------------------------------------

func (r *PostgresRepository) List(
	ctx context.Context,
	db database.Querier,
	filter ListFilter,
	page pagination.Params,
) ([]Event, int64, error) {
	where, args := buildAuditWhere(filter)

	return r.listWithCount(
		ctx,
		db,
		where,
		args,
		"occurred_at DESC, id DESC",
		page,
	)
}

// -------------------------------------------------------------------------
// Request Tracing
// -------------------------------------------------------------------------

func (r *PostgresRepository) ListByRequestID(
	ctx context.Context,
	db database.Querier,
	requestID string,
) ([]Event, error) {
	const query = `
		SELECT
			` + auditEventColumns + `
		FROM audit_events
		WHERE request_id = $1
		ORDER BY
			occurred_at ASC,
			id ASC
	`

	return queryAuditEvents(
		ctx,
		db,
		query,
		strings.TrimSpace(requestID),
	)
}

// -------------------------------------------------------------------------
// Correlation Tracing
// -------------------------------------------------------------------------

func (r *PostgresRepository) ListByCorrelationID(
	ctx context.Context,
	db database.Querier,
	correlationID string,
	page pagination.Params,
) ([]Event, int64, error) {
	where := `
		WHERE correlation_id = $1
	`

	args := []any{
		strings.TrimSpace(correlationID),
	}

	return r.listWithCount(
		ctx,
		db,
		where,
		args,
		"occurred_at ASC, id ASC",
		page,
	)
}

// -------------------------------------------------------------------------
// Resource History
// -------------------------------------------------------------------------

func (r *PostgresRepository) ListResourceHistory(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	resourceType string,
	resourceID string,
	page pagination.Params,
) ([]Event, int64, error) {
	where := `
		WHERE property_id = $1
		  AND resource_type = $2
		  AND resource_id = $3
	`

	args := []any{
		propertyID.String(),
		NormalizeResourceType(
			resourceType,
		),
		strings.TrimSpace(resourceID),
	}

	return r.listWithCount(
		ctx,
		db,
		where,
		args,
		"occurred_at DESC, id DESC",
		page,
	)
}

// -------------------------------------------------------------------------
// Actor History
// -------------------------------------------------------------------------

func (r *PostgresRepository) ListActorHistory(
	ctx context.Context,
	db database.Querier,
	propertyID identifiers.ID,
	actorType ActorType,
	actorID string,
	page pagination.Params,
) ([]Event, int64, error) {
	where := `
		WHERE property_id = $1
		  AND actor_type = $2
		  AND actor_id = $3
	`

	args := []any{
		propertyID.String(),
		actorType.String(),
		strings.TrimSpace(actorID),
	}

	return r.listWithCount(
		ctx,
		db,
		where,
		args,
		"occurred_at DESC, id DESC",
		page,
	)
}

// -------------------------------------------------------------------------
// Paginated Query
// -------------------------------------------------------------------------

func (r *PostgresRepository) listWithCount(
	ctx context.Context,
	db database.Querier,
	where string,
	args []any,
	orderBy string,
	page pagination.Params,
) ([]Event, int64, error) {
	countQuery := `
		SELECT COUNT(*)
		FROM audit_events
		` + where

	var total int64

	if err := db.QueryRow(
		ctx,
		countQuery,
		args...,
	).Scan(&total); err != nil {
		return nil, 0,
			ErrListPersistence(err)
	}

	if total == 0 {
		return []Event{}, 0, nil
	}

	query := fmt.Sprintf(
		`
			SELECT
				%s
			FROM audit_events
			%s
			ORDER BY %s
			LIMIT $%d
			OFFSET $%d
		`,
		auditEventColumns,
		where,
		orderBy,
		len(args)+1,
		len(args)+2,
	)

	queryArgs := append(
		append([]any(nil), args...),
		page.Limit(),
		page.Offset(),
	)

	events, err := queryAuditEvents(
		ctx,
		db,
		query,
		queryArgs...,
	)
	if err != nil {
		return nil, 0, err
	}

	return events, total, nil
}

// -------------------------------------------------------------------------
// Filter Query Builder
// -------------------------------------------------------------------------

func buildAuditWhere(
	filter ListFilter,
) (string, []any) {
	conditions := make(
		[]string,
		0,
		14,
	)

	args := make(
		[]any,
		0,
		12,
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

	if filter.ActorType != nil {
		conditions = append(
			conditions,
			"actor_type = "+
				add(
					filter.ActorType.String(),
				),
		)
	}

	if filter.ActorID != nil {
		conditions = append(
			conditions,
			"actor_id = "+
				add(
					strings.TrimSpace(
						*filter.ActorID,
					),
				),
		)
	}

	if filter.Action != nil {
		conditions = append(
			conditions,
			"action = "+
				add(
					NormalizeAction(
						*filter.Action,
					),
				),
		)
	}

	if filter.ResourceType != nil {
		conditions = append(
			conditions,
			"resource_type = "+
				add(
					NormalizeResourceType(
						*filter.ResourceType,
					),
				),
		)
	}

	if filter.ResourceID != nil {
		conditions = append(
			conditions,
			"resource_id = "+
				add(
					strings.TrimSpace(
						*filter.ResourceID,
					),
				),
		)
	}

	if filter.Outcome != nil {
		conditions = append(
			conditions,
			"outcome = "+
				add(
					filter.Outcome.String(),
				),
		)
	}

	if filter.RequestID != nil {
		conditions = append(
			conditions,
			"request_id = "+
				add(
					strings.TrimSpace(
						*filter.RequestID,
					),
				),
		)
	}

	if filter.CorrelationID != nil {
		conditions = append(
			conditions,
			"correlation_id = "+
				add(
					strings.TrimSpace(
						*filter.CorrelationID,
					),
				),
		)
	}

	if filter.Source != nil {
		conditions = append(
			conditions,
			"source = "+
				add(
					NormalizeSource(
						*filter.Source,
					),
				),
		)
	}

	if filter.OccurredFrom != nil {
		conditions = append(
			conditions,
			"occurred_at >= "+
				add(
					filter.OccurredFrom.UTC(),
				),
		)
	}

	if filter.OccurredTo != nil {
		conditions = append(
			conditions,
			"occurred_at <= "+
				add(
					filter.OccurredTo.UTC(),
				),
		)
	}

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
// Collection Query
// -------------------------------------------------------------------------

func queryAuditEvents(
	ctx context.Context,
	db database.Querier,
	query string,
	args ...any,
) ([]Event, error) {
	rows, err := db.Query(
		ctx,
		query,
		args...,
	)
	if err != nil {
		return nil, ErrListPersistence(err)
	}
	defer rows.Close()

	events := make([]Event, 0)

	for rows.Next() {
		event, scanErr :=
			scanAuditEvent(rows)
		if scanErr != nil {
			return nil,
				ErrListPersistence(
					scanErr,
				)
		}

		events = append(
			events,
			*event,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, ErrListPersistence(err)
	}

	return events, nil
}

// -------------------------------------------------------------------------
// Scanner
// -------------------------------------------------------------------------

func scanAuditEvent(
	row pgx.Row,
) (*Event, error) {
	var event Event

	var id string
	var propertyID *string

	var actorType string
	var actorID *string
	var actorLabel *string

	var resourceType string
	var resourceID *string

	var outcome string

	var metadataJSON []byte
	var beforeStateJSON []byte
	var afterStateJSON []byte

	if err := row.Scan(
		&id,
		&propertyID,
		&actorType,
		&actorID,
		&actorLabel,
		&event.Action,
		&resourceType,
		&resourceID,
		&outcome,
		&event.Message,
		&event.RequestID,
		&event.CorrelationID,
		&event.Source,
		&event.IPAddress,
		&event.UserAgent,
		&metadataJSON,
		&beforeStateJSON,
		&afterStateJSON,
		&event.OccurredAt,
		&event.CreatedAt,
	); err != nil {
		return nil, err
	}

	parsedID, err := parseAuditID(
		id,
		"event",
	)
	if err != nil {
		return nil, err
	}

	parsedPropertyID, err :=
		parseOptionalAuditID(
			propertyID,
			"property",
		)
	if err != nil {
		return nil, err
	}

	parsedActorType :=
		ParseActorType(actorType)

	if !parsedActorType.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored audit actor type %q",
			actorType,
		)
	}

	parsedOutcome :=
		ParseOutcome(outcome)

	if !parsedOutcome.Valid() {
		return nil, fmt.Errorf(
			"unsupported stored audit outcome %q",
			outcome,
		)
	}

	metadata, err := unmarshalAuditData(
		metadataJSON,
		false,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"decode stored audit metadata: %w",
			err,
		)
	}

	beforeState, err := unmarshalAuditData(
		beforeStateJSON,
		true,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"decode stored audit before state: %w",
			err,
		)
	}

	afterState, err := unmarshalAuditData(
		afterStateJSON,
		true,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"decode stored audit after state: %w",
			err,
		)
	}

	event.ID = parsedID
	event.PropertyID = parsedPropertyID

	event.Actor = NormalizeActor(
		Actor{
			Type: parsedActorType,

			ID: actorID,

			Label: actorLabel,
		},
	)

	event.Action =
		NormalizeAction(
			event.Action,
		)

	event.Resource =
		NormalizeResource(
			Resource{
				Type: resourceType,

				ID: resourceID,
			},
		)

	event.Outcome = parsedOutcome

	event.Message =
		NormalizeOptionalString(
			event.Message,
		)

	event.RequestID =
		NormalizeOptionalString(
			event.RequestID,
		)

	event.CorrelationID =
		NormalizeOptionalString(
			event.CorrelationID,
		)

	if event.Source != nil {
		source := NormalizeSource(
			*event.Source,
		)

		if source == "" {
			event.Source = nil
		} else {
			event.Source = &source
		}
	}

	event.IPAddress =
		NormalizeIPAddress(
			event.IPAddress,
		)

	event.UserAgent =
		NormalizeOptionalString(
			event.UserAgent,
		)

	event.Metadata = metadata
	event.BeforeState = beforeState
	event.AfterState = afterState

	event.OccurredAt =
		event.OccurredAt.UTC()

	event.CreatedAt =
		event.CreatedAt.UTC()

	return &event, nil
}

// -------------------------------------------------------------------------
// JSON Helpers
// -------------------------------------------------------------------------

func marshalAuditData(
	data Data,
	nullable bool,
) (any, error) {
	if data == nil {
		if nullable {
			return nil, nil
		}

		return []byte(`{}`), nil
	}

	encoded, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf(
			"marshal audit structured data: %w",
			err,
		)
	}

	return encoded, nil
}

func unmarshalAuditData(
	encoded []byte,
	nullable bool,
) (Data, error) {
	if len(encoded) == 0 ||
		string(encoded) == "null" {
		if nullable {
			return nil, nil
		}

		return Data{}, nil
	}

	var data Data

	if err := json.Unmarshal(
		encoded,
		&data,
	); err != nil {
		return nil, err
	}

	if data == nil {
		if nullable {
			return nil, nil
		}

		return Data{}, nil
	}

	return data, nil
}

// -------------------------------------------------------------------------
// Identifier Helpers
// -------------------------------------------------------------------------

func parseAuditID(
	value string,
	resource string,
) (identifiers.ID, error) {
	id, err := identifiers.Parse(
		strings.TrimSpace(value),
	)
	if err != nil {
		return "", fmt.Errorf(
			"parse stored audit %s identifier: %w",
			resource,
			err,
		)
	}

	return id, nil
}

func parseOptionalAuditID(
	value *string,
	resource string,
) (*identifiers.ID, error) {
	if value == nil {
		return nil, nil
	}

	parsed, err := parseAuditID(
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

func auditOptionalIdentifier(
	value *identifiers.ID,
) any {
	if value == nil || value.IsZero() {
		return nil
	}

	return value.String()
}

func auditOptionalString(
	value *string,
) any {
	normalized := NormalizeOptionalString(value)

	if normalized == nil {
		return nil
	}

	return *normalized
}

func auditOptionalSource(
	value *string,
) any {
	if value == nil {
		return nil
	}

	source := NormalizeSource(*value)

	if source == "" {
		return nil
	}

	return source
}
