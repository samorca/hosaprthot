BEGIN;

-- ==========================================================================
-- Rate Plans
-- ==========================================================================
--
-- A rate plan describes the commercial rules under which accommodation is
-- sold.
--
-- Examples:
--
--     Standard Flexible
--     Non-Refundable
--     Bed & Breakfast
--     Corporate
--
-- The plan itself does not contain the nightly room price. Actual prices are
-- attached to room types through room_type_rates.

CREATE TABLE rate_plans (
    id                      varchar(32) PRIMARY KEY,

    property_id             varchar(32) NOT NULL,

    name                    varchar(150) NOT NULL,
    code                    varchar(64) NOT NULL,

    description             text,

    status                  varchar(32) NOT NULL DEFAULT 'ACTIVE',

    -- Currency is explicit here rather than inferred at query time from the
    -- property. This makes historical and future pricing records
    -- self-describing if property configuration changes later.
    currency                varchar(3) NOT NULL,

    -- Sell restrictions.
    minimum_nights          smallint NOT NULL DEFAULT 1,
    maximum_nights          smallint,

    -- Booking window.
    --
    -- NULL maximum_advance_days means no plan-specific upper restriction.
    minimum_advance_days    integer NOT NULL DEFAULT 0,
    maximum_advance_days    integer,

    -- Simple inclusion markers owned by pricing.
    --
    -- More detailed meal packages or bundled services can become dedicated
    -- domains later.
    breakfast_included      boolean NOT NULL DEFAULT false,

    -- Cancellation/refund semantics.
    refundable              boolean NOT NULL DEFAULT true,

    -- Optional guest-facing rate-plan policy text.
    cancellation_policy     text,

    public_visible          boolean NOT NULL DEFAULT false,

    sort_order              integer NOT NULL DEFAULT 0,

    created_at              timestamptz NOT NULL DEFAULT now(),
    updated_at              timestamptz NOT NULL DEFAULT now(),

    deactivated_at          timestamptz,
    deleted_at              timestamptz,

    CONSTRAINT rate_plans_property_fk
        FOREIGN KEY (property_id)
        REFERENCES properties (id)
        ON DELETE RESTRICT,

    CONSTRAINT rate_plans_name_not_blank
        CHECK (
            length(trim(name)) > 0
        ),

    CONSTRAINT rate_plans_code_not_blank
        CHECK (
            length(trim(code)) > 0
        ),

    CONSTRAINT rate_plans_code_lowercase
        CHECK (
            code = lower(code)
        ),

    CONSTRAINT rate_plans_code_format
        CHECK (
            code ~ '^[a-z0-9]+(?:[._-][a-z0-9]+)*$'
        ),

    CONSTRAINT rate_plans_status_valid
        CHECK (
            status IN (
                'ACTIVE',
                'INACTIVE'
            )
        ),

    CONSTRAINT rate_plans_currency_format
        CHECK (
            currency ~ '^[A-Z]{3}$'
        ),

    CONSTRAINT rate_plans_minimum_nights_positive
        CHECK (
            minimum_nights > 0
        ),

    CONSTRAINT rate_plans_maximum_nights_positive
        CHECK (
            maximum_nights IS NULL
            OR maximum_nights > 0
        ),

    CONSTRAINT rate_plans_night_range_valid
        CHECK (
            maximum_nights IS NULL
            OR maximum_nights >= minimum_nights
        ),

    CONSTRAINT rate_plans_minimum_advance_nonnegative
        CHECK (
            minimum_advance_days >= 0
        ),

    CONSTRAINT rate_plans_maximum_advance_nonnegative
        CHECK (
            maximum_advance_days IS NULL
            OR maximum_advance_days >= 0
        ),

    CONSTRAINT rate_plans_advance_range_valid
        CHECK (
            maximum_advance_days IS NULL
            OR maximum_advance_days >= minimum_advance_days
        ),

    CONSTRAINT rate_plans_sort_order_nonnegative
        CHECK (
            sort_order >= 0
        ),

    CONSTRAINT rate_plans_deleted_requires_deactivation
        CHECK (
            deleted_at IS NULL
            OR deactivated_at IS NOT NULL
        )
);


CREATE UNIQUE INDEX rate_plans_property_name_uidx
    ON rate_plans (
        property_id,
        lower(name)
    )
    WHERE deleted_at IS NULL;


CREATE UNIQUE INDEX rate_plans_property_code_uidx
    ON rate_plans (
        property_id,
        code
    )
    WHERE deleted_at IS NULL;


CREATE INDEX rate_plans_property_status_idx
    ON rate_plans (
        property_id,
        status,
        sort_order,
        name,
        id
    )
    WHERE deleted_at IS NULL;


