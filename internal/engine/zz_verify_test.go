package engine

import (
	"context"
	"testing"
	"time"

	"cachepilot/internal/model"
	"cachepilot/internal/origin"
	"cachepilot/internal/policy"
)

func TestVerifyTagPurgeWinsAgainstInflightFill(t *testing.T) {
	started := make(chan struct{}, 1); release := make(chan struct{})
	p := policy.New(); _ = p.Upsert(model.DefaultPolicy())
	e, _ := New(Options{Policies:p, Origin:origin.Func(func(context.Context, model.Request) (model.Response, error) {
		started <- struct{}{}; <-release; return model.Response{Status:200, Headers:map[string]string{"Cache-Tag":"group"}, Body:[]byte("old")}, nil
	})})
	done := make(chan error, 1)
	go func(){ _, err := e.Handle(context.Background(), model.Request{Method:"GET", Scheme:"https", Host:"x", Path:"/a"}); done <- err }()
	<-started
	if count := e.PurgeTag("group"); count != 0 { t.Fatalf("unexpected existing entries=%d", count) }
	close(release)
	select { case err := <-done: if err != nil { t.Fatal(err) }; case <-time.After(time.Second): t.Fatal("inflight request stuck") }
	if got := e.Store().Stats().Items; got != 0 { t.Fatalf("purged inflight response was stored; items=%d", got) }
}
