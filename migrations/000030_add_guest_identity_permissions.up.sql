BEGIN;

INSERT INTO permissions (id, code, description)
VALUES
    ('1000000000000000000000000000002d', 'guest.identity.read', 'Read protected guest identity details and documents'),
    ('1000000000000000000000000000002e', 'guest.identity.manage', 'Create, modify, and delete protected guest identity records'),
    ('1000000000000000000000000000002f', 'guest.identity.export', 'Export protected guest identity data and compliance reports')
ON CONFLICT (code) DO NOTHING;

INSERT INTO scoped_roles (code, scope, name, description)
VALUES
    ('FRONT_OFFICE_MANAGER', 'PROPERTY', 'Front Office Manager', 'Manage front-office guest identity records at an assigned branch.'),
    ('COMPLIANCE_STAFF', 'PROPERTY', 'Compliance Staff', 'Review and export protected identity records for compliance at an assigned branch.')
ON CONFLICT (code) DO NOTHING;

ALTER TABLE property_memberships
    DROP CONSTRAINT property_memberships_role_scope_check;

ALTER TABLE property_memberships
    ADD CONSTRAINT property_memberships_role_scope_check
        CHECK (role IN (
            'BRANCH_MANAGER', 'FRONT_OFFICE_MANAGER', 'COMPLIANCE_STAFF',
            'RECEPTION_SUPERVISOR', 'RECEPTIONIST',
            'HOUSEKEEPING_SUPERVISOR', 'HOUSEKEEPER',
            'MAINTENANCE_SUPERVISOR', 'MAINTENANCE_STAFF', 'PROPERTY_STAFF'
        ));

INSERT INTO scoped_role_permissions (role_code, permission_id)
SELECT role_code, p.id
FROM (
    VALUES
        ('ORGANIZATION_OWNER', 'guest.identity.read'),
        ('ORGANIZATION_OWNER', 'guest.identity.manage'),
        ('ORGANIZATION_OWNER', 'guest.identity.export'),
        ('GROUP_ADMIN', 'guest.identity.read'),
        ('GROUP_ADMIN', 'guest.identity.manage'),
        ('GROUP_ADMIN', 'guest.identity.export'),
        ('BRANCH_MANAGER', 'guest.identity.read'),
        ('BRANCH_MANAGER', 'guest.identity.manage'),
        ('BRANCH_MANAGER', 'guest.identity.export'),
        ('FRONT_OFFICE_MANAGER', 'guest.identity.read'),
        ('FRONT_OFFICE_MANAGER', 'guest.identity.manage'),
        ('FRONT_OFFICE_MANAGER', 'guest.identity.export'),
        ('COMPLIANCE_STAFF', 'guest.identity.read'),
        ('COMPLIANCE_STAFF', 'guest.identity.export')
) AS role_permissions(role_code, permission_code)
JOIN permissions p ON p.code = role_permissions.permission_code
ON CONFLICT DO NOTHING;

CREATE INDEX property_memberships_identity_access_idx
    ON property_memberships (property_id, role, user_id)
    WHERE role IN ('FRONT_OFFICE_MANAGER', 'COMPLIANCE_STAFF');

COMMIT;
