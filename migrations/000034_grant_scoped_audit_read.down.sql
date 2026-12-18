BEGIN;

DELETE FROM scoped_role_permissions
WHERE permission_id = (
    SELECT id FROM permissions WHERE code = 'audit.read'
)
AND role_code IN (
    'ORGANIZATION_OWNER',
    'GROUP_ADMIN',
    'REGIONAL_MANAGER',
    'OPERATIONS_MANAGER',
    'BRANCH_MANAGER',
    'RECEPTION_SUPERVISOR'
);

DELETE FROM role_permissions
WHERE permission_id = (
    SELECT id FROM permissions WHERE code = 'audit.read'
)
AND role_id IN (
    SELECT id FROM roles
    WHERE lower(name) = 'hotel manager'
);

COMMIT;
