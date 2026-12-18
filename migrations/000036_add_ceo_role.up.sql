BEGIN;

INSERT INTO scoped_roles (code, scope, name, description)
VALUES (
    'CEO',
    'ORGANIZATION',
    'Chief Executive Officer',
    'View organization-wide operational reporting without changing hotel operations.'
)
ON CONFLICT (code) DO NOTHING;

INSERT INTO permissions (id, code, description)
VALUES (
    '10000000000000000000000000000036',
    'housekeeping.team.read',
    'View property-wide housekeeping task lists'
)
ON CONFLICT (code) DO NOTHING;

ALTER TABLE organization_memberships
    DROP CONSTRAINT organization_memberships_role_scope_check;

ALTER TABLE organization_memberships
    ADD CONSTRAINT organization_memberships_role_scope_check
        CHECK (role IN (
            'ORGANIZATION_OWNER', 'GROUP_ADMIN', 'REGIONAL_MANAGER',
            'FINANCE_MANAGER', 'OPERATIONS_MANAGER', 'REPORTING_ANALYST',
            'CEO'
        ));

INSERT INTO scoped_role_permissions (role_code, permission_id)
SELECT 'CEO', permissions.id
FROM permissions
WHERE permissions.code IN (
    'organization.read',
    'property.read',
    'room.read',
    'report.read',
    'dashboard.read'
)
ON CONFLICT DO NOTHING;

INSERT INTO scoped_role_permissions (role_code, permission_id)
SELECT role_code, permissions.id
FROM (
    VALUES
        ('ORGANIZATION_OWNER'),
        ('GROUP_ADMIN'),
        ('REGIONAL_MANAGER'),
        ('OPERATIONS_MANAGER'),
        ('BRANCH_MANAGER'),
        ('RECEPTION_SUPERVISOR'),
        ('RECEPTIONIST'),
        ('HOUSEKEEPING_SUPERVISOR')
) AS roles(role_code)
CROSS JOIN permissions
WHERE permissions.code = 'housekeeping.team.read'
ON CONFLICT DO NOTHING;

INSERT INTO scoped_role_permissions (role_code, permission_id)
SELECT 'ORGANIZATION_OWNER', permissions.id
FROM permissions
WHERE permissions.code = 'notifications.read'
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT roles.id, permissions.id
FROM roles
CROSS JOIN permissions
WHERE lower(roles.name) IN ('administrator', 'hotel manager', 'receptionist')
  AND permissions.code = 'housekeeping.team.read'
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT roles.id, permissions.id
FROM roles
CROSS JOIN permissions
WHERE lower(roles.name) = 'administrator'
  AND permissions.code IN (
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
ON CONFLICT DO NOTHING;

COMMIT;
