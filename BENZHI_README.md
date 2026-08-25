基于 Go 实现的 HTTP 缓存策略 Web 项目，一款后端基础设施服务，负责缓存键规范化、容量淘汰、请求合并、标签失效与源站保护。

# BENZHI_README - cachepilot

`cachepilot` is a pure-Go HTTP response cache and operations service. It
includes route policies, deterministic cache keys, stale windows, bounded LRU
storage, cache tags, request coalescing, circuit breaking, a JSON API, and an
embedded operator console. The project has no third-party dependencies.

## Local validation

```bash
export GOTOOLCHAIN=local
go build ./...
go test ./...
go run ./cmd/cachepilot -once
```

## Multi-architecture container validation

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh benzhi-cachepilot linux/arm64
./build_benzhi_docker.sh benzhi-cachepilot linux/amd64
```

The script validates each image with `GOPROXY=off`. `CONTAINER_OK` confirms
that the complete Go toolchain can build and test the project after container
startup without network access.
