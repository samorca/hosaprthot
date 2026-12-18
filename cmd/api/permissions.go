package main

import (
	"context"
	"fmt"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

type postgresPermissionChecker struct {
	db database.Querier
}

func (c postgresPermissionChecker) HasPermission(
	ctx context.Context,
	userID identifiers.ID,
	permission string,
) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1
			FROM user_roles ur
			JOIN role_permissions rp
				ON rp.role_id = ur.role_id
			JOIN permissions p
				ON p.id = rp.permission_id
			WHERE ur.user_id = $1
				AND p.code = $2
		)
	`

	var allowed bool
	if err := c.db.QueryRow(
		ctx,
		query,
		userID.String(),
		permission,
	).Scan(&allowed); err != nil {
		return false, fmt.Errorf("query user permission: %w", err)
	}

	return allowed, nil
}

func (c postgresPermissionChecker) HasPropertyAccess(
	ctx context.Context,
	userID identifiers.ID,
	propertyID identifiers.ID,
) (bool, error) {
	return c.HasPropertyPermission(ctx, userID, propertyID, "property.read")
}

func (c postgresPermissionChecker) HasPropertyPermission(
	ctx context.Context,
	userID identifiers.ID,
	propertyID identifiers.ID,
	permission string,
) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1
			FROM properties p
			WHERE p.id = $2
				AND p.deleted_at IS NULL
				AND p.deactivated_at IS NULL
				AND (
					EXISTS (
						SELECT 1
						FROM property_memberships pm
						JOIN scoped_role_permissions srp
							ON srp.role_code = pm.role
						JOIN permissions perm ON perm.id = srp.permission_id
						WHERE pm.user_id = $1
							AND pm.property_id = p.id
							AND p.status = 'ACTIVE'
							AND perm.code = $3
					)
					OR EXISTS (
						SELECT 1
						FROM organization_properties op
						JOIN organizations o ON o.id = op.organization_id
						JOIN organization_memberships om
							ON om.organization_id = op.organization_id
						JOIN scoped_role_permissions srp
							ON srp.role_code = om.role
						JOIN permissions perm ON perm.id = srp.permission_id
						WHERE op.property_id = p.id
							AND om.user_id = $1
							AND o.status = 'ACTIVE'
							AND o.deactivated_at IS NULL
							AND o.deleted_at IS NULL
							AND perm.code = $3
					)
					OR EXISTS (
						SELECT 1
						FROM user_roles ur
						JOIN role_permissions rp ON rp.role_id = ur.role_id
						JOIN permissions perm ON perm.id = rp.permission_id
						WHERE ur.user_id = $1
							AND perm.code = 'organization.create'
					)
				)
		)
	`

	var allowed bool
	if err := c.db.QueryRow(
		ctx,
		query,
		userID.String(),
		propertyID.String(),
		permission,
	).Scan(&allowed); err != nil {
		return false, fmt.Errorf("query property permission: %w", err)
	}
	return allowed, nil
}

func (c postgresPermissionChecker) HasOrganizationPermission(
	ctx context.Context,
	userID identifiers.ID,
	organizationID identifiers.ID,
	permission string,
) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1
			FROM organization_memberships om
			JOIN organizations o ON o.id = om.organization_id
			JOIN scoped_role_permissions srp ON srp.role_code = om.role
			JOIN permissions p ON p.id = srp.permission_id
			WHERE om.organization_id = $2
				AND om.user_id = $1
				AND p.code = $3
				AND o.status = 'ACTIVE'
				AND o.deactivated_at IS NULL
				AND o.deleted_at IS NULL
		)
		OR (
			$3 IN ('staff.profile.read', 'staff.profile.sensitive.read', 'website.images.manage')
			AND EXISTS (
				SELECT 1
				FROM organization_properties op
				JOIN organizations o ON o.id = op.organization_id
				JOIN property_memberships pm ON pm.property_id = op.property_id
				JOIN scoped_role_permissions srp ON srp.role_code = pm.role
				JOIN permissions p ON p.id = srp.permission_id
				WHERE op.organization_id = $2
					AND pm.user_id = $1
					AND p.code = $3
					AND o.status = 'ACTIVE'
					AND o.deactivated_at IS NULL
					AND o.deleted_at IS NULL
					AND ($3 != 'website.images.manage' OR EXISTS (
						SELECT 1 FROM properties property WHERE property.id = op.property_id
						AND property.status = 'ACTIVE'
						AND property.deleted_at IS NULL
						AND property.deactivated_at IS NULL
					))
			)
		)
	`

	var allowed bool
	if err := c.db.QueryRow(
		ctx,
		query,
		userID.String(),
		organizationID.String(),
		permission,
	).Scan(&allowed); err != nil {
		return false, fmt.Errorf("query organization permission: %w", err)
	}
	return allowed, nil
}
