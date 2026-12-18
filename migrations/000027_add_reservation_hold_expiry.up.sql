BEGIN;

ALTER TABLE reservations
    ADD COLUMN hold_expires_at timestamptz;

CREATE INDEX reservations_pending_hold_expiry_idx
    ON reservations (hold_expires_at, id)
    WHERE status = 'PENDING'
      AND hold_expires_at IS NOT NULL
      AND deleted_at IS NULL;

COMMIT;
