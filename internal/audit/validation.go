package audit

import (
	"encoding/json"
	"fmt"
	"net"
	"reflect"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/validation"
)

const (
	maxActorIDLength       = 255
	maxActorLabelLength    = 255
	maxActionLength        = 128
	maxResourceTypeLength  = 64
	maxResourceIDLength    = 64
	maxMessageLength       = 10000
	maxRequestIDLength     = 128
	maxCorrelationIDLength = 128
	maxSourceLength        = 64
	maxUserAgentLength     = 2048

	maxMetadataBytes = 64 * 1024
	maxStateBytes    = 256 * 1024

	maxAuditDataDepth = 16

	defaultFutureClockSkew = 5 * time.Minute
)

// sensitiveAuditKeys contains normalized field names that must not be written
// to structured audit data.
//
// This is intentionally a deny-list defense. Callers are still responsible
// for supplying only safe audit projections.
var sensitiveAuditKeys = map[string]struct{}{
	"password": {},

	"passwd": {},

	"pwd": {},

	"secret": {},

	"client_secret": {},

	"api_secret": {},

	"api_key": {},

	"apikey": {},

	"access_token": {},

	"refresh_token": {},

	"id_token": {},

	"authorization": {},

	"proxy_authorization": {},

	"cookie": {},

	"set_cookie": {},

	"session": {},

	"session_id": {},

	"session_token": {},

	"private_key": {},

	"private_key_pem": {},

	"cvv": {},

	"cvc": {},

	"card_number": {},

	"pan": {},

	"pin": {},
}

// -------------------------------------------------------------------------
// Record Input
// -------------------------------------------------------------------------

