BEGIN;

ALTER TABLE payments
    DROP CONSTRAINT IF EXISTS payments_provider_checkout_url_nonempty;

ALTER TABLE payments
    DROP COLUMN IF EXISTS provider_checkout_url;

COMMIT;
