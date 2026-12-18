BEGIN;

-- ==========================================================================
-- Room Types
-- ==========================================================================
--
-- A room type represents sellable accommodation inventory such as:
--
--     Standard Queen
--     Deluxe King
--     Executive Suite
--     Family Room
--
-- Individual physical rooms reference one room type.

CREATE TABLE room_types (
    id                  varchar(32) PRIMARY KEY,

    property_id         varchar(32) NOT NULL,

    name                varchar(150) NOT NULL,
    code                varchar(64) NOT NULL,

    description         text,

    status              varchar(32) NOT NULL DEFAULT 'ACTIVE',

    -- Occupancy configuration.
    --
    -- max_occupancy represents the maximum total guests.
    -- Adult/child maxima allow future availability/reservation validation to
    -- distinguish occupancy composition.
    max_occupancy       smallint NOT NULL,
    max_adults          smallint NOT NULL,
    max_children        smallint NOT NULL DEFAULT 0,

    -- Base bed information.
    --
    -- Detailed multi-bed layouts can be introduced later if product
    -- requirements require them. This gives the initial booking UI a useful
    -- normalized description without prematurely building a bed-layout domain.
    bed_type            varchar(64),
    bed_count           smallint,

    -- Approximate room size and unit.
    size_value          numeric(8,2),
    size_unit           varchar(16),

    -- Number of physical rooms represented by this room type is derived from
    -- rooms rather than stored redundantly here.

    public_visible      boolean NOT NULL DEFAULT false,

    sort_order          integer NOT NULL DEFAULT 0,

    created_at          timestamptz NOT NULL DEFAULT now(),
    updated_at          timestamptz NOT NULL DEFAULT now(),

    deactivated_at      timestamptz,
    deleted_at          timestamptz,

    CONSTRAINT room_types_property_fk
        FOREIGN KEY (property_id)
        REFERENCES properties (id)
        ON DELETE RESTRICT,

    CONSTRAINT room_types_name_not_blank
        CHECK (
            length(trim(name)) > 0
        ),

    CONSTRAINT room_types_code_not_blank
        CHECK (
            length(trim(code)) > 0
        ),

    CONSTRAINT room_types_code_lowercase
        CHECK (
            code = lower(code)
        ),

    CONSTRAINT room_types_code_format
        CHECK (
            code ~ '^[a-z0-9]+(?:[._-][a-z0-9]+)*$'
        ),

    CONSTRAINT room_types_status_valid
        CHECK (
            status IN (
                'ACTIVE',
                'INACTIVE'
            )
        ),

    CONSTRAINT room_types_max_occupancy_positive
        CHECK (
            max_occupancy > 0
        ),

    CONSTRAINT room_types_max_adults_positive
        CHECK (
            max_adults > 0
        ),

    CONSTRAINT room_types_max_children_nonnegative
        CHECK (
            max_children >= 0
        ),

    CONSTRAINT room_types_occupancy_consistent
        CHECK (
            max_adults <= max_occupancy
            AND max_children <= max_occupancy
            AND max_adults + max_children >= max_occupancy
        ),

    CONSTRAINT room_types_bed_count_valid
        CHECK (
            bed_count IS NULL
            OR bed_count > 0
        ),

    CONSTRAINT room_types_bed_fields_consistent
        CHECK (
            (
                bed_type IS NULL
                AND bed_count IS NULL
            )
            OR
            (
                bed_type IS NOT NULL
                AND length(trim(bed_type)) > 0
                AND bed_count IS NOT NULL
            )
        ),

    CONSTRAINT room_types_size_value_positive
        CHECK (
            size_value IS NULL
            OR size_value > 0
        ),

    CONSTRAINT room_types_size_fields_consistent
        CHECK (
            (
                size_value IS NULL
                AND size_unit IS NULL
            )
            OR
            (
                size_value IS NOT NULL
                AND size_unit IS NOT NULL
            )
        ),

    CONSTRAINT room_types_size_unit_valid
        CHECK (
            size_unit IS NULL
            OR size_unit IN (
                'SQM',
                'SQFT'
            )
        ),

    CONSTRAINT room_types_sort_order_nonnegative
        CHECK (
            sort_order >= 0
        ),

    CONSTRAINT room_types_deleted_requires_deactivation
        CHECK (
            deleted_at IS NULL
            OR deactivated_at IS NOT NULL
        )
);


-- Room-type names need only be unique within a property.
CREATE UNIQUE INDEX room_types_property_name_uidx
    ON room_types (
        property_id,
        lower(name)
    )
    WHERE deleted_at IS NULL;


-- Stable machine-readable room type codes are property-scoped.
CREATE UNIQUE INDEX room_types_property_code_uidx
    ON room_types (
        property_id,
        code
    )
    WHERE deleted_at IS NULL;


