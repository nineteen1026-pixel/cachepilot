package store

import (
	"cachepilot/internal/entry"
	"cachepilot/internal/eviction"
	"cachepilot/internal/tags"
	"hash/fnv"
	"sort"
	"sync"
	"time"
)

type shard struct {
	mu      sync.RWMutex
	entries map[string]entry.Entry
}
type Store struct {
	shards        []shard
	lru           *eviction.LRU
	tags          *tags.Index
	mu            sync.Mutex
	puts, deletes uint64
}

func New(shardCount int, maxBytes int64) *Store {
	if shardCount < 1 {
		shardCount = 1
	}
	s := &Store{shards: make([]shard, shardCount), lru: eviction.New(maxBytes), tags: tags.New()}
	for i := range s.shards {
		s.shards[i].entries = make(map[string]entry.Entry)
	}
	return s
}
func (s *Store) shard(key string) *shard {
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	return &s.shards[int(h.Sum32())%len(s.shards)]
}
func (s *Store) Get(key string, now time.Time) (entry.Entry, bool) {
	part := s.shard(key)
	part.mu.Lock()
	e, ok := part.entries[key]
	if ok {
		e.Hits++
		e.LastAccess = now
		part.entries[key] = e
	}
	part.mu.Unlock()
	if ok {
		s.lru.Touch(key)
	}
	return e.Clone(), ok
}
func (s *Store) Peek(key string) (entry.Entry, bool) {
	part := s.shard(key)
	part.mu.RLock()
	e, ok := part.entries[key]
	part.mu.RUnlock()
	return e.Clone(), ok
}
func (s *Store) Put(e entry.Entry) []string {
	part := s.shard(e.Key)
	part.mu.Lock()
	part.entries[e.Key] = e.Clone()
	part.mu.Unlock()
	s.tags.Set(e.Key, e.Tags)
	evicted := s.lru.Record(e.Key, e.Size())
	for _, key := range evicted {
		s.deleteEntry(key, false)
	}
	s.mu.Lock()
	s.puts++
	s.mu.Unlock()
	return evicted
}
func (s *Store) Delete(key string) bool { return s.deleteEntry(key, true) }
func (s *Store) deleteEntry(key string, updateLRU bool) bool {
	part := s.shard(key)
	part.mu.Lock()
	_, ok := part.entries[key]
	delete(part.entries, key)
	part.mu.Unlock()
	if !ok {
		return false
	}
	s.tags.Remove(key)
	if updateLRU {
		s.lru.Remove(key)
	}
	s.mu.Lock()
	s.deletes++
	s.mu.Unlock()
	return true
}
func (s *Store) PurgeTag(tag string) int {
	keys := s.tags.Keys(tag)
	removed := 0
	for _, key := range keys {
		if s.Delete(key) {
			removed++
		}
	}
	return removed
}
func (s *Store) List() []entry.Entry {
	var out []entry.Entry
	for i := range s.shards {
		part := &s.shards[i]
		part.mu.RLock()
		for _, e := range part.entries {
			out = append(out, e.Clone())
		}
		part.mu.RUnlock()
	}
	sort.Slice(out, func(i, j int) bool { return out[i].LastAccess.After(out[j].LastAccess) })
	return out
}

type Stats struct {
	Items    int            `json:"items"`
	Puts     uint64         `json:"puts"`
	Deletes  uint64         `json:"deletes"`
	Eviction eviction.Stats `json:"eviction"`
	Tags     int            `json:"tags"`
}

func (s *Store) Stats() Stats {
	s.mu.Lock()
	puts, deletes := s.puts, s.deletes
	s.mu.Unlock()
	return Stats{Items: len(s.List()), Puts: puts, Deletes: deletes, Eviction: s.lru.Stats(), Tags: len(s.tags.Tags())}
}
