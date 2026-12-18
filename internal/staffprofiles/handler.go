package staffprofiles

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/auth"
	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/httpserver"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/logging"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

const maxProfileRequestBytes int64 = 32 * 1024

type Handler struct {
	service *Service
	logger  *slog.Logger
}

type HandlerConfig struct {
	Service *Service
	Logger  *slog.Logger
}

func NewHandler(cfg HandlerConfig) (*Handler, error) {
	if cfg.Service == nil {
		return nil, errors.New("staff profile service is required")
	}
	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}
	return &Handler{
		service: cfg.Service,
		logger:  logging.Component(logger, "staff_profiles_handler"),
	}, nil
}

func (h *Handler) ListDirectory(w http.ResponseWriter, r *http.Request) {
	organizationID, ok := profilePathID(w, r, "organizationID", "organization")
	if !ok {
		return
	}
	params, err := pagination.ParseQuery(r.URL.Query())
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	entries, meta, err := h.service.List(r.Context(), organizationID, params)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	if err := httpserver.WriteJSONWithMeta(w, http.StatusOK, entries, meta); err != nil {
		h.writeFailure(r, err)
	}
}

func (h *Handler) GetProfile(w http.ResponseWriter, r *http.Request) {
	organizationID, userID, ok := h.profileIDs(w, r)
	if !ok {
		return
	}
	profile, err := h.service.Get(r.Context(), organizationID, userID)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	if err := httpserver.WriteJSON(w, http.StatusOK, profile); err != nil {
		h.writeFailure(r, err)
	}
}

func (h *Handler) ListActivity(w http.ResponseWriter, r *http.Request) {
	organizationID, userID, ok := h.profileIDs(w, r)
	if !ok {
		return
	}
	params, err := pagination.ParseQuery(r.URL.Query())
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	events, meta, err := h.service.ListActivity(r.Context(), organizationID, userID, params)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	if err := httpserver.WriteJSONWithMeta(w, http.StatusOK, events, meta); err != nil {
		h.writeFailure(r, err)
	}
}

func (h *Handler) SaveProfile(w http.ResponseWriter, r *http.Request) {
	organizationID, userID, ok := h.profileIDs(w, r)
	if !ok {
		return
	}
	var input ProfileInput
	if err := decodeProfileJSON(w, r, &input); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	profile, err := h.service.Save(r.Context(), organizationID, userID, input)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	if err := httpserver.WriteJSON(w, http.StatusOK, profile); err != nil {
		h.writeFailure(r, err)
	}
}

func (h *Handler) GetSensitive(w http.ResponseWriter, r *http.Request) {
	organizationID, userID, ok := h.profileIDs(w, r)
	if !ok {
		return
	}
	profile, err := h.service.GetSensitive(r.Context(), organizationID, userID)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	if err := httpserver.WriteJSON(w, http.StatusOK, profile); err != nil {
		h.writeFailure(r, err)
	}
}

func (h *Handler) SaveSensitive(w http.ResponseWriter, r *http.Request) {
	organizationID, userID, ok := h.profileIDs(w, r)
	if !ok {
		return
	}
	var input SensitiveProfile
	if err := decodeProfileJSON(w, r, &input); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	if err := h.service.SaveSensitive(r.Context(), organizationID, userID, input); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) UploadPhoto(w http.ResponseWriter, r *http.Request) {
	organizationID, userID, ok := h.profileIDs(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, MaxPhotoBytes+(64<<10))
	reader, err := r.MultipartReader()
	if err != nil {
		httpserver.WriteError(w, r, apperrors.InvalidArgument("multipart form data is required"))
		return
	}
	content, contentType, found, err := readSingleMultipartFile(reader, "photo", MaxPhotoBytes)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	if !found {
		httpserver.WriteError(w, r, apperrors.InvalidArgument("photo field is required"))
		return
	}
	metadata, err := h.service.UploadPhoto(r.Context(), organizationID, userID, content, contentType)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	if err := httpserver.WriteJSON(w, http.StatusOK, metadata); err != nil {
		h.writeFailure(r, err)
	}
}

func (h *Handler) GetPhoto(w http.ResponseWriter, r *http.Request) {
	organizationID, userID, ok := h.profileIDs(w, r)
	if !ok {
		return
	}
	photo, err := h.service.GetPhoto(r.Context(), organizationID, userID)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", photo.ContentType)
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", `inline; filename="staff-profile-photo"`)
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(photo.Content); err != nil {
		h.writeFailure(r, err)
	}
}

