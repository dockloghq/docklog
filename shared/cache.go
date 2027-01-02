// Package shared lets requests that ask for the same thing at about the same
// time share one answer.
package shared

import (
	"context"
	"sync"
	"time"
)

const (
	fetchLimit = 30 * time.Second
	sweepAbove = 64
)

// Cache keeps answers for a short time. Callers must not change what it returns,
// and must check what the user may see on every answer: it knows no users.
type Cache[K comparable, V any] struct {
	keep time.Duration

	mu      sync.Mutex
	answers map[K]*answer[V]
}

type answer[V any] struct {
	done    chan struct{}
	value   V
	err     error
	expires time.Time // set before done is closed
}

func New[K comparable, V any](keep time.Duration) *Cache[K, V] {
	return &Cache[K, V]{keep: keep, answers: map[K]*answer[V]{}}
}

func (a *answer[V]) expired(now time.Time) bool {
	select {
	case <-a.done:
		return a.err != nil || now.After(a.expires)
	default:
		return false
	}
}

// Get returns the kept answer, or waits for the one that is being fetched.
// Errors are not kept. The fetch goes on when a caller gives up.
func (c *Cache[K, V]) Get(ctx context.Context, key K, fetch func(context.Context) (V, error)) (V, error) {
	now := time.Now()
	c.mu.Lock()
	a, ok := c.answers[key]
	if !ok || a.expired(now) {
		if len(c.answers) > sweepAbove {
			for k, old := range c.answers {
				if old.expired(now) {
					delete(c.answers, k)
				}
			}
		}
		a = &answer[V]{done: make(chan struct{})}
		c.answers[key] = a
		go func() {
			fetchCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), fetchLimit)
			defer cancel()
			a.value, a.err = fetch(fetchCtx)
			a.expires = time.Now().Add(c.keep)
			close(a.done)
		}()
	}
	c.mu.Unlock()

	select {
	case <-a.done:
		return a.value, a.err
	case <-ctx.Done():
		var none V
		return none, ctx.Err()
	}
}

// Forget drops everything after a change. What is still being fetched may be
// from before it, so later callers do not get that either.
func (c *Cache[K, V]) Forget() {
	c.mu.Lock()
	clear(c.answers)
	c.mu.Unlock()
}
