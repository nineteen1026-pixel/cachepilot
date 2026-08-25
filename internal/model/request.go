package model

import (
	"net/http"
	"sort"
)

type Request struct {
	Method  string              `json:"method"`
	Scheme  string              `json:"scheme"`
	Host    string              `json:"host"`
	Path    string              `json:"path"`
	Query   map[string][]string `json:"query,omitempty"`
	Headers map[string]string   `json:"headers,omitempty"`
}

func (r Request) Clone() Request {
	out := r
	out.Query = make(map[string][]string, len(r.Query))
	for name, values := range r.Query {
		out.Query[name] = append([]string(nil), values...)
	}
	out.Headers = cloneStringMap(r.Headers)
	return out
}

func (r Request) HeaderNames() []string {
	out := make([]string, 0, len(r.Headers))
	for name := range r.Headers {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func FromHTTP(r *http.Request) Request {
	scheme := r.URL.Scheme
	if scheme == "" {
		scheme = "http"
	}
	headers := make(map[string]string, len(r.Header))
	for name, values := range r.Header {
		if len(values) > 0 {
			headers[name] = values[0]
		}
	}
	return Request{Method: r.Method, Scheme: scheme, Host: r.Host, Path: r.URL.Path, Query: r.URL.Query(), Headers: headers}
}

func cloneStringMap(in map[string]string) map[string]string {
	if in == nil {
		return nil
	}
	out := make(map[string]string, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}
