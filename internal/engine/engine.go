package engine

import (
	"cachepilot/internal/admission"
	"cachepilot/internal/breaker"
	"cachepilot/internal/clock"
	"cachepilot/internal/coalesce"
	"cachepilot/internal/entry"
	"cachepilot/internal/event"
	"cachepilot/internal/key"
	"cachepilot/internal/logbuf"
	"cachepilot/internal/metrics"
	"cachepilot/internal/model"
	"cachepilot/internal/origin"
	"cachepilot/internal/policy"
	"cachepilot/internal/snapshot"
	"cachepilot/internal/store"
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Options struct {
	Clock    clock.Clock
	Policies *policy.Registry
	Store    *store.Store
	Origin   origin.Fetcher
	Metrics  *metrics.Registry
	Events   *event.Bus
	Logs     *logbuf.Ring
	Breaker  breaker.Config
}
type fetchResult struct {
	response model.Response
	stored   bool
	expires  time.Time
}
type Engine struct {
	clock      clock.Clock
	policies   *policy.Registry
	store      *store.Store
	origin     origin.Fetcher
	metrics    *metrics.Registry
	events     *event.Bus
	logs       *logbuf.Ring
	group      *coalesce.Group[fetchResult]
	breaker    *breaker.Breaker
	breakerCfg breaker.Config
	breakerMu  sync.Mutex
	breakers   map[string]*breaker.Breaker
	keys       key.Builder
	varyMu     sync.RWMutex
	vary       map[string]learnedVary
	purgeMu    sync.Mutex
	purgeSeq   uint64
	tagEpoch   map[string]uint64
}

type learnedVary struct {
	version uint64
	headers []string
}

func New(o Options) (*Engine, error) {
	if o.Origin == nil {
		return nil, errors.New("engine: origin fetcher required")
	}
	if o.Clock == nil {
		o.Clock = clock.System()
	}
	if o.Policies == nil {
		o.Policies = policy.New()
	}
	if o.Store == nil {
		o.Store = store.New(16, 64<<20)
	}
	if o.Metrics == nil {
		o.Metrics = metrics.New()
	}
	if o.Events == nil {
		o.Events = event.New(o.Clock, 64)
	}
	if o.Logs == nil {
		o.Logs = logbuf.New(1000, o.Clock)
	}
	defaultBreaker := breaker.New(o.Breaker, o.Clock)
	return &Engine{clock: o.Clock, policies: o.Policies, store: o.Store, origin: o.Origin, metrics: o.Metrics, events: o.Events, logs: o.Logs, group: coalesce.New[fetchResult](), breaker: defaultBreaker, breakerCfg: o.Breaker, breakers: make(map[string]*breaker.Breaker), keys: key.New(true, true), vary: make(map[string]learnedVary), tagEpoch: make(map[string]uint64)}, nil
}

func (e *Engine) Handle(ctx context.Context, request model.Request) (model.Result, error) {
	start := e.clock.Now()
	policyValue, ok := e.policies.Match(request.Path)
	if !ok {
		response, err := e.origin.Fetch(ctx, request)
		e.observe("bypass", start)
		return model.Result{Status: model.StatusBypass, Response: response}, err
	}
	policyVersion := e.policies.Version(policyValue.ID)
	policyValue = e.effectivePolicy(policyValue, policyVersion)
	cacheKey := e.keys.Build(request, policyValue)
	hash := key.Hash(cacheKey)
	now := e.clock.Now()
	if existing, found := e.store.Get(cacheKey, now); found {
		if existing.PolicyVersion != policyVersion {
			e.store.Delete(cacheKey)
		} else {
			switch existing.State(now) {
			case entry.Fresh:
				e.hit(event.RequestHit, "hits", cacheKey, policyValue.ID)
				e.observe("hit", start)
				return model.Result{Key: hash, Status: model.StatusHit, Response: existing.Response.Clone(), Age: existing.Age(now), ExpiresAt: existing.ExpiresAt}, nil
			case entry.Stale:
				e.hit(event.RequestStale, "stale_hits", cacheKey, policyValue.ID)
				e.observe("stale", start)
				return model.Result{Key: hash, Status: model.StatusStale, Response: existing.Response.Clone(), Age: existing.Age(now), ExpiresAt: existing.ExpiresAt}, nil
			case entry.Expired:
				e.store.Delete(cacheKey)
			}
		}
	}
	e.events.Publish(event.Event{Kind: event.RequestMiss, Key: cacheKey, Fields: map[string]string{"policy": policyValue.ID}})
	_ = e.metrics.Add("misses", 1)
	value, err, shared := e.group.Do(ctx, cacheKey, func(sharedCtx context.Context) (fetchResult, error) {
		return e.fetchAndStore(sharedCtx, request, policyValue, policyVersion, cacheKey, hash)
	})
	if err != nil {
		e.observe("error", start)
		return model.Result{Key: hash, Status: model.StatusMiss, Shared: shared}, err
	}
	e.observe("miss", start)
	return model.Result{Key: hash, Status: model.StatusMiss, Response: value.response.Clone(), ExpiresAt: value.expires, Shared: shared}, nil
}

func (e *Engine) fetchAndStore(ctx context.Context, request model.Request, p model.RoutePolicy, policyVersion uint64, cacheKey, hash string) (fetchResult, error) {
	purgeStart := startedPurgeSequence(e)
	cb := e.breakerFor(request.Host)
	if err := cb.Allow(); err != nil {
		return fetchResult{}, err
	}
	started := e.clock.Now()
	response, err := e.origin.Fetch(ctx, request)
	duration := e.clock.Now().Sub(started)
	_ = e.metrics.Observe("origin_latency_ms", float64(duration)/float64(time.Millisecond))
	if err != nil {
		if !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
			cb.Failure()
		}
		e.events.Publish(event.Event{Kind: event.OriginFailed, Key: cacheKey})
		e.logs.Append(logbuf.Entry{Level: logbuf.Error, Message: "origin fetch failed", Key: cacheKey, PolicyID: p.ID, Fields: map[string]string{"error": err.Error()}})
		_ = e.metrics.Add("origin_failures", 1)
		return fetchResult{}, err
	}
	cb.Success()
	vary := responseVary(response)
	if len(vary) > 0 && !(len(vary) == 1 && vary[0] == "*") {
		e.learnVary(p.ID, policyVersion, vary)
		p = e.effectivePolicy(p, policyVersion)
		cacheKey = e.keys.Build(request, p)
		hash = key.Hash(cacheKey)
	}
	decision := admission.Evaluate(request, response, p)
	result := fetchResult{response: response.Clone()}
	if !decision.Allowed {
		e.logs.Append(logbuf.Entry{Level: logbuf.Info, Message: "origin response bypassed storage", Key: cacheKey, PolicyID: p.ID, Fields: map[string]string{"reason": decision.Reason}})
		_ = e.metrics.Add("admission_rejected", 1)
		return result, nil
	}
	now := e.clock.Now()
	cached := entry.New(cacheKey, hash, p.ID, response, admission.Tags(response), now, p.TTL, p.StaleFor)
	cached.PolicyVersion = policyVersion
	if e.purgedSince(purgeStart, cached.Tags) {
		return result, nil
	}
	evicted := e.store.Put(cached)
	for _, removed := range evicted {
		e.events.Publish(event.Event{Kind: event.EntryEvicted, Key: removed})
	}
	result.stored = true
	result.expires = cached.ExpiresAt
	e.events.Publish(event.Event{Kind: event.EntryStored, Key: cacheKey, Fields: map[string]string{"bytes": strconv.FormatInt(cached.Size(), 10)}})
	e.logs.Append(logbuf.Entry{Level: logbuf.Info, Message: "response stored", Key: cacheKey, PolicyID: p.ID})
	_ = e.metrics.Add("stores", 1)
	_ = e.metrics.Add("evictions", int64(len(evicted)))
	return result, nil
}
func (e *Engine) PurgeTag(tag string) int {
	e.purgeMu.Lock()
	e.purgeSeq++
	e.tagEpoch[tag] = e.purgeSeq
	e.purgeMu.Unlock()
	count := e.store.PurgeTag(tag)
	e.events.Publish(event.Event{Kind: event.TagPurged, Fields: map[string]string{"tag": tag, "count": strconv.Itoa(count)}})
	e.logs.Append(logbuf.Entry{Level: logbuf.Info, Message: "tag purged", Fields: map[string]string{"tag": tag, "count": strconv.Itoa(count)}})
	_ = e.metrics.Add("purged_entries", int64(count))
	return count
}
func (e *Engine) PurgeKey(cacheKey string) bool {
	removed := e.store.Delete(cacheKey)
	if removed {
		_ = e.metrics.Add("purged_entries", 1)
	}
	return removed
}
func (e *Engine) Export() snapshot.Snapshot {
	return snapshot.Snapshot{Version: snapshot.Version, CreatedAt: e.clock.Now(), Policies: e.policies.List(), Entries: e.store.List()}
}
func (e *Engine) Import(s snapshot.Snapshot) error {
	if err := snapshot.Validate(s); err != nil {
		return err
	}
	// Validate the complete input before the first mutation so failures are atomic.
	for _, p := range s.Policies {
		if err := policy.Validate(p); err != nil {
			return fmt.Errorf("engine: import policy %s: %w", p.ID, err)
		}
	}
	for _, p := range s.Policies {
		_ = e.policies.Upsert(p)
	}
	for _, item := range s.Entries {
		if item.State(e.clock.Now()) != entry.Expired {
			e.store.Put(item)
		}
	}
	return nil
}
func (e *Engine) hit(kind event.Kind, counter, cacheKey, policyID string) {
	e.events.Publish(event.Event{Kind: kind, Key: cacheKey})
	e.logs.Append(logbuf.Entry{Level: logbuf.Debug, Message: string(kind), Key: cacheKey, PolicyID: policyID})
	_ = e.metrics.Add(counter, 1)
}
func (e *Engine) observe(status string, start time.Time) {
	elapsed := e.clock.Now().Sub(start)
	if elapsed < 0 {
		elapsed = 0
	}
	_ = e.metrics.Observe("request_duration_ms", float64(elapsed)/float64(time.Millisecond))
	_ = e.metrics.Add("requests_"+status, 1)
}
func (e *Engine) Policies() *policy.Registry    { return e.policies }
func (e *Engine) Store() *store.Store           { return e.store }
func (e *Engine) Metrics() *metrics.Registry    { return e.metrics }
func (e *Engine) Events() *event.Bus            { return e.events }
func (e *Engine) Logs() *logbuf.Ring            { return e.logs }
func (e *Engine) CoalesceStats() coalesce.Stats { return e.group.Stats() }
func (e *Engine) Breaker() breaker.Snapshot     { return e.breaker.Snapshot() }

