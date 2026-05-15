package algorithms

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// tokenBucketLua refills tokens based on elapsed time, then consumes one if available.
const tokenBucketLua = `
local key = KEYS[1]
local now = tonumber(ARGV[1])
local rate = tonumber(ARGV[2])
local burst = tonumber(ARGV[3])

local data = redis.call('HMGET', key, 'tokens', 'last_refill')
local tokens = tonumber(data[1]) or burst
local last_refill = tonumber(data[2]) or now
local elapsed = (now - last_refill) / 1000.0
local new_tokens = math.min(burst, tokens + elapsed * rate)

if new_tokens >= 1 then
    redis.call('HMSET', key, 'tokens', new_tokens - 1, 'last_refill', now)
    redis.call('EXPIRE', key, math.ceil(burst / rate) + 1)
    return {1, math.floor(new_tokens - 1)}
else
    return {0, 0}
end
`

type TokenBucket struct {
	client *redis.Client
	config AlgoConfig
	script *redis.Script
}

func NewTokenBucket(client *redis.Client, cfg AlgoConfig) *TokenBucket {
	return &TokenBucket{
		client: client,
		config: cfg,
		script: redis.NewScript(tokenBucketLua),
	}
}

func (tb *TokenBucket) Allow(ctx context.Context, clientID string) (Result, error) {
	key := fmt.Sprintf("rate:tb:%s", clientID)
	now := time.Now().UnixMilli()

	res, err := tb.script.Run(ctx, tb.client, []string{key},
		now, tb.config.Limit, tb.config.BurstSize,
	).Slice()

	if err != nil {
		return Result{Allowed: true}, err
	}

	allowed := res[0].(int64) == 1
	remaining := res[1].(int64)

	return Result{Allowed: allowed, Remaining: remaining}, nil
}

func (tb *TokenBucket) Reset(ctx context.Context, clientID string) error {
	key := fmt.Sprintf("rate:tb:%s", clientID)
	return tb.client.Del(ctx, key).Err()
}

func (tb *TokenBucket) Status(ctx context.Context, clientID string) (Result, error) {
	key := fmt.Sprintf("rate:tb:%s", clientID)
	now := time.Now().UnixMilli()

	data, err := tb.client.HMGet(ctx, key, "tokens", "last_refill").Result()
	if err != nil {
		return Result{}, err
	}

	var tokens, lastRefill float64

	if data[0] != nil {
		fmt.Sscanf(data[0].(string), "%f", &tokens)
	} else {
		tokens = float64(tb.config.BurstSize)
	}

	if data[1] != nil {
		fmt.Sscanf(data[1].(string), "%f", &lastRefill)
	} else {
		lastRefill = float64(now)
	}

	elapsed := (float64(now) - lastRefill) / 1000.0
	current := tokens + elapsed*float64(tb.config.Limit)
	if current > float64(tb.config.BurstSize) {
		current = float64(tb.config.BurstSize)
	}

	return Result{
		Allowed:   current >= 1,
		Remaining: int64(current),
	}, nil
}
