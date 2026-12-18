package guests

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/audit"
	"github.com/samorca/gcirh/internal/auth"
	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/httpserver"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/logging"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

const (
	maxGuestRequestBodyBytes int64 = 128 * 1024
)

// Handler exposes guest profile operations.
//
// Authentication and authorization remain the responsibility of route
// middleware.
type Handler struct {
	service         *Service
	identityService *IdentityService
	auditService    *audit.Service
	logger          *slog.Logger
}

// HandlerConfig contains dependencies required by Handler.
type HandlerConfig struct {
	Service         *Service
	IdentityService *IdentityService
	AuditService    *audit.Service
	Logger          *slog.Logger
}

// NewHandler creates the guest HTTP handler.
func NewHandler(
	cfg HandlerConfig,
) (*Handler, error) {
	if cfg.Service == nil {
		return nil, errors.New(
			"guest service must not be nil",
		)
	}
	if cfg.IdentityService != nil && cfg.AuditService == nil {
		return nil, errors.New("guest identity audit service must not be nil when identity service is enabled")
	}

	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}

	return &Handler{
		service:         cfg.Service,
		identityService: cfg.IdentityService,
		auditService:    cfg.AuditService,

		logger: logging.Component(
			logger,
			"guests_handler",
		),
	}, nil
}

func (h *Handler) GetIdentity(w http.ResponseWriter, r *http.Request) {
	if !h.identityReady(w, r) {
		return
	}
	propertyID, guestID, ok := guestIdentityIDs(w, r)
	if !ok {
		return
	}
	identity, err := h.identityService.Get(r.Context(), propertyID, guestID)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	if err := h.recordIdentityAudit(r, propertyID, guestID, "guest.identity.read", audit.OutcomeSucceeded); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	setPrivateGuestResponseHeaders(w)
	w.Header().Set("Cache-Control", "no-store")
	if err := httpserver.WriteJSON(w, http.StatusOK, identity); err != nil {
		h.writeResponseFailure(r, err)
	}
}

func (h *Handler) SaveIdentity(w http.ResponseWriter, r *http.Request) {
	if !h.identityReady(w, r) {
		return
	}
	propertyID, guestID, ok := guestIdentityIDs(w, r)
	if !ok {
		return
	}
	var request guestIdentityRequest
	if err := decodeGuestJSON(w, r, &request); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	expiry, err := time.Parse("2006-01-02", strings.TrimSpace(request.PassportExpiryDate))
	if err != nil {
		httpserver.WriteError(w, r, apperrors.InvalidArgument("passport_expiry_date must use YYYY-MM-DD format"))
		return
	}
	identity, err := h.identityService.Save(r.Context(), propertyID, guestID, IdentityInput{
		PassportNumber:     request.PassportNumber,
		PassportCountry:    request.PassportCountry,
		PassportExpiryDate: expiry,
	})
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	if err := h.recordIdentityAudit(r, propertyID, guestID, "guest.identity.modify", audit.OutcomeSucceeded); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	setPrivateGuestResponseHeaders(w)
	w.Header().Set("Cache-Control", "no-store")
	if err := httpserver.WriteJSON(w, http.StatusOK, identity); err != nil {
		h.writeResponseFailure(r, err)
	}
}

