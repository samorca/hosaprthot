BEGIN;

-- ==========================================================================
-- Payments
-- ==========================================================================
--
-- A payment represents one money-collection lifecycle.
--
-- Billing owns:
--
--     what is owed
--
-- Payments owns:
--
--     how money was collected
--     provider references
--     processing lifecycle
--     refunds
--     invoice allocations
--
-- Monetary values use integer minor units, matching the billing domain.

CREATE TABLE payments (
    id                          varchar(32) PRIMARY KEY,

    property_id                 varchar(32) NOT NULL,

    -- Optional guest/customer profile associated with the payment.
    guest_id                    varchar(32),

    status                      varchar(32) NOT NULL DEFAULT 'PENDING',

    method                      varchar(32) NOT NULL,

    currency                    varchar(3) NOT NULL,

    amount_minor                bigint NOT NULL,

    -- Aggregate successful refund amount.
    refunded_minor              bigint NOT NULL DEFAULT 0,

    -- Amount remaining after successful refunds.
    net_minor                   bigint NOT NULL,

    -- Provider abstraction.
    --
    -- provider identifies the integration, for example STRIPE or PAYSTACK.
    -- provider_payment_id contains the provider-side payment/transaction ID.
    provider                    varchar(64),
    provider_payment_id         varchar(255),

    -- Caller-supplied idempotency identity.
    --
    -- This prevents accidental duplicate payment creation within one
    -- property for a retried request.
    idempotency_key             varchar(255),

    description                 text,

    failure_code                varchar(128),
    failure_message             text,

    created_at                  timestamptz NOT NULL DEFAULT now(),
    updated_at                  timestamptz NOT NULL DEFAULT now(),

    processing_at               timestamptz,
    succeeded_at                timestamptz,
    failed_at                   timestamptz,
    cancelled_at                timestamptz,

    deleted_at                  timestamptz,

    CONSTRAINT payments_property_fk
        FOREIGN KEY (property_id)
        REFERENCES properties (id)
        ON DELETE RESTRICT,

    CONSTRAINT payments_status_valid
        CHECK (
            status IN (
                'PENDING',
                'PROCESSING',
                'SUCCEEDED',
                'FAILED',
                'CANCELLED'
            )
        ),

    CONSTRAINT payments_method_valid
        CHECK (
            method IN (
                'CARD',
                'CASH',
                'BANK_TRANSFER',
                'MOBILE_MONEY',
                'OTHER'
            )
        ),

    CONSTRAINT payments_currency_valid
        CHECK (
            currency ~ '^[A-Z]{3}$'
        ),

    CONSTRAINT payments_amount_positive
        CHECK (
            amount_minor > 0
        ),

    CONSTRAINT payments_refunded_nonnegative
        CHECK (
            refunded_minor >= 0
        ),

    CONSTRAINT payments_refunded_not_greater_than_amount
        CHECK (
            refunded_minor <= amount_minor
        ),

    CONSTRAINT payments_net_calculation
        CHECK (
            net_minor =
                amount_minor
                - refunded_minor
        ),

    CONSTRAINT payments_provider_pair_valid
        CHECK (
            (
                provider IS NULL
                AND provider_payment_id IS NULL
            )
            OR (
                provider IS NOT NULL
                AND provider_payment_id IS NOT NULL
                AND length(trim(provider)) > 0
                AND length(trim(provider_payment_id)) > 0
            )
        ),

    CONSTRAINT payments_idempotency_key_not_blank
        CHECK (
            idempotency_key IS NULL
            OR length(trim(idempotency_key)) > 0
        ),

    CONSTRAINT payments_description_not_blank
        CHECK (
            description IS NULL
            OR length(trim(description)) > 0
        ),

    CONSTRAINT payments_pending_state_valid
        CHECK (
            status <> 'PENDING'
            OR (
                processing_at IS NULL
                AND succeeded_at IS NULL
                AND failed_at IS NULL
                AND cancelled_at IS NULL
            )
        ),

    CONSTRAINT payments_processing_state_valid
        CHECK (
            status <> 'PROCESSING'
            OR (
                processing_at IS NOT NULL
                AND succeeded_at IS NULL
                AND failed_at IS NULL
                AND cancelled_at IS NULL
            )
        ),

    CONSTRAINT payments_succeeded_state_valid
        CHECK (
            status <> 'SUCCEEDED'
            OR (
                processing_at IS NOT NULL
                AND succeeded_at IS NOT NULL
                AND failed_at IS NULL
                AND cancelled_at IS NULL
            )
        ),

    CONSTRAINT payments_failed_state_valid
        CHECK (
            status <> 'FAILED'
            OR (
                failed_at IS NOT NULL
                AND succeeded_at IS NULL
                AND cancelled_at IS NULL
            )
        ),

    CONSTRAINT payments_cancelled_state_valid
        CHECK (
            status <> 'CANCELLED'
            OR (
                cancelled_at IS NOT NULL
                AND succeeded_at IS NULL
                AND failed_at IS NULL
            )
        ),

    CONSTRAINT payments_failure_fields_valid
        CHECK (
            (
                status = 'FAILED'
                AND (
                    failure_code IS NOT NULL
                    OR failure_message IS NOT NULL
                )
            )
            OR (
                status <> 'FAILED'
                AND failure_code IS NULL
                AND failure_message IS NULL
            )
        ),

    CONSTRAINT payments_processing_chronology
        CHECK (
            processing_at IS NULL
            OR processing_at >= created_at
        ),

    CONSTRAINT payments_success_chronology
        CHECK (
            succeeded_at IS NULL
            OR processing_at IS NULL
            OR succeeded_at >= processing_at
        )
);


