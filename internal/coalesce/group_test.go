package coalesce

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestConcurrentCallShared(t *testing.T) {
	g := New[int]()
	var calls atomic.Int32
	start := make(chan struct{})
	var wg sync.WaitGroup
	shared := make(chan bool, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			value, err, wasShared := g.Do(context.Background(), "k", func(context.Context) (int, error) { calls.Add(1); time.Sleep(20 * time.Millisecond); return 7, nil })
			if err != nil || value != 7 {
				t.Errorf("value=%d err=%v", value, err)
			}
			shared <- wasShared
		}()
	}
	close(start)
	wg.Wait()
	close(shared)
	if calls.Load() != 1 {
		t.Fatalf("calls=%d", calls.Load())
	}
	seenShared := false
	for value := range shared {
		seenShared = seenShared || value
	}
	if !seenShared {
		t.Fatal("no shared waiter")
	}
}