func (h *Handler) UploadIdentityDocument(w http.ResponseWriter, r *http.Request) {
	if !h.identityReady(w, r) {
		return
	}
	propertyID, guestID, ok := guestIdentityIDs(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, MaxIdentityDocumentBytes+(64<<10))
	reader, err := r.MultipartReader()
	if err != nil {
		httpserver.WriteError(w, r, apperrors.InvalidArgument("multipart form data is required"))
		return
	}
	var content []byte
	var providedType string
	found := false
	for {
		part, nextErr := reader.NextPart()
		if errors.Is(nextErr, io.EOF) {
			break
		}
		if nextErr != nil {
			httpserver.WriteError(w, r, nextErr)
			return
		}
		if part.FormName() != "document" || found {
			_ = part.Close()
			httpserver.WriteError(w, r, apperrors.InvalidArgument("upload exactly one document field"))
			return
		}
		found = true
		providedType, _, _ = mime.ParseMediaType(part.Header.Get("Content-Type"))
		content, err = io.ReadAll(io.LimitReader(part, MaxIdentityDocumentBytes+1))
		_ = part.Close()
		if err != nil {
			httpserver.WriteError(w, r, err)
			return
		}
		if len(content) > MaxIdentityDocumentBytes {
			httpserver.WriteError(w, r, apperrors.InvalidArgument("identity document exceeds 10 MiB"))
			return
		}
	}
	if !found {
		httpserver.WriteError(w, r, apperrors.InvalidArgument("document field is required"))
		return
	}
	metadata, err := h.identityService.UploadDocument(r.Context(), propertyID, guestID, IdentityDocument{
		Content:     content,
		ContentType: providedType,
	})
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	if err := h.recordIdentityAudit(r, propertyID, guestID, "guest.identity.document.modify", audit.OutcomeSucceeded); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	setPrivateGuestResponseHeaders(w)
	w.Header().Set("Cache-Control", "no-store")
	if err := httpserver.WriteJSON(w, http.StatusOK, metadata); err != nil {
		h.writeResponseFailure(r, err)
	}
}

func (h *Handler) GetIdentityDocument(w http.ResponseWriter, r *http.Request) {
	if !h.identityReady(w, r) {
		return
	}
	propertyID, guestID, ok := guestIdentityIDs(w, r)
	if !ok {
		return
	}
	document, err := h.identityService.GetDocument(r.Context(), propertyID, guestID)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	if err := h.recordIdentityAudit(r, propertyID, guestID, "guest.identity.document.read", audit.OutcomeSucceeded); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", document.ContentType)
	w.Header().Set("Content-Disposition", `attachment; filename="guest-identity-document"`)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(document.Content); err != nil {
		h.logger.ErrorContext(r.Context(), "failed to write guest identity document response", logging.Error(err))
	}
}