CREATE INDEX rate_plans_public_idx
    ON rate_plans (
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
-- Composite identity for property-safe foreign keys
-- ==========================================================================

ALTER TABLE rate_plans
    ADD CONSTRAINT rate_plans_id_property_unique
    UNIQUE (
        id,
        property_id
    );


-- ==========================================================================
-- Room-Type Rates
-- ==========================================================================
--
-- A row represents the nightly price for one:
--
--     property
--     + room type
--     + rate plan
--     + date interval
--
-- Date intervals use start_date inclusive and end_date exclusive.
--
-- Example:
--
--     start_date = 2026-12-01
--     end_date   = 2026-12-20
--
-- applies to nights:
--
--     Dec 1 ... Dec 19
--
-- This convention makes adjacent pricing periods straightforward:
--
--     [Dec 1, Dec 20)
--     [Dec 20, Jan 10)

CREATE TABLE room_type_rates (
    id                      varchar(32) PRIMARY KEY,

    property_id             varchar(32) NOT NULL,

    room_type_id            varchar(32) NOT NULL,
    rate_plan_id            varchar(32) NOT NULL,

    start_date              date NOT NULL,
    end_date                date NOT NULL,

    -- Exact amount per room night.
    nightly_rate            numeric(18,2) NOT NULL,

    -- Currency is copied from the rate plan when the rate is created.
    --
    -- Application/service validation must ensure the rate currency and rate
    -- plan currency agree.
    currency                varchar(3) NOT NULL,

    -- Optional occupancy-related supplements.
    --
    -- These are additional amounts, not replacement nightly rates.
    additional_adult_rate   numeric(18,2) NOT NULL DEFAULT 0,
    additional_child_rate   numeric(18,2) NOT NULL DEFAULT 0,

    -- Number of adults/children included in nightly_rate before supplements
    -- apply. Actual occupancy must still respect room-type capacity.
    included_adults         smallint NOT NULL DEFAULT 1,
    included_children       smallint NOT NULL DEFAULT 0,

    status                  varchar(32) NOT NULL DEFAULT 'ACTIVE',

    created_at              timestamptz NOT NULL DEFAULT now(),
    updated_at              timestamptz NOT NULL DEFAULT now(),

    deactivated_at          timestamptz,
    deleted_at              timestamptz,

    CONSTRAINT room_type_rates_property_fk
        FOREIGN KEY (property_id)
        REFERENCES properties (id)
        ON DELETE RESTRICT,

    CONSTRAINT room_type_rates_room_type_property_fk
        FOREIGN KEY (
            room_type_id,
            property_id
        )
        REFERENCES room_types (
            id,
            property_id
        )
        ON DELETE RESTRICT,

    CONSTRAINT room_type_rates_rate_plan_property_fk
        FOREIGN KEY (
            rate_plan_id,
            property_id
        )
        REFERENCES rate_plans (
            id,
            property_id
        )
        ON DELETE RESTRICT,

    CONSTRAINT room_type_rates_date_range_valid
        CHECK (
            end_date > start_date
        ),

    CONSTRAINT room_type_rates_nightly_rate_nonnegative
        CHECK (
            nightly_rate >= 0
        ),

    CONSTRAINT room_type_rates_adult_rate_nonnegative
        CHECK (
            additional_adult_rate >= 0
        ),

    CONSTRAINT room_type_rates_child_rate_nonnegative
        CHECK (
            additional_child_rate >= 0
        ),

    CONSTRAINT room_type_rates_currency_format
        CHECK (
            currency ~ '^[A-Z]{3}$'
        ),

    CONSTRAINT room_type_rates_included_adults_positive
        CHECK (
            included_adults > 0
        ),

    CONSTRAINT room_type_rates_included_children_nonnegative
        CHECK (
            included_children >= 0
        ),

    CONSTRAINT room_type_rates_status_valid
        CHECK (
            status IN (
                'ACTIVE',
                'INACTIVE'
            )
        ),

    CONSTRAINT room_type_rates_deleted_requires_deactivation
        CHECK (
            deleted_at IS NULL
            OR deactivated_at IS NOT NULL
        )
);


-- Prevent duplicate records for the exact same business interval.
--
-- This does not yet prevent partially overlapping intervals. That policy is
-- intentionally handled by the pricing service because later pricing models
-- may introduce priorities, overrides, promotional rates, or derived prices.
CREATE UNIQUE INDEX room_type_rates_business_interval_uidx
    ON room_type_rates (
        property_id,
        room_type_id,
        rate_plan_id,
        start_date,
        end_date
    )
    WHERE deleted_at IS NULL;


-- Primary nightly-price lookup.
CREATE INDEX room_type_rates_lookup_idx
    ON room_type_rates (
        property_id,
        room_type_id,
        rate_plan_id,
        start_date,
        end_date
    )
    WHERE status = 'ACTIVE'
      AND deactivated_at IS NULL
      AND deleted_at IS NULL;


-- Useful when resolving all public rate-plan candidates for a room type and
-- requested stay dates.
CREATE INDEX room_type_rates_room_type_dates_idx
    ON room_type_rates (
        property_id,
        room_type_id,
        start_date,
        end_date,
        rate_plan_id
    )
    WHERE status = 'ACTIVE'
      AND deactivated_at IS NULL
      AND deleted_at IS NULL;


-- Rate-plan administration lookup.
CREATE INDEX room_type_rates_rate_plan_idx
    ON room_type_rates (
        property_id,
        rate_plan_id,
        start_date,
        end_date,
        room_type_id
    )
    WHERE deleted_at IS NULL;


COMMIT;
