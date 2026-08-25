package httpapi

import (
	"bytes"
	"cachepilot/internal/engine"
	"cachepilot/internal/model"
	"cachepilot/internal/origin"
	"cachepilot/internal/policy"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func handler(t *testing.T) http.Handler {
	t.Helper()
	p := policy.New()
	_ = p.Upsert(model.DefaultPolicy())
	e, err := engine.New(engine.Options{Policies: p, Origin: origin.Func(func(context.Context, model.Request) (model.Response, error) {
		return model.Response{Status: 200, Body: []byte("ok")}, nil
	})})
	if err != nil {
		t.Fatal(err)
	}
	api, _ := New(e)
	return api.Handler()
}
func TestHealthFetchAndEntries(t *testing.T) {
	h := handler(t)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	body, _ := json.Marshal(model.Request{Method: "GET", Scheme: "https", Host: "x", Path: "/a"})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/fetch", bytes.NewReader(body)))
	if rec.Code != 200 || !bytes.Contains(rec.Body.Bytes(), []byte(`"cache_status":"miss"`)) {
		t.Fatal(rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/entries", nil))
	if !bytes.Contains(rec.Body.Bytes(), []byte(`"count":1`)) {
		t.Fatal(rec.Body.String())
	}
}
func TestUnknownFieldRejected(t *testing.T) {
	h := handler(t)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/fetch", bytes.NewBufferString(`{"unknown":true}`)))
	if rec.Code != 400 {
		t.Fatal(rec.Code)
	}
}
