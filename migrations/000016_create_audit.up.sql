BEGIN;

-- ==========================================================================
-- Audit Events
-- ==========================================================================
--
-- Audit events are immutable historical records from the application's
-- perspective.
--
-- Normal application workflows should INSERT and READ audit events.
-- They should not UPDATE or DELETE them.
--
-- Examples:
--
--     reservation.created
--     stay.checked_in
--     room.status_changed
--     billing.invoice.issued
--     payments.payment.succeeded
--     payments.refund.succeeded
--
-- Audit records intentionally store resource identifiers without foreign-key
-- relationships to the audited resource. The historical record must remain
-- readable even when the source resource is later archived or removed.

CREATE TABLE audit_events (
    id                          varchar(32) PRIMARY KEY,

    -- Property/tenant boundary. Some future system-level events may have no
    -- property, so this is nullable.
    property_id                 varchar(32),

    -- Actor identity is stored as historical data rather than as a mandatory
    -- FK. This avoids destroying audit readability if a user is later removed.
    actor_type                  varchar(32) NOT NULL,
    actor_id                    varchar(32),

    -- Human/service-friendly actor representation captured at event time.
    actor_label                 varchar(255),

    -- Stable action identifier.
    --
    -- Examples:
    --
    --     reservation.created
    --     billing.invoice.issued
    --     payments.payment.succeeded
    action                      varchar(128) NOT NULL,

    -- Resource being affected.
    resource_type               varchar(64) NOT NULL,
    resource_id                 varchar(64),

    -- Whether the operation represented by this audit event succeeded.
    outcome                     varchar(32) NOT NULL,

    -- Optional human-readable summary. This must not be relied upon for
    -- authorization or structured processing.
    message                     text,

    -- Correlation and request identities allow events from one operation to
    -- be traced across application components.
    request_id                  varchar(128),
    correlation_id              varchar(128),

    -- Origin information.
    source                      varchar(64),

    ip_address                  inet,
    user_agent                  text,

    -- Structured historical context.
    --
    -- Metadata is for non-secret contextual information.
    metadata                    jsonb NOT NULL DEFAULT '{}'::jsonb,

    -- Optional before/after state projections.
    --
    -- Callers must ensure secrets and sensitive credentials are never copied
    -- into these snapshots.
    before_state                jsonb,
    after_state                 jsonb,

    occurred_at                 timestamptz NOT NULL,

    created_at                  timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT audit_events_property_fk
        FOREIGN KEY (property_id)
        REFERENCES properties (id)
        ON DELETE RESTRICT,

    CONSTRAINT audit_events_actor_type_valid
        CHECK (
            actor_type IN (
                'USER',
                'GUEST',
                'SERVICE',
                'SYSTEM'
            )
        ),

    CONSTRAINT audit_events_actor_identity_valid
        CHECK (
            (
                actor_type = 'SYSTEM'
                AND actor_id IS NULL
            )
            OR (
                actor_type <> 'SYSTEM'
                AND actor_id IS NOT NULL
                AND length(trim(actor_id)) > 0
            )
        ),

    CONSTRAINT audit_events_actor_label_not_blank
        CHECK (
            actor_label IS NULL
            OR length(trim(actor_label)) > 0
        ),

    CONSTRAINT audit_events_action_not_blank
        CHECK (
            length(trim(action)) > 0
        ),

    CONSTRAINT audit_events_resource_type_not_blank
        CHECK (
            length(trim(resource_type)) > 0
        ),

    CONSTRAINT audit_events_resource_id_not_blank
        CHECK (
            resource_id IS NULL
            OR length(trim(resource_id)) > 0
        ),

    CONSTRAINT audit_events_outcome_valid
        CHECK (
            outcome IN (
                'SUCCEEDED',
                'FAILED',
                'DENIED'
            )
        ),

    CONSTRAINT audit_events_message_not_blank
        CHECK (
            message IS NULL
            OR length(trim(message)) > 0
        ),

    CONSTRAINT audit_events_request_id_not_blank
        CHECK (
            request_id IS NULL
            OR length(trim(request_id)) > 0
        ),

    CONSTRAINT audit_events_correlation_id_not_blank
        CHECK (
            correlation_id IS NULL
            OR length(trim(correlation_id)) > 0
        ),

    CONSTRAINT audit_events_source_not_blank
        CHECK (
            source IS NULL
            OR length(trim(source)) > 0
        ),

    CONSTRAINT audit_events_user_agent_not_blank
        CHECK (
            user_agent IS NULL
            OR length(trim(user_agent)) > 0
        ),

    CONSTRAINT audit_events_metadata_object
        CHECK (
            jsonb_typeof(metadata) = 'object'
        ),

    CONSTRAINT audit_events_before_state_object
        CHECK (
            before_state IS NULL
            OR jsonb_typeof(before_state) = 'object'
        ),

    CONSTRAINT audit_events_after_state_object
        CHECK (
            after_state IS NULL
            OR jsonb_typeof(after_state) = 'object'
        )
);


