package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"framelog/backend/internal/tmdb"
)

func (h *Handler) GetTrailer(w http.ResponseWriter, r *http.Request) {
	movieID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || movieID <= 0 {
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_MOVIE_ID",
			"Movie ID must be a positive integer.",
		)
		return
	}

	preference := r.URL.Query().Get("language")
	if preference == "" {
		preference = "original"
	}

	switch preference {
	case "original", "es-419", "es-ES":
	default:
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_TRAILER_LANGUAGE",
			"Choose original, es-419, or es-ES.",
		)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 11*time.Second)
	defer cancel()

	trailer, err := h.client.Trailer(ctx, movieID, preference)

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
		log.Printf("Failed to retrieve movie trailer: %v", err)

		writeError(
			w,
			http.StatusBadGateway,
			"TRAILER_UNAVAILABLE",
			"Could not retrieve the trailer.",
		)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	response := struct {
		Trailer *tmdb.MovieVideo `json:"trailer"`
	}{
		Trailer: trailer,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode trailer response: %v", err)
	}
}