CREATE INDEX room_types_property_status_idx
    ON room_types (
        property_id,
        status,
        sort_order,
        name,
        id
    )
    WHERE deleted_at IS NULL;


CREATE INDEX room_types_public_idx
    ON room_types (
        property_id,
        sort_order,
        name,
        id
    )
    WHERE public_visible = true
      AND status = 'ACTIVE'
      AND deactivated_at IS NULL
      AND deleted_at IS NULL;


-- ==========================================================================
-- Room Amenity Vocabulary
-- ==========================================================================
--
-- These are room/room-type amenities rather than property amenities.
--
-- Examples:
--
--     Wi-Fi
--     Air conditioning
--     Television
--     Minibar
--     Safe
--     Balcony
--     Workspace

CREATE TABLE room_amenities (
    id              varchar(32) PRIMARY KEY,

    property_id     varchar(32) NOT NULL,

    name            varchar(120) NOT NULL,
    code            varchar(100) NOT NULL,

    description     text,

    public_visible  boolean NOT NULL DEFAULT true,

    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT room_amenities_property_fk
        FOREIGN KEY (property_id)
        REFERENCES properties (id)
        ON DELETE CASCADE,

    CONSTRAINT room_amenities_name_not_blank
        CHECK (
            length(trim(name)) > 0
        ),

    CONSTRAINT room_amenities_code_not_blank
        CHECK (
            length(trim(code)) > 0
        ),

    CONSTRAINT room_amenities_code_lowercase
        CHECK (
            code = lower(code)
        ),

    CONSTRAINT room_amenities_code_format
        CHECK (
            code ~ '^[a-z0-9]+(?:[._-][a-z0-9]+)*$'
        )
);


CREATE UNIQUE INDEX room_amenities_property_name_uidx
    ON room_amenities (
        property_id,
        lower(name)
    );


CREATE UNIQUE INDEX room_amenities_property_code_uidx
    ON room_amenities (
        property_id,
        code
    );


CREATE INDEX room_amenities_property_idx
    ON room_amenities (
        property_id,
        name,
        id
    );


-- ==========================================================================
-- Room Type Amenities
-- ==========================================================================

CREATE TABLE room_type_amenities (
    room_type_id    varchar(32) NOT NULL,
    amenity_id      varchar(32) NOT NULL,

    created_at      timestamptz NOT NULL DEFAULT now(),

    PRIMARY KEY (
        room_type_id,
        amenity_id
    ),

    CONSTRAINT room_type_amenities_room_type_fk
        FOREIGN KEY (room_type_id)
        REFERENCES room_types (id)
        ON DELETE CASCADE,

    CONSTRAINT room_type_amenities_amenity_fk
        FOREIGN KEY (amenity_id)
        REFERENCES room_amenities (id)
        ON DELETE CASCADE
);


CREATE INDEX room_type_amenities_amenity_idx
    ON room_type_amenities (
        amenity_id,
        room_type_id
    );


-- ==========================================================================
-- Physical Rooms
-- ==========================================================================
--
-- Each row represents one real hotel accommodation unit.
--
-- Examples:
--
--     101
--     102
--     205
--     PH-01
--
-- Reservation inventory will later reference room_type_id for sellable
-- inventory and may assign a specific room_id according to stay/check-in
-- workflow.

CREATE TABLE rooms (
    id                  varchar(32) PRIMARY KEY,

    property_id         varchar(32) NOT NULL,
    room_type_id        varchar(32) NOT NULL,

    -- Guest/staff-facing room identifier.
    number              varchar(64) NOT NULL,

    -- Optional internal display name.
    name                varchar(120),

    -- Physical location information.
    floor               varchar(32),
    building            varchar(100),

    -- Operational room lifecycle.
    status              varchar(32) NOT NULL DEFAULT 'ACTIVE',

    -- Housekeeping/occupancy state is modeled separately from lifecycle.
    --
    -- AVAILABLE means operationally ready from the room-status perspective.
    -- OCCUPIED is normally set by stay/check-in workflows later.
    -- DIRTY/CLEANING/INSPECTING are operational housekeeping states.
    -- OUT_OF_ORDER removes the room from normal inventory.
    operational_status  varchar(32) NOT NULL DEFAULT 'AVAILABLE',

    notes               text,

    created_at          timestamptz NOT NULL DEFAULT now(),
    updated_at          timestamptz NOT NULL DEFAULT now(),

    deactivated_at      timestamptz,
    deleted_at          timestamptz,

    CONSTRAINT rooms_property_fk
        FOREIGN KEY (property_id)
        REFERENCES properties (id)
        ON DELETE RESTRICT,

    CONSTRAINT rooms_room_type_fk
        FOREIGN KEY (room_type_id)
        REFERENCES room_types (id)
        ON DELETE RESTRICT,

    CONSTRAINT rooms_number_not_blank
        CHECK (
            length(trim(number)) > 0
        ),

    CONSTRAINT rooms_status_valid
        CHECK (
            status IN (
                'ACTIVE',
                'INACTIVE'
            )
        ),

    CONSTRAINT rooms_operational_status_valid
        CHECK (
            operational_status IN (
                'AVAILABLE',
                'OCCUPIED',
                'DIRTY',
                'CLEANING',
                'INSPECTING',
                'OUT_OF_ORDER'
            )
        ),

    CONSTRAINT rooms_name_not_blank
        CHECK (
            name IS NULL
            OR length(trim(name)) > 0
        ),

    CONSTRAINT rooms_floor_not_blank
        CHECK (
            floor IS NULL
            OR length(trim(floor)) > 0
        ),

    CONSTRAINT rooms_building_not_blank
        CHECK (
            building IS NULL
            OR length(trim(building)) > 0
        ),

    CONSTRAINT rooms_deleted_requires_deactivation
        CHECK (
            deleted_at IS NULL
            OR deactivated_at IS NOT NULL
        )
);

