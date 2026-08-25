package origin

import (
	"cachepilot/internal/model"
	"context"
	"testing"
)

func TestRouterAndSimulator(t *testing.T) {
	r := NewRouter()
	sim := NewSimulator(0, 2)
	if err := r.Register("a", sim); err != nil {
		t.Fatal(err)
	}
	first, err := r.Fetch(context.Background(), model.Request{Host: "a", Path: "/x"})
	if err != nil || first.Status != 200 {
		t.Fatalf("first=%#v err=%v", first, err)
	}
	if _, err := r.Fetch(context.Background(), model.Request{Host: "a"}); err == nil {
		t.Fatal("second should fail")
	}
	if _, err := r.Fetch(context.Background(), model.Request{Host: "missing"}); err == nil {
		t.Fatal("missing route")
	}
}
