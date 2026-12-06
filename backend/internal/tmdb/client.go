package tmdb

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type Movie struct {
	ID           int64   `json:"id"`
	Title        string  `json:"title"`
	Overview     string  `json:"overview"`
	PosterPath   *string `json:"poster_path"`
	BackdropPath *string `json:"backdrop_path"`
	ReleaseDate  string  `json:"release_date"`
	VoteAverage  float64 `json:"vote_average"`
	VoteCount    int     `json:"vote_count"`
}

type MoviePage struct {
	Page         int     `json:"page"`
	Results      []Movie `json:"results"`
	TotalPages   int     `json:"total_pages"`
	TotalResults int     `json:"total_results"`
}

type MovieGenre struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Client struct {
	token      string
	httpClient *http.Client
}

func NewClient(token string) *Client {
	return &Client{
		token: token,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (c *Client) Popular(
	ctx context.Context,
	pageNumber int,
) (MoviePage, error) {
	params := url.Values{}
	params.Set("language", "es-CO")
	params.Set("region", "CO")
	params.Set("page", strconv.Itoa(pageNumber))

	return c.requestMoviePage(ctx, "/movie/popular", params)
}

func (c *Client) Discover(
	ctx context.Context,
	pageNumber int,
	genreID int,
	order string,
) (MoviePage, error) {
	params := url.Values{}
	params.Set("language", "es-CO")
	params.Set("include_adult", "false")
	params.Set("include_video", "false")
	params.Set("page", strconv.Itoa(pageNumber))

	if genreID > 0 {
		params.Set("with_genres", strconv.Itoa(genreID))
	}

	colombia := time.FixedZone("Colombia", -5*60*60)
	today := time.Now().In(colombia).Format("2006-01-02")

	switch order {
	case "popular":
		params.Set("sort_by", "popularity.desc")

	case "rating":
		params.Set("sort_by", "vote_average.desc")
		params.Set("vote_count.gte", "300")
		params.Set("primary_release_date.lte", today)

	case "recent":
		params.Set("sort_by", "primary_release_date.desc")
		params.Set("primary_release_date.lte", today)

	default:
		return MoviePage{}, fmt.Errorf("unsupported movie order")
	}

	return c.requestMoviePage(ctx, "/discover/movie", params)
}

func (c *Client) MovieGenres(ctx context.Context) ([]MovieGenre, error) {
	params := url.Values{}
	params.Set("language", "es-ES")

	var result struct {
		Genres []MovieGenre `json:"genres"`
	}

	if err := c.requestJSON(
		ctx,
		"/genre/movie/list",
		params,
		&result,
	); err != nil {
		return nil, err
	}

	if result.Genres == nil {
		result.Genres = []MovieGenre{}
	}

	return result.Genres, nil
}

func (c *Client) requestMoviePage(
	ctx context.Context,
	path string,
	params url.Values,
) (MoviePage, error) {
	var page MoviePage

	if err := c.requestJSON(ctx, path, params, &page); err != nil {
		return MoviePage{}, err
	}

	if page.Results == nil {
		page.Results = []Movie{}
	}

	return page, nil
}

func (c *Client) requestJSON(
	ctx context.Context,
	path string,
	params url.Values,
	target any,
) error {
	endpoint := "https://api.themoviedb.org/3" +
		path + "?" + params.Encode()

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint,
		nil,
	)
	if err != nil {
		return fmt.Errorf("create TMDB request: %w", err)
	}

	request.Header.Set("Authorization", "Bearer "+c.token)
	request.Header.Set("Accept", "application/json")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("request TMDB: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf(
			"TMDB returned HTTP %d",
			response.StatusCode,
		)
	}

	if err := json.NewDecoder(
		io.LimitReader(response.Body, 4*1024*1024),
	).Decode(target); err != nil {
		return fmt.Errorf("decode TMDB response: %w", err)
	}

	return nil
}
