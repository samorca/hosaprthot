BEGIN;

-- ==========================================================================
-- Reservations
-- ==========================================================================
--
-- A reservation represents a booking for one room type under one rate plan.
--
-- The initial reservation model intentionally books room-type inventory.
-- Assignment of a specific physical room belongs to the later stay/check-in
-- workflow.
--
-- Stay dates use hotel-calendar semantics:
--
--     check_in_date <= occupied nights < check_out_date
--
-- Example:
--
--     check in:  2027-01-10
--     check out: 2027-01-14
--
-- consumes inventory on:
--
--     Jan 10
--     Jan 11
--     Jan 12
--     Jan 13

CREATE TABLE reservations (
    id                          varchar(32) PRIMARY KEY,

    property_id                 varchar(32) NOT NULL,
    room_type_id                varchar(32) NOT NULL,
    rate_plan_id                varchar(32) NOT NULL,

    -- Human-facing booking reference.
    --
    -- This is deliberately separate from the internal ID so references can
    -- have a stable external format without changing persistence identity.
    confirmation_code           varchar(32) NOT NULL,

    status                      varchar(32) NOT NULL DEFAULT 'PENDING',

    check_in_date               date NOT NULL,
    check_out_date              date NOT NULL,

    adults                      smallint NOT NULL,
    children                    smallint NOT NULL DEFAULT 0,

    -- The initial inventory model reserves one room unit per reservation.
    --
    -- Keeping this explicit makes the consumption model extensible to
    -- multi-room reservations later without redesigning availability.
    units                       smallint NOT NULL DEFAULT 1,

    -- ----------------------------------------------------------------------
    -- Primary Guest
    -- ----------------------------------------------------------------------

    guest_first_name            varchar(120) NOT NULL,
    guest_last_name             varchar(120) NOT NULL,

    guest_email                 varchar(320),
    guest_phone                 varchar(64),

    -- Optional notes provided by the guest or staff.
    special_requests            text,

    -- ----------------------------------------------------------------------
    -- Pricing Snapshot
    -- ----------------------------------------------------------------------
    --
    -- Reservations retain the currency and accommodation total accepted when
    -- the reservation is created/confirmed.
    --
    -- Later changes to rate plans or room-type rates must not rewrite the
    -- historical amount associated with an existing reservation.

    currency                    varchar(3) NOT NULL,

    accommodation_total         numeric(18,2) NOT NULL,

    -- ----------------------------------------------------------------------
    -- Origin
    -- ----------------------------------------------------------------------

    source                      varchar(32) NOT NULL DEFAULT 'DIRECT',

    external_reference          varchar(255),

    -- ----------------------------------------------------------------------
    -- Lifecycle
    -- ----------------------------------------------------------------------

    created_at                  timestamptz NOT NULL DEFAULT now(),
    updated_at                  timestamptz NOT NULL DEFAULT now(),

    confirmed_at                timestamptz,
    cancelled_at                timestamptz,

    -- Optional cancellation explanation.
    cancellation_reason         varchar(500),

    deleted_at                  timestamptz,

    CONSTRAINT reservations_property_fk
        FOREIGN KEY (property_id)
        REFERENCES properties (id)
        ON DELETE RESTRICT,

    CONSTRAINT reservations_room_type_property_fk
        FOREIGN KEY (
            room_type_id,
            property_id
        )
        REFERENCES room_types (
            id,
            property_id
        )
        ON DELETE RESTRICT,

    CONSTRAINT reservations_rate_plan_property_fk
        FOREIGN KEY (
            rate_plan_id,
            property_id
        )
        REFERENCES rate_plans (
            id,
            property_id
        )
        ON DELETE RESTRICT,

    CONSTRAINT reservations_confirmation_code_not_blank
        CHECK (
            length(trim(confirmation_code)) > 0
        ),

    CONSTRAINT reservations_status_valid
        CHECK (
            status IN (
                'PENDING',
                'CONFIRMED',
                'CANCELLED'
            )
        ),

    CONSTRAINT reservations_stay_dates_valid
        CHECK (
            check_out_date > check_in_date
        ),

    CONSTRAINT reservations_adults_positive
        CHECK (
            adults > 0
        ),

    CONSTRAINT reservations_children_nonnegative
        CHECK (
            children >= 0
        ),

    CONSTRAINT reservations_units_positive
        CHECK (
            units > 0
        ),

    CONSTRAINT reservations_guest_first_name_not_blank
        CHECK (
            length(trim(guest_first_name)) > 0
        ),

    CONSTRAINT reservations_guest_last_name_not_blank
        CHECK (
            length(trim(guest_last_name)) > 0
        ),

    CONSTRAINT reservations_guest_email_not_blank
        CHECK (
            guest_email IS NULL
            OR length(trim(guest_email)) > 0
        ),

    CONSTRAINT reservations_guest_phone_not_blank
        CHECK (
            guest_phone IS NULL
            OR length(trim(guest_phone)) > 0
        ),

    CONSTRAINT reservations_currency_format
        CHECK (
            currency ~ '^[A-Z]{3}$'
        ),

    CONSTRAINT reservations_accommodation_total_nonnegative
        CHECK (
            accommodation_total >= 0
        ),

    CONSTRAINT reservations_source_valid
        CHECK (
            source IN (
                'DIRECT',
                'STAFF',
                'PHONE',
                'WALK_IN',
                'OTA',
                'OTHER'
            )
        ),

    CONSTRAINT reservations_external_reference_not_blank
        CHECK (
            external_reference IS NULL
            OR length(trim(external_reference)) > 0
        ),

    CONSTRAINT reservations_confirmation_state_valid
        CHECK (
            (
                status = 'CONFIRMED'
                AND confirmed_at IS NOT NULL
                AND cancelled_at IS NULL
            )
            OR
            status <> 'CONFIRMED'
        ),

    CONSTRAINT reservations_cancellation_state_valid
        CHECK (
            (
                status = 'CANCELLED'
                AND cancelled_at IS NOT NULL
            )
            OR
            (
                status <> 'CANCELLED'
                AND cancelled_at IS NULL
            )
        ),

    CONSTRAINT reservations_cancellation_reason_state_valid
        CHECK (
            cancellation_reason IS NULL
            OR status = 'CANCELLED'
        ),

    CONSTRAINT reservations_cancellation_reason_not_blank
        CHECK (
            cancellation_reason IS NULL
            OR length(trim(cancellation_reason)) > 0
        ),

    CONSTRAINT reservations_deleted_requires_cancelled
        CHECK (
            deleted_at IS NULL
            OR status = 'CANCELLED'
        )
);


