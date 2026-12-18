BEGIN;

-- ==========================================================================
-- Housekeeping Room State
-- ==========================================================================
--
-- One current housekeeping state exists per physical room.
--
-- The physical room remains owned by the rooms domain. This table owns only
-- housekeeping readiness and workflow state.
--
-- Lifecycle:
--
--     CLEAN
--       |
--       | guest use / checkout
--       v
--     DIRTY
--       |
--       | work begins
--       v
--     CLEANING
--       |
--       | cleaning completed
--       v
--     INSPECTION_REQUIRED
--       |
--       | inspection passes
--       v
--     CLEAN
--
-- A direct DIRTY -> CLEAN transition may later be allowed by service policy
-- for properties that do not require inspection. The database therefore
-- constrains valid states but leaves transition policy to the application.

CREATE TABLE housekeeping_room_states (
    id                          varchar(32) PRIMARY KEY,

    property_id                 varchar(32) NOT NULL,
    room_id                     varchar(32) NOT NULL,

    status                      varchar(32) NOT NULL DEFAULT 'DIRTY',

    -- Optional staff-facing operational notes.
    notes                       text,

    -- When the current housekeeping workflow began.
    started_at                  timestamptz,

    -- Last time cleaning work was marked complete.
    cleaned_at                  timestamptz,

    -- Last time an inspection was successfully completed.
    inspected_at                timestamptz,

    created_at                  timestamptz NOT NULL DEFAULT now(),
    updated_at                  timestamptz NOT NULL DEFAULT now(),

    deleted_at                  timestamptz,

    CONSTRAINT housekeeping_room_states_property_fk
        FOREIGN KEY (property_id)
        REFERENCES properties (id)
        ON DELETE RESTRICT,

    CONSTRAINT housekeeping_room_states_room_property_fk
        FOREIGN KEY (
            room_id,
            property_id
        )
        REFERENCES rooms (
            id,
            property_id
        )
        ON DELETE RESTRICT,

    CONSTRAINT housekeeping_room_states_status_valid
        CHECK (
            status IN (
                'CLEAN',
                'DIRTY',
                'CLEANING',
                'INSPECTION_REQUIRED'
            )
        ),

    CONSTRAINT housekeeping_room_states_notes_not_blank
        CHECK (
            notes IS NULL
            OR length(trim(notes)) > 0
        ),

    CONSTRAINT housekeeping_room_states_cleaning_state_valid
        CHECK (
            (
                status = 'CLEANING'
                AND started_at IS NOT NULL
            )
            OR status <> 'CLEANING'
        ),

    CONSTRAINT housekeeping_room_states_inspection_state_valid
        CHECK (
            (
                status = 'CLEAN'
                AND inspected_at IS NOT NULL
            )
            OR status <> 'CLEAN'
        )
);


-- One current non-deleted housekeeping state per physical room.
CREATE UNIQUE INDEX housekeeping_room_states_room_uidx
    ON housekeeping_room_states (
        property_id,
        room_id
    )
    WHERE deleted_at IS NULL;


CREATE INDEX housekeeping_room_states_property_status_idx
    ON housekeeping_room_states (
        property_id,
        status,
        room_id
    )
    WHERE deleted_at IS NULL;


CREATE INDEX housekeeping_room_states_dirty_idx
    ON housekeeping_room_states (
        property_id,
        updated_at,
        room_id
    )
    WHERE status = 'DIRTY'
      AND deleted_at IS NULL;


CREATE INDEX housekeeping_room_states_cleaning_idx
    ON housekeeping_room_states (
        property_id,
        started_at,
        room_id
    )
    WHERE status = 'CLEANING'
      AND deleted_at IS NULL;


CREATE INDEX housekeeping_room_states_inspection_idx
    ON housekeeping_room_states (
        property_id,
        updated_at,
        room_id
    )
    WHERE status = 'INSPECTION_REQUIRED'
      AND deleted_at IS NULL;


-- Composite identity for future property-safe child relationships.
ALTER TABLE housekeeping_room_states
    ADD CONSTRAINT housekeeping_room_states_id_property_unique
    UNIQUE (
        id,
        property_id
    );


-- ==========================================================================
-- Housekeeping Tasks
-- ==========================================================================
--
-- A task records actual housekeeping work rather than merely representing the
-- room's current state.
--
-- Keeping task history separate from the room-state projection allows the
-- system to answer:
--
--     What state is room 402 in right now?
--
-- separately from:
--
--     What housekeeping work happened to room 402?

