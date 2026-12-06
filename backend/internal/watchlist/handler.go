package watchlist

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"framelog/backend/internal/auth"
	"framelog/backend/internal/tmdb"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const pageSize = 20

type Handler struct {
	db   *pgxpool.Pool
	tmdb *tmdb.Client
}

type Item struct {
	MovieID   int64     `json:"movie_id"`
	CreatedAt time.Time `json:"created_at"`
}

type Page struct {
	Page    int    `json:"page"`
	Items   []Item `json:"items"`
	HasMore bool   `json:"has_more"`
}

func NewHandler(db *pgxpool.Pool, client *tmdb.Client) *Handler {
	return &Handler{db: db, tmdb: client}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	userID, ok := h.requireUser(ctx, w, r)
	if !ok {
		return
	}

	page := 1

	if rawPage := r.URL.Query().Get("page"); rawPage != "" {
		value, err := strconv.Atoi(rawPage)
		if err != nil || value < 1 || value > 10000 {
			writeError(
				w,
				http.StatusBadRequest,
				"INVALID_PAGE",
				"Page must be between 1 and 10000.",
			)
			return
		}
		page = value
	}

	rows, err := h.db.Query(ctx, `
		SELECT tmdb_movie_id, created_at
		FROM public.watchlist
		WHERE user_id = $1
		ORDER BY created_at DESC, tmdb_movie_id DESC
		LIMIT $2 OFFSET $3
	`, userID, pageSize+1, (page-1)*pageSize)
	if err != nil {
		serverError(w, err)
		return
	}
	defer rows.Close()

	items := make([]Item, 0, pageSize+1)

	for rows.Next() {
		var item Item

		if err := rows.Scan(&item.MovieID, &item.CreatedAt); err != nil {
			serverError(w, err)
			return
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		serverError(w, err)
		return
	}

	hasMore := len(items) > pageSize

	if hasMore {
		items = items[:pageSize]
	}

	writeJSON(w, http.StatusOK, Page{
		Page:    page,
		Items:   items,
		HasMore: hasMore,
	})
}

func (h *Handler) Status(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	movieID, ok := readMovieID(w, r)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	userID, ok := h.requireUser(ctx, w, r)
	if !ok {
		return
	}

	var saved bool

	err := h.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM public.watchlist
			WHERE user_id = $1 AND tmdb_movie_id = $2
		)
	`, userID, movieID).Scan(&saved)
	if err != nil {
		serverError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]bool{"saved": saved})
}

func (h *Handler) Save(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	movieID, ok := readMovieID(w, r)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	userID, ok := h.requireUser(ctx, w, r)
	if !ok {
		return
	}

	_, err := h.tmdb.Details(ctx, movieID)

	if errors.Is(err, tmdb.ErrMovieNotFound) {
		writeError(
			w,
			http.StatusNotFound,
			"MOVIE_NOT_FOUND",
			"Movie not found.",
		)
		return
	}
	if err != nil {
		writeError(
			w,
			http.StatusBadGateway,
			"CATALOG_UNAVAILABLE",
			"Could not verify the movie.",
		)
		return
	}

	_, err = h.db.Exec(ctx, `
		INSERT INTO public.watchlist (user_id, tmdb_movie_id)
		VALUES ($1, $2)
		ON CONFLICT (user_id, tmdb_movie_id) DO NOTHING
	`, userID, movieID)
	if err != nil {
		serverError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]bool{"saved": true})
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	movieID, ok := readMovieID(w, r)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	userID, ok := h.requireUser(ctx, w, r)
	if !ok {
		return
	}

	_, err := h.db.Exec(ctx, `
		DELETE FROM public.watchlist
		WHERE user_id = $1 AND tmdb_movie_id = $2
	`, userID, movieID)
	if err != nil {
		serverError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) requireUser(
	ctx context.Context,
	w http.ResponseWriter,
	r *http.Request,
) (int64, bool) {
	userID, err := auth.SessionUserID(ctx, h.db, r)

	if errors.Is(err, pgx.ErrNoRows) {
		writeError(
			w,
			http.StatusUnauthorized,
			"SESSION_REQUIRED",
			"Sign in to manage your watchlist.",
		)
		return 0, false
	}
	if err != nil {
		serverError(w, err)
		return 0, false
	}

	return userID, true
}

func readMovieID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	movieID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil || movieID < 1 {
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_MOVIE_ID",
			"Movie ID must be a positive integer.",
		)
		return 0, false
	}

	return movieID, true
}

func serverError(w http.ResponseWriter, err error) {
	log.Printf("Watchlist operation failed: %T", err)

	writeError(
		w,
		http.StatusInternalServerError,
		"WATCHLIST_UNAVAILABLE",
		"Could not complete the watchlist request.",
	)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]map[string]string{
		"error": {
			"code":    code,
			"message": message,
		},
	})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("Failed to encode watchlist response: %T", err)
	}
}
