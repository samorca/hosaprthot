BEGIN;

CREATE TABLE brands (
    id              varchar(32) PRIMARY KEY,
    organization_id varchar(32) NOT NULL,
    name            varchar(200) NOT NULL,
    slug            varchar(200) NOT NULL,
    description     text,
    logo_object_key varchar(512),
    primary_color   varchar(7),
    standards       jsonb NOT NULL DEFAULT '[]'::jsonb,
    policies        jsonb NOT NULL DEFAULT '{}'::jsonb,
    status          varchar(32) NOT NULL DEFAULT 'ACTIVE',
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    deleted_at      timestamptz,

    CONSTRAINT brands_organization_fk
        FOREIGN KEY (organization_id)
        REFERENCES organizations (id)
        ON DELETE RESTRICT,
    CONSTRAINT brands_name_not_blank
        CHECK (length(trim(name)) > 0),
    CONSTRAINT brands_slug_format
        CHECK (slug ~ '^[a-z0-9]+(?:-[a-z0-9]+)*$'),
    CONSTRAINT brands_description_not_blank
        CHECK (description IS NULL OR length(trim(description)) > 0),
    CONSTRAINT brands_logo_object_key_not_blank
        CHECK (logo_object_key IS NULL OR length(trim(logo_object_key)) > 0),
    CONSTRAINT brands_primary_color_format
        CHECK (primary_color IS NULL OR primary_color ~ '^#[0-9A-Fa-f]{6}$'),
    CONSTRAINT brands_standards_array
        CHECK (jsonb_typeof(standards) = 'array'),
    CONSTRAINT brands_policies_object
        CHECK (jsonb_typeof(policies) = 'object'),
    CONSTRAINT brands_status_valid
        CHECK (status IN ('ACTIVE', 'INACTIVE')),
    CONSTRAINT brands_id_organization_uidx
        UNIQUE (id, organization_id)
);

CREATE UNIQUE INDEX brands_organization_slug_uidx
    ON brands (organization_id, slug)
    WHERE deleted_at IS NULL;

CREATE TABLE brand_properties (
    brand_id        varchar(32) NOT NULL,
    organization_id varchar(32) NOT NULL,
    property_id     varchar(32) NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),

    PRIMARY KEY (brand_id, property_id),
    CONSTRAINT brand_properties_one_brand_per_property
        UNIQUE (property_id),
    CONSTRAINT brand_properties_brand_organization_fk
        FOREIGN KEY (brand_id, organization_id)
        REFERENCES brands (id, organization_id)
        ON DELETE CASCADE,
    CONSTRAINT brand_properties_organization_property_fk
        FOREIGN KEY (organization_id, property_id)
        REFERENCES organization_properties (organization_id, property_id)
        ON DELETE CASCADE
);

CREATE INDEX brand_properties_property_idx
    ON brand_properties (property_id, brand_id);

INSERT INTO brands (
    id,
    organization_id,
    name,
    slug,
    description
)
VALUES (
    '40000000000000000000000000000001',
    '30000000000000000000000000000001',
    'Gold Crown Intl',
    'gold-crown-intl',
    'Default brand for existing Gold Crown Intl properties.'
);

INSERT INTO brand_properties (brand_id, organization_id, property_id)
SELECT
    '40000000000000000000000000000001',
    organization_id,
    property_id
FROM organization_properties
WHERE organization_id = '30000000000000000000000000000001';

COMMIT;
