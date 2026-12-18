BEGIN;

DROP INDEX IF EXISTS reservations_pending_hold_expiry_idx;

ALTER TABLE reservations
    DROP COLUMN IF EXISTS hold_expires_at;

COMMIT;
