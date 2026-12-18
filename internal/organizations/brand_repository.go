package organizations

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/reporting"
)

func (r *PostgresRepository) ListBrands(
	ctx context.Context,
	db database.Querier,
	organizationID string,
) ([]Brand, error) {
	rows, err := db.Query(ctx, `
		SELECT `+brandColumns+`
		FROM brands b
		WHERE b.organization_id = $1
			AND b.deleted_at IS NULL
		ORDER BY b.name, b.id
	`, organizationID)
	if err != nil {
		return nil, fmt.Errorf("list organization brands: %w", err)
	}
	defer rows.Close()

	items := make([]Brand, 0)
	for rows.Next() {
		item, err := scanBrand(rows)
		if err != nil {
			return nil, fmt.Errorf("scan organization brand: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate organization brands: %w", err)
	}
	return items, nil
}

func (r *PostgresRepository) GetBrand(
	ctx context.Context,
	db database.Querier,
	organizationID string,
	brandID string,
) (*Brand, error) {
	item, err := scanBrand(db.QueryRow(
		ctx,
		`SELECT `+brandColumns+`
		 FROM brands b
		 WHERE b.organization_id = $1
		   AND b.id = $2
		   AND b.deleted_at IS NULL`,
		organizationID,
		brandID,
	))
	if err != nil {
		if database.IsNoRows(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("get organization brand: %w", err)
	}
	return &item, nil
}

func (r *PostgresRepository) CreateBrand(
	ctx context.Context,
	db database.Querier,
	organizationID string,
	input BrandInput,
	brandID string,
	now time.Time,
) error {
	standards, policies, config, err := encodeBrandData(input)
	if err != nil {
		return err
	}
	_, err = db.Exec(
		ctx,
		`
			INSERT INTO brands (
				id, organization_id, name, slug, description, logo_object_key,
				primary_color, standards, policies, configuration, status, created_at, updated_at
			)
			VALUES (
				$1, $2, $3, $4, NULLIF($5, ''), NULLIF($6, ''),
				NULLIF($7, ''), $8::jsonb, $9::jsonb, $10::jsonb, $11, $12, $12
			)
		`,
		brandID,
		organizationID,
		input.Name,
		input.Slug,
		input.Description,
		input.LogoObjectKey,
		input.PrimaryColor,
		standards,
		policies,
		config,
		input.Status,
		now,
	)
	if err != nil {
		if database.HasSQLState(err, database.SQLStateUniqueViolation) {
			return errBrandAlreadyExists
		}
		return fmt.Errorf("insert brand: %w", err)
	}
	return nil
}

func (r *PostgresRepository) UpdateBrand(
	ctx context.Context,
	db database.Querier,
	organizationID string,
	brandID string,
	input BrandInput,
	now time.Time,
) error {
	standards, policies, config, err := encodeBrandData(input)
	if err != nil {
		return err
	}
	tag, err := db.Exec(
		ctx,
		`
			UPDATE brands
			SET name = $3,
				slug = $4,
				description = NULLIF($5, ''),
				logo_object_key = NULLIF($6, ''),
				primary_color = NULLIF($7, ''),
				standards = $8::jsonb,
				policies = $9::jsonb,
				configuration = $10::jsonb,
				status = $11,
				updated_at = $12
			WHERE organization_id = $1
				AND id = $2
				AND deleted_at IS NULL
		`,
		organizationID,
		brandID,
		input.Name,
		input.Slug,
		input.Description,
		input.LogoObjectKey,
		input.PrimaryColor,
		standards,
		policies,
		config,
		input.Status,
		now,
	)
	if err != nil {
		if database.HasSQLState(err, database.SQLStateUniqueViolation) {
			return errBrandAlreadyExists
		}
		return fmt.Errorf("update brand: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errBrandNotFound
	}
	return nil
}

func (r *PostgresRepository) AssignPropertyToBrand(
	ctx context.Context,
	db database.Querier,
	organizationID string,
	brandID string,
	propertyID string,
) error {
	tag, err := db.Exec(
		ctx,
		`
			INSERT INTO brand_properties (brand_id, organization_id, property_id)
			SELECT b.id, b.organization_id, op.property_id
			FROM brands b
			JOIN organization_properties op
				ON op.organization_id = b.organization_id
			JOIN properties p
				ON p.id = op.property_id
			WHERE b.organization_id = $1
				AND b.id = $2
				AND b.status = 'ACTIVE'
				AND b.deleted_at IS NULL
				AND op.property_id = $3
				AND p.deleted_at IS NULL
		`,
		organizationID,
		brandID,
		propertyID,
	)
	if err != nil {
		if database.HasSQLState(err, database.SQLStateUniqueViolation) {
			return errBrandPropertyConflict
		}
		return fmt.Errorf("assign organization property to brand: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errBrandNotFound
	}
	return nil
}

func (r *PostgresRepository) UnassignPropertyFromBrand(
	ctx context.Context,
	db database.Querier,
	organizationID string,
	brandID string,
	propertyID string,
) (bool, error) {
	tag, err := db.Exec(
		ctx,
		`
			DELETE FROM brand_properties bp
			USING brands b
			WHERE bp.brand_id = b.id
				AND bp.organization_id = b.organization_id
				AND b.organization_id = $1
				AND b.id = $2
				AND bp.property_id = $3
		`,
		organizationID,
		brandID,
		propertyID,
	)
	if err != nil {
		return false, fmt.Errorf("remove property from brand: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

func (r *PostgresRepository) BrandReport(
	ctx context.Context,
	db database.Querier,
	organizationID string,
	brandID string,
	period reporting.Period,
) (BrandReport, error) {
	const query = `
		WITH scoped_properties AS (
			SELECT p.id, p.status
			FROM brand_properties bp
			JOIN brands b ON b.id = bp.brand_id
			JOIN organization_properties op
				ON op.property_id = bp.property_id
				AND op.organization_id = bp.organization_id
				AND bp.organization_id = b.organization_id
			JOIN properties p ON p.id = bp.property_id
			WHERE b.organization_id = $1
				AND b.id = $2
				AND b.deleted_at IS NULL
				AND p.deleted_at IS NULL
		)
		SELECT
			(SELECT name FROM brands WHERE organization_id = $1 AND id = $2 AND deleted_at IS NULL),
			(SELECT count(*) FROM scoped_properties),
			(SELECT count(*) FROM scoped_properties WHERE status = 'ACTIVE'),
			(SELECT count(*) FROM reservations r
				WHERE r.property_id IN (SELECT id FROM scoped_properties)
					AND r.created_at BETWEEN $3 AND $4
					AND r.deleted_at IS NULL),
			(SELECT count(*) FROM reservations r
				WHERE r.property_id IN (SELECT id FROM scoped_properties)
					AND r.created_at BETWEEN $3 AND $4
					AND r.status = 'PENDING'
					AND r.deleted_at IS NULL),
			(SELECT count(*) FROM reservations r
				WHERE r.property_id IN (SELECT id FROM scoped_properties)
					AND r.created_at BETWEEN $3 AND $4
					AND r.status = 'CONFIRMED'
					AND r.deleted_at IS NULL),
			(SELECT count(*) FROM reservations r
				WHERE r.property_id IN (SELECT id FROM scoped_properties)
					AND r.created_at BETWEEN $3 AND $4
					AND r.status = 'CANCELLED'
					AND r.deleted_at IS NULL),
			(SELECT count(*) FROM stays s
				WHERE s.property_id IN (SELECT id FROM scoped_properties)
					AND (
						s.created_at BETWEEN $3 AND $4
						OR s.actual_check_in BETWEEN $3 AND $4
						OR s.actual_check_out BETWEEN $3 AND $4
					)
					AND s.deleted_at IS NULL),
			(SELECT count(*) FROM stays s
				WHERE s.property_id IN (SELECT id FROM scoped_properties)
					AND s.actual_check_in BETWEEN $3 AND $4
					AND s.deleted_at IS NULL),
			(SELECT count(*) FROM stays s
				WHERE s.property_id IN (SELECT id FROM scoped_properties)
					AND s.actual_check_out BETWEEN $3 AND $4
					AND s.deleted_at IS NULL),
			(SELECT count(*) FROM stays s
				WHERE s.property_id IN (SELECT id FROM scoped_properties)
					AND s.actual_check_in BETWEEN $3 AND $4
					AND s.actual_check_out IS NULL
					AND s.deleted_at IS NULL),
			(SELECT count(*) FROM rooms r
				WHERE r.property_id IN (SELECT id FROM scoped_properties)
					AND r.status = 'ACTIVE'
					AND r.deleted_at IS NULL),
			(SELECT count(*) FROM rooms r
				WHERE r.property_id IN (SELECT id FROM scoped_properties)
					AND r.status = 'ACTIVE'
					AND r.operational_status = 'AVAILABLE'
					AND r.deleted_at IS NULL),
			(SELECT count(*) FROM rooms r
				WHERE r.property_id IN (SELECT id FROM scoped_properties)
					AND r.status = 'ACTIVE'
					AND r.operational_status = 'OCCUPIED'
					AND r.deleted_at IS NULL),
			(SELECT count(*) FROM rooms r
				WHERE r.property_id IN (SELECT id FROM scoped_properties)
					AND r.status = 'ACTIVE'
					AND r.operational_status = 'DIRTY'
					AND r.deleted_at IS NULL),
			(SELECT count(*) FROM rooms r
				WHERE r.property_id IN (SELECT id FROM scoped_properties)
					AND r.status = 'ACTIVE'
					AND r.operational_status = 'OUT_OF_ORDER'
					AND r.deleted_at IS NULL)
	`
	result := BrandReport{BrandID: brandID, Period: period}
	err := db.QueryRow(ctx, query, organizationID, brandID, period.From, period.To).Scan(
		&result.BrandName,
		&result.PropertyCount,
		&result.ActivePropertyCount,
		&result.Reservations.Total,
		&result.Reservations.Pending,
		&result.Reservations.Confirmed,
		&result.Reservations.Cancelled,
		&result.Stays.Total,
		&result.Stays.CheckedIn,
		&result.Stays.CheckedOut,
		&result.Stays.InHouse,
		&result.Rooms.Total,
		&result.Rooms.Available,
		&result.Rooms.Occupied,
		&result.Rooms.Dirty,
		&result.Rooms.OutOfOrder,
	)
	if err != nil {
		if database.IsNoRows(err) {
			return BrandReport{}, errBrandNotFound
		}
		return BrandReport{}, fmt.Errorf("query brand operational report: %w", err)
	}
	return result, nil
}

func (r *PostgresRepository) BrandFinancialReport(
	ctx context.Context,
	db database.Querier,
	organizationID string,
	brandID string,
	period reporting.Period,
) (BrandFinancialReport, error) {
	result := BrandFinancialReport{
		BrandID:  brandID,
		Period:   period,
		Invoices: make([]reporting.InvoiceSummary, 0),
	}
	err := db.QueryRow(
		ctx,
		`SELECT name FROM brands
		 WHERE organization_id = $1 AND id = $2 AND deleted_at IS NULL`,
		organizationID,
		brandID,
	).Scan(&result.BrandName)
	if err != nil {
		if database.IsNoRows(err) {
			return BrandFinancialReport{}, errBrandNotFound
		}
		return BrandFinancialReport{}, fmt.Errorf("get brand for financial report: %w", err)
	}

	rows, err := db.Query(
		ctx,
		`
			SELECT i.currency,
				COUNT(*)::bigint,
				COALESCE(SUM(i.total_minor), 0)::bigint,
				COALESCE(SUM(i.paid_minor), 0)::bigint,
				COALESCE(SUM(i.balance_minor), 0)::bigint
			FROM invoices i
			JOIN brand_properties bp ON bp.property_id = i.property_id
			JOIN brands b ON b.id = bp.brand_id
			JOIN properties p ON p.id = i.property_id AND p.deleted_at IS NULL
			JOIN organization_properties op
				ON op.property_id = bp.property_id
				AND op.organization_id = bp.organization_id
				AND bp.organization_id = b.organization_id
			WHERE b.organization_id = $1
				AND b.id = $2
				AND b.deleted_at IS NULL
				AND i.created_at BETWEEN $3 AND $4
				AND i.deleted_at IS NULL
				AND i.status <> 'VOID'
			GROUP BY i.currency
			ORDER BY i.currency
		`,
		organizationID,
		brandID,
		period.From,
		period.To,
	)
	if err != nil {
		return BrandFinancialReport{}, fmt.Errorf("query brand financial report: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item reporting.InvoiceSummary
		if err := rows.Scan(
			&item.Currency,
			&item.InvoiceCount,
			&item.InvoicedMinor,
			&item.PaidMinor,
			&item.OutstandingMinor,
		); err != nil {
			return BrandFinancialReport{}, fmt.Errorf("scan brand financial summary: %w", err)
		}
		result.Invoices = append(result.Invoices, item)
	}
	if err := rows.Err(); err != nil {
		return BrandFinancialReport{}, fmt.Errorf("iterate brand financial report: %w", err)
	}
	return result, nil
}

const brandColumns = `
	b.id,
	b.organization_id,
	b.name,
	b.slug,
	COALESCE(b.description, ''),
	COALESCE(b.logo_object_key, ''),
	COALESCE(b.primary_color, ''),
	b.standards,
	b.policies,
	b.configuration,
	b.status,
	(SELECT count(*) FROM brand_properties bp
		JOIN organization_properties op
			ON op.property_id = bp.property_id
			AND op.organization_id = bp.organization_id
			AND bp.organization_id = b.organization_id
		JOIN properties p ON p.id = bp.property_id
		WHERE bp.brand_id = b.id AND p.deleted_at IS NULL),
	b.created_at,
	b.updated_at
`

func scanBrand(row interface{ Scan(...any) error }) (Brand, error) {
	var item Brand
	var standardsJSON, policiesJSON, configurationJSON []byte
	err := row.Scan(
		&item.ID,
		&item.OrganizationID,
		&item.Name,
		&item.Slug,
		&item.Description,
		&item.LogoObjectKey,
		&item.PrimaryColor,
		&standardsJSON,
		&policiesJSON,
		&configurationJSON,
		&item.Status,
		&item.PropertyCount,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return Brand{}, err
	}
	if err := json.Unmarshal(standardsJSON, &item.Standards); err != nil {
		return Brand{}, fmt.Errorf("decode brand standards: %w", err)
	}
	if item.Standards == nil {
		item.Standards = []BrandStandard{}
	}
	if err := json.Unmarshal(policiesJSON, &item.Policies); err != nil {
		return Brand{}, fmt.Errorf("decode brand policies: %w", err)
	}
	if err := json.Unmarshal(configurationJSON, &item.Configuration); err != nil {
		return Brand{}, fmt.Errorf("decode brand configuration: %w", err)
	}
	return item, nil
}

func encodeBrandData(input BrandInput) (string, string, string, error) {
	standards, err := json.Marshal(input.Standards)
	if err != nil {
		return "", "", "", fmt.Errorf("encode brand standards: %w", err)
	}
	policies, err := json.Marshal(input.Policies)
	if err != nil {
		return "", "", "", fmt.Errorf("encode brand policies: %w", err)
	}
	config, err := json.Marshal(input.Configuration)
	if err != nil {
		return "", "", "", fmt.Errorf("encode brand configuration: %w", err)
	}
	return string(standards), string(policies), string(config), nil
}
