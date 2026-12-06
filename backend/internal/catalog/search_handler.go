package catalog

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"unicode/utf8"
)

func (h *Handler) SearchMovies(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	queryLength := utf8.RuneCountInString(query)

	if queryLength < 2 || queryLength > 120 {
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_SEARCH_QUERY",
			"Search query must contain between 2 and 120 characters.",
		)
		return
	}

	pageNumber, ok := readCatalogPage(w, r)
	if !ok {
		return
	}

	page, err := h.client.Search(r.Context(), query, pageNumber)
	if err != nil {
		log.Printf("Failed to search movies: %v", err)

		writeError(
			w,
			http.StatusBadGateway,
			"CATALOG_UNAVAILABLE",
			"Could not search movies.",
		)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if err := json.NewEncoder(w).Encode(page); err != nil {
		log.Printf("Failed to encode movie search response: %v", err)
	}
}
