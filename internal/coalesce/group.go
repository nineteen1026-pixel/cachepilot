package coalesce

import (
	"context"
	"sync"
)

type call[T any] struct {
	done       chan struct{}
	ownerDone  chan struct{}
	value      T
	err        error
	panicValue any
	waiters    int
}
type Group[T any] struct {
	mu     sync.Mutex
	calls  map[string]*call[T]
	shared uint64
}

func New[T any]() *Group[T] { return &Group[T]{calls: make(map[string]*call[T])} }

// Do executes fn once for concurrent callers of key. A waiting caller can
// abandon its own wait without cancelling the shared origin operation.
func (g *Group[T]) Do(ctx context.Context, key string, fn func(context.Context) (T, error)) (T, error, bool) {
	g.mu.Lock()
	if existing := g.calls[key]; existing != nil {
		existing.waiters++
		g.shared++
		g.mu.Unlock()
		return wait(ctx, existing, true)
	}
	current := &call[T]{done: make(chan struct{}), ownerDone: make(chan struct{})}
	g.calls[key] = current
	g.mu.Unlock()
	current.value, current.err = fn(ctx)
	close(current.done)
	close(current.ownerDone)
	g.mu.Lock()
	delete(g.calls, key)
	g.mu.Unlock()
	return current.value, current.err, false
}

func (g *Group[T]) run(key string, current *call[T], fn func(context.Context) (T, error)) {
	defer func() {
		current.panicValue = recover()
		g.mu.Lock()
		if g.calls[key] == current {
			delete(g.calls, key)
		}
		g.mu.Unlock()
		close(current.done)
		close(current.ownerDone)
	}()
	current.value, current.err = fn(context.Background())
}

func waitOwner[T any](ctx context.Context, current *call[T]) (T, error, bool) {
	select {
	case <-ctx.Done():
		var zero T
		return zero, ctx.Err(), false
	case <-current.ownerDone:
		if current.panicValue != nil {
			panic(current.panicValue)
		}
		return current.value, current.err, false
	}
}

func wait[T any](ctx context.Context, current *call[T], shared bool) (T, error, bool) {
	select {
	case <-ctx.Done():
		var zero T
		return zero, ctx.Err(), shared
	case <-current.done:
		if current.panicValue != nil {
			panic(current.panicValue)
		}
		return current.value, current.err, shared
	}
}

type Stats struct {
	Active  int    `json:"active"`
	Shared  uint64 `json:"shared"`
	Waiters int    `json:"waiters"`
}

func (g *Group[T]) Stats() Stats {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := Stats{Active: len(g.calls), Shared: g.shared}
	for _, call := range g.calls {
		out.Waiters += call.waiters
	}
	return out
}
