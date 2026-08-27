package engine

import (
	"context"
	"testing"
	"time"

	"cachepilot/internal/model"
	"cachepilot/internal/origin"
	"cachepilot/internal/policy"
	"cachepilot/internal/snapshot"
)

func TestVerifyFailedImportLeavesEngineUnchanged(t *testing.T) {
	p:=policy.New(); _=p.Upsert(model.DefaultPolicy())
	e,_:=New(Options{Policies:p,Origin:origin.Func(func(context.Context,model.Request)(model.Response,error){return model.Response{Status:200},nil})})
	valid:=model.DefaultPolicy(); valid.ID="new"; valid.PathPrefix="/new"
	invalid:=model.DefaultPolicy(); invalid.ID="broken"; invalid.TTL=0
	err:=e.Import(snapshot.Snapshot{Version:snapshot.Version,CreatedAt:time.Now(),Policies:[]model.RoutePolicy{valid,invalid}})
	if err==nil { t.Fatal("invalid import succeeded") }
	if _,ok:=p.Get("new"); ok { t.Fatal("first policy was committed before later validation failed") }
	if len(p.List())!=1 { t.Fatalf("registry changed: %+v",p.List()) }
}
