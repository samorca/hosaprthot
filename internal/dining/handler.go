package dining

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/samorca/gcirh/internal/platform/database"
	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/httpserver"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/imageupload"
	"github.com/samorca/gcirh/internal/platform/pagination"
	"github.com/samorca/gcirh/internal/properties"
)

type Handler struct {
	db         database.Querier
	properties publicPropertyLookup
	logger     *slog.Logger
	public     []httpserver.Middleware
	manage     []httpserver.Middleware
}

type publicPropertyLookup interface {
	GetPublicBySlug(context.Context, string) (*properties.PublicProperty, error)
}

func NewHandler(db database.Querier, propertyService publicPropertyLookup, logger *slog.Logger, public, manage []httpserver.Middleware) (*Handler, error) {
	if db == nil || propertyService == nil || len(manage) == 0 {
		return nil, errors.New("dining database, property service and authorization are required")
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &Handler{db: db, properties: propertyService, logger: logger, public: public, manage: manage}, nil
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	public := "/api/v1/public/properties/{slug}/menu"
	staff := "/api/v1/properties/{propertyID}/menu"
	mux.Handle("GET "+public, httpserver.NewChain(h.public...).ThenFunc(h.publicList))
	mux.Handle("GET "+public+"/{itemID}/photo", httpserver.NewChain(h.public...).ThenFunc(h.publicPhoto))
	mux.Handle("GET "+staff, httpserver.NewChain(h.manage...).ThenFunc(h.manageList))
	mux.Handle("POST "+staff, httpserver.NewChain(h.manage...).ThenFunc(h.create))
	mux.Handle("PUT "+staff+"/{itemID}", httpserver.NewChain(h.manage...).ThenFunc(h.update))
	mux.Handle("POST "+staff+"/{itemID}/archive", httpserver.NewChain(h.manage...).ThenFunc(h.archive))
	mux.Handle("GET "+staff+"/{itemID}/photo", httpserver.NewChain(h.manage...).ThenFunc(h.managePhoto))
	mux.Handle("POST "+staff+"/{itemID}/photo", httpserver.NewChain(h.manage...).ThenFunc(h.uploadPhoto))
}

type Item struct {
	ID          string    `json:"id"`
	PropertyID  string    `json:"property_id"`
	Name        string    `json:"name"`
	Category    string    `json:"category"`
	Description string    `json:"description"`
	Allergens   string    `json:"allergens"`
	Currency    string    `json:"currency"`
	PriceMinor  int64     `json:"price_minor"`
	Available   bool      `json:"available"`
	HasPhoto    bool      `json:"has_photo"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type itemInput struct {
	Name        string `json:"name"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Allergens   string `json:"allergens"`
	Currency    string `json:"currency"`
	PriceMinor  *int64 `json:"price_minor"`
	Available   *bool  `json:"available"`
}

func (input *itemInput) validate() error {
	input.Name = strings.TrimSpace(input.Name)
	input.Category = strings.TrimSpace(input.Category)
	input.Description = strings.TrimSpace(input.Description)
	input.Allergens = strings.TrimSpace(input.Allergens)
	input.Currency = strings.ToUpper(strings.TrimSpace(input.Currency))
	for _, field := range []struct {
		value string
		max   int
		name  string
	}{
		{input.Name, 120, "name"}, {input.Category, 80, "category"},
		{input.Description, 1000, "description"}, {input.Allergens, 500, "allergens"},
	} {
		if !utf8.ValidString(field.value) || utf8.RuneCountInString(field.value) > field.max {
			return apperrors.InvalidArgument("invalid menu item " + field.name)
		}
	}
	if input.Name == "" || input.Category == "" || !currencyPattern.MatchString(input.Currency) || input.PriceMinor == nil ||
		*input.PriceMinor < 0 || *input.PriceMinor > 9007199254740991 || input.Available == nil {
		return apperrors.InvalidArgument("name, category, price and availability are required")
	}
	return nil
}

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
var currencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)

func (h *Handler) publicPropertyID(w http.ResponseWriter, r *http.Request) (string, bool) {
	slug := r.PathValue("slug")
	if len(slug) > 120 || !slugPattern.MatchString(slug) {
		httpserver.WriteError(w, r, apperrors.InvalidArgument("invalid property slug"))
		return "", false
	}
	property, err := h.properties.GetPublicBySlug(r.Context(), slug)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return "", false
	}
	return property.ID.String(), true
}

func validItemID(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := r.PathValue("itemID")
	if _, err := identifiers.Parse(id); err != nil {
		httpserver.WriteError(w, r, apperrors.InvalidArgument("invalid menu item identifier"))
		return "", false
	}
	return id, true
}

