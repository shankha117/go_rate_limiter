package algorithms

import (
	"context"
	"testing"

	"github.com/redis/go-redis/v9"
)

func NewTestRedis(t *testing.T) *redis.Client {

	t.Helper()

	client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	if err := client.Ping(context.Background()).Err(); err != nil {
		t.Skipf("redis not available: %v", err)
	}
	return client

}
