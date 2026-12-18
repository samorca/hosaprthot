package database

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Querier is the minimum PostgreSQL query surface required by repositories.
//
// Both pgxpool.Pool and pgx.Tx provide these operations. Keeping repositories
// dependent on this interface allows the exact same repository methods to run
// either:
//
//   - directly against the normal connection pool, or
//   - inside an existing transaction.
//
// Repositories should depend on Querier rather than directly importing
// pgxpool.Pool.
type Querier interface {
	Exec(
		ctx context.Context,
		sql string,
		arguments ...any,
	) (pgconn.CommandTag, error)

	Query(
		ctx context.Context,
		sql string,
		args ...any,
	) (pgx.Rows, error)

	QueryRow(
		ctx context.Context,
		sql string,
		args ...any,
	) pgx.Row
}

// -------------------------------------------------------------------------
// Transaction Beginner
// -------------------------------------------------------------------------

// Beginner represents something capable of starting PostgreSQL transactions.
//
// pgxpool.Pool satisfies this contract.
type Beginner interface {
	Begin(
		ctx context.Context,
	) (pgx.Tx, error)

	BeginTx(
		ctx context.Context,
		txOptions pgx.TxOptions,
	) (pgx.Tx, error)
}

// -------------------------------------------------------------------------
// Health
// -------------------------------------------------------------------------

// Pinger represents a database connection or pool that can verify
// connectivity to PostgreSQL.
type Pinger interface {
	Ping(
		ctx context.Context,
	) error
}

// -------------------------------------------------------------------------
// Database
// -------------------------------------------------------------------------

// Database is the shared application database abstraction.
//
// It intentionally remains small. Domain repositories should normally accept
// Querier instead of Database.
//
// Database is useful at the application composition/infrastructure boundary
// where transaction creation and health checks are also required.
type Database interface {
	Querier

	Beginner

	Pinger
}

// -------------------------------------------------------------------------
// Transaction Callback
// -------------------------------------------------------------------------

// TransactionFunc contains application work that must execute against one
// database transaction.
//
// The callback receives Querier rather than pgx.Tx so domain services remain
// independent of the concrete PostgreSQL transaction type.
type TransactionFunc func(
	ctx context.Context,
	tx Querier,
) error

// TransactionManager runs application work in a transaction.
type TransactionManager interface {
	WithinTransaction(
		ctx context.Context,
		fn func(Querier) error,
	) error

	WithinTransactionOptions(
		ctx context.Context,
		options pgx.TxOptions,
		fn func(Querier) error,
	) error
}

// -------------------------------------------------------------------------
// Common Errors
// -------------------------------------------------------------------------

var (
	// ErrDatabaseUnavailable is used when infrastructure cannot establish or
	// maintain a usable database connection.
	ErrDatabaseUnavailable = errors.New(
		"database unavailable",
	)

	// ErrTransactionRequired indicates that an operation requiring transaction
	// semantics was invoked without a usable transaction.
	ErrTransactionRequired = errors.New(
		"database transaction required",
	)

	// ErrNilTransactionCallback protects transaction helpers from being called
	// without work to execute.
	ErrNilTransactionCallback = errors.New(
		"database transaction callback must not be nil",
	)
)

// -------------------------------------------------------------------------
// Error Classification
// -------------------------------------------------------------------------

// IsNoRows reports whether an error represents a query that returned no row.
func IsNoRows(
	err error,
) bool {
	return errors.Is(
		err,
		pgx.ErrNoRows,
	)
}

// PostgreSQLError returns the underlying PostgreSQL server error when
// available.
//
// This is useful for repository implementations that need to inspect SQLSTATE
// or constraint names while keeping ordinary domain code independent of
// pgconn.
func PostgreSQLError(
	err error,
) (*pgconn.PgError, bool) {
	if err == nil {
		return nil, false
	}

	var pgErr *pgconn.PgError

	if !errors.As(
		err,
		&pgErr,
	) {
		return nil, false
	}

	if pgErr == nil {
		return nil, false
	}

	return pgErr, true
}

// -------------------------------------------------------------------------
// SQLSTATE Helpers
// -------------------------------------------------------------------------

const (
	SQLStateUniqueViolation = "23505"

	SQLStateForeignKeyViolation = "23503"

	SQLStateNotNullViolation = "23502"

	SQLStateCheckViolation = "23514"

	SQLStateSerializationFailure = "40001"

	SQLStateDeadlockDetected = "40P01"
)

// HasSQLState reports whether err contains a PostgreSQL error matching the
// supplied SQLSTATE code.
func HasSQLState(
	err error,
	code string,
) bool {
	pgErr, ok := PostgreSQLError(err)

	if !ok {
		return false
	}

	return pgErr.Code == code
}

// ConstraintName returns the PostgreSQL constraint associated with an error.
//
// The empty string is returned for non-PostgreSQL errors or errors that do not
// identify a constraint.
func ConstraintName(
	err error,
) string {
	pgErr, ok := PostgreSQLError(err)

	if !ok {
		return ""
	}

	return pgErr.ConstraintName
}

// -------------------------------------------------------------------------
// Retry Classification
// -------------------------------------------------------------------------

// IsTransactionRetryable reports whether PostgreSQL aborted a transaction for
// a concurrency condition that can generally be retried by a higher-level
// transaction policy.
//
// This helper only classifies the SQLSTATE. It does not perform retries
// itself.
func IsTransactionRetryable(
	err error,
) bool {
	switch {
	case HasSQLState(
		err,
		SQLStateSerializationFailure,
	):
		return true

	case HasSQLState(
		err,
		SQLStateDeadlockDetected,
	):
		return true

	default:
		return false
	}
}
