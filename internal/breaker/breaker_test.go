package breaker

import (
	"cachepilot/internal/clock"
	"errors"
	"testing"
	"time"
)

func TestCircuitLifecycle(t *testing.T) {
	c := clock.NewFake(time.Time{})
	b := New(Config{Failures: 2, OpenFor: time.Minute}, c)
	b.Failure()
	b.Failure()
	if !errors.Is(b.Allow(), ErrOpen) {
		t.Fatal("not open")
	}
	c.Advance(time.Minute)
	if err := b.Allow(); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(b.Allow(), ErrOpen) {
		t.Fatal("second probe")
	}
	b.Success()
	if err := b.Allow(); err != nil {
		t.Fatal(err)
	}
}
