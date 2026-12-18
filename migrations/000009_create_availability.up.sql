BEGIN;

-- ==========================================================================
-- Room-Type Inventory Overrides
-- ==========================================================================
--
-- Physical room count provides the normal inventory baseline.
--
-- This table allows operations/revenue staff to override sellable inventory
-- for one room type on one hotel-local calendar date.
--
-- Examples:
--
--     Deluxe King has 20 active physical rooms.
--
--     2026-12-24:
--         sellable_inventory = 17
--
--     2026-12-25:
--         sellable_inventory = 15
--
-- The override is an inventory control. It is not a reservation and does not
-- represent rooms already booked.
--
-- One non-deleted override is allowed per:
--
--     property + room type + date

CREATE TABLE room_type_inventory_overrides (
    id                      varchar(32) PRIMARY KEY,

    property_id             varchar(32) NOT NULL,
    room_type_id            varchar(32) NOT NULL,

    inventory_date          date NOT NULL,

    -- Sellable units for this date.
    --
    -- Zero intentionally closes all inventory for the room type on this date
    -- without requiring the room type itself to be deactivated.
    sellable_inventory      integer NOT NULL,

    reason                  varchar(500),

    created_at              timestamptz NOT NULL DEFAULT now(),
    updated_at              timestamptz NOT NULL DEFAULT now(),

    deleted_at              timestamptz,

    CONSTRAINT room_type_inventory_overrides_property_fk
        FOREIGN KEY (property_id)
        REFERENCES properties (id)
        ON DELETE RESTRICT,

    CONSTRAINT room_type_inventory_overrides_room_type_property_fk
        FOREIGN KEY (
            room_type_id,
            property_id
        )
        REFERENCES room_types (
            id,
            property_id
        )
        ON DELETE RESTRICT,

    CONSTRAINT room_type_inventory_overrides_inventory_nonnegative
        CHECK (
            sellable_inventory >= 0
        ),

    CONSTRAINT room_type_inventory_overrides_reason_not_blank
        CHECK (
            reason IS NULL
            OR length(trim(reason)) > 0
        )
);


CREATE UNIQUE INDEX room_type_inventory_overrides_business_uidx
    ON room_type_inventory_overrides (
        property_id,
        room_type_id,
        inventory_date
    )
    WHERE deleted_at IS NULL;


CREATE INDEX room_type_inventory_overrides_lookup_idx
    ON room_type_inventory_overrides (
        property_id,
        room_type_id,
        inventory_date
    )
    WHERE deleted_at IS NULL;


CREATE INDEX room_type_inventory_overrides_property_date_idx
    ON room_type_inventory_overrides (
        property_id,
        inventory_date,
        room_type_id
    )
    WHERE deleted_at IS NULL;


-- ==========================================================================
-- Availability Restrictions
-- ==========================================================================
--
-- Restrictions control whether a room type may be sold for particular dates.
--
-- This initial model supports:
--
--     CLOSED
--         Do not sell this room type for the date.
--
--     CLOSED_TO_ARRIVAL
--         Existing stays may continue through the date, but a new stay may not
--         check in on this date.
--
--     CLOSED_TO_DEPARTURE
--         Existing stays may continue through the date, but a stay may not
--         check out on this date.
--
-- These are availability/inventory controls, separate from pricing rate-plan
-- minimum/maximum-night restrictions.

CREATE TABLE room_type_availability_restrictions (
    id                      varchar(32) PRIMARY KEY,

    property_id             varchar(32) NOT NULL,
    room_type_id            varchar(32) NOT NULL,

    restriction_date        date NOT NULL,

    restriction_type        varchar(32) NOT NULL,

    reason                  varchar(500),

    created_at              timestamptz NOT NULL DEFAULT now(),
    updated_at              timestamptz NOT NULL DEFAULT now(),

    deleted_at              timestamptz,

    CONSTRAINT room_type_availability_restrictions_property_fk
        FOREIGN KEY (property_id)
        REFERENCES properties (id)
        ON DELETE RESTRICT,

    CONSTRAINT room_type_availability_restrictions_room_type_property_fk
        FOREIGN KEY (
            room_type_id,
            property_id
        )
        REFERENCES room_types (
            id,
            property_id
        )
        ON DELETE RESTRICT,

    CONSTRAINT room_type_availability_restrictions_type_valid
        CHECK (
            restriction_type IN (
                'CLOSED',
                'CLOSED_TO_ARRIVAL',
                'CLOSED_TO_DEPARTURE'
            )
        ),

    CONSTRAINT room_type_availability_restrictions_reason_not_blank
        CHECK (
            reason IS NULL
            OR length(trim(reason)) > 0
        )
);


-- A room type may have different restriction kinds on the same date, but the
-- same restriction kind cannot be entered twice.

CREATE UNIQUE INDEX room_type_availability_restrictions_business_uidx
    ON room_type_availability_restrictions (
        property_id,
        room_type_id,
        restriction_date,
        restriction_type
    )
    WHERE deleted_at IS NULL;


CREATE INDEX room_type_availability_restrictions_lookup_idx
    ON room_type_availability_restrictions (
        property_id,
        room_type_id,
        restriction_date,
        restriction_type
    )
    WHERE deleted_at IS NULL;


CREATE INDEX room_type_availability_restrictions_property_date_idx
    ON room_type_availability_restrictions (
        property_id,
        restriction_date,
        room_type_id
    )
    WHERE deleted_at IS NULL;


COMMIT;
