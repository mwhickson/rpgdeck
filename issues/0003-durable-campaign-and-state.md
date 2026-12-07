# ISSUE-0003: Durable campaign lifecycle and state hydration

- **Status:** open
- **Priority:** P0
- **Area:** app
- **Depends on:** 0001, 0002, 0004
- **Blocks:** 0006

## Goal

Make the Go backend the durable source of truth for campaign state and hydrate the frontend from it.

## Context

The app currently opens an in-memory database and renders hardcoded JavaScript state. Restarting loses everything, and the frontend cannot reflect real campaign data.

## Acceptance

- `main` opens a real database in the user data directory by default.
- A `-data` (or equivalent) flag selects a data directory for tests and portable runs.
- First run creates a default campaign using the active cartridge metadata and content hash.
- Subsequent runs load the existing campaign instead of creating duplicates.
- A Wails binding returns a full state snapshot (campaign, hexes, clocks, rumours, recent log).
- Frontend state initializes from the snapshot; hardcoded campaign/clock/rumour/log seed data is removed.
- `make check` passes.

## Notes

Keep the snapshot shape explicit and versionable. Do not expose hidden encounter details in any player-facing payload added later.
