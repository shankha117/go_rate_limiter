package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/shankha-sinha/go-rate-limiter/internal/algorithms"
	"github.com/shankha-sinha/go-rate-limiter/internal/store"
)

// A struct that will eventually hold dependencies — like your Redis connection. Empty for now, but later it becomes:
//
//	type Handler struct {
//	   store *store.RedisStore  // ← Redis goes here in Task 11
//	}
type Handler struct {
	store *store.RedisStore
}

// You're setting up the shape now so you don't have to restructure later.

// func NewHandler() *Handler
// A constructor function. Instead of letting callers create Handler{} directly, you control how it's built. When you add Redis later, you'll pass it in here:

// func NewHandler(s *store.RedisStore) *Handler {
//     return &Handler{store: s}
// }

func NewHandler(s *store.RedisStore) *Handler {
	return &Handler{store: s}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// --- /api/v1/limit ---

type LimitRequest struct {
	ClientID string `json:"client_id"`
}

type LimitResponse struct {
	Allowed    bool   `json:"allowed"`
	Remaining  int64  `json:"remaining"`
	RetryAfter int64  `json:"retry_after,omitempty"`
	ClientID   string `json:"client_id"`
	Algorithm  string `json:"algorithm"`
}

func (h *Handler) Limit(w http.ResponseWriter, r *http.Request) {
	var req LimitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ClientID == "" {
		http.Error(w, `{"error":"client_id is required"}`, http.StatusBadRequest)
		return
	}

	cfg := getClientConfig(r.Context(), h.store.Client(), req.ClientID)

	start := time.Now()
	limiter := h.buildLimiter(cfg)
	result, err := limiter.Allow(r.Context(), req.ClientID)
	_ = start // will be used for metrics in Task 14

	if err != nil {
		h.store.RecordFailure(err)
	} else {
		h.store.ResetFailures()
	}

	status := http.StatusOK
	if !result.Allowed {
		status = http.StatusTooManyRequests
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(LimitResponse{
		Allowed:    result.Allowed,
		Remaining:  result.Remaining,
		RetryAfter: result.RetryAfter,
		ClientID:   req.ClientID,
		Algorithm:  cfg.Algorithm,
	})
}

// --- /api/v1/status/:client_id ---

func (h *Handler) Status(w http.ResponseWriter, r *http.Request) {
	clientID := chi.URLParam(r, "client_id")
	cfg := getClientConfig(r.Context(), h.store.Client(), clientID)
	limiter := h.buildLimiter(cfg)

	result, err := limiter.Status(r.Context(), clientID)
	if err != nil {
		http.Error(w, `{"error":"failed to get status"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"client_id": clientID,
		"algorithm": cfg.Algorithm,
		"allowed":   result.Allowed,
		"remaining": result.Remaining,
		"limit":     cfg.Limit,
	})
}

// --- /api/v1/config ---

type ConfigRequest struct {
	ClientID   string `json:"client_id"`
	Algorithm  string `json:"algorithm"`
	Limit      int64  `json:"limit"`
	WindowSecs int64  `json:"window_secs"`
	BurstSize  int64  `json:"burst_size"`
}

func (h *Handler) Config(w http.ResponseWriter, r *http.Request) {
	var req ConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ClientID == "" {
		http.Error(w, `{"error":"client_id is required"}`, http.StatusBadRequest)
		return
	}

	cfg := ClientConfig{
		Algorithm:  req.Algorithm,
		Limit:      req.Limit,
		WindowSecs: req.WindowSecs,
		BurstSize:  req.BurstSize,
	}

	// fill in defaults for any missing fields
	if cfg.Algorithm == "" {
		cfg.Algorithm = defaultConfig.Algorithm
	}
	if cfg.Limit == 0 {
		cfg.Limit = defaultConfig.Limit
	}
	if cfg.WindowSecs == 0 {
		cfg.WindowSecs = defaultConfig.WindowSecs
	}
	if cfg.BurstSize == 0 {
		cfg.BurstSize = defaultConfig.BurstSize
	}

	if err := saveClientConfig(r.Context(), h.store.Client(), req.ClientID, cfg); err != nil {
		http.Error(w, `{"error":"failed to save config"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"client_id": req.ClientID,
		"config":    cfg,
	})
}

// --- /api/v1/reset/:client_id ---

func (h *Handler) Reset(w http.ResponseWriter, r *http.Request) {
	clientID := chi.URLParam(r, "client_id")
	cfg := getClientConfig(r.Context(), h.store.Client(), clientID)
	limiter := h.buildLimiter(cfg)

	if err := limiter.Reset(r.Context(), clientID); err != nil {
		http.Error(w, `{"error":"failed to reset"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"client_id": clientID,
		"status":    "reset",
	})
}

// --- helpers ---

// buildLimiter picks the right algorithm based on the client's config.
func (h *Handler) buildLimiter(cfg ClientConfig) algorithms.RateLimiter {
	algoCfg := algorithms.AlgoConfig{
		Limit:      cfg.Limit,
		WindowSecs: cfg.WindowSecs,
		BurstSize:  cfg.BurstSize,
	}

	if cfg.Algorithm == "sliding_window" {
		// sliding window added in Task 9
		return algorithms.NewTokenBucket(h.store.Client(), algoCfg)
	}
	return algorithms.NewTokenBucket(h.store.Client(), algoCfg)
}
