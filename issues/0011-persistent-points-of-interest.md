# ISSUE-0011: Persistent points of interest with encounter tables

- **Status:** open
- **Priority:** P2
- **Area:** engine
- **Depends on:** ISSUE-0010
- **Blocks:** none

## Goal

Let a hex hold a named point of interest that persists across board resets and rolls encounters from its own cartridge table.

## Context

The playtest notes ask for "persistent Points of Interest with their own associated encounter table". The current `hexes.encounter_gm` column is a single pre-rolled string tied to one hex; it has no identity, table reference, or lifetime beyond the board roll. Stocking and reset currently clear it.

## Acceptance

- A POI has an ID, hex coordinates, name, optional description, and a cartridge table name.
- POIs survive `ResetBoard` and cartridge adoption unless explicitly removed.
- Encounter checks can target a POI's table and log both the POI and the rolled result.
- The player-safe snapshot exposes only revealed POIs.
- Cartridge validation rejects unknown POI table references.
- Go tests cover persistence, reset survival, encounter routing, and spoiler filtering.

## Notes

Research hex-flower and pointcrawl patterns before choosing the schema. Keep the table reference as data, not Go code.
