# Testing

This project keeps the test path Go-native. Do not add Node, npm, or a browser test framework to run the core suite.

## Commands

```bash
make check   # fmt-check, tidy-check, vet, race tests (includes frontend contracts)
make test    # race-enabled, uncached, shuffled tests
make vet
make fmt
make cover
```

Before ending a turn, run at least `make check`. If a change affects build metadata or packaging, also run `make build`.

## Test boundaries

| Boundary | Primary tests |
| --- | --- |
| Dice and oracle math | table-driven Go tests and fuzz seeds |
| Cartridge parsing and table expansion | parsing tests, invalid-input tests, fuzz seeds, recursion guard |
| Hex math | table-driven neighbor, distance, and formatting tests |
| Database and migrations | `:memory:` integration tests plus file-backed persistence tests |
| Multi-table ticks | transactional Go integration tests with rollback on failure |
| Wails bindings | JSON/shape tests and service behavior tests |
| Frontend contracts | Go tests over embedded HTML, JS, and service methods |
| Export | golden-file Markdown tests |
| Browser smoke (optional) | headless Chromium only, no Node harness |

## Frontend contract tests

The frontend is plain ES modules served from an embedded filesystem. The current guardrail is a Go test, not a TypeScript compile step.

Contract tests must fail when:

- JS references a DOM id that is missing from `index.html`.
- HTML declares a duplicate `id`.
- a mobile tab selector does not have a matching `data-tab` column.
- an asset referenced from HTML or a local JS import is missing from the embedded bundle.
- JS calls a backend method that is not exported by `app.Service`.
- forbidden patterns return: `innerHTML`, `Math.random`, `eval`, `new Function`, `fetch`, browser dialogs, or duplicated domain logic.

When the Wails surface changes, update the contract test in the same turn. New bindings need both a Go JSON/behavior test and a contract reference.

## Browser smoke tests

When the exploration loop exists, add an optional headless Chromium smoke test for real DOM rendering and ES-module loading. Keep it:

- local and optional when Chromium is not installed,
- deterministic with a stubbed Wails binding,
- focused on boot, map rendering, and one or two interactions,
- free of screenshot golden files unless they prove a real bug.

Do not make browser smoke tests a Node project. CI may install a system browser if needed.

## Fuzzing

Fuzz seeds are part of the normal test corpus. Explore further with:

```bash
go test ./internal/dice -run='^$' -fuzz=FuzzParseAndRoll -fuzztime=30s
go test ./internal/cartridge -run='^$' -fuzz=FuzzParseBytes -fuzztime=30s
go test ./internal/cartridge -run='^$' -fuzz=FuzzInterpolate -fuzztime=30s
```

Crashers and interesting corpus cases should become committed seed inputs or table-driven regressions.

## Invariants

- `make check` is green.
- `go test -race -count=1 -shuffle=on ./...` is green.
- No test requires network access.
- File-backed SQLite tests use a temporary directory.
- Frontend contract tests run as part of `go test`.
- New bugs that escaped an existing test boundary get a regression test and, when appropriate, a `SCARS.md` entry.
