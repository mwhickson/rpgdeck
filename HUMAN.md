# HUMAN.md — Milestone & Audit Log

> Concise checkpoint summaries written by agents for non-invasive human review.

## 2026-12-06 — Persistence Foundation
* **Migrations:** Replaced the bootstrap `schema.sql` with embedded, ordered SQL migrations in `internal/db/migrations/`. `PRAGMA user_version` tracks state; each migration and version bump commit in one transaction. A newer-than-supported database refuses to open.
* **Schema:** Added `rumours`, `campaigns.cartridge_version`, `campaigns.cartridge_hash`, and indexes for log ordering, hex state, and rumour status.
* **Repository:** Added `internal/repo` with `Repo`/`Tx`, CRUD for campaigns, hexes, clocks, rumours, and session log, `ErrNotFound` semantics, and `WithTx` commit/rollback handling.
* **Tests:** Added fresh, idempotent, upgrade-from-v1, newer-schema, cascade, transaction rollback, and close/reopen tests. File-backed restart persistence is verified.
* **Docs:** Marked `ISSUE-0001` and `ISSUE-0002` done with resolution notes, refreshed the planning snapshot, and added `internal/repo` to the README layout.
* **Verification:** `make check` passes (vet plus race tests across all packages) and `go build ./...` succeeds.
* **Open Questions:** None. Next is `ISSUE-0004` (cartridge content hashing), then `ISSUE-0003` (durable campaign and state hydration).

## 2026-12-06 — Planning and Local Issue Workflow
* **Planning:** Added `docs/PLANNING.md` with the current status snapshot, four delivery slices, cross-cutting concerns, decisions, specification reconciliation, and near-term order.
* **Testing:** Added `docs/TESTING.md` documenting test boundaries, frontend contract invariants, fuzz commands, and optional browser smoke-test constraints.
* **Releasing:** Added `docs/RELEASING.md` documenting `make release` without a required tag, optional semver tags, embedded metadata, and the no-update-check policy.
* **Issues:** Added `issues/README.md`, a template, and initial backlog files `0001` through `0009`. Schema, repository, campaign persistence, cartridge hashing/rules, exploration, export, release, and browser tests are now tracked as local Markdown issues.
* **Guidelines:** `AGENTS.md` now requires reading the planning/testing docs and open issues, uses `issues/` instead of hosted trackers, and makes frontend contract-test updates mandatory. Added cartridge identity pinning and local-only build metadata rules. `SCARS.md` records the same constraints.
* **Decisions:** Approved schema additions (`rumours`, cartridge version/hash, indexes, migrations) and SHA-256 cartridge content hashing. `make release` remains tag-optional; untagged builds use `git describe` output.
* **Verification:** `make check` passes after the documentation and guideline updates. No runtime code changed in this checkpoint.
* **Open Questions:** None. Slice 1 starts with `ISSUE-0001` and `ISSUE-0002`.

## 2026-12-05 — Build Version Display
* **Build Metadata:** Added `internal/buildinfo` with `Version`, `Commit`, and `BuildDate` variables injected via `-ldflags -X`. `make run`, `run-dev`, `build`, and `release` all embed `git describe --tags --always --dirty`, the short commit, and a UTC timestamp; `make version` prints the values.
* **Display:** The topbar shows `BUILD <version>` with commit/date in the tooltip, and `rpgdeck -version` prints the local build identity. No update checks, telemetry, or remote version endpoint were added.
* **Tests:** Added a `buildinfo` unit test and extended the service JSON test to cover `BuildInfo()`. Frontend contract tests confirm the new DOM id and binding exist.
* **Verification:** `make check` passes; `make build` and `make release` pass; `./dist/rpgdeck -version` reports the embedded metadata.
* **Open Questions:** None.

