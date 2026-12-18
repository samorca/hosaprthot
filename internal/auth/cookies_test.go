package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSetAndClearTokenCookies(t *testing.T) {
	response := httptest.NewRecorder()
	expires := time.Now().Add(time.Hour)

	setTokenCookies(
		response,
		TokenPair{
			AccessToken:           "access",
			RefreshToken:          "refresh",
			AccessTokenExpiresAt:  expires,
			RefreshTokenExpiresAt: expires,
		},
		true,
	)

	cookies := response.Result().Cookies()
	if len(cookies) != 2 {
		t.Fatalf("cookie count = %d, want 2", len(cookies))
	}
	for _, cookie := range cookies {
		if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode {
			t.Errorf("cookie security attributes are incorrect: %+v", cookie)
		}
		if cookie.Path != authCookiePath {
			t.Errorf("cookie path = %q, want %q", cookie.Path, authCookiePath)
		}
	}

	cleared := httptest.NewRecorder()
	clearTokenCookies(cleared, true)
	for _, cookie := range cleared.Result().Cookies() {
		if cookie.MaxAge != -1 {
			t.Errorf("cleared cookie MaxAge = %d, want -1", cookie.MaxAge)
		}
	}
}
