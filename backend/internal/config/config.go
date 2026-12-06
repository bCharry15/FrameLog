package config

import (
	"errors"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	TMDBReadAccessToken string
	DatabaseURL         string
	HTTPAddr            string
	CookieSecure        bool
}

func Load() (Config, error) {
	if err := godotenv.Load(".env"); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return Config{}, errors.New("could not load .env configuration")
		}
	}

	token := strings.TrimSpace(os.Getenv("TMDB_READ_ACCESS_TOKEN"))
	if token == "" {
		return Config{}, errors.New("TMDB_READ_ACCESS_TOKEN is required")
	}

	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}

	httpAddr := strings.TrimSpace(os.Getenv("HTTP_ADDR"))
	if httpAddr == "" {
		httpAddr = "127.0.0.1:8080"
	}

	cookieSecure := false

	if raw := strings.TrimSpace(os.Getenv("COOKIE_SECURE")); raw != "" {
		value, err := strconv.ParseBool(raw)
		if err != nil {
			return Config{}, errors.New(
				"COOKIE_SECURE must be true or false",
			)
		}

		cookieSecure = value
	}

	return Config{
		TMDBReadAccessToken: token,
		DatabaseURL:         databaseURL,
		HTTPAddr:            httpAddr,
		CookieSecure:        cookieSecure,
	}, nil
}
