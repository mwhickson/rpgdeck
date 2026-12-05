package main

import (
	"io/fs"
	"testing"
)

func TestEmbeddedFrontendHasIndex(t *testing.T) {
	assets := frontendFiles(t)

	for _, name := range []string{"index.html", "src/app.js", "src/hex.js", "src/style.css"} {
		if _, err := fs.Stat(assets, name); err != nil {
			t.Errorf("embedded frontend missing %s: %v", name, err)
		}
	}
}
