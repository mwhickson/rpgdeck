# ISSUE-0007: Markdown session export

- **Status:** done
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

## Progress

- `ExportMarkdown()` renders the full solo/GM record; `ExportPlayerMarkdown()` renders the player-safe variant with hidden encounter text redacted and structured details omitted.
- Output is deterministic: header carries campaign name, ID, cartridge identity/hash, and day/watch framing; entries render oldest-to-newest under type-labelled headings (`Move`, `Roll`, `Oracle`, `Clock`, `Note`).
- Move entries expand from `details_json` into from/to, day/watch, rollover, and watch-check lines. Note entries that carry `EncounterCheck` details expand the same way.
- Structured details are emitted only in the full export; generic details fall back to a JSON fence.
- Inline text escapes Markdown control characters and HTML-ish angle brackets; leading block markers (`>`, `-`, `+`) are escaped so summaries cannot restructure the document.
- The `EXPORT MD` button saves the full export to `<data-dir>/exports/session_<campaign>_<timestamp>.md`, then displays the absolute path plus Markdown in a scrollable `<pre>`; clicking again hides it.
- `SaveMarkdownExport()` creates the export directory, writes the file, and returns the path and content. `main` configures it from the active data directory, so `-data` overrides carry over.
- Golden tests pin stored log timestamps and cover ordering, distinct entry types, details expansion, and escaping. Separate tests assert determinism and that the player export omits GM-only encounter text and details.
- `make check` and `go build ./...` pass.

## Resolution

Delivered 2026-12-06. Markdown export is available from the session-log pane and is written to `<data-dir>/exports/session_<campaign>_<timestamp>.md`. The full export is for the solo/GM record; `ExportPlayerMarkdown` is the player-safe path for future sharing flows.
