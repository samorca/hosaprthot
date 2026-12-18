package auth

import (
	"net/http"
	"time"
)

const (
	accessTokenCookieName  = "gcirh_access_token"
	refreshTokenCookieName = "gcirh_refresh_token"
	authCookiePath         = "/api/v1"
)

func setTokenCookies(
	w http.ResponseWriter,
	tokens TokenPair,
	secure bool,
) {
	http.SetCookie(
		w,
		&http.Cookie{
			Name:     accessTokenCookieName,
			Value:    tokens.AccessToken,
			Path:     authCookiePath,
			Expires:  tokens.AccessTokenExpiresAt,
			MaxAge:   cookieMaxAge(tokens.AccessTokenExpiresAt),
			HttpOnly: true,
			Secure:   secure,
			SameSite: http.SameSiteLaxMode,
		},
	)

	http.SetCookie(
		w,
		&http.Cookie{
			Name:     refreshTokenCookieName,
			Value:    tokens.RefreshToken,
			Path:     authCookiePath,
			Expires:  tokens.RefreshTokenExpiresAt,
			MaxAge:   cookieMaxAge(tokens.RefreshTokenExpiresAt),
			HttpOnly: true,
			Secure:   secure,
			SameSite: http.SameSiteLaxMode,
		},
	)
}

func clearTokenCookies(
	w http.ResponseWriter,
	secure bool,
) {
	for _, name := range []string{
		accessTokenCookieName,
		refreshTokenCookieName,
	} {
		http.SetCookie(
			w,
			&http.Cookie{
				Name:     name,
				Value:    "",
				Path:     authCookiePath,
				Expires:  time.Unix(1, 0),
				MaxAge:   -1,
				HttpOnly: true,
				Secure:   secure,
				SameSite: http.SameSiteLaxMode,
			},
		)
	}
}

func cookieMaxAge(expiresAt time.Time) int {
	seconds := int(time.Until(expiresAt).Seconds())
	if seconds < 1 {
		return 1
	}

	return seconds
}
