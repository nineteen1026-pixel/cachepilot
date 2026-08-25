package policy

import (
	"errors"
	"reflect"
	"sort"
	"strings"
	"sync"
	"time"

	"cachepilot/internal/model"
)

var ErrInvalid = errors.New("policy: invalid route policy")

type Registry struct {
	mu       sync.RWMutex
	policies map[string]model.RoutePolicy
	versions map[string]uint64
}

func New() *Registry {
	return &Registry{policies: make(map[string]model.RoutePolicy), versions: make(map[string]uint64)}
}

func Validate(p model.RoutePolicy) error {
	if strings.TrimSpace(p.ID) == "" || !strings.HasPrefix(p.PathPrefix, "/") {
		return ErrInvalid
	}
	if p.TTL <= 0 || p.TTL > 24*time.Hour {
		return ErrInvalid
	}
	if p.StaleFor < 0 || p.StaleFor > 7*24*time.Hour {
		return ErrInvalid
	}
	if p.MaxObjectBytes < 1 || p.MaxObjectBytes > 100<<20 {
		return ErrInvalid
	}
	if len(p.AllowedStatuses) == 0 {
		return ErrInvalid
	}
	for _, status := range p.AllowedStatuses {
		if status < 100 || status > 599 {
			return ErrInvalid
		}
	}
	return nil
}

func (r *Registry) Upsert(p model.RoutePolicy) error {
	if err := Validate(p); err != nil {
		return err
	}
	r.mu.Lock()
	if current, ok := r.policies[p.ID]; !ok || !reflect.DeepEqual(current, p) {
		r.versions[p.ID]++
	}
	r.policies[p.ID] = p.Clone()
	r.mu.Unlock()
	return nil
}

func (r *Registry) Remove(id string) bool {
	r.mu.Lock()
	_, ok := r.policies[id]
	delete(r.policies, id)
	if ok {
		r.versions[id]++
	}
	r.mu.Unlock()
	return ok
}

func (r *Registry) Version(id string) uint64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.versions[id]
}

func (r *Registry) Get(id string) (model.RoutePolicy, bool) {
	r.mu.RLock()
	p, ok := r.policies[id]
	r.mu.RUnlock()
	return p.Clone(), ok
}

func (r *Registry) List() []model.RoutePolicy {
	r.mu.RLock()
	out := make([]model.RoutePolicy, 0, len(r.policies))
	for _, p := range r.policies {
		out = append(out, p.Clone())
	}
	r.mu.RUnlock()
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (r *Registry) Match(path string) (model.RoutePolicy, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var selected model.RoutePolicy
	found := false
	for _, p := range r.policies {
		if !p.Enabled || !strings.HasPrefix(path, p.PathPrefix) {
			continue
		}
		if !found || len(p.PathPrefix) > len(selected.PathPrefix) || (len(p.PathPrefix) == len(selected.PathPrefix) && p.ID < selected.ID) {
			selected, found = p, true
		}
	}
	return selected.Clone(), found
}
