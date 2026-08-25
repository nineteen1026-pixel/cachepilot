package cachepilot

import (
	"io/fs"
	"testing"
)

func TestAssets(t *testing.T) {
	for _, name := range []string{"web/index.html", "web/style.css", "web/app.js"} {
		info, err := fs.Stat(WebFS, name)
		if err != nil {
			t.Fatal(err)
		}
		if info.Size() == 0 {
			t.Fatal(name)
		}
	}
}
