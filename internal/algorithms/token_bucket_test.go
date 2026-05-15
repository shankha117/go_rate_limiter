package algorithms

import (
	"context"
	"testing"
)

func TestTokenBucketAllow(t *testing.T) {
	client := NewTestRedis(t)
	ctx := context.Background()

	cfg := AlgoConfig{Limit: 2, WindowSecs: 60, BurstSize: 3}
	tb := NewTokenBucket(client, cfg)

	clientID := "test-tb-allow"
	client.Del(ctx, "rate:tb:"+clientID)

	for i := 0; i < 3; i++ {
		result, err := tb.Allow(ctx, clientID)
		if err != nil {
			t.Fatalf("unexpected error on request %d: %v", i+1, err)
		}
		if !result.Allowed {
			t.Fatalf("request %d should be allowed (burst=%d)", i+1, cfg.BurstSize)
		}
	}

	result, err := tb.Allow(ctx, clientID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Allowed {
		t.Fatal("4th request should be denied (bucket empty)")
	}

	client.Del(ctx, "rate:tb:"+clientID)
}

func TestTokenBucketReset(t *testing.T) {
	client := NewTestRedis(t)
	ctx := context.Background()

	cfg := AlgoConfig{Limit: 1, WindowSecs: 60, BurstSize: 1}
	tb := NewTokenBucket(client, cfg)

	clientID := "test-tb-reset"
	client.Del(ctx, "rate:tb:"+clientID)

	tb.Allow(ctx, clientID) // consume the only token

	tb.Reset(ctx, clientID)

	result, err := tb.Allow(ctx, clientID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Allowed {
		t.Fatal("request after reset should be allowed")
	}

	client.Del(ctx, "rate:tb:"+clientID)
}
