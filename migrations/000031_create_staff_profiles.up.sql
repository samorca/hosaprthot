BEGIN;

INSERT INTO permissions (id, code, description)
VALUES
    ('10000000000000000000000000000031', 'staff.profile.read', 'View staff profiles and organization directory'),
    ('10000000000000000000000000000032', 'staff.profile.manage', 'Manage staff employment profiles'),
    ('10000000000000000000000000000033', 'staff.profile.sensitive.read', 'View staff identity, emergency contact, and documents')
ON CONFLICT (code) DO NOTHING;

CREATE TABLE staff_profiles (
    organization_id varchar(32) NOT NULL,
    user_id         varchar(32) NOT NULL,
    employee_number varchar(100),
    job_title       varchar(160),
    department      varchar(120),
    employment_type varchar(40),
    employment_status varchar(32) NOT NULL DEFAULT 'ACTIVE',
    hired_on        date,
    sensitive_ciphertext bytea,
    sensitive_key_id varchar(100),
    photo_ciphertext bytea,
    photo_key_id    varchar(100),
    photo_content_type varchar(100),
    photo_size_bytes integer NOT NULL DEFAULT 0,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),

    PRIMARY KEY (organization_id, user_id),
    CONSTRAINT staff_profiles_org_fk
        FOREIGN KEY (organization_id)
        REFERENCES organizations (id)
        ON DELETE CASCADE,
    CONSTRAINT staff_profiles_user_fk
        FOREIGN KEY (user_id)
        REFERENCES users (id)
        ON DELETE RESTRICT,
    CONSTRAINT staff_profiles_status_valid
        CHECK (employment_status IN ('ACTIVE', 'ON_LEAVE', 'ENDED')),
    CONSTRAINT staff_profiles_photo_consistent
        CHECK (
            (photo_ciphertext IS NULL
             AND photo_key_id IS NULL
             AND photo_content_type IS NULL
             AND photo_size_bytes = 0)
            OR
            (photo_ciphertext IS NOT NULL
             AND octet_length(photo_ciphertext) > 0
             AND photo_key_id IS NOT NULL
             AND photo_content_type IN ('image/jpeg', 'image/png', 'image/webp')
             AND photo_size_bytes BETWEEN 1 AND 5242880)
        ),
    CONSTRAINT staff_profiles_sensitive_consistent
        CHECK (
            (sensitive_ciphertext IS NULL AND sensitive_key_id IS NULL)
            OR
            (sensitive_ciphertext IS NOT NULL
             AND octet_length(sensitive_ciphertext) > 0
             AND sensitive_key_id IS NOT NULL)
        )
);

CREATE INDEX staff_profiles_user_idx
    ON staff_profiles (user_id, organization_id);
CREATE INDEX staff_profiles_org_department_idx
    ON staff_profiles (organization_id, department, user_id);

CREATE TABLE staff_profile_documents (
    id              varchar(32) PRIMARY KEY,
    organization_id varchar(32) NOT NULL,
    user_id         varchar(32) NOT NULL,
    document_type   varchar(40) NOT NULL,
    file_name       varchar(255) NOT NULL,
    content_type    varchar(100) NOT NULL,
    size_bytes      integer NOT NULL,
    ciphertext      bytea NOT NULL,
    key_id          varchar(100) NOT NULL,
    uploaded_by     varchar(32) NOT NULL,
    expires_on      date,
    uploaded_at     timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT staff_profile_documents_profile_fk
        FOREIGN KEY (organization_id, user_id)
        REFERENCES staff_profiles (organization_id, user_id)
        ON DELETE CASCADE,
    CONSTRAINT staff_profile_documents_uploader_fk
        FOREIGN KEY (uploaded_by)
        REFERENCES users (id)
        ON DELETE RESTRICT,
    CONSTRAINT staff_profile_documents_type_valid
        CHECK (document_type IN ('IDENTITY', 'CONTRACT', 'CERTIFICATION', 'OTHER')),
    CONSTRAINT staff_profile_documents_file_valid
        CHECK (
            length(trim(file_name)) > 0
            AND content_type IN ('application/pdf', 'image/jpeg', 'image/png')
            AND size_bytes BETWEEN 1 AND 10485760
            AND octet_length(ciphertext) > 0
        )
);

CREATE INDEX staff_profile_documents_profile_idx
    ON staff_profile_documents (organization_id, user_id, uploaded_at DESC, id);

INSERT INTO scoped_role_permissions (role_code, permission_id)
SELECT role_code, p.id
FROM (
    VALUES
        ('ORGANIZATION_OWNER', 'staff.profile.read'),
        ('GROUP_ADMIN', 'staff.profile.read'),
        ('REGIONAL_MANAGER', 'staff.profile.read'),
        ('FINANCE_MANAGER', 'staff.profile.read'),
        ('OPERATIONS_MANAGER', 'staff.profile.read'),
        ('REPORTING_ANALYST', 'staff.profile.read'),
        ('BRANCH_MANAGER', 'staff.profile.read'),
        ('RECEPTION_SUPERVISOR', 'staff.profile.read'),
        ('RECEPTIONIST', 'staff.profile.read'),
        ('HOUSEKEEPING_SUPERVISOR', 'staff.profile.read'),
        ('HOUSEKEEPER', 'staff.profile.read'),
        ('MAINTENANCE_SUPERVISOR', 'staff.profile.read'),
        ('MAINTENANCE_STAFF', 'staff.profile.read'),
        ('PROPERTY_STAFF', 'staff.profile.read'),
        ('FRONT_OFFICE_MANAGER', 'staff.profile.read'),
        ('COMPLIANCE_STAFF', 'staff.profile.read'),

        ('ORGANIZATION_OWNER', 'staff.profile.manage'),
        ('GROUP_ADMIN', 'staff.profile.manage'),

        ('ORGANIZATION_OWNER', 'staff.profile.sensitive.read'),
        ('GROUP_ADMIN', 'staff.profile.sensitive.read'),
        ('COMPLIANCE_STAFF', 'staff.profile.sensitive.read')
) AS profile_permissions(role_code, permission_code)
JOIN permissions p ON p.code = profile_permissions.permission_code
ON CONFLICT DO NOTHING;

COMMIT;