func (h *Handler) publicList(w http.ResponseWriter, r *http.Request) {
	propertyID, ok := h.publicPropertyID(w, r)
	if ok {
		h.list(w, r, propertyID, true)
	}
}

func (h *Handler) manageList(w http.ResponseWriter, r *http.Request) {
	h.list(w, r, r.PathValue("propertyID"), false)
}

const itemColumns = `id, property_id, name, category, description, allergens, currency, price_minor, available, image_content IS NOT NULL, updated_at`

func (h *Handler) list(w http.ResponseWriter, r *http.Request, propertyID string, public bool) {
	page, err := pagination.ParseQuery(r.URL.Query())
	if err != nil || int64(page.Page-1) > int64(^uint64(0)>>1)/int64(page.Limit()) {
		httpserver.WriteError(w, r, apperrors.InvalidArgument("invalid page or page size"))
		return
	}
	rows, err := h.db.Query(r.Context(), `SELECT `+itemColumns+`
		FROM dining_menu_items WHERE property_id = $1 AND archived_at IS NULL
		AND (NOT $4 OR EXISTS (SELECT 1 FROM properties p WHERE p.id = $1 AND p.status = 'ACTIVE'
			AND p.public_visible AND p.deactivated_at IS NULL AND p.deleted_at IS NULL))
		ORDER BY lower(category), lower(name), id LIMIT $2 OFFSET $3`, propertyID, page.Limit()+1, page.Offset(), public)
	if err != nil {
		httpserver.WriteError(w, r, fmt.Errorf("list dining menu: %w", err))
		return
	}
	defer rows.Close()
	items := make([]Item, 0, page.Limit())
	for rows.Next() {
		item, err := scanItem(rows)
		if err != nil {
			httpserver.WriteError(w, r, fmt.Errorf("read dining menu item: %w", err))
			return
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		httpserver.WriteError(w, r, fmt.Errorf("read dining menu: %w", err))
		return
	}
	hasNext := len(items) > page.Limit()
	if hasNext {
		items = items[:page.Limit()]
	}
	w.Header().Set("Cache-Control", "no-store")
	if err := httpserver.WriteJSONWithMeta(w, http.StatusOK, items, map[string]any{
		"page": page.Page, "page_size": page.PageSize, "has_next": hasNext,
	}); err != nil {
		h.logger.ErrorContext(r.Context(), "write dining menu", slog.Any("error", err))
	}
}

type scanner interface{ Scan(...any) error }

func scanItem(row scanner) (Item, error) {
	var item Item
	err := row.Scan(&item.ID, &item.PropertyID, &item.Name, &item.Category, &item.Description,
		&item.Allergens, &item.Currency, &item.PriceMinor, &item.Available, &item.HasPhoto, &item.UpdatedAt)
	return item, err
}

func readInput(w http.ResponseWriter, r *http.Request) (itemInput, error) {
	var input itemInput
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		return input, apperrors.InvalidArgument("invalid menu item")
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return input, apperrors.InvalidArgument("invalid menu item")
	}
	return input, input.validate()
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	input, err := readInput(w, r)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	id, err := identifiers.New()
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	item, err := scanItem(h.db.QueryRow(r.Context(), `
		INSERT INTO dining_menu_items (id, property_id, name, category, description, allergens, currency, price_minor, available)
		SELECT $1, p.id, $3, $4, $5, $6, p.currency, $7, $8 FROM properties p
		WHERE p.id = $2 AND p.status = 'ACTIVE' AND p.deactivated_at IS NULL AND p.deleted_at IS NULL AND p.currency = $9
		RETURNING `+itemColumns, id.String(), r.PathValue("propertyID"), input.Name, input.Category,
		input.Description, input.Allergens, *input.PriceMinor, *input.Available, input.Currency))
	if database.IsNoRows(err) {
		httpserver.WriteError(w, r, apperrors.InvalidArgument("property is unavailable or its currency changed; reload and try again"))
		return
	}
	h.writeItem(w, r, item, err, http.StatusCreated)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, ok := validItemID(w, r)
	if !ok {
		return
	}
	input, err := readInput(w, r)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	item, err := scanItem(h.db.QueryRow(r.Context(), `
		UPDATE dining_menu_items SET name=$3, category=$4, description=$5, allergens=$6,
			price_minor=$7, available=$8, updated_at=now()
		WHERE property_id=$1 AND id=$2 AND archived_at IS NULL AND currency=$9
		RETURNING `+itemColumns, r.PathValue("propertyID"), id, input.Name, input.Category,
		input.Description, input.Allergens, *input.PriceMinor, *input.Available, input.Currency))
	h.writeItem(w, r, item, err, http.StatusOK)
}

