package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/samorca/gcirh/internal/platform/identifiers"
)

const (
	tokenTypeBearer = "Bearer"

	defaultRefreshTokenBytes = 32
	defaultTokenLeeway       = 30 * time.Second

	// HMAC-SHA-256 keys should be high-entropy secrets rather than
	// human-readable passwords.
	minimumHMACSecretBytes = 32
)

// AccessTokenClaims contains the claims carried by a GCIRH access token.
//
// Registered claims provide:
//
//   - iss: token issuer
//   - sub: authenticated user ID
//   - aud: intended API audience
//   - exp: expiration time
//   - iat: issue time
//   - nbf: not-before time
//   - jti: unique token identifier
//
// SessionID links the short-lived access token to the corresponding
// server-recorded session.
//
// Permissions and roles are deliberately excluded. Authorization should resolve
// current permissions rather than trusting potentially stale access-token
// claims.
type AccessTokenClaims struct {
	SessionID string `json:"sid"`

	jwt.RegisteredClaims
}

// TokenManager defines access-token and refresh-token operations.
//
// Raw access and refresh tokens are transient credentials. They must never be
// written to application logs, audit records, or database columns.
type TokenManager interface {
	// Issue creates a signed access token and an opaque refresh token.
	Issue(
		userID identifiers.ID,
		sessionID identifiers.ID,
		issuedAt time.Time,
	) (IssuedTokens, error)

	// VerifyAccessToken verifies a signed access token and returns the
	// authenticated identity claims.
	VerifyAccessToken(
		token string,
	) (Principal, error)

	// HashRefreshToken returns the deterministic representation stored by the
	// session repository.
	HashRefreshToken(
		token string,
	) (string, error)
}

// IssuedTokens contains newly generated credentials and their associated
// metadata.
//
// RefreshTokenHash is internal persistence data and must not be sent to API
// clients.
type IssuedTokens struct {
	Tokens TokenPair

	RefreshTokenHash string

	AccessTokenID string
}

// TokenConfig controls access and refresh credential generation.
type TokenConfig struct {
	Issuer   string
	Audience string

	// AccessTokenSecret is the high-entropy HMAC signing secret.
	//
	// This value must come from environment/secrets management and must never
	// be logged.
	AccessTokenSecret string

	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration

	RefreshTokenBytes int
	Leeway            time.Duration
}

// JWTTokenManager signs and verifies access JWTs and generates opaque refresh
// credentials.
type JWTTokenManager struct {
	issuer   string
	audience string

	accessTokenSecret []byte

	accessTokenTTL  time.Duration
	refreshTokenTTL time.Duration

	refreshTokenBytes int
	leeway            time.Duration
}

// NewJWTTokenManager creates a token manager using HMAC-SHA-256 access-token
// signatures and opaque random refresh tokens.
func NewJWTTokenManager(
	cfg TokenConfig,
) (*JWTTokenManager, error) {
	issuer := strings.TrimSpace(
		cfg.Issuer,
	)

	if issuer == "" {
		return nil, errors.New(
			"token issuer must not be empty",
		)
	}

	audience := strings.TrimSpace(
		cfg.Audience,
	)

	if audience == "" {
		return nil, errors.New(
			"token audience must not be empty",
		)
	}

	secret := []byte(
		cfg.AccessTokenSecret,
	)

	if len(secret) < minimumHMACSecretBytes {
		return nil, fmt.Errorf(
			"access token secret must be at least %d bytes",
			minimumHMACSecretBytes,
		)
	}

	if cfg.AccessTokenTTL <= 0 {
		return nil, errors.New(
			"access token TTL must be greater than zero",
		)
	}

	if cfg.RefreshTokenTTL <= 0 {
		return nil, errors.New(
			"refresh token TTL must be greater than zero",
		)
	}

	if cfg.RefreshTokenTTL <= cfg.AccessTokenTTL {
		return nil, errors.New(
			"refresh token TTL must be greater than access token TTL",
		)
	}

	refreshTokenBytes := cfg.RefreshTokenBytes
	if refreshTokenBytes == 0 {
		refreshTokenBytes = defaultRefreshTokenBytes
	}

	if refreshTokenBytes < defaultRefreshTokenBytes {
		return nil, fmt.Errorf(
			"refresh token entropy must be at least %d bytes",
			defaultRefreshTokenBytes,
		)
	}

	leeway := cfg.Leeway
	if leeway == 0 {
		leeway = defaultTokenLeeway
	}

	if leeway < 0 {
		return nil, errors.New(
			"token leeway must not be negative",
		)
	}

	return &JWTTokenManager{
		issuer:   issuer,
		audience: audience,

		accessTokenSecret: append(
			[]byte(nil),
			secret...,
		),

		accessTokenTTL:  cfg.AccessTokenTTL,
		refreshTokenTTL: cfg.RefreshTokenTTL,

		refreshTokenBytes: refreshTokenBytes,
		leeway:            leeway,
	}, nil
}

