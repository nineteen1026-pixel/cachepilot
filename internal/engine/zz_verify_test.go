package engine

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"cachepilot/internal/breaker"
	"cachepilot/internal/model"
	"cachepilot/internal/origin"
	"cachepilot/internal/policy"
)

func TestVerifyOriginBreakersAreIsolatedByHost(t *testing.T) {
	var healthyCalls atomic.Int32
	p:=policy.New(); _=p.Upsert(model.DefaultPolicy())
	e,_:=New(Options{Policies:p, Breaker:breaker.Config{Failures:1}, Origin:origin.Func(func(_ context.Context, request model.Request)(model.Response,error){ if request.Host=="bad" { return model.Response{},errors.New("down") }; healthyCalls.Add(1); return model.Response{Status:200,Body:[]byte("ok")},nil })})
	_,_ = e.Handle(context.Background(), model.Request{Method:"GET",Scheme:"https",Host:"bad",Path:"/a"})
	result,err:=e.Handle(context.Background(), model.Request{Method:"GET",Scheme:"https",Host:"healthy",Path:"/a"})
	if err!=nil || healthyCalls.Load()!=1 || result.Response.Status!=200 { t.Fatalf("healthy host blocked: result=%+v err=%v calls=%d", result,err,healthyCalls.Load()) }
}
