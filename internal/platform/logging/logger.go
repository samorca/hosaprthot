package logging

import (
	"context"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/samorca/gcirh/internal/platform/config"
)

// Field names used consistently throughout the application.
const (
	FieldRequestID     = "request_id"
	FieldCorrelationID = "correlation_id"
	FieldUserID        = "user_id"
	FieldPropertyID    = "property_id"
	FieldReservationID = "reservation_id"
	FieldGuestID       = "guest_id"
	FieldRoomID        = "room_id"
	FieldPaymentID     = "payment_id"
	FieldInvoiceID     = "invoice_id"
	FieldComponent     = "component"
	FieldOperation     = "operation"
	FieldMethod        = "method"
	FieldPath          = "path"
	FieldStatus        = "status"
	FieldDuration      = "duration"
	FieldError         = "error"
)

// New creates the application's structured logger.
//
// JSON should normally be used in deployed environments because it is easier
// for log collection and observability systems to process.
//
// Text format remains useful during local development.
func New(cfg config.Config) *slog.Logger {
	return NewWithWriter(cfg, os.Stdout)
}

// NewWithWriter creates a logger using the supplied output destination.
//
// This is useful for tests and for environments that need to redirect the
// application's logs somewhere other than stdout.
func NewWithWriter(cfg config.Config, writer io.Writer) *slog.Logger {
	level := parseLevel(cfg.Log.Level)

	options := &slog.HandlerOptions{
		Level:     level,
		AddSource: cfg.IsDevelopment(),
		ReplaceAttr: func(groups []string, attr slog.Attr) slog.Attr {
			return replaceAttr(groups, attr)
		},
	}

	var handler slog.Handler

	switch strings.ToLower(strings.TrimSpace(cfg.Log.Format)) {
	case "text":
		handler = slog.NewTextHandler(writer, options)
	default:
		handler = slog.NewJSONHandler(writer, options)
	}

	logger := slog.New(handler)

	// These fields identify every log produced by this application instance.
	logger = logger.With(
		slog.String("service", cfg.App.Name),
		slog.String("environment", cfg.App.Environment),
		slog.String("version", cfg.App.Version),
	)

	return logger
}

// SetDefault installs logger as the process-wide slog default.
//
// Prefer dependency injection for application services. Setting the default is
// still useful for standard-library integrations and infrastructure code that
// uses slog's package-level functions.
func SetDefault(logger *slog.Logger) {
	if logger == nil {
		return
	}

	slog.SetDefault(logger)
}

// Component returns a child logger associated with an application component.
//
// Example:
//
//	logger := logging.Component(baseLogger, "database")
func Component(logger *slog.Logger, component string) *slog.Logger {
	if logger == nil {
		logger = slog.Default()
	}

	return logger.With(
		slog.String(FieldComponent, component),
	)
}

// WithRequestID returns a logger carrying the request identifier.
func WithRequestID(logger *slog.Logger, requestID string) *slog.Logger {
	if logger == nil {
		logger = slog.Default()
	}

	if strings.TrimSpace(requestID) == "" {
		return logger
	}

	return logger.With(
		slog.String(FieldRequestID, requestID),
	)
}

// WithCorrelationID returns a logger carrying a correlation identifier.
//
// Correlation IDs can be useful when work crosses HTTP requests, background
// jobs, notifications, or other asynchronous boundaries.
func WithCorrelationID(logger *slog.Logger, correlationID string) *slog.Logger {
	if logger == nil {
		logger = slog.Default()
	}

	if strings.TrimSpace(correlationID) == "" {
		return logger
	}

	return logger.With(
		slog.String(FieldCorrelationID, correlationID),
	)
}

// WithPropertyID returns a logger associated with a hotel property.
func WithPropertyID(logger *slog.Logger, propertyID string) *slog.Logger {
	if logger == nil {
		logger = slog.Default()
	}

	if strings.TrimSpace(propertyID) == "" {
		return logger
	}

	return logger.With(
		slog.String(FieldPropertyID, propertyID),
	)
}

// WithUserID returns a logger associated with an authenticated user.
//
// Do not put authentication tokens, passwords, session secrets, or other
// credentials into the logger.
func WithUserID(logger *slog.Logger, userID string) *slog.Logger {
	if logger == nil {
		logger = slog.Default()
	}

	if strings.TrimSpace(userID) == "" {
		return logger
	}

	return logger.With(
		slog.String(FieldUserID, userID),
	)
}

// Error converts an error into a consistent structured logging attribute.
func Error(err error) slog.Attr {
	if err == nil {
		return slog.String(FieldError, "")
	}

	return slog.String(FieldError, err.Error())
}

// String returns a slog string attribute.
//
// It is primarily a convenience helper for code that wants to use the
// platform's logging package without repeatedly importing slog.
func String(key, value string) slog.Attr {
	return slog.String(key, value)
}

// Int returns a slog integer attribute.
func Int(key string, value int) slog.Attr {
	return slog.Int(key, value)
}

// Int64 returns a slog int64 attribute.
func Int64(key string, value int64) slog.Attr {
	return slog.Int64(key, value)
}

// Bool returns a slog boolean attribute.
func Bool(key string, value bool) slog.Attr {
	return slog.Bool(key, value)
}

// parseLevel maps configuration values to slog levels.
func parseLevel(value string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// replaceAttr normalizes selected slog attributes.
//
// In particular, slog's default time field is renamed to "timestamp" to make
// its meaning explicit in structured logs.
func replaceAttr(_ []string, attr slog.Attr) slog.Attr {
	if attr.Key == slog.TimeKey {
		attr.Key = "timestamp"
	}

	return attr
}

// FromContext returns the logger attached to ctx.
//
// If no logger is present, slog.Default() is returned.
func FromContext(ctx context.Context) *slog.Logger {
	if ctx == nil {
		return slog.Default()
	}

	logger, ok := ctx.Value(contextKey{}).(*slog.Logger)
	if !ok || logger == nil {
		return slog.Default()
	}

	return logger
}

// WithContext stores a logger in a context.
//
// HTTP middleware will eventually use this after adding request-specific
// fields such as request_id and authenticated user_id.
func WithContext(ctx context.Context, logger *slog.Logger) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}

	if logger == nil {
		logger = slog.Default()
	}

	return context.WithValue(ctx, contextKey{}, logger)
}

// contextKey is private so unrelated packages cannot accidentally collide with
// the logger context value.
type contextKey struct{}
