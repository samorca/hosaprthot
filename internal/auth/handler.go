package auth

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/httpserver"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/logging"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

const (
	maxAuthRequestBodyBytes int64 = 32 * 1024
)

// Handler exposes authentication and session-management operations.
//
// Authentication middleware should protect every operation except Login and
// Refresh.
//
// Administrative session endpoints require authorization middleware in
// addition to authentication.
type Handler struct {
	service       *Service
	logger        *slog.Logger
	secureCookies bool
}

// HandlerConfig contains dependencies required by Handler.
type HandlerConfig struct {
	Service       *Service
	Logger        *slog.Logger
	SecureCookies bool
}

// NewHandler creates the authentication HTTP handler.
func NewHandler(
	cfg HandlerConfig,
) (*Handler, error) {
	if cfg.Service == nil {
		return nil, errors.New(
			"auth service must not be nil",
		)
	}

	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}

	return &Handler{
		service:       cfg.Service,
		secureCookies: cfg.SecureCookies,
		logger: logging.Component(
			logger,
			"auth_handler",
		),
	}, nil
}

// Login authenticates a user, issues HttpOnly cookies, and returns the user.
//
// Expected route:
//
//	POST /api/v1/auth/login
func (h *Handler) Login(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request loginRequest

	if err := decodeAuthJSON(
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

	result, err := h.service.Login(
		r.Context(),
		LoginInput{
			Email:    request.Email,
			Password: request.Password,
		},
		clientInfoFromRequest(r),
	)
	if err != nil {
		httpserver.WriteError(
			w,
			r,
			err,
		)
		return
	}

	result.User.Properties, err = h.service.ListUserProperties(
		r.Context(),
		result.User.ID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setCredentialResponseHeaders(w)
	setTokenCookies(
		w,
		result.Tokens,
		h.secureCookies,
	)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		authSessionResponse{
			User: result.User,
		},
	); err != nil {
		h.writeResponseFailure(
			r,
			err,
		)
	}
}

// Refresh rotates a refresh credential and sets the replacement cookies.
//
// Expected route:
//
//	POST /api/v1/auth/refresh
func (h *Handler) Refresh(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request refreshRequest

	if err := decodeAuthJSON(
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

	if strings.TrimSpace(request.RefreshToken) == "" {
		if cookie, err := r.Cookie(refreshTokenCookieName); err == nil {
			request.RefreshToken = cookie.Value
		}
	}

	result, err := h.service.Refresh(
		r.Context(),
		RefreshInput{
			RefreshToken: request.RefreshToken,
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

	setCredentialResponseHeaders(w)
	setTokenCookies(
		w,
		result.Tokens,
		h.secureCookies,
	)
	httpserver.WriteNoContent(w)
}

// Logout revokes the current authenticated session.
//
// Expected route:
//
//	POST /api/v1/auth/logout
func (h *Handler) Logout(
	w http.ResponseWriter,
	r *http.Request,
) {
	principal, err := RequirePrincipal(r)
	if err != nil {
		httpserver.WriteError(
			w,
			r,
			err,
		)
		return
	}

	if err := h.service.Logout(
		r.Context(),
		LogoutInput{
			SessionID: principal.SessionID,
		},
	); err != nil {
		httpserver.WriteError(
			w,
			r,
			err,
		)
		return
	}

	setCredentialResponseHeaders(w)
	clearTokenCookies(
		w,
		h.secureCookies,
	)
	httpserver.WriteNoContent(w)
}

// Current returns the current authenticated principal.
//
// Expected route:
//
//	GET /api/v1/auth/me
//
// This endpoint returns the basic user projection required to restore the
// browser's authenticated state. Authorization and property access remain
// owned by their respective domains.
func (h *Handler) Current(
	w http.ResponseWriter,
	r *http.Request,
) {
	principal, err := RequirePrincipal(r)
	if err != nil {
		httpserver.WriteError(
			w,
			r,
			err,
		)
		return
	}

	user, err := h.service.users.GetByID(
		r.Context(),
		principal.UserID,
	)
	if err != nil {
		httpserver.WriteError(
			w,
			r,
			err,
		)
		return
	}

	properties, err := h.service.ListUserProperties(
		r.Context(),
		principal.UserID,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}

	setPrivateResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		authSessionResponse{
			User: AuthenticatedUser{
				ID:         user.ID,
				Email:      user.Email,
				FirstName:  user.FirstName,
				LastName:   user.LastName,
				Status:     string(user.Status),
				Properties: properties,
			},
		},
	); err != nil {
		h.writeResponseFailure(
			r,
			err,
		)
	}
}

// ChangePassword verifies and changes the current user's password.
//
// Expected route:
//
//	POST /api/v1/auth/change-password
//
// The service currently revokes every session after a password change,
// including the current session.
func (h *Handler) ChangePassword(
	w http.ResponseWriter,
	r *http.Request,
) {
	principal, err := RequirePrincipal(r)
	if err != nil {
		httpserver.WriteError(
			w,
			r,
			err,
		)
		return
	}

	var request changePasswordRequest

	if err := decodeAuthJSON(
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

	if err := h.service.ChangePassword(
		r.Context(),
		PasswordChangeInput{
			UserID: principal.UserID,

			CurrentPassword: request.CurrentPassword,
			NewPassword:     request.NewPassword,
		},
	); err != nil {
		httpserver.WriteError(
			w,
			r,
			err,
		)
		return
	}

	setCredentialResponseHeaders(w)
	httpserver.WriteNoContent(w)
}

// ListMySessions returns the current user's sessions.
//
// Expected route:
//
//	GET /api/v1/auth/sessions
func (h *Handler) ListMySessions(
	w http.ResponseWriter,
	r *http.Request,
) {
	principal, err := RequirePrincipal(r)
	if err != nil {
		httpserver.WriteError(
			w,
			r,
			err,
		)
		return
	}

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

	filter, err := parseSessionListFilter(
		r,
	)
	if err != nil {
		httpserver.WriteError(
			w,
			r,
			err,
		)
		return
	}

	filter.UserID = &principal.UserID

	sessions, meta, err := h.service.ListSessions(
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

	response := make(
		[]SessionView,
		0,
		len(sessions),
	)

	for _, session := range sessions {
		response = append(
			response,
			sessionViewFromSession(
				session,
				principal.SessionID,
			),
		)
	}

	setPrivateResponseHeaders(w)

	if err := httpserver.WriteJSONWithMeta(
		w,
		http.StatusOK,
		response,
		meta,
	); err != nil {
		h.writeResponseFailure(
			r,
			err,
		)
	}
}

// RevokeMySession revokes one session belonging to the current user.
//
// Expected route:
//
//	DELETE /api/v1/auth/sessions/{id}
func (h *Handler) RevokeMySession(
	w http.ResponseWriter,
	r *http.Request,
) {
	principal, err := RequirePrincipal(r)
	if err != nil {
		httpserver.WriteError(
			w,
			r,
			err,
		)
		return
	}

	sessionID, ok := sessionIDFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	session, err := h.findOwnedSession(
		r,
		principal.UserID,
		sessionID,
	)
	if err != nil {
		httpserver.WriteError(
			w,
			r,
			err,
		)
		return
	}

	if err := h.service.RevokeSession(
		r.Context(),
		RevokeSessionInput{
			SessionID: session.ID,
			Reason:    "revoked by user",
		},
	); err != nil {
		httpserver.WriteError(
			w,
			r,
			err,
		)
		return
	}

	setPrivateResponseHeaders(w)
	httpserver.WriteNoContent(w)
}

// RevokeOtherSessions signs the current user out of every session except the
// session making the request.
//
// Expected route:
//
//	POST /api/v1/auth/sessions/revoke-others
func (h *Handler) RevokeOtherSessions(
	w http.ResponseWriter,
	r *http.Request,
) {
	principal, err := RequirePrincipal(r)
	if err != nil {
		httpserver.WriteError(
			w,
			r,
			err,
		)
		return
	}

	count, err := h.service.RevokeOtherUserSessions(
		r.Context(),
		principal,
		"revoked by user",
	)
	if err != nil {
		httpserver.WriteError(
			w,
			r,
			err,
		)
		return
	}

	setPrivateResponseHeaders(w)

	if err := httpserver.WriteJSON(
		w,
		http.StatusOK,
		revokeSessionsResponse{
			RevokedSessions: count,
		},
	); err != nil {
		h.writeResponseFailure(
			r,
			err,
		)
	}
}

// AdminListSessions returns sessions using administrative filters.
//
// Expected route:
//
//	GET /api/v1/admin/sessions
//
// This handler must be protected by administrative authorization middleware.
func (h *Handler) AdminListSessions(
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

	filter, err := parseSessionListFilter(r)
	if err != nil {
		httpserver.WriteError(
			w,
			r,
			err,
		)
		return
	}

	rawUserID := strings.TrimSpace(
		r.URL.Query().Get("user_id"),
	)

	if rawUserID != "" {
		userID, parseErr := identifiers.Parse(
			rawUserID,
		)
		if parseErr != nil {
			httpserver.WriteError(
				w,
				r,
				apperrors.InvalidArgument(
					"user_id is invalid",
				).WithDetails(
					map[string]any{
						"user_id": "must be a valid user identifier",
					},
				),
			)
			return
		}

		filter.UserID = &userID
	}

	sessions, meta, err := h.service.ListSessions(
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

	response := make(
		[]SessionView,
		0,
		len(sessions),
	)

	for _, session := range sessions {
		response = append(
			response,
			sessionViewFromSession(
				session,
				"",
			),
		)
	}

	setPrivateResponseHeaders(w)

	if err := httpserver.WriteJSONWithMeta(
		w,
		http.StatusOK,
		response,
		meta,
	); err != nil {
		h.writeResponseFailure(
			r,
			err,
		)
	}
}

// AdminRevokeSession revokes one session administratively.
//
// Expected route:
//
//	POST /api/v1/admin/sessions/{id}/revoke
//
// This handler must be protected by administrative authorization middleware.
func (h *Handler) AdminRevokeSession(
	w http.ResponseWriter,
	r *http.Request,
) {
	sessionID, ok := sessionIDFromRequest(
		w,
		r,
	)
	if !ok {
		return
	}

	var request revokeSessionRequest

	if err := decodeAuthJSON(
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

	if err := h.service.RevokeSession(
		r.Context(),
		RevokeSessionInput{
			SessionID: sessionID,
			Reason:    request.Reason,
		},
	); err != nil {
		httpserver.WriteError(
			w,
			r,
			err,
		)
		return
	}

	setPrivateResponseHeaders(w)
	httpserver.WriteNoContent(w)
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type staffPINLoginRequest struct {
	EmployeeID string `json:"employee_id"`
	PIN        string `json:"pin"`
}

type staffPINSetupRequest struct {
	EmployeeID      string `json:"employee_id"`
	CurrentPassword string `json:"current_password"`
	PIN             string `json:"pin"`
}

func (h *Handler) StaffPINLogin(w http.ResponseWriter, r *http.Request) {
	var request staffPINLoginRequest
	if err := decodeAuthJSON(w, r, &request); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	result, err := h.service.LoginStaffPIN(r.Context(), request.EmployeeID, request.PIN, clientInfoFromRequest(r))
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	result.User.Properties, err = h.service.ListUserProperties(r.Context(), result.User.ID)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	setCredentialResponseHeaders(w)
	setTokenCookies(w, result.Tokens, h.secureCookies)
	if err := httpserver.WriteJSON(w, http.StatusOK, authSessionResponse{User: result.User}); err != nil {
		h.writeResponseFailure(r, err)
	}
}

func (h *Handler) SetStaffPIN(w http.ResponseWriter, r *http.Request) {
	principal, err := RequirePrincipal(r)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	if principal.AuthMethod != "PASSWORD" {
		httpserver.WriteError(w, r, apperrors.InvalidArgument("Sign in with your password to set or change your PIN."))
		return
	}
	var request staffPINSetupRequest
	if err := decodeAuthJSON(w, r, &request); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	if err := h.service.SetStaffPIN(r.Context(), principal.UserID, request.EmployeeID, request.CurrentPassword, request.PIN); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	setPrivateResponseHeaders(w)
	httpserver.WriteNoContent(w)
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

type revokeSessionRequest struct {
	Reason string `json:"reason"`
}

type currentPrincipalResponse struct {
	UserID identifiers.ID `json:"user_id"`

	SessionID identifiers.ID `json:"session_id"`

	AuthenticatedAt time.Time `json:"authenticated_at"`
}

type authSessionResponse struct {
	User AuthenticatedUser `json:"user"`
}

type revokeSessionsResponse struct {
	RevokedSessions int64 `json:"revoked_sessions"`
}

// SessionView is the API-safe session representation.
//
// RefreshTokenHash is intentionally excluded.
type SessionView struct {
	ID identifiers.ID `json:"id"`

	UserID identifiers.ID `json:"user_id"`

	Status     SessionStatus `json:"status"`
	AuthMethod string        `json:"auth_method"`

	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`

	LastUsedAt *time.Time `json:"last_used_at,omitempty"`

	RevokedAt    *time.Time `json:"revoked_at,omitempty"`
	RevokeReason *string    `json:"revoke_reason,omitempty"`

	IPAddress *string `json:"ip_address,omitempty"`
	UserAgent *string `json:"user_agent,omitempty"`

	Current bool `json:"current"`
}

func sessionViewFromSession(
	session Session,
	currentSessionID identifiers.ID,
) SessionView {
	return SessionView{
		ID: session.ID,

		UserID: session.UserID,

		Status:     session.Status,
		AuthMethod: session.AuthMethod,

		CreatedAt: session.CreatedAt,
		ExpiresAt: session.ExpiresAt,

		LastUsedAt: cloneTimePointer(
			session.LastUsedAt,
		),

		RevokedAt: cloneTimePointer(
			session.RevokedAt,
		),

		RevokeReason: cloneOptionalString(
			session.RevokeReason,
		),

		IPAddress: cloneOptionalString(
			session.IPAddress,
		),

		UserAgent: cloneOptionalString(
			session.UserAgent,
		),

		Current: !currentSessionID.IsZero() &&
			session.ID == currentSessionID,
	}
}

func parseSessionListFilter(
	r *http.Request,
) (SessionListFilter, error) {
	query := r.URL.Query()

	filter := SessionListFilter{}

	rawStatus := strings.TrimSpace(
		query.Get("status"),
	)

	if rawStatus != "" {
		status := ParseSessionStatus(
			rawStatus,
		)

		if !status.Valid() {
			return SessionListFilter{},
				apperrors.InvalidArgument(
					"session status is invalid",
				).WithDetails(
					map[string]any{
						"status": "contains an unsupported value",
					},
				)
		}

		filter.Status = &status
	}

	includeExpired, err := parseAuthOptionalBool(
		query.Get("include_expired"),
		"include_expired",
	)
	if err != nil {
		return SessionListFilter{}, err
	}

	includeRevoked, err := parseAuthOptionalBool(
		query.Get("include_revoked"),
		"include_revoked",
	)
	if err != nil {
		return SessionListFilter{}, err
	}

	filter.IncludeExpired = includeExpired
	filter.IncludeRevoked = includeRevoked

	return filter, nil
}

func parseAuthOptionalBool(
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

func sessionIDFromRequest(
	w http.ResponseWriter,
	r *http.Request,
) (identifiers.ID, bool) {
	rawID := strings.TrimSpace(
		r.PathValue("id"),
	)

	sessionID, err := identifiers.Parse(rawID)
	if err != nil {
		httpserver.WriteError(
			w,
			r,
			apperrors.InvalidArgument(
				"session id is invalid",
			).WithDetails(
				map[string]any{
					"id": "must be a valid session identifier",
				},
			).WithOperation(
				"auth.session.parse_id",
			).WithResource(
				resourceSession,
			),
		)

		return "", false
	}

	return sessionID, true
}

func (h *Handler) findOwnedSession(
	r *http.Request,
	userID identifiers.ID,
	sessionID identifiers.ID,
) (*Session, error) {
	page, err := pagination.New(
		1,
		100,
	)
	if err != nil {
		return nil, err
	}

	statuses := []SessionStatus{
		SessionActive,
		SessionRevoked,
		SessionExpired,
	}

	for _, status := range statuses {
		filter := SessionListFilter{
			UserID: &userID,
			Status: &status,

			IncludeExpired: true,
			IncludeRevoked: true,
		}

		sessions, _, listErr := h.service.ListSessions(
			r.Context(),
			filter,
			page,
		)
		if listErr != nil {
			return nil, listErr
		}

		for i := range sessions {
			if sessions[i].ID == sessionID {
				return &sessions[i], nil
			}
		}
	}

	// Do not reveal whether the session exists for another user.
	return nil, ErrSessionNotFound(sessionID)
}

func clientInfoFromRequest(
	r *http.Request,
) ClientInfo {
	if r == nil {
		return ClientInfo{}
	}

	ipAddress := remoteIPAddress(
		r.RemoteAddr,
	)

	userAgent := strings.TrimSpace(
		r.UserAgent(),
	)

	info := ClientInfo{}

	if ipAddress != "" {
		info.IPAddress = &ipAddress
	}

	if userAgent != "" {
		info.UserAgent = &userAgent
	}

	return NormalizeClientInfo(info)
}

func remoteIPAddress(
	remoteAddress string,
) string {
	remoteAddress = strings.TrimSpace(
		remoteAddress,
	)

	if remoteAddress == "" {
		return ""
	}

	host, _, err := net.SplitHostPort(
		remoteAddress,
	)
	if err != nil {
		return remoteAddress
	}

	return host
}

// decodeAuthJSON strictly decodes one bounded JSON object.
func decodeAuthJSON(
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
		maxAuthRequestBodyBytes,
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

func setCredentialResponseHeaders(
	w http.ResponseWriter,
) {
	w.Header().Set(
		"Cache-Control",
		"no-store",
	)

	w.Header().Set(
		"Pragma",
		"no-cache",
	)
}

func setPrivateResponseHeaders(
	w http.ResponseWriter,
) {
	w.Header().Set(
		"Cache-Control",
		"no-store, private",
	)
}

func cloneTimePointer(
	value *time.Time,
) *time.Time {
	if value == nil {
		return nil
	}

	cloned := *value

	return &cloned
}

func (h *Handler) writeResponseFailure(
	r *http.Request,
	err error,
) {
	h.logger.ErrorContext(
		r.Context(),
		"failed to encode authentication response",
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
