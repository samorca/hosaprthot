package audit

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/httpserver"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/logging"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

const maxAuditRequestBodyBytes int64 = 512 * 1024

// Handler exposes audit-domain HTTP operations.
//
// Audit events are append-only. Consequently, this handler intentionally
// exposes no update or delete operations.
type Handler struct {
	service *Service
	logger  *slog.Logger
}

// HandlerConfig contains dependencies required by Handler.
type HandlerConfig struct {
	Service *Service
	Logger  *slog.Logger
}

// NewHandler creates the audit HTTP handler.
func NewHandler(
	cfg HandlerConfig,
) (*Handler, error) {
	if cfg.Service == nil {
		return nil, errors.New(
			"audit service must not be nil",
		)
	}

	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}

	return &Handler{
		service: cfg.Service,

		logger: logging.Component(
			logger,
			"audit_handler",
		),
	}, nil
}

// -------------------------------------------------------------------------
// Recording
// -------------------------------------------------------------------------

// RecordEvent records one audit event.
//
// This operation should normally be protected by service-to-service/internal
// authorization rather than ordinary user-facing permissions. Most business
// domains should prefer Service.RecordWithQuerier when the audit event needs
// to participate in the same database transaction as the business mutation.
func (h *Handler) RecordEvent(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request auditRecordRequest

	if err := decodeAuditJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	input, err := request.input()
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	event, err := h.service.Record(
		r.Context(),
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setAuditResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusCreated,
		event,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// System-Level Retrieval
// -------------------------------------------------------------------------

// GetEvent performs a trusted system-level lookup without property scoping.
//
// Property-facing APIs should use GetPropertyEvent.
func (h *Handler) GetEvent(
	w http.ResponseWriter,
	r *http.Request,
) {
	eventID, ok := auditPathID(
		w,
		r,
		"eventID",
		"audit event",
	)
	if !ok {
		return
	}

	event, err := h.service.GetEvent(
		r.Context(),
		eventID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeEvent(w, r, event)
}

// -------------------------------------------------------------------------
// Property-Scoped Retrieval
// -------------------------------------------------------------------------

func (h *Handler) GetPropertyEvent(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, eventID, ok :=
		auditPropertyEventIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	event, err :=
		h.service.GetPropertyEvent(
			r.Context(),
			propertyID,
			eventID,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	h.writeEvent(w, r, event)
}

func (h *Handler) ListPropertyEvents(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := auditPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	page, err := pagination.ParseQuery(
		r.URL.Query(),
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	filter, err := parseAuditListFilter(
		r,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	events, meta, err :=
		h.service.ListPropertyEvents(
			r.Context(),
			propertyID,
			filter,
			page,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setAuditResponseHeaders(w)

	if err := httpserver.WriteJSONWithMeta(
		w,
		http.StatusOK,
		events,
		meta,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// System-Level Listing
// -------------------------------------------------------------------------

func (h *Handler) ListEvents(
	w http.ResponseWriter,
	r *http.Request,
) {
	page, err := pagination.ParseQuery(
		r.URL.Query(),
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	filter, err := parseAuditListFilter(
		r,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	events, meta, err :=
		h.service.ListEvents(
			r.Context(),
			filter,
			page,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setAuditResponseHeaders(w)

	if err := httpserver.WriteJSONWithMeta(
		w,
		http.StatusOK,
		events,
		meta,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Request Trace
// -------------------------------------------------------------------------

func (h *Handler) ListRequestTrace(
	w http.ResponseWriter,
	r *http.Request,
) {
	requestID := strings.TrimSpace(
		r.PathValue("requestID"),
	)

	if requestID == "" {
		httpserver.WriteError(
			w,
			r,
			apperrors.InvalidArgument(
				"request id is required",
			),
		)
		return
	}

	events, err :=
		h.service.ListRequestTrace(
			r.Context(),
			requestID,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setAuditResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		events,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Correlation Trace
// -------------------------------------------------------------------------

func (h *Handler) ListCorrelationTrace(
	w http.ResponseWriter,
	r *http.Request,
) {
	correlationID := strings.TrimSpace(
		r.PathValue("correlationID"),
	)

	if correlationID == "" {
		httpserver.WriteError(
			w,
			r,
			apperrors.InvalidArgument(
				"correlation id is required",
			),
		)
		return
	}

	page, err := pagination.ParseQuery(
		r.URL.Query(),
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	events, meta, err :=
		h.service.ListCorrelationTrace(
			r.Context(),
			correlationID,
			page,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setAuditResponseHeaders(w)

	if err := httpserver.WriteJSONWithMeta(
		w,
		http.StatusOK,
		events,
		meta,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Resource History
// -------------------------------------------------------------------------

func (h *Handler) ListResourceHistory(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := auditPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	resourceType := NormalizeResourceType(
		r.PathValue("resourceType"),
	)

	resourceID := strings.TrimSpace(
		r.PathValue("resourceID"),
	)

	resource := Resource{
		Type: resourceType,
		ID:   &resourceID,
	}

	resource = NormalizeResource(resource)

	if err := ValidateResource(resource); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	page, err := pagination.ParseQuery(
		r.URL.Query(),
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	events, meta, err :=
		h.service.ListResourceHistory(
			r.Context(),
			propertyID,
			resource.Type,
			*resource.ID,
			page,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setAuditResponseHeaders(w)

	if err := httpserver.WriteJSONWithMeta(
		w,
		http.StatusOK,
		events,
		meta,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Actor History
// -------------------------------------------------------------------------

func (h *Handler) ListActorHistory(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := auditPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	actorType := ParseActorType(
		r.PathValue("actorType"),
	)

	if err := ValidateActorType(
		actorType,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	actorID := strings.TrimSpace(
		r.PathValue("actorID"),
	)

	if actorID == "" {
		httpserver.WriteError(
			w,
			r,
			apperrors.InvalidArgument(
				"actor id is required",
			),
		)
		return
	}

	page, err := pagination.ParseQuery(
		r.URL.Query(),
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	events, meta, err :=
		h.service.ListActorHistory(
			r.Context(),
			propertyID,
			actorType,
			actorID,
			page,
		)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setAuditResponseHeaders(w)

	if err := httpserver.WriteJSONWithMeta(
		w,
		http.StatusOK,
		events,
		meta,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Request DTOs
// -------------------------------------------------------------------------

type auditRecordRequest struct {
	PropertyID *string `json:"property_id"`

	Actor auditActorRequest `json:"actor"`

	Action string `json:"action"`

	Resource auditResourceRequest `json:"resource"`

	Outcome string `json:"outcome"`

	Message *string `json:"message"`

	RequestID *string `json:"request_id"`

	CorrelationID *string `json:"correlation_id"`

	Source *string `json:"source"`

	IPAddress *string `json:"ip_address"`

	UserAgent *string `json:"user_agent"`

	Metadata Data `json:"metadata"`

	BeforeState Data `json:"before_state"`

	AfterState Data `json:"after_state"`

	OccurredAt *string `json:"occurred_at"`
}

type auditActorRequest struct {
	Type string `json:"type"`

	ID *string `json:"id"`

	Label *string `json:"label"`
}

type auditResourceRequest struct {
	Type string `json:"type"`

	ID *string `json:"id"`
}

// -------------------------------------------------------------------------
// Request Conversion
// -------------------------------------------------------------------------

func (r auditRecordRequest) input() (
	RecordInput,
	error,
) {
	propertyID, err :=
		parseOptionalAuditRequestID(
			r.PropertyID,
			"property_id",
			"property",
		)
	if err != nil {
		return RecordInput{}, err
	}

	occurredAt, err :=
		parseOptionalAuditTime(
			r.OccurredAt,
			"occurred_at",
		)
	if err != nil {
		return RecordInput{}, err
	}

	var occurred time.Time

	if occurredAt != nil {
		occurred = *occurredAt
	}

	input := NormalizeRecordInput(
		RecordInput{
			PropertyID: propertyID,

			Actor: Actor{
				Type: ParseActorType(
					r.Actor.Type,
				),

				ID: r.Actor.ID,

				Label: r.Actor.Label,
			},

			Action: r.Action,

			Resource: Resource{
				Type: r.Resource.Type,

				ID: r.Resource.ID,
			},

			Outcome: ParseOutcome(
				r.Outcome,
			),

			Message: r.Message,

			RequestID: r.RequestID,

			CorrelationID: r.CorrelationID,

			Source: r.Source,

			IPAddress: r.IPAddress,

			UserAgent: r.UserAgent,

			Metadata: r.Metadata,

			BeforeState: r.BeforeState,

			AfterState: r.AfterState,

			OccurredAt: occurred,
		},
	)

	if err := ValidateRecordInput(
		input,
	); err != nil {
		return RecordInput{}, err
	}

	return input, nil
}

// -------------------------------------------------------------------------
// List Filtering
// -------------------------------------------------------------------------

func parseAuditListFilter(
	r *http.Request,
) (ListFilter, error) {
	query := r.URL.Query()

	filter := ListFilter{}

	if value := strings.TrimSpace(
		query.Get("property_id"),
	); value != "" {
		id, err := parseAuditRequestID(
			value,
			"property_id",
			"property",
		)
		if err != nil {
			return ListFilter{}, err
		}

		filter.PropertyID = &id
	}

	if value := strings.TrimSpace(
		query.Get("actor_type"),
	); value != "" {
		actorType :=
			ParseActorType(value)

		if err := ValidateActorType(
			actorType,
		); err != nil {
			return ListFilter{}, err
		}

		filter.ActorType = &actorType
	}

	if value := strings.TrimSpace(
		query.Get("actor_id"),
	); value != "" {
		filter.ActorID = &value
	}

	if value := strings.TrimSpace(
		query.Get("action"),
	); value != "" {
		filter.Action = &value
	}

	if value := strings.TrimSpace(
		query.Get("resource_type"),
	); value != "" {
		filter.ResourceType = &value
	}

	if value := strings.TrimSpace(
		query.Get("resource_id"),
	); value != "" {
		filter.ResourceID = &value
	}

	if value := strings.TrimSpace(
		query.Get("outcome"),
	); value != "" {
		outcome := ParseOutcome(value)

		if err := ValidateOutcome(
			outcome,
		); err != nil {
			return ListFilter{}, err
		}

		filter.Outcome = &outcome
	}

	if value := strings.TrimSpace(
		query.Get("request_id"),
	); value != "" {
		filter.RequestID = &value
	}

	if value := strings.TrimSpace(
		query.Get("correlation_id"),
	); value != "" {
		filter.CorrelationID = &value
	}

	if value := strings.TrimSpace(
		query.Get("source"),
	); value != "" {
		filter.Source = &value
	}

	if value := strings.TrimSpace(
		query.Get("occurred_from"),
	); value != "" {
		parsed, err :=
			parseAuditTime(
				value,
				"occurred_from",
			)
		if err != nil {
			return ListFilter{}, err
		}

		filter.OccurredFrom = &parsed
	}

	if value := strings.TrimSpace(
		query.Get("occurred_to"),
	); value != "" {
		parsed, err :=
			parseAuditTime(
				value,
				"occurred_to",
			)
		if err != nil {
			return ListFilter{}, err
		}

		filter.OccurredTo = &parsed
	}

	filter = NormalizeListFilter(filter)

	if err := ValidateListFilter(
		filter,
	); err != nil {
		return ListFilter{}, err
	}

	return filter, nil
}

// -------------------------------------------------------------------------
// Identifier Parsing
// -------------------------------------------------------------------------

func auditPropertyEventIDsFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (
	identifiers.ID,
	identifiers.ID,
	bool,
) {
	propertyID, ok := auditPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return "", "", false
	}

	eventID, ok := auditPathID(
		w,
		r,
		"eventID",
		"audit event",
	)
	if !ok {
		return "", "", false
	}

	return propertyID, eventID, true
}

func auditPathID(
	w http.ResponseWriter,
	r *http.Request,
	pathName string,
	resource string,
) (identifiers.ID, bool) {
	id, err := parseAuditRequestID(
		r.PathValue(pathName),
		pathName,
		resource,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return "", false
	}

	return id, true
}

func parseAuditRequestID(
	value string,
	field string,
	resource string,
) (identifiers.ID, error) {
	id, err := identifiers.Parse(
		strings.TrimSpace(value),
	)
	if err != nil {
		return "", apperrors.InvalidArgument(
			resource + " id is invalid",
		).WithDetails(
			map[string]any{
				field: "must be a valid identifier",
			},
		)
	}

	return id, nil
}

func parseOptionalAuditRequestID(
	value *string,
	field string,
	resource string,
) (*identifiers.ID, error) {
	if value == nil {
		return nil, nil
	}

	normalized := strings.TrimSpace(
		*value,
	)

	if normalized == "" {
		return nil, nil
	}

	id, err := parseAuditRequestID(
		normalized,
		field,
		resource,
	)
	if err != nil {
		return nil, err
	}

	return &id, nil
}

// -------------------------------------------------------------------------
// Time Parsing
// -------------------------------------------------------------------------

func parseAuditTime(
	value string,
	field string,
) (time.Time, error) {
	parsed, err := time.Parse(
		time.RFC3339,
		strings.TrimSpace(value),
	)
	if err != nil {
		return time.Time{},
			apperrors.InvalidArgument(
				field + " is invalid",
			).WithDetails(
				map[string]any{
					field: "must use RFC3339 format",
				},
			)
	}

	return parsed.UTC(), nil
}

func parseOptionalAuditTime(
	value *string,
	field string,
) (*time.Time, error) {
	if value == nil {
		return nil, nil
	}

	normalized := strings.TrimSpace(
		*value,
	)

	if normalized == "" {
		return nil, nil
	}

	parsed, err := parseAuditTime(
		normalized,
		field,
	)
	if err != nil {
		return nil, err
	}

	return &parsed, nil
}

// -------------------------------------------------------------------------
// Strict JSON
// -------------------------------------------------------------------------

func decodeAuditJSON(
	w http.ResponseWriter,
	r *http.Request,
	destination any,
) error {
	if r == nil || r.Body == nil {
		return apperrors.InvalidArgument(
			"request body is required",
		)
	}

	r.Body = http.MaxBytesReader(
		w,
		r.Body,
		maxAuditRequestBodyBytes,
	)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(
		destination,
	); err != nil {
		var maxBytesErr *http.MaxBytesError

		switch {
		case errors.As(
			err,
			&maxBytesErr,
		):
			return apperrors.InvalidArgument(
				"request body is too large",
			).WithDetails(
				map[string]any{
					"body": "must not exceed 512 KiB",
				},
			)

		case errors.Is(err, io.EOF):
			return apperrors.InvalidArgument(
				"request body is required",
			)

		default:
			return apperrors.InvalidArgument(
				"request body contains invalid JSON",
			).WithDetails(
				map[string]any{
					"body": "must contain a valid JSON object",
				},
			)
		}
	}

	if err := decoder.Decode(
		&struct{}{},
	); !errors.Is(err, io.EOF) {
		return apperrors.InvalidArgument(
			"request body must contain exactly one JSON object",
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Response Helpers
// -------------------------------------------------------------------------

func setAuditResponseHeaders(
	w http.ResponseWriter,
) {
	w.Header().Set(
		"Cache-Control",
		"private, no-store",
	)
}

func (h *Handler) writeEvent(
	w http.ResponseWriter,
	r *http.Request,
	event *Event,
) {
	setAuditResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		event,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

func (h *Handler) writeResponseFailure(
	r *http.Request,
	err error,
) {
	h.logger.ErrorContext(
		r.Context(),
		"failed to encode audit response",

		slog.String(
			logging.FieldRequestID,
			httpserver.RequestIDFromRequest(r),
		),

		slog.String(
			logging.FieldMethod,
			r.Method,
		),

		slog.String(
			logging.FieldPath,
			r.URL.Path,
		),

		logging.Error(err),
	)
}
