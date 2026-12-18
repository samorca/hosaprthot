BEGIN;

-- ==========================================================================
-- Maintenance Room State
-- ==========================================================================
--
-- One current maintenance projection exists for each physical room that has
-- been initialized in the maintenance domain.
--
-- This projection answers:
--
--     "Does maintenance currently block occupancy of this room?"
--
-- Detailed maintenance work remains in maintenance_work_orders.

CREATE TABLE maintenance_room_states (
    id                          varchar(32) PRIMARY KEY,

    property_id                 varchar(32) NOT NULL,
    room_id                     varchar(32) NOT NULL,

    status                      varchar(32) NOT NULL DEFAULT 'AVAILABLE',

    -- Staff-facing reason for the current restriction, when applicable.
    reason                      text,

    -- When the current restriction started.
    blocked_at                  timestamptz,

    -- Optional projected recovery timestamp.
    expected_return_at          timestamptz,

    created_at                  timestamptz NOT NULL DEFAULT now(),
    updated_at                  timestamptz NOT NULL DEFAULT now(),

    deleted_at                  timestamptz,

    CONSTRAINT maintenance_room_states_property_fk
        FOREIGN KEY (property_id)
        REFERENCES properties (id)
        ON DELETE RESTRICT,

    CONSTRAINT maintenance_room_states_room_property_fk
        FOREIGN KEY (
            room_id,
            property_id
        )
        REFERENCES rooms (
            id,
            property_id
        )
        ON DELETE RESTRICT,

    CONSTRAINT maintenance_room_states_status_valid
        CHECK (
            status IN (
                'AVAILABLE',
                'OUT_OF_SERVICE',
                'OUT_OF_ORDER'
            )
        ),

    CONSTRAINT maintenance_room_states_reason_not_blank
        CHECK (
            reason IS NULL
            OR length(trim(reason)) > 0
        ),

    CONSTRAINT maintenance_room_states_blocked_state_valid
        CHECK (
            (
                status IN (
                    'OUT_OF_SERVICE',
                    'OUT_OF_ORDER'
                )
                AND blocked_at IS NOT NULL
            )
            OR (
                status = 'AVAILABLE'
                AND blocked_at IS NULL
                AND expected_return_at IS NULL
            )
        ),

    CONSTRAINT maintenance_room_states_expected_return_valid
        CHECK (
            expected_return_at IS NULL
            OR blocked_at IS NULL
            OR expected_return_at > blocked_at
        )
);


-- One current non-deleted maintenance state per physical room.
CREATE UNIQUE INDEX maintenance_room_states_room_uidx
    ON maintenance_room_states (
        property_id,
        room_id
    )
    WHERE deleted_at IS NULL;


CREATE INDEX maintenance_room_states_property_status_idx
    ON maintenance_room_states (
        property_id,
        status,
        room_id
    )
    WHERE deleted_at IS NULL;


CREATE INDEX maintenance_room_states_blocked_idx
    ON maintenance_room_states (
        property_id,
        blocked_at,
        room_id
    )
    WHERE status IN (
        'OUT_OF_SERVICE',
        'OUT_OF_ORDER'
    )
      AND deleted_at IS NULL;


CREATE INDEX maintenance_room_states_expected_return_idx
    ON maintenance_room_states (
        property_id,
        expected_return_at,
        room_id
    )
    WHERE expected_return_at IS NOT NULL
      AND deleted_at IS NULL;


ALTER TABLE maintenance_room_states
    ADD CONSTRAINT maintenance_room_states_id_property_unique
    UNIQUE (
        id,
        property_id
    );


-- ==========================================================================
-- Maintenance Work Orders
-- ==========================================================================
--
-- Work orders record maintenance activity independently from the current
-- room-state projection.
--
-- A work order may or may not block occupancy. The blocks_occupancy flag
-- records that operational effect explicitly rather than deriving it solely
-- from priority.

