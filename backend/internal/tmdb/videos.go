package tmdb

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
)

type MovieVideo struct {
	Name     string `json:"name"`
	Key      string `json:"key"`
	Site     string `json:"site"`
	Type     string `json:"type"`
	Official bool   `json:"official"`
	Language string `json:"iso_639_1"`
}

var youtubeKeyPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{11}$`)

func (c *Client) Trailer(
	ctx context.Context,
	movieID int64,
) (*MovieVideo, error) {
	for _, language := range []string{"es-ES", "en-US"} {
		videos, err := c.movieVideos(ctx, movieID, language)
		if err != nil {
			return nil, err
		}

		var candidate *MovieVideo

		for _, video := range videos {
			if video.Site != "YouTube" ||
				video.Type != "Trailer" ||
				!youtubeKeyPattern.MatchString(video.Key) {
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

		if candidate != nil {
			return candidate, nil
		}
	}

	return nil, nil
}

func (c *Client) movieVideos(
	ctx context.Context,
	movieID int64,
	language string,
) ([]MovieVideo, error) {
	endpoint := fmt.Sprintf(
		"https://api.themoviedb.org/3/movie/%d/videos?language=%s",
		movieID,
		language,
	)

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("create movie videos request: %w", err)
	}

	request.Header.Set("Authorization", "Bearer "+c.token)
	request.Header.Set("Accept", "application/json")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("request movie videos: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusNotFound {
		return nil, ErrMovieNotFound
	}

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"TMDB videos returned HTTP %d",
			response.StatusCode,
		)
	}

	var data struct {
		Results []MovieVideo `json:"results"`
	}

	err = json.NewDecoder(
		io.LimitReader(response.Body, 4*1024*1024),
	).Decode(&data)
	if err != nil {
		return nil, fmt.Errorf("decode movie videos: %w", err)
	}

	return data.Results, nil
}
