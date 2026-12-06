package tmdb

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
)

type MovieVideo struct {
	Name     string `json:"name"`
	Key      string `json:"key"`
	Site     string `json:"site"`
	Type     string `json:"type"`
	Official bool   `json:"official"`
	Language string `json:"iso_639_1"`
	Country  string `json:"iso_3166_1"`
}

var youtubeKeyPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{11}$`)

var latinAmericanCountries = map[string]bool{
	"AR": true,
	"BO": true,
	"CL": true,
	"CO": true,
	"CR": true,
	"CU": true,
	"DO": true,
	"EC": true,
	"GT": true,
	"HN": true,
	"MX": true,
	"NI": true,
	"PA": true,
	"PE": true,
	"PR": true,
	"PY": true,
	"SV": true,
	"UY": true,
	"VE": true,
}

func (c *Client) Trailer(
	ctx context.Context,
	movieID int64,
	preference string,
) (*MovieVideo, error) {
	language := "es"

	switch preference {
	case "original":
		var details struct {
			OriginalLanguage string `json:"original_language"`
		}

		if err := c.requestVideoData(
			ctx,
			fmt.Sprintf("/movie/%d", movieID),
			nil,
			&details,
		); err != nil {
			return nil, err
		}

		language = details.OriginalLanguage
		if language == "" {
			return nil, nil
		}

	case "es-419", "es-ES":
		// Retrieve Spanish videos, then filter by their country metadata.
	default:
		return nil, fmt.Errorf("unsupported trailer preference")
	}

	videos, err := c.movieVideos(ctx, movieID, language)
	if err != nil {
		return nil, err
	}

	var candidate *MovieVideo

	for _, video := range videos {
		if video.Site != "YouTube" ||
			video.Type != "Trailer" ||
			video.Language != language ||
			!youtubeKeyPattern.MatchString(video.Key) {
			continue
		}

		if preference == "es-ES" && video.Country != "ES" {
			continue
		}

		if preference == "es-419" &&
			!latinAmericanCountries[video.Country] {
			continue
		}

		selected := video

		if selected.Official {
			return &selected, nil
		}

		if candidate == nil {
			candidate = &selected
		}
	}

	return candidate, nil
}

func (c *Client) movieVideos(
	ctx context.Context,
	movieID int64,
	language string,
) ([]MovieVideo, error) {
	params := url.Values{}
	params.Set("language", language)

	var data struct {
		Results []MovieVideo `json:"results"`
	}

	err := c.requestVideoData(
		ctx,
		fmt.Sprintf("/movie/%d/videos", movieID),
		params,
		&data,
	)
	if err != nil {
		return nil, err
	}

	return data.Results, nil
}

func (c *Client) requestVideoData(
	ctx context.Context,
	path string,
	params url.Values,
	target any,
) error {
	endpoint := "https://api.themoviedb.org/3" + path

	if len(params) > 0 {
		endpoint += "?" + params.Encode()
	}

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint,
		nil,
	)
	if err != nil {
		return fmt.Errorf("create TMDB video request: %w", err)
	}

	request.Header.Set("Authorization", "Bearer "+c.token)
	request.Header.Set("Accept", "application/json")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("request TMDB video data: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusNotFound {
		return ErrMovieNotFound
	}

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf(
			"TMDB video data returned HTTP %d",
			response.StatusCode,
		)
	}

	if err := json.NewDecoder(
		io.LimitReader(response.Body, 4*1024*1024),
	).Decode(target); err != nil {
		return fmt.Errorf("decode TMDB video data: %w", err)
	}

	return nil
}
