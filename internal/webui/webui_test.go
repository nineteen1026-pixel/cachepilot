package webui

import (
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestServeFiles(t *testing.T) {
	files := fstest.MapFS{"web/index.html": {Data: []byte("home")}, "web/app.js": {Data: []byte("js")}}
	h, err := New(files, "web")
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]int{"/": 200, "/app.js": 200, "/missing": 404} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != want {
			t.Fatalf("%s=%d", path, rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/", nil))
	if rec.Code != 405 {
		t.Fatal(rec.Code)
	}
}
