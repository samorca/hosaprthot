BEGIN;

DROP TRIGGER IF EXISTS
    audit_events_prevent_delete
    ON audit_events;

DROP TRIGGER IF EXISTS
    audit_events_prevent_update
    ON audit_events;

DROP FUNCTION IF EXISTS
    prevent_audit_event_mutation();

DROP TABLE IF EXISTS audit_events;

COMMIT;
