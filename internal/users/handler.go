package users

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/httpserver"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/logging"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

const (
	maxUserRequestBodyBytes int64 = 32 * 1024
)

// Handler exposes users-domain HTTP operations.
//
// Authentication and authorization middleware must protect these endpoints
// when routes are registered. The handler itself does not decide whether the
// caller has staff-management permission.
type Handler struct {
	service *Service
	logger  *slog.Logger
}

// HandlerConfig contains dependencies required by Handler.
type HandlerConfig struct {
	Service *Service
	Logger  *slog.Logger
}

// NewHandler creates the users HTTP handler.
func NewHandler(
	cfg HandlerConfig,
) (*Handler, error) {
	if cfg.Service == nil {
		return nil, errors.New(
			"users service must not be nil",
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
			"users_handler",
		),
	}, nil
}

// Get handles retrieval of one user.
//
// Expected route:
//
//	GET /api/v1/users/{id}
func (h *Handler) Get(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, ok := h.userIDFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	user, err := h.service.GetByID(
		r.Context(),
		id,
	)
	if err != nil {
		httpserver.WriteError(
			w,
			r,
			err,
		)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		user.Public(),
	); err != nil {
		h.writeResponseFailure(
			r,
			err,
		)
	}
}

// List handles paginated user-directory retrieval.
//
// Expected route:
//
//	GET /api/v1/users
//
// Supported query parameters:
//
//	page
//	page_size
//	status
//	search
//	include_deactivated
//	include_deleted
func (h *Handler) List(
	w http.ResponseWriter,
	r *http.Request,
) {
	page, err := pagination.ParseQuery(
		r.URL.Query(),
	)
	if err != nil {
		httpserver.WriteError(
			w,
			r,
			err,
		)
		return
	}

	filter, err := parseListFilter(r)
	if err != nil {
		httpserver.WriteError(
			w,
			r,
			err,
		)
		return
	}

	foundUsers, meta, err := h.service.List(
		r.Context(),
		filter,
		page,
	)
	if err != nil {
		httpserver.WriteError(
			w,
			r,
			err,
		)
		return
	}

	publicUsers := make(
		[]PublicUser,
		0,
		len(foundUsers),
	)

	for _, user := range foundUsers {
		publicUsers = append(
			publicUsers,
			user.Public(),
		)
	}

	if err := httpserver.WriteJSONWithMeta(
		w,
		http.StatusOK,
		publicUsers,
		meta,
	); err != nil {
		h.writeResponseFailure(
			r,
			err,
		)
	}
}

// UpdateProfile handles profile updates.
//
// Expected route:
//
//	PATCH /api/v1/users/{id}/profile
func (h *Handler) UpdateProfile(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, ok := h.userIDFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	var request updateProfileRequest

	if err := decodeJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(
			w,
			r,
			err,
		)
		return
	}

	user, err := h.service.UpdateProfile(
		r.Context(),
		id,
		UpdateProfile{
			FirstName: request.FirstName,
			LastName:  request.LastName,
			Phone:     request.Phone,
		},
	)
	if err != nil {
		httpserver.WriteError(
			w,
			r,
			err,
		)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		user.Public(),
	); err != nil {
		h.writeResponseFailure(
			r,
			err,
		)
	}
}

// ChangeStatus handles explicit user-status changes.
//
// Expected route:
//
//	PATCH /api/v1/users/{id}/status
func (h *Handler) ChangeStatus(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, ok := h.userIDFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	var request changeStatusRequest

	if err := decodeJSON(
		w,
		r,
		&request,
	); err != nil {
		httpserver.WriteError(
			w,
			r,
			err,
		)
		return
	}

	status := ParseStatus(
		request.Status,
	)

	user, err := h.service.ChangeStatus(
		r.Context(),
		id,
		status,
	)
	if err != nil {
		httpserver.WriteError(
			w,
			r,
			err,
		)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		user.Public(),
	); err != nil {
		h.writeResponseFailure(
			r,
			err,
		)
	}
}

// Enable changes an eligible account to ACTIVE.
//
// Expected route:
//
//	POST /api/v1/users/{id}/enable
func (h *Handler) Enable(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleUserMutation(
		w,
		r,
		h.service.Enable,
	)
}

// Disable changes an eligible account to DISABLED.
//
// Expected route:
//
//	POST /api/v1/users/{id}/disable
func (h *Handler) Disable(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleUserMutation(
		w,
		r,
		h.service.Disable,
	)
}

// Suspend changes an eligible account to SUSPENDED.
//
// Expected route:
//
//	POST /api/v1/users/{id}/suspend
func (h *Handler) Suspend(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleUserMutation(
		w,
		r,
		h.service.Suspend,
	)
}