func (h *Handler) DeleteIdentity(w http.ResponseWriter, r *http.Request) {
	if !h.identityReady(w, r) {
		return
	}
	propertyID, guestID, ok := guestIdentityIDs(w, r)
	if !ok {
		return
	}
	if err := h.identityService.Delete(r.Context(), propertyID, guestID); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	if err := h.recordIdentityAudit(r, propertyID, guestID, "guest.identity.delete", audit.OutcomeSucceeded); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ExportIdentity(w http.ResponseWriter, r *http.Request) {
	if !h.identityReady(w, r) {
		return
	}
	propertyID, guestID, ok := guestIdentityIDs(w, r)
	if !ok {
		return
	}
	identity, err := h.identityService.Get(r.Context(), propertyID, guestID)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	if err := h.recordIdentityAudit(r, propertyID, guestID, "guest.identity.export", audit.OutcomeSucceeded); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	setPrivateGuestResponseHeaders(w)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Disposition", `attachment; filename="guest-identity-export.json"`)
	if err := httpserver.WriteJSON(w, http.StatusOK, identity); err != nil {
		h.writeResponseFailure(r, err)
	}
}

func (h *Handler) GetIdentityRetentionReport(w http.ResponseWriter, r *http.Request) {
	if !h.identityReady(w, r) {
		return
	}
	propertyID, ok := guestPathID(w, r, "propertyID", "property")
	if !ok {
		return
	}
	report, err := h.identityService.RetentionReport(r.Context(), propertyID)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	if err := h.recordIdentityAudit(r, propertyID, "", "guest.identity.retention_report", audit.OutcomeSucceeded); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	setPrivateGuestResponseHeaders(w)
	w.Header().Set("Cache-Control", "no-store")
	if err := httpserver.WriteJSON(w, http.StatusOK, report); err != nil {
		h.writeResponseFailure(r, err)
	}
}

func (h *Handler) identityReady(w http.ResponseWriter, r *http.Request) bool {
	if h.identityService == nil {
		httpserver.WriteError(w, r, errors.New("guest identity management is not configured"))
		return false
	}
	return true
}

func guestIdentityIDs(w http.ResponseWriter, r *http.Request) (identifiers.ID, identifiers.ID, bool) {
	propertyID, ok := guestPathID(w, r, "propertyID", "property")
	if !ok {
		return "", "", false
	}
	guestID, ok := guestPathID(w, r, "guestID", "guest")
	return propertyID, guestID, ok
}

func (h *Handler) recordIdentityAudit(
	r *http.Request,
	propertyID,
	guestID identifiers.ID,
	action string,
	outcome audit.Outcome,
) error {
	principal, ok := auth.PrincipalFromRequest(r)
	if !ok {
		return errors.New("authenticated principal is required for guest identity audit")
	}
	userID := principal.UserID.String()
	resource := audit.Resource{Type: "guest_identity"}
	if !guestID.IsZero() {
		guestIDText := guestID.String()
		resource.ID = &guestIDText
	}
	input := audit.RecordInput{
		PropertyID: &propertyID,
		Actor:      audit.Actor{Type: audit.ActorTypeUser, ID: &userID},
		Action:     action,
		Resource:   resource,
		Outcome:    outcome,
		Source:     stringPointer("api"),
		UserAgent:  stringPointer(r.UserAgent()),
		Metadata:   audit.Data{"request_method": r.Method},
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		input.IPAddress = &host
	} else if net.ParseIP(r.RemoteAddr) != nil {
		input.IPAddress = stringPointer(r.RemoteAddr)
	}
	if requestID := strings.TrimSpace(r.Header.Get("X-Request-ID")); requestID != "" {
		input.RequestID = &requestID
	}
	_, err := h.auditService.Record(r.Context(), input)
	if err == nil {
		audit.MarkActivityRecorded(r.Context())
	}
	return err
}

func (h *Handler) identityDeniedAudit(action string) httpserver.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			captured := &identityStatusWriter{ResponseWriter: w}
			next.ServeHTTP(captured, r)
			if captured.status != http.StatusUnauthorized &&
				captured.status != http.StatusForbidden {
				return
			}
			propertyID, propertyErr := identifiers.Parse(r.PathValue("propertyID"))
			guestID, guestErr := identifiers.Parse(r.PathValue("guestID"))
			if propertyErr != nil {
				return
			}
			if guestErr != nil {
				guestID = ""
			}
			if err := h.recordIdentityAudit(r, propertyID, guestID, action, audit.OutcomeDenied); err != nil {
				h.logger.ErrorContext(r.Context(), "failed to record denied guest identity access", logging.Error(err))
			}
		})
	}
}

type identityStatusWriter struct {
	http.ResponseWriter
	status int
}

func (w *identityStatusWriter) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *identityStatusWriter) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(data)
}

