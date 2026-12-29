package auth

import (
	"sync"
	"time"
)

// Limiter is a fixed-window counter kept in memory, so each replica
// limits on its own.
type Limiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	now    func() time.Time
	hits   map[string]hit
}

type hit struct {
	count int
	until time.Time
}

func NewLimiter(max int, window time.Duration) *Limiter {
	return &Limiter{max: max, window: window, now: time.Now, hits: map[string]hit{}}
}

func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	for k, h := range l.hits {
		if !now.Before(h.until) {
			delete(l.hits, k)
		}
	}
	h, ok := l.hits[key]
	if !ok {
		h = hit{until: now.Add(l.window)}
	}
	h.count++
	l.hits[key] = h
	return h.count <= l.max
}
