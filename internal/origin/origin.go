package origin

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"cachepilot/internal/model"
)

type Fetcher interface {
	Fetch(context.Context, model.Request) (model.Response, error)
}
type Func func(context.Context, model.Request) (model.Response, error)

func (f Func) Fetch(ctx context.Context, r model.Request) (model.Response, error) { return f(ctx, r) }

type Router struct {
	mu       sync.RWMutex
	routes   map[string]Fetcher
	fallback Fetcher
}

func NewRouter() *Router { return &Router{routes: make(map[string]Fetcher)} }
func (r *Router) Register(host string, fetcher Fetcher) error {
	if host == "" || fetcher == nil {
		return errors.New("origin: host and fetcher required")
	}
	r.mu.Lock()
	r.routes[host] = fetcher
	r.mu.Unlock()
	return nil
}
func (r *Router) SetFallback(fetcher Fetcher) { r.mu.Lock(); r.fallback = fetcher; r.mu.Unlock() }
func (r *Router) Fetch(ctx context.Context, request model.Request) (model.Response, error) {
	r.mu.RLock()
	fetcher := r.routes[request.Host]
	if fetcher == nil {
		fetcher = r.fallback
	}
	r.mu.RUnlock()
	if fetcher == nil {
		return model.Response{}, fmt.Errorf("origin: no route for %s", request.Host)
	}
	return fetcher.Fetch(ctx, request.Clone())
}

type Simulator struct {
	mu        sync.Mutex
	calls     int
	delay     time.Duration
	failEvery int
}

func NewSimulator(delay time.Duration, failEvery int) *Simulator {
	return &Simulator{delay: delay, failEvery: failEvery}
}
func (s *Simulator) Fetch(ctx context.Context, request model.Request) (model.Response, error) {
	s.mu.Lock()
	s.calls++
	call := s.calls
	s.mu.Unlock()
	if s.delay > 0 {
		timer := time.NewTimer(s.delay)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return model.Response{}, ctx.Err()
		case <-timer.C:
		}
	}
	if s.failEvery > 0 && call%s.failEvery == 0 {
		return model.Response{}, errors.New("origin: simulated failure")
	}
	body := []byte(fmt.Sprintf(`{"path":%q,"origin_call":%d}`, request.Path, call))
	return model.Response{Status: 200, Headers: map[string]string{"Content-Type": "application/json", "Cache-Tag": "sample origin"}, Body: body}, nil
}
func (s *Simulator) Calls() int { s.mu.Lock(); defer s.mu.Unlock(); return s.calls }
