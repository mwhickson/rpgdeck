package main

import (
	"io/fs"
	"path/filepath"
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

func TestDefaultDataDirIsPerUserRPGDeckDirectory(t *testing.T) {
	dir, err := defaultDataDir()
	if err != nil {
		t.Fatalf("defaultDataDir: %v", err)
	}
	if dir == "" {
		t.Fatal("defaultDataDir returned an empty path")
	}
	if !filepath.IsAbs(dir) {
		t.Errorf("defaultDataDir = %q, want an absolute path", dir)
	}
	if base := filepath.Base(dir); base != "rpgdeck" {
		t.Errorf("defaultDataDir base = %q, want rpgdeck", base)
	}
}