ALTER TABLE rooms
    ADD CONSTRAINT rooms_id_property_unique
    UNIQUE (
        id,
        property_id
    );


-- Room numbers are unique within one property.
CREATE UNIQUE INDEX rooms_property_number_uidx
    ON rooms (
        property_id,
        lower(number)
    )
    WHERE deleted_at IS NULL;


-- Room-type inventory lookup.
CREATE INDEX rooms_property_room_type_idx
    ON rooms (
        property_id,
        room_type_id,
        status,
        operational_status,
        id
    )
    WHERE deleted_at IS NULL;


-- Operational room board.
CREATE INDEX rooms_operational_status_idx
    ON rooms (
        property_id,
        operational_status,
        floor,
        number,
        id
    )
    WHERE status = 'ACTIVE'
      AND deactivated_at IS NULL
      AND deleted_at IS NULL;


-- Physical location lookup.
CREATE INDEX rooms_location_idx
    ON rooms (
        property_id,
        building,
        floor,
        number,
        id
    )
    WHERE deleted_at IS NULL;


-- ==========================================================================
-- Enforce property consistency between rooms and room types
-- ==========================================================================
--
-- A normal foreign key on rooms.room_type_id guarantees that the room type
-- exists, but does not by itself guarantee the property_id stored on rooms is
-- the same property as the room type.
--
-- Add a unique key suitable for a composite FK so PostgreSQL enforces that
-- relationship too.

ALTER TABLE room_types
    ADD CONSTRAINT room_types_id_property_unique
    UNIQUE (
        id,
        property_id
    );


ALTER TABLE rooms
    ADD CONSTRAINT rooms_room_type_property_fk
    FOREIGN KEY (
        room_type_id,
        property_id
    )
    REFERENCES room_types (
        id,
        property_id
    )
    ON DELETE RESTRICT;


-- ==========================================================================
-- Enforce property consistency for room-type amenities
-- ==========================================================================
--
-- room_type_amenities joins by IDs. A room type from property A must not be
-- associated with an amenity from property B.
--
-- Store property_id explicitly on the association so PostgreSQL can enforce
-- both sides of the property boundary.

ALTER TABLE room_type_amenities
    ADD COLUMN property_id varchar(32);


UPDATE room_type_amenities AS rta
SET property_id = rt.property_id
FROM room_types AS rt
WHERE rt.id = rta.room_type_id;


ALTER TABLE room_type_amenities
    ALTER COLUMN property_id SET NOT NULL;


ALTER TABLE room_amenities
    ADD CONSTRAINT room_amenities_id_property_unique
    UNIQUE (
        id,
        property_id
    );


ALTER TABLE room_type_amenities
    ADD CONSTRAINT room_type_amenities_property_fk
    FOREIGN KEY (property_id)
    REFERENCES properties (id)
    ON DELETE CASCADE;


ALTER TABLE room_type_amenities
    ADD CONSTRAINT room_type_amenities_room_type_property_fk
    FOREIGN KEY (
        room_type_id,
        property_id
    )
    REFERENCES room_types (
        id,
        property_id
    )
    ON DELETE CASCADE;


ALTER TABLE room_type_amenities
    ADD CONSTRAINT room_type_amenities_amenity_property_fk
    FOREIGN KEY (
        amenity_id,
        property_id
    )
    REFERENCES room_amenities (
        id,
        property_id
    )
    ON DELETE CASCADE;


CREATE INDEX room_type_amenities_property_idx
    ON room_type_amenities (
        property_id,
        room_type_id,
        amenity_id
    );


COMMIT;
