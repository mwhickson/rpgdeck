# ISSUE-0016: Reload cartridge from disk

- **Status:** open
- **Priority:** P2
- **Area:** engine
- **Depends on:** ISSUE-0004
- **Blocks:** none

## Goal

Separate "reset the board" from "reload the cartridge file" so an edited external TOML can be adopted without restarting the app.

## Context

The playtest note "add option to reset current cartridge" was implemented in ISSUE-0010 as `ResetBoard`: re-roll the board from the cartridge already loaded in memory. The cartridge file is still read only at startup. A user editing an external cartridge must relaunch, and the mismatch flow then offers continue/new-campaign.

## Acceptance

- A reload action re-reads the configured cartridge path, validates it, and surfaces parse errors without changing active state.
- On success, the user chooses between adopting the new cartridge for the existing campaign or starting fresh, matching the startup mismatch flow.
- Reload is a no-op with a clear message when the embedded starter is active.
- Tests cover unchanged files, edited files, invalid files, and campaign pinning.
- Documentation explains board reset versus cartridge reload.

## Notes

Keep `ResetBoard`'s note-preserving behaviour. Do not merge reload into the reset confirmation; they have different blast radii.
