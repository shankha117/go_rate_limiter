# Distributed Rate Limiter — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a production-grade distributed rate limiter in Go with Redis backend, two algorithms (sliding window + token bucket), a REST API, importable Go middleware, Prometheus metrics, and benchmark-verified performance numbers.

**Architecture:** Incremental build — start with a working HTTP server, add Redis, implement both algorithms using atomic Lua scripts, expose four REST endpoints, publish an importable middleware package, add Prometheus instrumentation, containerize with Docker, and finish with benchmark tests that produce real performance numbers.

**Tech Stack:** Go 1.22.1, Redis 7 (Docker), chi v5 router, go-redis/v9, prometheus/client_golang, Docker Compose

**Module name:** `github.com/shankha-sinha/go-rate-limiter`

---

## File Map

| File | Responsibility |
|------|---------------|
| `cmd/server/main.go` | Entry point — wires config, store, handlers, router |
| `internal/config/config.go` | Reads env vars, returns typed Config struct |
| `internal/store/redis.go` | Redis client wrapper with fail-open circuit breaker |
| `internal/algorithms/interface.go` | RateLimiter interface + shared Result/Config types |
| `internal/algorithms/sliding_window.go` | Sliding window impl (Redis sorted set + Lua) |
| `internal/algorithms/token_bucket.go` | Token bucket impl (Redis hash + Lua) |
| `internal/api/handlers.go` | HTTP handlers for all 4 REST endpoints |
| `internal/api/middleware.go` | Request logging middleware |
| `internal/metrics/prometheus.go` | Prometheus counters, histograms, registration |
| `pkg/middleware/limiter.go` | Importable rate-limiting middleware for other Go services |
| `benchmark_test.go` | Go benchmarks — produces the resume numbers |
| `docker-compose.yml` | Redis container (dev) + app container (prod) |
| `Dockerfile` | Multi-stage Go build |

---

## Task 1: Initialize Go Module

**Go concept:** A Go module is a collection of packages with a name (module path) tracked in `go.mod`. Think of it like `package.json` in Node. The module name is how other files import your packages.

**Files:**
- Create: `go.mod`

- [ ] **Step 1: Initialize the module**

```bash
cd /Users/shankha.sinha/Desktop/go_rate_limiter
go mod init github.com/shankha-sinha/go-rate-limiter
```

Expected output:
```
go: creating new go.mod: module github.com/shankha-sinha/go-rate-limiter
```

- [ ] **Step 2: Verify go.mod was created**

```bash
cat go.mod
```

Expected output:
```
module github.com/shankha-sinha/go-rate-limiter

go 1.22.1
```

- [ ] **Step 3: Commit**

```bash
git add go.mod
git commit -m "feat: initialize go module"
```

---

## Task 2: Hello World HTTP Server

**Go concept:** Every Go program starts in the `main` package with a `main()` function. `net/http` is the standard library HTTP package — no framework needed for a basic server. `http.HandleFunc` registers a route. `http.ListenAndServe` starts the server and blocks forever.

**Files:**
- Create: `cmd/server/main.go`

- [ ] **Step 1: Create the directory and file**

```bash
mkdir -p cmd/server
```

- [ ] **Step 2: Write the file**

Create `cmd/server/main.go`:

```go
package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "OK")
	})

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
```

- [ ] **Step 3: Run it**

```bash
go run cmd/server/main.go
```

Expected output:
```
2026/04/23 00:00:00 Server starting on :8080
```

- [ ] **Step 4: Test it in another terminal**

```bash
curl localhost:8080/health
```

Expected output:
```
OK
```

Stop the server with `Ctrl+C`.

- [ ] **Step 5: Commit**

```bash
git add cmd/server/main.go
git commit -m "feat: add hello world HTTP server"
```

---

## Task 3: Add Chi Router + Structured Handlers

**Go concept:** A **struct** is a type that groups fields together — like a class without inheritance. A **method** is a function attached to a struct (written as `func (h *Handler) Name(...)`). Chi is a lightweight router that gives cleaner URL parameter extraction than stdlib.

**Files:**
- Create: `internal/api/handlers.go`
- Modify: `cmd/server/main.go`

- [ ] **Step 1: Install chi**

```bash
go get github.com/go-chi/chi/v5
```

Expected: updates `go.mod` and creates `go.sum`.

- [ ] **Step 2: Create the handlers file**

Create `internal/api/handlers.go`:

```go
package api

import (
	"encoding/json"
	"net/http"
)

// Handler holds dependencies that all HTTP handlers share.
type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
```

- [ ] **Step 3: Update main.go to use chi and the handler**

Rewrite `cmd/server/main.go`:

```go
package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/shankha-sinha/go-rate-limiter/internal/api"
)

func main() {
	r := chi.NewRouter()
	h := api.NewHandler()

	r.Get("/health", h.Health)

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
```

- [ ] **Step 4: Run and test**

```bash
go run cmd/server/main.go
```

In another terminal:
```bash
curl -s localhost:8080/health
```

Expected output:
```json
{"status":"ok"}
```

Stop the server with `Ctrl+C`.

- [ ] **Step 5: Write a test for the handler**

Create `internal/api/handlers_test.go`:

