package model

import "time"

type RoutePolicy struct {
	ID              string        `json:"id"`
	PathPrefix      string        `json:"path_prefix"`
	TTL             time.Duration `json:"ttl"`
	StaleFor        time.Duration `json:"stale_for"`
	MaxObjectBytes  int64         `json:"max_object_bytes"`
	VaryHeaders     []string      `json:"vary_headers,omitempty"`
	IgnoreQuery     []string      `json:"ignore_query,omitempty"`
	AllowedStatuses []int         `json:"allowed_statuses,omitempty"`
	Enabled         bool          `json:"enabled"`
}

func (p RoutePolicy) Clone() RoutePolicy {
	out := p
	out.VaryHeaders = append([]string(nil), p.VaryHeaders...)
	out.IgnoreQuery = append([]string(nil), p.IgnoreQuery...)
	out.AllowedStatuses = append([]int(nil), p.AllowedStatuses...)
	return out
}

func DefaultPolicy() RoutePolicy {
	return RoutePolicy{ID: "default", PathPrefix: "/", TTL: 30 * time.Second, StaleFor: 2 * time.Minute, MaxObjectBytes: 1 << 20, AllowedStatuses: []int{200, 203, 204}, Enabled: true}
}
