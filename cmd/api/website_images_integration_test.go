package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/samorca/gcirh/internal/auth"
	"github.com/samorca/gcirh/internal/platform/httpserver"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/websiteimages"
)

// Run against an isolated, fully migrated test database; all fixtures are rolled back.
func TestWebsiteImagesIntegration(t *testing.T) {
	url := os.Getenv("TEST_WEBSITE_IMAGES_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_WEBSITE_IMAGES_DATABASE_URL to an isolated migrated test database")
	}
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	newID := func() string {
		id, err := identifiers.New()
		if err != nil {
			t.Fatal(err)
		}
		return id.String()
	}
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := tx.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	org, otherOrg, property := newID(), newID(), newID()
	slug, otherSlug := "test-"+org, "test-"+otherOrg
	exec("INSERT INTO organizations (id, name, slug) VALUES ($1, $2, $3), ($4, $5, $6)",
		org, slug, slug, otherOrg, otherSlug, otherSlug)
	exec("INSERT INTO properties (id, name, slug, timezone, currency) VALUES ($1, $2, $2, 'UTC', 'USD')", property, "test-"+property)
	exec("INSERT INTO organization_properties (organization_id, property_id) VALUES ($1, $2)", org, property)
	users := make(map[string]string)
	for _, role := range []string{"owner", "admin", "manager", "receptionist", "other"} {
		id := newID()
		users[role] = id
		exec("INSERT INTO users (id, email, password_hash, first_name, last_name) VALUES ($1, $2, 'test', 'Test', 'User')", id, id+"@example.test")
	}
	exec("INSERT INTO organization_memberships (organization_id, user_id, role) VALUES ($1, $2, 'ORGANIZATION_OWNER'), ($1, $3, 'GROUP_ADMIN'), ($4, $5, 'ORGANIZATION_OWNER')", org, users["owner"], users["admin"], otherOrg, users["other"])
	exec("INSERT INTO property_memberships (property_id, user_id, role) VALUES ($1, $2, 'BRANCH_MANAGER'), ($1, $3, 'RECEPTIONIST')", property, users["manager"], users["receptionist"])

	checker := postgresPermissionChecker{db: tx}
	authenticate := httpserver.Middleware(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := r.Header.Get("X-Test-User")
			if id == "" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r.WithContext(auth.WithPrincipal(r.Context(), auth.Principal{
				UserID: identifiers.ID(id), SessionID: identifiers.ID("1234567890abcdef1234567890abcdef"),
			})))
		})
	})
	manage := []httpserver.Middleware{authenticate, auth.RequireOrganizationPermission(checker, "organizationID", "website.images.manage", nil)}
	handler, err := websiteimages.NewHandler(tx, nil, nil, []httpserver.Middleware{authenticate}, manage)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	request := func(method, path, user string, body *bytes.Buffer, contentType string) *httptest.ResponseRecorder {
		t.Helper()
		if body == nil {
			body = new(bytes.Buffer)
		}
		r := httptest.NewRequest(method, path, body)
		r.Header.Set("X-Test-User", user)
		if contentType != "" {
			r.Header.Set("Content-Type", contentType)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	base := "/api/v1/organizations/" + org + "/website-images"
	for _, tc := range []struct {
		user string
		want int
	}{{"owner", 200}, {"admin", 200}, {"manager", 200}, {"receptionist", 403}, {"other", 403}, {"", 401}} {
		w := request("GET", base+"?section=hero", users[tc.user], nil, "")
		if w.Code != tc.want {
			t.Fatalf("%s access = %d, want %d: %s", tc.user, w.Code, tc.want, w.Body)
		}
	}
	for _, tc := range []struct {
		user string
		want int
	}{{"receptionist", 403}, {"other", 403}, {"", 401}} {
		if w := request("POST", base, users[tc.user], nil, ""); w.Code != tc.want {
			t.Fatalf("%s upload access = %d, want %d", tc.user, w.Code, tc.want)
		}
	}
	for _, role := range []string{"owner", "admin", "manager", "receptionist", "other"} {
		w := request("GET", "/api/v1/website-images/organizations", users[role], nil, "")
		var result struct {
			Data []websiteimages.Organization `json:"data"`
		}
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &result) != nil {
			t.Fatalf("%s organizations: %d %s", role, w.Code, w.Body)
		}
		found := false
		for _, item := range result.Data {
			found = found || item.ID == org
		}
		if found != (role == "owner" || role == "admin" || role == "manager") {
			t.Fatalf("%s organization discovery = %t", role, found)
		}
	}
	exec("UPDATE properties SET status = 'INACTIVE' WHERE id = $1", property)
	if w := request("GET", base+"?section=hero", users["manager"], nil, ""); w.Code != 403 {
		t.Fatalf("inactive branch manager access = %d", w.Code)
	}
	exec("UPDATE properties SET status = 'ACTIVE' WHERE id = $1", property)

	var img bytes.Buffer
	if err := png.Encode(&img, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	var firstID string
	for i := 0; i < 13; i++ {
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		if err := form.WriteField("section", "hero"); err != nil {
			t.Fatal(err)
		}
		if err := form.WriteField("alt_text", fmt.Sprintf("Photo %d", i)); err != nil {
			t.Fatal(err)
		}
		part, err := form.CreateFormFile("image", "photo.png")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(img.Bytes()); err != nil {
			t.Fatal(err)
		}
		if err := form.Close(); err != nil {
			t.Fatal(err)
		}
		w := request("POST", base, users["manager"], &body, form.FormDataContentType())
		var result struct {
			Data websiteimages.Image `json:"data"`
		}
		if w.Code != 201 || json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Data.ID == "" {
			t.Fatalf("upload: %d %s", w.Code, w.Body)
		}
		if i == 0 {
			firstID = result.Data.ID
		}
	}
	public := "/api/v1/public/organizations/" + slug + "/website-images"
	for _, tc := range []struct {
		query string
		count int
		next  bool
	}{
		{"?section=hero&page=1&page_size=12", 12, true},
		{"?section=hero&page=2&page_size=12", 1, false},
		{"?section=rooms", 0, false},
	} {
		w := request("GET", public+tc.query, "", nil, "")
		var result struct {
			Data []websiteimages.Image `json:"data"`
			Meta struct {
				HasNext bool `json:"has_next"`
			} `json:"meta"`
		}
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &result) != nil || len(result.Data) != tc.count || result.Meta.HasNext != tc.next {
			t.Fatalf("list %s: %d %s", tc.query, w.Code, w.Body)
		}
	}
	if w := request("GET", public+"/"+firstID, "", nil, ""); w.Code != 200 || !bytes.Equal(w.Body.Bytes(), img.Bytes()) {
		t.Fatalf("image content: %d", w.Code)
	}
	if w := request("GET", "/api/v1/public/organizations/"+otherSlug+"/website-images/"+firstID, "", nil, ""); w.Code != 404 {
		t.Fatalf("cross-organization content: %d", w.Code)
	}
	if w := request("DELETE", base+"/"+firstID, users["other"], nil, ""); w.Code != 403 {
		t.Fatalf("cross-organization delete: %d", w.Code)
	}
	if w := request("DELETE", "/api/v1/organizations/"+otherOrg+"/website-images/"+firstID, users["other"], nil, ""); w.Code != 404 {
		t.Fatalf("delete another organization's image: %d", w.Code)
	}
	if w := request("DELETE", base+"/"+firstID, users["admin"], nil, ""); w.Code != 204 {
		t.Fatalf("delete: %d %s", w.Code, w.Body)
	}
	if w := request("GET", public+"/"+firstID, "", nil, ""); w.Code != 404 {
		t.Fatalf("deleted image content: %d", w.Code)
	}
}
