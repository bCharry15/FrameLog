package catalog

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"framelog/backend/internal/tmdb"
)

func (h *Handler) GetProviders(w http.ResponseWriter, r *http.Request) {
	movieID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || movieID < 1 {
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_MOVIE_ID",
			"Movie ID must be a positive integer.",
		)
		return
	}

	availability, err := h.client.WatchProviders(r.Context(), movieID)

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
		log.Printf("Failed to fetch movie providers: %v", err)

		writeError(
			w,
			http.StatusBadGateway,
			"PROVIDERS_UNAVAILABLE",
			"Could not retrieve movie providers.",
		)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if err := json.NewEncoder(w).Encode(availability); err != nil {
		log.Printf("Failed to encode movie providers: %v", err)
	}
}
