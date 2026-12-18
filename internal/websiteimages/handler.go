package websiteimages

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/samorca/gcirh/internal/auth"
	"github.com/samorca/gcirh/internal/platform/database"
	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/httpserver"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/imageupload"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

const maxImageBytes = imageupload.MaxBytes

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

type Handler struct {
	repository *Repository
	logger     *slog.Logger
	public     []httpserver.Middleware
	auth       []httpserver.Middleware
	manage     []httpserver.Middleware
}

func NewHandler(db database.Querier, logger *slog.Logger, public, authenticated, manage []httpserver.Middleware) (*Handler, error) {
	if db == nil || len(authenticated) == 0 || len(manage) == 0 {
		return nil, errors.New("website image database and authorization middleware are required")
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &Handler{NewRepository(db), logger, public, authenticated, manage}, nil
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	publicBase := "/api/v1/public/organizations/{organizationSlug}/website-images"
	manageBase := "/api/v1/organizations/{organizationID}/website-images"
	mux.Handle("GET "+publicBase, httpserver.NewChain(h.public...).ThenFunc(h.publicList))
	mux.Handle("GET "+publicBase+"/{imageID}", httpserver.NewChain(h.public...).ThenFunc(h.content))
	mux.Handle("GET /api/v1/website-images/organizations", httpserver.NewChain(h.auth...).ThenFunc(h.organizations))
	mux.Handle("GET "+manageBase, httpserver.NewChain(h.manage...).ThenFunc(h.manageList))
	mux.Handle("POST "+manageBase, httpserver.NewChain(h.manage...).ThenFunc(h.upload))
	mux.Handle("DELETE "+manageBase+"/{imageID}", httpserver.NewChain(h.manage...).ThenFunc(h.delete))
}

func validSection(section string) bool {
	switch section {
	case "hero", "rooms", "dining", "events", "spa":
		return true
	default:
		return false
	}
}

func validSlug(slug string) bool {
	return len(slug) <= 120 && slugPattern.MatchString(slug)
}

func (h *Handler) organizations(w http.ResponseWriter, r *http.Request) {
	principal, err := auth.RequirePrincipal(r)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	items, err := h.repository.Organizations(r.Context(), principal.UserID.String())
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	h.writeJSON(w, r, http.StatusOK, items)
}

func (h *Handler) publicList(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("organizationSlug")
	if !validSlug(slug) {
		httpserver.WriteError(w, r, apperrors.InvalidArgument("invalid organization slug"))
		return
	}
	h.list(w, r, slug, true)
}

func (h *Handler) manageList(w http.ResponseWriter, r *http.Request) {
	h.list(w, r, r.PathValue("organizationID"), false)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request, organization string, bySlug bool) {
	section := r.URL.Query().Get("section")
	if !validSection(section) {
		httpserver.WriteError(w, r, apperrors.InvalidArgument("invalid website image section"))
		return
	}
	page, err := pagination.ParseQuery(r.URL.Query())
	if err != nil || int64(page.Page-1) > int64(^uint64(0)>>1)/int64(page.Limit()) {
		httpserver.WriteError(w, r, apperrors.InvalidArgument("invalid page or page size"))
		return
	}
	items, hasNext, err := h.repository.List(r.Context(), organization, bySlug, section, page)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	if err := httpserver.WriteJSONWithMeta(w, http.StatusOK, items, map[string]any{
		"page": page.Page, "page_size": page.PageSize, "has_next": hasNext,
	}); err != nil {
		h.logger.ErrorContext(r.Context(), "write website image list", slog.Any("error", err))
	}
}

func (h *Handler) upload(w http.ResponseWriter, r *http.Request) {
	principal, err := auth.RequirePrincipal(r)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxImageBytes+(64<<10))
	if err := r.ParseMultipartForm(maxImageBytes + (64 << 10)); err != nil {
		httpserver.WriteError(w, r, apperrors.InvalidArgument("upload one JPEG or PNG image up to 5 MiB"))
		return
	}
	defer r.MultipartForm.RemoveAll()
	if len(r.MultipartForm.File["image"]) != 1 || len(r.MultipartForm.File) != 1 ||
		len(r.MultipartForm.Value["section"]) != 1 || len(r.MultipartForm.Value["alt_text"]) != 1 ||
		len(r.MultipartForm.Value) != 2 {
		httpserver.WriteError(w, r, apperrors.InvalidArgument("one image, section and description are required"))
		return
	}
	section := r.MultipartForm.Value["section"][0]
	alt := strings.TrimSpace(r.MultipartForm.Value["alt_text"][0])
	if !validSection(section) || !utf8.ValidString(alt) || utf8.RuneCountInString(alt) < 1 || utf8.RuneCountInString(alt) > 250 {
		httpserver.WriteError(w, r, apperrors.InvalidArgument("select a section and enter a description of up to 250 characters"))
		return
	}
	file, err := r.MultipartForm.File["image"][0].Open()
	if err != nil {
		httpserver.WriteError(w, r, fmt.Errorf("open uploaded website image: %w", err))
		return
	}
	defer file.Close()
	content, err := io.ReadAll(io.LimitReader(file, maxImageBytes+1))
	if err != nil {
		httpserver.WriteError(w, r, fmt.Errorf("read uploaded website image: %w", err))
		return
	}
	contentType, err := validateImage(content)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	id, err := identifiers.New()
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	item, err := h.repository.Create(r.Context(), r.PathValue("organizationID"), principal.UserID.String(), id.String(), section, alt, contentType, content)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	h.writeJSON(w, r, http.StatusCreated, item)
}

func validateImage(content []byte) (string, error) {
	return imageupload.Validate(content)
}

func (h *Handler) content(w http.ResponseWriter, r *http.Request) {
	slug, id := r.PathValue("organizationSlug"), r.PathValue("imageID")
	if !validSlug(slug) {
		httpserver.WriteError(w, r, apperrors.InvalidArgument("invalid organization slug"))
		return
	}
	if _, err := identifiers.Parse(id); err != nil {
		httpserver.WriteError(w, r, apperrors.InvalidArgument("invalid image identifier"))
		return
	}
	content, contentType, err := h.repository.Content(r.Context(), slug, id)
	if database.IsNoRows(err) {
		httpserver.WriteError(w, r, apperrors.NotFound("website image", id))
		return
	}
	if err != nil {
		httpserver.WriteError(w, r, fmt.Errorf("load website image: %w", err))
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if _, err := w.Write(content); err != nil {
		h.logger.ErrorContext(r.Context(), "write website image", slog.Any("error", err))
	}
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("imageID")
	if _, err := identifiers.Parse(id); err != nil {
		httpserver.WriteError(w, r, apperrors.InvalidArgument("invalid image identifier"))
		return
	}
	deleted, err := h.repository.Delete(r.Context(), r.PathValue("organizationID"), id)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	if !deleted {
		httpserver.WriteError(w, r, apperrors.NotFound("website image", id))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) writeJSON(w http.ResponseWriter, r *http.Request, status int, data any) {
	if err := httpserver.WriteJSON(w, status, data); err != nil {
		h.logger.ErrorContext(r.Context(), "write website image response", slog.Any("error", err))
	}
}
