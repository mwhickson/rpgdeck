# ISSUE-0009: Optional headless browser smoke tests

- **Status:** open
- **Priority:** P3
- **Area:** build
- **Depends on:** 0003, 0006
- **Blocks:** none

## Goal

Add a small, optional browser smoke test for real HTML/ES-module loading without introducing Node or a browser test framework.

## Context

Go frontend contract tests catch structural drift but cannot prove that the embedded page boots, modules parse, or the SVG board renders. A system Chromium in CI can cover that boundary.

## Acceptance

- A `make test-browser` target serves the embedded frontend with a stubbed `window.go.app.Service`.
- The test checks initial labels, board rendering, and one interaction.
- The target skips cleanly when no browser is installed.
- CI installs Chromium and runs the target.
- No Node, npm, or bundled browser automation package is added.
- `make check` remains the primary gate.

## Notes

Keep selectors stable and assertions semantic. Avoid pixel-perfect screenshots unless they catch a real regression.
