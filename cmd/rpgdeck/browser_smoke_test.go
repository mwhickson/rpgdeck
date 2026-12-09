package main

import (
	"context"
	"encoding/json"
	"fmt"
	stdhtml "html"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path"
	"strings"
	"testing"
	"time"
)

const smokeResultBegin = "SMOKE_RESULT\n"
const smokeResultEnd = "\nSMOKE_RESULT_END"

// TestBrowserSmokeFrontend is the optional headless-browser gate. It is skipped
// unless RPGDECK_BROWSER_SMOKE is set so make check stays browser-independent.
// Run it with `make test-browser`.
func TestBrowserSmokeFrontend(t *testing.T) {
	if os.Getenv("RPGDECK_BROWSER_SMOKE") == "" {
		t.Skip("set RPGDECK_BROWSER_SMOKE=1 or run make test-browser")
	}

	browser := resolveSmokeBrowser(t)

	assets := frontendFiles(t)
	server := httptest.NewServer(smokeServer(t, assets))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, browser,
		"--headless=new",
		"--disable-gpu",
		"--no-sandbox",
		"--disable-dev-shm-usage",
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-extensions",
		"--user-data-dir="+t.TempDir(),
		"--virtual-time-budget=20000",
		"--dump-dom",
		server.URL+"/",
	)
	var stderr strings.Builder
	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("run %s: %v\nstderr:\n%s", browser, err, stderr.String())
	}

	results, err := parseSmokeResults(string(out))
	if err != nil {
		t.Fatalf("%v\nstderr:\n%s\nDOM:\n%s", err, stderr.String(), truncateDOM(string(out)))
	}

	passed := 0
	for _, line := range results {
		if strings.HasPrefix(line, "FAIL") {
			t.Errorf("browser smoke: %s", line)
			continue
		}
		if strings.HasPrefix(line, "PASS") {
			passed++
		}
		t.Logf("browser smoke: %s", line)
	}
	if passed == 0 {
		t.Fatalf("browser smoke reported no passing checks\nstderr:\n%s", stderr.String())
	}
}

// resolveSmokeBrowser honors RPGDECK_BROWSER, then falls back to the first
// Chromium-based browser on PATH. A missing browser skips rather than fails.
func resolveSmokeBrowser(t *testing.T) string {
	t.Helper()

	if override := strings.TrimSpace(os.Getenv("RPGDECK_BROWSER")); override != "" {
		browser, err := exec.LookPath(override)
		if err != nil {
			t.Fatalf("RPGDECK_BROWSER=%q is not executable: %v", override, err)
		}
		return browser
	}

	for _, name := range []string{
		"chromium",
		"chromium-browser",
		"google-chrome",
		"google-chrome-stable",
		"microsoft-edge",
		"microsoft-edge-stable",
		"msedge",
	} {
		if browser, err := exec.LookPath(name); err == nil {
			return browser
		}
	}

	t.Skip("no Chromium-based browser found; install Chromium or set RPGDECK_BROWSER")
	return ""
}

// smokeServer serves the embedded frontend, injecting a stubbed Wails service
// before app.js and a smoke module after it. The real assets are otherwise
// untouched.
func smokeServer(t *testing.T, assets fs.FS) http.Handler {
	t.Helper()

	index, err := fs.ReadFile(assets, "index.html")
	if err != nil {
		t.Fatalf("read embedded index.html: %v", err)
	}

	page, err := injectSmoke(string(index))
	if err != nil {
		t.Fatalf("inject smoke harness: %v", err)
	}

	fileServer := http.FileServer(http.FS(assets))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			_, _ = io.WriteString(w, page)
			return
		}

		switch path.Ext(r.URL.Path) {
		case ".js":
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		case ".css":
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
		}
		w.Header().Set("Cache-Control", "no-store")
		fileServer.ServeHTTP(w, r)
	})
}

func injectSmoke(index string) (string, error) {
	const appScript = `<script type="module" src="./src/app.js"></script>`
	if !strings.Contains(index, appScript) {
		return "", fmt.Errorf("index.html is missing the app.js module tag")
	}

	fixture, err := json.Marshal(smokeSnapshot())
	if err != nil {
		return "", fmt.Errorf("encode smoke fixture: %v", err)
	}

	injection := "<script>\n" + smokeStubJS(string(fixture)) + "\n</script>\n" +
		appScript + "\n<script type=\"module\">\n" + smokeDriverJS + "\n</script>"

	return strings.Replace(index, appScript, injection, 1), nil
}

