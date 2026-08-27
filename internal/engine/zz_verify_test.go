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

func TestVerifyAuthenticatedResponsesAreNotSharedAcrossUsers(t *testing.T) {
	var calls atomic.Int32
	p := policy.New(); route := model.DefaultPolicy(); route.TTL = time.Minute; _ = p.Upsert(route)
	e, err := New(Options{Policies:p, Origin:origin.Func(func(_ context.Context, request model.Request) (model.Response, error) {
		calls.Add(1)
		if request.Path == "/cookie" { return model.Response{Status:200, Headers:map[string]string{"Set-Cookie":"sid=secret"}, Body:[]byte("cookie")}, nil }
		if request.Path == "/public" { return model.Response{Status:200, Headers:map[string]string{"Cache-Control":"public, max-age=60"}, Body:[]byte("shared")}, nil }
		return model.Response{Status:200, Body:[]byte(request.Headers["Authorization"])}, nil
	})})
	if err != nil { t.Fatal(err) }
	request := model.Request{Method:"GET", Scheme:"https", Host:"x", Path:"/private", Headers:map[string]string{"Authorization":"Bearer A"}}
	first, _ := e.Handle(context.Background(), request)
	request.Headers["Authorization"] = "Bearer B"
	second, _ := e.Handle(context.Background(), request)
	if string(first.Response.Body) != "Bearer A" || string(second.Response.Body) != "Bearer B" || calls.Load() != 2 { t.Fatalf("first=%q second=%q calls=%d", first.Response.Body, second.Response.Body, calls.Load()) }
	cookie := model.Request{Method:"GET", Scheme:"https", Host:"x", Path:"/cookie"}; _, _ = e.Handle(context.Background(), cookie); _, _ = e.Handle(context.Background(), cookie)
	if calls.Load() != 4 { t.Fatalf("Set-Cookie response was cached; calls=%d", calls.Load()) }
	public := model.Request{Method:"GET", Scheme:"https", Host:"x", Path:"/public", Headers:map[string]string{"Authorization":"A"}}; _, _ = e.Handle(context.Background(), public); public.Headers["Authorization"]="B"; hit, _ := e.Handle(context.Background(), public)
	if hit.Status != model.StatusHit || calls.Load() != 5 { t.Fatalf("explicitly public response did not share safely: status=%s calls=%d", hit.Status, calls.Load()) }
}
