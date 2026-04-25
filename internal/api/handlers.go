package api

import (
	"encoding/json"
	"net/http"
)

// A struct that will eventually hold dependencies — like your Redis connection. Empty for now, but later it becomes:
//
//	type Handler struct {
//	   store *store.RedisStore  // ← Redis goes here in Task 11
//	}
type Handler struct{}

// You're setting up the shape now so you don't have to restructure later.

// func NewHandler() *Handler
// A constructor function. Instead of letting callers create Handler{} directly, you control how it's built. When you add Redis later, you'll pass it in here:

// func NewHandler(s *store.RedisStore) *Handler {
//     return &Handler{store: s}
// }

func NewHandler() *Handler {
	return &Handler{}
}

// A method attached to Handler. The (h *Handler) part means "this function belongs to Handler, and h is how you access it inside."

// Why attach it to a struct instead of just writing a plain function? Because your handler needs access to the Redis connection stored in h. A plain function has no way to reach it.

// so later Inside the function, you can do things like h.store.Get(...) to interact with Redis. For now, it just returns a simple JSON response indicating the service is healthy.

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})

}
