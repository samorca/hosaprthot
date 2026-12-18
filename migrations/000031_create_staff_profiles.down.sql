BEGIN;

DROP TABLE IF EXISTS staff_profile_documents;
DROP TABLE IF EXISTS staff_profiles;

DELETE FROM scoped_role_permissions
WHERE permission_id IN (
    SELECT id FROM permissions
    WHERE code IN (
        'staff.profile.read',
        'staff.profile.manage',
        'staff.profile.sensitive.read'
    )
);

DELETE FROM permissions
WHERE code IN (
    'staff.profile.read',
    'staff.profile.manage',
    'staff.profile.sensitive.read'
);

COMMIT;
