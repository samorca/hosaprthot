package organizations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/samorca/gcirh/internal/configuration"
	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

type Repository interface {
	Create(context.Context, database.Querier, *Organization) error
	AddMember(context.Context, database.Querier, string, string, Role) error
	ListForUser(context.Context, database.Querier, string) ([]Organization, error)
	Get(context.Context, database.Querier, string) (*Organization, error)
	Update(context.Context, database.Querier, string, OrganizationInput, time.Time) error
	ListProperties(context.Context, database.Querier, string, pagination.Params) ([]PropertySummary, int64, error)
	ListMembers(context.Context, database.Querier, string) ([]Member, error)
	ListPropertyMembers(context.Context, database.Querier, string, string) ([]Member, error)
	AddPropertyMember(context.Context, database.Querier, string, string, string, Role) error
	RemovePropertyMember(context.Context, database.Querier, string, string, string) (bool, error)
	SetPropertyMemberRole(context.Context, database.Querier, string, string, string, Role) (bool, error)
	SetMemberRole(context.Context, database.Querier, string, string, Role) (bool, error)
	RemoveMember(context.Context, database.Querier, string, string) (bool, error)
	LinkProperty(context.Context, database.Querier, string, string) error
	UnlinkProperty(context.Context, database.Querier, string, string) (bool, error)
	ClearPropertyMembers(context.Context, database.Querier, string) error
}

var (
	errOrganizationAlreadyExists       = errors.New("organization name or slug already exists")
	errOrganizationMemberAlreadyExists = errors.New("user is already a member of this organization")
	errActiveUserNotFound              = errors.New("active user not found")
	errPropertyAlreadyOwned            = errors.New("property already belongs to an organization")
	errOrganizationPropertyNotFound    = errors.New("organization or property not found")
	errPropertyMemberNotFound          = errors.New("property or organization member not found")
)

type PostgresRepository struct{}

func NewPostgresRepository() *PostgresRepository {
	return &PostgresRepository{}
}

func (r *PostgresRepository) Create(
	ctx context.Context,
	db database.Querier,
	organization *Organization,
) error {
	configJSON, err := json.Marshal(organization.Configuration)
	if err != nil {
		return fmt.Errorf("encode organization configuration: %w", err)
	}
	const query = `
		INSERT INTO organizations (
			id, name, slug, legal_name, description, contact_email,
			contact_phone, website_url, logo_object_key, default_timezone,
			default_currency, default_locale, default_check_in_time,
			default_check_out_time, primary_color, configuration
		)
		VALUES (
			$1, $2, $3, NULLIF($4, ''), NULLIF($5, ''),
			NULLIF($6, '')::citext, NULLIF($7, ''), NULLIF($8, ''),
			NULLIF($9, ''), NULLIF($10, ''), NULLIF($11, ''),
			NULLIF($12, ''), NULLIF($13, '')::time,
			NULLIF($14, '')::time, NULLIF($15, ''), $16::jsonb
		)
	`
	_, err = db.Exec(
		ctx,
		query,
		organization.ID,
		organization.Name,
		organization.Slug,
		organization.LegalName,
		organization.Description,
		organization.ContactEmail,
		organization.ContactPhone,
		organization.WebsiteURL,
		organization.LogoObjectKey,
		organization.DefaultTimezone,
		organization.DefaultCurrency,
		organization.DefaultLocale,
		organization.DefaultCheckInTime,
		organization.DefaultCheckOutTime,
		organization.PrimaryColor,
		string(configJSON),
	)
	if err != nil {
		if database.HasSQLState(err, database.SQLStateUniqueViolation) {
			return errOrganizationAlreadyExists
		}
		return fmt.Errorf("insert organization: %w", err)
	}
	return nil
}

