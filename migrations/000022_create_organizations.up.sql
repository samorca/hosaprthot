BEGIN;

CREATE TABLE organizations (
    id                       varchar(32) PRIMARY KEY,
    name                     varchar(200) NOT NULL,
    slug                     varchar(200) NOT NULL,
    legal_name               varchar(200),
    description              text,
    contact_email            citext,
    contact_phone            varchar(64),
    website_url              text,
    logo_object_key          varchar(512),
    default_timezone         varchar(100),
    default_currency         varchar(3),
    default_locale           varchar(32),
    default_check_in_time    time,
    default_check_out_time   time,
    primary_color            varchar(7),
    status                   varchar(32) NOT NULL DEFAULT 'ACTIVE',
    created_at               timestamptz NOT NULL DEFAULT now(),
    updated_at               timestamptz NOT NULL DEFAULT now(),
    deactivated_at           timestamptz,
    deleted_at               timestamptz,

    CONSTRAINT organizations_name_not_blank
        CHECK (length(trim(name)) > 0),
    CONSTRAINT organizations_slug_format
        CHECK (slug ~ '^[a-z0-9]+(?:-[a-z0-9]+)*$'),
    CONSTRAINT organizations_legal_name_not_blank
        CHECK (legal_name IS NULL OR length(trim(legal_name)) > 0),
    CONSTRAINT organizations_contact_email_not_blank
        CHECK (contact_email IS NULL OR length(trim(contact_email::text)) > 0),
    CONSTRAINT organizations_contact_phone_not_blank
        CHECK (contact_phone IS NULL OR length(trim(contact_phone)) > 0),
    CONSTRAINT organizations_website_url_not_blank
        CHECK (website_url IS NULL OR length(trim(website_url)) > 0),
    CONSTRAINT organizations_logo_object_key_not_blank
        CHECK (logo_object_key IS NULL OR length(trim(logo_object_key)) > 0),
    CONSTRAINT organizations_timezone_not_blank
        CHECK (default_timezone IS NULL OR length(trim(default_timezone)) > 0),
    CONSTRAINT organizations_currency_format
        CHECK (default_currency IS NULL OR default_currency ~ '^[A-Z]{3}$'),
    CONSTRAINT organizations_locale_not_blank
        CHECK (default_locale IS NULL OR length(trim(default_locale)) > 0),
    CONSTRAINT organizations_primary_color_format
        CHECK (primary_color IS NULL OR primary_color ~ '^#[0-9A-Fa-f]{6}$'),
    CONSTRAINT organizations_status_valid
        CHECK (status IN ('ACTIVE', 'INACTIVE')),
    CONSTRAINT organizations_deleted_requires_deactivation
        CHECK (deleted_at IS NULL OR deactivated_at IS NOT NULL)
);

CREATE UNIQUE INDEX organizations_slug_uidx
    ON organizations (slug);

CREATE UNIQUE INDEX organizations_active_name_uidx
    ON organizations (lower(name))
    WHERE deleted_at IS NULL;

CREATE INDEX organizations_status_idx
    ON organizations (status, created_at DESC, id DESC)
    WHERE deleted_at IS NULL;

CREATE TABLE organization_memberships (
    organization_id varchar(32) NOT NULL,
    user_id         varchar(32) NOT NULL,
    role            varchar(32) NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),

    PRIMARY KEY (organization_id, user_id),

    CONSTRAINT organization_memberships_organization_fk
        FOREIGN KEY (organization_id)
        REFERENCES organizations (id)
        ON DELETE CASCADE,
    CONSTRAINT organization_memberships_user_fk
        FOREIGN KEY (user_id)
        REFERENCES users (id)
        ON DELETE CASCADE,
    CONSTRAINT organization_memberships_role_valid
        CHECK (role IN ('OWNER', 'ADMIN', 'MANAGER', 'ANALYST'))
);

CREATE INDEX organization_memberships_user_idx
    ON organization_memberships (user_id, organization_id);

CREATE TABLE organization_properties (
    organization_id varchar(32) NOT NULL,
    property_id     varchar(32) NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),

    PRIMARY KEY (organization_id, property_id),
    CONSTRAINT organization_properties_one_owner
        UNIQUE (property_id),
    CONSTRAINT organization_properties_organization_fk
        FOREIGN KEY (organization_id)
        REFERENCES organizations (id)
        ON DELETE RESTRICT,
    CONSTRAINT organization_properties_property_fk
        FOREIGN KEY (property_id)
        REFERENCES properties (id)
        ON DELETE RESTRICT
);

CREATE INDEX organization_properties_property_idx
    ON organization_properties (property_id, organization_id);

INSERT INTO organizations (
    id,
    name,
    slug,
    description
)
VALUES (
    '30000000000000000000000000000001',
    'Gold Crown Intl',
    'gold-crown-intl',
    'Default organization for existing Gold Crown Intl properties.'
);

INSERT INTO organization_properties (
    organization_id,
    property_id
)
SELECT
    '30000000000000000000000000000001',
    id
FROM properties
WHERE deleted_at IS NULL;

INSERT INTO organization_memberships (
    organization_id,
    user_id,
    role
)
SELECT
    '30000000000000000000000000000001',
    ur.user_id,
    'OWNER'
FROM user_roles ur
JOIN roles r ON r.id = ur.role_id
WHERE lower(r.name) = 'administrator'
  AND r.system_role = true
ON CONFLICT (organization_id, user_id) DO NOTHING;

INSERT INTO permissions (
    id,
    code,
    description
)
VALUES (
    '10000000000000000000000000000030',
    'organization.create',
    'Create hotel-group organizations'
)
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT
    '20000000000000000000000000000001',
    id
FROM permissions
WHERE code = 'organization.create'
ON CONFLICT DO NOTHING;

COMMIT;