func (e *Engine) breakerFor(host string) *breaker.Breaker {
	e.breakerMu.Lock()
	defer e.breakerMu.Unlock()
	if e.breakers[host] == nil {
		e.breakers[host] = breaker.New(e.breakerCfg, e.clock)
		if len(e.breakers) == 1 {
			e.breaker = e.breakers[host]
		}
	}
	return e.breakers[host]
}

func (e *Engine) effectivePolicy(p model.RoutePolicy, version uint64) model.RoutePolicy {
	e.varyMu.RLock()
	learned := e.vary[p.ID]
	e.varyMu.RUnlock()
	if learned.version == version {
		p.VaryHeaders = mergeHeaders(p.VaryHeaders, learned.headers)
	}
	return p
}

func (e *Engine) learnVary(policyID string, version uint64, headers []string) {
	e.varyMu.Lock()
	current := e.vary[policyID]
	if current.version != version {
		current = learnedVary{version: version}
	}
	current.headers = mergeHeaders(current.headers, headers)
	e.vary[policyID] = current
	e.varyMu.Unlock()
}

func responseVary(response model.Response) []string {
	for name, value := range response.Headers {
		if strings.EqualFold(name, "Vary") {
			parts := strings.Split(value, ",")
			out := make([]string, 0, len(parts))
			for _, part := range parts {
				if value := strings.TrimSpace(part); value != "" {
					out = append(out, value)
				}
			}
			return out
		}
	}
	return nil
}

func mergeHeaders(left, right []string) []string {
	seen := make(map[string]string, len(left)+len(right))
	for _, value := range append(append([]string(nil), left...), right...) {
		key := strings.ToLower(strings.TrimSpace(value))
		if key != "" {
			seen[key] = strings.TrimSpace(value)
		}
	}
	out := make([]string, 0, len(seen))
	for _, value := range seen {
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

func startedPurgeSequence(e *Engine) uint64 {
	e.purgeMu.Lock()
	defer e.purgeMu.Unlock()
	return e.purgeSeq
}

func (e *Engine) purgedSince(start uint64, tags []string) bool {
	e.purgeMu.Lock()
	defer e.purgeMu.Unlock()
	for _, tag := range tags {
		if e.tagEpoch[tag] > start {
			return true
		}
	}
	return false
}
