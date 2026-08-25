package eviction

import (
	"container/list"
	"sync"
)

type node struct {
	key  string
	size int64
}

type LRU struct {
	mu        sync.Mutex
	maxBytes  int64
	usedBytes int64
	items     map[string]*list.Element
	order     *list.List
	evictions uint64
}

func New(maxBytes int64) *LRU {
	if maxBytes < 1 {
		maxBytes = 1
	}
	return &LRU{maxBytes: maxBytes, items: make(map[string]*list.Element), order: list.New()}
}

func (l *LRU) Record(key string, size int64) []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if current := l.items[key]; current != nil {
		l.usedBytes -= current.Value.(node).size
		current.Value = node{key: key, size: size}
		l.usedBytes += size
		l.order.MoveToBack(current)
	} else {
		l.items[key] = l.order.PushBack(node{key: key, size: size})
		l.usedBytes += size
	}
	var evicted []string
	for l.usedBytes > l.maxBytes && l.order.Len() > 0 {
		front := l.order.Front()
		item := front.Value.(node)
		delete(l.items, item.key)
		l.order.Remove(front)
		l.usedBytes -= item.size
		l.evictions++
		evicted = append(evicted, item.key)
	}
	return evicted
}

func (l *LRU) Touch(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	item := l.items[key]
	if item == nil {
		return false
	}
	l.order.MoveToBack(item)
	return true
}
func (l *LRU) Remove(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	item := l.items[key]
	if item == nil {
		return false
	}
	l.usedBytes -= item.Value.(node).size
	delete(l.items, key)
	l.order.Remove(item)
	return true
}

type Stats struct {
	MaxBytes  int64  `json:"max_bytes"`
	UsedBytes int64  `json:"used_bytes"`
	Items     int    `json:"items"`
	Evictions uint64 `json:"evictions"`
}

func (l *LRU) Stats() Stats {
	l.mu.Lock()
	defer l.mu.Unlock()
	return Stats{l.maxBytes, l.usedBytes, len(l.items), l.evictions}
}