func (w *identityStatusWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

type guestIdentityRequest struct {
	PassportNumber     string `json:"passport_number"`
	PassportCountry    string `json:"passport_country"`
	PassportExpiryDate string `json:"passport_expiry_date"`
}

// -------------------------------------------------------------------------
// Creation
// -------------------------------------------------------------------------

// Create creates a property-scoped guest profile.
//
// Expected route:
//
//	POST /api/v1/properties/{propertyID}/guests
func (h *Handler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := guestPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	var request guestWriteRequest

	if err := decodeGuestJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	guest, err := h.service.Create(
		r.Context(),
		propertyID,
		request.createInput(),
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivateGuestResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusCreated,
		guest,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Retrieval
// -------------------------------------------------------------------------

// Get returns one staff-facing guest profile.
//
// Expected route:
//
//	GET /api/v1/properties/{propertyID}/guests/{guestID}
func (h *Handler) Get(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, guestID, ok :=
		guestIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	guest, err := h.service.Get(
		r.Context(),
		propertyID,
		guestID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivateGuestResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		guest,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// List returns the property guest directory.
func (h *Handler) List(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := guestPathID(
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

	filter, err := parseGuestListFilter(
		r,
		propertyID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	guests, meta, err := h.service.List(
		r.Context(),
		filter,
		page,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivateGuestResponseHeaders(w)

	if err := httpserver.WriteJSONWithMeta(
		w,
		http.StatusOK,
		guests,
		meta,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Updates
// -------------------------------------------------------------------------

// Update replaces mutable guest profile information.
//
// Expected route:
//
//	PUT /api/v1/properties/{propertyID}/guests/{guestID}
func (h *Handler) Update(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, guestID, ok :=
		guestIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	var request guestWriteRequest

	if err := decodeGuestJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	guest, err := h.service.Update(
		r.Context(),
		propertyID,
		guestID,
		request.updateInput(),
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivateGuestResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		guest,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Contact Matching
// -------------------------------------------------------------------------

// MatchByContact attempts to find one guest using normalized email and/or
// phone.
//
// This endpoint does not create, merge, or modify profiles.
//
// Expected route:
//
//	POST /api/v1/properties/{propertyID}/guests/match
func (h *Handler) MatchByContact(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, ok := guestPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return
	}

	var request guestMatchRequest

	if err := decodeGuestJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	identity := ContactIdentity{
		Email: request.Email,
		Phone: request.Phone,
	}

	guest, err := h.service.MatchByContact(
		r.Context(),
		propertyID,
		identity,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivateGuestResponseHeaders(w)

	// No match is a successful matching result rather than a missing path
	// resource.
	if guest == nil {
		if err := httpserver.WriteJSON(
			w,
			http.StatusOK,
			guestMatchResponse{
				Matched: false,
			},
		); err != nil {
			h.writeResponseFailure(r, err)
		}

		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		guestMatchResponse{
			Matched: true,
			Guest:   guest,
		},
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Guest-Safe Representation
// -------------------------------------------------------------------------

// GetProfile returns the guest-safe representation.
//
// This is useful for a future authenticated guest portal because it excludes
// internal notes and administrative lifecycle metadata.
//
// Expected route:
//
//	GET /api/v1/properties/{propertyID}/guests/{guestID}/profile
func (h *Handler) GetProfile(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, guestID, ok :=
		guestIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	guest, err := h.service.GetActive(
		r.Context(),
		propertyID,
		guestID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	profile := guest.Public()

	setPrivateGuestResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		profile,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Lifecycle
// -------------------------------------------------------------------------

// Deactivate administratively deactivates a guest profile.
func (h *Handler) Deactivate(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleGuestMutation(
		w,
		r,
		h.service.Deactivate,
	)
}

// Reactivate restores a deactivated, non-deleted guest profile.
func (h *Handler) Reactivate(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleGuestMutation(
		w,
		r,
		h.service.Reactivate,
	)
}

// Delete soft-deletes an already-deactivated guest profile when no
// reservations still reference it.
func (h *Handler) Delete(
	w http.ResponseWriter,
	r *http.Request,
) {
	propertyID, guestID, ok :=
		guestIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	if err := h.service.SoftDelete(
		r.Context(),
		propertyID,
		guestID,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	httpserver.WriteNoContent(w)
}

// -------------------------------------------------------------------------
// Request / Response DTOs
// -------------------------------------------------------------------------

type guestWriteRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`

	Email *string `json:"email"`
	Phone *string `json:"phone"`

	PreferredLanguage *string `json:"preferred_language"`

	Notes *string `json:"notes"`
}

type guestMatchRequest struct {
	Email *string `json:"email"`
	Phone *string `json:"phone"`
}

type guestMatchResponse struct {
	Matched bool `json:"matched"`

	Guest *Guest `json:"guest,omitempty"`
}

func (r guestWriteRequest) createInput() CreateInput {
	return CreateInput{
		FirstName: r.FirstName,
		LastName:  r.LastName,

		Email: r.Email,
		Phone: r.Phone,

		PreferredLanguage: r.PreferredLanguage,

		Notes: r.Notes,
	}
}

func (r guestWriteRequest) updateInput() UpdateInput {
	return UpdateInput{
		FirstName: r.FirstName,
		LastName:  r.LastName,

		Email: r.Email,
		Phone: r.Phone,

		PreferredLanguage: r.PreferredLanguage,

		Notes: r.Notes,
	}
}

// -------------------------------------------------------------------------
// List Filters
// -------------------------------------------------------------------------

func parseGuestListFilter(
	r *http.Request,
	propertyID identifiers.ID,
) (ListFilter, error) {
	query := r.URL.Query()

	filter := ListFilter{
		PropertyID: propertyID,

		Search: strings.TrimSpace(
			query.Get("search"),
		),
	}

	if rawEmail := strings.TrimSpace(
		query.Get("email"),
	); rawEmail != "" {
		email := NormalizeEmail(rawEmail)

		filter.Email = &email
	}

	if rawPhone := strings.TrimSpace(
		query.Get("phone"),
	); rawPhone != "" {
		phone := NormalizePhone(rawPhone)

		filter.Phone = &phone
	}

	if rawLanguage := strings.TrimSpace(
		query.Get("preferred_language"),
	); rawLanguage != "" {
		language := NormalizeLanguage(
			rawLanguage,
		)

		filter.PreferredLanguage =
			&language
	}

	var err error

	filter.IncludeDeactivated, err =
		parseGuestOptionalBool(
			query.Get(
				"include_deactivated",
			),
			"include_deactivated",
		)
	if err != nil {
		return ListFilter{}, err
	}

	filter.IncludeDeleted, err =
		parseGuestOptionalBool(
			query.Get("include_deleted"),
			"include_deleted",
		)
	if err != nil {
		return ListFilter{}, err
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
// Path Helpers
// -------------------------------------------------------------------------

func guestIDsFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (
	identifiers.ID,
	identifiers.ID,
	bool,
) {
	propertyID, ok := guestPathID(
		w,
		r,
		"propertyID",
		"property",
	)
	if !ok {
		return "", "", false
	}

	guestID, ok := guestPathID(
		w,
		r,
		"guestID",
		"guest",
	)
	if !ok {
		return "", "", false
	}

	return propertyID, guestID, true
}

func guestPathID(
	w http.ResponseWriter,
	r *http.Request,
	pathName string,
	resource string,
) (identifiers.ID, bool) {
	id, err := parseGuestID(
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

func parseGuestID(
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

// -------------------------------------------------------------------------
// Mutation Helper
// -------------------------------------------------------------------------

type guestMutation func(
	ctx context.Context,
	propertyID identifiers.ID,
	guestID identifiers.ID,
) (*Guest, error)

func (h *Handler) handleGuestMutation(
	w http.ResponseWriter,
	r *http.Request,
	mutation guestMutation,
) {
	propertyID, guestID, ok :=
		guestIDsFromRequest(
			w,
			r,
		)
	if !ok {
		return
	}

	guest, err := mutation(
		r.Context(),
		propertyID,
		guestID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivateGuestResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		guest,
	); err != nil {
		h.writeResponseFailure(r, err)
	}
}

// -------------------------------------------------------------------------
// Boolean Query Parsing
// -------------------------------------------------------------------------

func parseGuestOptionalBool(
	value string,
	field string,
) (bool, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return false, nil
	}

	switch strings.ToLower(value) {
	case "true", "1":
		return true, nil

	case "false", "0":
		return false, nil

	default:
		return false,
			apperrors.InvalidArgument(
				field + " must be a boolean",
			).WithDetails(
				map[string]any{
					field: "must be true or false",
				},
			)
	}
}

// -------------------------------------------------------------------------
// Strict JSON
// -------------------------------------------------------------------------

func decodeGuestJSON(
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
		maxGuestRequestBodyBytes,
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
					"body": "must not exceed 128 KiB",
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
		).WithDetails(
			map[string]any{
				"body": "must contain exactly one JSON object",
			},
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Response Helpers
// -------------------------------------------------------------------------

func setPrivateGuestResponseHeaders(
	w http.ResponseWriter,
) {
	w.Header().Set(
		"Cache-Control",
		"private, no-store",
	)
}

func (h *Handler) writeResponseFailure(
	r *http.Request,
	err error,
) {
	h.logger.ErrorContext(
		r.Context(),
		"failed to encode guest response",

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
