BEGIN;

ALTER TABLE payments
    ADD COLUMN reservation_id varchar(32);

ALTER TABLE payments
    ADD CONSTRAINT payments_reservation_property_fk
    FOREIGN KEY (reservation_id, property_id)
    REFERENCES reservations (id, property_id)
    ON DELETE RESTRICT;

CREATE INDEX payments_reservation_id_idx
    ON payments (reservation_id)
    WHERE reservation_id IS NOT NULL
      AND deleted_at IS NULL;

COMMIT;
