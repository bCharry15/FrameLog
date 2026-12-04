package tmdb

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

func (c *Client) Search(ctx context.Context, query string) (MoviePage, error) {
	params := url.Values{}
	params.Set("query", query)
	params.Set("language", "es-CO")
	params.Set("include_adult", "false")
	params.Set("page", "1")

	endpoint := "https://api.themoviedb.org/3/search/movie?" + params.Encode()

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint,
		nil,
	)
	if err != nil {
		return MoviePage{}, fmt.Errorf("create TMDB search request: %w", err)
	}

	request.Header.Set("Authorization", "Bearer "+c.token)
	request.Header.Set("Accept", "application/json")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return MoviePage{}, fmt.Errorf("search TMDB movies: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return MoviePage{}, fmt.Errorf(
			"TMDB search returned HTTP %d",
			response.StatusCode,
		)
	}

	var page MoviePage

	if err := json.NewDecoder(
		io.LimitReader(response.Body, 4*1024*1024),
	).Decode(&page); err != nil {
		return MoviePage{}, fmt.Errorf("decode TMDB search results: %w", err)
	}

	if page.Results == nil {
		page.Results = []Movie{}
	}

	return page, nil
}
