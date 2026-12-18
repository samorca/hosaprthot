BEGIN;

CREATE TABLE stays (
    id                      varchar(32) PRIMARY KEY,
    property_id             varchar(32) NOT NULL,
    reservation_id          varchar(32) NOT NULL,
    room_type_id            varchar(32) NOT NULL,
    room_id                 varchar(32),
    status                  varchar(32) NOT NULL DEFAULT 'EXPECTED',
    scheduled_check_in      date NOT NULL,
    scheduled_check_out     date NOT NULL,
    actual_check_in         timestamptz,
    actual_check_out        timestamptz,
    guest_id                varchar(32),
    notes                   text,
    created_at              timestamptz NOT NULL DEFAULT now(),
    updated_at              timestamptz NOT NULL DEFAULT now(),
    deleted_at              timestamptz,

    CONSTRAINT stays_property_fk
        FOREIGN KEY (property_id)
        REFERENCES properties (id)
        ON DELETE RESTRICT,

    CONSTRAINT stays_reservation_property_fk
        FOREIGN KEY (reservation_id, property_id)
        REFERENCES reservations (id, property_id)
        ON DELETE RESTRICT,

    CONSTRAINT stays_room_type_property_fk
        FOREIGN KEY (room_type_id, property_id)
        REFERENCES room_types (id, property_id)
        ON DELETE RESTRICT,

    CONSTRAINT stays_room_property_fk
        FOREIGN KEY (room_id, property_id)
        REFERENCES rooms (id, property_id)
        ON DELETE RESTRICT,

    CONSTRAINT stays_guest_property_fk
        FOREIGN KEY (guest_id, property_id)
        REFERENCES guests (id, property_id)
        ON DELETE RESTRICT,

    CONSTRAINT stays_status_valid
        CHECK (status IN ('EXPECTED', 'CHECKED_IN', 'CHECKED_OUT')),

    CONSTRAINT stays_scheduled_period_valid
        CHECK (scheduled_check_out > scheduled_check_in),

    CONSTRAINT stays_actual_period_valid
        CHECK (
            actual_check_in IS NULL
            OR actual_check_out IS NULL
            OR actual_check_out >= actual_check_in
        ),

    CONSTRAINT stays_expected_state_valid
        CHECK (
            status <> 'EXPECTED'
            OR (
                actual_check_in IS NULL
                AND actual_check_out IS NULL
            )
        ),

    CONSTRAINT stays_checked_in_state_valid
        CHECK (
            status <> 'CHECKED_IN'
            OR (
                room_id IS NOT NULL
                AND actual_check_in IS NOT NULL
                AND actual_check_out IS NULL
            )
        ),

    CONSTRAINT stays_checked_out_state_valid
        CHECK (
            status <> 'CHECKED_OUT'
            OR (
                actual_check_in IS NOT NULL
                AND actual_check_out IS NOT NULL
            )
        )
);

CREATE UNIQUE INDEX stays_property_reservation_uidx
    ON stays (property_id, reservation_id)
    WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX stays_checked_in_room_uidx
    ON stays (property_id, room_id)
    WHERE status = 'CHECKED_IN'
      AND deleted_at IS NULL;

CREATE INDEX stays_property_status_checkin_idx
    ON stays (property_id, status, scheduled_check_in)
    WHERE deleted_at IS NULL;

CREATE INDEX stays_property_actual_checkin_idx
    ON stays (property_id, actual_check_in)
    WHERE actual_check_in IS NOT NULL
      AND deleted_at IS NULL;

COMMIT;
