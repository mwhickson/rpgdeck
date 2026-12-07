# ISSUE-0005: Wire cartridge rules into oracle and encounter checks

- **Status:** done
- **Priority:** P1
- **Area:** engine
- **Depends on:** none
- **Blocks:** 0006

## Goal

Make the cartridge authoritative for oracle tiers, twist text, and encounter chance so the Go engine and UI do not hardcode parallel rules.

## Context

The starter cartridge defines `oracle.tiers`, `oracle.sparks.twists`, and `watch_encounter_chance = "1d6<=2"`, but:

- the UI hardcodes likelihood options,
- `AskOracle` hardcodes twist strings,
- the encounter chance string is never parsed,
- the dice parser does not accept roll-under expressions such as `1d6<=2`.

## Acceptance

- The dice package parses and evaluates `NdS<=T` expressions with bounded counts, sides, and targets.
- `AskOracle` uses cartridge likelihood tiers rather than caller-supplied magic numbers.
- Oracle twists use cartridge `sparks.twists` (or a documented deterministic mapping) instead of hardcoded strings.
- The UI receives likelihood options and labels from Go.
- Encounter checks use `watch_encounter_chance`.
- Tests cover every likelihood tier, malformed expressions, and empty/missing cartridge rules.
- `make check` passes.

## Notes

Avoid adding a general expression language. Support the forms the cartridge contract actually needs, and validate them at load time where possible.

## Resolution

- `internal/dice` parses `NdS<=T` with bounded counts (1-100), sides (2-1000), and targets (0..N*S). `ValidateRollUnder` validates without rolling; `ParseRollUnder` returns rolls, total, target, success, and margin.
- `AskOracle` takes a target and a twist list. It no longer hardcodes twist strings; an empty list disables twist text.
- `cartridge.OracleTiers` returns tiers sorted by target with display labels; `OracleTarget` resolves names case-insensitively.
- `Service.AskOracle(likelihood)` resolves the target from the cartridge and passes `oracle.sparks.twists`.
- `Service.CheckWatchEncounter` parses `meta.watch_encounter_chance`, rolls it, and on success rolls an encounter from the cartridge.
- `LoadState().oracleTiers` delivers likelihood options and labels to the UI; the frontend populates the select from that snapshot.
- Cartridge parsing validates `watch_encounter_chance` and rejects negative oracle targets at load time.
- Tests cover every starter tier, roll-under parsing and bounds, malformed chance strings, missing cartridges rules, twist sourcing, and service JSON output.
- Verified with `make check`.
