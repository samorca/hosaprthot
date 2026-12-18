BEGIN;

-- ==========================================================================
-- Invoices
-- ==========================================================================
--
-- Billing answers:
--
--     "What is owed?"
--
-- Payment collection, provider transactions, refunds, and settlement belong
-- to the payments domain.
--
-- Monetary amounts are stored in minor units:
--
--     ZAR 123.45 -> 12345
--     USD  10.00 -> 1000
--
-- The currency column identifies how those minor units are interpreted.

CREATE TABLE invoices (
    id                          varchar(32) PRIMARY KEY,

    property_id                 varchar(32) NOT NULL,

    -- An invoice may originate from a reservation, a stay, or both.
    reservation_id              varchar(32),
    stay_id                     varchar(32),

    -- Optional reusable guest profile.
    guest_id                    varchar(32),

    invoice_number              varchar(64) NOT NULL,

    status                      varchar(32) NOT NULL DEFAULT 'DRAFT',

    -- ISO-style three-letter currency code such as ZAR, USD, EUR.
    currency                    varchar(3) NOT NULL,

    -- Materialized totals in minor currency units.
    subtotal_minor              bigint NOT NULL DEFAULT 0,
    discount_minor              bigint NOT NULL DEFAULT 0,
    tax_minor                   bigint NOT NULL DEFAULT 0,
    total_minor                 bigint NOT NULL DEFAULT 0,

    -- Payment-domain projection.
    --
    -- Billing stores the aggregate amount allocated to this invoice, while
    -- payment attempts/provider transactions remain in internal/payments.
    paid_minor                  bigint NOT NULL DEFAULT 0,

    balance_minor               bigint NOT NULL DEFAULT 0,

    notes                       text,

    issued_at                   timestamptz,
    due_at                      timestamptz,

    voided_at                   timestamptz,

    created_at                  timestamptz NOT NULL DEFAULT now(),
    updated_at                  timestamptz NOT NULL DEFAULT now(),

    deleted_at                  timestamptz,

    CONSTRAINT invoices_property_fk
        FOREIGN KEY (property_id)
        REFERENCES properties (id)
        ON DELETE RESTRICT,

    CONSTRAINT invoices_invoice_number_not_blank
        CHECK (
            length(trim(invoice_number)) > 0
        ),

    CONSTRAINT invoices_currency_valid
        CHECK (
            currency ~ '^[A-Z]{3}$'
        ),

    CONSTRAINT invoices_status_valid
        CHECK (
            status IN (
                'DRAFT',
                'ISSUED',
                'PARTIALLY_PAID',
                'PAID',
                'VOID'
            )
        ),

    CONSTRAINT invoices_amounts_nonnegative
        CHECK (
            subtotal_minor >= 0
            AND discount_minor >= 0
            AND tax_minor >= 0
            AND total_minor >= 0
            AND paid_minor >= 0
            AND balance_minor >= 0
        ),

    CONSTRAINT invoices_discount_not_greater_than_subtotal
        CHECK (
            discount_minor <= subtotal_minor
        ),

    CONSTRAINT invoices_total_calculation
        CHECK (
            total_minor =
                subtotal_minor
                - discount_minor
                + tax_minor
        ),

    CONSTRAINT invoices_paid_not_greater_than_total
        CHECK (
            paid_minor <= total_minor
        ),

    CONSTRAINT invoices_balance_calculation
        CHECK (
            balance_minor =
                total_minor
                - paid_minor
        ),

    CONSTRAINT invoices_notes_not_blank
        CHECK (
            notes IS NULL
            OR length(trim(notes)) > 0
        ),

    CONSTRAINT invoices_due_after_issue
        CHECK (
            due_at IS NULL
            OR issued_at IS NULL
            OR due_at >= issued_at
        ),

    CONSTRAINT invoices_issue_state_valid
        CHECK (
            (
                status = 'DRAFT'
                AND issued_at IS NULL
            )
            OR (
                status IN (
                    'ISSUED',
                    'PARTIALLY_PAID',
                    'PAID'
                )
                AND issued_at IS NOT NULL
                AND voided_at IS NULL
            )
            OR status = 'VOID'
        ),

    CONSTRAINT invoices_void_state_valid
        CHECK (
            (
                status = 'VOID'
                AND voided_at IS NOT NULL
            )
            OR (
                status <> 'VOID'
                AND voided_at IS NULL
            )
        ),

    CONSTRAINT invoices_partially_paid_state_valid
        CHECK (
            status <> 'PARTIALLY_PAID'
            OR (
                paid_minor > 0
                AND paid_minor < total_minor
                AND balance_minor > 0
            )
        ),

    CONSTRAINT invoices_paid_state_valid
        CHECK (
            status <> 'PAID'
            OR (
                paid_minor = total_minor
                AND balance_minor = 0
            )
        )
);


-- Invoice numbers are unique within one property rather than globally.
CREATE UNIQUE INDEX invoices_property_number_uidx
    ON invoices (
        property_id,
        invoice_number
    )
    WHERE deleted_at IS NULL;


CREATE INDEX invoices_property_status_idx
    ON invoices (
        property_id,
        status,
        created_at,
        id
    )
    WHERE deleted_at IS NULL;


CREATE INDEX invoices_reservation_idx
    ON invoices (
        property_id,
        reservation_id,
        created_at,
        id
    )
    WHERE reservation_id IS NOT NULL
      AND deleted_at IS NULL;


CREATE INDEX invoices_stay_idx
    ON invoices (
        property_id,
        stay_id,
        created_at,
        id
    )
    WHERE stay_id IS NOT NULL
      AND deleted_at IS NULL;


CREATE INDEX invoices_guest_idx
    ON invoices (
        property_id,
        guest_id,
        created_at,
        id
    )
    WHERE guest_id IS NOT NULL
      AND deleted_at IS NULL;


