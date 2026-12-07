# ISSUE-0001: Versioned schema migrations and schema alignment

- **Status:** done
- **Priority:** P0
- **Area:** db
- **Depends on:** none
- **Blocks:** 0002, 0003, 0004, 0006

## Goal

Replace the single bootstrap schema with versioned migrations that can safely evolve a real campaign database.

## Context

`internal/db/sqlite.go` currently applies `schema.sql` on open. That is fine for `:memory:` tests but unsafe once users keep campaign data. The specification also includes `rumours`, and durable campaigns need cartridge identity metadata.

Approved schema changes:

- Add a `rumours` table matching the spec fields.
- Add `campaigns.cartridge_version TEXT NOT NULL DEFAULT ''`.
- Add `campaigns.cartridge_hash TEXT NOT NULL DEFAULT ''` (SHA-256 hex of raw cartridge bytes).
- Add indexes for `session_log(campaign_id, timestamp)` and `hexes(campaign_id, state)`.
- Use `PRAGMA user_version` (or an equivalent explicit version table) for migration state.

## Acceptance

- Opening a fresh database applies migrations once and reaches the current version.
- Opening an already-migrated database makes no changes.
- Migrating an older version preserves existing rows.
- A database newer than the binary understands fails with a clear error.
- File-backed tests confirm WAL mode, foreign keys, and restart persistence.
- `make check` passes.

## Notes

Keep migrations small, ordered, and transactional. Prefer SQL files or Go migration steps with tests, not ad hoc table creation scattered through repositories.

## Resolution

- Replaced `schema.sql` with embedded, ordered SQL migrations in `internal/db/migrations/`.
- `Open` applies connection pragmas (WAL, foreign keys, busy timeout) and runs `Migrate`.
- `PRAGMA user_version` tracks the schema version; each migration and its version bump commit in one transaction.
- A database newer than the binary refuses to open with a clear error.
- Fresh, idempotent, upgrade-from-v1, file-backed restart, cascade, and newer-schema tests live in `internal/db/sqlite_test.go`.
- Verified with `go test -race ./internal/db`.