```go
package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	h := NewHandler()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	h.Health(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
}
```

- [ ] **Step 6: Run the test**

```bash
go test ./internal/api/...
```

Expected output:
```
ok  	github.com/shankha-sinha/go-rate-limiter/internal/api
```

- [ ] **Step 7: Commit**

```bash
git add internal/api/handlers.go internal/api/handlers_test.go cmd/server/main.go go.mod go.sum
git commit -m "feat: add chi router and structured handler"
```

---

## Task 4: Configuration Module

**Go concept:** `os.Getenv` reads environment variables. A Config struct centralizes all settings so you never scatter magic strings through the codebase. This is how real Go services are configured.

**Files:**
- Create: `internal/config/config.go`

- [ ] **Step 1: Create the config file**

Create `internal/config/config.go`:

```go
package config

import "os"

type Config struct {
	Port     string
	RedisURL string
}

func Load() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "redis://localhost:6379"
	}

	return &Config{
		Port:     port,
		RedisURL: redisURL,
	}
}
```

- [ ] **Step 2: Update main.go to use config**

Rewrite `cmd/server/main.go`:

```go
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
	h := api.NewHandler()

	r.Get("/health", h.Health)

	log.Printf("Server starting on :%s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, r))
}
```

- [ ] **Step 3: Run and verify**

```bash
go run cmd/server/main.go
```

Expected output:
```
2026/04/23 00:00:00 Server starting on :8080
```

Stop with `Ctrl+C`.

- [ ] **Step 4: Write config test**

Create `internal/config/config_test.go`:

```go
package config

import (
	"os"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	os.Unsetenv("PORT")
	os.Unsetenv("REDIS_URL")

	cfg := Load()

	if cfg.Port != "8080" {
		t.Errorf("expected port 8080, got %s", cfg.Port)
	}
	if cfg.RedisURL != "redis://localhost:6379" {
		t.Errorf("expected default redis URL, got %s", cfg.RedisURL)
	}
}

func TestLoadFromEnv(t *testing.T) {
	os.Setenv("PORT", "9090")
	os.Setenv("REDIS_URL", "redis://myhost:6379")
	defer os.Unsetenv("PORT")
	defer os.Unsetenv("REDIS_URL")

	cfg := Load()

	if cfg.Port != "9090" {
		t.Errorf("expected port 9090, got %s", cfg.Port)
	}
}
```

- [ ] **Step 5: Run the test**

```bash
go test ./internal/config/...
```

Expected output:
```
ok  	github.com/shankha-sinha/go-rate-limiter/internal/config
```

- [ ] **Step 6: Commit**

```bash
git add internal/config/ cmd/server/main.go
git commit -m "feat: add configuration module"
```

---

## Task 5: Start Redis with Docker Compose

**Go concept:** No Go here — this is infrastructure. Redis will be your shared state store. Docker Compose lets you run Redis with a single command.

**Files:**
- Create: `docker-compose.yml`

- [ ] **Step 1: Create docker-compose.yml**

Create `docker-compose.yml` at the project root:

```yaml
version: "3.9"

services:
  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    command: redis-server --save "" --appendonly no
```

- [ ] **Step 2: Start Redis**

```bash
docker-compose up -d redis
```

Expected output:
```
[+] Running 1/1
 ✔ Container go_rate_limiter-redis-1  Started
```

- [ ] **Step 3: Verify Redis is running**

```bash
docker-compose exec redis redis-cli ping
```

Expected output:
```
PONG
```

- [ ] **Step 4: Commit**

```bash
git add docker-compose.yml
git commit -m "feat: add docker-compose with Redis"
```

---

## Task 6: Redis Store

**Go concept:** An **interface** in Go is a contract — it says "any type that has these methods counts as this type." Here, `RedisStore` wraps the raw Redis client and handles the circuit breaker (fail-open on error). `error` is a built-in type; functions that can fail return it as their last return value.

**Files:**
- Create: `internal/store/redis.go`

- [ ] **Step 1: Install go-redis**

```bash
go get github.com/redis/go-redis/v9
```

- [ ] **Step 2: Create the store file**

Create `internal/store/redis.go`:

```go
package store

import (
	"context"
	"log"
	"sync/atomic"

	"github.com/redis/go-redis/v9"
)

type RedisStore struct {
	client       *redis.Client
	failureCount atomic.Int64
}

func NewRedisStore(redisURL string) (*RedisStore, error) {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, err
	}

	client := redis.NewClient(opts)
	return &RedisStore{client: client}, nil
}

// Client returns the underlying redis client for use in algorithms.
func (s *RedisStore) Client() *redis.Client {
	return s.client
}

// Ping checks if Redis is reachable.
func (s *RedisStore) Ping(ctx context.Context) error {
	return s.client.Ping(ctx).Err()
}

// IsHealthy returns false if Redis has had too many recent failures.
func (s *RedisStore) IsHealthy() bool {
	return s.failureCount.Load() < 5
}

// RecordFailure increments the failure counter and logs it.
func (s *RedisStore) RecordFailure(err error) {
	s.failureCount.Add(1)
	log.Printf("redis failure (count=%d): %v", s.failureCount.Load(), err)
}

// ResetFailures clears the failure counter after a successful operation.
func (s *RedisStore) ResetFailures() {
	s.failureCount.Store(0)
}
```

