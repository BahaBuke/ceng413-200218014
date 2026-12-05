package main

import (
	"sync"
	"time"
)

// rateLimiter is a small fixed-window limiter keyed by client IP. It lives in
// memory on purpose: it only protects the AI budget and the mail gateway from
// bursts, so losing it on restart (or having one per replica) is acceptable.
type rateLimiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	hits   map[string]window
	now    func() time.Time
}

type window struct {
	start time.Time
	count int
}

func newRateLimiter(limit int, per time.Duration) *rateLimiter {
	return &rateLimiter{limit: limit, window: per, hits: map[string]window{}, now: time.Now}
}

// allow reports whether key may make one more request now.
func (l *rateLimiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()

	if len(l.hits) > 10000 { // keep memory bounded
		for k, w := range l.hits {
			if now.Sub(w.start) >= l.window {
				delete(l.hits, k)
			}
		}
	}

	w := l.hits[key]
	if now.Sub(w.start) >= l.window {
		w = window{start: now}
	}
	if w.count >= l.limit {
		return false
	}
	w.count++
	l.hits[key] = w
	return true
}
