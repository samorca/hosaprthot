package organizations

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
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
	"github.com/samorca/gcirh/internal/reporting"
)

const maxRequestBodyBytes int64 = 128 * 1024

type Handler struct {
	service *Service
	audit   *audit.Service
	logger  *slog.Logger
}

type HandlerConfig struct {
	Service *Service
	Audit   *audit.Service
	Logger  *slog.Logger
}

func NewHandler(cfg HandlerConfig) (*Handler, error) {
	if cfg.Service == nil {
		return nil, errors.New("organizations service must not be nil")
	}
	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}
	return &Handler{
		service: cfg.Service,
		audit:   cfg.Audit,
		logger:  logging.Component(logger, "organizations_handler"),
	}, nil
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	principal, err := auth.RequirePrincipal(r)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	items, err := h.service.ListForUser(r.Context(), principal.UserID)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	h.writeJSON(w, r, http.StatusOK, items)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var input OrganizationInput
	if err := decodeJSON(w, r, &input); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	principal, err := auth.RequirePrincipal(r)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	item, err := h.service.Create(r.Context(), principal.UserID, input)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	h.writeJSON(w, r, http.StatusCreated, item)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	item, err := h.service.Get(r.Context(), r.PathValue("organizationID"))
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	h.writeJSON(w, r, http.StatusOK, item)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	var input OrganizationInput
	if err := decodeJSON(w, r, &input); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	item, err := h.service.Update(
		r.Context(),
		r.PathValue("organizationID"),
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	h.writeJSON(w, r, http.StatusOK, item)
}