- [ ] **Step 3: Update main.go to connect to Redis**

Rewrite `cmd/server/main.go`:

```go
package main

import (
	"context"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/shankha-sinha/go-rate-limiter/internal/api"
	"github.com/shankha-sinha/go-rate-limiter/internal/config"
	"github.com/shankha-sinha/go-rate-limiter/internal/store"
)

func main() {
	cfg := config.Load()

	redisStore, err := store.NewRedisStore(cfg.RedisURL)
	if err != nil {
		log.Fatalf("failed to create redis store: %v", err)
	}

	if err := redisStore.Ping(context.Background()); err != nil {
		log.Printf("warning: redis not reachable at startup: %v", err)
	} else {
		log.Println("connected to Redis")
	}

	r := chi.NewRouter()
	h := api.NewHandler()

	r.Get("/health", h.Health)

	log.Printf("Server starting on :%s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, r))
}
```

- [ ] **Step 4: Make sure Redis is running, then test**

```bash
docker-compose up -d redis
go run cmd/server/main.go
```

Expected output:
```
2026/04/23 00:00:00 connected to Redis
2026/04/23 00:00:00 Server starting on :8080
```

Stop with `Ctrl+C`.

- [ ] **Step 5: Commit**

```bash
git add internal/store/ cmd/server/main.go go.mod go.sum
git commit -m "feat: add Redis store with circuit breaker"
```

---

## Task 7: Rate Limiter Interface

**Go concept:** An **interface** defines a contract. Any type that has `Allow`, `Reset`, and `Status` methods *automatically* satisfies this interface — no explicit declaration needed. This is how Go achieves polymorphism. The handler will call `limiter.Allow()` without knowing which algorithm is underneath.

**Files:**
- Create: `internal/algorithms/interface.go`

- [ ] **Step 1: Create the interface file**

Create `internal/algorithms/interface.go`:

```go
package algorithms

import "context"

// Result is what every algorithm returns after evaluating a request.
type Result struct {
	Allowed    bool
	Remaining  int64
	RetryAfter int64 // seconds until the client can retry (0 if allowed)
}

// AlgoConfig holds per-client rate limit settings.
type AlgoConfig struct {
	Limit      int64 // max requests per window
	WindowSecs int64 // window size in seconds (for sliding window)
	BurstSize  int64 // max burst size (for token bucket)
}

// RateLimiter is the contract all algorithm implementations must satisfy.
type RateLimiter interface {
	Allow(ctx context.Context, clientID string) (Result, error)
	Reset(ctx context.Context, clientID string) error
	Status(ctx context.Context, clientID string) (Result, error)
}
```

- [ ] **Step 2: Verify it compiles**

```bash
go build ./internal/algorithms/...
```

Expected: no output (success).

- [ ] **Step 3: Commit**

```bash
git add internal/algorithms/interface.go
git commit -m "feat: add rate limiter interface"
```

---

## Task 8: Token Bucket Algorithm *(E2E first)*

> **Why token bucket first?** It uses a simple Redis hash (2 fields), making it easier to wire end-to-end before adding the sliding window. Once the full flow works with token bucket, sliding window drops in with zero handler changes.

**Go concept:** A **Lua script** in Redis runs atomically — Redis executes the whole script as a single uninterruptible operation. `redis.NewScript()` compiles it once; `script.Run()` executes it. `KEYS` and `ARGV` are the Redis-conventional names for script arguments. A Redis **hash** stores multiple fields under one key (`HMGET`/`HMSET`).

**Files:**
- Create: `internal/algorithms/helpers_test.go`
- Create: `internal/algorithms/token_bucket.go`
- Create: `internal/algorithms/token_bucket_test.go`

- [ ] **Step 1: Create the shared test helper**

Create `internal/algorithms/helpers_test.go`:

```go
package algorithms

import (
	"context"
	"testing"

	"github.com/redis/go-redis/v9"
)

// newTestRedis returns a Redis client for tests. Skips the test if Redis is unavailable.
func newTestRedis(t *testing.T) *redis.Client {
	t.Helper()
	client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	if err := client.Ping(context.Background()).Err(); err != nil {
		t.Skipf("redis not available: %v", err)
	}
	return client
}
```

- [ ] **Step 2: Create the token bucket file**

Create `internal/algorithms/token_bucket.go`:

```go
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
		// fail open: if Redis is down, allow the request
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
```

- [ ] **Step 3: Create the test file**

Create `internal/algorithms/token_bucket_test.go`:

```go
package algorithms

import (
	"context"
	"testing"
)

func TestTokenBucketAllow(t *testing.T) {
	client := newTestRedis(t)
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
	client := newTestRedis(t)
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
```

- [ ] **Step 4: Run the tests (Redis must be running)**

```bash
go test ./internal/algorithms/... -run TestTokenBucket -v
```

Expected output:
```
=== RUN   TestTokenBucketAllow
--- PASS: TestTokenBucketAllow
=== RUN   TestTokenBucketReset
--- PASS: TestTokenBucketReset
PASS
ok  	github.com/shankha-sinha/go-rate-limiter/internal/algorithms
```

