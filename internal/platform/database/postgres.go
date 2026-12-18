package database

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	defaultMaxConnections int32 = 20

	defaultMinConnections int32 = 2

	defaultMaxConnectionLifetime = 30 * time.Minute

	defaultMaxConnectionIdleTime = 5 * time.Minute

	defaultHealthCheckPeriod = time.Minute

	defaultConnectTimeout = 10 * time.Second

	defaultHealthTimeout = 5 * time.Second
)

// -------------------------------------------------------------------------
// PostgreSQL Configuration
// -------------------------------------------------------------------------

// PostgresConfig configures the application's PostgreSQL connection pool.
//
// DSN should normally come from application configuration or an environment
// variable. It must never be logged because it may contain credentials.
type PostgresConfig struct {
	DSN string

	MaxConnections int32

	MinConnections int32

	MaxConnectionLifetime time.Duration

	MaxConnectionIdleTime time.Duration

	HealthCheckPeriod time.Duration

	ConnectTimeout time.Duration

	// ApplicationName becomes PostgreSQL's application_name connection
	// parameter when supplied.
	ApplicationName string
}

// NormalizePostgresConfig applies safe pool defaults.
func NormalizePostgresConfig(
	cfg PostgresConfig,
) PostgresConfig {
	cfg.DSN = strings.TrimSpace(cfg.DSN)

	cfg.ApplicationName =
		strings.TrimSpace(
			cfg.ApplicationName,
		)

	if cfg.MaxConnections == 0 {
		cfg.MaxConnections =
			defaultMaxConnections
	}

	if cfg.MinConnections == 0 {
		cfg.MinConnections =
			defaultMinConnections
	}

	if cfg.MaxConnectionLifetime == 0 {
		cfg.MaxConnectionLifetime =
			defaultMaxConnectionLifetime
	}

	if cfg.MaxConnectionIdleTime == 0 {
		cfg.MaxConnectionIdleTime =
			defaultMaxConnectionIdleTime
	}

	if cfg.HealthCheckPeriod == 0 {
		cfg.HealthCheckPeriod =
			defaultHealthCheckPeriod
	}

	if cfg.ConnectTimeout == 0 {
		cfg.ConnectTimeout =
			defaultConnectTimeout
	}

	return cfg
}

