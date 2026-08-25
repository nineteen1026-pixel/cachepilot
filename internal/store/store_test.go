package store

import (
	"cachepilot/internal/entry"
	"cachepilot/internal/model"
	"testing"
	"time"
)

func item(key string, size int) entry.Entry {
	return entry.New(key, key, "p", model.Response{Status: 200, Body: make([]byte, size)}, []string{"tag"}, time.Now(), time.Minute, time.Minute)
}
func TestStoreCapacityTagsAndCopies(t *testing.T) {
	s := New(4, 240)
	s.Put(item("a", 20))
	s.Put(item("b", 20))
	got, ok := s.Get("a", time.Now())
	if !ok || got.Hits != 1 {
		t.Fatal(got, ok)
	}
	got.Response.Body[0] = 1
	again, _ := s.Peek("a")
	if again.Response.Body[0] != 0 {
		t.Fatal("copy leaked")
	}
	s.PurgeTag("tag")
	if s.Stats().Items != 0 {
		t.Fatal(s.Stats())
	}
}
func TestStoreEvicts(t *testing.T) {
	s := New(2, 150)
	evicted := s.Put(item("a", 200))
	if len(evicted) != 1 || s.Stats().Items != 0 {
		t.Fatalf("evicted=%v stats=%#v", evicted, s.Stats())
	}
}