CREATE TABLE housekeeping_tasks (
    id                          varchar(32) PRIMARY KEY,

    property_id                 varchar(32) NOT NULL,
    room_id                     varchar(32) NOT NULL,

    status                      varchar(32) NOT NULL DEFAULT 'OPEN',

    task_type                   varchar(32) NOT NULL DEFAULT 'TURNOVER',

    -- Optional link to the stay whose checkout generated the turnover task.
    stay_id                     varchar(32),

    -- Optional user/staff identifier. We intentionally do not add a users FK
    -- here until the exact staff-assignment ownership contract is finalized.
    assigned_to                 varchar(32),

    notes                       text,

    created_at                  timestamptz NOT NULL DEFAULT now(),
    updated_at                  timestamptz NOT NULL DEFAULT now(),

    started_at                  timestamptz,
    completed_at                timestamptz,

    cancelled_at                timestamptz,

    deleted_at                  timestamptz,

    CONSTRAINT housekeeping_tasks_property_fk
        FOREIGN KEY (property_id)
        REFERENCES properties (id)
        ON DELETE RESTRICT,

    CONSTRAINT housekeeping_tasks_room_property_fk
        FOREIGN KEY (
            room_id,
            property_id
        )
        REFERENCES rooms (
            id,
            property_id
        )
        ON DELETE RESTRICT,

    CONSTRAINT housekeeping_tasks_status_valid
        CHECK (
            status IN (
                'OPEN',
                'IN_PROGRESS',
                'COMPLETED',
                'CANCELLED'
            )
        ),

    CONSTRAINT housekeeping_tasks_type_valid
        CHECK (
            task_type IN (
                'TURNOVER',
                'SERVICE',
                'DEEP_CLEAN',
                'INSPECTION'
            )
        ),

    CONSTRAINT housekeeping_tasks_notes_not_blank
        CHECK (
            notes IS NULL
            OR length(trim(notes)) > 0
        ),

    CONSTRAINT housekeeping_tasks_assigned_to_not_blank
        CHECK (
            assigned_to IS NULL
            OR length(trim(assigned_to)) > 0
        ),

    CONSTRAINT housekeeping_tasks_in_progress_state
        CHECK (
            (
                status = 'IN_PROGRESS'
                AND started_at IS NOT NULL
                AND completed_at IS NULL
                AND cancelled_at IS NULL
            )
            OR status <> 'IN_PROGRESS'
        ),

    CONSTRAINT housekeeping_tasks_completed_state
        CHECK (
            (
                status = 'COMPLETED'
                AND started_at IS NOT NULL
                AND completed_at IS NOT NULL
                AND cancelled_at IS NULL
            )
            OR status <> 'COMPLETED'
        ),

    CONSTRAINT housekeeping_tasks_cancelled_state
        CHECK (
            (
                status = 'CANCELLED'
                AND cancelled_at IS NOT NULL
                AND completed_at IS NULL
            )
            OR status <> 'CANCELLED'
        )
);


CREATE INDEX housekeeping_tasks_property_status_idx
    ON housekeeping_tasks (
        property_id,
        status,
        created_at,
        id
    )
    WHERE deleted_at IS NULL;


CREATE INDEX housekeeping_tasks_room_idx
    ON housekeeping_tasks (
        property_id,
        room_id,
        created_at,
        id
    )
    WHERE deleted_at IS NULL;


CREATE INDEX housekeeping_tasks_assignee_idx
    ON housekeeping_tasks (
        property_id,
        assigned_to,
        status,
        created_at,
        id
    )
    WHERE assigned_to IS NOT NULL
      AND deleted_at IS NULL;


CREATE INDEX housekeeping_tasks_stay_idx
    ON housekeeping_tasks (
        property_id,
        stay_id,
        id
    )
    WHERE stay_id IS NOT NULL
      AND deleted_at IS NULL;


-- Prevent duplicate live turnover work for the same room/stay combination.
CREATE UNIQUE INDEX housekeeping_tasks_turnover_stay_uidx
    ON housekeeping_tasks (
        property_id,
        room_id,
        stay_id
    )
    WHERE task_type = 'TURNOVER'
      AND stay_id IS NOT NULL
      AND status IN (
          'OPEN',
          'IN_PROGRESS'
      )
      AND deleted_at IS NULL;


COMMIT;
