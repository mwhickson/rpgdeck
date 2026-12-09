# rpgdeck — Development Planning

> Living roadmap and decision log. Task-level state lives in `issues/`; this document explains the sequence, boundaries, and cross-cutting risks.

## Status snapshot (2026-12-08)

- **Build and workflow:** `make check`, CI, Go-side frontend contract tests, fuzz seeds, build metadata, local-only version display, and an optional headless browser smoke test are in place.
- **Engine primitives:** dice expressions (including `NdS<=T`), cartridge-driven oracle checks and encounter chances, axial hex math, cartridge parsing, weighted tables with optional per-entry colours, and recursive table expansion exist.
- **Persistence:** versioned migrations, an `internal/repo` CRUD layer, cartridge identity hashing, and a durable campaign lifecycle exist. `main` opens a real SQLite file, and the frontend hydrates from a Go snapshot.
- **Exploration:** adjacent movement, a three-watch day, watch/day rollover, supply/faction clock ticks, cartridge watch encounters, server-side stocking/reveal, and backend spoiler masking are implemented transactionally. The ten-move integration test and forced-rollback test pass.
- **Export:** the session log exports as deterministic Markdown from Go (`ExportMarkdown`), with a player-safe variant (`ExportPlayerMarkdown`) that strips hidden encounter text and structured details. `EXPORT MD` writes `session_<campaign>_<timestamp>.md` under `<data-dir>/exports/`. Golden tests cover ordering, type rendering, and escaping.
- **UI:** the three-pane shell, responsive tabs, SVG board with terrain colours, structured inspector, Markdown hex notes, manual clock controls, rumour resolution, board reset, and a structured session log render from backend state. Cartridge mismatches show an explicit continue/new-campaign choice.
- **Playtest fixes:** the first solo playtest notes (`/home/matthew/Documents/rpgdeck-notes.md`) drove `ISSUE-0010`: oracle dropdown contrast, scrollbars and resize behaviour, tile colours, hex notes, structured detail rendering, manual clocks/rumours, board reset, and a spoiler leak in the session log.
- **v0.1.0:** Signed off after the `rc.2` re-check and published. The solo loop is feature-complete for v0.1: exploration, clocks, rumours, notes, oracle/dice, spoiler masking, reset, and Markdown export all work end to end.
- **Next milestone:** post-v0.1 refinement of creative-play support. Feature-sized asks are queued in `ISSUE-0011` through `ISSUE-0016`.

## Non-negotiable constraints

- One self-contained binary; no Node, npm, bundlers, or frontend frameworks.
- Domain logic, randomness, and persistence belong in Go.
- The browser is a renderer and event forwarder, not a second rules engine.
- No update checker, telemetry, or remote version service.
- Cartridge content is untrusted local input and must be validated.
- Every turn ends with `make check` and a buildable tree.

## Roadmap

### Slice 0 — Workflow and build foundation (done)

- `make check` covers formatting, module tidiness, vet, race tests, and frontend contracts.
- GitHub Actions runs the same gate and a build.
- Build metadata is embedded from `git describe` and shown locally.
- Fuzz seeds cover dice and cartridge parsing.

### Slice 1 — Persistence foundation (done)

**Goal:** make campaign state durable and testable before adding more UI behavior.

**Scope:**
- Versioned schema migrations with a clear upgrade path.
- Repository layer for campaigns, hexes, clocks, rumours, and session log.
- Transaction helpers for multi-table mutations.
- `:memory:` repository tests and a file-backed WAL/restart test.

**Acceptance:**
- A fresh database reaches the current schema version exactly once.
- An older database upgrades without data loss.
- Re-running migrations is idempotent.
- Repository CRUD and foreign-key cascades are covered by tests.
- `make check` passes.

**Approved schema changes:**
- Add the missing `rumours` table from the specification.
- Add `campaigns.cartridge_version` and `campaigns.cartridge_hash`.
- Add indexes for campaign log ordering and hex state lookup.
- Track schema version with `PRAGMA user_version`.

**Issues:** [ISSUE-0001](../issues/0001-versioned-schema-migrations.md), [ISSUE-0002](../issues/0002-repository-layer.md)

### Slice 2 — Durable campaign and state hydration (done)

**Goal:** stop losing state on restart and make the Go service the source of truth.

