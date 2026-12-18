BEGIN;

UPDATE organization_memberships
SET role = 'REPORTING_ANALYST'
WHERE role = 'CEO';

ALTER TABLE organization_memberships
    DROP CONSTRAINT organization_memberships_role_scope_check;

ALTER TABLE organization_memberships
    ADD CONSTRAINT organization_memberships_role_scope_check
        CHECK (role IN (
            'ORGANIZATION_OWNER', 'GROUP_ADMIN', 'REGIONAL_MANAGER',
            'FINANCE_MANAGER', 'OPERATIONS_MANAGER', 'REPORTING_ANALYST'
        ));

DELETE FROM scoped_role_permissions
WHERE role_code = 'CEO';

DELETE FROM scoped_role_permissions
WHERE role_code = 'ORGANIZATION_OWNER'
  AND permission_id IN (
      SELECT id FROM permissions WHERE code = 'notifications.read'
  );

DELETE FROM role_permissions
WHERE permission_id IN (
    SELECT id
    FROM permissions
    WHERE code IN (
        'organization.read',
        'organization.manage',
        'organization.members.manage',
        'organization.owner.manage',
        'organization.properties.manage',
        'housekeeping.team.read',
        'staff.profile.read',
        'staff.profile.manage',
        'website.images.manage'
    )
)
AND role_id IN (
    SELECT id FROM roles WHERE lower(name) = 'administrator'
);

DELETE FROM scoped_role_permissions
WHERE permission_id IN (
    SELECT id FROM permissions WHERE code = 'housekeeping.team.read'
);

DELETE FROM role_permissions
WHERE permission_id IN (
    SELECT id FROM permissions WHERE code = 'housekeeping.team.read'
)
AND role_id IN (
    SELECT id FROM roles
    WHERE lower(name) IN ('administrator', 'hotel manager', 'receptionist')
);

DELETE FROM permissions
WHERE code = 'housekeeping.team.read';

DELETE FROM scoped_roles
WHERE code = 'CEO';

COMMIT;
