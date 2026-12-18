package database

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// -------------------------------------------------------------------------
// PostgreSQL Transaction Manager
// -------------------------------------------------------------------------

// PostgresTransactionManager implements TransactionManager using a Database
// capable of beginning PostgreSQL transactions.
//
// The manager does not expose pgx.Tx to domain services. Callbacks receive the
// smaller Querier interface instead.
type PostgresTransactionManager struct {
	db Beginner
}

// NewTransactionManager creates a PostgreSQL transaction manager.
func NewTransactionManager(
	db Beginner,
) (*PostgresTransactionManager, error) {
	if db == nil {
		return nil, errors.New(
			"transaction database must not be nil",
		)
	}

	return &PostgresTransactionManager{
		db: db,
	}, nil
}

var _ TransactionManager = (*PostgresTransactionManager)(nil)

// -------------------------------------------------------------------------
// Default Transaction
// -------------------------------------------------------------------------

// WithinTransaction executes fn in a PostgreSQL transaction using the
// database's default transaction options.
//
// Commit occurs only when fn succeeds.
//
// If fn returns an error, the transaction is rolled back.
//
// If fn panics, rollback is attempted and the panic is rethrown.
func (m *PostgresTransactionManager) WithinTransaction(
	ctx context.Context,
	fn func(Querier) error,
) error {
	return m.WithinTransactionOptions(
		ctx,
		pgx.TxOptions{},
		fn,
	)
}

// -------------------------------------------------------------------------
// Configurable Transaction
// -------------------------------------------------------------------------

// WithinTransactionOptions executes fn using explicit PostgreSQL transaction
// options.
//
// The callback receives the active transaction as Querier so normal
// repository methods can execute against it.
func (m *PostgresTransactionManager) WithinTransactionOptions(
	ctx context.Context,
	options pgx.TxOptions,
	fn func(Querier) error,
) (err error) {
	if m == nil ||
		m.db == nil {
		return ErrTransactionRequired
	}

	if fn == nil {
		return ErrNilTransactionCallback
	}

	if ctx == nil {
		ctx = context.Background()
	}

	tx, err := m.db.BeginTx(
		ctx,
		options,
	)
	if err != nil {
		return fmt.Errorf(
			"begin database transaction: %w",
			err,
		)
	}

	// pgx.Tx satisfies Querier.
	var _ Querier = tx

	defer func() {
		// A panic must never accidentally leave the transaction open.
		if recovered := recover(); recovered != nil {
			_ = tx.Rollback(
				context.WithoutCancel(ctx),
			)

			panic(recovered)
		}

		// If the transaction is still open because an unexpected path was
		// taken, rollback safely releases it.
		//
		// pgx rollback after commit returns a closed-transaction error, which
		// is intentionally ignored here.
		_ = tx.Rollback(
			context.WithoutCancel(ctx),
		)
	}()

	if err := fn(tx); err != nil {
		rollbackErr := tx.Rollback(
			context.WithoutCancel(ctx),
		)

		if rollbackErr != nil &&
			!errors.Is(
				rollbackErr,
				pgx.ErrTxClosed,
			) {
			return errors.Join(
				err,
				fmt.Errorf(
					"rollback database transaction: %w",
					rollbackErr,
				),
			)
		}

		return err
	}

	if err := tx.Commit(ctx); err != nil {
		// Commit failure means the transaction must not be treated as
		// successful. The deferred rollback provides cleanup where possible.
		return fmt.Errorf(
			"commit database transaction: %w",
			err,
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Isolation Helpers
// -------------------------------------------------------------------------

// WithinReadCommitted executes fn using READ COMMITTED isolation.
func (m *PostgresTransactionManager) WithinReadCommitted(
	ctx context.Context,
	fn func(Querier) error,
) error {
	return m.WithinTransactionOptions(
		ctx,
		pgx.TxOptions{
			IsoLevel: pgx.ReadCommitted,
		},
		fn,
	)
}

// WithinRepeatableRead executes fn using REPEATABLE READ isolation.
func (m *PostgresTransactionManager) WithinRepeatableRead(
	ctx context.Context,
	fn func(Querier) error,
) error {
	return m.WithinTransactionOptions(
		ctx,
		pgx.TxOptions{
			IsoLevel: pgx.RepeatableRead,
		},
		fn,
	)
}

// WithinSerializable executes fn using SERIALIZABLE isolation.
//
// This method does not automatically retry serialization failures. The caller
// must decide whether repeating the whole business operation is safe.
func (m *PostgresTransactionManager) WithinSerializable(
	ctx context.Context,
	fn func(Querier) error,
) error {
	return m.WithinTransactionOptions(
		ctx,
		pgx.TxOptions{
			IsoLevel: pgx.Serializable,
		},
		fn,
	)
}

// WithinReadOnly executes fn in a read-only transaction.
//
// REPEATABLE READ is useful for multi-query reports that should observe a
// consistent database snapshot.
func (m *PostgresTransactionManager) WithinReadOnly(
	ctx context.Context,
	fn func(Querier) error,
) error {
	return m.WithinTransactionOptions(
		ctx,
		pgx.TxOptions{
			IsoLevel: pgx.RepeatableRead,

			AccessMode: pgx.ReadOnly,
		},
		fn,
	)
}

// -------------------------------------------------------------------------
// Functional Transaction Helpers
// -------------------------------------------------------------------------

// WithinTransaction is a package-level convenience helper for callers that
// already have a transaction manager.
func WithinTransaction(
	ctx context.Context,
	manager TransactionManager,
	fn func(Querier) error,
) error {
	if manager == nil {
		return ErrTransactionRequired
	}

	if fn == nil {
		return ErrNilTransactionCallback
	}

	return manager.WithinTransaction(
		ctx,
		fn,
	)
}

// WithinTransactionOptions is the package-level equivalent using explicit
// pgx transaction options.
func WithinTransactionOptions(
	ctx context.Context,
	manager TransactionManager,
	options pgx.TxOptions,
	fn func(Querier) error,
) error {
	if manager == nil {
		return ErrTransactionRequired
	}

	if fn == nil {
		return ErrNilTransactionCallback
	}

	return manager.WithinTransactionOptions(
		ctx,
		options,
		fn,
	)
}
