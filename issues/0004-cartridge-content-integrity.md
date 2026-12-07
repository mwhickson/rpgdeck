# ISSUE-0004: Cartridge content hashing and mismatch warnings

- **Status:** open
- **Priority:** P1
- **Area:** engine
- **Depends on:** 0001
- **Blocks:** 0003

## Goal

Pin campaign content to the exact cartridge bytes that produced it and warn when the active cartridge has changed.

## Context

Campaigns currently store only `active_cartridge`. If a user edits or swaps the cartridge, stored terrain, landmarks, and encounters can be silently reinterpreted under different tables. A simple content hash prevents surprising drift without adding network complexity.

## Acceptance

- `cartridge.ParseBytes` and `LoadFile` compute a SHA-256 hash of the raw TOML bytes.
- The hash is stable for identical bytes and changes when content changes.
- Campaign creation stores cartridge ID, version, and hash.
- Loading a campaign compares stored identity with the active cartridge.
- A mismatch produces a visible warning and a deliberate choice: continue with the new cartridge or start a new campaign.
- No silent rewrite of saved hex content.
- Tests cover stable hash, changed hash, and mismatch detection.
- `make check` passes.

## Notes

Hash the bytes, not the parsed structure. Formatting-only edits are treated as content changes, which is the safe default. Optionally add a future "semantic hash" only if formatting churn becomes noisy.
