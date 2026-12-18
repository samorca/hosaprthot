BEGIN;

INSERT INTO permissions (id, code, description)
VALUES (
    '10000000000000000000000000000035',
    'dashboard.read',
    'View role-appropriate operational dashboard summaries'
)
ON CONFLICT (code) DO NOTHING;

INSERT INTO scoped_role_permissions (role_code, permission_id)
SELECT roles.code, permissions.id
FROM scoped_roles roles
CROSS JOIN permissions
WHERE permissions.code = 'dashboard.read'
  AND roles.code IN (
      'ORGANIZATION_OWNER',
      'GROUP_ADMIN',
      'REGIONAL_MANAGER',
      'FINANCE_MANAGER',
      'OPERATIONS_MANAGER',
      'REPORTING_ANALYST',
      'BRANCH_MANAGER',
      'RECEPTION_SUPERVISOR',
      'RECEPTIONIST',
      'HOUSEKEEPING_SUPERVISOR',
      'HOUSEKEEPER',
      'MAINTENANCE_SUPERVISOR',
      'MAINTENANCE_STAFF',
      'PROPERTY_STAFF'
  )
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT roles.id, permissions.id
FROM roles
CROSS JOIN permissions
WHERE permissions.code = 'dashboard.read'
  AND lower(roles.name) IN (
      'administrator',
      'hotel manager',
      'receptionist',
      'housekeeping',
      'maintenance'
  )
ON CONFLICT DO NOTHING;

COMMIT;
