# ISSUE-0014: Theming and board pins

- **Status:** open
- **Priority:** P3
- **Area:** ui
- **Depends on:** ISSUE-0010
- **Blocks:** none

## Goal

Add user-selectable themes and lightweight map pins without introducing a frontend framework or changing domain logic.

## Context

Playtest notes list dark/light/custom themes (sepia, green CRT, LCARS) and pins on the hex board tied to notes. The current palette is a single dark theme in `style.css`; hex notes exist but are not visible on the board.

## Acceptance

- At least a dark and light theme ship, selectable at runtime and persisted locally.
- Theme variables stay in CSS custom properties; no inline colour logic in Go.
- Pins render on the SVG board from stored hex notes or a dedicated marker field.
- Pins remain legible in every theme and on fogged versus revealed tiles.
- The frontend contract test still forbids unsafe DOM APIs.
- Browser smoke coverage asserts the theme toggle and pin rendering.

## Notes

Keep LCARS/CRT variants optional community palettes rather than core scope. Do not add a CSS framework.
