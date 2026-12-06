package catalog

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"framelog/backend/internal/tmdb"
)

type Handler struct {
	client *tmdb.Client
}

func NewHandler(client *tmdb.Client) *Handler {
	return &Handler{client: client}
}

func (h *Handler) ListMovies(w http.ResponseWriter, r *http.Request) {
	pageNumber, ok := readCatalogPage(w, r)
	if !ok {
		return
	}

	genreID := 0

	if rawGenre := r.URL.Query().Get("genre"); rawGenre != "" {
		value, err := strconv.ParseInt(rawGenre, 10, 32)
		if err != nil || value < 1 {
			writeError(
				w,
				http.StatusBadRequest,
				"INVALID_GENRE",
				"Genre must be a positive integer.",
			)
			return
		}

		genreID = int(value)
	}

	order := r.URL.Query().Get("sort")
	if order == "" {
		order = "popular"
	}

	switch order {
	case "popular", "rating", "recent":
	default:
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_SORT",
			"Sort must be popular, rating or recent.",
		)
		return
	}

	var page tmdb.MoviePage
	var err error

	if genreID == 0 && order == "popular" {
		page, err = h.client.Popular(r.Context(), pageNumber)
	} else {
		page, err = h.client.Discover(
			r.Context(),
			pageNumber,
			genreID,
			order,
		)
	}

	if err != nil {
		log.Printf("Failed to fetch movies: %v", err)

		writeError(
			w,
			http.StatusBadGateway,
			"CATALOG_UNAVAILABLE",
			"Could not retrieve movies.",
		)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if err := json.NewEncoder(w).Encode(page); err != nil {
		log.Printf("Failed to encode movie response: %v", err)
	}
}

func (h *Handler) GetGenres(w http.ResponseWriter, r *http.Request) {
	genres, err := h.client.MovieGenres(r.Context())
	if err != nil {
		log.Printf("Failed to fetch movie genres: %v", err)

		writeError(
			w,
			http.StatusBadGateway,
			"CATALOG_UNAVAILABLE",
			"Could not retrieve movie genres.",
		)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if err := json.NewEncoder(w).Encode(genres); err != nil {
		log.Printf("Failed to encode genres response: %v", err)
	}
}

func readCatalogPage(w http.ResponseWriter, r *http.Request) (int, bool) {
	rawPage := r.URL.Query().Get("page")
	if rawPage == "" {
		return 1, true
	}

	page, err := strconv.Atoi(rawPage)
	if err != nil || page < 1 || page > 500 {
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_PAGE",
			"Page must be an integer between 1 and 500.",
		)
		return 0, false
	}

	return page, true
}
