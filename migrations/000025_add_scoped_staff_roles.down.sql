BEGIN;

ALTER TABLE property_memberships
    DROP CONSTRAINT IF EXISTS property_memberships_role_scope_check,
    DROP CONSTRAINT IF EXISTS property_memberships_role_fk,
    DROP COLUMN IF EXISTS role;

ALTER TABLE organization_memberships
    DROP CONSTRAINT IF EXISTS organization_memberships_role_scope_check,
    DROP CONSTRAINT IF EXISTS organization_memberships_role_fk;

UPDATE organization_memberships
SET role = CASE role
    WHEN 'ORGANIZATION_OWNER' THEN 'OWNER'
    WHEN 'GROUP_ADMIN' THEN 'ADMIN'
    WHEN 'REGIONAL_MANAGER' THEN 'MANAGER'
    WHEN 'REPORTING_ANALYST' THEN 'ANALYST'
    WHEN 'FINANCE_MANAGER' THEN 'ANALYST'
    WHEN 'OPERATIONS_MANAGER' THEN 'MANAGER'
    ELSE role
END;

ALTER TABLE organization_memberships
    ADD CONSTRAINT organization_memberships_role_valid
        CHECK (role IN ('OWNER', 'ADMIN', 'MANAGER', 'ANALYST'));

DROP TABLE IF EXISTS scoped_role_permissions;
DROP TABLE IF EXISTS scoped_roles;

DELETE FROM permissions
WHERE code IN (
    'organization.read',
    'organization.manage',
    'organization.members.manage',
    'organization.owner.manage',
    'organization.properties.manage'
);

COMMIT;
