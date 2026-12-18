BEGIN;

DROP INDEX IF EXISTS reservations_guest_idx;

ALTER TABLE reservations
    DROP CONSTRAINT IF EXISTS reservations_guest_property_fk;

ALTER TABLE reservations
    DROP COLUMN IF EXISTS guest_id;


DROP TABLE IF EXISTS guests;


COMMIT;
