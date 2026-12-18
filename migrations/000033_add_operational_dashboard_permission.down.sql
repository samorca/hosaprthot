BEGIN;

DELETE FROM role_permissions
WHERE permission_id = (
    SELECT id FROM permissions WHERE code = 'dashboard.read'
);

DELETE FROM scoped_role_permissions
WHERE permission_id = (
    SELECT id FROM permissions WHERE code = 'dashboard.read'
);

DELETE FROM permissions
WHERE code = 'dashboard.read';

COMMIT;
