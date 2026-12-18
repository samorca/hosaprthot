package migrations

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestSeededPermissionIDsAreUnique(t *testing.T) {
	files, err := filepath.Glob("*.up.sql")
	if err != nil {
		t.Fatal(err)
	}

	inserts := regexp.MustCompile(`(?is)INSERT\s+INTO\s+permissions\s*\(\s*id\s*,\s*code\s*,\s*description\s*\)\s*VALUES\s*(.*?)(?:ON\s+CONFLICT|;)`)
	values := regexp.MustCompile(`(?s)\(\s*'([0-9a-f]{32})'\s*,\s*'([^']+)'\s*,`)
	ids := make(map[string]string)
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, insert := range inserts.FindAllStringSubmatch(string(content), -1) {
			for _, value := range values.FindAllStringSubmatch(insert[1], -1) {
				if previous, ok := ids[value[1]]; ok && previous != value[2] {
					t.Errorf("%s: permission %q reuses ID %s assigned to %q", file, value[2], value[1], previous)
				}
				ids[value[1]] = value[2]
			}
		}
	}
	if len(ids) == 0 {
		t.Fatal("no seeded permission IDs found")
	}
}

func TestReceptionFinanceMigration(t *testing.T) {
	dsn := os.Getenv("GCIRH_MIGRATION_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set GCIRH_MIGRATION_TEST_DATABASE_URL to run PostgreSQL migration tests")
	}
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)

	_, err = conn.Exec(ctx, `
			CREATE TEMP TABLE permissions (id text PRIMARY KEY, code text UNIQUE);
			CREATE TEMP TABLE roles (id text PRIMARY KEY, name text);
			CREATE TEMP TABLE scoped_role_permissions (role_code text, permission_id text, UNIQUE (role_code, permission_id));
			CREATE TEMP TABLE role_permissions (role_id text, permission_id text, UNIQUE (role_id, permission_id));
			INSERT INTO permissions VALUES
				('p1', 'payment.read'), ('p2', 'payment.record'),
				('p3', 'invoice.read'), ('p4', 'invoice.issue'),
				('p5', 'payment.refund'), ('p6', 'reporting.financial.read'),
				('p7', 'reservation.read');
			INSERT INTO roles VALUES ('r1', 'Receptionist'), ('r2', 'Administrator');
			INSERT INTO scoped_role_permissions SELECT role_code, id
			FROM (VALUES ('RECEPTIONIST'), ('FINANCE_MANAGER')) AS r(role_code)
			CROSS JOIN permissions;
			INSERT INTO role_permissions SELECT role_id, id
			FROM (VALUES ('r1'), ('r2')) AS r(role_id)
			CROSS JOIN permissions;
		`)
	if err != nil {
		t.Fatal(err)
	}
	runMigration := func(path string) {
		t.Helper()
		sql, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := conn.Exec(ctx, string(sql)); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
	}
	assertCount := func(query string, want int) {
		t.Helper()
		var got int
		if err := conn.QueryRow(ctx, query).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s: got %d, want %d", query, got, want)
		}
	}
	runMigration("000038_restrict_reception_finance.up.sql")
	assertCount(`SELECT count(*) FROM scoped_role_permissions WHERE role_code = 'RECEPTIONIST'`, 1)
	assertCount(`SELECT count(*) FROM role_permissions WHERE role_id = 'r1'`, 1)
	assertCount(`SELECT count(*) FROM scoped_role_permissions WHERE role_code = 'FINANCE_MANAGER'`, 7)
	assertCount(`SELECT count(*) FROM role_permissions WHERE role_id = 'r2'`, 7)
	assertCount(`SELECT count(*) FROM role_permissions rp JOIN permissions p ON p.id = rp.permission_id WHERE rp.role_id = 'r1' AND p.code = 'reservation.read'`, 1)
	runMigration("000038_restrict_reception_finance.down.sql")
	assertCount(`SELECT count(*) FROM scoped_role_permissions WHERE role_code = 'RECEPTIONIST'`, 5)
	assertCount(`SELECT count(*) FROM role_permissions WHERE role_id = 'r1'`, 5)
}