-- ==========================================================================
-- Time-Ordered Property Audit
-- ==========================================================================

CREATE INDEX audit_events_property_time_idx
    ON audit_events (
        property_id,
        occurred_at DESC,
        id DESC
    )
    WHERE property_id IS NOT NULL;


-- ==========================================================================
-- Resource History
-- ==========================================================================
--
-- Supports:
--
--     "show everything that happened to invoice X"
--     "show room Y's historical changes"

CREATE INDEX audit_events_resource_idx
    ON audit_events (
        property_id,
        resource_type,
        resource_id,
        occurred_at DESC,
        id DESC
    )
    WHERE resource_id IS NOT NULL;


-- ==========================================================================
-- Actor History
-- ==========================================================================

CREATE INDEX audit_events_actor_idx
    ON audit_events (
        property_id,
        actor_type,
        actor_id,
        occurred_at DESC,
        id DESC
    )
    WHERE actor_id IS NOT NULL;


-- ==========================================================================
-- Action History
-- ==========================================================================

CREATE INDEX audit_events_action_idx
    ON audit_events (
        property_id,
        action,
        occurred_at DESC,
        id DESC
    );


-- ==========================================================================
-- Outcome Investigation
-- ==========================================================================

CREATE INDEX audit_events_outcome_idx
    ON audit_events (
        property_id,
        outcome,
        occurred_at DESC,
        id DESC
    );


-- ==========================================================================
-- Request / Correlation Tracing
-- ==========================================================================

CREATE INDEX audit_events_request_idx
    ON audit_events (
        request_id,
        occurred_at,
        id
    )
    WHERE request_id IS NOT NULL;


CREATE INDEX audit_events_correlation_idx
    ON audit_events (
        correlation_id,
        occurred_at,
        id
    )
    WHERE correlation_id IS NOT NULL;


-- ==========================================================================
-- JSON Metadata Search
-- ==========================================================================
--
-- This supports containment-style investigation against structured metadata.
-- Keep frequently searched first-class fields out of JSON and in dedicated
-- columns above.

CREATE INDEX audit_events_metadata_gin_idx
    ON audit_events
    USING gin (metadata);


-- ==========================================================================
-- Append-Only Enforcement
-- ==========================================================================
--
-- The trigger blocks UPDATE and DELETE regardless of which application code
-- issues them.
--
-- This is stronger than relying only on repository conventions.

CREATE OR REPLACE FUNCTION prevent_audit_event_mutation()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    RAISE EXCEPTION
        'audit events are append-only and cannot be modified or deleted'
        USING ERRCODE = '55000';
END;
$$;


CREATE TRIGGER audit_events_prevent_update
BEFORE UPDATE ON audit_events
FOR EACH ROW
EXECUTE FUNCTION prevent_audit_event_mutation();


CREATE TRIGGER audit_events_prevent_delete
BEFORE DELETE ON audit_events
FOR EACH ROW
EXECUTE FUNCTION prevent_audit_event_mutation();


COMMIT;
