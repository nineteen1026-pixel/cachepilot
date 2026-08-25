package admission

import (
	"strconv"
	"strings"

	"cachepilot/internal/model"
)

type Decision struct {
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason"`
	Size    int64  `json:"size"`
}

func Evaluate(request model.Request, response model.Response, policy model.RoutePolicy) Decision {
	size := response.Size()
	if request.Method != "GET" && request.Method != "HEAD" {
		return Decision{false, "method is not cacheable", size}
	}
	if size > policy.MaxObjectBytes {
		return Decision{false, "object exceeds route size limit", size}
	}
	allowed := false
	for _, status := range policy.AllowedStatuses {
		if response.Status == status {
			allowed = true
			break
		}
	}
	if !allowed {
		return Decision{false, "status is not admitted", size}
	}
	control := header(response.Headers, "Cache-Control")
	if hasDirective(control, "no-store") || hasDirective(control, "private") {
		return Decision{false, "response cache-control forbids storage", size}
	}
	shared := hasDirective(control, "public") || hasDirective(control, "s-maxage")
	if header(request.Headers, "Authorization") != "" && !shared {
		return Decision{false, "authenticated response is not explicitly shared", size}
	}
	if header(response.Headers, "Set-Cookie") != "" && !shared {
		return Decision{false, "cookie response is not explicitly shared", size}
	}
	if vary := header(response.Headers, "Vary"); strings.TrimSpace(vary) == "*" {
		return Decision{false, "vary wildcard cannot be keyed", size}
	}
	if length := header(response.Headers, "Content-Length"); length != "" {
		if parsed, err := strconv.ParseInt(length, 10, 64); err == nil && parsed > policy.MaxObjectBytes {
			return Decision{false, "declared content length exceeds limit", size}
		}
	}
	return Decision{true, "response admitted", size}
}

func Tags(response model.Response) []string {
	value := header(response.Headers, "Cache-Tag")
	if value == "" {
		value = header(response.Headers, "Surrogate-Key")
	}
	fields := strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' })
	out := make([]string, 0, len(fields))
	seen := map[string]bool{}
	for _, field := range fields {
		field = strings.TrimSpace(field)
		if field != "" && !seen[field] {
			seen[field] = true
			out = append(out, field)
		}
	}
	return out
}

func header(headers map[string]string, name string) string {
	for current, value := range headers {
		if strings.EqualFold(current, name) {
			return value
		}
	}
	return ""
}
func hasDirective(value, name string) bool {
	for _, part := range strings.Split(strings.ToLower(value), ",") {
		if strings.TrimSpace(strings.SplitN(part, "=", 2)[0]) == name {
			return true
		}
	}
	return false
}
