# ISSUE-0013: Weather as a separate hex element

- **Status:** open
- **Priority:** P3
- **Area:** engine
- **Depends on:** ISSUE-0011
- **Blocks:** none

## Goal

Track weather independently of encounters so a patrol can occur while it is raining.

## Context

The playtest notes want weather separated from encounters and suggest a hex-flower model. Today a hex has one terrain, one landmark, and one encounter; weather is not represented, and the starter cartridge has no weather table.

## Acceptance

- Hexes can store a current weather value alongside terrain, landmark, and encounter.
- Cartridge tables can define weather, and the starter cartridge ships a small demo table.
- Weather changes can be manual or watch-driven, with the chosen rule documented.
- Player-safe snapshots expose weather only where the hex is revealed.
- The inspector and Markdown export render weather distinctly.
- Tests cover stocking, persistence, reset behaviour, and spoiler masking.

## Notes

See <https://goblinshenchman.wordpress.com/hex-power-flower/> and <https://www.hexflower.com/>. Decide whether weather is per-hex or regional before implementation.
