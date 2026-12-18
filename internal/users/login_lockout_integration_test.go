package users

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

func TestConcurrentFailedLoginsPostgres(t *testing.T) {
	dsn := os.Getenv("GCIRH_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set GCIRH_TEST_DATABASE_URL to an isolated gcirh_test database")
	}
	ctx := context.Background()
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if config.ConnConfig.Database != "gcirh_test" {
		t.Fatal("login integration test requires a database named gcirh_test")
	}
	admin, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close(ctx)
	id, err := identifiers.New()
	if err != nil {
		t.Fatal(err)
	}
	schema := pgx.Identifier{"lockout_test_" + id.String()}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Errorf("remove isolated test schema: %v", err)
		}
	}()
	if _, err := admin.Exec(ctx, fmt.Sprintf(`
		CREATE TABLE %s.users (
			id varchar(32) PRIMARY KEY,
			status text NOT NULL,
			failed_login_count integer NOT NULL,
			locked_until timestamptz,
			deactivated_at timestamptz,
			deleted_at timestamptz,
			updated_at timestamptz,
			last_login_at timestamptz,
			last_login_ip inet
		)`, schema)); err != nil {
		t.Fatal(err)
	}
	config.ConnConfig.RuntimeParams["search_path"] = "lockout_test_" + id.String()
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, status, failed_login_count) VALUES ($1, 'ACTIVE', 0)`, id.String()); err != nil {
		t.Fatal(err)
	}

	const attempts = 20
	now := time.Now().UTC().Truncate(time.Microsecond)
	deadline := now.Add(15 * time.Minute)
	repository := NewPostgresRepository()
	errs := make(chan error, attempts)
	var wait sync.WaitGroup
	for i := 0; i < attempts; i++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			errs <- repository.RecordFailedLogin(ctx, pool, id, 5, deadline, now)
		}()
	}
	wait.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	var failures int
	var lockedUntil *time.Time
	if err := pool.QueryRow(ctx, `SELECT failed_login_count, locked_until FROM users WHERE id = $1`, id.String()).Scan(&failures, &lockedUntil); err != nil {
		t.Fatal(err)
	}
	if failures != attempts || lockedUntil == nil || !lockedUntil.Equal(deadline) {
		t.Fatalf("concurrent failures: count=%d deadline=%v", failures, lockedUntil)
	}
	if err := repository.RecordFailedLogin(ctx, pool, id, 5, deadline.Add(-time.Minute), now); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT locked_until FROM users WHERE id = $1`, id.String()).Scan(&lockedUntil); err != nil {
		t.Fatal(err)
	}
	if lockedUntil == nil || !lockedUntil.Equal(deadline) {
		t.Fatalf("earlier concurrent deadline shortened lock: %v", lockedUntil)
	}
	if err := repository.RecordSuccessfulLogin(ctx, pool, id, now, nil); !errors.Is(err, ErrLoginStateChanged) {
		t.Fatalf("locked user successfully finalized login: %v", err)
	}
	if err := repository.RecordSuccessfulLogin(ctx, pool, id, deadline, nil); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT failed_login_count, locked_until FROM users WHERE id = $1`, id.String()).Scan(&failures, &lockedUntil); err != nil {
		t.Fatal(err)
	}
	if failures != 0 || lockedUntil != nil {
		t.Fatalf("successful login did not clear lock: count=%d deadline=%v", failures, lockedUntil)
	}
}
