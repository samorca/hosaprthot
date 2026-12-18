BEGIN;

CREATE TABLE property_memberships (
    user_id     varchar(32) NOT NULL,
    property_id varchar(32) NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),

    PRIMARY KEY (user_id, property_id),

    CONSTRAINT property_memberships_user_fk
        FOREIGN KEY (user_id)
        REFERENCES users (id)
        ON DELETE CASCADE,

    CONSTRAINT property_memberships_property_fk
        FOREIGN KEY (property_id)
        REFERENCES properties (id)
        ON DELETE CASCADE
);

CREATE INDEX property_memberships_property_idx
    ON property_memberships (property_id);

COMMIT;
