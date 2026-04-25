package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/shankha-sinha/go-rate-limiter/internal/api"
	"github.com/shankha-sinha/go-rate-limiter/internal/config"
)

func main() {

	cfg := config.Load()

	r := chi.NewRouter()

	// imported the api package and created a new Handler instance. This is where you'll eventually pass in your Redis connection.
	h := api.NewHandler() // Create a new Handler instance. Later, you'll pass in the Redis connection here.

	// Define your routes. For now, just a health check endpoint.
	r.Get("/health", h.Health)

	log.Printf("Server starting on :%s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, r))
}
