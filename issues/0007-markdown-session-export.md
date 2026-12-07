# ISSUE-0007: Markdown session export

- **Status:** open
- **Priority:** P2
- **Area:** app
- **Depends on:** 0006
- **Blocks:** none

## Goal

Export a campaign's session log as readable Markdown for notes, sharing, and offline record keeping.

## Context

The specification's Stage 4 requires a one-click Markdown export. The session log should already carry structured details by the time this lands.

## Acceptance

- A service method produces deterministic Markdown from a campaign's log.
- Output includes campaign name, cartridge identity, day/watch framing, and ordered entries.
- Roll, oracle, move, clock, and note entries render distinctly.
- Golden-file test covers ordering and escaping.
- Hidden GM-only data is excluded from any player-facing export.
- `make check` passes.

## Notes

Keep export in Go. The frontend should only request the export and save or display the returned text.
