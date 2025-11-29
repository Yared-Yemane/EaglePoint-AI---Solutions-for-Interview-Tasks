package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

// Rate limiter: fixed sliding-window log per user
// - Limit: 5 requests per 60s per user
// - Track by user ID
// - Block requests when exceeded (Allow returns false)
// - Auto-reset by pruning timestamps older than the window

type userWindow struct {
	mu         sync.Mutex
	timestamps []time.Time
}

type RateLimiter struct {
	limit  int
	window time.Duration
	mu     sync.RWMutex
	users  map[string]*userWindow
}

// NewRateLimiter creates a rate limiter with the given limit and window.
func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	rl := &RateLimiter{
		limit:  limit,
		window: window,
		users:  make(map[string]*userWindow),
	}
	// background cleanup to avoid unbounded growth (optional)
	go rl.cleanupLoop()
	return rl
}

// Allow reports whether a request for userID is allowed now. It also returns
// how many requests remain for the current window and how long until reset.
func (r *RateLimiter) Allow(userID string) (allowed bool, remaining int, resetIn time.Duration) {
	now := time.Now()
	cutoff := now.Add(-r.window)

	// get or create user window
	r.mu.RLock()
	uw := r.users[userID]
	r.mu.RUnlock()

	if uw == nil {
		// create new
		r.mu.Lock()
		// double-check
		uw = r.users[userID]
		if uw == nil {
			uw = &userWindow{timestamps: make([]time.Time, 0, r.limit)}
			r.users[userID] = uw
		}
		r.mu.Unlock()
	}

	uw.mu.Lock()
	defer uw.mu.Unlock()

	// prune old timestamps
	i := 0
	for ; i < len(uw.timestamps); i++ {
		if uw.timestamps[i].After(cutoff) {
			break
		}
	}
	if i > 0 {
		uw.timestamps = append([]time.Time(nil), uw.timestamps[i:]...)
	}

	if len(uw.timestamps) < r.limit {
		// allow and record
		uw.timestamps = append(uw.timestamps, now)
		remaining = r.limit - len(uw.timestamps)
		allowed = true
		if len(uw.timestamps) == 0 {
			resetIn = r.window
		} else {
			// time until the earliest timestamp falls out of the window
			resetIn = uw.timestamps[0].Add(r.window).Sub(now)
		}
		if resetIn < 0 {
			resetIn = 0
		}
		return
	}

	// not allowed
	allowed = false
	remaining = 0
	// next reset is time until the oldest timestamp leaves the window
	if len(uw.timestamps) > 0 {
		resetIn = uw.timestamps[0].Add(r.window).Sub(now)
		if resetIn < 0 {
			resetIn = 0
		}
	} else {
		resetIn = r.window
	}
	return
}

// cleanupLoop periodically removes user entries that have no recent timestamps
func (r *RateLimiter) cleanupLoop() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		cutoff := time.Now().Add(-2 * r.window)
		r.mu.Lock()
		for id, uw := range r.users {
			uw.mu.Lock()
			if len(uw.timestamps) == 0 || uw.timestamps[len(uw.timestamps)-1].Before(cutoff) {
				delete(r.users, id)
				uw.mu.Unlock()
				continue
			}
			uw.mu.Unlock()
		}
		r.mu.Unlock()
	}
}

// Demo simulation: simulate N requests for a user and print results
func runDemo() {
	rl := NewRateLimiter(5, 60*time.Second)
	user := "alice"
	fmt.Println("Simulating 7 requests for user=alice with limit=5 per 60s")
	for i := 1; i <= 7; i++ {
		allowed, remaining, reset := rl.Allow(user)
		b, _ := json.Marshal(map[string]interface{}{
			"request":   i,
			"user":      user,
			"allowed":   allowed,
			"remaining": remaining,
			"reset_in":  reset.Truncate(time.Millisecond).String(),
			"time":      time.Now().Format(time.RFC3339Nano),
		})
		fmt.Println(string(b))
		// small sleep to make timestamps distinct in the example
		time.Sleep(100 * time.Millisecond)
	}
	fmt.Println("Demo complete. To run an HTTP server example: run with 'serve' argument")
}

// http handler example
func serverExample() {
	rl := NewRateLimiter(5, 60*time.Second)

	http.HandleFunc("/api", func(w http.ResponseWriter, req *http.Request) {
		user := req.Header.Get("X-User-ID")
		if user == "" {
			user = req.URL.Query().Get("user")
		}
		if user == "" {
			http.Error(w, "missing user id (set X-User-ID or ?user=)", http.StatusBadRequest)
			return
		}
		allowed, remaining, reset := rl.Allow(user)
		w.Header().Set("Content-Type", "application/json")
		if !allowed {
			w.WriteHeader(http.StatusTooManyRequests)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error":     "rate limit exceeded",
				"limit":     rl.limit,
				"remaining": remaining,
				"reset_in":  reset.Seconds(),
			})
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"result":    "ok",
			"remaining": remaining,
			"reset_in":  reset.Seconds(),
		})
	})

	addr := ":8080"
	log.Printf("Starting HTTP example server on %s - use header X-User-ID or ?user= to identify user", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

func main() {
	// If user passes "serve", run HTTP server example. Otherwise run demo.
	if len(os.Args) > 1 && os.Args[1] == "serve" {
		serverExample()
		return
	}
	runDemo()
}
