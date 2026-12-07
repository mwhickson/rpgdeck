# ISSUE-0006: Solo exploration loop and fog-of-war state transitions

- **Status:** done
- **Priority:** P1
- **Area:** app
- **Depends on:** 0002, 0003, 0005
- **Blocks:** 0007

## Goal

Deliver the v0.1 solo loop: move across the hex board, spend watches, tick clocks, generate encounters, and reveal hexes while keeping hidden content out of player payloads.

## Context

The board renders, but movement and state transitions are not implemented. All current hex state lives in browser memory. This is the core milestone and the point where transaction boundaries and player/GM separation must be settled.

## Acceptance

- Movement is limited to adjacent hexes and costs one watch.
- Watch/day rollover updates campaign state and clocks transactionally.
- Encounter checks use the cartridge watch chance.
- Hex stocking uses Go-side cartridge tables, not browser table calls.
- Reveal and spoiler-mask behavior come from backend state.
- A forced error rolls back campaign, hex, clock, and log changes.
- A ten-move integration test verifies day/watch rollover, clock increments, encounters, and fog transitions.
- A player-visible snapshot never contains hidden encounter text.
- A five-move GUI session works end to end.
- `make check` passes.

## Notes

Write the transaction test before wiring the UI. UI work should consume a snapshot instead of duplicating rules.

## Progress

- `MoveParty(q, r)` validates board bounds and adjacency, spends one watch, stocks and reveals the destination, ticks clocks, rolls the cartridge watch encounter, appends a log entry with details JSON, and updates the campaign in one transaction. The campaign write is last so the forced-error test rolls back the hex, clock, and log writes.
- A day is three watches. Supply clocks advance every watch; faction clocks advance on day rollover and clamp at max.
- `LoadState()` is the full solo snapshot and keeps hidden encounter text so the spoiler toggle can work. `LoadPlayerState()` strips hidden hex content, filters clocks to player-visible entries and active rumours, and omits the log.
- The spoiler mask is backend-owned and returned in the snapshot; the UI toggle calls `ToggleSpoilerMask()`. It is a session preference and resets to masked on restart.
- `WatchCheck()` persists a standalone watch encounter check; the UI uses it instead of logging a raw `CheckWatchEncounter` result.
- `StockHex`, `RevealHex`, `MoveParty`, and `WatchCheck` all return the refreshed snapshot so the frontend never duplicates state transitions.
- Tests cover invalid moves, a ten-move loop with forced encounter triggers (day 4/watch 2, supply maxed, faction at 5, all destinations revealed and stocked), a SQLite trigger forcing a campaign update failure to verify rollback, spoiler-mask toggling, and player-payload stripping.
- Verified with `make check` and `go build ./...`.

## Resolution

Human five-move GUI UAT passed on 2026-12-06: watch/day rollover, clock ticks, log entries, movement, and spoiler masking all behaved as expected. All acceptance criteria are met.