func (r *PostgresRepository) AddMember(
	ctx context.Context,
	db database.Querier,
	organizationID string,
	userID string,
	role Role,
) error {
	tag, err := db.Exec(
		ctx,
		`
			INSERT INTO organization_memberships (
				organization_id, user_id, role
			)
			SELECT $1, u.id, $3
			FROM users u
			WHERE (u.id = $2 OR lower(u.email::text) = lower($2))
				AND u.deleted_at IS NULL
				AND u.status IN ('ACTIVE', 'INVITED')
		`,
		organizationID,
		userID,
		role,
	)
	if err != nil {
		if database.HasSQLState(err, database.SQLStateUniqueViolation) {
			return errOrganizationMemberAlreadyExists
		}
		return fmt.Errorf("insert organization member: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errActiveUserNotFound
	}
	return nil
}

func (r *PostgresRepository) ListForUser(
	ctx context.Context,
	db database.Querier,
	userID string,
) ([]Organization, error) {
	rows, err := db.Query(
		ctx,
		`
			SELECT `+organizationColumns+`
			FROM organizations o
			LEFT JOIN organization_memberships om
				ON om.organization_id = o.id AND om.user_id = $1
			WHERE (
				om.user_id = $1
				OR EXISTS (
					SELECT 1
					FROM user_roles ur
					JOIN role_permissions rp ON rp.role_id = ur.role_id
					JOIN permissions p ON p.id = rp.permission_id
					WHERE ur.user_id = $1 AND p.code = 'organization.create'
				)
			)
				AND o.deleted_at IS NULL
			ORDER BY o.name, o.id
		`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list organizations for user: %w", err)
	}
	defer rows.Close()

	items := make([]Organization, 0)
	for rows.Next() {
		organization, err := scanOrganization(rows)
		if err != nil {
			return nil, fmt.Errorf("scan organization: %w", err)
		}
		items = append(items, organization)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate organizations: %w", err)
	}
	return items, nil
}

func (r *PostgresRepository) Get(
	ctx context.Context,
	db database.Querier,
	id string,
) (*Organization, error) {
	organization, err := scanOrganization(db.QueryRow(
		ctx,
		`SELECT `+organizationColumns+` FROM organizations o WHERE o.id = $1 AND o.deleted_at IS NULL`,
		id,
	))
	if err != nil {
		if database.IsNoRows(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("get organization: %w", err)
	}
	return &organization, nil
}

func (r *PostgresRepository) Update(
	ctx context.Context,
	db database.Querier,
	id string,
	input OrganizationInput,
	updatedAt time.Time,
) error {
	configJSON, err := json.Marshal(input.Configuration)
	if err != nil {
		return fmt.Errorf("encode organization configuration: %w", err)
	}
	_, err = db.Exec(
		ctx,
		`
			UPDATE organizations
			SET name = $2,
				slug = $3,
				legal_name = NULLIF($4, ''),
				description = NULLIF($5, ''),
				contact_email = NULLIF($6, '')::citext,
				contact_phone = NULLIF($7, ''),
				website_url = NULLIF($8, ''),
				logo_object_key = NULLIF($9, ''),
				default_timezone = NULLIF($10, ''),
				default_currency = NULLIF($11, ''),
				default_locale = NULLIF($12, ''),
				default_check_in_time = NULLIF($13, '')::time,
				default_check_out_time = NULLIF($14, '')::time,
				primary_color = NULLIF($15, ''),
				configuration = $16::jsonb,
				updated_at = $17
			WHERE id = $1
				AND deleted_at IS NULL
		`,
		id,
		input.Name,
		input.Slug,
		input.LegalName,
		input.Description,
		input.ContactEmail,
		input.ContactPhone,
		input.WebsiteURL,
		input.LogoObjectKey,
		input.DefaultTimezone,
		input.DefaultCurrency,
		input.DefaultLocale,
		input.DefaultCheckInTime,
		input.DefaultCheckOutTime,
		input.PrimaryColor,
		string(configJSON),
		updatedAt,
	)
	if err != nil {
		if database.HasSQLState(err, database.SQLStateUniqueViolation) {
			return errOrganizationAlreadyExists
		}
		return fmt.Errorf("update organization: %w", err)
	}
	return nil
}

func (r *PostgresRepository) ListProperties(
	ctx context.Context,
	db database.Querier,
	organizationID string,
	page pagination.Params,
) ([]PropertySummary, int64, error) {
	var total int64
	if err := db.QueryRow(
		ctx,
		`
			SELECT count(*)
			FROM organization_properties op
			JOIN properties p ON p.id = op.property_id
			WHERE op.organization_id = $1
				AND p.deleted_at IS NULL
		`,
		organizationID,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count organization properties: %w", err)
	}

	rows, err := db.Query(
		ctx,
		`
			SELECT p.id, p.name, p.slug, p.status,
				COALESCE(p.city, ''), COALESCE(p.country_code, ''),
				COALESCE(b.id, ''), COALESCE(b.name, ''),
				p.timezone, p.currency, p.created_at
			FROM organization_properties op
			JOIN properties p ON p.id = op.property_id
			LEFT JOIN brand_properties bp ON bp.property_id = p.id
			LEFT JOIN brands b ON b.id = bp.brand_id
				AND b.organization_id = op.organization_id
				AND b.deleted_at IS NULL
			WHERE op.organization_id = $1
				AND p.deleted_at IS NULL
			ORDER BY p.name, p.id
			LIMIT $2 OFFSET $3
		`,
		organizationID,
		page.Limit(),
		page.Offset(),
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list organization properties: %w", err)
	}
	defer rows.Close()

	items := make([]PropertySummary, 0)
	for rows.Next() {
		var item PropertySummary
		if err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.Slug,
			&item.Status,
			&item.City,
			&item.CountryCode,
			&item.BrandID,
			&item.BrandName,
			&item.Timezone,
			&item.Currency,
			&item.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan organization property: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate organization properties: %w", err)
	}
	return items, total, nil
}

func (r *PostgresRepository) ListMembers(
	ctx context.Context,
	db database.Querier,
	organizationID string,
) ([]Member, error) {
	rows, err := db.Query(
		ctx,
		`
			SELECT u.id, u.email::text, u.first_name, u.last_name,
				om.role, om.created_at
			FROM organization_memberships om
			JOIN users u ON u.id = om.user_id
			WHERE om.organization_id = $1
				AND u.deleted_at IS NULL
			ORDER BY u.last_name, u.first_name, u.id
		`,
		organizationID,
	)
	if err != nil {
		return nil, fmt.Errorf("list organization members: %w", err)
	}
	defer rows.Close()

	items := make([]Member, 0)
	for rows.Next() {
		var item Member
		if err := rows.Scan(
			&item.UserID,
			&item.Email,
			&item.FirstName,
			&item.LastName,
			&item.Role,
			&item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan organization member: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate organization members: %w", err)
	}
	return items, nil
}

func (r *PostgresRepository) ListPropertyMembers(
	ctx context.Context,
	db database.Querier,
	organizationID string,
	propertyID string,
) ([]Member, error) {
	rows, err := db.Query(
		ctx,
		`
			SELECT u.id, u.email::text, u.first_name, u.last_name,
				pm.role, pm.created_at
			FROM property_memberships pm
			JOIN organization_properties op
				ON op.property_id = pm.property_id
			JOIN users u ON u.id = pm.user_id
			WHERE op.organization_id = $1
				AND op.property_id = $2
				AND u.deleted_at IS NULL
			ORDER BY u.last_name, u.first_name, u.id
		`,
		organizationID,
		propertyID,
	)
	if err != nil {
		return nil, fmt.Errorf("list property members: %w", err)
	}
	defer rows.Close()

	items := make([]Member, 0)
	for rows.Next() {
		var item Member
		if err := rows.Scan(
			&item.UserID,
			&item.Email,
			&item.FirstName,
			&item.LastName,
			&item.Role,
			&item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan property member: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate property members: %w", err)
	}
	return items, nil
}

func (r *PostgresRepository) AddPropertyMember(
	ctx context.Context,
	db database.Querier,
	organizationID string,
	propertyID string,
	userID string,
	role Role,
) error {
	_, err := db.Exec(
		ctx,
		`
			INSERT INTO property_memberships (user_id, property_id, role)
			SELECT om.user_id, op.property_id, $4
			FROM organization_properties op
			JOIN organization_memberships om
				ON om.organization_id = op.organization_id
				AND om.user_id = $3
			JOIN users u ON u.id = om.user_id
			WHERE op.organization_id = $1
				AND op.property_id = $2
				AND u.deleted_at IS NULL
				AND u.status = 'ACTIVE'
			ON CONFLICT (user_id, property_id)
			DO UPDATE SET role = EXCLUDED.role, updated_at = now()
		`,
		organizationID,
		propertyID,
		userID,
		role,
	)
	if err != nil {
		return fmt.Errorf("add property member: %w", err)
	}
	var exists bool
	if err := db.QueryRow(
		ctx,
		`
			SELECT EXISTS (
				SELECT 1
				FROM property_memberships pm
				JOIN organization_properties op
					ON op.organization_id = $1
					AND op.property_id = $2
				JOIN organization_memberships om
					ON om.organization_id = op.organization_id
					AND om.user_id = pm.user_id
				WHERE pm.user_id = $3
					AND pm.property_id = op.property_id
			)
		`,
		organizationID,
		propertyID,
		userID,
	).Scan(&exists); err != nil {
		return fmt.Errorf("verify property member: %w", err)
	}
	if !exists {
		return errPropertyMemberNotFound
	}
	return nil
}

func (r *PostgresRepository) SetPropertyMemberRole(
	ctx context.Context,
	db database.Querier,
	organizationID string,
	propertyID string,
	userID string,
	role Role,
) (bool, error) {
	tag, err := db.Exec(
		ctx,
		`
			UPDATE property_memberships pm
			SET role = $4
			FROM organization_properties op
			WHERE op.organization_id = $1
				AND op.property_id = $2
				AND pm.property_id = op.property_id
				AND pm.user_id = $3
		`,
		organizationID,
		propertyID,
		userID,
		role,
	)
	if err != nil {
		return false, fmt.Errorf("update property member role: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

func (r *PostgresRepository) RemovePropertyMember(
	ctx context.Context,
	db database.Querier,
	organizationID string,
	propertyID string,
	userID string,
) (bool, error) {
	tag, err := db.Exec(
		ctx,
		`
			DELETE FROM property_memberships pm
			WHERE pm.property_id = $2
				AND pm.user_id = $3
				AND EXISTS (
					SELECT 1
					FROM organization_properties op
					WHERE op.organization_id = $1
						AND op.property_id = pm.property_id
				)
		`,
		organizationID,
		propertyID,
		userID,
	)
	if err != nil {
		return false, fmt.Errorf("remove property member: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

func (r *PostgresRepository) SetMemberRole(
	ctx context.Context,
	db database.Querier,
	organizationID string,
	userID string,
	role Role,
) (bool, error) {
	tag, err := db.Exec(
		ctx,
		`
			UPDATE organization_memberships
			SET role = $3, updated_at = now()
			WHERE organization_id = $1 AND user_id = $2
				AND (
					role <> 'ORGANIZATION_OWNER'
					OR $3 = 'ORGANIZATION_OWNER'
					OR (SELECT count(*) FROM organization_memberships
						WHERE organization_id = $1 AND role = 'ORGANIZATION_OWNER') > 1
				)
		`,
		organizationID,
		userID,
		role,
	)
	if err != nil {
		return false, fmt.Errorf("update organization member role: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

func (r *PostgresRepository) RemoveMember(
	ctx context.Context,
	db database.Querier,
	organizationID string,
	userID string,
) (bool, error) {
	var removed bool
	err := db.QueryRow(
		ctx,
		`
			WITH removed AS (
				DELETE FROM organization_memberships
				WHERE organization_id = $1 AND user_id = $2
					AND (
						role <> 'ORGANIZATION_OWNER'
						OR (SELECT count(*) FROM organization_memberships
							WHERE organization_id = $1 AND role = 'ORGANIZATION_OWNER') > 1
					)
				RETURNING user_id
			),
			revoked AS (
				DELETE FROM property_memberships pm
				USING organization_properties op, removed r
				WHERE op.organization_id = $1
					AND op.property_id = pm.property_id
					AND pm.user_id = r.user_id
				RETURNING pm.user_id
			)
			SELECT EXISTS (SELECT 1 FROM removed)
				AND (SELECT count(*) FROM revoked) >= 0
		`,
		organizationID,
		userID,
	).Scan(&removed)
	if err != nil {
		return false, fmt.Errorf("remove organization member: %w", err)
	}
	return removed, nil
}

func (r *PostgresRepository) LinkProperty(
	ctx context.Context,
	db database.Querier,
	organizationID string,
	propertyID string,
) error {
	tag, err := db.Exec(
		ctx,
		`
			INSERT INTO organization_properties (organization_id, property_id)
			SELECT $1, p.id
			FROM properties p
			WHERE p.id = $2 AND p.deleted_at IS NULL
		`,
		organizationID,
		propertyID,
	)
	if err != nil {
		if database.HasSQLState(err, database.SQLStateUniqueViolation) {
			return errPropertyAlreadyOwned
		}
		if database.HasSQLState(err, database.SQLStateForeignKeyViolation) {
			return errOrganizationPropertyNotFound
		}
		return fmt.Errorf("link property to organization: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errOrganizationPropertyNotFound
	}
	return nil
}

func (r *PostgresRepository) UnlinkProperty(
	ctx context.Context,
	db database.Querier,
	organizationID string,
	propertyID string,
) (bool, error) {
	tag, err := db.Exec(
		ctx,
		`DELETE FROM organization_properties WHERE organization_id = $1 AND property_id = $2`,
		organizationID,
		propertyID,
	)
	if err != nil {
		return false, fmt.Errorf("unlink property from organization: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

func (r *PostgresRepository) ClearPropertyMembers(
	ctx context.Context,
	db database.Querier,
	propertyID string,
) error {
	_, err := db.Exec(
		ctx,
		`DELETE FROM property_memberships WHERE property_id = $1`,
		propertyID,
	)
	if err != nil {
		return fmt.Errorf("clear property memberships: %w", err)
	}
	return nil
}

const organizationColumns = `
	o.id,
	o.name,
	o.slug,
	COALESCE(o.legal_name, ''),
	COALESCE(o.description, ''),
	COALESCE(o.contact_email::text, ''),
	COALESCE(o.contact_phone, ''),
	COALESCE(o.website_url, ''),
	COALESCE(o.logo_object_key, ''),
	COALESCE(o.default_timezone, ''),
	COALESCE(o.default_currency, ''),
	COALESCE(o.default_locale, ''),
	COALESCE(o.default_check_in_time::text, ''),
	COALESCE(o.default_check_out_time::text, ''),
	COALESCE(o.primary_color, ''),
	o.configuration,
	o.status,
	(SELECT count(*) FROM organization_properties op
		JOIN properties p ON p.id = op.property_id
		WHERE op.organization_id = o.id AND p.deleted_at IS NULL),
	(SELECT count(*) FROM organization_properties op
		JOIN properties p ON p.id = op.property_id
		WHERE op.organization_id = o.id AND p.status = 'ACTIVE'
			AND p.deactivated_at IS NULL AND p.deleted_at IS NULL),
	(SELECT count(*) FROM organization_memberships om
		JOIN users u ON u.id = om.user_id
		WHERE om.organization_id = o.id AND u.deleted_at IS NULL),
	o.created_at,
	o.updated_at
`

func scanOrganization(row interface{ Scan(...any) error }) (Organization, error) {
	var item Organization
	var configJSON []byte
	err := row.Scan(
		&item.ID,
		&item.Name,
		&item.Slug,
		&item.LegalName,
		&item.Description,
		&item.ContactEmail,
		&item.ContactPhone,
		&item.WebsiteURL,
		&item.LogoObjectKey,
		&item.DefaultTimezone,
		&item.DefaultCurrency,
		&item.DefaultLocale,
		&item.DefaultCheckInTime,
		&item.DefaultCheckOutTime,
		&item.PrimaryColor,
		&configJSON,
		&item.Status,
		&item.PropertyCount,
		&item.ActivePropertyCount,
		&item.MemberCount,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err == nil {
		err = json.Unmarshal(configJSON, &item.Configuration)
	}
	return item, err
}

func normalizeInput(input OrganizationInput) OrganizationInput {
	input.Name = strings.TrimSpace(input.Name)
	input.Slug = strings.TrimSpace(strings.ToLower(input.Slug))
	input.LegalName = strings.TrimSpace(input.LegalName)
	input.Description = strings.TrimSpace(input.Description)
	input.ContactEmail = strings.TrimSpace(strings.ToLower(input.ContactEmail))
	input.ContactPhone = strings.TrimSpace(input.ContactPhone)
	input.WebsiteURL = strings.TrimSpace(input.WebsiteURL)
	input.LogoObjectKey = strings.TrimSpace(input.LogoObjectKey)
	input.DefaultTimezone = strings.TrimSpace(input.DefaultTimezone)
	input.DefaultCurrency = strings.TrimSpace(strings.ToUpper(input.DefaultCurrency))
	input.DefaultLocale = strings.TrimSpace(input.DefaultLocale)
	input.DefaultCheckInTime = strings.TrimSpace(input.DefaultCheckInTime)
	input.DefaultCheckOutTime = strings.TrimSpace(input.DefaultCheckOutTime)
	input.PrimaryColor = strings.TrimSpace(input.PrimaryColor)
	input.Configuration = configuration.Normalize(input.Configuration)
	return input
}

func newOrganizationID() (string, error) {
	id, err := identifiers.New()
	if err != nil {
		return "", err
	}
	return id.String(), nil
}
