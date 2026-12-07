# ISSUE-0003: Durable campaign lifecycle and state hydration

- **Status:** done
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

## Resolution

- `main` resolves the platform user config directory (`rpgdeck/rpgdeck.sqlite`) and supports `-data` for portable or temporary runs.
- The service seeds a default campaign, 37 hexes, two clocks, two rumours, and an initial log entry on first run only.
- `LoadState()` returns campaign, sanitized hexes, clocks, rumours, recent log, cartridge info, build info, and cartridge identity status.
- The frontend hydrates every pane from the snapshot; hardcoded campaign, clock, rumour, and log seed data was removed.
- Hex stocking, reveal, log append, and log clear are Go bindings that persist immediately.
- Fogged hexes have encounter text and notes stripped before leaving Go.
- Cartridge mismatch warning offers continue-with-new-content or start-new-campaign.
- Tests cover first-run seeding, no duplicate campaign, stock/reveal persistence, masking, mismatch/adopt, reset, log clear, JSON serialization, and close/reopen restart survival.
- Verified with `make check`.
