package sample

import (
	"cachepilot/internal/model"
	"cachepilot/internal/origin"
	"cachepilot/internal/policy"
	"context"
	"encoding/json"
	"fmt"
	"time"
)

func Policies() *policy.Registry {
	r := policy.New()
	for _, p := range []model.RoutePolicy{{ID: "assets", PathPrefix: "/assets/", TTL: 5 * time.Minute, StaleFor: time.Hour, MaxObjectBytes: 4 << 20, VaryHeaders: []string{"Accept-Encoding"}, AllowedStatuses: []int{200}, Enabled: true}, {ID: "catalog", PathPrefix: "/api/catalog", TTL: 30 * time.Second, StaleFor: 5 * time.Minute, MaxObjectBytes: 1 << 20, IgnoreQuery: []string{"trace"}, AllowedStatuses: []int{200, 203}, Enabled: true}, model.DefaultPolicy()} {
		_ = r.Upsert(p)
	}
	return r
}
func Origin() *origin.Simulator { return origin.NewSimulator(2*time.Millisecond, 0) }
func Requests() []model.Request {
	return []model.Request{{Method: "GET", Scheme: "https", Host: "demo.local", Path: "/assets/app.js", Headers: map[string]string{"Accept-Encoding": "gzip"}}, {Method: "GET", Scheme: "https", Host: "demo.local", Path: "/api/catalog", Query: map[string][]string{"page": {"1"}, "trace": {"abc"}}}, {Method: "GET", Scheme: "https", Host: "demo.local", Path: "/status"}}
}
func DemoOrigin() origin.Fetcher {
	return origin.Func(func(ctx context.Context, r model.Request) (model.Response, error) {
		select {
		case <-ctx.Done():
			return model.Response{}, ctx.Err()
		default:
		}
		body, _ := json.Marshal(map[string]any{"path": r.Path, "generated_at": "sample", "items": []string{"alpha", "beta"}})
		return model.Response{Status: 200, Headers: map[string]string{"Content-Type": "application/json", "Cache-Control": "public, max-age=60", "Cache-Tag": fmt.Sprintf("path:%s sample", r.Path)}, Body: body}, nil
	})
}
