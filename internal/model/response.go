package model

import "time"

type Response struct {
	Status  int               `json:"status"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    []byte            `json:"body"`
}

func (r Response) Clone() Response {
	out := r
	out.Headers = cloneStringMap(r.Headers)
	out.Body = append([]byte(nil), r.Body...)
	return out
}

func (r Response) Size() int64 {
	size := int64(len(r.Body))
	for name, value := range r.Headers {
		size += int64(len(name) + len(value) + 4)
	}
	return size
}

type CacheStatus string

const (
	StatusHit    CacheStatus = "hit"
	StatusStale  CacheStatus = "stale"
	StatusMiss   CacheStatus = "miss"
	StatusBypass CacheStatus = "bypass"
)

type Result struct {
	Key       string        `json:"key"`
	Status    CacheStatus   `json:"cache_status"`
	Response  Response      `json:"response"`
	Age       time.Duration `json:"age"`
	ExpiresAt time.Time     `json:"expires_at,omitempty"`
	Shared    bool          `json:"shared_origin_request"`
}