func (h *Handler) ListProperties(w http.ResponseWriter, r *http.Request) {
	page, err := pagination.ParseQuery(r.URL.Query())
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	result, err := h.service.ListProperties(
		r.Context(),
		r.PathValue("organizationID"),
		page,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	h.writeJSONWithMeta(w, r, http.StatusOK, result.Items, result.Meta)
}

func (h *Handler) CreateBranch(w http.ResponseWriter, r *http.Request) {
	var input BranchCreateInput
	if err := decodeJSON(w, r, &input); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	property, err := h.service.CreateBranch(
		r.Context(),
		r.PathValue("organizationID"),
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	h.writeJSON(w, r, http.StatusCreated, property)
}

func (h *Handler) ListBrands(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ListBrands(r.Context(), r.PathValue("organizationID"))
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	h.writeJSON(w, r, http.StatusOK, items)
}

func (h *Handler) GetBrand(w http.ResponseWriter, r *http.Request) {
	item, err := h.service.GetBrand(
		r.Context(),
		r.PathValue("organizationID"),
		r.PathValue("brandID"),
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	h.writeJSON(w, r, http.StatusOK, item)
}

func (h *Handler) CreateBrand(w http.ResponseWriter, r *http.Request) {
	var input BrandInput
	if err := decodeJSON(w, r, &input); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	item, err := h.service.CreateBrand(
		r.Context(),
		r.PathValue("organizationID"),
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	h.writeJSON(w, r, http.StatusCreated, item)
}

func (h *Handler) UpdateBrand(w http.ResponseWriter, r *http.Request) {
	var input BrandInput
	if err := decodeJSON(w, r, &input); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	item, err := h.service.UpdateBrand(
		r.Context(),
		r.PathValue("organizationID"),
		r.PathValue("brandID"),
		input,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	h.writeJSON(w, r, http.StatusOK, item)
}

func (h *Handler) AssignPropertyToBrand(w http.ResponseWriter, r *http.Request) {
	var input struct {
		PropertyID string `json:"property_id"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	if err := h.service.AssignPropertyToBrand(
		r.Context(),
		r.PathValue("organizationID"),
		r.PathValue("brandID"),
		input.PropertyID,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) UnassignPropertyFromBrand(w http.ResponseWriter, r *http.Request) {
	if err := h.service.UnassignPropertyFromBrand(
		r.Context(),
		r.PathValue("organizationID"),
		r.PathValue("brandID"),
		r.PathValue("propertyID"),
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) BrandReport(w http.ResponseWriter, r *http.Request) {
	period, err := brandReportPeriodFromRequest(r)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	result, err := h.service.GetBrandReport(
		r.Context(),
		r.PathValue("organizationID"),
		r.PathValue("brandID"),
		period,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	h.writeJSON(w, r, http.StatusOK, result)
}

func (h *Handler) BrandFinancialReport(w http.ResponseWriter, r *http.Request) {
	period, err := brandReportPeriodFromRequest(r)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	result, err := h.service.GetBrandFinancialReport(
		r.Context(),
		r.PathValue("organizationID"),
		r.PathValue("brandID"),
		period,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	h.writeJSON(w, r, http.StatusOK, result)
}

func brandReportPeriodFromRequest(r *http.Request) (reporting.Period, error) {
	fromRaw := strings.TrimSpace(r.URL.Query().Get("from"))
	toRaw := strings.TrimSpace(r.URL.Query().Get("to"))
	if fromRaw == "" || toRaw == "" {
		return reporting.Period{}, apperrors.InvalidArgument(
			"reporting period is required",
		).WithDetails(map[string]any{
			"from": "must contain an RFC3339 timestamp",
			"to":   "must contain an RFC3339 timestamp",
		})
	}
	from, err := time.Parse(time.RFC3339, fromRaw)
	if err != nil {
		return reporting.Period{}, apperrors.InvalidArgument(
			"from must be an RFC3339 timestamp",
		)
	}
	to, err := time.Parse(time.RFC3339, toRaw)
	if err != nil {
		return reporting.Period{}, apperrors.InvalidArgument(
			"to must be an RFC3339 timestamp",
		)
	}
	return reporting.Period{From: from, To: to}, nil
}

func (h *Handler) LinkProperty(w http.ResponseWriter, r *http.Request) {
	var request struct {
		PropertyID string `json:"property_id"`
	}
	if err := decodeJSON(w, r, &request); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	if err := h.service.LinkProperty(
		r.Context(),
		r.PathValue("organizationID"),
		request.PropertyID,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) UnlinkProperty(w http.ResponseWriter, r *http.Request) {
	if err := h.service.UnlinkProperty(
		r.Context(),
		r.PathValue("organizationID"),
		r.PathValue("propertyID"),
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListPropertyMembers(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ListPropertyMembers(
		r.Context(),
		r.PathValue("organizationID"),
		r.PathValue("propertyID"),
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	h.writeJSON(w, r, http.StatusOK, items)
}

func (h *Handler) AddPropertyMember(w http.ResponseWriter, r *http.Request) {
	var request struct {
		UserID string `json:"user_id"`
		Role   Role   `json:"role"`
	}
	if err := decodeJSON(w, r, &request); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	if err := h.service.AddPropertyMember(
		r.Context(),
		r.PathValue("organizationID"),
		r.PathValue("propertyID"),
		request.UserID,
		request.Role,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	if err := h.recordPropertyRoleChange(r, request.UserID, "", string(request.Role)); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) UpdatePropertyMemberRole(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Role Role `json:"role"`
	}
	if err := decodeJSON(w, r, &request); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	beforeRole := ""
	members, err := h.service.ListPropertyMembers(
		r.Context(),
		r.PathValue("organizationID"),
		r.PathValue("propertyID"),
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	for _, member := range members {
		if member.UserID == r.PathValue("userID") {
			beforeRole = string(member.Role)
			break
		}
	}
	if err := h.service.SetPropertyMemberRole(
		r.Context(),
		r.PathValue("organizationID"),
		r.PathValue("propertyID"),
		r.PathValue("userID"),
		request.Role,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	if err := h.recordPropertyRoleChange(r, r.PathValue("userID"), beforeRole, string(request.Role)); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) RemovePropertyMember(w http.ResponseWriter, r *http.Request) {
	beforeRole := ""
	members, err := h.service.ListPropertyMembers(
		r.Context(),
		r.PathValue("organizationID"),
		r.PathValue("propertyID"),
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	for _, member := range members {
		if member.UserID == r.PathValue("userID") {
			beforeRole = string(member.Role)
			break
		}
	}
	if err := h.service.RemovePropertyMember(
		r.Context(),
		r.PathValue("organizationID"),
		r.PathValue("propertyID"),
		r.PathValue("userID"),
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	if err := h.recordPropertyRoleChange(r, r.PathValue("userID"), beforeRole, ""); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) recordPropertyRoleChange(
	r *http.Request,
	targetUserID string,
	beforeRole string,
	afterRole string,
) error {
	if h.audit == nil {
		return errors.New("audit service is required to record property role changes")
	}
	principal, ok := auth.PrincipalFromRequest(r)
	if !ok {
		return errors.New("authenticated principal is required to audit property role changes")
	}
	propertyID, err := identifiers.Parse(r.PathValue("propertyID"))
	if err != nil {
		return apperrors.InvalidArgument("invalid property identifier")
	}
	actorID := principal.UserID.String()
	source := "api"
	input := audit.RecordInput{
		PropertyID: &propertyID,
		Actor:      audit.Actor{Type: audit.ActorTypeUser, ID: &actorID},
		Action:     "property.member.identity_permissions.change",
		Resource:   audit.Resource{Type: "property_membership", ID: &targetUserID},
		Outcome:    audit.OutcomeSucceeded,
		Source:     &source,
		Metadata:   audit.Data{"organization_id": r.PathValue("organizationID")},
	}
	if beforeRole != "" {
		input.BeforeState = audit.Data{"role": beforeRole}
	}
	if afterRole != "" {
		input.AfterState = audit.Data{"role": afterRole}
	}
	_, err = h.audit.Record(r.Context(), input)
	if err == nil {
		audit.MarkActivityRecorded(r.Context())
	}
	return err
}

func (h *Handler) ListMembers(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ListMembers(
		r.Context(),
		r.PathValue("organizationID"),
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	h.writeJSON(w, r, http.StatusOK, items)
}

func (h *Handler) AddMember(w http.ResponseWriter, r *http.Request) {
	var input MemberInput
	if err := decodeJSON(w, r, &input); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	if err := h.service.AddMember(
		r.Context(),
		r.PathValue("organizationID"),
		input,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) UpdateMember(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Role Role `json:"role"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	if err := h.service.SetMemberRole(
		r.Context(),
		r.PathValue("organizationID"),
		r.PathValue("userID"),
		input.Role,
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	if err := h.service.RemoveMember(
		r.Context(),
		r.PathValue("organizationID"),
		r.PathValue("userID"),
	); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) writeJSON(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	value any,
) {
	if err := httpserver.WriteJSON(w, status, value); err != nil {
		h.writeResponseFailure(r, err)
	}
}

func (h *Handler) writeJSONWithMeta(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	value any,
	meta any,
) {
	if err := httpserver.WriteJSONWithMeta(w, status, value, meta); err != nil {
		h.writeResponseFailure(r, err)
	}
}

func (h *Handler) writeResponseFailure(r *http.Request, err error) {
	h.logger.ErrorContext(
		r.Context(),
		"failed to write organization response",
		logging.Error(err),
		slog.String(logging.FieldRequestID, httpserver.RequestIDFromRequest(r)),
	)
}

func decodeJSON(
	w http.ResponseWriter,
	r *http.Request,
	destination any,
) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		if errors.Is(err, io.EOF) {
			return apperrors.InvalidArgument("request body is required")
		}
		return apperrors.InvalidArgument("request body must be valid JSON")
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return apperrors.InvalidArgument("request body must contain one JSON object")
	}
	return nil
}
