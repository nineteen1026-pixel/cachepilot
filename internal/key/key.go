package key

import (
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"path"
	"sort"
	"strings"

	"cachepilot/internal/model"
)

type Builder struct {
	includeScheme bool
	includeHost   bool
}

func New(includeScheme, includeHost bool) Builder {
	return Builder{includeScheme: includeScheme, includeHost: includeHost}
}

func (b Builder) Build(request model.Request, policy model.RoutePolicy) string {
	parts := []string{strings.ToUpper(request.Method)}
	if b.includeScheme {
		parts = append(parts, strings.ToLower(request.Scheme))
	}
	if b.includeHost {
		parts = append(parts, normalizeHost(request.Host))
	}
	parts = append(parts, normalizePath(request.Path), normalizeQuery(request.Query, policy.IgnoreQuery))
	vary := append([]string(nil), policy.VaryHeaders...)
	sort.Slice(vary, func(i, j int) bool { return strings.ToLower(vary[i]) < strings.ToLower(vary[j]) })
	for _, name := range vary {
		parts = append(parts, strings.ToLower(name)+"="+header(request.Headers, name))
	}
	return strings.Join(parts, "|")
}

func Hash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:12])
}

func normalizeHost(host string) string {
	host = strings.ToLower(strings.TrimSpace(host))
	if strings.HasSuffix(host, ":80") {
		host = strings.TrimSuffix(host, ":80")
	}
	if strings.HasSuffix(host, ":443") {
		host = strings.TrimSuffix(host, ":443")
	}
	return host
}

func normalizePath(value string) string {
	if value == "" {
		return "/"
	}
	clean := path.Clean("/" + strings.TrimPrefix(value, "/"))
	if strings.HasSuffix(value, "/") && clean != "/" {
		clean += "/"
	}
	return clean
}

func normalizeQuery(values map[string][]string, ignored []string) string {
	ignore := make(map[string]bool, len(ignored))
	for _, name := range ignored {
		ignore[name] = true
	}
	query := make(url.Values)
	for name, list := range values {
		if ignore[name] {
			continue
		}
		copy := append([]string(nil), list...)
		sort.Strings(copy)
		query[name] = copy
	}
	return query.Encode()
}

func header(headers map[string]string, name string) string {
	for current, value := range headers {
		if strings.EqualFold(current, name) {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
