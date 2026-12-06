CREATE TABLE public.watchlist (
    user_id BIGINT NOT NULL
        REFERENCES public.users(id) ON DELETE CASCADE,

    tmdb_movie_id BIGINT NOT NULL
        CHECK (tmdb_movie_id > 0),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (user_id, tmdb_movie_id)
);

CREATE INDEX watchlist_user_created_idx
    ON public.watchlist (user_id, created_at DESC, tmdb_movie_id DESC);