// Issue creates a signed access JWT and an opaque refresh token.
func (m *JWTTokenManager) Issue(
	userID identifiers.ID,
	sessionID identifiers.ID,
	issuedAt time.Time,
) (IssuedTokens, error) {
	if m == nil {
		return IssuedTokens{}, errors.New(
			"token manager is not initialized",
		)
	}

	if userID.IsZero() {
		return IssuedTokens{}, errors.New(
			"token user identifier must not be empty",
		)
	}

	if sessionID.IsZero() {
		return IssuedTokens{}, errors.New(
			"token session identifier must not be empty",
		)
	}

	issuedAt = issuedAt.UTC()

	accessExpiresAt := issuedAt.Add(
		m.accessTokenTTL,
	)

	refreshExpiresAt := issuedAt.Add(
		m.refreshTokenTTL,
	)

	tokenID, err := generateTokenID()
	if err != nil {
		return IssuedTokens{}, ErrTokenGeneration(
			err,
		)
	}

	claims := AccessTokenClaims{
		SessionID: sessionID.String(),

		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: m.issuer,

			Subject: userID.String(),

			Audience: jwt.ClaimStrings{
				m.audience,
			},

			ExpiresAt: jwt.NewNumericDate(
				accessExpiresAt,
			),

			NotBefore: jwt.NewNumericDate(
				issuedAt,
			),

			IssuedAt: jwt.NewNumericDate(
				issuedAt,
			),

			ID: tokenID,
		},
	}

	accessJWT := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	accessJWT.Header["typ"] = "JWT"

	accessToken, err := accessJWT.SignedString(
		m.accessTokenSecret,
	)
	if err != nil {
		return IssuedTokens{}, ErrTokenSigning(
			err,
		)
	}

	refreshToken, err := generateOpaqueToken(
		m.refreshTokenBytes,
	)
	if err != nil {
		return IssuedTokens{}, ErrTokenGeneration(
			err,
		)
	}

	refreshTokenHash, err := m.HashRefreshToken(
		refreshToken,
	)
	if err != nil {
		return IssuedTokens{}, ErrTokenGeneration(
			err,
		)
	}

	return IssuedTokens{
		Tokens: TokenPair{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,

			TokenType: tokenTypeBearer,

			AccessTokenExpiresAt:  accessExpiresAt,
			RefreshTokenExpiresAt: refreshExpiresAt,
		},

		RefreshTokenHash: refreshTokenHash,
		AccessTokenID:    tokenID,
	}, nil
}

