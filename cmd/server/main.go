package main

import (
	"context"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/shankha-sinha/go-rate-limiter/internal/api"
	"github.com/shankha-sinha/go-rate-limiter/internal/config"
	"github.com/shankha-sinha/go-rate-limiter/internal/store"
)

func main() {

	cfg := config.Load()

	redisStore, err := store.NewRedisStore(cfg.RedisURL)
	if err != nil {
		log.Fatalf("Failed to create Redis store: %v", err)
	}

	// context.Background() is the root context — empty, no deadline, never cancelled.
	// We use it here because we're at startup, outside of any request.
	// Inside HTTP handlers we'll use r.Context() instead, which cancels if the client disconnects.
	if err := redisStore.Ping(context.Background()); err != nil {
		log.Printf("warning: redis not reachable at startup: %v", err)
	} else {
		log.Println("connected to Redis")
	}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// imported the api package and created a new Handler instance. This is where you'll eventually pass in your Redis connection.
	h := api.NewHandler(redisStore) // Create a new Handler instance. Later, you'll pass in the Redis connection here.

	// Define your routes. For now, just a health check endpoint.
	r.Get("/health", h.Health)

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/limit", h.Limit)
		r.Get("/status/{client_id}", h.Status)
		r.Post("/config", h.Config)
		r.Delete("/reset/{client_id}", h.Reset)
	})

	log.Printf("Server starting on :%s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, r))

}
