package snapshot

import (
	"cachepilot/internal/entry"
	"cachepilot/internal/model"
	"testing"
	"time"
)

func TestRoundTripAndFilter(t *testing.T) {
	now := time.Now()
	live := entry.New("k", "h", "default", model.Response{Body: []byte("x")}, nil, now, time.Minute, time.Minute)
	expired := entry.New("old", "o", "default", model.Response{}, nil, now.Add(-time.Hour), time.Second, time.Second)
	original := Snapshot{Version: Version, CreatedAt: now, Policies: []model.RoutePolicy{model.DefaultPolicy()}, Entries: []entry.Entry{live, expired}}
	data, err := EncodeIndent(original)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	decoded.Entries[0].Response.Body[0] = 'y'
	if string(original.Entries[0].Response.Body) != "x" {
		t.Fatal("decode shared")
	}
	filtered := FilterLive(decoded, now)
	if len(filtered.Entries) != 1 || filtered.Entries[0].Key != "k" {
		t.Fatal(filtered.Entries)
	}
}
