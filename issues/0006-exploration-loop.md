# ISSUE-0006: Solo exploration loop and fog-of-war state transitions

- **Status:** open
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
