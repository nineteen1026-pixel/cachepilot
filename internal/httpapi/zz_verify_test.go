package httpapi

import (
	"bytes"
	"cachepilot/internal/engine"
	"cachepilot/internal/model"
	"cachepilot/internal/origin"
	"cachepilot/internal/policy"
	"cachepilot/internal/snapshot"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestVerifySnapshotAPIRejectsInvalidStateAtomically(t *testing.T) {
	p:=policy.New(); _=p.Upsert(model.DefaultPolicy())
	e,_:=engine.New(engine.Options{Policies:p,Origin:origin.Func(func(context.Context,model.Request)(model.Response,error){return model.Response{Status:200},nil})})
	a,_:=New(e)
	invalid:=snapshot.Snapshot{Version:0,Policies:[]model.RoutePolicy{model.DefaultPolicy()}}
	body,_:=json.Marshal(invalid); rec:=httptest.NewRecorder(); a.Handler().ServeHTTP(rec,httptest.NewRequest(http.MethodPost,"/api/snapshot",bytes.NewReader(body)))
	if rec.Code!=http.StatusUnprocessableEntity { t.Fatalf("status=%d body=%s",rec.Code,rec.Body.String()) }
	if len(p.List())!=1 { t.Fatalf("invalid snapshot changed policy registry: %+v",p.List()) }
}
