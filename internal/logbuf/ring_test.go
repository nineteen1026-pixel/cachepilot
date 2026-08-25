package logbuf

import (
	"cachepilot/internal/clock"
	"testing"
	"time"
)

func TestFilterOrderEviction(t *testing.T) {
	r := New(3, clock.NewFake(time.Time{}))
	r.Append(Entry{Level: Info, Message: "one"})
	r.Append(Entry{Level: Warn, Message: "two"})
	r.Append(Entry{Level: Error, Message: "three"})
	r.Append(Entry{Level: Info, Message: "four"})
	items := r.Query(Filter{Minimum: Warn}, 10)
	if len(items) != 2 || items[0].Message != "three" || items[1].Message != "two" {
		t.Fatal(items)
	}
	if r.Evicted() != 1 || r.Len() != 3 {
		t.Fatal(r.Evicted(), r.Len())
	}
}
