BEGIN;

-- GCIRH database platform foundation.
--
-- Business-domain tables intentionally do not belong in this migration.
-- Users, properties, rooms, reservations, payments, and other domains will
-- receive their own migrations as those modules are implemented.

-- Application-managed timestamps should be stored as timestamptz.
-- PostgreSQL stores these values consistently while allowing presentation in
-- the property's configured timezone at the application boundary.

CREATE TABLE schema_info (
    id              smallint PRIMARY KEY,
    application     text NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT schema_info_singleton
        CHECK (id = 1)
);

INSERT INTO schema_info (
    id,
    application
)
VALUES (
    1,
    'gcirh'
);

COMMIT;