func parseSmokeResults(dom string) ([]string, error) {
	start := strings.Index(dom, smokeResultBegin)
	if start < 0 {
		return nil, fmt.Errorf("smoke result marker not found; the page did not finish")
	}
	rest := dom[start+len(smokeResultBegin):]
	end := strings.Index(rest, smokeResultEnd)
	if end < 0 {
		return nil, fmt.Errorf("smoke end marker not found")
	}

	body := strings.TrimSpace(rest[:end])
	if body == "" {
		return nil, fmt.Errorf("smoke result was empty")
	}

	lines := strings.Split(body, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(stdhtml.UnescapeString(line))
	}
	return lines, nil
}

func truncateDOM(dom string) string {
	const limit = 8000
	if len(dom) <= limit {
		return dom
	}
	return dom[:limit] + "\n... truncated ..."
}

type smokeSnapshotData struct {
	Campaign        smokeCampaign   `json:"campaign"`
	WatchesPerDay   int             `json:"watchesPerDay"`
	Hexes           []smokeHex      `json:"hexes"`
	SpoilerMask     bool            `json:"spoilerMask"`
	Clocks          []smokeClock    `json:"clocks"`
	Rumours         []smokeRumour   `json:"rumours"`
	Log             []smokeLogEntry `json:"log"`
	OracleTiers     []smokeOracle   `json:"oracleTiers"`
	Cartridge       smokeIdentity   `json:"cartridge"`
	Build           smokeBuild      `json:"build"`
	CartridgeStatus smokeStatus     `json:"cartridgeStatus"`
}

type smokeCampaign struct {
	Name       string `json:"name"`
	WorldDay   int    `json:"worldDay"`
	WorldWatch int    `json:"worldWatch"`
	PartyQ     int    `json:"partyQ"`
	PartyR     int    `json:"partyR"`
}

type smokeHex struct {
	Q                 int    `json:"q"`
	R                 int    `json:"r"`
	State             string `json:"state"`
	Terrain           string `json:"terrain"`
	Color             string `json:"color"`
	Landmark          string `json:"landmark"`
	EncounterGm       string `json:"encounterGm"`
	EncounterRevealed bool   `json:"encounterRevealed"`
}

type smokeClock struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Current int    `json:"current"`
	Max     int    `json:"max"`
}

type smokeRumour struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	TargetQ int    `json:"targetQ"`
	TargetR int    `json:"targetR"`
	Status  string `json:"status"`
}

type smokeLogEntry struct {
	Timestamp string `json:"timestamp"`
	EntryType string `json:"entryType"`
	Summary   string `json:"summary"`
}

type smokeOracle struct {
	Name   string `json:"name"`
	Label  string `json:"label"`
	Target int    `json:"target"`
}

type smokeIdentity struct {
	Name string `json:"name"`
	ID   string `json:"id"`
}

type smokeBuild struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	BuildDate string `json:"buildDate"`
}

type smokeStatus struct {
	Matches bool     `json:"matches"`
	Changed []string `json:"changed"`
}

func smokeSnapshot() smokeSnapshotData {
	return smokeSnapshotData{
		Campaign: smokeCampaign{
			Name:       "Smoke Campaign",
			WorldDay:   2,
			WorldWatch: 2,
			PartyQ:     0,
			PartyR:     0,
		},
		WatchesPerDay: 3,
		Hexes: []smokeHex{
			{
				Q:        0,
				R:        0,
				State:    "revealed",
				Terrain:  "Moor",
				Color:    "#33503a",
				Landmark: "Camp",
			},
			{
				Q:                 1,
				R:                 0,
				State:             "fogged",
				Terrain:           "Wood",
				Landmark:          "none",
				EncounterGm:       "Wolves",
				EncounterRevealed: false,
			},
		},
		SpoilerMask: true,
		Clocks: []smokeClock{
			{ID: "supply", Name: "Torches / Rations", Current: 4, Max: 6},
			{ID: "faction", Name: "Warden Patrols", Current: 2, Max: 6},
		},
		Rumours: []smokeRumour{
			{ID: "smoke-rumour", Title: "Smoke rumour", TargetQ: 1, TargetR: -1, Status: "active"},
		},
		Log: []smokeLogEntry{
			{Timestamp: "2026-12-08T10:00:00Z", EntryType: "note", Summary: "First light."},
			{Timestamp: "2026-12-08T10:01:00Z", EntryType: "move", Summary: "Moved to 01.02."},
		},
		OracleTiers: []smokeOracle{
			{Name: "even", Label: "Even", Target: 10},
			{Name: "likely", Label: "Likely", Target: 7},
		},
		Cartridge: smokeIdentity{Name: "Smoke Cartridge", ID: "smoke-demo"},
		Build: smokeBuild{
			Version:   "smoke-1",
			Commit:    "deadbeef",
			BuildDate: "2026-12-08T00:00:00Z",
		},
		CartridgeStatus: smokeStatus{Matches: true},
	}
}

