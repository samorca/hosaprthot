BEGIN;

DROP INDEX IF EXISTS payments_reservation_id_idx;

ALTER TABLE payments
    DROP CONSTRAINT IF EXISTS payments_reservation_property_fk;

ALTER TABLE payments
    DROP COLUMN IF EXISTS reservation_id;

COMMIT;
