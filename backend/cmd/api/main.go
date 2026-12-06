package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"framelog/backend/internal/auth"
	"framelog/backend/internal/catalog"
	"framelog/backend/internal/config"
	"framelog/backend/internal/database"
	"framelog/backend/internal/reviews"
	"framelog/backend/internal/tmdb"
	"framelog/backend/internal/watchlist"
	"framelog/backend/internal/webui"
)

type HealthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	response := HealthResponse{
		Status:  "ok",
		Service: "framelog-api",
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode health response: %v", err)
	}
}

func main() {
	appConfig, err := config.Load()
	if err != nil {
		log.Printf("Configuration error: %v", err)
		return
	}

	log.Println("Connecting to PostgreSQL...")

	db, err := database.Open(context.Background(), appConfig.DatabaseURL)
	if err != nil {
		log.Printf("Database initialization failed: %v", err)
		return
	}
	defer db.Close()

	log.Println("PostgreSQL connection established")

	tmdbClient := tmdb.NewClient(appConfig.TMDBReadAccessToken)

	catalogHandler := catalog.NewHandler(tmdbClient)
	reviewsHandler := reviews.NewHandler(db, tmdbClient)
	watchlistHandler := watchlist.NewHandler(db, tmdbClient)

	passwordResetHandler, err := auth.NewPasswordResetHandler(db)
	if err != nil {
		log.Printf("Password reset configuration error: %v", err)
		return
	}

	mux := http.NewServeMux()
	originProtection := http.NewCrossOriginProtection()

	mux.HandleFunc("GET /api/v1/health/live", healthHandler)

	mux.HandleFunc("GET /api/v1/movies", catalogHandler.ListMovies)
	mux.HandleFunc("GET /api/v1/genres", catalogHandler.GetGenres)
	mux.HandleFunc("GET /api/v1/movies/search", catalogHandler.SearchMovies)
	mux.HandleFunc("GET /api/v1/movies/{id}", catalogHandler.GetMovie)
	mux.HandleFunc("GET /api/v1/movies/{id}/trailer", catalogHandler.GetTrailer)
	mux.HandleFunc(
		"GET /api/v1/movies/{id}/providers",
		catalogHandler.GetProviders,
	)

	mux.HandleFunc("POST /api/v1/auth/register", auth.RegisterHandler(db))

	mux.Handle(
		"POST /api/v1/auth/login",
		originProtection.Handler(auth.LoginHandler(db, appConfig.CookieSecure)),
	)

	mux.HandleFunc("GET /api/v1/auth/me", auth.MeHandler(db))

	mux.Handle(
		"POST /api/v1/auth/logout",
		originProtection.Handler(auth.LogoutHandler(db, appConfig.CookieSecure)),
	)

	mux.Handle(
		"POST /api/v1/auth/forgot-password",
		originProtection.Handler(
			http.HandlerFunc(passwordResetHandler.Forgot),
		),
	)

	mux.Handle(
		"POST /api/v1/auth/reset-password",
		originProtection.Handler(
			http.HandlerFunc(passwordResetHandler.Reset),
		),
	)

	mux.HandleFunc(
		"GET /api/v1/movies/{id}/reviews",
		reviewsHandler.List,
	)

	mux.HandleFunc(
		"GET /api/v1/movies/{id}/reviews/me",
		reviewsHandler.GetMine,
	)

	mux.Handle(
		"PUT /api/v1/movies/{id}/reviews/me",
		originProtection.Handler(
			http.HandlerFunc(reviewsHandler.Save),
		),
	)

	mux.Handle(
		"DELETE /api/v1/movies/{id}/reviews/me",
		originProtection.Handler(
			http.HandlerFunc(reviewsHandler.DeleteMine),
		),
	)

	mux.HandleFunc(
		"GET /api/v1/watchlist",
		watchlistHandler.List,
	)

	mux.HandleFunc(
		"GET /api/v1/movies/{id}/watchlist/me",
		watchlistHandler.Status,
	)

	mux.Handle(
		"PUT /api/v1/movies/{id}/watchlist/me",
		originProtection.Handler(
			http.HandlerFunc(watchlistHandler.Save),
		),
	)

	mux.Handle(
		"DELETE /api/v1/movies/{id}/watchlist/me",
		originProtection.Handler(
			http.HandlerFunc(watchlistHandler.Delete),
		),
	)

	mux.Handle("/", webui.NewHandler("./public"))

	server := &http.Server{
		Addr:              appConfig.HTTPAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("FrameLog API listening on http://%s", server.Addr)

	if err := server.ListenAndServe(); err != nil &&
		err != http.ErrServerClosed {
		log.Printf("Server failed: %v", err)
	}
}