// Deactivate administratively deactivates an account.
//
// Expected route:
//
//	POST /api/v1/users/{id}/deactivate
func (h *Handler) Deactivate(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleUserMutation(
		w,
		r,
		h.service.Deactivate,
	)
}

// Reactivate clears administrative deactivation and activates the account.
//
// Expected route:
//
//	POST /api/v1/users/{id}/reactivate
func (h *Handler) Reactivate(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handleUserMutation(
		w,
		r,
		h.service.Reactivate,
	)
}

// Delete soft-deletes a user account.
//
// Expected route:
//
//	DELETE /api/v1/users/{id}
func (h *Handler) Delete(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, ok := h.userIDFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	if err := h.service.SoftDelete(
		r.Context(),
		id,
	); err != nil {
		httpserver.WriteError(
			w,
			r,
			err,
		)
		return
	}

	httpserver.WriteNoContent(w)
}

type updateProfileRequest struct {
	FirstName string  `json:"first_name"`
	LastName  string  `json:"last_name"`
	Phone     *string `json:"phone"`
}

type changeStatusRequest struct {
	Status string `json:"status"`
}

type userMutation func(
	context.Context,
	identifiers.ID,
) (*User, error)

func (h *Handler) handleUserMutation(
	w http.ResponseWriter,
	r *http.Request,
	mutation userMutation,
) {
	id, ok := h.userIDFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	user, err := mutation(
		r.Context(),
		id,
	)
	if err != nil {
		httpserver.WriteError(
			w,
			r,
			err,
		)
		return
	}

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		user.Public(),
	); err != nil {
		h.writeResponseFailure(
			r,
			err,
		)
	}
}

func (h *Handler) userIDFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (identifiers.ID, bool) {
	rawID := strings.TrimSpace(
		r.PathValue("id"),
	)

	id, err := identifiers.Parse(rawID)
	if err != nil {
		httpserver.WriteError(
			w,
			r,
			apperrors.InvalidArgument(
				"user id is invalid",
			).WithDetails(
				map[string]any{
					"id": "must be a valid user identifier",
				},
			).WithOperation(
				"users.parse_id",
			).WithResource(
				resourceUser,
			),
		)

		return "", false
	}

	return id, true
}

func parseListFilter(
	r *http.Request,
) (ListFilter, error) {
	query := r.URL.Query()

	filter := ListFilter{
		Search: strings.TrimSpace(
			query.Get("search"),
		),
	}

	rawStatus := strings.TrimSpace(
		query.Get("status"),
	)

	if rawStatus != "" {
		status := ParseStatus(rawStatus)

		if err := ValidateStatus(status); err != nil {
			return ListFilter{}, err
		}

		filter.Status = &status
	}

	includeDeactivated, err := parseOptionalBool(
		query.Get("include_deactivated"),
		"include_deactivated",
	)
	if err != nil {
		return ListFilter{}, err
	}

	includeDeleted, err := parseOptionalBool(
		query.Get("include_deleted"),
		"include_deleted",
	)
	if err != nil {
		return ListFilter{}, err
	}

	filter.IncludeDeactivated = includeDeactivated
	filter.IncludeDeleted = includeDeleted

	return filter, nil
}

func parseOptionalBool(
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
		return false, apperrors.InvalidArgument(
			field + " must be a boolean",
		).WithDetails(
			map[string]any{
				field: "must be true or false",
			},
		)
	}
}

// decodeJSON strictly decodes one JSON object.
//
// It enforces:
//
//   - a bounded request body
//   - no unknown object fields
//   - exactly one JSON value
//   - a non-empty body
func decodeJSON(
	w http.ResponseWriter,
	r *http.Request,
	destination any,
) error {
	if r.Body == nil {
		return apperrors.InvalidArgument(
			"request body is required",
		)
	}

	r.Body = http.MaxBytesReader(
		w,
		r.Body,
		maxUserRequestBodyBytes,
	)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(destination); err != nil {
		var maxBytesErr *http.MaxBytesError

		switch {
		case errors.As(err, &maxBytesErr):
			return apperrors.InvalidArgument(
				"request body is too large",
			).WithDetails(
				map[string]any{
					"body": "must not exceed 32 KiB",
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

	// Decode again and require EOF. This prevents a second JSON object or
	// other trailing JSON payload from being silently ignored.
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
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

func (h *Handler) writeResponseFailure(
	r *http.Request,
	err error,
) {
	h.logger.ErrorContext(
		r.Context(),
		"failed to encode users response",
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
