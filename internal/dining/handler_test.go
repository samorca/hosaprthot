package dining

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/httpserver"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/properties"
)

func TestMenuInputValidation(t *testing.T) {
	price, available := int64(1200), true
	valid := itemInput{Name: " Breakfast ", Category: " Mains ", Currency: "zar", PriceMinor: &price, Available: &available}
	if err := valid.validate(); err != nil || valid.Name != "Breakfast" || valid.Currency != "ZAR" {
		t.Fatalf("valid menu input rejected: %+v, %v", valid, err)
	}
	for _, invalid := range []itemInput{
		{Name: "", Category: "Mains", Currency: "ZAR", PriceMinor: &price, Available: &available},
		{Name: "Meal", Category: "Mains", Currency: "ZAR", Available: &available},
		{Name: "Meal", Category: "Mains", Currency: "ZAR", PriceMinor: &price},
		{Name: "Meal", Category: "Mains", Currency: "ZAR", PriceMinor: int64Ptr(-1), Available: &available},
		{Name: "Meal", Category: "Mains", Currency: "ZAR", PriceMinor: int64Ptr(9007199254740992), Available: &available},
		{Name: "Meal", Category: "Mains", Currency: "invalid", PriceMinor: &price, Available: &available},
		{Name: "Meal", Category: "Mains", Currency: "ZAR", PriceMinor: &price, Available: &available, Allergens: strings.Repeat("x", 501)},
	} {
		if err := invalid.validate(); err == nil {
			t.Fatalf("invalid menu input accepted: %+v", invalid)
		}
	}
}

func int64Ptr(value int64) *int64 { return &value }

type testProperties struct {
	id        identifiers.ID
	published bool
}

func (p *testProperties) GetPublicBySlug(_ context.Context, slug string) (*properties.PublicProperty, error) {
	if slug != "test-hotel" || !p.published {
		return nil, apperrors.NotFound("property", slug)
	}
	return &properties.PublicProperty{ID: p.id}, nil
}

func TestMenuRoutesPostgres(t *testing.T) {
	dsn := os.Getenv("GCIRH_DINING_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set GCIRH_DINING_TEST_DATABASE_URL to run isolated temporary-table integration tests")
	}
	ctx := context.Background()
	db, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close(ctx)
	_, err = db.Exec(ctx, `
		CREATE TEMP TABLE properties (
			id varchar(32) PRIMARY KEY, currency varchar(3), status text,
			public_visible boolean, deactivated_at timestamptz, deleted_at timestamptz
		);
		CREATE TEMP TABLE dining_menu_items (
			id varchar(32) PRIMARY KEY, property_id varchar(32), name text, category text,
			description text, allergens text, currency text, price_minor bigint, available boolean,
			image_content bytea, image_content_type text, archived_at timestamptz,
			updated_at timestamptz NOT NULL DEFAULT now()
		);
		INSERT INTO properties (id, currency, status, public_visible)
		VALUES ('aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', 'ZAR', 'ACTIVE', true),
		       ('bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb', 'ZAR', 'ACTIVE', true);
	`)
	if err != nil {
		t.Fatal(err)
	}
	id, err := identifiers.Parse("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	if err != nil {
		t.Fatal(err)
	}
	publicProperty := &testProperties{id: id, published: true}
	authorize := httpserver.Middleware(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Test-Access") != r.PathValue("propertyID") {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	})
	handler, err := NewHandler(db, publicProperty, nil, nil, []httpserver.Middleware{authorize})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	const propertyID = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	const otherID = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	const staff = "/api/v1/properties/" + propertyID + "/menu"
	const public = "/api/v1/public/properties/test-hotel/menu"
	call := func(method, path, body, access string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("X-Test-Access", access)
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, req)
		return response
	}
	payload := `{"name":"Sample dish","category":"Mains","description":"Example","allergens":"","currency":"ZAR","price_minor":12500,"available":true}`
	if got := call("POST", staff, payload, "").Code; got != http.StatusForbidden {
		t.Fatalf("unauthorized mutation returned %d", got)
	}
	if got := call("POST", staff, strings.Replace(payload, `"ZAR"`, `"USD"`, 1), propertyID).Code; got != http.StatusBadRequest {
		t.Fatalf("mismatched currency returned %d", got)
	}
	created := call("POST", staff, payload, propertyID)
	if created.Code != http.StatusCreated {
		t.Fatalf("create returned %d: %s", created.Code, created.Body.String())
	}
	var envelope struct {
		Data Item `json:"data"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	itemID := envelope.Data.ID
	if itemID == "" || envelope.Data.PriceMinor != 12500 || envelope.Data.Currency != "ZAR" {
		t.Fatalf("unexpected created item: %+v", envelope.Data)
	}
	if got := call("PUT", "/api/v1/properties/"+otherID+"/menu/"+itemID, payload, otherID).Code; got != http.StatusNotFound {
		t.Fatalf("cross-property update returned %d", got)
	}
	update := strings.Replace(payload, `"available":true`, `"available":false`, 1)
	if got := call("PUT", staff+"/"+itemID, update, propertyID).Code; got != http.StatusOK {
		t.Fatalf("update returned %d", got)
	}
	if got := call("GET", public, "", "").Body.String(); !strings.Contains(got, `"available":false`) {
		t.Fatalf("public menu did not reflect availability: %s", got)
	}
	var imageBytes bytes.Buffer
	if err := png.Encode(&imageBytes, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	var multipartBody bytes.Buffer
	writer := multipart.NewWriter(&multipartBody)
	file, err := writer.CreateFormFile("image", "dish.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write(imageBytes.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", staff+"/"+itemID+"/photo", &multipartBody)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("X-Test-Access", propertyID)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, req)
	if response.Code != http.StatusOK {
		t.Fatalf("photo upload returned %d: %s", response.Code, response.Body.String())
	}
	photo := call("GET", public+"/"+itemID+"/photo", "", "")
	if photo.Code != http.StatusOK || photo.Header().Get("Content-Type") != "image/png" || !bytes.Equal(photo.Body.Bytes(), imageBytes.Bytes()) {
		t.Fatalf("public photo response invalid: status %d", photo.Code)
	}
	if _, err := db.Exec(ctx, `UPDATE properties SET public_visible=false WHERE id=$1`, propertyID); err != nil {
		t.Fatal(err)
	}
	if got := call("GET", public+"/"+itemID+"/photo", "", "").Code; got != http.StatusNotFound {
		t.Fatalf("photo exposed after unpublishing: %d", got)
	}
	if _, err := db.Exec(ctx, `UPDATE properties SET public_visible=true WHERE id=$1`, propertyID); err != nil {
		t.Fatal(err)
	}
	if got := call("POST", staff+"/"+itemID+"/archive", "{}", propertyID).Code; got != http.StatusNoContent {
		t.Fatalf("archive returned %d", got)
	}
	if got := call("GET", public, "", "").Body.String(); strings.Contains(got, "Sample dish") {
		t.Fatalf("archived item remained public: %s", got)
	}
	if got := call("GET", public+"/"+itemID+"/photo", "", "").Code; got != http.StatusNotFound {
		t.Fatalf("archived photo remained public: %d", got)
	}
	publicProperty.published = false
	if got := call("GET", public, "", "").Code; got != http.StatusNotFound {
		t.Fatalf("unpublished property returned %d", got)
	}
}
