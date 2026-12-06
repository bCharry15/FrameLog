package tmdb

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
)

type WatchProvider struct {
	ID              int     `json:"provider_id"`
	Name            string  `json:"provider_name"`
	LogoPath        *string `json:"logo_path"`
	DisplayPriority int     `json:"display_priority"`
}

type MovieAvailability struct {
	Country  string          `json:"country"`
	Link     string          `json:"link"`
	Flatrate []WatchProvider `json:"flatrate"`
	Rent     []WatchProvider `json:"rent"`
	Buy      []WatchProvider `json:"buy"`
	Free     []WatchProvider `json:"free"`
	Ads      []WatchProvider `json:"ads"`
}

func (c *Client) WatchProviders(
	ctx context.Context,
	movieID int64,
) (MovieAvailability, error) {
	endpoint := "https://api.themoviedb.org/3/movie/" +
		strconv.FormatInt(movieID, 10) +
		"/watch/providers"

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint,
		nil,
	)
	if err != nil {
		return MovieAvailability{}, fmt.Errorf(
			"create providers request: %w",
			err,
		)
	}

	request.Header.Set("Authorization", "Bearer "+c.token)
	request.Header.Set("Accept", "application/json")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return MovieAvailability{}, fmt.Errorf(
			"request movie providers: %w",
			err,
		)
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusNotFound {
		return MovieAvailability{}, ErrMovieNotFound
	}

	if response.StatusCode != http.StatusOK {
		return MovieAvailability{}, fmt.Errorf(
			"TMDB providers returned HTTP %d",
			response.StatusCode,
		)
	}

	var payload struct {
		Results map[string]MovieAvailability `json:"results"`
	}

	if err := json.NewDecoder(
		io.LimitReader(response.Body, 4*1024*1024),
	).Decode(&payload); err != nil {
		return MovieAvailability{}, fmt.Errorf(
			"decode movie providers: %w",
			err,
		)
	}

	availability := payload.Results["CO"]
	availability.Country = "CO"

	if availability.Flatrate == nil {
		availability.Flatrate = []WatchProvider{}
	}
	if availability.Rent == nil {
		availability.Rent = []WatchProvider{}
	}
	if availability.Buy == nil {
		availability.Buy = []WatchProvider{}
	}
	if availability.Free == nil {
		availability.Free = []WatchProvider{}
	}
	if availability.Ads == nil {
		availability.Ads = []WatchProvider{}
	}

	return availability, nil
}
