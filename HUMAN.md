# HUMAN.md — Milestone & Audit Log

> Concise checkpoint summaries written by agents for non-invasive human review.

## 2026-12-09 — v0.1.0 Signed Off
* **Human re-check:** Loaded the previous campaign and cleared it successfully on `rc.2`. Confirmed that reset means "re-roll the loaded cartridge".
* **Playtest verdict:** Passed. The human reported that spending resources, taking notes, and resolving questions made a large usability difference. A sample session involved sharing a meal with two raiders (spending two rations), using the oracle to check for the lost courier, explaining the courier's absence through forest beasts, spending another ration for his lost provisions, and resolving the rumour.
* **Scope:** The remaining asks are refinements of creative-play support, not v0.1 blockers. They stay in `ISSUE-0011` through `ISSUE-0016`.
* **Release:** Tagged and published the final `v0.1.0` from `main`; the release workflow produces the same Linux/Windows binaries plus checksums as the rc.2 build.

## 2026-12-08 — v0.1 Playtest Fixes
* **Input:** Reviewed `/home/matthew/Documents/rpgdeck-notes.md` and the playtest campaign database. Confirmed the campaign was on day 5/watch 1 with 37 hexes, `torches` 6/6, and `wardens` 6/6.
* **Spoiler leak:** Move/watch summaries append `; encounter:` text and the session log rendered it while spoilers were masked. `snapshot` now scrubs summaries in Go; structured details stay intact for the full Markdown export.
* **Board reset:** Added `ResetBoard()` and a two-click `RESET BOARD` control. It re-rolls the loaded cartridge, re-pins identity, returns the party to `(0,0)`, resets day/watch and seed clocks, and preserves notes, rumours, and the log. Reloading an edited cartridge from disk is separate (`ISSUE-0016`).
* **Colour and detail rendering:** Cartridge entries accept optional `color = "#rgb"`/`"#rrggbb"`, stored in a new `hexes.color` migration and applied to revealed tiles. The inspector now uses labelled rows; the export renders structured note/clock/rumour/hex details instead of raw JSON.
* **Hex notes:** Added a Markdown notes editor, `SaveHexNote()` persistence with a 16 KiB cap, board-bounds validation, and save/clear log entries.
* **Clocks and rumours:** Clocks have `-`/`+` controls (`AdjustClock`, clamped, logged); rumours have `RESOLVE` (`ResolveRumour`, idempotent, logged).
* **UI polish:** Oracle options and native controls use `color-scheme: dark`; scrollbars are thin, visible, and stable-gutter; the session log is always scrollable; log lines use coloured type tags.
* **Verification:** `make check` passes. `make test-browser` passes all 22 checks, including colour, clock, note, and reset flows. The new migration applied cleanly to a copy of the playtest database (campaign preserved, `hexes.color` present).
* **Issues:** `ISSUE-0010` is done. Deferred feature slices are `ISSUE-0011` (persistent POIs), `0012` (dice grammar), `0013` (weather), `0014` (theming/pins), `0015` (cartridge editor), and `0016` (reload cartridge from disk).
* **Published:** Tagged `v0.1.0-rc.2` at `7b2b6da`. The Release workflow passed and published Linux/Windows binaries plus checksums at <https://github.com/mwhickson/rpgdeck/releases/tag/v0.1.0-rc.2>. Main CI run `48228896166` also passed.
* **Human gate:** Re-run `docs/PLAYTEST_v0.1.md` against `rc.2`. If it passes, tag the final `v0.1.0`.

## 2026-12-08 — Optional Browser Smoke Test
* **Target:** `make test-browser` runs a new Go test (`cmd/rpgdeck/browser_smoke_test.go`) that serves the real embedded frontend with a stubbed `window.go.app.Service` and drives a headless Chromium-based browser.
* **Coverage:** The smoke driver verifies topbar hydration, clock/rumour/oracle lists, the 37-hex SVG board and party marker, stored-log ordering, and a real `ROLL` click that appends a formatted log entry. Page errors and unhandled rejections fail the run.
* **Portability:** Detection tries `RPGDECK_BROWSER`, then `chromium`, `chromium-browser`, Chrome, and Edge. Missing browsers skip cleanly. Plain `make check` skips the test; the target sets `RPGDECK_BROWSER_SMOKE=1`.
* **CI:** Added `make test-browser` to the main CI workflow. The `ubuntu-24.04` runner image already ships Chromium and Edge, so no browser install or Node harness is needed.
* **Verification:** Local Edge run passed all 14 checks; the no-browser path skips; `make check` and `go build ./...` pass. CI run `48059879071` passed the quality gate, browser smoke step, and build. `ISSUE-0009` is done.
* **Remaining for v0.1:** The human 30-minute solo session in `docs/PLAYTEST_v0.1.md` is still the final gate.

