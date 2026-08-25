package clock

import (
	"testing"
	"time"
)

func TestFakeAndDue(t *testing.T) {
	start := time.Date(2026, 8, 25, 0, 0, 0, 0, time.UTC)
	c := NewFake(start)
	c.Sleep(time.Second)
	if !c.Now().Equal(start.Add(time.Second)) {
		t.Fatal(c.Now())
	}
	if !Due(c, c.Now()) || Due(c, c.Now().Add(time.Nanosecond)) {
		t.Fatal("due boundary")
	}
}
