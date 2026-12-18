package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	apperrors "github.com/samorca/gcirh/internal/platform/errors"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/users"
)

func TestStaffPINIntegration(t *testing.T) {
	rawURL := os.Getenv("GCIRH_PIN_TEST_DATABASE_URL")
	if rawURL == "" {
		t.Skip("set GCIRH_PIN_TEST_DATABASE_URL to the isolated PIN test database")
	}
	config, err := pgxpool.ParseConfig(rawURL)
	if err != nil || config.ConnConfig.Database != "gcirh_pin_test_02dc1dba" {
		t.Fatal("PIN integration tests require the isolated gcirh_pin_test_02dc1dba database")
	}
	ctx := context.Background()
	db, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	hasher, err := NewDefaultPasswordHasher()
	if err != nil {
		t.Fatal(err)
	}
	password := "test-password-for-staff"
	hash, err := hasher.Hash(password)
	if err != nil {
		t.Fatal(err)
	}
	const userID = "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"
	const propertyID = "ffffffffffffffffffffffffffffffff"
	const organizationID = "30000000000000000000000000000001"
	statements := []struct {
		query string
		args  []any
	}{
		{`INSERT INTO users (id,email,password_hash,first_name,last_name) VALUES ($1,'pin-test@example.invalid',$2,'Test','Staff')`, []any{userID, hash}},
		{`INSERT INTO properties (id,name,slug,timezone,currency) VALUES ($1,'PIN Test','pin-test','Africa/Johannesburg','ZAR')`, []any{propertyID}},
		{`INSERT INTO organization_properties (organization_id,property_id) VALUES ($1,$2)`, []any{organizationID, propertyID}},
		{`INSERT INTO staff_profiles (organization_id,user_id,employee_number) VALUES ($1,$2,'STAFF-001')`, []any{organizationID, userID}},
		{`INSERT INTO property_memberships (user_id,property_id,role) VALUES ($1,$2,'RECEPTIONIST')`, []any{userID, propertyID}},
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement.query, statement.args...); err != nil {
			t.Fatal(err)
		}
	}
	userService, err := users.NewService(users.ServiceConfig{Repository: users.NewPostgresRepository(), Database: db})
	if err != nil {
		t.Fatal(err)
	}
	tokens, err := NewJWTTokenManager(TokenConfig{
		Issuer: "test", Audience: "test", AccessTokenSecret: "a-test-secret-at-least-32-bytes-long",
		AccessTokenTTL: time.Hour, RefreshTokenTTL: 24 * time.Hour,
	})
	if err != nil {
		t.Fatal(err)
	}
	service, err := NewService(ServiceConfig{
		Repository: NewPostgresRepository(), Database: db, Users: userService, PasswordHasher: hasher, TokenManager: tokens,
	})
	if err != nil {
		t.Fatal(err)
	}
	id, err := identifiers.Parse(userID)
	if err != nil {
		t.Fatal(err)
	}
	passwordSession, err := service.Login(ctx, LoginInput{Email: "pin-test@example.invalid", Password: password}, ClientInfo{})
	if err != nil {
		t.Fatalf("password login: %v", err)
	}
	passwordPrincipal, err := service.Authenticate(ctx, passwordSession.Tokens.AccessToken)
	if err != nil || passwordPrincipal.AuthMethod != "PASSWORD" {
		t.Fatalf("authenticate password session: %v", err)
	}
	if err := service.SetStaffPIN(ctx, id, "staff-001", password, "12345678"); err != nil {
		t.Fatalf("set PIN: %v", err)
	}
	handler, err := NewHandler(HandlerConfig{Service: service})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/staff-pin/login",
		strings.NewReader(`{"employee_id":"STAFF-001","pin":"12345678"}`))
	response := httptest.NewRecorder()
	handler.StaffPINLogin(response, req)
	if response.Code != http.StatusOK || len(response.Result().Cookies()) != 2 {
		t.Fatalf("PIN login HTTP response: status %d, body %s", response.Code, response.Body.String())
	}
	if strings.Contains(response.Body.String(), "12345678") || strings.Contains(response.Body.String(), hash) {
		t.Fatal("login response exposed credential material")
	}
	ip, device := "192.0.2.10", "Test browser"
	client := ClientInfo{IPAddress: &ip, UserAgent: &device}
	for i := 0; i < 5; i++ {
		if _, err := service.LoginStaffPIN(ctx, "STAFF-001", "87654321", client); err == nil {
			t.Fatal("incorrect PIN accepted")
		}
	}
	if _, err := service.LoginStaffPIN(ctx, "STAFF-001", "12345678", client); err == nil {
		t.Fatal("locked PIN accepted")
	}
	if err := service.SetStaffPIN(ctx, id, "STAFF-001", password, "23456789"); err != nil {
		t.Fatalf("reset PIN: %v", err)
	}
	result, err := service.LoginStaffPIN(ctx, "staff-001", "23456789", client)
	if err != nil {
		t.Fatalf("PIN login: %v", err)
	}
	principal, err := service.Authenticate(ctx, result.Tokens.AccessToken)
	if err != nil || principal.AuthMethod != "STAFF_PIN" {
		t.Fatalf("authenticate PIN session: %v", err)
	}
	session, err := service.repository.GetSessionByID(ctx, db, principal.SessionID)
	if err != nil || session.IPAddress == nil || *session.IPAddress != ip || session.UserAgent == nil || *session.UserAgent != device || session.CreatedAt.IsZero() {
		t.Fatalf("session metadata not recorded: %v", err)
	}
	if err := service.SetStaffPIN(ctx, id, "STAFF-001", password, "34567890"); err != nil {
		t.Fatalf("change PIN: %v", err)
	}
	if _, err := service.Authenticate(ctx, result.Tokens.AccessToken); err == nil {
		t.Fatal("old session remained usable after PIN reset")
	}
	result, err = service.LoginStaffPIN(ctx, "staff-001", "34567890", client)
	if err != nil {
		t.Fatalf("login with changed PIN: %v", err)
	}
	if _, err := db.Exec(ctx, `UPDATE property_memberships SET role='BRANCH_MANAGER' WHERE user_id=$1`, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Authenticate(ctx, result.Tokens.AccessToken); err == nil {
		t.Fatal("PIN session remained usable after promotion")
	}
	if _, err := service.Refresh(ctx, RefreshInput{RefreshToken: result.Tokens.RefreshToken}); err == nil {
		t.Fatal("PIN session refreshed after promotion")
	}
	if err := service.SetStaffPIN(ctx, id, "STAFF-001", password, "45678901"); err == nil {
		t.Fatal("manager permitted to set a PIN")
	}
	otherIP := "192.0.2.11"
	limitedClient := ClientInfo{IPAddress: &otherIP}
	key := sha256.Sum256([]byte(otherIP))
	if _, err := db.Exec(ctx, `INSERT INTO staff_pin_rate_limits (client_key,window_started_at,attempts) VALUES ($1,now(),120)`, hex.EncodeToString(key[:])); err != nil {
		t.Fatal(err)
	}
	if _, err := service.LoginStaffPIN(ctx, "UNKNOWN", "12345678", limitedClient); err == nil || !apperrors.IsCode(err, apperrors.CodeRateLimited) {
		t.Fatalf("network rate limit not enforced: %v", err)
	}
}
