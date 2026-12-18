BEGIN;

CREATE TABLE auth_sessions (
    id                  varchar(32) PRIMARY KEY,

    user_id             varchar(32) NOT NULL,

    -- Store only a one-way representation of the refresh token.
    --
    -- The raw refresh token is returned to the authenticated client but must
    -- never be persisted in the database.
    refresh_token_hash  text NOT NULL,

    status              varchar(32) NOT NULL DEFAULT 'ACTIVE',

    created_at          timestamptz NOT NULL DEFAULT now(),
    expires_at          timestamptz NOT NULL,

    last_used_at        timestamptz,

    revoked_at          timestamptz,
    revoke_reason       text,

    -- inet gives PostgreSQL native validation/storage for IPv4 and IPv6.
    ip_address          inet,

    -- User-Agent is operational metadata only. It must never be treated as an
    -- authentication factor.
    user_agent          text,

    CONSTRAINT auth_sessions_user_fk
        FOREIGN KEY (user_id)
        REFERENCES users (id)
        ON DELETE RESTRICT,

    CONSTRAINT auth_sessions_status_valid
        CHECK (
            status IN (
                'ACTIVE',
                'REVOKED',
                'EXPIRED'
            )
        ),

    CONSTRAINT auth_sessions_expiry_valid
        CHECK (
            expires_at > created_at
        ),

    CONSTRAINT auth_sessions_refresh_hash_not_blank
        CHECK (
            length(trim(refresh_token_hash)) > 0
        ),

    CONSTRAINT auth_sessions_revocation_consistent
        CHECK (
            (
                status = 'REVOKED'
                AND revoked_at IS NOT NULL
            )
            OR
            (
                status <> 'REVOKED'
                AND revoked_at IS NULL
            )
        ),

    CONSTRAINT auth_sessions_revoke_reason_consistent
        CHECK (
            revoke_reason IS NULL
            OR revoked_at IS NOT NULL
        )
);

-- Every refresh-token hash must identify at most one persistent session.
CREATE UNIQUE INDEX auth_sessions_refresh_token_hash_uidx
    ON auth_sessions (refresh_token_hash);

-- Authentication middleware will commonly resolve a session by ID.
CREATE INDEX auth_sessions_user_id_idx
    ON auth_sessions (
        user_id,
        created_at DESC
    );

-- Optimizes lookup of currently active sessions belonging to a user.
CREATE INDEX auth_sessions_active_user_idx
    ON auth_sessions (
        user_id,
        expires_at
    )
    WHERE status = 'ACTIVE';

-- Useful for maintenance jobs that expire or clean up old sessions.
CREATE INDEX auth_sessions_expiry_idx
    ON auth_sessions (expires_at)
    WHERE status = 'ACTIVE';

-- Administrative session management can inspect revoked sessions.
CREATE INDEX auth_sessions_revoked_idx
    ON auth_sessions (
        revoked_at DESC
    )
    WHERE status = 'REVOKED';

COMMIT;
