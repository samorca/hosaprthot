BEGIN;

ALTER TABLE reservations
    DROP CONSTRAINT IF EXISTS reservations_guest_travel_to_country_not_blank,
    DROP CONSTRAINT IF EXISTS reservations_guest_travel_from_country_not_blank,
    DROP COLUMN IF EXISTS guest_travel_to_country,
    DROP COLUMN IF EXISTS guest_travel_from_country;

COMMIT;
