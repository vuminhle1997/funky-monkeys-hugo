// Package httpapi implements the HTTP router, request validation, CORS, and rate limiting.
package httpapi

import (
	"context"
	"sync"
	"time"
)

type bucket struct {
	tokens   float64
	lastSeen time.Time
}

// RateLimiter enforces per-IP token-bucket limits with periodic background cleanup.
type RateLimiter struct {
	mu         sync.Mutex
	buckets    map[string]*bucket
	ratePerSec float64
	burst      float64
	ttl        time.Duration
	nowFn      func() time.Time
}

// NewRateLimiter creates a RateLimiter allowing rpm requests per minute per client key.
func NewRateLimiter(ctx context.Context, rpm int) *RateLimiter {
	if rpm < 1 {
		rpm = 5
	}
	rl := &RateLimiter{
		buckets:    make(map[string]*bucket),
		ratePerSec: float64(rpm) / 60.0,
		burst:      float64(rpm),
		ttl:        15 * time.Minute,
		nowFn:      time.Now,
	}
	go rl.cleanupLoop(ctx)
	return rl
}

// Allow reports whether a request from key is permitted at the current instant.
func (rl *RateLimiter) Allow(key string) bool {
	now := rl.nowFn()
	rl.mu.Lock()
	defer rl.mu.Unlock()

	b, ok := rl.buckets[key]
	if !ok {
		rl.buckets[key] = &bucket{
			tokens:   rl.burst - 1,
			lastSeen: now,
		}
		return true
	}

	elapsed := now.Sub(b.lastSeen).Seconds()
	if elapsed > 0 {
		b.tokens += elapsed * rl.ratePerSec
		if b.tokens > rl.burst {
			b.tokens = rl.burst
		}
	}
	b.lastSeen = now

	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

func (rl *RateLimiter) cleanupLoop(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			rl.pruneExpired()
		}
	}
}

func (rl *RateLimiter) pruneExpired() {
	cutoff := rl.nowFn().Add(-rl.ttl)
	rl.mu.Lock()
	defer rl.mu.Unlock()
	for k, b := range rl.buckets {
		if b.lastSeen.Before(cutoff) {
			delete(rl.buckets, k)
		}
	}
}
