# ISSUE-0009: Optional headless browser smoke tests

- **Status:** done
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

## Progress

- Added `cmd/rpgdeck/browser_smoke_test.go`. It serves the embedded frontend through `httptest`, injects a stubbed `window.go.app.Service` and a smoke driver around the real `app.js` module, and launches a Chromium-based browser with `--headless=new --dump-dom --virtual-time-budget=20000`.
- The smoke driver asserts topbar hydration (campaign, cartridge, build, clock), clock/rumour/oracle lists, the 37-hex radius-3 SVG board and party marker, stored-log ordering, and one real interaction: clicking `ROLL` appends a formatted log entry through the stubbed backend. It also fails on page errors or unhandled rejections.
- Browser detection tries `RPGDECK_BROWSER`, then `chromium`, `chromium-browser`, `google-chrome`, `google-chrome-stable`, and Edge binaries. A missing browser skips with a message.
- Added `make test-browser`, gated by `RPGDECK_BROWSER_SMOKE=1`, so normal `make check` stays browser-independent. CI runs `make test-browser` after `make check`; the `ubuntu-24.04` runner image already ships Chromium and Edge, so no install step or Node harness is needed. The CI step first asserts that a browser binary exists, so a silent skip cannot pass the job.
- Updated `docs/TESTING.md` and `README.md` with the target, detection order, environment override, and the no-Node boundary.

## Verification

- `make test-browser` passes locally against Microsoft Edge with all 14 checks green (hydration, board, log, interaction, no page errors).
- `env PATH=/nonexistent RPGDECK_BROWSER_SMOKE=1 <test-binary> -test.run TestBrowserSmokeFrontend` skips cleanly with the no-browser message.
- Plain `go test ./cmd/rpgdeck` skips the test when the env gate is absent.
- `make check` passes all 8 packages with `-race -shuffle=on`; `go build ./...` succeeds.
- `ci.yml` parses and includes the new browser smoke step.
- CI run `48059879071` (commit `1c8c763`) passed the quality gate, the browser smoke step, and the build.

## Resolution

Delivered 2026-12-08. The optional browser smoke gate covers real ES-module boot, DOM hydration, SVG board rendering, and a click interaction using only Go stdlib and a system Chromium-based browser. No Node, npm, or automation package was added; `make check` remains the primary gate.
