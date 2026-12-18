BEGIN;

CREATE TABLE properties (
    id                      varchar(32) PRIMARY KEY,

    -- Public/business identity.
    name                    varchar(200) NOT NULL,
    slug                    varchar(200) NOT NULL,

    description             text,

    -- Operational lifecycle.
    status                  varchar(32) NOT NULL DEFAULT 'ACTIVE',

    -- Contact information.
    email                   citext,
    phone                   varchar(32),
    website_url             text,

    -- Physical address.
    address_line1           varchar(200),
    address_line2           varchar(200),
    city                    varchar(120),
    region                  varchar(120),
    postal_code             varchar(32),
    country_code            varchar(2),

    -- Property-local operating context.
    --
    -- Store the IANA timezone identifier, for example:
    --
    --     Africa/Johannesburg
    --     Europe/London
    --     America/New_York
    --
    -- PostgreSQL timestamps remain timestamptz; timezone is used by the
    -- application when interpreting hotel-local dates and times.
    timezone                varchar(100) NOT NULL,

    -- ISO 4217-style three-letter currency code.
    currency                varchar(3) NOT NULL,

    -- Hotel operating times.
    --
    -- These are local wall-clock times interpreted using the property's
    -- configured timezone.
    check_in_time           time NOT NULL DEFAULT '14:00:00',
    check_out_time          time NOT NULL DEFAULT '11:00:00',

    -- Guest-facing policy summaries.
    --
    -- Structured cancellation/rate rules belong in their own domains later.
    check_in_policy         text,
    check_out_policy        text,
    cancellation_policy     text,

    -- Booking configuration.
    minimum_guest_age       smallint,

    -- Public visibility allows a configured property to exist before being
    -- presented through the guest-facing booking website.
    public_visible          boolean NOT NULL DEFAULT false,

    created_at              timestamptz NOT NULL DEFAULT now(),
    updated_at              timestamptz NOT NULL DEFAULT now(),

    deactivated_at          timestamptz,
    deleted_at              timestamptz,

    CONSTRAINT properties_name_not_blank
        CHECK (
            length(trim(name)) > 0
        ),

    CONSTRAINT properties_slug_not_blank
        CHECK (
            length(trim(slug)) > 0
        ),

    CONSTRAINT properties_slug_lowercase
        CHECK (
            slug = lower(slug)
        ),

    CONSTRAINT properties_slug_format
        CHECK (
            slug ~ '^[a-z0-9]+(?:-[a-z0-9]+)*$'
        ),

    CONSTRAINT properties_status_valid
        CHECK (
            status IN (
                'ACTIVE',
                'INACTIVE'
            )
        ),

    CONSTRAINT properties_email_not_blank
        CHECK (
            email IS NULL
            OR length(trim(email::text)) > 0
        ),

    CONSTRAINT properties_phone_not_blank
        CHECK (
            phone IS NULL
            OR length(trim(phone)) > 0
        ),

    CONSTRAINT properties_timezone_not_blank
        CHECK (
            length(trim(timezone)) > 0
        ),

    CONSTRAINT properties_currency_format
        CHECK (
            currency ~ '^[A-Z]{3}$'
        ),

    CONSTRAINT properties_country_code_format
        CHECK (
            country_code IS NULL
            OR country_code ~ '^[A-Z]{2}$'
        ),

    CONSTRAINT properties_minimum_guest_age_valid
        CHECK (
            minimum_guest_age IS NULL
            OR (
                minimum_guest_age >= 0
                AND minimum_guest_age <= 120
            )
        ),

    CONSTRAINT properties_deleted_requires_deactivation
        CHECK (
            deleted_at IS NULL
            OR deactivated_at IS NOT NULL
        )
);


-- Slugs are public identifiers and must remain globally unique.
CREATE UNIQUE INDEX properties_slug_uidx
    ON properties (slug);


-- Property names are not used as primary identity, but duplicate active names
-- would create unnecessary ambiguity in the initial platform.
CREATE UNIQUE INDEX properties_active_name_uidx
    ON properties (lower(name))
    WHERE deleted_at IS NULL;


-- Administrative property directory.
CREATE INDEX properties_status_idx
    ON properties (
        status,
        created_at DESC,
        id DESC
    )
    WHERE deleted_at IS NULL;


-- Public booking-site property lookup.
CREATE INDEX properties_public_idx
    ON properties (
        slug
    )
    WHERE public_visible = true
      AND status = 'ACTIVE'
      AND deactivated_at IS NULL
      AND deleted_at IS NULL;


-- --------------------------------------------------------------------------
-- Property amenities
-- --------------------------------------------------------------------------
--
-- Property-level amenities are intentionally separate from room-type
-- amenities.
--
-- Examples:
--
--     Swimming pool
--     Gym
--     Restaurant
--     Parking
--     Airport shuttle
--     Conference facilities
--
-- Room amenities will be implemented with the rooms domain.

CREATE TABLE property_amenities (
    id              varchar(32) PRIMARY KEY,
    property_id     varchar(32) NOT NULL,

    name            varchar(120) NOT NULL,
    description     text,

    -- Stable machine-friendly code for future API/search use.
    code            varchar(100) NOT NULL,

    public_visible  boolean NOT NULL DEFAULT true,

    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT property_amenities_property_fk
        FOREIGN KEY (property_id)
        REFERENCES properties (id)
        ON DELETE CASCADE,

    CONSTRAINT property_amenities_name_not_blank
        CHECK (
            length(trim(name)) > 0
        ),

    CONSTRAINT property_amenities_code_not_blank
        CHECK (
            length(trim(code)) > 0
        ),

    CONSTRAINT property_amenities_code_lowercase
        CHECK (
            code = lower(code)
        ),

    CONSTRAINT property_amenities_code_format
        CHECK (
            code ~ '^[a-z0-9]+(?:[._-][a-z0-9]+)*$'
        )
);


CREATE UNIQUE INDEX property_amenities_property_code_uidx
    ON property_amenities (
        property_id,
        code
    );


CREATE UNIQUE INDEX property_amenities_property_name_uidx
    ON property_amenities (
        property_id,
        lower(name)
    );


CREATE INDEX property_amenities_public_idx
    ON property_amenities (
        property_id,
        name
    )
    WHERE public_visible = true;


-- --------------------------------------------------------------------------
-- Property images
-- --------------------------------------------------------------------------
--
-- This table stores metadata/references only.
--
-- The image binary itself should live in object storage rather than inside
-- PostgreSQL.

CREATE TABLE property_images (
    id              varchar(32) PRIMARY KEY,
    property_id     varchar(32) NOT NULL,

    object_key      text NOT NULL,

    alt_text        varchar(250),

    sort_order      integer NOT NULL DEFAULT 0,

    is_cover        boolean NOT NULL DEFAULT false,

    public_visible  boolean NOT NULL DEFAULT true,

    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT property_images_property_fk
        FOREIGN KEY (property_id)
        REFERENCES properties (id)
        ON DELETE CASCADE,

    CONSTRAINT property_images_object_key_not_blank
        CHECK (
            length(trim(object_key)) > 0
        ),

    CONSTRAINT property_images_sort_order_nonnegative
        CHECK (
            sort_order >= 0
        )
);


CREATE UNIQUE INDEX property_images_object_key_uidx
    ON property_images (
        object_key
    );


CREATE INDEX property_images_property_order_idx
    ON property_images (
        property_id,
        sort_order,
        id
    );


-- At most one cover image is allowed for each property.
CREATE UNIQUE INDEX property_images_one_cover_uidx
    ON property_images (
        property_id
    )
    WHERE is_cover = true;


COMMIT;
