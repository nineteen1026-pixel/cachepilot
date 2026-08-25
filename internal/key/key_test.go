package key

import (
	"cachepilot/internal/model"
	"testing"
)

func TestCanonicalKey(t *testing.T) {
	b := New(true, true)
	p := model.RoutePolicy{IgnoreQuery: []string{"trace"}, VaryHeaders: []string{"Accept"}}
	a := model.Request{Method: "get", Scheme: "HTTPS", Host: "EXAMPLE.COM:443", Path: "/a/../b/", Query: map[string][]string{"z": {"2", "1"}, "trace": {"x"}}, Headers: map[string]string{"accept": "json"}}
	c := a.Clone()
	c.Query["z"] = []string{"1", "2"}
	c.Query["trace"] = []string{"different"}
	if b.Build(a, p) != b.Build(c, p) {
		t.Fatalf("keys differ %q %q", b.Build(a, p), b.Build(c, p))
	}
	if Hash("x") == Hash("y") {
		t.Fatal("hash collision")
	}
}