## 2026-12-08 — v0.1 Release Candidate and Playtest Checklist
* **Release candidate:** Tagged `v0.1.0-rc.1` so the pending 30-minute playtest gates the final `v0.1.0`. The release workflow marks hyphenated tags as GitHub prereleases.
* **CI hardening:** The release workflow now checks out full history so `git describe` sees the tag, installs the mingw cross-compiler for the Windows build, and keeps the Linux WebKitGTK dependencies.
* **Checklist:** Added `docs/PLAYTEST_v0.1.md` covering launch identity, board/fog, movement rollover, clocks, encounters, spoilering, dice/oracle, export verification, restart persistence, optional cartridge mismatch, and the 30-minute read-back gate.
* **Verification:** `make check` and `go build ./...` pass. The local `make release` dry run produced checksummed artifacts and release notes before tagging.
* **Published:** Pushed tag `v0.1.0-rc.1`; the Release workflow passed and published the prerelease with Linux/Windows binaries and checksums at <https://github.com/mwhickson/rpgdeck/releases/tag/v0.1.0-rc.1>. The release notes show `rpgdeck v0.1.0-rc.1 (commit 03b3db5)`.
* **Human gate:** Run `docs/PLAYTEST_v0.1.md` against the downloaded RC artifact. Passing it clears the way for the final `v0.1.0` tag.

## 2026-12-08 — Release Workflow and Packaging
* **Versioned artifacts:** `make release` now writes `rpgdeck-<version>-linux-amd64`, `rpgdeck-<version>-windows-amd64.exe`, `rpgdeck-<version>-checksums.txt`, and `rpgdeck-<version>-release-notes.md` under `dist/`. Slashes/spaces in the version are sanitized for file names only.
* **Checksums:** Both binaries are hashed with SHA-256; `sha256sum -c` verifies the pair locally.
* **Release notes:** Generated from the built Linux binary's `-version` output, then stamped with commit and build time.
* **CI:** `.github/workflows/release.yml` runs on `v*` tags and manual dispatch. It runs `make check` and `make release`, uploads the artifacts, and publishes a GitHub release with binaries plus checksums for tag builds.
* **Runtime docs:** `docs/RELEASING.md` now spells out Linux GTK3/WebKitGTK 4.1 packages, Windows WebView2 Evergreen expectations, supported `linux/amd64` and `windows/amd64` targets, and the mingw cross-compiler requirement.
* **No remote calls:** No auto-update, telemetry, or version endpoint was added.
* **Verification:** `make release` produced all artifacts, `sha256sum -c` passed, release notes matched `-version`, `make check` passes, and `go build ./...` succeeds. `ISSUE-0008` is done.
* **Remaining:** The Slice 4 human gate, a 30-minute solo session exported and read back, is still pending.

## 2026-12-07 — Markdown Session Export
* **Export:** `ExportMarkdown()` renders the full solo/GM session log as deterministic Markdown. Header covers campaign name/ID, cartridge identity plus hash, and the current day/watch.
* **Player-safe path:** `ExportPlayerMarkdown()` keeps summaries but strips hidden encounter text and omits structured `details_json`, so no GM-only content crosses into a shareable export.
* **Entry rendering:** `Move`, `Roll`, `Oracle`, `Clock`, and `Note` get distinct headings. Move details expand to from/to, day/watch, rollover, and watch-check lines; note entries carrying an `EncounterCheck` expand the same way.
* **Escaping:** Inline text escapes Markdown control characters and HTML-ish angle brackets; leading block markers are escaped so a summary cannot restructure the document.
* **UI:** Added `EXPORT MD` to the session-log pane. It writes the full export next to the database under `exports/`, then shows the absolute path and Markdown in a scrollable `<pre>`; clicking again hides it. No file dialog or Node tooling involved.
* **Determinism:** Golden tests pin stored log timestamps before comparing, then assert ordering, type rendering, details expansion, and escaping. Separate tests assert repeat exports match, the player export omits GM-only text and details, and the saved file matches the returned Markdown.
* **Verification:** `make check` passes and `go build ./...` succeeds. `ISSUE-0007` is done.
* **Open question:** Exports are written to `<data-dir>/exports/` (default `~/.config/rpgdeck/exports/` on Linux) rather than a user-chosen folder. A native save dialog can be added later if needed.

