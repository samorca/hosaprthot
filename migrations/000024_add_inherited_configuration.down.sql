BEGIN;

ALTER TABLE properties
    DROP CONSTRAINT IF EXISTS properties_configuration_overrides_object,
    DROP COLUMN IF EXISTS configuration_overrides;

ALTER TABLE brands
    DROP CONSTRAINT IF EXISTS brands_configuration_object,
    DROP COLUMN IF EXISTS configuration;

ALTER TABLE organizations
    DROP CONSTRAINT IF EXISTS organizations_configuration_object,
    DROP COLUMN IF EXISTS configuration;

COMMIT;
