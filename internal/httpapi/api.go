package httpapi

import (
	"cachepilot/internal/engine"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

type API struct{ engine *engine.Engine }

func New(e *engine.Engine) (*API, error) {
	if e == nil {
		return nil, errors.New("httpapi: engine required")
	}
	return &API{engine: e}, nil
}
func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", a.health)
	mux.HandleFunc("/api/overview", a.overview)
	mux.HandleFunc("/api/fetch", a.fetch)
	mux.HandleFunc("/api/policies", a.policies)
	mux.HandleFunc("/api/policies/", a.policy)
	mux.HandleFunc("/api/entries", a.entries)
	mux.HandleFunc("/api/purge/tag/", a.purgeTag)
	mux.HandleFunc("/api/metrics", a.metrics)
	mux.HandleFunc("/api/logs", a.logs)
	mux.HandleFunc("/api/snapshot", a.snapshot)
	return headers(mux)
}
func headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]any{"error": err.Error(), "status": status})
}
func decodeJSON(w http.ResponseWriter, r *http.Request, value any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20))
	decoder.DisallowUnknownFields()
	return decoder.Decode(value)
}
func method(w http.ResponseWriter, r *http.Request, allowed ...string) bool {
	for _, value := range allowed {
		if r.Method == value {
			return true
		}
	}
	writeError(w, http.StatusMethodNotAllowed, errors.New("method not allowed"))
	return false
}
func pathID(prefix, path string) string { return strings.Trim(strings.TrimPrefix(path, prefix), "/") }
func limit(r *http.Request, fallback, max int) int {
	value, err := strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil || value < 1 {
		return fallback
	}
	if value > max {
		return max
	}
	return value
}
