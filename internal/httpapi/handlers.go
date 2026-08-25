package httpapi

import (
	"cachepilot/internal/logbuf"
	"cachepilot/internal/model"
	"cachepilot/internal/policy"
	"cachepilot/internal/snapshot"
	"errors"
	"net/http"
	"time"
)

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, 200, map[string]any{"status": "ok", "time": time.Now().UTC()})
}
func (a *API) overview(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, http.MethodGet) {
		return
	}
	m := a.engine.Metrics().Snapshot()
	hits, misses, stale := int64(0), int64(0), int64(0)
	for _, c := range m.Counters {
		switch c.Name {
		case "hits":
			hits = c.Value
		case "misses":
			misses = c.Value
		case "stale_hits":
			stale = c.Value
		}
	}
	total := hits + misses + stale
	rate := float64(0)
	if total > 0 {
		rate = float64(hits+stale) / float64(total)
	}
	writeJSON(w, 200, map[string]any{"store": a.engine.Store().Stats(), "policies": len(a.engine.Policies().List()), "hit_rate": rate, "hits": hits, "misses": misses, "stale_hits": stale, "coalescing": a.engine.CoalesceStats(), "breaker": a.engine.Breaker(), "events": a.engine.Events().Stats()})
}
func (a *API) fetch(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, http.MethodPost) {
		return
	}
	var request model.Request
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, 400, err)
		return
	}
	result, err := a.engine.Handle(r.Context(), request)
	if err != nil {
		writeError(w, 502, err)
		return
	}
	writeJSON(w, 200, result)
}
func (a *API) policies(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, 200, map[string]any{"items": a.engine.Policies().List()})
	case http.MethodPost:
		var p model.RoutePolicy
		if err := decodeJSON(w, r, &p); err != nil {
			writeError(w, 400, err)
			return
		}
		if err := a.engine.Policies().Upsert(p); err != nil {
			writeError(w, 422, err)
			return
		}
		writeJSON(w, 201, p)
	default:
		writeError(w, 405, errors.New("method not allowed"))
	}
}
func (a *API) policy(w http.ResponseWriter, r *http.Request) {
	id := pathID("/api/policies/", r.URL.Path)
	if id == "" {
		writeError(w, 404, policy.ErrInvalid)
		return
	}
	switch r.Method {
	case http.MethodGet:
		p, ok := a.engine.Policies().Get(id)
		if !ok {
			writeError(w, 404, errors.New("policy not found"))
			return
		}
		writeJSON(w, 200, p)
	case http.MethodPut:
		var p model.RoutePolicy
		if err := decodeJSON(w, r, &p); err != nil {
			writeError(w, 400, err)
			return
		}
		if p.ID != id {
			writeError(w, 400, errors.New("policy id does not match path"))
			return
		}
		if err := a.engine.Policies().Upsert(p); err != nil {
			writeError(w, 422, err)
			return
		}
		writeJSON(w, 200, p)
	case http.MethodDelete:
		if !a.engine.Policies().Remove(id) {
			writeError(w, 404, errors.New("policy not found"))
			return
		}
		w.WriteHeader(204)
	default:
		writeError(w, 405, errors.New("method not allowed"))
	}
}
func (a *API) entries(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, http.MethodGet) {
		return
	}
	items := a.engine.Store().List()
	max := limit(r, 100, 500)
	if len(items) > max {
		items = items[:max]
	}
	writeJSON(w, 200, map[string]any{"items": items, "count": len(items)})
}
func (a *API) purgeTag(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, http.MethodDelete, http.MethodPost) {
		return
	}
	tag := pathID("/api/purge/tag/", r.URL.Path)
	if tag == "" {
		writeError(w, 400, errors.New("tag required"))
		return
	}
	writeJSON(w, 200, map[string]any{"tag": tag, "purged": a.engine.PurgeTag(tag)})
}
func (a *API) metrics(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, 200, a.engine.Metrics().Snapshot())
}
func (a *API) logs(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, http.MethodGet) {
		return
	}
	items := a.engine.Logs().Query(logbuf.Filter{Minimum: logbuf.Level(r.URL.Query().Get("level")), Contains: r.URL.Query().Get("q"), PolicyID: r.URL.Query().Get("policy_id")}, limit(r, 100, 500))
	writeJSON(w, 200, map[string]any{"items": items, "count": len(items), "evicted": a.engine.Logs().Evicted()})
}
func (a *API) snapshot(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		data, err := snapshot.EncodeIndent(a.engine.Export())
		if err != nil {
			writeError(w, 500, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Disposition", "attachment; filename=cachepilot.snapshot.json")
		w.WriteHeader(200)
		_, _ = w.Write(data)
	case http.MethodPost:
		var s snapshot.Snapshot
		if err := decodeJSON(w, r, &s); err != nil {
			writeError(w, 400, err)
			return
		}
		if err := a.engine.Import(s); err != nil {
			writeError(w, 422, err)
			return
		}
		writeJSON(w, 200, map[string]any{"policies": len(s.Policies), "entries": len(s.Entries)})
	default:
		writeError(w, 405, errors.New("method not allowed"))
	}
}