## 2026-12-05 — Developer Workflow & Frontend Contracts
* **Quality Gate:** `make check` now runs `fmt-check`, `tidy-check`, `vet`, and `go test -race -count=1 -shuffle=on ./...`; `make help` lists every target. Verified `make build` and `make release` (Linux amd64 and Windows amd64) succeed.
* **Frontend Contracts:** Added Go tests that fail when JS references an unknown DOM id, a mobile tab has no column, an asset or ES-module import is missing, a backend call does not exist on `app.Service`, or forbidden patterns (`innerHTML`, `Math.random`, `eval`, `fetch`, browser dialogs) appear. These enforce existing SCARS rules without adding Node or a browser runtime.
* **Fuzzing:** Added seed corpora for dice parsing and cartridge parsing/interpolation. Normal `go test` exercises seeds; `go test -fuzz` is available on demand. A 3-second `FuzzParseAndRoll` run completed 43k executions without a crash.
* **Fix:** The new contract test caught `wrap.innerHTML = ""`; replaced it with `wrap.replaceChildren(svg)` and recorded the rule in `SCARS.md`.
* **Docs:** README now documents `make check`, the contract-test coverage, and fuzz commands.
* **CI:** Added `.github/workflows/ci.yml` to run `make check` and `make build` on `ubuntu-24.04` with GTK/WebKit development packages installed.
* **Open Questions:** None. TypeScript 7 `checkJs` remains a later option if the frontend grows enough to justify a pinned external checker.

## 2026-12-05 — Embedded Starter Cartridge
* **Default Content:** Moved the starter cartridge to `internal/cartridge/starter.toml` and embedded it with `go:embed`; the binary now boots with playable demo content outside the repository root. An external cartridge still overrides it via `-cartridge`.
* **Content:** Renamed the cartridge to "Frontier Starter (Demo)", added demo-oriented header comments, and sprinkled light humour into landmarks, encounters, factions, weather, and oracle sparks. Includes Zork nods: a boarded white house, brass lantern, mailbox, trophy case, and a polite grue.
* **UI:** Added a `Service.Info()` binding so the topbar reports the loaded cartridge's real name/ID instead of a hardcoded string.
* **Docs:** Added `cartridges/README.md`, a Makefile `ARGS` pass-through, and documented the embedded default and override path.
* **Verification:** `gofmt`, `go vet`, and `go test -race ./...` pass; `make build` succeeds; the built binary starts from `/tmp` and reaches GTK initialization without cartridge-file errors. Added embedded-cartridge and all-table roll tests.
* **Open Questions:** None.

## 2026-12-05 — Structure & Tooling Cleanup
* **Structure:** Moved the Wails entrypoint to `cmd/rpgdeck` and the embedded frontend to `cmd/rpgdeck/frontend`; added `fs.Sub` so the asset server serves `index.html` from the embedded root.
* **Build:** Added a `Makefile` with `run`, `run-dev`, `build`, `release`, `test`, `vet`, `fmt`, `tidy`, `check`, `cover`, and `clean` targets. Added a `-cartridge` flag for alternate TOML cartridges.
* **Cleanup:** Removed the frontend's duplicate dice/oracle fallback logic and hardcoded table content; rolls, reveals, and stocking now go through the cartridge-backed Go service. Replaced unsafe `innerHTML` log/list rendering with DOM/text nodes. Added `cartridge.LoadFile`, de-duplicated table weight summation, and kept SQLite on a single connection so pragmas and `:memory:` state are consistent.
* **Verification:** `gofmt -l .` clean, `go vet ./...` clean, `go test -race ./...` passes, and `make build` produces `dist/rpgdeck`. Added app binding/JSON and embedded-frontend tests.
* **Next Step:** Stage 1 repository layer (campaign/hex/clock/rumour/log persistence) plus the Go-side exploration and clock loop.
* **Open Questions:** None (starter cartridge embedding resolved in the next checkpoint).

## 2026-12-05 — Project Bootstrap
* **Status:** Initial specification (`docs/specification.md`), guardrails (`AGENTS.md`, `SCARS.md`), and UI wireframes established.
* **Next Step:** Scaffold Wails project structure and begin Stage 1 (Headless Go Engine & SQLite persistence).
* **Open Questions:** None.