# rpgdeck

`rpgdeck` is a lightweight, offline-first desktop and mobile-friendly tabletop RPG workbench built with **Go** and **Wails**. It bridges the gap between high-prep virtual tabletops and text-only random generators by providing a **player-facing exploration board**, **automated resource/faction clocks**, and **hot-swappable "Rules-as-Data" TOML cartridges**.

* **Core Sensibility:** Sleek, dark-mode, high information density, 1px structural borders, monospace telemetry readouts, and zero visual bloat—even on compact viewports.
* **Single Binary, Zero Cloud:** Distributed as a self-contained cross-platform binary using pure-Go SQLite (`modernc.org/sqlite`).
* **Three Play Modes, One Engine:**
1. **Solo Mode (v0.1 Priority):** Integrated exploration board, Yes/No + Spark Oracles, and a Spoiler-Mask toggle to hide generated hex secrets until scouted.
2. **GM + Player Dual Window (v0.2):** Native Wails secondary window synced via Go events, exposing only revealed hexes, public rumours, and visible clocks.
3. **Local Companion View (v0.3):** Optional embedded HTTP/WebSocket view for players on tablets/phones at the physical table.

## Screenshot

![mockup](docs/assets/screenshot.png)

## Mockup

![mockup](docs/assets/mockup.webp)

## Layout

```text
cmd/rpgdeck/          Wails entrypoint and embedded frontend
internal/app/         Wails-bound application service
internal/buildinfo/   Build version, commit, and timestamp
internal/cartridge/   TOML parsing, weighted tables, embedded starter
internal/db/          SQLite connection, pragmas, and versioned migrations
internal/repo/        Campaign, hex, clock, rumour, and log persistence
internal/dice/        Dice expressions and oracle rolls
internal/hex/         Axial hex math
cartridges/           User-supplied rules-as-data cartridges
issues/               Local Markdown issue tracker
```

## Project documents

- `docs/specification.md` — architecture, schema, and stage gates.
- `docs/PLANNING.md` — roadmap, cross-cutting concerns, and decisions.
- `docs/TESTING.md` — test layers, contract tests, and commands.
- `docs/RELEASING.md` — version metadata and release flow.
- `issues/README.md` — local issue workflow and backlog.

## Running

```bash
make run
```

The app ships with an embedded starter/demo cartridge, so no data files are required. Campaign state lives in the platform user config directory (`rpgdeck/rpgdeck.sqlite`). Use `-data` for a portable or temporary directory:

```bash
make run ARGS="-data /tmp/rpgdeck-sandbox"
```

To use your own cartridge, place a TOML file under `cartridges/` and pass it explicitly:

```bash
make run ARGS="-cartridge cartridges/my-frontier.toml"
```

If the cartridge content changes after a campaign exists, the app shows a warning and offers to continue with the new content or start a new campaign. Saved hexes are never rewritten silently.

Start from `internal/cartridge/starter.toml` when building a custom cartridge. See `cartridges/README.md` for details.

## Playing the solo loop

- Select an adjacent hex on the board, then press `MOVE PARTY HERE`. Each move spends one watch, stocks and reveals the destination, and runs the cartridge's watch encounter chance.
- A day is three watches. Supply clocks advance every watch; faction clocks advance when the day rolls over. Both clamp at their maximum.
- `ROLL ENCOUNTER` stocks the selected hex without revealing it. `REVEAL HEX` exposes its stored encounter.
- `SPOILERS: MASKED` hides stocked encounters until the hex is revealed. Toggle it off to inspect solo/GM content. The mask is a session preference and returns to masked on restart.
- `EXPORT MD` writes the session log to `<data-dir>/exports/session_<campaign>_<timestamp>.md` and shows the path in the log pane. The service also exposes a player-safe export that redacts hidden encounter text.

## Building

```bash
make build
```

## Testing

```bash
make check         # gofmt + tidy + vet + race tests; run before every commit
make test          # race-enabled, uncached, shuffled tests
make test-browser  # optional headless Chromium/Edge frontend smoke test
make vet
make fmt           # rewrite Go sources
make cover         # coverage profile and function summary
```

`make check` includes Go-side frontend contract tests that verify DOM ids referenced by JS exist in `index.html`, mobile tabs map to columns, local assets exist in the embedded bundle, every backend call matches an exported `app.Service` method, and forbidden patterns (`innerHTML`, `Math.random`, `eval`, `fetch`) stay out of the frontend. `make test-browser` adds an optional real-browser smoke check using a system Chromium or Edge; it stubs the Wails service and verifies hydration, the SVG board, and a roll interaction without Node. See `docs/TESTING.md` for the full test strategy.

Fuzz seeds run as part of the normal suite. To explore further:

```bash
go test ./internal/dice -run='^$' -fuzz=FuzzParseAndRoll -fuzztime=30s
go test ./internal/cartridge -run='^$' -fuzz=FuzzParseBytes -fuzztime=30s
```

GitHub Actions runs `make check`, `make test-browser`, and `make build` on every push to `main` and every pull request. Pushing a `v*` tag (or manually running the Release workflow) runs `make check` and `make release`, uploads versioned binaries plus a SHA-256 checksum file, and publishes a GitHub release for tag builds.

## Versioning

`make build` and `make release` embed the output of `git describe --tags --always --dirty`, the short commit, and a UTC build timestamp. The topbar shows the version, and `dist/rpgdeck -version` prints the full local build identity. These are display-only: rpgdeck does not check for updates or contact a version service.

Tag releases as `vX.Y.Z` so builds show a release version; untagged builds show the commit hash. You can override metadata explicitly:

```bash
make build VERSION=v0.1.0
make version
```

See `docs/RELEASING.md` for the full release flow.

## Releasing

```bash
make release   # versioned Linux and Windows binaries, checksums, and release notes in dist/
```

Artifacts are named `rpgdeck-<version>-<os>-<arch>` and accompanied by a `*-checksums.txt` file and a `*-release-notes.md` file containing `rpgdeck -version` output. Verify with `cd dist && sha256sum -c rpgdeck-<version>-checksums.txt`. See `docs/RELEASING.md` for the CI flow and runtime requirements.

Before tagging a final release, run the [`docs/PLAYTEST_v0.1.md`](docs/PLAYTEST_v0.1.md) checklist against the candidate artifact.

## Disclaimer

This application was produced using AI (Gemini, OpenCode).
