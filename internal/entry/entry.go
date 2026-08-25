package entry

import (
	"sort"
	"time"

	"cachepilot/internal/model"
)

type State string

const (
	Fresh   State = "fresh"
	Stale   State = "stale"
	Expired State = "expired"
)

type Entry struct {
	Key           string         `json:"key"`
	Hash          string         `json:"hash"`
	PolicyID      string         `json:"policy_id"`
	PolicyVersion uint64         `json:"policy_version,omitempty"`
	Response      model.Response `json:"response"`
	Tags          []string       `json:"tags,omitempty"`
	StoredAt      time.Time      `json:"stored_at"`
	ExpiresAt     time.Time      `json:"expires_at"`
	StaleUntil    time.Time      `json:"stale_until"`
	Hits          uint64         `json:"hits"`
	LastAccess    time.Time      `json:"last_access"`
}

func New(key, hash, policyID string, response model.Response, tags []string, now time.Time, ttl, staleFor time.Duration) Entry {
	cleanTags := normalizeTags(tags)
	return Entry{Key: key, Hash: hash, PolicyID: policyID, Response: response.Clone(), Tags: cleanTags, StoredAt: now, ExpiresAt: now.Add(ttl), StaleUntil: now.Add(ttl + staleFor), LastAccess: now}
}

func (e Entry) Clone() Entry {
	out := e
	out.Response = e.Response.Clone()
	out.Tags = append([]string(nil), e.Tags...)
	return out
}
func (e Entry) State(now time.Time) State {
	if now.Before(e.ExpiresAt) {
		return Fresh
	}
	if now.Before(e.StaleUntil) {
		return Stale
	}
	return Expired
}
func (e Entry) Age(now time.Time) time.Duration {
	age := now.Sub(e.StoredAt)
	if age < 0 {
		return 0
	}
	return age
}
func (e Entry) Size() int64 {
	size := e.Response.Size() + int64(len(e.Key)+len(e.Hash)+len(e.PolicyID))
	for _, tag := range e.Tags {
		size += int64(len(tag))
	}
	return size
}
func (e Entry) HasTag(tag string) bool {
	i := sort.SearchStrings(e.Tags, tag)
	return i < len(e.Tags) && e.Tags[i] == tag
}

func normalizeTags(values []string) []string {
	set := make(map[string]bool)
	for _, value := range values {
		if value != "" {
			set[value] = true
		}
	}
	out := make([]string, 0, len(set))
	for value := range set {
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}
