package engine

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"cachepilot/internal/model"
	"cachepilot/internal/origin"
	"cachepilot/internal/policy"
)

func TestVerifyOriginVaryHeadersSeparateCachedVariants(t *testing.T) {
	var calls atomic.Int32
	p := policy.New(); route := model.DefaultPolicy(); route.TTL=time.Minute; _ = p.Upsert(route)
	e, _ := New(Options{Policies:p, Origin:origin.Func(func(_ context.Context, request model.Request) (model.Response, error) {
		calls.Add(1); return model.Response{Status:200, Headers:map[string]string{"Vary":"Accept-Language"}, Body:[]byte(request.Headers["Accept-Language"])}, nil
	})})
	request := model.Request{Method:"GET", Scheme:"https", Host:"x", Path:"/vary", Headers:map[string]string{"Accept-Language":"en"}}
	en, _ := e.Handle(context.Background(), request); request.Headers["Accept-Language"]="fr"; fr, _ := e.Handle(context.Background(), request); again, _ := e.Handle(context.Background(), request)
	if string(en.Response.Body)!="en" || string(fr.Response.Body)!="fr" { t.Fatalf("variant leak: en=%q fr=%q", en.Response.Body, fr.Response.Body) }
	if again.Status != model.StatusHit || calls.Load()!=2 { t.Fatalf("same variant did not hit: status=%s calls=%d", again.Status, calls.Load()) }
}
