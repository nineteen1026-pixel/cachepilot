package policy

import (
	"cachepilot/internal/model"
	"testing"
	"time"
)

func TestLongestPrefixAndCopies(t *testing.T) {
	r := New()
	base := model.DefaultPolicy()
	if err := r.Upsert(base); err != nil {
		t.Fatal(err)
	}
	api := base
	api.ID = "api"
	api.PathPrefix = "/api/"
	api.VaryHeaders = []string{"Accept"}
	_ = r.Upsert(api)
	got, ok := r.Match("/api/items")
	if !ok || got.ID != "api" {
		t.Fatalf("match=%#v", got)
	}
	got.VaryHeaders[0] = "changed"
	again, _ := r.Get("api")
	if again.VaryHeaders[0] != "Accept" {
		t.Fatal("registry exposed slice")
	}
}
func TestValidation(t *testing.T) {
	p := model.DefaultPolicy()
	p.TTL = 0
	if Validate(p) == nil {
		t.Fatal("zero ttl accepted")
	}
	p = model.DefaultPolicy()
	p.MaxObjectBytes = 101 << 20
	if Validate(p) == nil {
		t.Fatal("oversized limit accepted")
	}
	p = model.DefaultPolicy()
	p.StaleFor = time.Hour
	if Validate(p) != nil {
		t.Fatal(Validate(p))
	}
}
