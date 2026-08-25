package event

import (
	"cachepilot/internal/clock"
	"testing"
	"time"
)

func TestPublishAndDrop(t *testing.T) {
	b := New(clock.NewFake(time.Time{}), 1)
	ch, err := b.Subscribe("slow")
	if err != nil {
		t.Fatal(err)
	}
	first := b.Publish(Event{Kind: RequestHit, Fields: map[string]string{"x": "one"}})
	b.Publish(Event{Kind: RequestMiss})
	first.Fields["x"] = "changed"
	got := <-ch
	if got.Sequence != 1 || got.Fields["x"] != "one" {
		t.Fatal(got)
	}
	stats := b.Stats()
	if stats.Published != 2 || stats.Dropped != 1 {
		t.Fatal(stats)
	}
	if !b.Unsubscribe("slow") || b.Unsubscribe("slow") {
		t.Fatal("unsubscribe")
	}
}
