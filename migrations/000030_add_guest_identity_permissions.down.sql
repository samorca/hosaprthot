BEGIN;

DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM property_memberships
        WHERE role IN ('FRONT_OFFICE_MANAGER', 'COMPLIANCE_STAFF')
    ) THEN
        RAISE EXCEPTION 'remove FRONT_OFFICE_MANAGER and COMPLIANCE_STAFF memberships before rolling back guest identity roles';
    END IF;
END;
$$;

DROP INDEX IF EXISTS property_memberships_identity_access_idx;

DELETE FROM scoped_role_permissions
WHERE role_code IN ('FRONT_OFFICE_MANAGER', 'COMPLIANCE_STAFF')
   OR permission_id IN (
       SELECT id FROM permissions
       WHERE code IN ('guest.identity.read', 'guest.identity.manage', 'guest.identity.export')
   );

ALTER TABLE property_memberships
    DROP CONSTRAINT property_memberships_role_scope_check;

ALTER TABLE property_memberships
    ADD CONSTRAINT property_memberships_role_scope_check
        CHECK (role IN (
            'BRANCH_MANAGER', 'RECEPTION_SUPERVISOR', 'RECEPTIONIST',
            'HOUSEKEEPING_SUPERVISOR', 'HOUSEKEEPER',
            'MAINTENANCE_SUPERVISOR', 'MAINTENANCE_STAFF', 'PROPERTY_STAFF'
        ));

DELETE FROM scoped_roles
WHERE code IN ('FRONT_OFFICE_MANAGER', 'COMPLIANCE_STAFF');

DELETE FROM permissions
WHERE code IN ('guest.identity.read', 'guest.identity.manage', 'guest.identity.export');

COMMIT;
