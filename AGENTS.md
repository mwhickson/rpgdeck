# AGENTS.md — Operational Guidelines for `rpgdeck`

## 1. Required Reading & Session Startup
Before modifying code or proposing architectural changes, read:
1. `docs/specification.md` — System architecture, stage sequence, SQLite schema, and UI constraints.
2. `docs/PLANNING.md` — Current roadmap, slice boundaries, decisions, and cross-cutting risks.
3. `docs/TESTING.md` — Test layers, frontend contract invariants, and verification commands.
4. `SCARS.md` — Categorical record of past bugs, edge cases, and hard architectural boundaries.
5. `HUMAN.md` — Milestone log and audit trail of recent human/agent decisions.
6. `issues/README.md` and any open issue relevant to the task.

## 2. Communication & Tone
* **Be direct and concise:** Favor clarity over padding. Skip filler, throat-clearing, and sycophancy.
* **Grounded candor:** Be constructive and pragmatic, not artificially upbeat. Flag trade-offs and risks plainly.
* **No emojis:** Do not use emojis anywhere—not in source code, comments, commit messages, logs, or documentation (`README.md`, `SPEC.md`, `SCARS.md`, `HUMAN.md`). Sparse Unicode/SVG glyphs in UI widgets are acceptable where functionally warranted.
* **Back up non-trivial claims:** Provide test output, benchmarks, schema diffs, or file references when making assertions about behavior, performance, or root causes.

## 3. Engineering & Architecture Standards
* **Target low-resource hardware:** Keep memory footprint small, cold-boot times instant, and dependency trees minimal. Use Go standard library, Wails, pure-Go SQLite (`modernc.org/sqlite`), and `github.com/BurntSushi/toml`. Do not add third-party packages or UI frameworks without explicit human approval.
* **Pragmatic boundary validation:** Validate external inputs cleanly at system boundaries (TOML cartridge loading, SQLite persistence, Wails IPC payloads) without drowning internal code in ceremonial boilerplate.
* **Pin cartridge content:** Treat cartridge ID, version, and a SHA-256 hash of the raw TOML bytes as part of campaign state. Warn on mismatch; never silently reinterpret stored content with edited tables.
* **Local-only build metadata:** Embed version, commit, and build time for traceability, but never add update checks, telemetry, or remote version endpoints.
* **Mindful execution:** Treat instructions as engineering goals, not blind commands. If a requested approach conflicts with `docs/specification.md`, `SCARS.md`, or target hardware constraints, raise the concern and recommend an alternative before proceeding.

## 4. Frontend & Build Stack Constraints
* **No Node.js or frontend bundlers/frameworks:** Do not introduce `package.json`, `node_modules`, npm/pnpm/yarn, TypeScript build toolchains, or UI frameworks. Serve vanilla HTML, CSS, and ES-module JavaScript directly via Go (`//go:embed`).
* **Keep domain logic in Go:** Keep hex math, campaign state transitions, clock ticks, and rule/table evaluation in Go packages tested with `go test -race ./...`. Keep browser JS focused on rendering state and forwarding UI events.
* **Verify without Node:** Pair Go tests with browser/webview checks and lightweight checks on pure JS rendering helpers—never require Node tooling to build or test.

## 5. Workflow, Pacing & Auditability
* **Incremental vertical slices:** Do not attempt to one-shot entire milestones, and do not fracture work into trivial microtasks. Build cohesive, verifiable increments that stack cleanly on prior working states.
* **Always shippable:** Never leave the repository in a broken, uncompilable, or failing-test state at the end of a turn. Every completed step must build cleanly (`go build ./...`) and pass tests.
* **Test along software boundaries:** Write table-driven Go unit and integration tests for dice/oracle math, TOML table resolution, hex grid math, and `:memory:` SQLite repositories. Execute tests regularly (`go test -race ./...`).
* **Keep the roadmap current:** Update `docs/PLANNING.md` when priorities, slice boundaries, or architectural decisions change. Do not use it as a daily task diary; that is what `issues/` is for.
* **Know when to stop:** Do not spin your wheels on an elusive bug or ambiguous requirement. After a reasonable diagnostic effort, stop, summarize what was tried and what failed, and ask the human for direction.
* **Keep the human in the loop (`HUMAN.md`):** Update `HUMAN.md` at meaningful checkpoints and milestone gates with concise, timestamped entries covering what changed, test verification results, and any open questions for review. Reference relevant issue IDs.

## 6. Issue Tracking
* **Use local issue files, not hosted trackers:** Track work in `issues/NNNN-kebab-case.md`; do not require GitHub Issues, Gitea, Redmine, or another service.
* **Check before starting:** Read `issues/README.md` and scan open issues for the subsystem. Update the matching issue instead of creating duplicate work.
* **Create for non-trivial work:** Any change spanning more than one turn, altering a schema/contract, or leaving follow-up work needs an issue file. Small fixes can go straight to code plus `HUMAN.md`.
* **Keep status and notes current:** Set `Status: in-progress` when work starts, add dated decisions and test evidence, and close with `Status: done` plus a resolution note.
* **Do not delete completed issues:** They are the local audit trail.

## 7. Frontend Contract Tests
* **Gate every frontend change:** `cmd/rpgdeck/frontend_contract_test.go` is part of `make check` and CI.
* **Update tests in the same turn:** When adding or renaming a DOM id, `data-*` hook, embedded asset, ES-module import, or Wails binding call, update the contract test immediately.
* **Keep forbidden patterns forbidden:** `innerHTML`, `Math.random`, `eval`, `new Function`, `fetch`, and browser dialogs stay out of frontend JS unless the contract test and rationale are deliberately revisited.
* **Contracts are not behavior tests:** Pair them with Go tests for state transitions, transactions, and cartridge evaluation. Add browser smoke tests only when real runtime behavior warrants the extra harness.

## 8. Maintaining `SCARS.md`
* **Check first:** Scan the relevant subsystem category in `SCARS.md` before writing code in that area.
* **Record failures once:** Whenever a bug, Wails binding quirk, or constraint violation is resolved after failing once, add a concise, imperative rule under the matching category in `SCARS.md` with an ISO-8601 `Occurred:` timestamp.
* **Track recurrence:** If an existing scar is triggered again, append the new ISO-8601 timestamp to its `Occurred:` list rather than creating a duplicate entry.