func (h *Handler) writeItem(w http.ResponseWriter, r *http.Request, item Item, err error, status int) {
	if database.IsNoRows(err) {
		httpserver.WriteError(w, r, apperrors.NotFound("menu item or property", ""))
		return
	}
	if err != nil {
		httpserver.WriteError(w, r, fmt.Errorf("save menu item: %w", err))
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	if err := httpserver.WriteJSON(w, status, item); err != nil {
		h.logger.ErrorContext(r.Context(), "write menu item", slog.Any("error", err))
	}
}

func (h *Handler) archive(w http.ResponseWriter, r *http.Request) {
	id, ok := validItemID(w, r)
	if !ok {
		return
	}
	tag, err := h.db.Exec(r.Context(), `UPDATE dining_menu_items SET archived_at=now(), updated_at=now()
		WHERE property_id=$1 AND id=$2 AND archived_at IS NULL`, r.PathValue("propertyID"), id)
	if err != nil {
		httpserver.WriteError(w, r, fmt.Errorf("archive menu item: %w", err))
		return
	}
	if tag.RowsAffected() == 0 {
		httpserver.WriteError(w, r, apperrors.NotFound("menu item", id))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) uploadPhoto(w http.ResponseWriter, r *http.Request) {
	id, ok := validItemID(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, imageupload.MaxBytes+(64<<10))
	if err := r.ParseMultipartForm(imageupload.MaxBytes + (64 << 10)); err != nil {
		httpserver.WriteError(w, r, apperrors.InvalidArgument("upload one JPEG or PNG image up to 5 MiB"))
		return
	}
	defer r.MultipartForm.RemoveAll()
	if len(r.MultipartForm.File) != 1 || len(r.MultipartForm.File["image"]) != 1 || len(r.MultipartForm.Value) != 0 {
		httpserver.WriteError(w, r, apperrors.InvalidArgument("upload exactly one image"))
		return
	}
	file, err := r.MultipartForm.File["image"][0].Open()
	if err != nil {
		httpserver.WriteError(w, r, fmt.Errorf("open menu photo: %w", err))
		return
	}
	defer file.Close()
	content, err := io.ReadAll(io.LimitReader(file, imageupload.MaxBytes+1))
	if err != nil {
		httpserver.WriteError(w, r, fmt.Errorf("read menu photo: %w", err))
		return
	}
	contentType, err := imageupload.Validate(content)
	if err != nil {
		httpserver.WriteError(w, r, err)
		return
	}
	item, err := scanItem(h.db.QueryRow(r.Context(), `UPDATE dining_menu_items SET
		image_content=$3, image_content_type=$4, updated_at=now()
		WHERE property_id=$1 AND id=$2 AND archived_at IS NULL RETURNING `+itemColumns,
		r.PathValue("propertyID"), id, content, contentType))
	h.writeItem(w, r, item, err, http.StatusOK)
}

func (h *Handler) publicPhoto(w http.ResponseWriter, r *http.Request) {
	propertyID, ok := h.publicPropertyID(w, r)
	if ok {
		h.photo(w, r, propertyID, true)
	}
}

func (h *Handler) managePhoto(w http.ResponseWriter, r *http.Request) {
	h.photo(w, r, r.PathValue("propertyID"), false)
}

func (h *Handler) photo(w http.ResponseWriter, r *http.Request, propertyID string, public bool) {
	id, ok := validItemID(w, r)
	if !ok {
		return
	}
	var content []byte
	var contentType string
	err := h.db.QueryRow(r.Context(), `SELECT image_content, image_content_type FROM dining_menu_items
		WHERE property_id=$1 AND id=$2 AND archived_at IS NULL AND image_content IS NOT NULL
		AND (NOT $3 OR EXISTS (SELECT 1 FROM properties p WHERE p.id=$1 AND p.status='ACTIVE'
			AND p.public_visible AND p.deactivated_at IS NULL AND p.deleted_at IS NULL))`, propertyID, id, public).Scan(&content, &contentType)
	if database.IsNoRows(err) {
		httpserver.WriteError(w, r, apperrors.NotFound("menu photo", id))
		return
	}
	if err != nil {
		httpserver.WriteError(w, r, fmt.Errorf("load menu photo: %w", err))
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if _, err := w.Write(content); err != nil {
		h.logger.ErrorContext(r.Context(), "write menu photo", slog.Any("error", err))
	}
}
