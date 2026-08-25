package tags

import (
	"sort"
	"sync"
)

type Index struct {
	mu    sync.RWMutex
	byTag map[string]map[string]struct{}
	byKey map[string][]string
}

func New() *Index {
	return &Index{byTag: make(map[string]map[string]struct{}), byKey: make(map[string][]string)}
}

func (i *Index) Set(key string, tags []string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.removeLocked(key)
	unique := make(map[string]bool)
	for _, tag := range tags {
		if tag != "" {
			unique[tag] = true
		}
	}
	list := make([]string, 0, len(unique))
	for tag := range unique {
		list = append(list, tag)
		if i.byTag[tag] == nil {
			i.byTag[tag] = make(map[string]struct{})
		}
		i.byTag[tag][key] = struct{}{}
	}
	sort.Strings(list)
	i.byKey[key] = list
}

func (i *Index) Remove(key string) { i.mu.Lock(); i.removeLocked(key); i.mu.Unlock() }
func (i *Index) removeLocked(key string) {
	for _, tag := range i.byKey[key] {
		delete(i.byTag[tag], key)
		if len(i.byTag[tag]) == 0 {
			delete(i.byTag, tag)
		}
	}
	delete(i.byKey, key)
}

func (i *Index) Keys(tag string) []string {
	i.mu.RLock()
	out := make([]string, 0, len(i.byTag[tag]))
	for key := range i.byTag[tag] {
		out = append(out, key)
	}
	i.mu.RUnlock()
	sort.Strings(out)
	return out
}
func (i *Index) Tags() []string {
	i.mu.RLock()
	out := make([]string, 0, len(i.byTag))
	for tag := range i.byTag {
		out = append(out, tag)
	}
	i.mu.RUnlock()
	sort.Strings(out)
	return out
}