func (h *Handler) DeletePhoto(w http.ResponseWriter, r *http.Request) {
	organizationID, userID, ok := h.profileIDs(w, r)
	if !ok {
		return
	}
	if err := h.service.DeletePhoto(r.Context(), organizationID, userID); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListDocuments(w http.ResponseWriter, r *http.Request) {
	organizationID, userID, ok := h.profileIDs(w, r)
	if !ok {
		return
	}
	documents, err := h.service.ListDocuments(r.Context(), organizationID, userID)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	if err := httpserver.WriteJSON(w, http.StatusOK, documents); err != nil {
		h.writeFailure(r, err)
	}
}

func (h *Handler) UploadDocument(w http.ResponseWriter, r *http.Request) {
	organizationID, userID, ok := h.profileIDs(w, r)
	if !ok {
		return
	}
	principal, ok := auth.PrincipalFromRequest(r)
	if !ok {
		httpserver.WriteError(w, r, apperrors.Unauthenticated("authenticated staff identity is required"))
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, MaxDocumentBytes+(128<<10))
	reader, err := r.MultipartReader()
	if err != nil {
		httpserver.WriteError(w, r, apperrors.InvalidArgument("multipart form data is required"))
		return
	}
	var documentType, expiresText string
	var fileName, contentType string
	var content []byte
	fileFound := false
	for {
		part, nextErr := reader.NextPart()
		if errors.Is(nextErr, io.EOF) {
			break
		}
		if nextErr != nil {
			httpserver.WriteError(w, r, nextErr)
			return
		}
		switch part.FormName() {
		case "document_type":
			value, readErr := io.ReadAll(io.LimitReader(part, 64))
			_ = part.Close()
			if readErr != nil {
				httpserver.WriteError(w, r, readErr)
				return
			}
			documentType = string(value)
		case "expires_on":
			value, readErr := io.ReadAll(io.LimitReader(part, 32))
			_ = part.Close()
			if readErr != nil {
				httpserver.WriteError(w, r, readErr)
				return
			}
			expiresText = strings.TrimSpace(string(value))
		case "document":
			if fileFound {
				_ = part.Close()
				httpserver.WriteError(w, r, apperrors.InvalidArgument("upload exactly one document field"))
				return
			}
			fileFound = true
			fileName = part.FileName()
			contentType, _, _ = mime.ParseMediaType(part.Header.Get("Content-Type"))
			content, err = io.ReadAll(io.LimitReader(part, MaxDocumentBytes+1))
			_ = part.Close()
			if err != nil {
				httpserver.WriteError(w, r, err)
				return
			}
			if len(content) > MaxDocumentBytes {
				httpserver.WriteError(w, r, apperrors.InvalidArgument("staff document exceeds 10 MiB"))
				return
			}
		default:
			_ = part.Close()
			httpserver.WriteError(w, r, apperrors.InvalidArgument("unsupported document upload field"))
			return
		}
	}
	if !fileFound {
		httpserver.WriteError(w, r, apperrors.InvalidArgument("document field is required"))
		return
	}
	var expiresOn *time.Time
	if expiresText != "" {
		parsed, err := time.Parse("2006-01-02", expiresText)
		if err != nil {
			httpserver.WriteError(w, r, apperrors.InvalidArgument("expires_on must use YYYY-MM-DD format"))
			return
		}
		expiresOn = &parsed
	}
	document, err := h.service.UploadDocument(
		r.Context(), organizationID, userID, principal.UserID,
		documentType, fileName, contentType, content, expiresOn,
	)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	if err := httpserver.WriteJSON(w, http.StatusCreated, document); err != nil {
		h.writeFailure(r, err)
	}
}

func (h *Handler) DownloadDocument(w http.ResponseWriter, r *http.Request) {
	organizationID, userID, ok := h.profileIDs(w, r)
	if !ok {
		return
	}
	documentID, ok := profilePathID(w, r, "documentID", "staff document")
	if !ok {
		return
	}
	file, document, err := h.service.GetDocument(r.Context(), organizationID, userID, documentID)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", document.ContentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, safeDownloadName(document.FileName)))
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(file.Content); err != nil {
		h.writeFailure(r, err)
	}
}

func (h *Handler) DeleteDocument(w http.ResponseWriter, r *http.Request) {
	organizationID, userID, ok := h.profileIDs(w, r)
	if !ok {
		return
	}
	documentID, ok := profilePathID(w, r, "documentID", "staff document")
	if !ok {
		return
	}
	if err := h.service.DeleteDocument(r.Context(), organizationID, userID, documentID); err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) profileIDs(w http.ResponseWriter, r *http.Request) (identifiers.ID, identifiers.ID, bool) {
	organizationID, ok := profilePathID(w, r, "organizationID", "organization")
	if !ok {
		return "", "", false
	}
	userID, ok := profilePathID(w, r, "userID", "staff user")
	return organizationID, userID, ok
}

func profilePathID(w http.ResponseWriter, r *http.Request, key, label string) (identifiers.ID, bool) {
	id, err := identifiers.Parse(r.PathValue(key))
	if err != nil {
		httpserver.WriteError(w, r, apperrors.InvalidArgument(fmt.Sprintf("invalid %s identifier", label)))
		return "", false
	}
	return id, true
}

func decodeProfileJSON(w http.ResponseWriter, r *http.Request, destination any) error {
	if r.Body == nil {
		return apperrors.InvalidArgument("request body is required")
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxProfileRequestBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return apperrors.InvalidArgument("invalid staff profile JSON")
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return apperrors.InvalidArgument("request body must contain exactly one JSON value")
	}
	return nil
}

func readSingleMultipartFile(reader *multipart.Reader, field string, maxBytes int) ([]byte, string, bool, error) {
	var content []byte
	var contentType string
	found := false
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, "", false, err
		}
		if part.FormName() != field || found {
			_ = part.Close()
			return nil, "", false, apperrors.InvalidArgument(fmt.Sprintf("upload exactly one %s field", field))
		}
		found = true
		contentType, _, _ = mime.ParseMediaType(part.Header.Get("Content-Type"))
		content, err = io.ReadAll(io.LimitReader(part, int64(maxBytes)+1))
		_ = part.Close()
		if err != nil {
			return nil, "", false, err
		}
		if len(content) > maxBytes {
			return nil, "", false, fmt.Errorf("%s exceeds %d bytes", field, maxBytes)
		}
	}
	return content, contentType, found, nil
}

func safeDownloadName(value string) string {
	value = strings.ReplaceAll(value, `"`, "")
	value = strings.ReplaceAll(value, "\r", "")
	value = strings.ReplaceAll(value, "\n", "")
	if value == "" {
		return "staff-document"
	}
	return value
}

func (h *Handler) writeFailure(r *http.Request, err error) {
	h.logger.ErrorContext(r.Context(), "failed to write staff profile response", logging.Error(err))
}