-- Caller idempotency is scoped per property.
CREATE UNIQUE INDEX payments_property_idempotency_uidx
    ON payments (
        property_id,
        idempotency_key
    )
    WHERE idempotency_key IS NOT NULL
      AND deleted_at IS NULL;


-- A provider transaction/reference must not be imported twice.
CREATE UNIQUE INDEX payments_provider_reference_uidx
    ON payments (
        provider,
        provider_payment_id
    )
    WHERE provider IS NOT NULL
      AND provider_payment_id IS NOT NULL
      AND deleted_at IS NULL;


CREATE INDEX payments_property_status_idx
    ON payments (
        property_id,
        status,
        created_at,
        id
    )
    WHERE deleted_at IS NULL;


CREATE INDEX payments_guest_idx
    ON payments (
        property_id,
        guest_id,
        created_at,
        id
    )
    WHERE guest_id IS NOT NULL
      AND deleted_at IS NULL;


CREATE INDEX payments_processing_idx
    ON payments (
        property_id,
        processing_at,
        id
    )
    WHERE status = 'PROCESSING'
      AND deleted_at IS NULL;


CREATE INDEX payments_success_idx
    ON payments (
        property_id,
        succeeded_at,
        id
    )
    WHERE status = 'SUCCEEDED'
      AND deleted_at IS NULL;


ALTER TABLE payments
    ADD CONSTRAINT payments_id_property_unique
    UNIQUE (
        id,
        property_id
    );


-- ==========================================================================
-- Payment Allocations
-- ==========================================================================
--
-- One successful payment may be allocated to one or more invoices.
--
-- This is separate from the provider payment itself because:
--
--     payment amount != necessarily one invoice amount
--
-- A payment could eventually cover several invoices, and an invoice could be
-- covered by several payments.
--
-- Billing receives the successful allocation projection after this record is
-- authoritatively created.

CREATE TABLE payment_allocations (
    id                          varchar(32) PRIMARY KEY,

    property_id                 varchar(32) NOT NULL,

    payment_id                  varchar(32) NOT NULL,
    invoice_id                  varchar(32) NOT NULL,

    amount_minor                bigint NOT NULL,

    created_at                  timestamptz NOT NULL DEFAULT now(),

    deleted_at                  timestamptz,

    CONSTRAINT payment_allocations_payment_property_fk
        FOREIGN KEY (
            payment_id,
            property_id
        )
        REFERENCES payments (
            id,
            property_id
        )
        ON DELETE RESTRICT,

    CONSTRAINT payment_allocations_invoice_property_fk
        FOREIGN KEY (
            invoice_id,
            property_id
        )
        REFERENCES invoices (
            id,
            property_id
        )
        ON DELETE RESTRICT,

    CONSTRAINT payment_allocations_amount_positive
        CHECK (
            amount_minor > 0
        )
);


CREATE INDEX payment_allocations_payment_idx
    ON payment_allocations (
        property_id,
        payment_id,
        created_at,
        id
    )
    WHERE deleted_at IS NULL;


CREATE INDEX payment_allocations_invoice_idx
    ON payment_allocations (
        property_id,
        invoice_id,
        created_at,
        id
    )
    WHERE deleted_at IS NULL;


-- Prevent the same live payment/invoice pairing from being accidentally
-- inserted twice. Additional allocation to the same invoice should update the
-- existing allocation through an explicit service workflow rather than create
-- ambiguous duplicate rows.
CREATE UNIQUE INDEX payment_allocations_payment_invoice_uidx
    ON payment_allocations (
        property_id,
        payment_id,
        invoice_id
    )
    WHERE deleted_at IS NULL;


-- ==========================================================================
-- Refunds
-- ==========================================================================
--
-- Refunds are separate records.
--
-- A successful payment remains SUCCEEDED after a refund. This preserves the
-- historical fact that payment collection originally succeeded and supports
-- partial or multiple refunds.

