BEGIN;

-- ==========================================================================
-- Notification Templates
-- ==========================================================================
--
-- Templates define reusable rendering instructions.
--
-- The notification record itself stores the rendered subject/body so a queued
-- notification remains historically stable even if its source template is
-- changed later.

CREATE TABLE notification_templates (
    id                          varchar(32) PRIMARY KEY,

    -- NULL means the template is system/global.
    property_id                 varchar(32),

    name                        varchar(128) NOT NULL,

    channel                     varchar(32) NOT NULL,

    subject_template            text,

    text_template               text NOT NULL,

    html_template               text,

    active                      boolean NOT NULL DEFAULT true,

    created_at                  timestamptz NOT NULL DEFAULT now(),
    updated_at                  timestamptz NOT NULL DEFAULT now(),

    deleted_at                  timestamptz,

    CONSTRAINT notification_templates_property_fk
        FOREIGN KEY (property_id)
        REFERENCES properties (id)
        ON DELETE RESTRICT,

    CONSTRAINT notification_templates_name_not_blank
        CHECK (
            length(trim(name)) > 0
        ),

    CONSTRAINT notification_templates_channel_valid
        CHECK (
            channel IN (
                'EMAIL'
            )
        ),

    CONSTRAINT notification_templates_subject_valid
        CHECK (
            subject_template IS NULL
            OR length(trim(subject_template)) > 0
        ),

    CONSTRAINT notification_templates_text_not_blank
        CHECK (
            length(trim(text_template)) > 0
        ),

    CONSTRAINT notification_templates_html_not_blank
        CHECK (
            html_template IS NULL
            OR length(trim(html_template)) > 0
        ),

    CONSTRAINT notification_templates_email_subject_required
        CHECK (
            channel <> 'EMAIL'
            OR (
                subject_template IS NOT NULL
                AND length(trim(subject_template)) > 0
            )
        )
);


-- Global template names must be unique among live rows.
CREATE UNIQUE INDEX notification_templates_global_name_uidx
    ON notification_templates (
        channel,
        name
    )
    WHERE property_id IS NULL
      AND deleted_at IS NULL;


-- Property templates may override/use their own names independently.
CREATE UNIQUE INDEX notification_templates_property_name_uidx
    ON notification_templates (
        property_id,
        channel,
        name
    )
    WHERE property_id IS NOT NULL
      AND deleted_at IS NULL;


CREATE INDEX notification_templates_property_active_idx
    ON notification_templates (
        property_id,
        channel,
        active,
        name,
        id
    )
    WHERE deleted_at IS NULL;


ALTER TABLE notification_templates
    ADD CONSTRAINT notification_templates_id_property_unique
    UNIQUE (
        id,
        property_id
    );


-- ==========================================================================
-- Notifications
-- ==========================================================================
--
-- A notification is a durable delivery intent and delivery-history record.
--
-- Rendered content is captured here before delivery.
--
-- Delivery credentials, SMTP passwords, provider API keys, OAuth tokens, raw
-- authorization headers, and similar secrets must never be stored here.

