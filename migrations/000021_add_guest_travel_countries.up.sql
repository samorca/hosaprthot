BEGIN;

ALTER TABLE reservations
    ADD COLUMN guest_travel_from_country varchar(100),
    ADD COLUMN guest_travel_to_country varchar(100);

ALTER TABLE reservations
    ADD CONSTRAINT reservations_guest_travel_from_country_not_blank
        CHECK (
            guest_travel_from_country IS NULL
            OR length(trim(guest_travel_from_country)) > 0
        ),
    ADD CONSTRAINT reservations_guest_travel_to_country_not_blank
        CHECK (
            guest_travel_to_country IS NULL
            OR length(trim(guest_travel_to_country)) > 0
        );

COMMIT;
