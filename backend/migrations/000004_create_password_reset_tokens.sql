BEGIN;

CREATE TABLE public.password_reset_tokens (
    user_id BIGINT PRIMARY KEY
        REFERENCES public.users(id) ON DELETE CASCADE,
    token_hash BYTEA NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL,

    CONSTRAINT password_reset_hash_length
        CHECK (OCTET_LENGTH(token_hash) = 32),

    CONSTRAINT password_reset_expiry
        CHECK (expires_at > created_at)
);

COMMIT;