- [ ] **Step 5: Commit**

```bash
git add internal/algorithms/helpers_test.go internal/algorithms/token_bucket.go internal/algorithms/token_bucket_test.go
git commit -m "feat: implement token bucket algorithm with Lua"
```

---

## Task 9: Sliding Window Algorithm *(after E2E is working)*

**Go concept:** Same Lua + Redis pattern as token bucket, but uses a Redis **sorted set** instead of a hash. A sorted set stores members with a numeric score — here the score is the request timestamp, which lets you efficiently remove entries older than the window with a single Redis command.

**Files:**
- Create: `internal/algorithms/sliding_window.go`
- Create: `internal/algorithms/sliding_window_test.go`

- [ ] **Step 1: Create the sliding window file**

Create `internal/algorithms/sliding_window.go`:

```go
package algorithms

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// slidingWindowLua removes old entries, counts current ones, and adds a new entry if allowed.
const slidingWindowLua = `
local key = KEYS[1]
local now = tonumber(ARGV[1])
local window_ms = tonumber(ARGV[2])
local limit = tonumber(ARGV[3])
local member = ARGV[4]

redis.call('ZREMRANGEBYSCORE', key, 0, now - window_ms)
local count = redis.call('ZCARD', key)

if count < limit then
    redis.call('ZADD', key, now, member)
    redis.call('PEXPIRE', key, window_ms)
    return {1, limit - count - 1}
else
    return {0, 0}
end
`

type SlidingWindow struct {
	client *redis.Client
	config AlgoConfig
	script *redis.Script
}

func NewSlidingWindow(client *redis.Client, cfg AlgoConfig) *SlidingWindow {
	return &SlidingWindow{
		client: client,
		config: cfg,
		script: redis.NewScript(slidingWindowLua),
	}
}

func (sw *SlidingWindow) Allow(ctx context.Context, clientID string) (Result, error) {
	key := fmt.Sprintf("rate:sw:%s", clientID)
	now := time.Now().UnixMilli()
	windowMS := sw.config.WindowSecs * 1000
	member := fmt.Sprintf("%d", time.Now().UnixNano())

	res, err := sw.script.Run(ctx, sw.client, []string{key},
		now, windowMS, sw.config.Limit, member,
	).Slice()

	if err != nil {
		return Result{Allowed: true}, err
	}

	allowed := res[0].(int64) == 1
	remaining := res[1].(int64)
	retryAfter := int64(0)
	if !allowed {
		retryAfter = sw.config.WindowSecs
	}

	return Result{Allowed: allowed, Remaining: remaining, RetryAfter: retryAfter}, nil
}

func (sw *SlidingWindow) Reset(ctx context.Context, clientID string) error {
	key := fmt.Sprintf("rate:sw:%s", clientID)
	return sw.client.Del(ctx, key).Err()
}

func (sw *SlidingWindow) Status(ctx context.Context, clientID string) (Result, error) {
	key := fmt.Sprintf("rate:sw:%s", clientID)
	now := time.Now().UnixMilli()
	windowMS := sw.config.WindowSecs * 1000

	sw.client.ZRemRangeByScore(ctx, key, "0", fmt.Sprintf("%d", now-windowMS))

	count, err := sw.client.ZCard(ctx, key).Result()
	if err != nil {
		return Result{}, err
	}

	remaining := sw.config.Limit - count
	if remaining < 0 {
		remaining = 0
	}

	return Result{Allowed: remaining > 0, Remaining: remaining}, nil
}
```

- [ ] **Step 2: Create the test file**

Create `internal/algorithms/sliding_window_test.go`:

```go
package algorithms

import (
	"context"
	"testing"
)

func TestSlidingWindowAllow(t *testing.T) {
	client := newTestRedis(t)
	ctx := context.Background()

	cfg := AlgoConfig{Limit: 3, WindowSecs: 60}
	sw := NewSlidingWindow(client, cfg)

	clientID := "test-sw-allow"
	client.Del(ctx, "rate:sw:"+clientID)

	for i := 0; i < 3; i++ {
		result, err := sw.Allow(ctx, clientID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !result.Allowed {
			t.Fatalf("request %d should be allowed", i+1)
		}
	}

	result, err := sw.Allow(ctx, clientID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Allowed {
		t.Fatal("4th request should be denied")
	}

	client.Del(ctx, "rate:sw:"+clientID)
}

func TestSlidingWindowReset(t *testing.T) {
	client := newTestRedis(t)
	ctx := context.Background()

	cfg := AlgoConfig{Limit: 1, WindowSecs: 60}
	sw := NewSlidingWindow(client, cfg)

	clientID := "test-sw-reset"
	client.Del(ctx, "rate:sw:"+clientID)

	sw.Allow(ctx, clientID)
	sw.Allow(ctx, clientID)

	sw.Reset(ctx, clientID)

	result, err := sw.Allow(ctx, clientID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Allowed {
		t.Fatal("request after reset should be allowed")
	}

	client.Del(ctx, "rate:sw:"+clientID)
}
```

- [ ] **Step 3: Run all algorithm tests**