-- Confirmation references are unique inside one property.
CREATE UNIQUE INDEX reservations_property_confirmation_uidx
    ON reservations (
        property_id,
        confirmation_code
    )
    WHERE deleted_at IS NULL;


-- External provider references are optional, but when supplied they should not
-- identify multiple live reservations for the same property/source.
CREATE UNIQUE INDEX reservations_external_reference_uidx
    ON reservations (
        property_id,
        source,
        external_reference
    )
    WHERE external_reference IS NOT NULL
      AND deleted_at IS NULL;


CREATE INDEX reservations_property_status_idx
    ON reservations (
        property_id,
        status,
        check_in_date,
        check_out_date,
        id
    )
    WHERE deleted_at IS NULL;


CREATE INDEX reservations_room_type_stay_idx
    ON reservations (
        property_id,
        room_type_id,
        check_in_date,
        check_out_date,
        status,
        id
    )
    WHERE deleted_at IS NULL;


CREATE INDEX reservations_rate_plan_idx
    ON reservations (
        property_id,
        rate_plan_id,
        check_in_date,
        id
    )
    WHERE deleted_at IS NULL;


CREATE INDEX reservations_guest_email_idx
    ON reservations (
        property_id,
        lower(guest_email),
        check_in_date,
        id
    )
    WHERE guest_email IS NOT NULL
      AND deleted_at IS NULL;


-- Composite identity for reservation-owned child rows.
ALTER TABLE reservations
    ADD CONSTRAINT reservations_id_property_unique
    UNIQUE (
        id,
        property_id
    );


