package api

import (
	"context"
	"strconv"

	"github.com/redis/go-redis/v9"
)

// ClientConfig holds the rate limit settings for a specific client.
type ClientConfig struct {
	Algorithm  string `json:"algorithm"`
	Limit      int64  `json:"limit"`
	WindowSecs int64  `json:"window_secs"`
	BurstSize  int64  `json:"burst_size"`
}

// defaultConfig is used when a client has no config set yet.
var defaultConfig = ClientConfig{
	Algorithm:  "token_bucket",
	Limit:      100,
	WindowSecs: 60,
	BurstSize:  20,
}

// getClientConfig reads config for a client from Redis.
// Falls back to defaultConfig if nothing is stored yet.
func getClientConfig(ctx context.Context, client *redis.Client, clientID string) ClientConfig {
	key := "config:" + clientID
	data, err := client.HGetAll(ctx, key).Result()
	if err != nil || len(data) == 0 {
		return defaultConfig
	}

	cfg := defaultConfig

	if v, ok := data["algorithm"]; ok {
		cfg.Algorithm = v
	}
	if v, ok := data["limit"]; ok {
		cfg.Limit, _ = strconv.ParseInt(v, 10, 64)
	}
	if v, ok := data["window_secs"]; ok {
		cfg.WindowSecs, _ = strconv.ParseInt(v, 10, 64)
	}
	if v, ok := data["burst_size"]; ok {
		cfg.BurstSize, _ = strconv.ParseInt(v, 10, 64)
	}

	return cfg
}

// saveClientConfig writes config for a client into Redis.
func saveClientConfig(ctx context.Context, client *redis.Client, clientID string, cfg ClientConfig) error {
	key := "config:" + clientID
	return client.HSet(ctx, key,
		"algorithm", cfg.Algorithm,
		"limit", cfg.Limit,
		"window_secs", cfg.WindowSecs,
		"burst_size", cfg.BurstSize,
	).Err()
}
