BEGIN;

CREATE TABLE public.reviews (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    tmdb_movie_id BIGINT NOT NULL CHECK (tmdb_movie_id > 0),
    rating SMALLINT NOT NULL CHECK (rating BETWEEN 1 AND 10),
    body TEXT NOT NULL CHECK (CHAR_LENGTH(BTRIM(body)) BETWEEN 1 AND 2000),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT reviews_user_movie_unique UNIQUE (user_id, tmdb_movie_id)
);

CREATE INDEX reviews_movie_created_idx
    ON public.reviews (tmdb_movie_id, created_at DESC, id DESC);

COMMIT;