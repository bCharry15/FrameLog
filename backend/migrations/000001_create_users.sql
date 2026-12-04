BEGIN;

CREATE TABLE public.users (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    username VARCHAR(30) NOT NULL,
    display_name VARCHAR(80) NOT NULL,
    email VARCHAR(254) NOT NULL,
    password_hash TEXT NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT users_username_format
        CHECK (username ~ '^[a-zA-Z0-9_]{3,30}$'),

    CONSTRAINT users_display_name_not_blank
        CHECK (CHAR_LENGTH(TRIM(display_name)) > 0),

    CONSTRAINT users_email_not_blank
        CHECK (CHAR_LENGTH(TRIM(email)) > 0),

    CONSTRAINT users_password_hash_not_blank
        CHECK (CHAR_LENGTH(password_hash) > 0)
);

CREATE UNIQUE INDEX users_username_unique
    ON public.users (LOWER(username));

CREATE UNIQUE INDEX users_email_unique
    ON public.users (LOWER(email));

COMMIT;