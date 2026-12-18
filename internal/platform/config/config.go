package config

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/mail"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	EnvironmentDevelopment = "development"
	EnvironmentTest        = "test"
	EnvironmentStaging     = "staging"
	EnvironmentProduction  = "production"
)

// Config contains all runtime configuration required by the platform.
//
// Domain-specific configuration should remain in the domain that owns it.
// This package is for application/platform infrastructure configuration.
type Config struct {
	App             AppConfig
	DemoDataEnabled bool
	HTTP            HTTPConfig
	Database        DatabaseConfig
	Redis           RedisConfig
	Auth            AuthConfig
	CORS            CORSConfig
	Log             LogConfig
	Paystack        PaystackConfig
	Brevo           BrevoConfig
	Booking         BookingConfig
	GuestIdentity   GuestIdentityConfig
	Metrics         MetricsConfig
}

// MetricsConfig controls the optional, separately bound Prometheus endpoint.
type MetricsConfig struct {
	ListenAddress string
}

// PaystackConfig contains secrets and public callback configuration used by
// the Paystack adapter. SecretKey must never be logged or sent to the browser.
type PaystackConfig struct {
	SecretKey   string
	CallbackURL string
}

// BrevoConfig contains credentials and sender identity for transactional mail.
type BrevoConfig struct {
	APIKey      string
	SenderEmail string
	SenderName  string
}

// BookingConfig contains policy for unconfirmed guest reservations.
type BookingConfig struct {
	HoldDuration time.Duration
}

type GuestIdentityConfig struct {
	ActiveKeyID     string
	Keys            map[string]string
	RetentionPeriod time.Duration
}

// AppConfig contains general application settings.
type AppConfig struct {
	Name        string
	Environment string
	Version     string
	Timezone    string
}

// HTTPConfig controls the API server.
type HTTPConfig struct {
	Host              string
	Port              int
	ReadTimeout       time.Duration
	ReadHeaderTimeout time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	ShutdownTimeout   time.Duration
}

// Address returns the address the HTTP server should listen on.
func (c HTTPConfig) Address() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

// DatabaseConfig contains PostgreSQL connection settings.
//
// Password should never be logged.
type DatabaseConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	Name            string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

// DSN returns a PostgreSQL connection string.
//
// The returned value contains the database password and must never be logged.
func (c DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host,
		c.Port,
		c.User,
		c.Password,
		c.Name,
		c.SSLMode,
	)
}

