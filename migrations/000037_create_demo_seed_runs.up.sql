BEGIN;

CREATE TABLE demo_seed_runs (
    seed_key    varchar(64) NOT NULL,
    property_id varchar(32) NOT NULL,
    seeded_at   timestamptz NOT NULL DEFAULT now(),

    PRIMARY KEY (seed_key, property_id),

    CONSTRAINT demo_seed_runs_property_fk
        FOREIGN KEY (property_id)
        REFERENCES properties (id)
        ON DELETE CASCADE,

    CONSTRAINT demo_seed_runs_seed_key_not_blank
        CHECK (length(trim(seed_key)) > 0)
);

COMMIT;
