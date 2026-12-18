BEGIN;

ALTER TABLE auth_sessions
    ADD COLUMN auth_method varchar(16) NOT NULL DEFAULT 'PASSWORD'
    CHECK (auth_method IN ('PASSWORD', 'STAFF_PIN')),
    ADD COLUMN pin_version timestamptz,
    ADD CONSTRAINT auth_sessions_pin_version_check
        CHECK ((auth_method = 'STAFF_PIN') = (pin_version IS NOT NULL));

CREATE TABLE staff_pin_credentials (
    user_id varchar(32) PRIMARY KEY,
    organization_id varchar(32) NOT NULL,
    employee_number varchar(100) NOT NULL UNIQUE,
    pin_hash text NOT NULL,
    failed_attempts integer NOT NULL DEFAULT 0 CHECK (failed_attempts >= 0),
    locked_until timestamptz,
    updated_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (organization_id, user_id)
        REFERENCES staff_profiles (organization_id, user_id) ON DELETE CASCADE
);

CREATE TABLE staff_pin_rate_limits (
    client_key varchar(64) PRIMARY KEY,
    window_started_at timestamptz NOT NULL,
    attempts integer NOT NULL CHECK (attempts > 0)
);

COMMIT;