CREATE TABLE notifications (
    id                          varchar(32) PRIMARY KEY,

    property_id                 varchar(32),

    template_id                 varchar(32),

    channel                     varchar(32) NOT NULL,

    status                      varchar(32) NOT NULL DEFAULT 'PENDING',

    -- Recipient identity is channel-neutral at the schema boundary.
    --
    -- For EMAIL, recipient_address contains the normalized email address.
    recipient_name              varchar(255),
    recipient_address           varchar(512) NOT NULL,

    -- Rendered immutable delivery content.
    subject                     text,
    text_body                   text NOT NULL,
    html_body                   text,

    -- Optional originating business resource.
    resource_type               varchar(64),
    resource_id                 varchar(64),

    -- Caller-level protection against duplicate notification creation.
    idempotency_key             varchar(255),

    -- Provider/delivery transport identity after delivery begins.
    provider                    varchar(64),
    provider_message_id         varchar(255),

    -- Structured non-secret context useful for investigation.
    metadata                    jsonb NOT NULL DEFAULT '{}'::jsonb,

    attempt_count               integer NOT NULL DEFAULT 0,

    max_attempts                integer NOT NULL DEFAULT 5,

    -- Earliest time at which delivery may be attempted.
    scheduled_at                timestamptz NOT NULL DEFAULT now(),

    processing_at               timestamptz,
    sent_at                     timestamptz,
    failed_at                   timestamptz,
    cancelled_at                timestamptz,

    -- Retry scheduling after a transient failure.
    next_attempt_at             timestamptz,

    failure_code                varchar(128),
    failure_message             text,

    created_at                  timestamptz NOT NULL DEFAULT now(),
    updated_at                  timestamptz NOT NULL DEFAULT now(),

    deleted_at                  timestamptz,

    CONSTRAINT notifications_property_fk
        FOREIGN KEY (property_id)
        REFERENCES properties (id)
        ON DELETE RESTRICT,

    CONSTRAINT notifications_template_fk
        FOREIGN KEY (template_id)
        REFERENCES notification_templates (id)
        ON DELETE RESTRICT,

    CONSTRAINT notifications_channel_valid
        CHECK (
            channel IN (
                'EMAIL'
            )
        ),

    CONSTRAINT notifications_status_valid
        CHECK (
            status IN (
                'PENDING',
                'PROCESSING',
                'SENT',
                'FAILED',
                'CANCELLED'
            )
        ),

    CONSTRAINT notifications_recipient_name_not_blank
        CHECK (
            recipient_name IS NULL
            OR length(trim(recipient_name)) > 0
        ),

    CONSTRAINT notifications_recipient_address_not_blank
        CHECK (
            length(trim(recipient_address)) > 0
        ),

    CONSTRAINT notifications_subject_not_blank
        CHECK (
            subject IS NULL
            OR length(trim(subject)) > 0
        ),

    CONSTRAINT notifications_text_body_not_blank
        CHECK (
            length(trim(text_body)) > 0
        ),

    CONSTRAINT notifications_html_body_not_blank
        CHECK (
            html_body IS NULL
            OR length(trim(html_body)) > 0
        ),

    CONSTRAINT notifications_email_subject_required
        CHECK (
            channel <> 'EMAIL'
            OR (
                subject IS NOT NULL
                AND length(trim(subject)) > 0
            )
        ),

    CONSTRAINT notifications_resource_pair_valid
        CHECK (
            (
                resource_type IS NULL
                AND resource_id IS NULL
            )
            OR (
                resource_type IS NOT NULL
                AND resource_id IS NOT NULL
                AND length(trim(resource_type)) > 0
                AND length(trim(resource_id)) > 0
            )
        ),

    CONSTRAINT notifications_idempotency_not_blank
        CHECK (
            idempotency_key IS NULL
            OR length(trim(idempotency_key)) > 0
        ),

    CONSTRAINT notifications_provider_pair_valid
        CHECK (
            (
                provider IS NULL
                AND provider_message_id IS NULL
            )
            OR (
                provider IS NOT NULL
                AND provider_message_id IS NOT NULL
                AND length(trim(provider)) > 0
                AND length(trim(provider_message_id)) > 0
            )
        ),

    CONSTRAINT notifications_metadata_object
        CHECK (
            jsonb_typeof(metadata) = 'object'
        ),

    CONSTRAINT notifications_attempt_count_valid
        CHECK (
            attempt_count >= 0
        ),

    CONSTRAINT notifications_max_attempts_valid
        CHECK (
            max_attempts > 0
        ),

    CONSTRAINT notifications_attempt_count_bounded
        CHECK (
            attempt_count <= max_attempts
        ),

    -- --------------------------------------------------------------------
    -- Lifecycle invariants
    -- --------------------------------------------------------------------

    CONSTRAINT notifications_pending_state_valid
        CHECK (
            status <> 'PENDING'
            OR (
                processing_at IS NULL
                AND sent_at IS NULL
                AND failed_at IS NULL
                AND cancelled_at IS NULL
                AND failure_code IS NULL
                AND failure_message IS NULL
            )
        ),

    CONSTRAINT notifications_processing_state_valid
        CHECK (
            status <> 'PROCESSING'
            OR (
                processing_at IS NOT NULL
                AND sent_at IS NULL
                AND failed_at IS NULL
                AND cancelled_at IS NULL
                AND failure_code IS NULL
                AND failure_message IS NULL
            )
        ),

    CONSTRAINT notifications_sent_state_valid
        CHECK (
            status <> 'SENT'
            OR (
                processing_at IS NOT NULL
                AND sent_at IS NOT NULL
                AND failed_at IS NULL
                AND cancelled_at IS NULL
                AND next_attempt_at IS NULL
                AND failure_code IS NULL
                AND failure_message IS NULL
            )
        ),

    CONSTRAINT notifications_failed_state_valid
        CHECK (
            status <> 'FAILED'
            OR (
                failed_at IS NOT NULL
                AND sent_at IS NULL
                AND cancelled_at IS NULL
                AND (
                    failure_code IS NOT NULL
                    OR failure_message IS NOT NULL
                )
            )
        ),

    CONSTRAINT notifications_cancelled_state_valid
        CHECK (
            status <> 'CANCELLED'
            OR (
                cancelled_at IS NOT NULL
                AND sent_at IS NULL
                AND failed_at IS NULL
                AND next_attempt_at IS NULL
            )
        ),

    CONSTRAINT notifications_processing_chronology
        CHECK (
            processing_at IS NULL
            OR processing_at >= created_at
        ),

    CONSTRAINT notifications_sent_chronology
        CHECK (
            sent_at IS NULL
            OR processing_at IS NULL
            OR sent_at >= processing_at
        ),

    CONSTRAINT notifications_failed_chronology
        CHECK (
            failed_at IS NULL
            OR failed_at >= created_at
        ),

    CONSTRAINT notifications_cancelled_chronology
        CHECK (
            cancelled_at IS NULL
            OR cancelled_at >= created_at
        ),

    CONSTRAINT notifications_next_attempt_chronology
        CHECK (
            next_attempt_at IS NULL
            OR next_attempt_at >= created_at
        )
);


