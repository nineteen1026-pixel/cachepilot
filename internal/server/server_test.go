package server

import (
	"cachepilot/internal/engine"
	"cachepilot/internal/model"
	"cachepilot/internal/origin"
	"cachepilot/internal/policy"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWiresUIAndAPI(t *testing.T) {
	p := policy.New()
	_ = p.Upsert(model.DefaultPolicy())
	e, _ := engine.New(engine.Options{Policies: p, Origin: origin.Func(func(context.Context, model.Request) (model.Response, error) { return model.Response{Status: 200}, nil })})
	s, err := New(e)
	if err != nil {
		t.Fatal(err)
	}
	for path, fragment := range map[string]string{"/": "Cachepilot", "/api/health": `"status":"ok"`} {
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), fragment) {
			t.Fatalf("%s %d %s", path, rec.Code, rec.Body.String())
		}
	}
}