CREATE TABLE maintenance_work_orders (
    id                          varchar(32) PRIMARY KEY,

    property_id                 varchar(32) NOT NULL,
    room_id                     varchar(32) NOT NULL,

    status                      varchar(32) NOT NULL DEFAULT 'OPEN',

    priority                    varchar(32) NOT NULL DEFAULT 'NORMAL',

    category                    varchar(32) NOT NULL DEFAULT 'GENERAL',

    title                       varchar(255) NOT NULL,
    description                 text,

    blocks_occupancy            boolean NOT NULL DEFAULT false,

    -- Optional staff/technician identity. This remains intentionally
    -- unconstrained until the staff/property-membership model is finalized.
    assigned_to                 varchar(32),

    -- Optional originating stay. Like assigned_to, application validation
    -- owns this relationship until the stays migration/schema is finalized
    -- consistently across the repository.
    stay_id                     varchar(32),

    created_at                  timestamptz NOT NULL DEFAULT now(),
    updated_at                  timestamptz NOT NULL DEFAULT now(),

    started_at                  timestamptz,
    resolved_at                 timestamptz,
    cancelled_at                timestamptz,

    deleted_at                  timestamptz,

    CONSTRAINT maintenance_work_orders_property_fk
        FOREIGN KEY (property_id)
        REFERENCES properties (id)
        ON DELETE RESTRICT,

    CONSTRAINT maintenance_work_orders_room_property_fk
        FOREIGN KEY (
            room_id,
            property_id
        )
        REFERENCES rooms (
            id,
            property_id
        )
        ON DELETE RESTRICT,

    CONSTRAINT maintenance_work_orders_status_valid
        CHECK (
            status IN (
                'OPEN',
                'IN_PROGRESS',
                'RESOLVED',
                'CANCELLED'
            )
        ),

    CONSTRAINT maintenance_work_orders_priority_valid
        CHECK (
            priority IN (
                'LOW',
                'NORMAL',
                'HIGH',
                'URGENT'
            )
        ),

    CONSTRAINT maintenance_work_orders_category_valid
        CHECK (
            category IN (
                'GENERAL',
                'PLUMBING',
                'ELECTRICAL',
                'HVAC',
                'APPLIANCE',
                'FURNITURE',
                'STRUCTURAL',
                'SAFETY',
                'OTHER'
            )
        ),

    CONSTRAINT maintenance_work_orders_title_not_blank
        CHECK (
            length(trim(title)) > 0
        ),

    CONSTRAINT maintenance_work_orders_description_not_blank
        CHECK (
            description IS NULL
            OR length(trim(description)) > 0
        ),

    CONSTRAINT maintenance_work_orders_assigned_to_not_blank
        CHECK (
            assigned_to IS NULL
            OR length(trim(assigned_to)) > 0
        ),

    CONSTRAINT maintenance_work_orders_stay_id_not_blank
        CHECK (
            stay_id IS NULL
            OR length(trim(stay_id)) > 0
        ),

    CONSTRAINT maintenance_work_orders_open_state_valid
        CHECK (
            (
                status = 'OPEN'
                AND started_at IS NULL
                AND resolved_at IS NULL
                AND cancelled_at IS NULL
            )
            OR status <> 'OPEN'
        ),

    CONSTRAINT maintenance_work_orders_in_progress_state_valid
        CHECK (
            (
                status = 'IN_PROGRESS'
                AND started_at IS NOT NULL
                AND resolved_at IS NULL
                AND cancelled_at IS NULL
            )
            OR status <> 'IN_PROGRESS'
        ),

    CONSTRAINT maintenance_work_orders_resolved_state_valid
        CHECK (
            (
                status = 'RESOLVED'
                AND started_at IS NOT NULL
                AND resolved_at IS NOT NULL
                AND cancelled_at IS NULL
            )
            OR status <> 'RESOLVED'
        ),

    CONSTRAINT maintenance_work_orders_cancelled_state_valid
        CHECK (
            (
                status = 'CANCELLED'
                AND resolved_at IS NULL
                AND cancelled_at IS NOT NULL
            )
            OR status <> 'CANCELLED'
        ),

    CONSTRAINT maintenance_work_orders_resolution_chronology
        CHECK (
            resolved_at IS NULL
            OR started_at IS NULL
            OR resolved_at >= started_at
        )
);


CREATE INDEX maintenance_work_orders_property_status_idx
    ON maintenance_work_orders (
        property_id,
        status,
        created_at,
        id
    )
    WHERE deleted_at IS NULL;


CREATE INDEX maintenance_work_orders_room_idx
    ON maintenance_work_orders (
        property_id,
        room_id,
        created_at,
        id
    )
    WHERE deleted_at IS NULL;


CREATE INDEX maintenance_work_orders_priority_idx
    ON maintenance_work_orders (
        property_id,
        priority,
        created_at,
        id
    )
    WHERE status IN (
        'OPEN',
        'IN_PROGRESS'
    )
      AND deleted_at IS NULL;


CREATE INDEX maintenance_work_orders_assignee_idx
    ON maintenance_work_orders (
        property_id,
        assigned_to,
        status,
        created_at,
        id
    )
    WHERE assigned_to IS NOT NULL
      AND deleted_at IS NULL;


CREATE INDEX maintenance_work_orders_stay_idx
    ON maintenance_work_orders (
        property_id,
        stay_id,
        created_at,
        id
    )
    WHERE stay_id IS NOT NULL
      AND deleted_at IS NULL;


CREATE INDEX maintenance_work_orders_blocking_idx
    ON maintenance_work_orders (
        property_id,
        room_id,
        status,
        created_at,
        id
    )
    WHERE blocks_occupancy = true
      AND status IN (
          'OPEN',
          'IN_PROGRESS'
      )
      AND deleted_at IS NULL;


COMMIT;
