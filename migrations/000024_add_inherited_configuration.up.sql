BEGIN;

ALTER TABLE organizations
    ADD COLUMN configuration jsonb NOT NULL DEFAULT '{}'::jsonb,
    ADD CONSTRAINT organizations_configuration_object
        CHECK (jsonb_typeof(configuration) = 'object');

ALTER TABLE brands
    ADD COLUMN configuration jsonb NOT NULL DEFAULT '{}'::jsonb,
    ADD CONSTRAINT brands_configuration_object
        CHECK (jsonb_typeof(configuration) = 'object');

ALTER TABLE properties
    ADD COLUMN configuration_overrides jsonb NOT NULL DEFAULT '{}'::jsonb,
    ADD CONSTRAINT properties_configuration_overrides_object
        CHECK (jsonb_typeof(configuration_overrides) = 'object');

COMMIT;
