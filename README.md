# cachepilot

Cachepilot is a pure-Go HTTP response cache engine with a JSON operations API
and embedded web console. It provides canonical cache keys, longest-prefix
route policies, TTL and stale windows, bounded LRU capacity, cache admission,
tag invalidation, request coalescing, origin circuit breaking, metrics, logs,
and versioned snapshots.

## Run

```bash
go run ./cmd/cachepilot -once
go run ./cmd/cachepilot
```

The server listens on `http://127.0.0.1:8091/` by default. The startup sample
warms three routes and repeats them to produce visible cache hits.

## API

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/api/overview` | Hit rate, capacity, breaker and coalescing state |
| `POST` | `/api/fetch` | Execute a modeled cache request |
| `GET, POST` | `/api/policies` | List or create route policies |
| `GET, PUT, DELETE` | `/api/policies/{id}` | Manage one policy |
| `GET` | `/api/entries` | Inspect recent cached objects |
| `POST, DELETE` | `/api/purge/tag/{tag}` | Purge every object with a tag |
| `GET` | `/api/metrics`, `/api/logs` | Observability |
| `GET, POST` | `/api/snapshot` | Export or restore portable state |

## Verify

```bash
gofmt -w .
go build ./...
go vet ./...
go test ./...
go test -race ./...
```