```bash
go test ./internal/algorithms/... -v
```

Expected: all 4 tests pass (2 token bucket + 2 sliding window).

- [ ] **Step 4: Commit**

```bash
git add internal/algorithms/sliding_window.go internal/algorithms/sliding_window_test.go
git commit -m "feat: implement sliding window algorithm with Lua"
```

---

## Task 10: Per-Client Config in Redis

**Go concept:** `strconv.ParseInt` converts a string to int64. `HGetAll` returns a Redis hash as a Go `map[string]string`. `defer` schedules a function to run when the enclosing function returns — useful for cleanup.

**Files:**
- Create: `internal/api/client_config.go`

- [ ] **Step 1: Create the client config file**

Create `internal/api/client_config.go`:

```go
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

var defaultConfig = ClientConfig{
	Algorithm:  "sliding_window",
	Limit:      100,
	WindowSecs: 60,
	BurstSize:  20,
}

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

func saveClientConfig(ctx context.Context, client *redis.Client, clientID string, cfg ClientConfig) error {
	key := "config:" + clientID
	return client.HSet(ctx, key,
		"algorithm", cfg.Algorithm,
		"limit", cfg.Limit,
		"window_secs", cfg.WindowSecs,
		"burst_size", cfg.BurstSize,
	).Err()
}
```

- [ ] **Step 2: Build to verify no errors**

```bash
go build ./internal/api/...
```

Expected: no output.

- [ ] **Step 3: Commit**

```bash
git add internal/api/client_config.go
git commit -m "feat: add per-client config store in Redis"
```

---

## Task 11: REST API Handlers (All 4 Endpoints)

**Go concept:** `chi.URLParam(r, "client_id")` extracts a URL path parameter. `json.NewDecoder(r.Body).Decode(&v)` parses a JSON request body into a struct. `w.WriteHeader(http.StatusTooManyRequests)` sets HTTP 429.

**Files:**
- Modify: `internal/api/handlers.go`

- [ ] **Step 1: Rewrite handlers.go with all endpoints**

Rewrite `internal/api/handlers.go`:

```go
package api

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/shankha-sinha/go-rate-limiter/internal/algorithms"
	"github.com/shankha-sinha/go-rate-limiter/internal/store"
)

type Handler struct {
	store *store.RedisStore
}

func NewHandler(s *store.RedisStore) *Handler {
	return &Handler{store: s}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// LimitRequest is the body for POST /api/v1/limit
type LimitRequest struct {
	ClientID string `json:"client_id"`
}

// LimitResponse is the response for POST /api/v1/limit
type LimitResponse struct {
	Allowed    bool   `json:"allowed"`
	Remaining  int64  `json:"remaining"`
	RetryAfter int64  `json:"retry_after,omitempty"`
	ClientID   string `json:"client_id"`
	Algorithm  string `json:"algorithm"`
}

// Limit checks and consumes a token for a client.
func (h *Handler) Limit(w http.ResponseWriter, r *http.Request) {
	var req LimitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ClientID == "" {
		http.Error(w, `{"error":"client_id is required"}`, http.StatusBadRequest)
		return
	}

	cfg := getClientConfig(r.Context(), h.store.Client(), req.ClientID)
	limiter := h.buildLimiter(cfg)

	result, err := limiter.Allow(r.Context(), req.ClientID)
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

// Status returns current usage without consuming a token.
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

// ConfigRequest is the body for POST /api/v1/config
type ConfigRequest struct {
	ClientID   string `json:"client_id"`
	Algorithm  string `json:"algorithm"`
	Limit      int64  `json:"limit"`
	WindowSecs int64  `json:"window_secs"`
	BurstSize  int64  `json:"burst_size"`
}

// Config creates or updates rate limit config for a client.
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

// Reset deletes the rate limit state for a client.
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

// buildLimiter returns the correct algorithm based on config.
func (h *Handler) buildLimiter(cfg ClientConfig) algorithms.RateLimiter {
	algoCfg := algorithms.AlgoConfig{
		Limit:      cfg.Limit,
		WindowSecs: cfg.WindowSecs,
		BurstSize:  cfg.BurstSize,
	}

	if cfg.Algorithm == "token_bucket" {
		return algorithms.NewTokenBucket(h.store.Client(), algoCfg)
	}
	return algorithms.NewSlidingWindow(h.store.Client(), algoCfg)
}
```

- [ ] **Step 2: Update main.go to pass the store to the handler and register all routes**

Rewrite `cmd/server/main.go`:

```go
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
		log.Fatalf("failed to create redis store: %v", err)
	}

	if err := redisStore.Ping(context.Background()); err != nil {
		log.Printf("warning: redis not reachable at startup: %v", err)
	} else {
		log.Println("connected to Redis")
	}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	h := api.NewHandler(redisStore)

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
```

- [ ] **Step 3: Build to verify no errors**

```bash
go build ./...
```

Expected: no output.

- [ ] **Step 4: Run the server and test all endpoints**

```bash
docker-compose up -d redis
go run cmd/server/main.go
```

In another terminal, test each endpoint:

