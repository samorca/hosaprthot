package properties

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

func TestBuildPropertyListWhereScopesToAccessibleProperties(t *testing.T) {
	const userID = "abcdef0123456789abcdef0123456789"
	filter := ListFilter{
		UserID: identifiers.ID(userID),
	}

	where, arguments := buildPropertyListWhere(filter)

	for _, expected := range []string{
		"property_memberships",
		"organization_memberships",
		"organization.create",
	} {
		if !strings.Contains(where, expected) {
			t.Errorf("where clause does not contain %q", expected)
		}
	}
	if len(arguments) != 1 || arguments[0] != userID {
		t.Fatalf("arguments = %#v, want the scoped user ID", arguments)
	}
}

func TestPropertyLocationSearchIntegration(t *testing.T) {
	url := os.Getenv("TEST_PROPERTY_SEARCH_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_PROPERTY_SEARCH_DATABASE_URL to an isolated test database")
	}
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)

	id, err := identifiers.New()
	if err != nil {
		t.Fatal(err)
	}
	_, err = tx.Exec(ctx, `
			INSERT INTO properties (id, name, slug, timezone, currency, public_visible,
				address_line1, address_line2, city, region, postal_code, country_code)
			VALUES ($1, $2, $2, 'UTC', 'ZAR', true, '27 Test Street', 'Suite % 10',
				'Johannesburg', 'Gauteng', '2197', 'ZA')`, id.String(), "test-"+id.String())
	if err != nil {
		t.Fatal(err)
	}
	for _, term := range []string{"test street", "suite %", "Johannesburg", "Gauteng", "2197", "ZA"} {
		t.Run(term, func(t *testing.T) {
			where, args := buildPropertyListWhere(ListFilter{Search: term, PublicOnly: true})
			rows, err := tx.Query(ctx, "SELECT id FROM properties "+where, args...)
			if err != nil {
				t.Fatal(err)
			}
			defer rows.Close()
			if !rows.Next() {
				t.Fatalf("no result for %q: %v", term, rows.Err())
			}
			var found string
			if err := rows.Scan(&found); err != nil || found != id.String() {
				t.Fatalf("search result = %q, %v", found, err)
			}
			if rows.Next() || rows.Err() != nil {
				t.Fatalf("unexpected additional results: %v", rows.Err())
			}
		})
	}
	where, args := buildPropertyListWhere(ListFilter{Search: "missing%", PublicOnly: true})
	var count int
	if err := tx.QueryRow(ctx, "SELECT count(*) FROM properties "+where, args...).Scan(&count); err != nil || count != 0 {
		t.Fatalf("literal wildcard search = %d, %v", count, err)
	}
}
