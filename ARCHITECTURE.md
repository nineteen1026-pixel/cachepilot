# Cachepilot architecture

## Purpose

Cachepilot is an embeddable HTTP response cache and operations service. It is
designed for API gateways and internal edge services that need deterministic
cache keys, route-specific freshness policy, bounded memory use, request
coalescing, and explicit invalidation without an external cache dependency.

## Request flow

1. `policy.Registry` chooses the longest enabled path prefix.
2. `key.Builder` normalizes method, scheme, host, path, query parameters, and
   configured `VaryHeaders` into one stable key.
3. `store.Store` reads a deep copy from its FNV-sharded maps and updates LRU
   access state.
4. Fresh entries return a hit. Entries inside `StaleFor` return a stale hit.
   Expired entries are removed before an origin request.
5. `coalesce.Group` makes concurrent misses for the same key share one origin
   operation.
6. The origin circuit breaker rejects traffic after repeated failures.
7. `admission.Evaluate` enforces method, status, size, `Cache-Control`, and
   `Vary` rules before storage.
8. `eviction.LRU` bounds memory; `tags.Index` supports multi-object purge.
9. Metrics, events, logs, snapshots, the JSON API, and the embedded operator
   console expose the engine's state.

## Package ownership

| Package | Responsibility |
| --- | --- |
| `model`, `entry` | Requests, responses, policies, cached entries and states |
| `key`, `policy` | Canonical identity and route matching |
| `store`, `eviction`, `tags` | Sharded storage, capacity and invalidation |
| `admission`, `coalesce`, `breaker`, `origin` | Miss-path safety and origin control |
| `engine` | End-to-end cache decision flow |
| `snapshot` | Versioned portable state |
| `httpapi`, `webui`, `server` | Operations API, UI and process lifecycle |

## Concurrency model

Every mutable component owns its synchronization. Store shards have separate
locks; eviction and tag indexes coordinate through the store's write path.
Callers receive cloned requests, responses, policies, entries, and snapshots.
Only requests for the same canonical key contend in the coalescing group.
