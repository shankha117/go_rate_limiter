package algorithms

import "context"

type Result struct {
	Allowed    bool
	Remaining  int64
	RetryAfter int64 // seconds until the next request is allowed
}

// AlgoConfig holds the rate limit settings for one client.
type AlgoConfig struct {
	Limit      int64
	WindowSecs int64
	BurstSize  int64
}

// RateLimiter is the contract all algorithm implementations must satisfy.
// Any type with these three methods automatically implements this interface.
type RateLimiter interface {
	Allow(ctx context.Context, clientID string) (Result, error)
	Reset(ctx context.Context, clientID string) error
	Status(ctx context.Context, clientID string) (Result, error)
}
