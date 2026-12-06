package tmdb

import (
	"context"
	"net/url"
	"strconv"
)

func (c *Client) Search(
	ctx context.Context,
	query string,
	pageNumber int,
) (MoviePage, error) {
	params := url.Values{}
	params.Set("query", query)
	params.Set("language", "es-CO")
	params.Set("include_adult", "false")
	params.Set("page", strconv.Itoa(pageNumber))

	return c.requestMoviePage(ctx, "/search/movie", params)
}