// ValidatePostgresConfig validates PostgreSQL pool configuration.
func ValidatePostgresConfig(
	cfg PostgresConfig,
) error {
	if strings.TrimSpace(cfg.DSN) == "" {
		return errors.New(
			"postgres database DSN must not be empty",
		)
	}

	if cfg.MaxConnections <= 0 {
		return errors.New(
			"postgres maximum connections must be greater than zero",
		)
	}

	if cfg.MinConnections < 0 {
		return errors.New(
			"postgres minimum connections must not be negative",
		)
	}

	if cfg.MinConnections >
		cfg.MaxConnections {
		return errors.New(
			"postgres minimum connections must not exceed maximum connections",
		)
	}

	if cfg.MaxConnectionLifetime <= 0 {
		return errors.New(
			"postgres maximum connection lifetime must be positive",
		)
	}

	if cfg.MaxConnectionIdleTime < 0 {
		return errors.New(
			"postgres maximum connection idle time must not be negative",
		)
	}

	if cfg.HealthCheckPeriod <= 0 {
		return errors.New(
			"postgres health-check period must be positive",
		)
	}

	if cfg.ConnectTimeout <= 0 {
		return errors.New(
			"postgres connect timeout must be positive",
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// PostgreSQL Database
// -------------------------------------------------------------------------

// Postgres wraps pgxpool.Pool as the application's shared PostgreSQL
// database.
//
// Domain repositories should usually depend on Querier rather than Postgres
// directly.
type Postgres struct {
	pool *pgxpool.Pool
}

// NewPostgres creates and verifies the PostgreSQL connection pool.
//
// pgxpool construction itself does not guarantee that a physical connection
// has already been established, so the constructor explicitly calls Ping
// before returning a usable database.
func NewPostgres(
	ctx context.Context,
	cfg PostgresConfig,
) (*Postgres, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	cfg = NormalizePostgresConfig(cfg)

	if err := ValidatePostgresConfig(
		cfg,
	); err != nil {
		return nil, err
	}

	poolConfig, err :=
		pgxpool.ParseConfig(cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf(
			"parse postgres configuration: %w",
			err,
		)
	}

	poolConfig.MaxConns =
		cfg.MaxConnections

	poolConfig.MinConns =
		cfg.MinConnections

	poolConfig.MaxConnLifetime =
		cfg.MaxConnectionLifetime

	poolConfig.MaxConnIdleTime =
		cfg.MaxConnectionIdleTime

	poolConfig.HealthCheckPeriod =
		cfg.HealthCheckPeriod

	if cfg.ApplicationName != "" {
		if poolConfig.ConnConfig.RuntimeParams == nil {
			poolConfig.ConnConfig.RuntimeParams =
				make(map[string]string)
		}

		poolConfig.ConnConfig.RuntimeParams["application_name"] = cfg.ApplicationName
	}

	connectCtx, cancel :=
		context.WithTimeout(
			ctx,
			cfg.ConnectTimeout,
		)
	defer cancel()

	pool, err :=
		pgxpool.NewWithConfig(
			connectCtx,
			poolConfig,
		)
	if err != nil {
		return nil, fmt.Errorf(
			"%w: create postgres connection pool: %v",
			ErrDatabaseUnavailable,
			err,
		)
	}

	database := &Postgres{
		pool: pool,
	}

	if err := database.Ping(
		connectCtx,
	); err != nil {
		pool.Close()

		return nil, fmt.Errorf(
			"%w: connect to postgres: %v",
			ErrDatabaseUnavailable,
			err,
		)
	}

	return database, nil
}

// NewPostgresFromPool wraps an existing pgx pool.
//
// This is useful for application composition and integration tests where pool
// construction happens outside this package.
func NewPostgresFromPool(
	pool *pgxpool.Pool,
) (*Postgres, error) {
	if pool == nil {
		return nil, errors.New(
			"postgres pool must not be nil",
		)
	}

	return &Postgres{
		pool: pool,
	}, nil
}

// Compile-time contract verification.
var (
	_ Database = (*Postgres)(nil)

	_ Querier = (*Postgres)(nil)

	_ Beginner = (*Postgres)(nil)

	_ Pinger = (*Postgres)(nil)
)

// -------------------------------------------------------------------------
// Querier
// -------------------------------------------------------------------------

func (db *Postgres) Exec(
	ctx context.Context,
	sql string,
	arguments ...any,
) (
	commandTag pgconnCommandTag,
	err error,
) {
	if err := db.ensureReady(); err != nil {
		return commandTag, err
	}

	return db.pool.Exec(
		ctx,
		sql,
		arguments...,
	)
}

// pgconnCommandTag is an alias used only to keep the signatures below clear.
//
// It resolves to pgconn.CommandTag via the import alias section near the
// bottom of this file.
type pgconnCommandTag = pgconn.CommandTag

func (db *Postgres) Query(
	ctx context.Context,
	sql string,
	args ...any,
) (pgx.Rows, error) {
	if err := db.ensureReady(); err != nil {
		return nil, err
	}

	return db.pool.Query(
		ctx,
		sql,
		args...,
	)
}

func (db *Postgres) QueryRow(
	ctx context.Context,
	sql string,
	args ...any,
) pgx.Row {
	if err := db.ensureReady(); err != nil {
		return errorRow{
			err: err,
		}
	}

	return db.pool.QueryRow(
		ctx,
		sql,
		args...,
	)
}

// -------------------------------------------------------------------------
// Transactions
// -------------------------------------------------------------------------

func (db *Postgres) Begin(
	ctx context.Context,
) (pgx.Tx, error) {
	if err := db.ensureReady(); err != nil {
		return nil, err
	}

	return db.pool.Begin(ctx)
}

func (db *Postgres) BeginTx(
	ctx context.Context,
	options pgx.TxOptions,
) (pgx.Tx, error) {
	if err := db.ensureReady(); err != nil {
		return nil, err
	}

	return db.pool.BeginTx(
		ctx,
		options,
	)
}

// -------------------------------------------------------------------------
// Health
// -------------------------------------------------------------------------

// Ping verifies that PostgreSQL can service a connection request.
func (db *Postgres) Ping(
	ctx context.Context,
) error {
	if err := db.ensureReady(); err != nil {
		return err
	}

	if ctx == nil {
		ctx = context.Background()
	}

	if err := db.pool.Ping(ctx); err != nil {
		return fmt.Errorf(
			"%w: postgres ping failed: %v",
			ErrDatabaseUnavailable,
			err,
		)
	}

	return nil
}

// Health performs a bounded PostgreSQL connectivity check.
func (db *Postgres) Health(
	ctx context.Context,
) error {
	if ctx == nil {
		ctx = context.Background()
	}

	healthCtx, cancel :=
		context.WithTimeout(
			ctx,
			defaultHealthTimeout,
		)
	defer cancel()

	return db.Ping(healthCtx)
}

// Healthy implements httpserver.HealthChecker.
func (db *Postgres) Healthy(
	ctx context.Context,
) error {
	return db.Health(ctx)
}

// -------------------------------------------------------------------------
// Pool Access
// -------------------------------------------------------------------------

// Pool returns the underlying pgx pool.
//
// Application infrastructure may use this for pgx-specific capabilities that
// intentionally sit outside the generic Querier interface.
//
// Domain repositories should normally not require it.
func (db *Postgres) Pool() (
	*pgxpool.Pool,
	error,
) {
	if err := db.ensureReady(); err != nil {
		return nil, err
	}

	return db.pool, nil
}

// -------------------------------------------------------------------------
// Statistics
// -------------------------------------------------------------------------

// PoolStats contains a stable application-facing snapshot of PostgreSQL pool
// utilization.
type PoolStats struct {
	TotalConnections int32

	AcquiredConnections int32

	IdleConnections int32

	ConstructingConnections int32

	MaxConnections int32

	AcquireCount int64

	AcquireDuration time.Duration

	EmptyAcquireCount int64

	CanceledAcquireCount int64

	NewConnectionsCount int64

	MaxLifetimeDestroyCount int64

	MaxIdleDestroyCount int64
}

// Stats returns current pgx pool statistics.
func (db *Postgres) Stats() (
	PoolStats,
	error,
) {
	if err := db.ensureReady(); err != nil {
		return PoolStats{}, err
	}

	stats := db.pool.Stat()

	return PoolStats{
		TotalConnections: stats.TotalConns(),

		AcquiredConnections: stats.AcquiredConns(),

		IdleConnections: stats.IdleConns(),

		ConstructingConnections: stats.ConstructingConns(),

		MaxConnections: stats.MaxConns(),

		AcquireCount: stats.AcquireCount(),

		AcquireDuration: stats.AcquireDuration(),

		EmptyAcquireCount: stats.EmptyAcquireCount(),

		CanceledAcquireCount: stats.CanceledAcquireCount(),

		NewConnectionsCount: stats.NewConnsCount(),

		MaxLifetimeDestroyCount: stats.MaxLifetimeDestroyCount(),

		MaxIdleDestroyCount: stats.MaxIdleDestroyCount(),
	}, nil
}

// -------------------------------------------------------------------------
// Shutdown
// -------------------------------------------------------------------------

// Close releases the PostgreSQL connection pool.
//
// pgxpool.Close blocks until acquired connections are returned. Application
// shutdown should therefore stop request/worker admission before invoking it.
func (db *Postgres) Close() {
	if db == nil ||
		db.pool == nil {
		return
	}

	db.pool.Close()
}

// -------------------------------------------------------------------------
// Readiness
// -------------------------------------------------------------------------

func (db *Postgres) ensureReady() error {
	if db == nil {
		return fmt.Errorf(
			"%w: postgres database is not initialized",
			ErrDatabaseUnavailable,
		)
	}

	if db.pool == nil {
		return fmt.Errorf(
			"%w: postgres connection pool is not initialized",
			ErrDatabaseUnavailable,
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// QueryRow error adapter
// -------------------------------------------------------------------------

// errorRow allows QueryRow to preserve pgx.Row's API when the Postgres wrapper
// itself is unavailable.
//
// The actual error is surfaced when the caller invokes Scan.
type errorRow struct {
	err error
}

func (r errorRow) Scan(
	_ ...any,
) error {
	return r.err
}
