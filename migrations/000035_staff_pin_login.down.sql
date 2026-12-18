BEGIN;
DROP TABLE staff_pin_rate_limits;
DROP TABLE staff_pin_credentials;
ALTER TABLE auth_sessions DROP CONSTRAINT auth_sessions_pin_version_check,
    DROP COLUMN pin_version, DROP COLUMN auth_method;
COMMIT;