// VerifyAccessToken verifies the token's signature, algorithm, issuer,
// audience, time-based claims, user identity, and session identity.
func (m *JWTTokenManager) VerifyAccessToken(
	tokenString string,
) (Principal, error) {
	if m == nil {
		return Principal{}, errors.New(
			"token manager is not initialized",
		)
	}

	tokenString = strings.TrimSpace(
		tokenString,
	)

	if tokenString == "" {
		return Principal{}, ErrInvalidAccessToken()
	}

	claims := &AccessTokenClaims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf(
					"unexpected access-token signing method %q",
					token.Method.Alg(),
				)
			}

			return m.accessTokenSecret, nil
		},
		jwt.WithValidMethods(
			[]string{
				jwt.SigningMethodHS256.Alg(),
			},
		),
		jwt.WithIssuer(
			m.issuer,
		),
		jwt.WithAudience(
			m.audience,
		),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithLeeway(
			m.leeway,
		),
		jwt.WithStrictDecoding(),
	)
	if err != nil {
		if errors.Is(
			err,
			jwt.ErrTokenExpired,
		) {
			return Principal{}, ErrAccessTokenExpired()
		}

		return Principal{}, ErrInvalidAccessToken()
	}

	if token == nil || !token.Valid {
		return Principal{}, ErrInvalidAccessToken()
	}

	userID, err := identifiers.Parse(
		claims.Subject,
	)
	if err != nil {
		return Principal{}, ErrInvalidAccessToken()
	}

	sessionID, err := identifiers.Parse(
		claims.SessionID,
	)
	if err != nil {
		return Principal{}, ErrInvalidAccessToken()
	}

	if claims.IssuedAt == nil {
		return Principal{}, ErrInvalidAccessToken()
	}

	if strings.TrimSpace(claims.ID) == "" {
		return Principal{}, ErrInvalidAccessToken()
	}

	return Principal{
		UserID: userID,

		SessionID: sessionID,

		AuthenticatedAt: claims.IssuedAt.Time.UTC(),
	}, nil
}

// HashRefreshToken returns a deterministic SHA-256 representation of an opaque
// refresh token.
//
// The raw refresh token remains with the client. Only this hash is persisted.
func (m *JWTTokenManager) HashRefreshToken(
	token string,
) (string, error) {
	if m == nil {
		return "", errors.New(
			"token manager is not initialized",
		)
	}

	token = strings.TrimSpace(
		token,
	)

	if token == "" {
		return "", ErrInvalidRefreshToken()
	}

	decoded, err := base64.RawURLEncoding.DecodeString(
		token,
	)
	if err != nil {
		return "", ErrInvalidRefreshToken()
	}

	if len(decoded) != m.refreshTokenBytes {
		return "", ErrInvalidRefreshToken()
	}

	digest := sha256.Sum256(
		[]byte(token),
	)

	return hex.EncodeToString(
		digest[:],
	), nil
}

// AccessTokenTTL returns the configured access-token lifetime.
func (m *JWTTokenManager) AccessTokenTTL() time.Duration {
	if m == nil {
		return 0
	}

	return m.accessTokenTTL
}

// RefreshTokenTTL returns the configured refresh-token lifetime.
func (m *JWTTokenManager) RefreshTokenTTL() time.Duration {
	if m == nil {
		return 0
	}

	return m.refreshTokenTTL
}

func generateOpaqueToken(
	byteCount int,
) (string, error) {
	if byteCount <= 0 {
		return "", errors.New(
			"token byte count must be greater than zero",
		)
	}

	value := make(
		[]byte,
		byteCount,
	)

	if _, err := rand.Read(value); err != nil {
		return "", fmt.Errorf(
			"generate secure random token: %w",
			err,
		)
	}

	return base64.RawURLEncoding.EncodeToString(
		value,
	), nil
}

func generateTokenID() (string, error) {
	tokenID, err := generateOpaqueToken(16)
	if err != nil {
		return "", fmt.Errorf(
			"generate token identifier: %w",
			err,
		)
	}

	return tokenID, nil
}

// Compile-time assertion that JWTTokenManager satisfies TokenManager.
var _ TokenManager = (*JWTTokenManager)(nil)