**Scope:**
- Compute and store the active cartridge ID, version, and SHA-256 content hash.
- Open a real database under the user data directory, with a `-data` override.
- Create a default campaign from the embedded starter on first run.
- Add a `LoadState()` snapshot binding.
- Hydrate the frontend from the snapshot instead of hardcoded JavaScript state.

**Acceptance:**
- Restarting the app preserves campaign, hexes, clocks, rumours, and log.
- A temporary data directory round-trips a campaign in tests.
- No duplicate campaign is created on every launch.
- Cartridge identity is pinned and mismatches are detectable.
- Frontend contract tests still pass.

**Issues:** [ISSUE-0003](../issues/0003-durable-campaign-and-state.md), [ISSUE-0004](../issues/0004-cartridge-content-integrity.md)

### Slice 3 — Exploration loop (done)

**Goal:** deliver the first playable solo loop.

**Scope:**
- Adjacent movement with a one-watch cost.
- Watch/day rollover and automatic clock ticks.
- Cartridge-driven encounter checks.
- Server-side hex stocking and reveal.
- Fog-of-war transitions and spoiler masking.
- Separate full and player-visible state payloads.

**Acceptance:**
- Ten consecutive moves produce the expected day/watch and clock changes. (verified)
- A forced failure leaves campaign, hexes, clocks, and log unchanged. (verified)
- Hidden encounter text never appears in a player-facing snapshot. (verified via `LoadPlayerState`)
- A five-move GUI session works end to end. (verified)

**Issues:** [ISSUE-0005](../issues/0005-cartridge-rules-wiring.md) (done), [ISSUE-0006](../issues/0006-exploration-loop.md) (done)

### Slice 4 — Export, packaging, and v0.1

**Goal:** make the solo loop useful beyond a single session and ship it.

**Scope:**
- Markdown session export with golden-file tests. (done)
- Release workflow and artifact checksums. (done)
- Runtime dependency documentation. (done)
- Final v0.1 playtest notes.

**Acceptance:**
- Export ordering and formatting are deterministic. (verified)
- Linux and Windows artifacts carry the same build metadata. (verified)
- `rpgdeck -version` matches the published build. (verified in release notes)
- A 30-minute solo session can be exported and read back. (pending human playtest; use [`docs/PLAYTEST_v0.1.md`](../docs/PLAYTEST_v0.1.md))

**Issues:** [ISSUE-0007](../issues/0007-markdown-session-export.md) (done), [ISSUE-0008](../issues/0008-release-workflow.md) (done)
## Cross-cutting concerns

### Schema and data durability

The current `CREATE TABLE IF NOT EXISTS` bootstrap is acceptable for a prototype but unsafe once users have campaigns. Use ordered migrations, `PRAGMA user_version`, and a transaction per migration. Back up or refuse to open a database with a newer version than the binary understands.

### Cartridge identity and content hashes

Campaigns currently reference only `active_cartridge`. If a cartridge is edited or replaced, saved hex content can be silently reinterpreted under different tables. Store the cartridge ID, version, and SHA-256 of the raw TOML bytes with the campaign. On mismatch, warn and let the user continue or start a new campaign; never silently rewrite existing content.

### Rules-as-data

`oracle.tiers`, `watch_encounter_chance`, and `sparks.twists` now drive the engine and UI:

- The dice parser accepts bounded `NdS<=T` expressions with load-time validation.
- `AskOracle` resolves targets from cartridge tiers and draws twists from `sparks.twists`.
- `CheckWatchEncounter` parses and rolls `watch_encounter_chance`.
- `LoadState().oracleTiers` supplies likelihood names, labels, and targets to the UI.

Keep cartridge rules authoritative. Do not reintroduce hardcoded likelihood tables or twist strings in Go or browser code.

### Player and GM state separation

Design separate full-state and player-state DTOs before the v0.2 player window. Retrofitting secret removal after the UI depends on a single snapshot is expensive. Even in solo mode, keep hidden encounter text out of payloads intended for player views.

### Randomness and logging

Store exact dice, targets, and outcomes in `session_log.details_json`; summaries alone are not enough for faithful exports. If undo or replay becomes a goal, store a campaign RNG seed or use event sourcing. Do not recompute past outcomes from current tables.

### Transactions and concurrency

Every mutation that touches more than one table must run in one transaction. `MoveParty` now wraps the campaign, hex, clock, and log writes in one `repo.WithTx` call with the campaign write last, and a forced-error test verifies rollback. The service lock still guards the RNG; do not assume the single SQLite connection provides logical atomicity.

### Test strategy