func smokeStubJS(fixture string) string {
	return `const __smokeSnapshot = ` + fixture + `;
function __smokeCopy() { return JSON.parse(JSON.stringify(__smokeSnapshot)); }
window.__smokeErrors = [];
window.addEventListener("error", function (event) {
  window.__smokeErrors.push(String(event.message || event));
});
window.addEventListener("unhandledrejection", function (event) {
  window.__smokeErrors.push(String(event.reason));
});
window.go = {
  app: {
    Service: {
      LoadState: function () { return Promise.resolve(__smokeSnapshot); },
      RollDice: function (expr) {
        return Promise.resolve({ expr: expr, total: 11, rolls: [3, 4, 4] });
      },
      LogEvent: function (entryType, summary) {
        return Promise.resolve({
          timestamp: new Date().toISOString(),
          entryType: entryType,
          summary: summary,
        });
      },
      AskOracle: function (likelihood) {
        return Promise.resolve({
          likelihood: likelihood,
          target: 10,
          total: 12,
          answer: "Yes",
          twist: "",
        });
      },
      WatchCheck: function () { return Promise.resolve(__smokeSnapshot); },
      StockHex: function () { return Promise.resolve(__smokeSnapshot); },
      RevealHex: function () { return Promise.resolve(__smokeSnapshot); },
      MoveParty: function () { return Promise.resolve(__smokeSnapshot); },
      ToggleSpoilerMask: function () { return Promise.resolve(__smokeSnapshot); },
      AdoptActiveCartridge: function () { return Promise.resolve(); },
      StartNewCampaign: function () { return Promise.resolve(); },
      ClearLog: function () { return Promise.resolve(); },
      SaveMarkdownExport: function () {
        return Promise.resolve({ path: "/tmp/smoke.md", markdown: "# Smoke" });
      },
      AdjustClock: function (id, delta) {
        const next = __smokeCopy();
        const clock = next.clocks.find(function (c) { return c.id === id; });
        if (clock) {
          clock.current = Math.max(0, Math.min(clock.max, clock.current + delta));
        }
        return Promise.resolve(next);
      },
      SaveHexNote: function (q, r, notes) {
        const next = __smokeCopy();
        const hex = next.hexes.find(function (h) { return h.q === q && h.r === r; });
        if (hex) hex.notes = notes;
        return Promise.resolve(next);
      },
      ResolveRumour: function (id) {
        const next = __smokeCopy();
        next.rumours = next.rumours.filter(function (rumour) { return rumour.id !== id; });
        return Promise.resolve(next);
      },
      ResetBoard: function () { return Promise.resolve(__smokeCopy()); },
    },
  },
};`
}

