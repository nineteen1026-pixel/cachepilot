package model

import "testing"

func TestRequestAndResponseCopies(t *testing.T) {
	r := Request{Query: map[string][]string{"x": {"1"}}, Headers: map[string]string{"A": "b"}}
	c := r.Clone()
	c.Query["x"][0] = "2"
	c.Headers["A"] = "c"
	if r.Query["x"][0] != "1" || r.Headers["A"] != "b" {
		t.Fatal("request clone shallow")
	}
	response := Response{Headers: map[string]string{"X": "y"}, Body: []byte("body")}
	rc := response.Clone()
	rc.Body[0] = 'x'
	rc.Headers["X"] = "z"
	if string(response.Body) != "body" || response.Headers["X"] != "y" {
		t.Fatal("response clone shallow")
	}
}
func TestPolicyCopy(t *testing.T) {
	p := RoutePolicy{VaryHeaders: []string{"A"}, AllowedStatuses: []int{200}}
	c := p.Clone()
	c.VaryHeaders[0] = "B"
	c.AllowedStatuses[0] = 500
	if p.VaryHeaders[0] != "A" || p.AllowedStatuses[0] != 200 {
		t.Fatal("policy clone shallow")
	}
}