```bash
# Create a config for client "user1"
curl -s -X POST localhost:8080/api/v1/config \
  -H "Content-Type: application/json" \
  -d '{"client_id":"user1","algorithm":"sliding_window","limit":5,"window_secs":60}'

# Check a token (repeat 6 times — 5 allowed, 6th denied with 429)
curl -s -X POST localhost:8080/api/v1/limit \
  -H "Content-Type: application/json" \
  -d '{"client_id":"user1"}'

# Check status
curl -s localhost:8080/api/v1/status/user1

# Reset
curl -s -X DELETE localhost:8080/api/v1/reset/user1
```

Expected on 6th limit call: HTTP 429 with `"allowed":false`.

Stop the server with `Ctrl+C`.

- [ ] **Step 5: Commit**

```bash
git add internal/api/handlers.go cmd/server/main.go
git commit -m "feat: add all 4 REST API endpoints"
```

---

## Task 12: Request Logging Middleware

**Go concept:** Middleware is a function that wraps an HTTP handler. It runs before (and optionally after) the handler. Chi's `middleware.Logger` is already added in Task 11 — this task adds a custom one to show you how it works.

**Files:**
- Create: `internal/api/middleware.go`

- [ ] **Step 1: Create the middleware file**

Create `internal/api/middleware.go`:

```go
package api

import (
	"log"
	"net/http"
	"time"
)

// RequestLogger logs method, path, status, and duration for every request.
func RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		wrapped := &responseWriter{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(wrapped, r)

		log.Printf("%s %s %d %s", r.Method, r.URL.Path, wrapped.status, time.Since(start))
	})
}

// responseWriter wraps http.ResponseWriter to capture the status code.
type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}
```

- [ ] **Step 2: Build to verify**

```bash
go build ./internal/api/...
```

- [ ] **Step 3: Commit**

```bash
git add internal/api/middleware.go
git commit -m "feat: add request logging middleware"
```

---

## Task 13: Importable Middleware (pkg/)

**Go concept:** The `pkg/` directory contains code meant to be imported by *other* Go projects. This is the "library mode" of your rate limiter. The middleware takes a function `clientIDFunc` as a parameter — this lets callers decide how to extract the client ID (from a header, IP, JWT, etc.).

**Files:**
- Create: `pkg/middleware/limiter.go`

- [ ] **Step 1: Create the importable middleware**

Create `pkg/middleware/limiter.go`:

```go
package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/shankha-sinha/go-rate-limiter/internal/algorithms"
	"github.com/shankha-sinha/go-rate-limiter/internal/store"
)

// ClientIDFunc extracts a client identifier from the request.
// Example: extract from "X-API-Key" header, remote IP, or JWT claim.
type ClientIDFunc func(r *http.Request) string

// RateLimit returns an HTTP middleware that enforces rate limits.
// Fails open if Redis is unavailable.
func RateLimit(s *store.RedisStore, cfg algorithms.AlgoConfig, getClientID ClientIDFunc) func(http.Handler) http.Handler {
	limiter := algorithms.NewSlidingWindow(s.Client(), cfg)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			clientID := getClientID(r)
			if clientID == "" {
				clientID = r.RemoteAddr
			}

			result, err := limiter.Allow(context.Background(), clientID)
			if err != nil {
				s.RecordFailure(err)
				next.ServeHTTP(w, r)
				return
			}

			w.Header().Set("X-RateLimit-Remaining", strconv.FormatInt(result.Remaining, 10))

			if !result.Allowed {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				json.NewEncoder(w).Encode(map[string]interface{}{
					"error":       "rate limit exceeded",
					"retry_after": result.RetryAfter,
				})
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
```

- [ ] **Step 2: Build to verify**

```bash
go build ./pkg/...
```

Expected: no output.

- [ ] **Step 4: Commit**

```bash
git add pkg/middleware/limiter.go
git commit -m "feat: add importable rate limit middleware in pkg/"
```

---

## Task 14: Prometheus Metrics

**Go concept:** `promauto.NewCounterVec` creates a counter with labels (like dimensions). `prometheus.MustRegister` panics at startup if registration fails — that's intentional, you want to know immediately if metrics are misconfigured. `promhttp.Handler()` serves the `/metrics` endpoint that Prometheus scrapes.

**Files:**
- Create: `internal/metrics/prometheus.go`
- Modify: `internal/api/handlers.go`
- Modify: `cmd/server/main.go`

- [ ] **Step 1: Install Prometheus client**

```bash
go get github.com/prometheus/client_golang/prometheus
go get github.com/prometheus/client_golang/prometheus/promauto
go get github.com/prometheus/client_golang/prometheus/promhttp
```

- [ ] **Step 2: Create the metrics file**

Create `internal/metrics/prometheus.go`:

```go
package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	RequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "ratelimiter_requests_total",
		Help: "Total rate limit requests",
	}, []string{"algorithm", "result"})

	RequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "ratelimiter_request_duration_seconds",
		Help:    "Duration of rate limit check in seconds",
		Buckets: []float64{.0001, .0005, .001, .005, .01, .05, .1},
	}, []string{"algorithm"})

	RedisFailures = promauto.NewCounter(prometheus.CounterOpts{
		Name: "ratelimiter_redis_failures_total",
		Help: "Total Redis failures (circuit breaker trips)",
	})
)
```

