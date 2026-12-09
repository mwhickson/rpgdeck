# ISSUE-0015: Built-in cartridge editor

- **Status:** open
- **Priority:** P3
- **Area:** ui
- **Depends on:** ISSUE-0004
- **Blocks:** none

## Goal

Let a user inspect and edit cartridge tables in-app instead of hand-writing TOML and guessing at supported syntax.

## Context

The playtest notes call for a cartridge editor. Cartridges are currently external TOML files loaded at startup; validation errors surface only on launch, and there is no in-app way to view table entries or supported fields.

## Acceptance

- The editor shows metadata, tables, weights, values, and optional colours.
- Edits are validated by the existing cartridge parser before saving.
- Saving writes a complete TOML file and reports the path.
- Invalid input is rejected with the parser's error message and no partial write.
- A campaign is never silently repinned; the existing mismatch flow still applies.
- Tests cover round-tripping, validation failures, and file-write rollback.

## Notes

Prefer a plain structured form plus raw TOML preview over a rich text editor. No Node tooling.