-- ==========================================================================
-- Idempotency
-- ==========================================================================

-- Property-scoped caller idempotency.
CREATE UNIQUE INDEX notifications_property_idempotency_uidx
    ON notifications (
        property_id,
        idempotency_key
    )
    WHERE property_id IS NOT NULL
      AND idempotency_key IS NOT NULL
      AND deleted_at IS NULL;


-- System/global notifications need a separate partial unique index because
-- property_id is NULL.
CREATE UNIQUE INDEX notifications_global_idempotency_uidx
    ON notifications (
        idempotency_key
    )
    WHERE property_id IS NULL
      AND idempotency_key IS NOT NULL
      AND deleted_at IS NULL;


-- ==========================================================================
-- Provider Reference
-- ==========================================================================

CREATE UNIQUE INDEX notifications_provider_reference_uidx
    ON notifications (
        provider,
        provider_message_id
    )
    WHERE provider IS NOT NULL
      AND provider_message_id IS NOT NULL
      AND deleted_at IS NULL;


-- ==========================================================================
-- Property History
-- ==========================================================================

CREATE INDEX notifications_property_created_idx
    ON notifications (
        property_id,
        created_at DESC,
        id DESC
    )
    WHERE property_id IS NOT NULL
      AND deleted_at IS NULL;


CREATE INDEX notifications_property_status_idx
    ON notifications (
        property_id,
        status,
        created_at DESC,
        id DESC
    )
    WHERE property_id IS NOT NULL
      AND deleted_at IS NULL;


-- ==========================================================================
-- Resource History
-- ==========================================================================

CREATE INDEX notifications_resource_idx
    ON notifications (
        property_id,
        resource_type,
        resource_id,
        created_at DESC,
        id DESC
    )
    WHERE resource_type IS NOT NULL
      AND resource_id IS NOT NULL
      AND deleted_at IS NULL;


-- ==========================================================================
-- Delivery Queue
-- ==========================================================================
--
-- Workers normally need only notifications that are currently eligible for
-- work. A partial index keeps terminal records out of this queue index.

CREATE INDEX notifications_delivery_queue_idx
    ON notifications (
        scheduled_at,
        created_at,
        id
    )
    WHERE status = 'PENDING'
      AND deleted_at IS NULL;


-- ==========================================================================
-- Retry Queue
-- ==========================================================================

CREATE INDEX notifications_retry_queue_idx
    ON notifications (
        next_attempt_at,
        created_at,
        id
    )
    WHERE status = 'FAILED'
      AND next_attempt_at IS NOT NULL
      AND deleted_at IS NULL;


-- ==========================================================================
-- Recipient Investigation
-- ==========================================================================

CREATE INDEX notifications_recipient_idx
    ON notifications (
        property_id,
        channel,
        recipient_address,
        created_at DESC,
        id DESC
    )
    WHERE deleted_at IS NULL;


-- ==========================================================================
-- Metadata Search
-- ==========================================================================

CREATE INDEX notifications_metadata_gin_idx
    ON notifications
    USING gin (metadata);


COMMIT;