- [ ] **Step 3: Add metrics recording to handlers.go**

In `internal/api/handlers.go`, add the import for metrics and time:

```go
import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/shankha-sinha/go-rate-limiter/internal/algorithms"
	"github.com/shankha-sinha/go-rate-limiter/internal/metrics"
	"github.com/shankha-sinha/go-rate-limiter/internal/store"
)
```

Replace the `Limit` handler body with this version that records metrics:

```go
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
	duration := time.Since(start)

	metrics.RequestDuration.WithLabelValues(cfg.Algorithm).Observe(duration.Seconds())

	if err != nil {
		h.store.RecordFailure(err)
		metrics.RedisFailures.Inc()
	} else {
		h.store.ResetFailures()
	}

	resultLabel := "allowed"
	if !result.Allowed {
		resultLabel = "rejected"
	}
	metrics.RequestsTotal.WithLabelValues(cfg.Algorithm, resultLabel).Inc()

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
```

- [ ] **Step 4: Register the /metrics endpoint in main.go**

In `cmd/server/main.go`, add the promhttp import and route:

```go
import (
	"context"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/shankha-sinha/go-rate-limiter/internal/api"
	"github.com/shankha-sinha/go-rate-limiter/internal/config"
	"github.com/shankha-sinha/go-rate-limiter/internal/store"
)

func main() {
	cfg := config.Load()

	redisStore, err := store.NewRedisStore(cfg.RedisURL)
	if err != nil {
		log.Fatalf("failed to create redis store: %v", err)
	}

	if err := redisStore.Ping(context.Background()); err != nil {
		log.Printf("warning: redis not reachable at startup: %v", err)
	} else {
		log.Println("connected to Redis")
	}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	h := api.NewHandler(redisStore)

	r.Get("/health", h.Health)
	r.Get("/metrics", promhttp.Handler().ServeHTTP)

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/limit", h.Limit)
		r.Get("/status/{client_id}", h.Status)
		r.Post("/config", h.Config)
		r.Delete("/reset/{client_id}", h.Reset)
	})

	log.Printf("Server starting on :%s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, r))
}
```

- [ ] **Step 5: Build and test**

```bash
go build ./...
go run cmd/server/main.go
```

In another terminal:
```bash
# Make a few requests
curl -s -X POST localhost:8080/api/v1/limit \
  -H "Content-Type: application/json" \
  -d '{"client_id":"test"}'

# Check metrics
curl -s localhost:8080/metrics | grep ratelimiter
```

Expected output (partial):
```
ratelimiter_requests_total{algorithm="sliding_window",result="allowed"} 1
```

Stop with `Ctrl+C`.

- [ ] **Step 6: Commit**

```bash
git add internal/metrics/ internal/api/handlers.go cmd/server/main.go go.mod go.sum
git commit -m "feat: add Prometheus metrics"
```

---

## Task 15: Dockerfile + Full Docker Compose

**Go concept:** A multi-stage Dockerfile uses a build image (with the Go compiler) and a tiny runtime image (without it). This produces a small, secure final image. `CGO_ENABLED=0` disables C bindings so the binary runs on Alpine Linux.

**Files:**
- Create: `Dockerfile`
- Modify: `docker-compose.yml`

- [ ] **Step 1: Create the Dockerfile**

Create `Dockerfile` at the project root:

```dockerfile
# Stage 1: Build
FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o rate-limiter ./cmd/server

# Stage 2: Run
FROM alpine:latest

RUN apk add --no-cache ca-certificates

WORKDIR /root/

COPY --from=builder /app/rate-limiter .

EXPOSE 8080

CMD ["./rate-limiter"]
```

- [ ] **Step 2: Update docker-compose.yml to include the app**

Rewrite `docker-compose.yml`:

```yaml
version: "3.9"

services:
  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    command: redis-server --save "" --appendonly no

  app:
    build: .
    ports:
      - "8080:8080"
    environment:
      - REDIS_URL=redis://redis:6379
      - PORT=8080
    depends_on:
      - redis
```

- [ ] **Step 3: Build and run with Docker Compose**

```bash
docker-compose up --build
```

Expected output (last few lines):
```
go_rate_limiter-app-1  | 2026/04/23 00:00:00 connected to Redis
go_rate_limiter-app-1  | 2026/04/23 00:00:00 Server starting on :8080
```

- [ ] **Step 4: Test the containerized service**

In another terminal:
```bash
curl -s localhost:8080/health
```

Expected:
```json
{"status":"ok"}
```

- [ ] **Step 5: Stop containers**

```bash
docker-compose down
```

- [ ] **Step 6: Commit**

```bash
git add Dockerfile docker-compose.yml
git commit -m "feat: add Dockerfile and full docker-compose"
```

---

## Task 16: Benchmark Test

**Go concept:** Go benchmark functions start with `Benchmark` and take `*testing.B`. `b.RunParallel` runs the benchmark with multiple goroutines simultaneously — this simulates real concurrent load. `b.ReportAllocs()` shows memory allocations per operation.

**Files:**
- Create: `benchmark_test.go`

- [ ] **Step 1: Make sure Redis is running**