// RedisConfig contains Redis connection settings.
type RedisConfig struct {
	Host         string
	Port         int
	Password     string
	DB           int
	DialTimeout  time.Duration
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

// Address returns the Redis server address.
func (c RedisConfig) Address() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

// AuthConfig contains authentication-related platform configuration.
//
// Secret values in this structure must never be logged.
type AuthConfig struct {
	AccessTokenSecret  string
	RefreshTokenSecret string
	AccessTokenTTL     time.Duration
	RefreshTokenTTL    time.Duration
	Issuer             string
}

// CORSConfig contains browser cross-origin policy configuration.
type CORSConfig struct {
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   []string
	AllowCredentials bool
}

// LogConfig controls application logging.
type LogConfig struct {
	Level  string
	Format string
}

// Load reads application configuration from environment variables and validates
// the resulting configuration before returning it.
func Load() (Config, error) {
	cfg := Config{
		App: AppConfig{
			Name:        getString("APP_NAME", "gcirh"),
			Environment: strings.ToLower(getString("APP_ENV", EnvironmentDevelopment)),
			Version:     getString("APP_VERSION", "dev"),
			Timezone:    getString("APP_TIMEZONE", "UTC"),
		},

		HTTP: HTTPConfig{
			Host:              getString("HTTP_HOST", "0.0.0.0"),
			Port:              getInt("HTTP_PORT", 8080),
			ReadTimeout:       getDuration("HTTP_READ_TIMEOUT", 15*time.Second),
			ReadHeaderTimeout: getDuration("HTTP_READ_HEADER_TIMEOUT", 5*time.Second),
			WriteTimeout:      getDuration("HTTP_WRITE_TIMEOUT", 30*time.Second),
			IdleTimeout:       getDuration("HTTP_IDLE_TIMEOUT", 60*time.Second),
			ShutdownTimeout:   getDuration("HTTP_SHUTDOWN_TIMEOUT", 15*time.Second),
		},

		Database: DatabaseConfig{
			Host:            getString("DB_HOST", "localhost"),
			Port:            getInt("DB_PORT", 5432),
			User:            getString("DB_USER", "gcirh"),
			Password:        getString("DB_PASSWORD", ""),
			Name:            getString("DB_NAME", "gcirh"),
			SSLMode:         getString("DB_SSLMODE", "disable"),
			MaxOpenConns:    getInt("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns:    getInt("DB_MAX_IDLE_CONNS", 10),
			ConnMaxLifetime: getDuration("DB_CONN_MAX_LIFETIME", 30*time.Minute),
			ConnMaxIdleTime: getDuration("DB_CONN_MAX_IDLE_TIME", 5*time.Minute),
		},

		Redis: RedisConfig{
			Host:         getString("REDIS_HOST", "localhost"),
			Port:         getInt("REDIS_PORT", 6379),
			Password:     getString("REDIS_PASSWORD", ""),
			DB:           getInt("REDIS_DB", 0),
			DialTimeout:  getDuration("REDIS_DIAL_TIMEOUT", 5*time.Second),
			ReadTimeout:  getDuration("REDIS_READ_TIMEOUT", 3*time.Second),
			WriteTimeout: getDuration("REDIS_WRITE_TIMEOUT", 3*time.Second),
		},

		Auth: AuthConfig{
			AccessTokenSecret:  getString("AUTH_ACCESS_TOKEN_SECRET", ""),
			RefreshTokenSecret: getString("AUTH_REFRESH_TOKEN_SECRET", ""),
			AccessTokenTTL:     getDuration("AUTH_ACCESS_TOKEN_TTL", 15*time.Minute),
			RefreshTokenTTL:    getDuration("AUTH_REFRESH_TOKEN_TTL", 7*24*time.Hour),
			Issuer:             getString("AUTH_ISSUER", "gcirh"),
		},

		CORS: CORSConfig{
			AllowedOrigins: getStringSlice(
				"CORS_ALLOWED_ORIGINS",
				[]string{"http://localhost:3000", "http://localhost:5173", "http://127.0.0.1:5173"},
			),
			AllowedMethods: getStringSlice(
				"CORS_ALLOWED_METHODS",
				[]string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
			),
			AllowedHeaders: getStringSlice(
				"CORS_ALLOWED_HEADERS",
				[]string{"Accept", "Authorization", "Content-Type", "X-Request-ID"},
			),
			AllowCredentials: getBool("CORS_ALLOW_CREDENTIALS", true),
		},

		Log: LogConfig{
			Level:  strings.ToLower(getString("LOG_LEVEL", "info")),
			Format: strings.ToLower(getString("LOG_FORMAT", "json")),
		},

		Paystack: PaystackConfig{
			SecretKey:   getString("PAYSTACK_SECRET_KEY", ""),
			CallbackURL: getString("PAYSTACK_CALLBACK_URL", ""),
		},

		Brevo: BrevoConfig{
			APIKey:      getString("BREVO_API_KEY", ""),
			SenderEmail: getString("BREVO_SENDER_EMAIL", ""),
			SenderName:  getString("BREVO_SENDER_NAME", "Gold Crown Intl"),
		},

		Booking: BookingConfig{
			HoldDuration: getDuration(
				"RESERVATION_HOLD_DURATION",
				30*time.Minute,
			),
		},
		GuestIdentity: GuestIdentityConfig{
			ActiveKeyID: getString("GUEST_IDENTITY_ACTIVE_KEY_ID", ""),
			Keys:        getStringMap("GUEST_IDENTITY_ENCRYPTION_KEYS", ""),
			RetentionPeriod: getDuration(
				"GUEST_IDENTITY_RETENTION_PERIOD",
				2555*24*time.Hour,
			),
		},
		Metrics: MetricsConfig{
			ListenAddress: getString("METRICS_LISTEN_ADDRESS", ""),
		},
	}

	demoDataEnabled, err := demoDataSetting(
		cfg.App.Environment,
	)
	if err != nil {
		return Config{}, err
	}
	cfg.DemoDataEnabled = demoDataEnabled

	if err := cfg.Validate(); err != nil {
		return Config{}, fmt.Errorf("validate configuration: %w", err)
	}

	return cfg, nil
}

// Validate verifies configuration invariants before the application starts.
func (c Config) Validate() error {
	var errs []error

	if c.Metrics.ListenAddress != "" {
		_, port, err := net.SplitHostPort(c.Metrics.ListenAddress)
		number, parseErr := strconv.Atoi(port)
		if err != nil || parseErr != nil || number < 1 || number > 65535 {
			errs = append(errs, errors.New("METRICS_LISTEN_ADDRESS must be a host:port with a port from 1 to 65535"))
		}
	}

	switch c.App.Environment {
	case EnvironmentDevelopment,
		EnvironmentTest,
		EnvironmentStaging,
		EnvironmentProduction:
	default:
		errs = append(
			errs,
			fmt.Errorf("APP_ENV has unsupported value %q", c.App.Environment),
		)
	}

	if c.DemoDataEnabled && !c.IsDevelopment() {
		errs = append(errs, errors.New("DEMO_DATA_ENABLED is only allowed in development"))
	}

	if strings.TrimSpace(c.App.Name) == "" {
		errs = append(errs, errors.New("APP_NAME must not be empty"))
	}

	if strings.TrimSpace(c.App.Timezone) == "" {
		errs = append(errs, errors.New("APP_TIMEZONE must not be empty"))
	} else if _, err := time.LoadLocation(c.App.Timezone); err != nil {
		errs = append(
			errs,
			fmt.Errorf("APP_TIMEZONE %q is invalid: %w", c.App.Timezone, err),
		)
	}

	if c.HTTP.Port < 1 || c.HTTP.Port > 65535 {
		errs = append(errs, errors.New("HTTP_PORT must be between 1 and 65535"))
	}

	if c.HTTP.ReadTimeout <= 0 {
		errs = append(errs, errors.New("HTTP_READ_TIMEOUT must be greater than zero"))
	}

	if c.HTTP.ReadHeaderTimeout <= 0 {
		errs = append(errs, errors.New("HTTP_READ_HEADER_TIMEOUT must be greater than zero"))
	}

	if c.HTTP.WriteTimeout <= 0 {
		errs = append(errs, errors.New("HTTP_WRITE_TIMEOUT must be greater than zero"))
	}

	if c.HTTP.IdleTimeout <= 0 {
		errs = append(errs, errors.New("HTTP_IDLE_TIMEOUT must be greater than zero"))
	}

	if c.HTTP.ShutdownTimeout <= 0 {
		errs = append(errs, errors.New("HTTP_SHUTDOWN_TIMEOUT must be greater than zero"))
	}

	if strings.TrimSpace(c.Database.Host) == "" {
		errs = append(errs, errors.New("DB_HOST must not be empty"))
	}

	if c.Database.Port < 1 || c.Database.Port > 65535 {
		errs = append(errs, errors.New("DB_PORT must be between 1 and 65535"))
	}

	if strings.TrimSpace(c.Database.User) == "" {
		errs = append(errs, errors.New("DB_USER must not be empty"))
	}

	if strings.TrimSpace(c.Database.Name) == "" {
		errs = append(errs, errors.New("DB_NAME must not be empty"))
	}

	switch c.Database.SSLMode {
	case "disable", "allow", "prefer", "require", "verify-ca", "verify-full":
	default:
		errs = append(
			errs,
			fmt.Errorf("DB_SSLMODE has unsupported value %q", c.Database.SSLMode),
		)
	}

	if c.Database.MaxOpenConns <= 0 {
		errs = append(errs, errors.New("DB_MAX_OPEN_CONNS must be greater than zero"))
	}

	if c.Database.MaxIdleConns < 0 {
		errs = append(errs, errors.New("DB_MAX_IDLE_CONNS must not be negative"))
	}

	if c.Database.MaxIdleConns > c.Database.MaxOpenConns {
		errs = append(
			errs,
			errors.New("DB_MAX_IDLE_CONNS must not exceed DB_MAX_OPEN_CONNS"),
		)
	}

	if c.Database.ConnMaxLifetime <= 0 {
		errs = append(errs, errors.New("DB_CONN_MAX_LIFETIME must be greater than zero"))
	}

	if c.Database.ConnMaxIdleTime <= 0 {
		errs = append(errs, errors.New("DB_CONN_MAX_IDLE_TIME must be greater than zero"))
	}

	if c.Redis.Port < 1 || c.Redis.Port > 65535 {
		errs = append(errs, errors.New("REDIS_PORT must be between 1 and 65535"))
	}

	if c.Redis.DB < 0 {
		errs = append(errs, errors.New("REDIS_DB must not be negative"))
	}

	if c.Redis.DialTimeout <= 0 {
		errs = append(errs, errors.New("REDIS_DIAL_TIMEOUT must be greater than zero"))
	}

	if c.Redis.ReadTimeout <= 0 {
		errs = append(errs, errors.New("REDIS_READ_TIMEOUT must be greater than zero"))
	}

	if c.Redis.WriteTimeout <= 0 {
		errs = append(errs, errors.New("REDIS_WRITE_TIMEOUT must be greater than zero"))
	}

	if c.Auth.AccessTokenTTL <= 0 {
		errs = append(errs, errors.New("AUTH_ACCESS_TOKEN_TTL must be greater than zero"))
	}

	if c.Auth.RefreshTokenTTL <= 0 {
		errs = append(errs, errors.New("AUTH_REFRESH_TOKEN_TTL must be greater than zero"))
	}

	if c.Auth.RefreshTokenTTL <= c.Auth.AccessTokenTTL {
		errs = append(
			errs,
			errors.New("AUTH_REFRESH_TOKEN_TTL must be greater than AUTH_ACCESS_TOKEN_TTL"),
		)
	}

	if strings.TrimSpace(c.Auth.Issuer) == "" {
		errs = append(errs, errors.New("AUTH_ISSUER must not be empty"))
	}

	if len(c.CORS.AllowedOrigins) == 0 {
		errs = append(errs, errors.New("CORS_ALLOWED_ORIGINS must contain at least one origin"))
	}

	switch c.Log.Level {
	case "debug", "info", "warn", "error":
	default:
		errs = append(
			errs,
			fmt.Errorf("LOG_LEVEL has unsupported value %q", c.Log.Level),
		)
	}

	switch c.Log.Format {
	case "json", "text":
	default:
		errs = append(
			errs,
			fmt.Errorf("LOG_FORMAT has unsupported value %q", c.Log.Format),
		)
	}

	if c.Paystack.SecretKey != "" {
		callback, err := url.ParseRequestURI(c.Paystack.CallbackURL)
		if err != nil ||
			callback.Host == "" ||
			(callback.Scheme != "https" &&
				!(c.App.Environment == EnvironmentDevelopment &&
					callback.Scheme == "http" &&
					(callback.Hostname() == "localhost" ||
						callback.Hostname() == "127.0.0.1"))) {
			errs = append(errs, errors.New(
				"PAYSTACK_CALLBACK_URL must be an absolute HTTPS URL (localhost HTTP is allowed in development)",
			))
		}
	} else if c.Paystack.CallbackURL != "" {
		errs = append(errs, errors.New(
			"PAYSTACK_SECRET_KEY is required when PAYSTACK_CALLBACK_URL is set",
		))
	}

	if c.Brevo.APIKey != "" {
		address, err := mail.ParseAddress(c.Brevo.SenderEmail)
		if err != nil || address.Address != c.Brevo.SenderEmail {
			errs = append(errs, errors.New(
				"BREVO_SENDER_EMAIL must be a valid email address when BREVO_API_KEY is set",
			))
		}
		if strings.TrimSpace(c.Brevo.SenderName) == "" {
			errs = append(errs, errors.New(
				"BREVO_SENDER_NAME must not be empty when BREVO_API_KEY is set",
			))
		}
	} else if c.Brevo.SenderEmail != "" {
		errs = append(errs, errors.New(
			"BREVO_API_KEY is required when BREVO_SENDER_EMAIL is set",
		))
	}

	if c.Booking.HoldDuration < 5*time.Minute ||
		c.Booking.HoldDuration > 24*time.Hour {
		errs = append(errs, errors.New(
			"RESERVATION_HOLD_DURATION must be between 5m and 24h",
		))
	}

	if c.GuestIdentity.RetentionPeriod < 24*time.Hour ||
		c.GuestIdentity.RetentionPeriod > 10*365*24*time.Hour {
		errs = append(errs, errors.New(
			"GUEST_IDENTITY_RETENTION_PERIOD must be between 24h and 10 years",
		))
	}
	if len(c.GuestIdentity.Keys) == 0 {
		if c.GuestIdentity.ActiveKeyID != "" {
			errs = append(errs, errors.New(
				"GUEST_IDENTITY_ENCRYPTION_KEYS is required when an active key ID is configured",
			))
		}
	} else {
		if strings.TrimSpace(c.GuestIdentity.ActiveKeyID) == "" {
			errs = append(errs, errors.New(
				"GUEST_IDENTITY_ACTIVE_KEY_ID is required when encryption keys are configured",
			))
		}
		if _, ok := c.GuestIdentity.Keys[c.GuestIdentity.ActiveKeyID]; !ok {
			errs = append(errs, errors.New(
				"GUEST_IDENTITY_ACTIVE_KEY_ID must match a key ID in GUEST_IDENTITY_ENCRYPTION_KEYS",
			))
		}
		for keyID, encoded := range c.GuestIdentity.Keys {
			key, err := base64.StdEncoding.DecodeString(encoded)
			if strings.TrimSpace(keyID) == "" || err != nil || len(key) != 32 {
				errs = append(errs, errors.New(
					"GUEST_IDENTITY_ENCRYPTION_KEYS must contain nonblank IDs and base64-encoded 32-byte AES-256 keys",
				))
				break
			}
		}
	}

	// Secrets are mandatory outside development/test.
	if c.App.Environment == EnvironmentStaging ||
		c.App.Environment == EnvironmentProduction {

		if strings.TrimSpace(c.Database.Password) == "" {
			errs = append(errs, errors.New("DB_PASSWORD is required"))
		}

		if strings.TrimSpace(c.Auth.AccessTokenSecret) == "" {
			errs = append(errs, errors.New("AUTH_ACCESS_TOKEN_SECRET is required"))
		}

		if strings.TrimSpace(c.Auth.RefreshTokenSecret) == "" {
			errs = append(errs, errors.New("AUTH_REFRESH_TOKEN_SECRET is required"))
		}
		if len(c.GuestIdentity.Keys) == 0 {
			errs = append(errs, errors.New(
				"GUEST_IDENTITY_ENCRYPTION_KEYS is required in staging and production",
			))
		}

		if c.Auth.AccessTokenSecret == c.Auth.RefreshTokenSecret &&
			c.Auth.AccessTokenSecret != "" {
			errs = append(
				errs,
				errors.New("access and refresh token secrets must be different"),
			)
		}

		if c.Database.SSLMode == "disable" {
			errs = append(
				errs,
				errors.New("DB_SSLMODE must not be disable in staging or production"),
			)
		}
	}

	return errors.Join(errs...)
}

func getStringMap(name, fallback string) map[string]string {
	raw := strings.TrimSpace(getString(name, fallback))
	if raw == "" {
		return nil
	}
	var result map[string]string
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return map[string]string{"__invalid__": ""}
	}
	return result
}

// IsDevelopment reports whether the application is running in development.
func (c Config) IsDevelopment() bool {
	return c.App.Environment == EnvironmentDevelopment
}

// IsTest reports whether the application is running in test mode.
func (c Config) IsTest() bool {
	return c.App.Environment == EnvironmentTest
}

// IsProduction reports whether the application is running in production.
func (c Config) IsProduction() bool {
	return c.App.Environment == EnvironmentProduction
}

func getString(key, fallback string) string {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}

	value = strings.TrimSpace(value)
	if value == "" {
		return fallback
	}

	return value
}

func getInt(key string, fallback int) int {
	value, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(value) == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return fallback
	}

	return parsed
}

func getBool(key string, fallback bool) bool {
	value, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(value) == "" {
		return fallback
	}

	parsed, err := strconv.ParseBool(strings.TrimSpace(value))
	if err != nil {
		return fallback
	}

	return parsed
}

func demoDataSetting(environment string) (bool, error) {
	value, ok := os.LookupEnv("DEMO_DATA_ENABLED")
	if !ok || strings.TrimSpace(value) == "" {
		return environment == EnvironmentDevelopment, nil
	}

	enabled, err := strconv.ParseBool(strings.TrimSpace(value))
	if err != nil {
		return false, fmt.Errorf("DEMO_DATA_ENABLED must be a boolean: %w", err)
	}
	return enabled, nil
}

func getDuration(key string, fallback time.Duration) time.Duration {
	value, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(value) == "" {
		return fallback
	}

	parsed, err := time.ParseDuration(strings.TrimSpace(value))
	if err != nil {
		return fallback
	}

	return parsed
}

func getStringSlice(key string, fallback []string) []string {
	value, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(value) == "" {
		return fallback
	}

	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, part)
		}
	}

	if len(result) == 0 {
		return fallback
	}

	return result
}