- Go unit tests for dice, oracle, hex math, and cartridge parsing.
- Go integration tests for repository CRUD and multi-table ticks.
- Go frontend contract tests for DOM ids, assets, module imports, bindings, and forbidden patterns.
- Fuzz seeds for external input boundaries.
- Optional headless browser smoke test in CI once runtime behavior warrants it. (done: `make test-browser`)
- No Node in the build or test path.

See `docs/TESTING.md` for the concrete commands and invariants.

### Distribution

Linux binaries depend on WebKitGTK 4.1 at runtime; Windows uses WebView2. Document this before describing the Linux build as portable. Packaging (AppImage, deb) is a post-v0.1 concern.

### Release metadata

`make release` does not require a semver tag. It embeds `git describe --tags --always --dirty`, the short commit, and a UTC timestamp. Tags are optional; when present, they become the displayed version. No update checker or latest-version lookup will be added.

See `docs/RELEASING.md` for the exact workflow.

## Decisions

| Date | Decision |
| --- | --- |
| 2026-12-05 | Track work in local Markdown issue files under `issues/`; do not require GitHub Issues, Gitea, Redmine, or another hosted tracker. |
| 2026-12-05 | Use Go frontend contract tests instead of a TypeScript typecheck for the current frontend. Revisit only if the frontend grows enough to justify a pinned external checker. |
| 2026-12-05 | Pin cartridge identity with ID, version, and SHA-256 content hash; warn on mismatch. |
| 2026-12-05 | Build metadata is local-only; no update checks or remote version endpoints. |
| 2026-12-05 | `make release` works without a manual tag; semantic version tags are optional. |
| 2026-12-05 | Schema additions (`rumours`, cartridge version/hash, indexes, migrations) are approved. |
| 2026-12-08 | `RESET BOARD` re-rolls the board from the loaded cartridge, preserves notes/rumours/log, and re-pins the campaign. Reloading an edited cartridge from disk is a separate follow-up (`ISSUE-0016`). |
| 2026-12-08 | Terrain colours are optional cartridge entry metadata (`color = "#rrggbb"`), persisted on the hex, and rendered only after reveal. |
| 2026-12-08 | While spoilers are masked, strip the `; encounter:` tail from log summaries server-side; structured details remain available to the full export. |

## Specification reconciliation

- The specification's Stage 2 `tsc --noEmit` gate is replaced for now by Go frontend contract tests. Update the specification when the frontend test strategy changes.
- The specification refers to `internal/repo`; `internal/db` currently means connection and schema only. The repository layer will use `internal/repo`.
- The `rumours` table and `hexes.color` column now exist; the specification schema diagram is updated to match.
- The specification lists `internal/engine`; the current code is split across `internal/dice`, `internal/hex`, and `internal/cartridge`.

## Near-term order

1. [ISSUE-0001](../issues/0001-versioned-schema-migrations.md): versioned migrations and schema additions.
2. [ISSUE-0002](../issues/0002-repository-layer.md): repository layer and tests.
3. [ISSUE-0004](../issues/0004-cartridge-content-integrity.md): content hashing and identity comparison.
4. [ISSUE-0003](../issues/0003-durable-campaign-and-state.md): durable campaign and state hydration.
5. [ISSUE-0005](../issues/0005-cartridge-rules-wiring.md): wire oracle, encounter chance, and roll-under parsing. (done)
6. [ISSUE-0006](../issues/0006-exploration-loop.md): exploration loop and state separation. (done)
7. [ISSUE-0007](../issues/0007-markdown-session-export.md): Markdown export. (done)
8. [ISSUE-0008](../issues/0008-release-workflow.md): release workflow and packaging. (done)
9. [ISSUE-0009](../issues/0009-browser-smoke-tests.md): optional browser smoke tests. (done)
10. [ISSUE-0010](../issues/0010-v0.1-playtest-fixes.md): v0.1 playtest fixes. (done)
11. Human re-check of `rc.2`, then the final `v0.1.0` tag. (done)
12. Post-v0.1 slices, in rough order: [ISSUE-0011](../issues/0011-persistent-points-of-interest.md), [ISSUE-0016](../issues/0016-cartridge-reload-from-disk.md), [ISSUE-0012](../issues/0012-dice-grammar-expansion.md), [ISSUE-0013](../issues/0013-weather-hex-element.md), [ISSUE-0014](../issues/0014-theming-and-board-pins.md), [ISSUE-0015](../issues/0015-cartridge-editor.md).
