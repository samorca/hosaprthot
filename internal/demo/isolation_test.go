package demo

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

type isolationDB struct {
	isDemo bool
	err    error
}

func (db isolationDB) QueryRow(context.Context, string, ...any) pgx.Row {
	return isolationRow(db)
}

func (isolationDB) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	panic("unexpected Exec")
}

func (isolationDB) Query(context.Context, string, ...any) (pgx.Rows, error) {
	panic("unexpected Query")
}

type isolationRow isolationDB

func (row isolationRow) Scan(dest ...any) error {
	if row.err != nil {
		return row.err
	}
	*dest[0].(*bool) = row.isDemo
	return nil
}

func TestRequireExternalServicesAllowed(t *testing.T) {
	propertyID := identifiers.ID("0123456789abcdef0123456789abcdef")
	dbFailure := errors.New("database unavailable")
	for _, tt := range []struct {
		name string
		db   isolationDB
		want error
	}{
		{"normal property", isolationDB{}, nil},
		{"demo property", isolationDB{isDemo: true}, ErrExternalServiceDisabled},
		{"database error", isolationDB{err: dbFailure}, dbFailure},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := RequireExternalServicesAllowed(context.Background(), tt.db, propertyID)
			if !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
		})
	}
}