-- ==========================================================================
-- Reservation Nights
-- ==========================================================================
--
-- A reservation-night row is the authoritative dated inventory consumption
-- record.
--
-- This avoids repeatedly expanding reservation date ranges every time
-- availability needs committed inventory.
--
-- Only inventory-consuming reservation states should retain active night
-- records.
--
-- Initial service policy:
--
--     PENDING
--         may hold inventory while the booking workflow completes.
--
--     CONFIRMED
--         consumes inventory.
--
--     CANCELLED
--         consumes no inventory; its active night rows must be removed.
--
-- Which pending reservations should hold inventory, and for how long, is a
-- service/concurrency decision rather than a database CHECK constraint.

CREATE TABLE reservation_nights (
    reservation_id              varchar(32) NOT NULL,
    property_id                 varchar(32) NOT NULL,

    room_type_id                varchar(32) NOT NULL,

    stay_date                   date NOT NULL,

    units                       smallint NOT NULL DEFAULT 1,

    created_at                  timestamptz NOT NULL DEFAULT now(),

    PRIMARY KEY (
        reservation_id,
        stay_date
    ),

    CONSTRAINT reservation_nights_reservation_property_fk
        FOREIGN KEY (
            reservation_id,
            property_id
        )
        REFERENCES reservations (
            id,
            property_id
        )
        ON DELETE CASCADE,

    CONSTRAINT reservation_nights_room_type_property_fk
        FOREIGN KEY (
            room_type_id,
            property_id
        )
        REFERENCES room_types (
            id,
            property_id
        )
        ON DELETE RESTRICT,

    CONSTRAINT reservation_nights_units_positive
        CHECK (
            units > 0
        )
);


-- This is the key availability-consumption index.
--
-- Availability can aggregate:
--
--     SUM(units)
--
-- grouped by stay_date for:
--
--     property + room type + requested date interval

CREATE INDEX reservation_nights_consumption_idx
    ON reservation_nights (
        property_id,
        room_type_id,
        stay_date,
        reservation_id
    );


CREATE INDEX reservation_nights_reservation_idx
    ON reservation_nights (
        property_id,
        reservation_id,
        stay_date
    );


-- ==========================================================================
-- Reservation Price Nights
-- ==========================================================================
--
-- The reservation-level accommodation_total gives the accepted aggregate.
--
-- These rows preserve the nightly pricing breakdown that produced that total,
-- including occupancy supplements.
--
-- They are snapshots. They do not foreign-key to room_type_rates because rate
-- configuration may later be modified or retired without rewriting historical
-- reservation pricing.

CREATE TABLE reservation_price_nights (
    reservation_id              varchar(32) NOT NULL,
    property_id                 varchar(32) NOT NULL,

    stay_date                   date NOT NULL,

    currency                    varchar(3) NOT NULL,

    base_rate                   numeric(18,2) NOT NULL,
    occupancy_supplement        numeric(18,2) NOT NULL DEFAULT 0,
    total                       numeric(18,2) NOT NULL,

    created_at                  timestamptz NOT NULL DEFAULT now(),

    PRIMARY KEY (
        reservation_id,
        stay_date
    ),

    CONSTRAINT reservation_price_nights_reservation_property_fk
        FOREIGN KEY (
            reservation_id,
            property_id
        )
        REFERENCES reservations (
            id,
            property_id
        )
        ON DELETE CASCADE,

    CONSTRAINT reservation_price_nights_currency_format
        CHECK (
            currency ~ '^[A-Z]{3}$'
        ),

    CONSTRAINT reservation_price_nights_base_nonnegative
        CHECK (
            base_rate >= 0
        ),

    CONSTRAINT reservation_price_nights_supplement_nonnegative
        CHECK (
            occupancy_supplement >= 0
        ),

    CONSTRAINT reservation_price_nights_total_nonnegative
        CHECK (
            total >= 0
        ),

    CONSTRAINT reservation_price_nights_total_consistent
        CHECK (
            total = base_rate + occupancy_supplement
        )
);


CREATE INDEX reservation_price_nights_reservation_idx
    ON reservation_price_nights (
        property_id,
        reservation_id,
        stay_date
    );


COMMIT;
