# ISSUE-0008: Release workflow and packaging metadata

- **Status:** open
- **Priority:** P2
- **Area:** release
- **Depends on:** none
- **Blocks:** none

## Goal

Make release artifacts easy to build, identify, and verify without introducing auto-update behavior.

## Context

`make release` builds Linux and Windows binaries with embedded build metadata. There is no release workflow, checksum file, or runtime dependency note yet.

## Acceptance

- A manual or tag-triggered CI workflow runs `make check`, `make release`, and uploads artifacts.
- Artifacts are named with version, platform, and architecture.
- A SHA-256 checksum file is published with the artifacts.
- Release notes include `rpgdeck -version` output.
- Linux WebKitGTK and Windows WebView2 runtime expectations are documented.
- No auto-update or remote version check is added.
- `make check` passes.

## Notes

Tags are optional. The embedded `git describe` value is enough for traceability; semver tags add a human milestone.
