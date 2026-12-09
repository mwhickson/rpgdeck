# Issues

This directory is the local issue tracker. Agents and humans use it to record work without depending on GitHub Issues, Gitea, Redmine, or another hosted tracker.

## File format

- File name: `NNNN-short-slug.md` (four digits).
- One issue per file.
- Keep the issue small enough to finish as a coherent slice.

Copy `TEMPLATE.md` and use this structure:

```md
# ISSUE-0001: Title

- **Status:** open | in-progress | blocked | done | deferred
- **Priority:** P0 | P1 | P2 | P3
- **Area:** engine | db | ui | build | docs | release
- **Depends on:** ISSUE-0000, ...
- **Blocks:** ISSUE-0000, ...

## Goal

What should be true when this is done.

## Context

Why the issue exists and what it touches.

## Acceptance

- concrete, testable outcomes

## Notes

Decisions, verification output, links to commits, or follow-ups.
```

## Workflow

1. Before starting work, read open issues in numeric order and pick the smallest one that matches the requested goal.
2. If no issue exists, create one before making a non-trivial change.
3. Set status to `in-progress` while working.
4. Update the issue with decisions, test evidence, and blockers as you go.
5. Close with `done` (or `deferred`) and add a short note pointing at the verification command or commit.
6. If the work exposes a reusable bug rule, also add it to `SCARS.md`.

## Status meanings

- `open`: ready or defined, not started.
- `in-progress`: actively being worked.
- `blocked`: cannot proceed; note the blocker.
- `done`: acceptance met and verified.
- `deferred`: intentionally postponed; note why.

## Index

| Issue | Status | Priority | Title |
| --- | --- | --- | --- |
| [0001](0001-versioned-schema-migrations.md) | done | P0 | Versioned schema migrations and schema alignment |
| [0002](0002-repository-layer.md) | done | P0 | Repository layer for campaign state |
| [0003](0003-durable-campaign-and-state.md) | done | P0 | Durable campaign lifecycle and state hydration |
| [0004](0004-cartridge-content-integrity.md) | done | P1 | Cartridge content hashing and mismatch warnings |
| [0005](0005-cartridge-rules-wiring.md) | done | P1 | Wire cartridge rules into oracle and encounter checks |
| [0006](0006-exploration-loop.md) | done | P1 | Solo exploration loop and fog-of-war state transitions |
| [0007](0007-markdown-session-export.md) | done | P2 | Markdown session export |
| [0008](0008-release-workflow.md) | done | P2 | Release workflow and packaging metadata |
| [0009](0009-browser-smoke-tests.md) | done | P3 | Optional headless browser smoke tests |
| [0010](0010-v0.1-playtest-fixes.md) | done | P1 | v0.1 playtest fixes |
| [0011](0011-persistent-points-of-interest.md) | open | P2 | Persistent points of interest with encounter tables |
| [0012](0012-dice-grammar-expansion.md) | open | P3 | Expand dice grammar |
| [0013](0013-weather-hex-element.md) | open | P3 | Weather as a separate hex element |
| [0014](0014-theming-and-board-pins.md) | open | P3 | Theming and board pins |
| [0015](0015-cartridge-editor.md) | open | P3 | Built-in cartridge editor |
| [0016](0016-cartridge-reload-from-disk.md) | open | P2 | Reload cartridge from disk |
