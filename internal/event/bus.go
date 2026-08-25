package event

import (
	"cachepilot/internal/clock"
	"errors"
	"sort"
	"sync"
	"time"
)

type Kind string

const (
	RequestHit   Kind = "request.hit"
	RequestMiss  Kind = "request.miss"
	RequestStale Kind = "request.stale"
	EntryStored  Kind = "entry.stored"
	EntryEvicted Kind = "entry.evicted"
	TagPurged    Kind = "tag.purged"
	OriginFailed Kind = "origin.failed"
)

type Event struct {
	Sequence uint64            `json:"sequence"`
	Kind     Kind              `json:"kind"`
	At       time.Time         `json:"at"`
	Key      string            `json:"key,omitempty"`
	Fields   map[string]string `json:"fields,omitempty"`
}

func (e Event) Clone() Event {
	out := e
	if e.Fields != nil {
		out.Fields = make(map[string]string, len(e.Fields))
		for k, v := range e.Fields {
			out.Fields[k] = v
		}
	}
	return out
}

type subscriber struct {
	id      string
	channel chan Event
	dropped uint64
}
type Bus struct {
	mu                           sync.Mutex
	clock                        clock.Clock
	buffer                       int
	sequence, published, dropped uint64
	subscribers                  map[string]*subscriber
}

func New(c clock.Clock, buffer int) *Bus {
	if c == nil {
		c = clock.System()
	}
	if buffer < 1 {
		buffer = 1
	}
	return &Bus{clock: c, buffer: buffer, subscribers: make(map[string]*subscriber)}
}
func (b *Bus) Subscribe(id string) (<-chan Event, error) {
	if id == "" {
		return nil, errors.New("event: id required")
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.subscribers[id] != nil {
		return nil, errors.New("event: subscriber exists")
	}
	s := &subscriber{id: id, channel: make(chan Event, b.buffer)}
	b.subscribers[id] = s
	return s.channel, nil
}
func (b *Bus) Unsubscribe(id string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	s := b.subscribers[id]
	if s == nil {
		return false
	}
	delete(b.subscribers, id)
	close(s.channel)
	return true
}
func (b *Bus) Publish(e Event) Event {
	b.mu.Lock()
	b.sequence++
	e.Sequence = b.sequence
	if e.At.IsZero() {
		e.At = b.clock.Now()
	}
	b.published++
	for _, s := range b.subscribers {
		select {
		case s.channel <- e.Clone():
		default:
			s.dropped++
			b.dropped++
		}
	}
	b.mu.Unlock()
	return e
}

type SubscriberStats struct {
	ID      string `json:"id"`
	Pending int    `json:"pending"`
	Dropped uint64 `json:"dropped"`
}
type Stats struct {
	Sequence    uint64            `json:"sequence"`
	Published   uint64            `json:"published"`
	Dropped     uint64            `json:"dropped"`
	Subscribers []SubscriberStats `json:"subscribers"`
}

func (b *Bus) Stats() Stats {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := Stats{Sequence: b.sequence, Published: b.published, Dropped: b.dropped}
	for _, s := range b.subscribers {
		out.Subscribers = append(out.Subscribers, SubscriberStats{s.id, len(s.channel), s.dropped})
	}
	sort.Slice(out.Subscribers, func(i, j int) bool { return out.Subscribers[i].ID < out.Subscribers[j].ID })
	return out
}
