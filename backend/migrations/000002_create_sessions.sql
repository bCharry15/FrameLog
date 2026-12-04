BEGIN;

CREATE TABLE public.sessions (
    token_hash BYTEA PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL,

    CONSTRAINT sessions_token_hash_length
        CHECK (OCTET_LENGTH(token_hash) = 32),

    CONSTRAINT sessions_expiry_after_creation
        CHECK (expires_at > created_at)
);

CREATE INDEX sessions_user_id_idx ON public.sessions (user_id);
CREATE INDEX sessions_expires_at_idx ON public.sessions (expires_at);

COMMIT;