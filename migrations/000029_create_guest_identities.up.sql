BEGIN;

CREATE TABLE guest_identities (
    property_id varchar(32) NOT NULL,
    guest_id varchar(32) NOT NULL,
    identity_ciphertext bytea NOT NULL,
    identity_key_id varchar(100) NOT NULL,
    document_ciphertext bytea,
    document_key_id varchar(100),
    document_content_type varchar(100),
    document_size_bytes integer NOT NULL DEFAULT 0,
    document_uploaded_at timestamptz,
    retention_expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT guest_identities_pk PRIMARY KEY (property_id, guest_id),
    CONSTRAINT guest_identities_guest_property_fk
        FOREIGN KEY (guest_id, property_id)
        REFERENCES guests (id, property_id)
        ON DELETE CASCADE,
    CONSTRAINT guest_identities_identity_ciphertext_nonempty
        CHECK (octet_length(identity_ciphertext) > 0),
    CONSTRAINT guest_identities_document_metadata_consistent
        CHECK (
            (document_ciphertext IS NULL
             AND document_key_id IS NULL
             AND document_content_type IS NULL
             AND document_size_bytes = 0
             AND document_uploaded_at IS NULL)
            OR
            (document_ciphertext IS NOT NULL
             AND octet_length(document_ciphertext) > 0
             AND document_key_id IS NOT NULL
             AND document_content_type IN ('application/pdf', 'image/jpeg', 'image/png')
             AND document_size_bytes BETWEEN 1 AND 10485760
             AND document_uploaded_at IS NOT NULL)
        )
);

CREATE INDEX guest_identities_retention_expiry_idx
    ON guest_identities (retention_expires_at, property_id, guest_id);

COMMIT;