CREATE TABLE payment_refunds (
    id                          varchar(32) PRIMARY KEY,

    property_id                 varchar(32) NOT NULL,
    payment_id                  varchar(32) NOT NULL,

    status                      varchar(32) NOT NULL DEFAULT 'PENDING',

    amount_minor                bigint NOT NULL,

    reason                      text,

    provider_refund_id          varchar(255),

    idempotency_key             varchar(255),

    failure_code                varchar(128),
    failure_message             text,

    created_at                  timestamptz NOT NULL DEFAULT now(),
    updated_at                  timestamptz NOT NULL DEFAULT now(),

    processing_at               timestamptz,
    succeeded_at                timestamptz,
    failed_at                   timestamptz,
    cancelled_at                timestamptz,

    deleted_at                  timestamptz,

    CONSTRAINT payment_refunds_payment_property_fk
        FOREIGN KEY (
            payment_id,
            property_id
        )
        REFERENCES payments (
            id,
            property_id
        )
        ON DELETE RESTRICT,

    CONSTRAINT payment_refunds_status_valid
        CHECK (
            status IN (
                'PENDING',
                'PROCESSING',
                'SUCCEEDED',
                'FAILED',
                'CANCELLED'
            )
        ),

    CONSTRAINT payment_refunds_amount_positive
        CHECK (
            amount_minor > 0
        ),

    CONSTRAINT payment_refunds_reason_not_blank
        CHECK (
            reason IS NULL
            OR length(trim(reason)) > 0
        ),

    CONSTRAINT payment_refunds_provider_ref_not_blank
        CHECK (
            provider_refund_id IS NULL
            OR length(trim(provider_refund_id)) > 0
        ),

    CONSTRAINT payment_refunds_idempotency_not_blank
        CHECK (
            idempotency_key IS NULL
            OR length(trim(idempotency_key)) > 0
        ),

    CONSTRAINT payment_refunds_pending_state_valid
        CHECK (
            status <> 'PENDING'
            OR (
                processing_at IS NULL
                AND succeeded_at IS NULL
                AND failed_at IS NULL
                AND cancelled_at IS NULL
            )
        ),

    CONSTRAINT payment_refunds_processing_state_valid
        CHECK (
            status <> 'PROCESSING'
            OR (
                processing_at IS NOT NULL
                AND succeeded_at IS NULL
                AND failed_at IS NULL
                AND cancelled_at IS NULL
            )
        ),

    CONSTRAINT payment_refunds_succeeded_state_valid
        CHECK (
            status <> 'SUCCEEDED'
            OR (
                processing_at IS NOT NULL
                AND succeeded_at IS NOT NULL
                AND failed_at IS NULL
                AND cancelled_at IS NULL
            )
        ),

    CONSTRAINT payment_refunds_failed_state_valid
        CHECK (
            status <> 'FAILED'
            OR (
                failed_at IS NOT NULL
                AND succeeded_at IS NULL
                AND cancelled_at IS NULL
            )
        ),

    CONSTRAINT payment_refunds_cancelled_state_valid
        CHECK (
            status <> 'CANCELLED'
            OR (
                cancelled_at IS NOT NULL
                AND succeeded_at IS NULL
                AND failed_at IS NULL
            )
        ),

    CONSTRAINT payment_refunds_failure_fields_valid
        CHECK (
            (
                status = 'FAILED'
                AND (
                    failure_code IS NOT NULL
                    OR failure_message IS NOT NULL
                )
            )
            OR (
                status <> 'FAILED'
                AND failure_code IS NULL
                AND failure_message IS NULL
            )
        ),

    CONSTRAINT payment_refunds_processing_chronology
        CHECK (
            processing_at IS NULL
            OR processing_at >= created_at
        ),

    CONSTRAINT payment_refunds_success_chronology
        CHECK (
            succeeded_at IS NULL
            OR processing_at IS NULL
            OR succeeded_at >= processing_at
        )
);


CREATE UNIQUE INDEX payment_refunds_property_idempotency_uidx
    ON payment_refunds (
        property_id,
        idempotency_key
    )
    WHERE idempotency_key IS NOT NULL
      AND deleted_at IS NULL;


-- Provider refund references are unique where supplied.
CREATE UNIQUE INDEX payment_refunds_provider_reference_uidx
    ON payment_refunds (
        provider_refund_id
    )
    WHERE provider_refund_id IS NOT NULL
      AND deleted_at IS NULL;


CREATE INDEX payment_refunds_payment_idx
    ON payment_refunds (
        property_id,
        payment_id,
        created_at,
        id
    )
    WHERE deleted_at IS NULL;


CREATE INDEX payment_refunds_status_idx
    ON payment_refunds (
        property_id,
        status,
        created_at,
        id
    )
    WHERE deleted_at IS NULL;


COMMIT;
