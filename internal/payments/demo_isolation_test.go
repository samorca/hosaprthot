package payments

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/samorca/gcirh/internal/demo"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

type demoIsolationDB struct{}

func (demoIsolationDB) QueryRow(context.Context, string, ...any) pgx.Row {
	return demoIsolationRow{}
}
func (demoIsolationDB) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	panic("unexpected database write")
}
func (demoIsolationDB) Query(context.Context, string, ...any) (pgx.Rows, error) {
	panic("unexpected database query")
}

type demoIsolationRow struct{}

func (demoIsolationRow) Scan(dest ...any) error {
	*dest[0].(*bool) = true
	return nil
}

type unusedDependencies struct {
	Repository
	TransactionManager
	ProviderRegistry
	GuestReader
	BillingReader
	BillingWriter
}

func TestDemoProviderOperationsAreBlocked(t *testing.T) {
	unused := unusedDependencies{}
	s := &Service{
		repository: unused, db: demoIsolationDB{}, transactions: unused,
		providers: unused, guests: unused, billingReader: unused, billingWriter: unused,
		clock: time.Now, generateID: identifiers.New,
	}
	id := identifiers.ID("0123456789abcdef0123456789abcdef")
	operations := map[string]func() error{
		"start payment": func() error {
			_, err := s.ProcessWithProviderOptions(context.Background(), id, id, "PAYSTACK", nil, ProviderCheckoutOptions{})
			return err
		},
		"reconcile payment": func() error {
			_, err := s.ReconcilePayment(context.Background(), id, id)
			return err
		},
		"reconcile refund": func() error {
			_, err := s.ReconcileRefund(context.Background(), id, id, id)
			return err
		},
	}
	for name, operation := range operations {
		t.Run(name, func(t *testing.T) {
			if err := operation(); !errors.Is(err, demo.ErrExternalServiceDisabled) {
				t.Fatalf("got %v, want demo isolation error", err)
			}
		})
	}
}
