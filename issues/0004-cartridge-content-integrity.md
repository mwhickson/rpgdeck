# ISSUE-0004: Cartridge content hashing and mismatch warnings

- **Status:** done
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

## Resolution

- `cartridge.Cartridge` carries a computed SHA-256 `Hash` of the raw TOML bytes; `ParseBytes`, `LoadFile`, and `Starter` all populate it.
- Added `cartridge.Identity` and `CompareIdentity`, which report changed ID, version, or hash fields, including legacy campaigns with an empty identity.
- `app.Service` exposes `CartridgeIdentity` and `CheckCartridgeIdentity`, and `Info()` now includes the hash.
- First-run campaign creation stores the active cartridge ID, version, and hash.
- On load, a changed identity surfaces through `LoadState().CartridgeStatus` and a warning banner with explicit `AdoptActiveCartridge` (keep saved content) and `StartNewCampaign` choices.
- Adopting updates only campaign identity; saved hex content is untouched.
- Tests cover stable hashes, formatting-only changes, file-byte hashing, starter identity, every mismatch field, service JSON serialization, mismatch detection, and adopt behavior.
- Verified with `make check`.
