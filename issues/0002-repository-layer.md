# ISSUE-0002: Repository layer for campaign state

- **Status:** done
- **Priority:** P0
- **Area:** db
- **Depends on:** 0001
- **Blocks:** 0003, 0006, 0007

## Goal

Add a Go repository layer that reads and writes campaign state without leaking SQL details into the Wails service.

## Context

The schema exists, but no code creates campaigns, hexes, clocks, rumours, or session log rows. Slice 3 will need transactional multi-table updates; the repository API should make that easy and testable.

## Acceptance

- `internal/repo` (or equivalent approved package) provides CRUD for campaigns, hexes, clocks, rumours, and session log.
- Multi-row operations accept a context and run inside an explicit transaction.
- `:memory:` tests cover create/read/update paths and foreign-key cascade behavior.
- A file-backed test proves data survives close/reopen.
- Repository methods return plain Go structs with JSON-safe fields.
- `make check` passes.

## Notes

Keep repositories narrow. Domain rules (movement cost, watch rollover, encounter selection) belong in an engine/service layer, not in SQL helpers.

## Resolution

- Added `internal/repo` with `Repo` and transaction-scoped `Tx`.
- CRUD covers campaigns, hexes, clocks, rumours, and the session log.
- `Repo.WithTx` commits on nil, rolls back on error or panic, and runs multi-row writes atomically.
- Missing rows wrap `repo.ErrNotFound`; delete operations report zero affected rows as not found.
- `ListLog` returns chronological entries and supports a recent-N limit.
- Tests cover create/read/update/delete, foreign-key cascade, transaction rollback including FK failure, and close/reopen persistence on a real file.
- Verified with `go test -race ./internal/repo ./internal/db`.
