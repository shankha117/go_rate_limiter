package store

import (
	"context"
	"log"
	"sync/atomic"

	"github.com/redis/go-redis/v9"
)

// It's the circuit breaker counter. If Redis goes down, every request would fail and return an error.
// Instead, after 5 consecutive failures, IsHealthy() returns false and the algorithms skip Redis entirely
// — they just allow the request. This prevents your rate limiter from taking down your whole service when Redis is unavailable.

type RedisStore struct {
	// client manages a pool of Redis connections automatically.
	// You never create or close individual connections — go-redis handles that.
	client *redis.Client

	// atomic.Int64 is used because multiple requests hit this concurrently.
	// Without atomic, two requests arriving at the same time could both read failureCount = 4, both add 1, and both write 5 — so you only get one increment instead of two. This is called a race condition.

	// atomic.Int64 solves this by making read-modify-write a single uninterruptible CPU instruction. No other goroutine can sneak in between the read and the write.

	// s.failureCount.Add(1)   // read + increment + write — all one atomic operation
	// s.failureCount.Load()   // safe read — guaranteed not mid-write
	// s.failureCount.Store(0) // safe write — guaranteed not mid-read
	// The alternative is a sync.Mutex lock — but that's heavier. For a simple counter, atomic is the right tool.

	failureCount atomic.Int64
}

// NewRedisStore parses the Redis URL and creates the client.

func NewRedisStore(redisURL string) (*RedisStore, error) {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, err
	}

	client := redis.NewClient(opts)
	return &RedisStore{client: client}, nil

}

func (s *RedisStore) Client() *redis.Client {
	return s.client
}

// Ping checks if Redis is reachable. Called once at startup.
func (s *RedisStore) Ping(ctx context.Context) error {
	return s.client.Ping(ctx).Err()
}

// IsHealthy returns false once 5 consecutive failures have been recorded.
func (s *RedisStore) IsHealthy() bool {
	return s.failureCount.Load() < 5
}

// RecordFailure increments the failure counter and logs the error.
func (s *RedisStore) RecordFailure(err error) {
	s.failureCount.Add(1)
	log.Printf("Redis error: %v (failure count: %d)", err, s.failureCount.Load())

}

// ResetFailures clears the counter after a successful Redis operation.
func (s *RedisStore) ResetFailures() {
	s.failureCount.Store(0)
}
