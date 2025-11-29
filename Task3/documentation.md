# Task 3 — Rate Limiter (Go)

This document contains: exact searches I performed, the thought process and alternatives considered, step-by-step build notes, the final design rationale, and usage examples.

---

**Searches performed (exact queries and URLs visited)**

- Query: "go rate limiter docs, rate limiting algorithms, token bucket, sliding window, Cloudflare rate limiting"
  - https://pkg.go.dev/golang.org/x/time/rate
  - https://en.wikipedia.org/wiki/Rate_limiting
  - https://aws.amazon.com/blogs/architecture/exponential-backoff-and-jitter/
  - https://stackoverflow.com/questions/951021/what-is-the-javascript-version-of-sleep
  - tried Cloudflare docs link I expected but received a 404: https://www.cloudflare.com/learning/ddos/glossary/rate-limiting/ (page returned 404 at fetch time)

Notes: these pages were fetched and read to inform choices about algorithms (token bucket vs sliding-window vs fixed-window), best practices for backoff/jitter (AWS), and general rate-limiting patterns (Wikipedia). I included the StackOverflow page because it appeared in my fetch results and had discussion about timing utilities (not strictly about rate limiting, but useful for async/delay patterns referenced when writing demos).

---

**Goal / Requirements**

- Limit: 5 requests per 60 seconds per user
- Track by user ID
- Block requests when limit exceeded
- Auto-reset after the time window
- Provide working examples

**Language chosen**: Go. Reasons:

- Go has excellent concurrency primitives (mutexes, goroutines) and a small standard library HTTP server for example usage.

---

**Alternatives considered**

- Token Bucket (golang.org/x/time/rate): robust, supports bursts, well-tested. See: `https://pkg.go.dev/golang.org/x/time/rate`.

  - Pros: efficient, handles bursts and smoothing, safe for concurrent use.
  - Cons: slightly more complex to reason about if you need exact fixed-window semantics; requires per-user limiter objects if you want per-user limits.

- Fixed Window Counter:

  - Pros: very simple (counts per discrete window), low memory if implemented as counters.
  - Cons: suffers from boundary issues where many requests at window edge bypass limits.

- Sliding Window Log (chosen): maintain timestamps per user and prune older timestamps.

  - Pros: exact (counts only requests inside the last window), simple to implement and reason about, easy to return exact reset time.
  - Cons: stores a small list per active user (but here limit is 5 so each list is tiny). Not ideal for extremely high scale unless backed by a shared store like Redis.

- Distributed solutions (Redis, etc.): needed for multi-server horizontally scaled environments (use Redis sorted sets or tokens). Not needed here but mentioned as the production path.

Rationale for choosing sliding-window log: the requirement is a per-user 5-per-60s rule. The sliding-window log gives correct, easy-to-audit behavior with minimal code and is efficient for this low per-user limit (at most 5 timestamps per user). If the system required very high scale or more complex fairness guarantees I would switch to token-bucket using `x/time/rate` or a Redis-based implementation.

---

**Step-by-step solution process**

1. Design API surface

   - `RateLimiter` with `Allow(userID string) (allowed bool, remaining int, resetIn time.Duration)`
   - Provide both a programmatic demo and an HTTP handler example so you can see usage in tests and in a running server.

2. Implementation details

   - Use a map[string]\*userWindow to track users.
   - Protect map with `sync.RWMutex` and each user's timestamps with its own `sync.Mutex` to reduce contention.
   - When a request arrives: prune timestamps older than `now - window`, then check `len(timestamps) < limit`.
   - If allowed, append `time.Now()` and return remaining and reset duration.
   - If not allowed, return `allowed=false` and the time until the earliest timestamp exits the window (this is useful for `Retry-After` style responses).

3. Memory and cleanup

   - For each user we only store recent timestamps (max `limit` entries). For global cleanup we run a background goroutine that removes users that appear idle (no timestamps within `2 * window`) to avoid unbounded growth.

4. Examples
   - `go run Task3/solution.go` — runs a short demo simulating 7 requests for `alice` and prints JSON lines showing which were accepted and which were blocked.
   - `go run Task3/solution.go serve` — starts an HTTP server on `:8080`. Make calls with `X-User-ID` header or `?user=` query parameter. Example:

```pwsh
# demo run (simulated requests)
go run .\Task3\solution.go

# start server
go run .\Task3\solution.go serve

# curl example (allowed)
curl -H "X-User-ID: alice" http://localhost:8080/api

# curl example when exceeded (returns 429 with JSON explaining reset time)
curl -H "X-User-ID: alice" http://localhost:8080/api
```

5. Problems encountered & fixes
   - Concern: concurrent access to the `users` map and per-user timestamps. Fix: `RWMutex` for the map and per-user `Mutex` for each timestamps slice.
   - Concern: memory growth if many user IDs appear and never return. Fix: periodic cleanup goroutine removes idle user entries older than `2 * window`.

---

**Why this solution is appropriate / optimal for the task**

- Correctness: Sliding-window log counts the exact number of requests in the most recent `window` duration, so it meets the requirement of 5 requests per 60s precisely.
- Simplicity: Implementation is short, readable, and easy to test and reason about.
- Performance: For a 5-per-60s limit, each user stores at most 5 timestamps — memory and CPU pruning cost are tiny. The design uses fine-grained locking (per-user) to reduce contention.
- Extensibility: If later you want bursts or smoothing, you can switch to `golang.org/x/time/rate` token-bucket per user or shift state to Redis for distributed/global limits.