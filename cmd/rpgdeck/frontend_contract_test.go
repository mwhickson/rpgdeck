package main

import (
	"io/fs"
	"path"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/mwhickson/rpgdeck/internal/app"
)

var (
	htmlIDRe      = regexp.MustCompile(`\bid="([^"]+)"`)
	jsIDRe        = regexp.MustCompile(`\bgetElementById\("([^"]+)"\)|querySelector(?:All)?\("#([^"]+)"\)`)
	assetRefRe    = regexp.MustCompile(`\b(?:src|href)="([^"]+)"`)
	importRe      = regexp.MustCompile(`\bfrom\s+"([^"]+)"`)
	backendCallRe = regexp.MustCompile(`\b(?:backend\(\)|svc)\.([A-Z][A-Za-z0-9_]*)\(`)
	mobileTabRe   = regexp.MustCompile(`\bdata-mobile-tab="([^"]+)"`)
	dataTabRe     = regexp.MustCompile(`\bdata-tab="([^"]+)"`)
)

func frontendFiles(t *testing.T) fs.FS {
	t.Helper()

	assets, err := fs.Sub(embeddedFrontend, "frontend")
	if err != nil {
		t.Fatalf("sub embedded frontend: %v", err)
	}
	return assets
}

func readFrontendFile(t *testing.T, assets fs.FS, name string) string {
	t.Helper()

	data, err := fs.ReadFile(assets, name)
	if err != nil {
		t.Fatalf("read embedded %s: %v", name, err)
	}
	return string(data)
}

func TestFrontendElementIDsAreDefined(t *testing.T) {
	assets := frontendFiles(t)
	html := readFrontendFile(t, assets, "index.html")
	script := readFrontendFile(t, assets, "src/app.js")

	htmlIDs := make(map[string]int)
	for _, match := range htmlIDRe.FindAllStringSubmatch(html, -1) {
		htmlIDs[match[1]]++
	}
	for id, count := range htmlIDs {
		if count > 1 {
			t.Errorf("index.html defines id %q %d times", id, count)
		}
	}

	matches := jsIDRe.FindAllStringSubmatch(script, -1)
	if len(matches) == 0 {
		t.Fatal("src/app.js contains no DOM id references")
	}
	for _, match := range matches {
		id := match[1]
		if id == "" {
			id = match[2]
		}
		if htmlIDs[id] == 0 {
			t.Errorf("src/app.js references missing HTML id %q", id)
		}
	}
}

func TestFrontendLocalAssetsExist(t *testing.T) {
	assets := frontendFiles(t)
	html := readFrontendFile(t, assets, "index.html")

	refs := assetRefRe.FindAllStringSubmatch(html, -1)
	if len(refs) == 0 {
		t.Fatal("index.html references no local assets")
	}
	for _, match := range refs {
		name := localAssetName(match[1])
		if name == "" {
			continue
		}
		if _, err := fs.Stat(assets, name); err != nil {
			t.Errorf("index.html references missing asset %q: %v", match[1], err)
		}
	}

	for _, source := range []string{"src/app.js", "src/hex.js"} {
		script := readFrontendFile(t, assets, source)
		for _, match := range importRe.FindAllStringSubmatch(script, -1) {
			ref := match[1]
			if !strings.HasPrefix(ref, ".") {
				continue
			}
			name := path.Clean(path.Join(path.Dir(source), ref))
			if _, err := fs.Stat(assets, name); err != nil {
				t.Errorf("%s imports missing module %q: %v", source, ref, err)
			}
		}
	}
}

func TestFrontendBackendCallsMatchService(t *testing.T) {
	assets := frontendFiles(t)
	script := readFrontendFile(t, assets, "src/app.js")

	serviceType := reflect.TypeOf((*app.Service)(nil))
	methods := make(map[string]struct{}, serviceType.NumMethod())
	for i := 0; i < serviceType.NumMethod(); i++ {
		methods[serviceType.Method(i).Name] = struct{}{}
	}

	matches := backendCallRe.FindAllStringSubmatch(script, -1)
	if len(matches) == 0 {
		t.Fatal("src/app.js contains no backend calls")
	}
	for _, match := range matches {
		if _, ok := methods[match[1]]; !ok {
			t.Errorf("src/app.js calls missing service method %q", match[1])
		}
	}

	if !strings.Contains(script, "go?.app?.Service") {
		t.Error("src/app.js does not resolve the Wails service at go.app.Service")
	}
}

func TestFrontendAvoidsUnsafeDOMAndDuplicateLogic(t *testing.T) {
	assets := frontendFiles(t)
	script := readFrontendFile(t, assets, "src/app.js") + readFrontendFile(t, assets, "src/hex.js")

	forbidden := map[string]string{
		"innerHTML":     "use DOM nodes and textContent",
		"Math.random":   "randomness belongs in the Go backend",
		"eval(":         "avoid dynamic evaluation",
		"new Function(": "avoid dynamic evaluation",
		"fetch(":        "backend data belongs to the Wails service",
		"alert(":        "use the in-app session log",
		"confirm(":      "use the in-app session log",
		"prompt(":       "use compact in-app controls",
	}
	for pattern, reason := range forbidden {
		if strings.Contains(script, pattern) {
			t.Errorf("frontend contains %q: %s", pattern, reason)
		}
	}
}

func TestFrontendMobileTabsMatchColumns(t *testing.T) {
	assets := frontendFiles(t)
	html := readFrontendFile(t, assets, "index.html")

	tabs := make(map[string]struct{})
	for _, match := range mobileTabRe.FindAllStringSubmatch(html, -1) {
		tabs[match[1]] = struct{}{}
	}
	columns := make(map[string]struct{})
	for _, match := range dataTabRe.FindAllStringSubmatch(html, -1) {
		columns[match[1]] = struct{}{}
	}
	if len(tabs) == 0 || len(columns) == 0 {
		t.Fatal("index.html is missing mobile tab or column markers")
	}

	for tab := range tabs {
		if tab == "log" {
			continue
		}
		if _, ok := columns[tab]; !ok {
			t.Errorf("mobile tab %q has no matching data-tab column", tab)
		}
	}
}

func localAssetName(ref string) string {
	if ref == "" ||
		strings.HasPrefix(ref, "#") ||
		strings.HasPrefix(ref, "//") ||
		strings.Contains(ref, "://") ||
		strings.HasPrefix(ref, "data:") ||
		strings.HasPrefix(ref, "mailto:") {
		return ""
	}

	ref = strings.SplitN(ref, "?", 2)[0]
	ref = strings.SplitN(ref, "#", 2)[0]
	ref = strings.TrimPrefix(ref, "/")
	ref = strings.TrimPrefix(ref, "./")
	ref = path.Clean(ref)
	if ref == "." {
		return ""
	}
	return ref
}
