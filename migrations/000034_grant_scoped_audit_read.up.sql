BEGIN;

INSERT INTO scoped_role_permissions (role_code, permission_id)
SELECT role_code, permissions.id
FROM (
    VALUES
        ('ORGANIZATION_OWNER'),
        ('GROUP_ADMIN'),
        ('REGIONAL_MANAGER'),
        ('OPERATIONS_MANAGER'),
        ('BRANCH_MANAGER'),
        ('RECEPTION_SUPERVISOR')
) AS roles(role_code)
CROSS JOIN permissions
WHERE permissions.code = 'audit.read'
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT roles.id, permissions.id
FROM roles
CROSS JOIN permissions
WHERE permissions.code = 'audit.read'
  AND lower(roles.name) = 'hotel manager'
ON CONFLICT DO NOTHING;

COMMIT;