CREATE INDEX invoices_outstanding_idx
    ON invoices (
        property_id,
        due_at,
        created_at,
        id
    )
    WHERE status IN (
        'ISSUED',
        'PARTIALLY_PAID'
    )
      AND balance_minor > 0
      AND deleted_at IS NULL;


ALTER TABLE invoices
    ADD CONSTRAINT invoices_id_property_unique
    UNIQUE (
        id,
        property_id
    );


-- ==========================================================================
-- Invoice Line Items
-- ==========================================================================
--
-- Line items are the source of invoice subtotal/tax/discount calculation.
--
-- The invoice totals are materialized on invoices so callers do not need to
-- recalculate the billing state every time an invoice is read.

CREATE TABLE invoice_line_items (
    id                          varchar(32) PRIMARY KEY,

    invoice_id                  varchar(32) NOT NULL,
    property_id                 varchar(32) NOT NULL,

    line_type                   varchar(32) NOT NULL DEFAULT 'CHARGE',

    description                 varchar(500) NOT NULL,

    quantity                    numeric(12, 4) NOT NULL DEFAULT 1,

    unit_amount_minor           bigint NOT NULL,

    -- Base amount before discount/tax.
    amount_minor                bigint NOT NULL,

    discount_minor              bigint NOT NULL DEFAULT 0,
    tax_minor                   bigint NOT NULL DEFAULT 0,

    -- Final line total:
    --
    -- amount - discount + tax
    total_minor                 bigint NOT NULL,

    -- Optional external/domain source information.
    source_type                 varchar(64),
    source_id                   varchar(64),

    service_date                date,

    created_at                  timestamptz NOT NULL DEFAULT now(),
    updated_at                  timestamptz NOT NULL DEFAULT now(),

    deleted_at                  timestamptz,

    CONSTRAINT invoice_line_items_invoice_property_fk
        FOREIGN KEY (
            invoice_id,
            property_id
        )
        REFERENCES invoices (
            id,
            property_id
        )
        ON DELETE RESTRICT,

    CONSTRAINT invoice_line_items_type_valid
        CHECK (
            line_type IN (
                'CHARGE',
                'ADJUSTMENT'
            )
        ),

    CONSTRAINT invoice_line_items_description_not_blank
        CHECK (
            length(trim(description)) > 0
        ),

    CONSTRAINT invoice_line_items_quantity_positive
        CHECK (
            quantity > 0
        ),

    CONSTRAINT invoice_line_items_unit_amount_nonnegative
        CHECK (
            unit_amount_minor >= 0
        ),

    CONSTRAINT invoice_line_items_amounts_nonnegative
        CHECK (
            amount_minor >= 0
            AND discount_minor >= 0
            AND tax_minor >= 0
            AND total_minor >= 0
        ),

    CONSTRAINT invoice_line_items_discount_valid
        CHECK (
            discount_minor <= amount_minor
        ),

    CONSTRAINT invoice_line_items_total_calculation
        CHECK (
            total_minor =
                amount_minor
                - discount_minor
                + tax_minor
        ),

    CONSTRAINT invoice_line_items_source_pair_valid
        CHECK (
            (
                source_type IS NULL
                AND source_id IS NULL
            )
            OR (
                source_type IS NOT NULL
                AND source_id IS NOT NULL
                AND length(trim(source_type)) > 0
                AND length(trim(source_id)) > 0
            )
        )
);


CREATE INDEX invoice_line_items_invoice_idx
    ON invoice_line_items (
        property_id,
        invoice_id,
        created_at,
        id
    )
    WHERE deleted_at IS NULL;


CREATE INDEX invoice_line_items_source_idx
    ON invoice_line_items (
        property_id,
        source_type,
        source_id,
        id
    )
    WHERE source_type IS NOT NULL
      AND source_id IS NOT NULL
      AND deleted_at IS NULL;


CREATE INDEX invoice_line_items_service_date_idx
    ON invoice_line_items (
        property_id,
        service_date,
        invoice_id,
        id
    )
    WHERE service_date IS NOT NULL
      AND deleted_at IS NULL;


-- ==========================================================================
-- Invoice Adjustments
-- ==========================================================================
--
-- Explicit adjustment records provide an administrative/audit trail for
-- invoice-level discount or correction changes without mixing them with
-- payment/refund history.

CREATE TABLE invoice_adjustments (
    id                          varchar(32) PRIMARY KEY,

    invoice_id                  varchar(32) NOT NULL,
    property_id                 varchar(32) NOT NULL,

    adjustment_type             varchar(32) NOT NULL,

    amount_minor                bigint NOT NULL,

    reason                      varchar(500) NOT NULL,

    created_at                  timestamptz NOT NULL DEFAULT now(),

    deleted_at                  timestamptz,

    CONSTRAINT invoice_adjustments_invoice_property_fk
        FOREIGN KEY (
            invoice_id,
            property_id
        )
        REFERENCES invoices (
            id,
            property_id
        )
        ON DELETE RESTRICT,

    CONSTRAINT invoice_adjustments_type_valid
        CHECK (
            adjustment_type IN (
                'DISCOUNT',
                'CREDIT',
                'DEBIT'
            )
        ),

    CONSTRAINT invoice_adjustments_amount_positive
        CHECK (
            amount_minor > 0
        ),

    CONSTRAINT invoice_adjustments_reason_not_blank
        CHECK (
            length(trim(reason)) > 0
        )
);


CREATE INDEX invoice_adjustments_invoice_idx
    ON invoice_adjustments (
        property_id,
        invoice_id,
        created_at,
        id
    )
    WHERE deleted_at IS NULL;


COMMIT;