func ValidateRecordInput(
	input RecordInput,
) error {
	var v validation.Validator

	validateOptionalIdentifier(
		&v,
		"property_id",
		input.PropertyID,
	)

	validateActor(
		&v,
		input.Actor,
	)

	validateAction(
		&v,
		input.Action,
	)

	validateResource(
		&v,
		input.Resource,
	)

	validateOutcome(
		&v,
		input.Outcome,
	)

	validateOptionalText(
		&v,
		"message",
		input.Message,
		maxMessageLength,
	)

	validateOptionalText(
		&v,
		"request_id",
		input.RequestID,
		maxRequestIDLength,
	)

	validateOptionalText(
		&v,
		"correlation_id",
		input.CorrelationID,
		maxCorrelationIDLength,
	)

	validateOptionalText(
		&v,
		"source",
		input.Source,
		maxSourceLength,
	)

	validateIPAddress(
		&v,
		input.IPAddress,
	)

	validateOptionalText(
		&v,
		"user_agent",
		input.UserAgent,
		maxUserAgentLength,
	)

	if err := validateAuditData(
		"metadata",
		input.Metadata,
		maxMetadataBytes,
	); err != nil {
		return err
	}

	if err := validateAuditData(
		"before_state",
		input.BeforeState,
		maxStateBytes,
	); err != nil {
		return err
	}

	if err := validateAuditData(
		"after_state",
		input.AfterState,
		maxStateBytes,
	); err != nil {
		return err
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// New Event
// -------------------------------------------------------------------------

func ValidateNewEvent(
	event NewEvent,
) error {
	var v validation.Validator

	v.Check(
		!event.ID.IsZero(),
		"id",
		"is required",
	)

	validateOptionalIdentifier(
		&v,
		"property_id",
		event.PropertyID,
	)

	validateActor(
		&v,
		event.Actor,
	)

	validateAction(
		&v,
		event.Action,
	)

	validateResource(
		&v,
		event.Resource,
	)

	validateOutcome(
		&v,
		event.Outcome,
	)

	validateOptionalText(
		&v,
		"message",
		event.Message,
		maxMessageLength,
	)

	validateOptionalText(
		&v,
		"request_id",
		event.RequestID,
		maxRequestIDLength,
	)

	validateOptionalText(
		&v,
		"correlation_id",
		event.CorrelationID,
		maxCorrelationIDLength,
	)

	validateOptionalText(
		&v,
		"source",
		event.Source,
		maxSourceLength,
	)

	validateIPAddress(
		&v,
		event.IPAddress,
	)

	validateOptionalText(
		&v,
		"user_agent",
		event.UserAgent,
		maxUserAgentLength,
	)

	v.Check(
		!event.OccurredAt.IsZero(),
		"occurred_at",
		"is required",
	)

	if err := validateAuditData(
		"metadata",
		event.Metadata,
		maxMetadataBytes,
	); err != nil {
		return err
	}

	if err := validateAuditData(
		"before_state",
		event.BeforeState,
		maxStateBytes,
	); err != nil {
		return err
	}

	if err := validateAuditData(
		"after_state",
		event.AfterState,
		maxStateBytes,
	); err != nil {
		return err
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Persisted Event
// -------------------------------------------------------------------------

func ValidateEvent(
	event Event,
) error {
	var v validation.Validator

	v.Check(
		!event.ID.IsZero(),
		"id",
		"is required",
	)

	validateOptionalIdentifier(
		&v,
		"property_id",
		event.PropertyID,
	)

	validateActor(
		&v,
		event.Actor,
	)

	validateAction(
		&v,
		event.Action,
	)

	validateResource(
		&v,
		event.Resource,
	)

	validateOutcome(
		&v,
		event.Outcome,
	)

	validateOptionalText(
		&v,
		"message",
		event.Message,
		maxMessageLength,
	)

	validateOptionalText(
		&v,
		"request_id",
		event.RequestID,
		maxRequestIDLength,
	)

	validateOptionalText(
		&v,
		"correlation_id",
		event.CorrelationID,
		maxCorrelationIDLength,
	)

	validateOptionalText(
		&v,
		"source",
		event.Source,
		maxSourceLength,
	)

	validateIPAddress(
		&v,
		event.IPAddress,
	)

	validateOptionalText(
		&v,
		"user_agent",
		event.UserAgent,
		maxUserAgentLength,
	)

	v.Check(
		!event.OccurredAt.IsZero(),
		"occurred_at",
		"is required",
	)

	v.Check(
		!event.CreatedAt.IsZero(),
		"created_at",
		"is required",
	)

	if err := validateAuditData(
		"metadata",
		event.Metadata,
		maxMetadataBytes,
	); err != nil {
		return err
	}

	if err := validateAuditData(
		"before_state",
		event.BeforeState,
		maxStateBytes,
	); err != nil {
		return err
	}

	if err := validateAuditData(
		"after_state",
		event.AfterState,
		maxStateBytes,
	); err != nil {
		return err
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Timestamp Validation
// -------------------------------------------------------------------------

// ValidateOccurrenceTime verifies that occurredAt is not unrealistically
// ahead of the service clock.
//
// This check is separated from ValidateRecordInput because it requires the
// service's authoritative clock.
func ValidateOccurrenceTime(
	occurredAt time.Time,
	now time.Time,
) error {
	return ValidateOccurrenceTimeWithSkew(
		occurredAt,
		now,
		defaultFutureClockSkew,
	)
}

func ValidateOccurrenceTimeWithSkew(
	occurredAt time.Time,
	now time.Time,
	allowedFutureSkew time.Duration,
) error {
	if occurredAt.IsZero() {
		return nil
	}

	if allowedFutureSkew < 0 {
		allowedFutureSkew = 0
	}

	maximum :=
		now.UTC().Add(
			allowedFutureSkew,
		)

	if occurredAt.UTC().After(maximum) {
		return ErrOccurredAtTooFarInFuture()
	}

	return nil
}

// -------------------------------------------------------------------------
// Actor
// -------------------------------------------------------------------------

func ValidateActor(
	actor Actor,
) error {
	var v validation.Validator

	validateActor(
		&v,
		actor,
	)

	return v.Error()
}

func validateActor(
	v *validation.Validator,
	actor Actor,
) {
	validateActorType(
		v,
		actor.Type,
	)

	validateOptionalText(
		v,
		"actor_id",
		actor.ID,
		maxActorIDLength,
	)

	validateOptionalText(
		v,
		"actor_label",
		actor.Label,
		maxActorLabelLength,
	)

	if !actor.Type.Valid() {
		return
	}

	if actor.Type == ActorTypeSystem {
		if actor.ID != nil &&
			strings.TrimSpace(
				*actor.ID,
			) != "" {
			v.Add(
				"actor_id",
				"must be empty for SYSTEM actors",
			)
		}

		return
	}

	if actor.ID == nil ||
		strings.TrimSpace(
			*actor.ID,
		) == "" {
		v.Add(
			"actor_id",
			fmt.Sprintf(
				"is required for %s actors",
				actor.Type,
			),
		)
	}
}

func ValidateActorType(
	actorType ActorType,
) error {
	var v validation.Validator

	validateActorType(
		&v,
		actorType,
	)

	return v.Error()
}

func validateActorType(
	v *validation.Validator,
	actorType ActorType,
) {
	v.Check(
		actorType.Valid(),
		"actor_type",
		"contains an unsupported value",
	)
}

// -------------------------------------------------------------------------
// Resource
// -------------------------------------------------------------------------

func ValidateResource(
	resource Resource,
) error {
	var v validation.Validator

	validateResource(
		&v,
		resource,
	)

	return v.Error()
}

func validateResource(
	v *validation.Validator,
	resource Resource,
) {
	validateRequiredText(
		v,
		"resource_type",
		resource.Type,
		maxResourceTypeLength,
	)

	validateOptionalText(
		v,
		"resource_id",
		resource.ID,
		maxResourceIDLength,
	)
}

// -------------------------------------------------------------------------
// Action
// -------------------------------------------------------------------------

func ValidateAction(
	action string,
) error {
	var v validation.Validator

	validateAction(
		&v,
		action,
	)

	return v.Error()
}

func validateAction(
	v *validation.Validator,
	action string,
) {
	validateRequiredText(
		v,
		"action",
		action,
		maxActionLength,
	)
}

// -------------------------------------------------------------------------
// Outcome
// -------------------------------------------------------------------------

func ValidateOutcome(
	outcome Outcome,
) error {
	var v validation.Validator

	validateOutcome(
		&v,
		outcome,
	)

	return v.Error()
}

func validateOutcome(
	v *validation.Validator,
	outcome Outcome,
) {
	v.Check(
		outcome.Valid(),
		"outcome",
		"contains an unsupported value",
	)
}

// -------------------------------------------------------------------------
// IP Address
// -------------------------------------------------------------------------

func validateIPAddress(
	v *validation.Validator,
	value *string,
) {
	if value == nil {
		return
	}

	normalized := strings.TrimSpace(
		*value,
	)

	if normalized == "" {
		return
	}

	v.Check(
		net.ParseIP(normalized) != nil,
		"ip_address",
		"must contain a valid IPv4 or IPv6 address",
	)
}

// -------------------------------------------------------------------------
// Structured Audit Data
// -------------------------------------------------------------------------

func validateAuditData(
	field string,
	data Data,
	maximumBytes int,
) error {
	if data == nil {
		return nil
	}

	encoded, err := json.Marshal(data)
	if err != nil {
		return ErrInvalidStructuredData(
			field,
			"must contain JSON-compatible values",
		)
	}

	if len(encoded) > maximumBytes {
		return ErrStructuredDataTooLarge(
			field,
			maximumBytes,
		)
	}

	var normalized any

	if err := json.Unmarshal(
		encoded,
		&normalized,
	); err != nil {
		return ErrInvalidStructuredData(
			field,
			"must contain valid JSON-compatible values",
		)
	}

	object, ok :=
		normalized.(map[string]any)
	if !ok {
		return ErrInvalidStructuredData(
			field,
			"must be a JSON object",
		)
	}

	if err := inspectAuditObject(
		field,
		object,
		"",
		0,
	); err != nil {
		return err
	}

	return nil
}

// inspectAuditObject recursively inspects structured audit data for field
// names that commonly carry credentials or authentication secrets.
//
// This inspection is intentionally recursive because sensitive material may be
// nested several levels below metadata or before/after state.
func inspectAuditObject(
	container string,
	object map[string]any,
	parentPath string,
	depth int,
) error {
	if depth > maxAuditDataDepth {
		return ErrInvalidStructuredData(
			container,
			fmt.Sprintf(
				"must not exceed %d nested levels",
				maxAuditDataDepth,
			),
		)
	}

	for key, value := range object {
		keyPath := key

		if parentPath != "" {
			keyPath =
				parentPath +
					"." +
					key
		}

		if isSensitiveAuditKey(key) {
			return ErrSensitiveField(
				container,
				keyPath,
			)
		}

		switch typed :=
			value.(type) {
		case map[string]any:
			if err := inspectAuditObject(
				container,
				typed,
				keyPath,
				depth+1,
			); err != nil {
				return err
			}

		case []any:
			if err := inspectAuditArray(
				container,
				typed,
				keyPath,
				depth+1,
			); err != nil {
				return err
			}
		}
	}

	return nil
}

func inspectAuditArray(
	container string,
	values []any,
	parentPath string,
	depth int,
) error {
	if depth > maxAuditDataDepth {
		return ErrInvalidStructuredData(
			container,
			fmt.Sprintf(
				"must not exceed %d nested levels",
				maxAuditDataDepth,
			),
		)
	}

	for index, value := range values {
		path := fmt.Sprintf(
			"%s[%d]",
			parentPath,
			index,
		)

		switch typed :=
			value.(type) {
		case map[string]any:
			if err := inspectAuditObject(
				container,
				typed,
				path,
				depth+1,
			); err != nil {
				return err
			}

		case []any:
			if err := inspectAuditArray(
				container,
				typed,
				path,
				depth+1,
			); err != nil {
				return err
			}
		}
	}

	return nil
}

// isSensitiveAuditKey normalizes separators/case before checking the
// prohibited-key set.
//
// Examples:
//
//	access-token
//	AccessToken
//	access_token
//
// normalize into comparable forms.
func isSensitiveAuditKey(
	key string,
) bool {
	normalized :=
		normalizeAuditKey(key)

	if _, exists :=
		sensitiveAuditKeys[normalized]; exists {
		return true
	}

	compact := strings.ReplaceAll(
		normalized,
		"_",
		"",
	)

	for candidate := range sensitiveAuditKeys {
		candidateCompact :=
			strings.ReplaceAll(
				candidate,
				"_",
				"",
			)

		if compact == candidateCompact {
			return true
		}
	}

	return false
}

func normalizeAuditKey(
	key string,
) string {
	key = strings.TrimSpace(key)

	if key == "" {
		return ""
	}

	var builder strings.Builder

	var previousUnderscore bool

	runes := []rune(key)

	for index, current := range runes {
		switch current {
		case '-', ' ', '.', '/', '\\', ':':
			if builder.Len() > 0 &&
				!previousUnderscore {
				builder.WriteRune('_')
				previousUnderscore = true
			}

			continue
		}

		if current >= 'A' &&
			current <= 'Z' {
			if index > 0 &&
				builder.Len() > 0 &&
				!previousUnderscore {
				previous :=
					runes[index-1]

				if previous >= 'a' &&
					previous <= 'z' {
					builder.WriteRune('_')
				}
			}

			builder.WriteRune(
				current + ('a' - 'A'),
			)

			previousUnderscore = false

			continue
		}

		builder.WriteRune(current)
		previousUnderscore = current == '_'
	}

	return strings.Trim(
		builder.String(),
		"_",
	)
}

// -------------------------------------------------------------------------
// JSON Safety
// -------------------------------------------------------------------------

// ValidateDataObject verifies that a standalone Data object is safe for audit
// persistence.
func ValidateDataObject(
	field string,
	data Data,
	maximumBytes int,
) error {
	if strings.TrimSpace(field) == "" {
		field = "data"
	}

	if maximumBytes <= 0 {
		maximumBytes = maxMetadataBytes
	}

	return validateAuditData(
		field,
		data,
		maximumBytes,
	)
}

// -------------------------------------------------------------------------
// List Filters
// -------------------------------------------------------------------------

func ValidateListFilter(
	filter ListFilter,
) error {
	var v validation.Validator

	validateOptionalIdentifier(
		&v,
		"property_id",
		filter.PropertyID,
	)

	if filter.ActorType != nil {
		validateActorType(
			&v,
			*filter.ActorType,
		)
	}

	validateOptionalText(
		&v,
		"actor_id",
		filter.ActorID,
		maxActorIDLength,
	)

	validateOptionalText(
		&v,
		"action",
		filter.Action,
		maxActionLength,
	)

	validateOptionalText(
		&v,
		"resource_type",
		filter.ResourceType,
		maxResourceTypeLength,
	)

	validateOptionalText(
		&v,
		"resource_id",
		filter.ResourceID,
		maxResourceIDLength,
	)

	if filter.Outcome != nil {
		validateOutcome(
			&v,
			*filter.Outcome,
		)
	}

	validateOptionalText(
		&v,
		"request_id",
		filter.RequestID,
		maxRequestIDLength,
	)

	validateOptionalText(
		&v,
		"correlation_id",
		filter.CorrelationID,
		maxCorrelationIDLength,
	)

	validateOptionalText(
		&v,
		"source",
		filter.Source,
		maxSourceLength,
	)

	if filter.OccurredFrom != nil &&
		filter.OccurredTo != nil &&
		filter.OccurredFrom.After(
			*filter.OccurredTo,
		) {
		v.Add(
			"occurred_from",
			"must not be after occurred_to",
		)
	}

	return v.Error()
}

// -------------------------------------------------------------------------
// Lookup
// -------------------------------------------------------------------------

func ValidateEventLookup(
	eventID identifiers.ID,
) error {
	var v validation.Validator

	v.Check(
		!eventID.IsZero(),
		"event_id",
		"is required",
	)

	return v.Error()
}

func ValidatePropertyEventLookup(
	propertyID identifiers.ID,
	eventID identifiers.ID,
) error {
	var v validation.Validator

	v.Check(
		!propertyID.IsZero(),
		"property_id",
		"is required",
	)

	v.Check(
		!eventID.IsZero(),
		"event_id",
		"is required",
	)

	return v.Error()
}

// -------------------------------------------------------------------------
// Generic Value Safety
// -------------------------------------------------------------------------

// IsJSONCompatible is useful to callers building audit metadata
// programmatically.
func IsJSONCompatible(
	value any,
) bool {
	if value == nil {
		return true
	}

	kind := reflect.TypeOf(value)

	if kind == nil {
		return true
	}

	_, err := json.Marshal(value)

	return err == nil
}

// -------------------------------------------------------------------------
// Common Helpers
// -------------------------------------------------------------------------

func validateOptionalIdentifier(
	v *validation.Validator,
	field string,
	value *identifiers.ID,
) {
	if value == nil {
		return
	}

	v.Check(
		!value.IsZero(),
		field,
		"must be a valid identifier",
	)
}

func validateOptionalText(
	v *validation.Validator,
	field string,
	value *string,
	maximum int,
) {
	if value == nil {
		return
	}

	normalized := strings.TrimSpace(
		*value,
	)

	if normalized == "" {
		return
	}

	v.MaxLength(
		field,
		normalized,
		maximum,
	)

	if !utf8.ValidString(normalized) {
		v.Add(
			field,
			"must contain valid UTF-8 text",
		)
	}
}

func validateRequiredText(
	v *validation.Validator,
	field string,
	value string,
	maximum int,
) {
	value = strings.TrimSpace(value)

	v.Required(
		field,
		value,
	)

	if value == "" {
		return
	}

	v.MaxLength(
		field,
		value,
		maximum,
	)

	if !utf8.ValidString(value) {
		v.Add(
			field,
			"must contain valid UTF-8 text",
		)
	}
}
