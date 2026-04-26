# Distributed Rate Limiter — Architecture Design

**Project:** go_rate_limiter  
**Author:** Shankha Shuvro Sinha  
**Date:** 2026-04-23  
**Goal:** Production-grade distributed rate limiter in Go

---

## 1. System Overview

```
                        ┌─────────────────────────────────────┐
                        │         Rate Limiter Service         │
                        │                                      │
Client / Service  ──▶   │  chi Router ──▶ Handlers ──▶ Algo   │ ──▶ Redis
                        │                     │                │
                        │              Prometheus              │
                        └─────────────────────────────────────┘

Other Go Service  ──▶   pkg/middleware/limiter.go  ──▶  same Redis
```

**Key idea:** Redis is the single source of truth. Whether 1 instance or 10 instances of this service are running, they all read/write the same Redis keys — that's what makes the limit *distributed*.

Two ways to use it:
1. **Standalone microservice** — other services call the REST API
2. **Importable middleware** — Go services embed it directly via `pkg/middleware`

---

## 2. Project Structure

```
rate-limiter/
├── cmd/server/main.go              ← Entry point. Wires everything together.
│
├── internal/                       ← Private code. Cannot be imported externally.
│   ├── config/config.go            ← Reads env vars (port, Redis URL, etc.)
│   ├── store/redis.go              ← Redis client + circuit breaker wrapper
│   ├── algorithms/
│   │   ├── interface.go            ← The RateLimiter interface (contract)
│   │   ├── sliding_window.go       ← Sliding window impl using Redis sorted sets
│   │   └── token_bucket.go         ← Token bucket impl using Redis hashes
│   ├── api/
│   │   ├── handlers.go             ← HTTP handlers for all 4 REST endpoints
│   │   └── middleware.go           ← In-service middleware (auth, logging)
│   └── metrics/
│       └── prometheus.go           ← Counters, histograms, /metrics endpoint
│
├── pkg/middleware/
│   └── limiter.go                  ← Public importable middleware for other services
│
├── benchmark_test.go               ← Go benchmarks (produces the resume numbers)
├── docker-compose.yml              ← Runs Redis + this service
└── Dockerfile                      ← Builds the Go binary into a container
```

**Why `internal/` vs `pkg/`?**  
In Go, code inside `internal/` can only be used by this project. Code inside `pkg/` is designed to be imported by other projects. The middleware lives in `pkg/` so other teams can use it.

---

## 3. Request Data Flow

A request to `POST /api/v1/limit` travels through these layers:

```
1. HTTP Request arrives
        │
        ▼
2. chi Router  →  matches path, calls handler
        │
        ▼
3. Handler (handlers.go)
   - Parses JSON body: { client_id, algorithm }
   - Looks up config for this client from Redis
        │
        ▼
4. Algorithm (sliding_window.go OR token_bucket.go)
   - Runs atomic Lua script against Redis
   - Returns: { allowed: true/false, remaining: N, retry_after: N }
        │
        ▼
5. Metrics (prometheus.go)
   - Increments allowed/rejected counter
   - Records latency in histogram
        │
        ▼
6. Handler writes JSON response
   HTTP 200 → allowed
   HTTP 429 → rate limited (Too Many Requests)
```

---

## 4. REST API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/limit` | Check and consume a token for a client |
| GET | `/api/v1/status/:client_id` | Get current usage and remaining quota |
| POST | `/api/v1/config` | Create/update rate limit config for a client |
| DELETE | `/api/v1/reset/:client_id` | Reset limit for a client (admin) |
| GET | `/metrics` | Prometheus metrics endpoint |
| GET | `/health` | Health check |

---

## 5. The Two Algorithms

### Sliding Window Counter

- Stored as a Redis **sorted set** — members are request IDs, scores are timestamps
- On each request, the Lua script:
  1. Removes entries older than the window (e.g. older than 60 seconds)
  2. Counts remaining entries
  3. If count < limit → adds new entry, returns `allowed`
  4. If count >= limit → returns `denied`
- Why Lua? These 4 steps must happen atomically — no other request can sneak in between step 2 and step 3

### Token Bucket

