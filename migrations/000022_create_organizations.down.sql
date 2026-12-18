BEGIN;

DELETE FROM role_permissions
WHERE permission_id IN (
    SELECT id FROM permissions WHERE code = 'organization.create'
);

DELETE FROM permissions
WHERE code = 'organization.create';

DROP TABLE IF EXISTS organization_properties;
DROP TABLE IF EXISTS organization_memberships;
DROP TABLE IF EXISTS organizations;

COMMIT;