const smokeDriverJS = `const SMOKE_BEGIN = "SMOKE_RESULT";
const SMOKE_END = "SMOKE_RESULT_END";
const results = [];

function textOf(id) {
  const el = document.getElementById(id);
  return el ? el.textContent.trim() : "<missing " + id + ">";
}

function check(name, ok, detail) {
  results.push((ok ? "PASS " : "FAIL ") + name + (detail ? " [" + detail + "]" : ""));
}

function waitFor(predicate, timeoutMs) {
  return new Promise(function (resolve, reject) {
    const started = Date.now();
    function poll() {
      let value = false;
      try {
        value = predicate();
      } catch (err) {
        value = false;
      }
      if (value) {
        resolve(value);
        return;
      }
      if (Date.now() - started > timeoutMs) {
        reject(new Error("timeout after " + timeoutMs + "ms"));
        return;
      }
      setTimeout(poll, 25);
    }
    poll();
  });
}

(async function () {
  try {
    await waitFor(function () {
      return document.querySelectorAll("#hex-canvas-wrap svg polygon.hex-poly").length === 37;
    }, 10000);

    check("campaign label hydrates", textOf("campaign-name") === "Smoke Campaign", textOf("campaign-name"));
    check("cartridge identity hydrates", textOf("cartridge-name") === "Smoke Cartridge (smoke-demo)", textOf("cartridge-name"));
    check("build label hydrates", textOf("app-version") === "BUILD smoke-1", textOf("app-version"));
    check("world clock hydrates", textOf("world-clock") === "DAY 02 · WATCH 02/03", textOf("world-clock"));
    check("clocks hydrate", document.querySelectorAll("#clock-list .clock-item").length === 2);
    check("rumours hydrate", document.querySelectorAll("#rumour-list li").length === 1);
    check("oracle tiers hydrate", document.querySelectorAll("#oracle-odds option").length === 2);
    check("selected hex is revealed", textOf("selected-hex-readout").includes("(revealed)"), textOf("selected-hex-readout"));

    const hexCount = document.querySelectorAll("#hex-canvas-wrap svg polygon.hex-poly").length;
    check("board renders radius-3 grid", hexCount === 37, String(hexCount));
    check("party marker renders", document.querySelectorAll("#hex-canvas-wrap svg text.hex-party").length === 1);
    const revealedTile = document.querySelector("#hex-canvas-wrap svg polygon.hex-poly.revealed");
    check("revealed tile uses cartridge color", Boolean(revealedTile) && revealedTile.style.fill !== "", revealedTile ? revealedTile.style.fill : "<missing>");
    check("clock controls render", document.querySelectorAll("#clock-list .clock-btn").length === 4, String(document.querySelectorAll("#clock-list .clock-btn").length));
    check("notes editor renders", document.querySelectorAll("#hex-inspector .notes-input").length === 1);
    check("reset control renders", Boolean(document.getElementById("btn-reset-board")));

    const logBefore = document.querySelectorAll("#session-log .log-line").length;
    check("stored log hydrates newest first", logBefore === 2 && document.getElementById("session-log").textContent.includes("Moved to 01.02."), String(logBefore));

    document.getElementById("btn-roll-dice").click();
    await waitFor(function () {
      return document.getElementById("session-log").textContent.includes("3d6 -> 11 [3,4,4]");
    }, 5000);

    check("roll click appends log entry", document.getElementById("session-log").textContent.includes("[ROLL] 3d6 -> 11 [3,4,4]"));
    check("roll click keeps prior entries", document.querySelectorAll("#session-log .log-line").length === 3, String(document.querySelectorAll("#session-log .log-line").length));

    document.querySelector("#clock-list .clock-item:first-child .clock-btn:last-child").click();
    await waitFor(function () {
      return document.querySelector("#clock-list .clock-value").textContent.includes("[5/6]");
    }, 5000);
    check("clock increment updates value", document.querySelector("#clock-list .clock-value").textContent.includes("[5/6]"));

    const notesInput = document.querySelector("#hex-inspector .notes-input");
    notesInput.value = "Smoke note";
    notesInput.dispatchEvent(new Event("input", { bubbles: true }));
    document.querySelector("#hex-inspector .notes-actions button").click();
    await waitFor(function () {
      const input = document.querySelector("#hex-inspector .notes-input");
      return Boolean(input) && input.value === "Smoke note";
    }, 5000);
    check("note save round-trips", document.querySelector("#hex-inspector .notes-input").value === "Smoke note");

    const resetButton = document.getElementById("btn-reset-board");
    resetButton.click();
    check("reset arms before committing", resetButton.textContent === "CONFIRM RESET", resetButton.textContent);
    resetButton.click();
    await waitFor(function () {
      return resetButton.textContent === "RESET BOARD";
    }, 5000);
    check("reset completes", resetButton.textContent === "RESET BOARD", resetButton.textContent);

    check("no page errors", window.__smokeErrors.length === 0, window.__smokeErrors.join("; "));
  } catch (err) {
    results.push("FAIL smoke driver exception [" + (err && err.message ? err.message : String(err)) + "]");
  }

  const pre = document.createElement("pre");
  pre.id = "smoke-result";
  pre.textContent = SMOKE_BEGIN + "\n" + results.join("\n") + "\n" + SMOKE_END;
  document.body.appendChild(pre);
})();`
