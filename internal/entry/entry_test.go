package entry

import (
	"cachepilot/internal/model"
	"testing"
	"time"
)

func TestLifecycleAndTags(t *testing.T) {
	now := time.Now()
	e := New("k", "h", "p", model.Response{Status: 200, Body: []byte("x")}, []string{"b", "a", "a"}, now, time.Minute, time.Minute)
	if e.State(now) != Fresh || e.State(now.Add(time.Minute)) != Stale || e.State(now.Add(2*time.Minute)) != Expired {
		t.Fatal("states")
	}
	if !e.HasTag("a") || len(e.Tags) != 2 {
		t.Fatal(e.Tags)
	}
	c := e.Clone()
	c.Response.Body[0] = 'y'
	if string(e.Response.Body) != "x" {
		t.Fatal("clone shallow")
	}
}
