BEGIN;

-- ==========================================================================
-- Guests
-- ==========================================================================
--
-- A guest is a reusable customer/profile record scoped to one property.
--
-- Reservations continue to store guest identity/contact snapshots. Updating a
-- guest profile therefore does not rewrite historical reservation data.
--
-- A guest may exist without an email address or phone number. This supports
-- walk-in, telephone, imported, and partially identified guests.

CREATE TABLE guests (
    id                          varchar(32) PRIMARY KEY,

    property_id                 varchar(32) NOT NULL,

    -- ----------------------------------------------------------------------
    -- Identity
    -- ----------------------------------------------------------------------

    first_name                  varchar(120) NOT NULL,
    last_name                   varchar(120) NOT NULL,

    -- ----------------------------------------------------------------------
    -- Contact
    -- ----------------------------------------------------------------------

    email                       varchar(320),
    phone                       varchar(64),

    -- ----------------------------------------------------------------------
    -- Preferences / Profile
    -- ----------------------------------------------------------------------

    preferred_language          varchar(16),

    notes                       text,

    -- ----------------------------------------------------------------------
    -- Lifecycle
    -- ----------------------------------------------------------------------

    created_at                  timestamptz NOT NULL DEFAULT now(),
    updated_at                  timestamptz NOT NULL DEFAULT now(),

    deactivated_at              timestamptz,
    deleted_at                  timestamptz,

    CONSTRAINT guests_property_fk
        FOREIGN KEY (property_id)
        REFERENCES properties (id)
        ON DELETE RESTRICT,

    CONSTRAINT guests_first_name_not_blank
        CHECK (
            length(trim(first_name)) > 0
        ),

    CONSTRAINT guests_last_name_not_blank
        CHECK (
            length(trim(last_name)) > 0
        ),

    CONSTRAINT guests_email_not_blank
        CHECK (
            email IS NULL
            OR length(trim(email)) > 0
        ),

    CONSTRAINT guests_phone_not_blank
        CHECK (
            phone IS NULL
            OR length(trim(phone)) > 0
        ),

    CONSTRAINT guests_preferred_language_not_blank
        CHECK (
            preferred_language IS NULL
            OR length(trim(preferred_language)) > 0
        ),

    CONSTRAINT guests_deleted_requires_deactivated
        CHECK (
            deleted_at IS NULL
            OR deactivated_at IS NOT NULL
        )
);


-- ==========================================================================
-- Guest Email Identity
-- ==========================================================================
--
-- When an email exists, one active/non-deleted guest profile per property may
-- use that normalized email address.
--
-- lower(email) gives us case-insensitive profile lookup while retaining the
-- actual persisted string.
--
-- Soft-deleted profiles are excluded, allowing an address to be used by a new
-- active profile after administrative deletion.

CREATE UNIQUE INDEX guests_property_email_uidx
    ON guests (
        property_id,
        lower(email)
    )
    WHERE email IS NOT NULL
      AND deleted_at IS NULL;


-- ==========================================================================
-- Common Lookup Indexes
-- ==========================================================================

CREATE INDEX guests_property_name_idx
    ON guests (
        property_id,
        lower(last_name),
        lower(first_name),
        id
    )
    WHERE deleted_at IS NULL;


CREATE INDEX guests_property_email_idx
    ON guests (
        property_id,
        lower(email),
        id
    )
    WHERE email IS NOT NULL
      AND deleted_at IS NULL;


CREATE INDEX guests_property_phone_idx
    ON guests (
        property_id,
        phone,
        id
    )
    WHERE phone IS NOT NULL
      AND deleted_at IS NULL;


CREATE INDEX guests_property_active_idx
    ON guests (
        property_id,
        created_at,
        id
    )
    WHERE deleted_at IS NULL
      AND deactivated_at IS NULL;


-- Composite identity for future property-safe child relationships.
ALTER TABLE guests
    ADD CONSTRAINT guests_id_property_unique
    UNIQUE (
        id,
        property_id
    );


-- ==========================================================================
-- Optional Reservation -> Guest Profile Link
-- ==========================================================================
--
-- The guest profile link is nullable because:
--
--   1. existing reservations already contain guest snapshots,
--   2. imported reservations may not yet be matched to a guest profile,
--   3. historical reservations remain valid if profile matching is absent.
--
-- Reservation snapshot fields remain authoritative for what was captured at
-- reservation time.

ALTER TABLE reservations
    ADD COLUMN guest_id varchar(32);


ALTER TABLE reservations
    ADD CONSTRAINT reservations_guest_property_fk
        FOREIGN KEY (
            guest_id,
            property_id
        )
        REFERENCES guests (
            id,
            property_id
        )
        ON DELETE RESTRICT;


CREATE INDEX reservations_guest_idx
    ON reservations (
        property_id,
        guest_id,
        check_in_date,
        id
    )
    WHERE guest_id IS NOT NULL
      AND deleted_at IS NULL;


COMMIT;
