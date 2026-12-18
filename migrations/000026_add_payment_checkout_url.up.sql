BEGIN;

ALTER TABLE payments
    ADD COLUMN provider_checkout_url varchar(2048);

ALTER TABLE payments
    ADD CONSTRAINT payments_provider_checkout_url_nonempty
    CHECK (
        provider_checkout_url IS NULL
        OR length(trim(provider_checkout_url)) > 0
    );

COMMIT;