## 2026-12-06 — Solo Exploration Loop
* **Movement:** `MoveParty(q,r)` rejects same-hex, non-adjacent, and off-board destinations. A valid move stocks and reveals the destination, spends one watch, checks the cartridge watch encounter, appends a log entry with details JSON, and updates the campaign in one transaction.
* **Watches and clocks:** A day is three watches. Supply clocks advance every watch; faction clocks advance on day rollover; both clamp at max. The ten-move test ends at day 4/watch 2 with supply at 6 and faction at 5.
* **Encounter handling:** Movement-triggered encounters are stored on the destination when it has none, revealed with the hex, and recorded in the session log. `WatchCheck()` adds a standalone logged watch check.
* **Payload split:** `LoadState()` is the full solo snapshot and retains hidden hex content for the spoiler toggle. `LoadPlayerState()` strips hidden hex content, filters clocks/rumours, and omits the log.
* **Spoiler mask:** The mask is backend-owned and returned in the snapshot; the UI toggle calls `ToggleSpoilerMask()`. It is a session preference and resets to masked on restart.
* **UI:** Added `MOVE PARTY HERE`; stocking, reveal, watch check, movement, and spoiler toggling now apply the returned snapshot instead of mutating browser state. The session log renders backend summaries.
* **Rollback proof:** A test installs a SQLite trigger that aborts the campaign update, then verifies the hex, clock, and log writes all roll back.
* **Verification:** `make check` passes and `go build ./...` succeeds. Automated acceptance for `ISSUE-0006` is met.
* **UAT:** Human five-move GUI session passed on 2026-12-06 (watch/day rollover, clock ticks, log entries, movement, spoiler masking). `ISSUE-0006` is now `done`.
* **Open question:** The `Torches / Rations` supply clock advances toward its max each watch, which can read as "gaining supplies" rather than depleting. Confirmed working as a depletion-toward-max clock; revisit the label/direction if the display causes confusion later.

## 2026-12-06 — Cartridge Rules Wiring
* **Roll-under parsing:** `internal/dice` now parses bounded `NdS<=T` expressions via `ValidateRollUnder` and `ParseRollUnder`, returning rolls, total, target, success, and margin.
* **Oracle from cartridge:** `AskOracle` resolves targets from `oracle.tiers` and draws twists from `oracle.sparks.twists`; hardcoded twist text is gone.
* **Encounter chance:** `CheckWatchEncounter` parses `meta.watch_encounter_chance`, rolls it, and on success rolls a cartridge encounter.
* **UI binding:** `LoadState().oracleTiers` ships likelihood names, labels, and targets to the frontend, which populates the oracle select from that snapshot. Added a WATCH CHECK control.
* **Validation:** Cartridge load now rejects malformed `watch_encounter_chance` strings and negative oracle targets.
* **Tests:** Added coverage for every starter tier, roll-under bounds and malformed expressions, twist sourcing, missing cartridge rules, service JSON output, and the new contract-test bindings.
* **Docs:** Marked `ISSUE-0005` done with a resolution; refreshed the planning status, rules-as-data section, and near-term order.
* **Verification:** `make check` passes and `go build ./...` succeeds.
* **Open Questions:** None. Next is `ISSUE-0006` (exploration loop and player/GM state separation).

## 2026-12-06 — Durable Campaign and Cartridge Identity
* **Cartridge identity:** `ParseBytes`, `LoadFile`, and `Starter` now compute a SHA-256 hash over the raw TOML bytes. `cartridge.Identity` and `CompareIdentity` report changed id, version, or hash fields.
* **Campaign lifecycle:** `main` opens a real SQLite file under the platform user config directory, with a `-data` override. First run seeds a campaign, 37 hexes, clocks, rumours, and an initial log entry; later runs load it without duplication.
* **State hydration:** Added `LoadState()` and replaced the frontend's hardcoded campaign, hex, clock, rumour, and log state with a Go snapshot. Stocking, reveal, log append, and log clear persist immediately.
* **Spoiler safety:** Fogged hexes have encounter text and notes stripped in Go before the snapshot reaches the browser.
* **Mismatch flow:** A changed cartridge raises a visible warning with two explicit choices: continue with the new cartridge (identity updated, saved content retained) or start a new campaign.
* **Tests:** Added cartridge hash/mismatch tests, service identity tests, first-run seeding, no-duplicate restart, stock/reveal masking, adopt/reset, log clear, and a file-backed close/reopen restart test. Frontend contract tests pass with the new DOM ids and bindings.
* **Docs:** Marked `ISSUE-0004` and `ISSUE-0003` done with resolutions; refreshed the planning snapshot and README run instructions.
* **Verification:** `make check` passes across all packages and `go build ./...` succeeds.
* **Open Questions:** None. Slice 3 starts with `ISSUE-0005` (cartridge rules wiring) and `ISSUE-0006` (exploration loop).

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