package metrics

import "testing"

func TestSnapshot(t *testing.T) {
	r := New()
	_ = r.Add("z", 2)
	_ = r.Set("a", 4)
	_ = r.Observe("latency", 5)
	_ = r.Observe("latency", 15)
	s := r.Snapshot()
	if s.Counters[0].Name != "a" || s.Histograms[0].Mean != 10 {
		t.Fatalf("snapshot=%#v", s)
	}
	s.Counters[0].Value = 99
	if r.Snapshot().Counters[0].Value != 4 {
		t.Fatal("snapshot leaked")
	}
}
