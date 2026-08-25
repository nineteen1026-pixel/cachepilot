package logbuf

import (
	"cachepilot/internal/clock"
	"sort"
	"strings"
	"sync"
	"time"
)

type Level string

const (
	Debug Level = "debug"
	Info  Level = "info"
	Warn  Level = "warn"
	Error Level = "error"
)

type Entry struct {
	Sequence uint64            `json:"sequence"`
	At       time.Time         `json:"at"`
	Level    Level             `json:"level"`
	Message  string            `json:"message"`
	Key      string            `json:"key,omitempty"`
	PolicyID string            `json:"policy_id,omitempty"`
	Fields   map[string]string `json:"fields,omitempty"`
}
type Ring struct {
	mu            sync.Mutex
	clock         clock.Clock
	entries       []Entry
	start, count  int
	next, evicted uint64
}

func New(capacity int, c clock.Clock) *Ring {
	if capacity < 1 {
		capacity = 1
	}
	if c == nil {
		c = clock.System()
	}
	return &Ring{clock: c, entries: make([]Entry, capacity)}
}
func (r *Ring) Append(e Entry) Entry {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	e.Sequence = r.next
	if e.At.IsZero() {
		e.At = r.clock.Now()
	}
	e.Fields = copyMap(e.Fields)
	idx := (r.start + r.count) % len(r.entries)
	if r.count == len(r.entries) {
		idx = r.start
		r.start = (r.start + 1) % len(r.entries)
		r.evicted++
	} else {
		r.count++
	}
	r.entries[idx] = e
	return e
}

type Filter struct {
	Minimum  Level
	Contains string
	PolicyID string
}

func (r *Ring) Query(f Filter, limit int) []Entry {
	r.mu.Lock()
	out := make([]Entry, 0, r.count)
	for i := 0; i < r.count; i++ {
		e := r.entries[(r.start+i)%len(r.entries)]
		if rank(e.Level) < rank(f.Minimum) || f.PolicyID != "" && e.PolicyID != f.PolicyID || f.Contains != "" && !strings.Contains(strings.ToLower(e.Message), strings.ToLower(f.Contains)) {
			continue
		}
		e.Fields = copyMap(e.Fields)
		out = append(out, e)
	}
	r.mu.Unlock()
	sort.SliceStable(out, func(i, j int) bool { return out[i].Sequence > out[j].Sequence })
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}
func (r *Ring) Len() int        { r.mu.Lock(); defer r.mu.Unlock(); return r.count }
func (r *Ring) Evicted() uint64 { r.mu.Lock(); defer r.mu.Unlock(); return r.evicted }
func rank(l Level) int {
	switch l {
	case Error:
		return 4
	case Warn:
		return 3
	case Info:
		return 2
	case Debug:
		return 1
	default:
		return 0
	}
}
func copyMap(in map[string]string) map[string]string {
	if in == nil {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