```bash
docker-compose up -d redis
```

- [ ] **Step 2: Create the benchmark file**

Create `benchmark_test.go` at the project root:

```go
package benchmark_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/shankha-sinha/go-rate-limiter/internal/algorithms"
	"github.com/shankha-sinha/go-rate-limiter/internal/store"
)

func setupStore(b *testing.B) *store.RedisStore {
	b.Helper()
	s, err := store.NewRedisStore("redis://localhost:6379")
	if err != nil {
		b.Skipf("redis not available: %v", err)
	}
	if err := s.Ping(context.Background()); err != nil {
		b.Skipf("redis not reachable: %v", err)
	}
	return s
}

func BenchmarkSlidingWindow(b *testing.B) {
	s := setupStore(b)
	cfg := algorithms.AlgoConfig{Limit: 1000000, WindowSecs: 60}
	limiter := algorithms.NewSlidingWindow(s.Client(), cfg)
	ctx := context.Background()

	b.ResetTimer()
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			clientID := fmt.Sprintf("bench-sw-%d", i%100)
			limiter.Allow(ctx, clientID)
			i++
		}
	})
}

func BenchmarkTokenBucket(b *testing.B) {
	s := setupStore(b)
	cfg := algorithms.AlgoConfig{Limit: 1000000, WindowSecs: 60, BurstSize: 1000000}
	limiter := algorithms.NewTokenBucket(s.Client(), cfg)
	ctx := context.Background()

	b.ResetTimer()
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			clientID := fmt.Sprintf("bench-tb-%d", i%100)
			limiter.Allow(ctx, clientID)
			i++
		}
	})
}
```

- [ ] **Step 3: Run the benchmarks**

```bash
go test -bench=. -benchtime=10s -benchmem -v ./...
```

Wait ~30 seconds for both benchmarks to complete.

Expected output (numbers will vary — use YOUR actual numbers on resume):
```
BenchmarkSlidingWindow-10   	  120000	     85000 ns/op	     512 B/op	      12 allocs/op
BenchmarkTokenBucket-10     	  150000	     70000 ns/op	     480 B/op	      10 allocs/op
```

To convert to req/s: `1,000,000,000 / ns_per_op`. Example: 85,000 ns/op → ~11,700 req/s.

- [ ] **Step 4: Record your actual numbers**

Open [feature.MD](../../../feature.MD) and update the resume bullet with your real benchmark output.

- [ ] **Step 5: Run all tests to verify nothing is broken**

```bash
go test ./... -count=1
```

Expected: all packages pass.

- [ ] **Step 6: Commit**

```bash
git add benchmark_test.go
git commit -m "feat: add benchmark tests for both algorithms"
```

---

## Task 17: Final README

**Files:**
- Modify: `README.md`

- [ ] **Step 1: Update README.md with usage instructions**

Rewrite `README.md`:

```markdown
# Distributed Rate Limiter

A production-grade distributed rate limiter in Go. Runs as a standalone microservice or imports as Go middleware.

## Algorithms

- **Sliding Window Counter** — strict per-window limits, no boundary spike
- **Token Bucket** — supports burst traffic (used by AWS, Stripe)

Both use atomic Redis Lua scripts to prevent race conditions across multiple service instances.

## Quickstart

```bash
docker-compose up
```

## API

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/limit` | Check and consume a token |
| GET | `/api/v1/status/:client_id` | Get current usage |
| POST | `/api/v1/config` | Set rate limit config for a client |
| DELETE | `/api/v1/reset/:client_id` | Reset a client's limit |
| GET | `/metrics` | Prometheus metrics |

## Example

```bash
# Set config
curl -X POST localhost:8080/api/v1/config \
  -H "Content-Type: application/json" \
  -d '{"client_id":"user1","algorithm":"token_bucket","limit":10,"window_secs":60,"burst_size":5}'

# Check limit
curl -X POST localhost:8080/api/v1/limit \
  -H "Content-Type: application/json" \
  -d '{"client_id":"user1"}'
```

## Use as Middleware

```go
import "github.com/shankha-sinha/go-rate-limiter/pkg/middleware"

r.Use(middleware.RateLimit(redisStore, algorithms.AlgoConfig{
    Limit: 100, WindowSecs: 60, BurstSize: 20,
}, func(r *http.Request) string {
    return r.Header.Get("X-API-Key")
}))
```

## Benchmarks

Run: `go test -bench=. -benchtime=10s ./...`

Results on Apple M-series (your numbers go here after running benchmarks).

## Tech Stack

Go 1.22 · Redis 7 · chi v5 · go-redis/v9 · Prometheus
```

- [ ] **Step 2: Final build and test**

```bash
go build ./...
go test ./... -count=1
```

All should pass.

- [ ] **Step 3: Final commit**

```bash
git add README.md
git commit -m "docs: add README with usage and benchmark instructions"
```

---

## Done

You now have:
- A distributed rate limiter with two algorithms backed by atomic Lua scripts
- A REST API with 4 endpoints
- An importable Go middleware package
- Prometheus metrics at `/metrics`
- Docker + docker-compose for one-command deployment
- Benchmark-verified performance numbers for your resume
