package engine

import (
	"cachepilot/internal/clock"
	"cachepilot/internal/model"
	"cachepilot/internal/origin"
	"cachepilot/internal/policy"
	"cachepilot/internal/store"
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func setup(t *testing.T, fetcher origin.Fetcher) (*Engine, *clock.Fake) {
	t.Helper()
	c := clock.NewFake(time.Time{})
	p := policy.New()
	route := model.DefaultPolicy()
	route.TTL = time.Minute
	route.StaleFor = time.Minute
	if err := p.Upsert(route); err != nil {
		t.Fatal(err)
	}
	e, err := New(Options{Clock: c, Policies: p, Store: store.New(4, 1<<20), Origin: fetcher})
	if err != nil {
		t.Fatal(err)
	}
	return e, c
}
func TestMissHitStaleAndPurge(t *testing.T) {
	var calls atomic.Int32
	e, c := setup(t, origin.Func(func(context.Context, model.Request) (model.Response, error) {
		calls.Add(1)
		return model.Response{Status: 200, Headers: map[string]string{"Cache-Tag": "group"}, Body: []byte("ok")}, nil
	}))
	request := model.Request{Method: "GET", Scheme: "https", Host: "x", Path: "/a"}
	first, err := e.Handle(context.Background(), request)
	if err != nil || first.Status != model.StatusMiss {
		t.Fatal(first, err)
	}
	second, _ := e.Handle(context.Background(), request)
	if second.Status != model.StatusHit || calls.Load() != 1 {
		t.Fatal(second, calls.Load())
	}
	c.Advance(time.Minute)
	stale, _ := e.Handle(context.Background(), request)
	if stale.Status != model.StatusStale {
		t.Fatal(stale)
	}
	if e.PurgeTag("group") != 1 {
		t.Fatal("purge")
	}
	_, _ = e.Handle(context.Background(), request)
	if calls.Load() != 2 {
		t.Fatal(calls.Load())
	}
}
func TestConcurrentMissCoalesces(t *testing.T) {
	var calls atomic.Int32
	release := make(chan struct{})
	e, _ := setup(t, origin.Func(func(context.Context, model.Request) (model.Response, error) {
		calls.Add(1)
		<-release
		return model.Response{Status: 200, Body: []byte("ok")}, nil
	}))
	request := model.Request{Method: "GET", Scheme: "https", Host: "x", Path: "/same"}
	var wg sync.WaitGroup
	results := make(chan model.Result, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, err := e.Handle(context.Background(), request)
			if err != nil {
				t.Error(err)
			}
			results <- result
		}()
	}
	for calls.Load() == 0 {
		time.Sleep(time.Millisecond)
	}
	time.Sleep(10 * time.Millisecond)
	close(release)
	wg.Wait()
	close(results)
	if calls.Load() != 1 {
		t.Fatalf("calls=%d", calls.Load())
	}
	shared := false
	for result := range results {
		shared = shared || result.Shared
	}
	if !shared {
		t.Fatal("no shared result")
	}
}
