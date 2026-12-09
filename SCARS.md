# SCARS.md — Architectural & Implementation Guardrails

> **Agent Instructions:** Read the relevant category before modifying code in that domain. Append new entries under the appropriate category using a concise, imperative rule. If an existing scar recurs, append the new ISO timestamp to its `Occurred` list rather than creating a duplicate entry.

## Build, Tooling & Dependencies
- **No Unapproved Dependencies:** Do not introduce external UI libraries, ORMs, or third-party Go modules beyond `wails`, `modernc.org/sqlite`, and `BurntSushi/toml`.
  - **Context:** Standard library + minimal pure-Go deps keep cross-platform builds fast and self-contained.
  - **Occurred:** `2026-12-05T15:30:00Z`

- **No Node.js or Frontend Toolchains:** Never add `package.json`, `node_modules`, npm/pnpm/yarn, or frontend bundlers/frameworks; use vanilla HTML, CSS, and ES modules embedded by Go.
  - **Context:** Keeps builds self-contained on modest hardware and avoids Node dependency sprawl.
  - **Occurred:** `2026-12-05T21:11:00Z`

- **Embedded Assets Must Live Below the Package:** `go:embed` patterns cannot contain `..`; keep the starter cartridge inside `internal/cartridge` and treat `cartridges/` as the external override directory.
  - **Context:** The starter cartridge must ship inside the binary without duplicating its TOML source.
  - **Occurred:** `2026-12-05T22:15:00Z`

- **Version Metadata Is Local-Only:** Embed version, commit, and build time with `-ldflags -X`, show them in the app and `-version`, but never add update checks, telemetry, or a remote version endpoint.
  - **Context:** Release traceability is useful; network-dependent "latest version" confirmation is not wanted.
  - **Occurred:** `2026-12-05T22:49:57Z`

## Database & Persistence (`internal/repo`)
- **Single SQLite Connection per Process:** Keep `SetMaxOpenConns(1)` and `SetMaxIdleConns(1)`; `:memory:` databases and PRAGMAs are connection-scoped, so pooling silently loses state or settings.
  - **Context:** `database/sql` can otherwise hand out a fresh in-memory database or a connection without `foreign_keys` enabled.
  - **Occurred:** `2026-12-05T22:15:00Z`

- **Explicit Transactions for Multi-Table Ticks:** Always wrap hex movement, watch rollover, and clock increments in a single SQLite transaction (`db.BeginTx`). Partial writes corrupt fog-of-war vs. log history on error.
  - **Context:** Solo exploration ticks mutate `campaigns`, `hexes`, `clocks`, and `session_log` simultaneously.
  - **Occurred:** `2026-12-05T15:30:00Z`

- **Pin Timestamps in Golden Exports:** Normalize stored `session_log.timestamp` values in golden tests before comparing rendered Markdown; live `nowUTC()` writes make byte-for-byte output nondeterministic.
  - **Context:** Markdown export goldens cover the whole log, and entries are written with wall-clock timestamps during gameplay.
  - **Occurred:** `2026-12-07T04:13:26Z`

- **Add Columns with a New Migration:** Never edit an applied migration or the base schema to add persisted fields; ship a new numbered migration and extend the upgrade test to touch the new column.
  - **Context:** Existing playtest databases already have a `user_version`; only a later migration will add `hexes.color` to them.
  - **Occurred:** `2026-12-08T16:20:00Z`

## Rules Engine & Dice (`internal/engine`)
- **Guard Recursive Table Lookups:** Enforce a hard maximum recursion depth (e.g., `maxDepth = 10`) when resolving `{table:name}` tokens in TOML cartridges so malformed or circular user tables fail gracefully with an error instead of overflowing the stack.
  - **Context:** User-authored TOML cartridges can reference sub-tables arbitrarily.
  - **Occurred:** `2026-12-05T15:30:00Z`

- **Pin Cartridge Identity:** Store the cartridge ID, version, and SHA-256 hash of the raw TOML bytes with each campaign; compare on load and warn on mismatch instead of silently applying edited tables to existing content.
  - **Context:** A campaign's saved hexes and encounters become misleading if the active cartridge changes without notice.
  - **Occurred:** `2026-12-07T03:02:47Z`

## Wails Bindings & Concurrency (`internal/app`)
- **Pointer Receivers & JSON-Safe Structs:** Ensure all Wails-bound service methods return explicit structs or primitive types with exported fields and JSON tags; never return raw `sql.NullString` or unexported fields across the JS bridge.
  - **Context:** Wails codegen silently omits unexported fields or produces awkward TypeScript bindings for `database/sql` nullable wrappers.
  - **Occurred:** `2026-12-05T15:30:00Z`

- **Mask Secrets in Every Snapshot Surface:** When spoilers are masked, scrub hidden text from log summaries and payload fields in Go before returning the snapshot; do not rely on the frontend to hide a secret it already received.
  - **Context:** Move summaries appended `; encounter: ...` and the session log rendered that tail even while the inspector masked the same encounter.
  - **Occurred:** `2026-12-08T16:20:00Z`

- **Keep Structured Details for Export:** Mask summary text but preserve `details_json` in the solo snapshot; the Markdown export renders encounters from structured details, so discarding them breaks the GM record.
  - **Context:** An initial leak fix blanked `details_json`, which made the full export silently drop encounter text.
  - **Occurred:** `2026-12-08T16:20:00Z`

## Frontend Layout & SVG (`frontend/src`)
- **Zero Mobile Bloat / 1px Grid Discipline:** Never use rounded card shadows, large padding, or oversized touch buttons. Maintain 1px structural borders and monospace readouts down to `< 768px` viewports.
  - **Context:** High information density is a core aesthetic requirement across both desktop and mobile viewports.
  - **Occurred:** `2026-12-05T15:30:00Z`

- **Keep Game Logic Out of Browser JS:** Do not duplicate hex math, clock rules, or campaign state mutations in frontend scripts; compute in Go and render in vanilla JS/SVG.
  - **Context:** Keeps business rules testable via `go test -race ./...` without needing a JS test runner.
  - **Occurred:** `2026-12-05T21:11:00Z`

- **Clear DOM with `replaceChildren`:** Never use `innerHTML`, even to empty a container; rebuild with DOM nodes and `replaceChildren`/`textContent` so the contract test can forbid the API outright.
  - **Context:** An `innerHTML = ""` clear slipped past earlier cleanup and only surfaced when the frontend contract test ran.
  - **Occurred:** `2026-12-05T22:37:43Z`

- **Update Frontend Contracts with UI Changes:** When adding or renaming a DOM id, `data-*` hook, embedded asset, ES-module import, or Wails binding call, update `cmd/rpgdeck/frontend_contract_test.go` in the same change.
  - **Context:** Manual GUI checks miss structural drift; the Go contract suite is the Node-free gate.
  - **Occurred:** `2026-12-07T03:02:47Z`
