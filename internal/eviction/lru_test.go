package eviction

import "testing"

func TestLRUEvictionAndTouch(t *testing.T) {
	l := New(10)
	if got := l.Record("a", 4); len(got) != 0 {
		t.Fatal(got)
	}
	l.Record("b", 4)
	l.Touch("a")
	got := l.Record("c", 4)
	if len(got) != 1 || got[0] != "b" {
		t.Fatalf("evicted=%v", got)
	}
	stats := l.Stats()
	if stats.UsedBytes != 8 || stats.Evictions != 1 {
		t.Fatalf("stats=%#v", stats)
	}
	if !l.Remove("a") || l.Remove("a") {
		t.Fatal("remove")
	}
}
