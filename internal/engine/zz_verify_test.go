package engine

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"cachepilot/internal/clock"
	"cachepilot/internal/model"
	"cachepilot/internal/origin"
	"cachepilot/internal/policy"
)

func TestVerifyPolicyChangesInvalidateIncompatibleEntries(t *testing.T) {
	c:=clock.NewFake(time.Time{}); var calls atomic.Int32
	p:=policy.New(); route:=model.DefaultPolicy(); route.TTL=time.Hour; _=p.Upsert(route)
	e,_:=New(Options{Clock:c,Policies:p,Origin:origin.Func(func(context.Context,model.Request)(model.Response,error){ n:=calls.Add(1); return model.Response{Status:200,Body:[]byte(fmt.Sprint(n))},nil })})
	request:=model.Request{Method:"GET",Scheme:"https",Host:"x",Path:"/a"}
	first,_:=e.Handle(context.Background(),request)
	route.TTL=time.Second; _=p.Upsert(route); c.Advance(2*time.Second)
	second,_:=e.Handle(context.Background(),request)
	if string(first.Response.Body)!="1" || string(second.Response.Body)!="2" || calls.Load()!=2 || second.Status!=model.StatusMiss { t.Fatalf("first=%q second=%q calls=%d status=%s",first.Response.Body,second.Response.Body,calls.Load(),second.Status) }
}
