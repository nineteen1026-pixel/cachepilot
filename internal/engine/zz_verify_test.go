package engine

import (
	"context"
	"sync/atomic"
	"testing"

	"cachepilot/internal/breaker"
	"cachepilot/internal/model"
	"cachepilot/internal/origin"
	"cachepilot/internal/policy"
)

func TestVerifyCanceledClientsDoNotOpenOriginBreaker(t *testing.T) {
	var calls atomic.Int32
	p:=policy.New(); _=p.Upsert(model.DefaultPolicy())
	e,_:=New(Options{Policies:p, Breaker:breaker.Config{Failures:1}, Origin:origin.Func(func(context.Context,model.Request)(model.Response,error){ if calls.Add(1)==1 { return model.Response{},context.Canceled }; return model.Response{Status:200,Body:[]byte("ok")},nil })})
	request:=model.Request{Method:"GET",Scheme:"https",Host:"x",Path:"/a"}
	if _,err:=e.Handle(context.Background(),request); err==nil { t.Fatal("expected canceled origin result") }
	result,err:=e.Handle(context.Background(),request)
	if err!=nil || calls.Load()!=2 || result.Response.Status!=200 { t.Fatalf("healthy request blocked: err=%v calls=%d result=%+v",err,calls.Load(),result) }
}
