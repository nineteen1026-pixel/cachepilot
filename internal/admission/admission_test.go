package admission

import (
	"cachepilot/internal/model"
	"testing"
)

func TestAdmissionRulesAndTags(t *testing.T) {
	p := model.DefaultPolicy()
	req := model.Request{Method: "GET"}
	res := model.Response{Status: 200, Headers: map[string]string{"Cache-Tag": "a, b a"}, Body: []byte("ok")}
	if d := Evaluate(req, res, p); !d.Allowed {
		t.Fatal(d)
	}
	if got := Tags(res); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatal(got)
	}
	res.Headers["Cache-Control"] = "private"
	if Evaluate(req, res, p).Allowed {
		t.Fatal("private admitted")
	}
	req.Method = "POST"
	if Evaluate(req, res, p).Allowed {
		t.Fatal("post admitted")
	}
}