- Stored as a Redis **hash** — fields are `tokens` and `last_refill`
- On each request, the Lua script:
  1. Calculates how much time has passed since `last_refill`
  2. Adds tokens proportionally (e.g. 10 tokens/sec × 5 seconds = +50 tokens, capped at max)
  3. If tokens >= 1 → subtract 1, return `allowed`
  4. If tokens < 1 → return `denied`
- Supports **burst** — a client can accumulate tokens when idle and spend them quickly

### Comparison

| | Sliding Window | Token Bucket |
|---|---|---|
| Burst support | No | Yes |
| Memory per client | Higher (sorted set) | Lower (2 fields) |
| Used by | APIs needing strict per-second limits | AWS, Stripe, APIs allowing bursts |
| Boundary spike problem | No (sliding, not fixed) | No |

---

## 6. Redis Data Layout

```
# Per-client config (hash)
config:{client_id}
  algorithm     → "sliding_window" | "token_bucket"
  limit         → 100
  window_secs   → 60
  burst_size    → 20

# Sliding window state (sorted set)
rate:sw:{client_id}
  score=timestamp   member=request_uuid

# Token bucket state (hash)
rate:tb:{client_id}
  tokens        → 45
  last_refill   → 1714000000.123
```

---

## 7. Circuit Breaker

If Redis goes down:
- The store layer catches the connection error
- Instead of crashing or returning an error, it **fails open** — returns `allowed: true`
- Logs the failure and increments a Prometheus counter (`redis_failures_total`)
- After Redis recovers, normal operation resumes automatically

> **Production rule:** Your rate limiter should never be the reason your service goes down.

---

## 8. Prometheus Metrics

| Metric | Type | Description |
|--------|------|-------------|
| `ratelimiter_requests_total` | Counter | Total requests, labeled by `client_id` and `algorithm` |
| `ratelimiter_allowed_total` | Counter | Requests that were allowed |
| `ratelimiter_rejected_total` | Counter | Requests that were rate-limited (429) |
| `ratelimiter_request_duration_seconds` | Histogram | Latency distribution (p50, p95, p99) |
| `ratelimiter_redis_failures_total` | Counter | Redis errors (circuit breaker trips) |

---

## 9. Build Order (Incremental Layers)

| Phase | What you build | Key Go concept |
|-------|---------------|----------------|
| 1 | Hello World HTTP server | `main`, packages, `net/http` |
| 2 | Structured handlers with chi router | structs, methods, routing |
| 3 | Project folder structure + Go modules | packages, `internal/`, `go.mod` |
| 4 | Redis connection via Docker | external packages, interfaces |
| 5 | Rate limiter interface | Go interfaces |
| 6 | **Token bucket algorithm + Lua script** | Redis atomicity, hashes |
| 7 | All 4 REST endpoints wired up (token bucket only) | request/response patterns, E2E flow |
| 8 | **Sliding window algorithm + Lua script** | Redis sorted sets |
| 9 | Importable middleware (`pkg/`) | Go package design |
| 10 | Prometheus metrics (`/metrics`) | instrumentation |
| 11 | Dockerfile + docker-compose | containerizing Go apps |
| 12 | Benchmark test | Go benchmarks, real numbers |

> **Note:** Token bucket is implemented first (Phase 6) to get a working E2E flow before adding the second algorithm.

---

## 10. Key Design Decisions

| Decision | Reasoning |
|----------|-----------|
| Lua scripts over Redis transactions | Atomic by design, lower overhead than MULTI/EXEC |
| `internal/` + `pkg/` separation | Clean Go idiom; middleware is reusable externally |
| Two algorithms | Shows design range; different use cases |
| Fail-open on Redis failure | Rate limiter outage should not cascade to dependent services |
| chi router over stdlib mux | Cleaner parameter extraction, widely used in production Go |
| Real benchmark numbers | Resume numbers must be verified — do not fabricate |

---

## 11. FAANG Interview Questions to Prepare

1. Why Lua scripts for Redis atomicity and not transactions?
2. Sliding window vs token bucket — when would you choose each in production?
3. How does your implementation handle Redis failover?
4. How would you scale this to 1M req/s?
5. What happens if two requests arrive simultaneously for the same client?
