package reviews

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"framelog/backend/internal/auth"
	"framelog/backend/internal/tmdb"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	db   *pgxpool.Pool
	tmdb *tmdb.Client
}

func NewHandler(db *pgxpool.Pool, client *tmdb.Client) *Handler {
	return &Handler{db: db, tmdb: client}
}

type reviewInput struct {
	Rating int    `json:"rating"`
	Body   string `json:"body"`
}

type reviewResponse struct {
	ID          int64     `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"display_name"`
	Rating      int       `json:"rating"`
	Body        string    `json:"body"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (h *Handler) DeleteMine(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	movieID, ok := readMovieID(w, r)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	userID, err := auth.SessionUserID(ctx, h.db, r)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(
			w,
			http.StatusUnauthorized,
			"SESSION_REQUIRED",
			"Sign in to delete your review.",
		)
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}

	result, err := h.db.Exec(ctx, `
		DELETE FROM public.reviews
		WHERE user_id = $1 AND tmdb_movie_id = $2
	`, userID, movieID)
	if err != nil {
		serverError(w, err)
		return
	}

	if result.RowsAffected() == 0 {
		writeError(
			w,
			http.StatusNotFound,
			"REVIEW_NOT_FOUND",
			"You have not reviewed this movie.",
		)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Save(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	movieID, ok := readMovieID(w, r)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	userID, err := auth.SessionUserID(ctx, h.db, r)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusUnauthorized, "SESSION_REQUIRED", "Sign in to write a review.")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}

	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "INVALID_CONTENT_TYPE", "Send application/json.")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var input reviewInput
	if err := decoder.Decode(&input); err != nil || decoder.Decode(new(any)) != io.EOF {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Send a single review object.")
		return
	}

	input.Body = strings.TrimSpace(input.Body)
	if input.Rating < 1 || input.Rating > 10 ||
		input.Body == "" || utf8.RuneCountInString(input.Body) > 2000 ||
		strings.ContainsRune(input.Body, '\x00') {
		writeError(w, http.StatusBadRequest, "INVALID_REVIEW", "Use a rating from 1 to 10 and a review of 1–2000 characters.")
		return
	}

	_, err = h.tmdb.Details(ctx, movieID)
	if errors.Is(err, tmdb.ErrMovieNotFound) {
		writeError(w, http.StatusNotFound, "MOVIE_NOT_FOUND", "Movie not found.")
		return
	}
	if err != nil {
		writeError(w, http.StatusBadGateway, "CATALOG_UNAVAILABLE", "Could not verify the movie.")
		return
	}

	var saved reviewResponse
	err = h.db.QueryRow(ctx, `
		WITH saved AS (
			INSERT INTO public.reviews (user_id, tmdb_movie_id, rating, body)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (user_id, tmdb_movie_id) DO UPDATE SET
				rating = EXCLUDED.rating,
				body = EXCLUDED.body,
				updated_at = NOW()
			RETURNING id, user_id, rating, body, updated_at
		)
		SELECT s.id, u.username, u.display_name, s.rating, s.body, s.updated_at
		FROM saved s
		JOIN public.users u ON u.id = s.user_id
	`, userID, movieID, input.Rating, input.Body).Scan(
		&saved.ID, &saved.Username, &saved.DisplayName,
		&saved.Rating, &saved.Body, &saved.UpdatedAt,
	)
	if err != nil {
		serverError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, saved)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	movieID, ok := readMovieID(w, r)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	rows, err := h.db.Query(ctx, `
		SELECT r.id, u.username, u.display_name, r.rating, r.body, r.updated_at
		FROM public.reviews r
		JOIN public.users u ON u.id = r.user_id
		WHERE r.tmdb_movie_id = $1
		ORDER BY r.created_at DESC, r.id DESC
		LIMIT 20
	`, movieID)
	if err != nil {
		serverError(w, err)
		return
	}

	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[reviewResponse])
	if err != nil {
		serverError(w, err)
		return
	}
	if items == nil {
		items = []reviewResponse{}
	}

	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) GetMine(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	movieID, ok := readMovieID(w, r)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	userID, err := auth.SessionUserID(ctx, h.db, r)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusUnauthorized, "SESSION_REQUIRED", "Sign in to continue.")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}

	var review reviewResponse

	err = h.db.QueryRow(ctx, `
		SELECT r.id, u.username, u.display_name,
		       r.rating, r.body, r.updated_at
		FROM public.reviews r
		JOIN public.users u ON u.id = r.user_id
		WHERE r.user_id = $1 AND r.tmdb_movie_id = $2
	`, userID, movieID).Scan(
		&review.ID,
		&review.Username,
		&review.DisplayName,
		&review.Rating,
		&review.Body,
		&review.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "REVIEW_NOT_FOUND", "You have not reviewed this movie.")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, review)
}

func readMovieID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_MOVIE_ID", "Movie ID must be a positive integer.")
		return 0, false
	}
	return id, true
}

func serverError(w http.ResponseWriter, err error) {
	log.Printf("Reviews operation failed: %T", err)
	writeError(w, http.StatusInternalServerError, "REVIEWS_UNAVAILABLE", "Could not complete the review request.")
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]map[string]string{
		"error": {"code": code, "message": message},
	})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("Failed to encode reviews response: %T", err)
	}
}
