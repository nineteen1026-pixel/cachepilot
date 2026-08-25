package cachepilot

import "embed"

//go:embed web
var WebFS embed.FS

const WebRoot = "web"
