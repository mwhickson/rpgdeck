# Releasing

rpgdeck releases are local, reproducible, and metadata-driven. Do not add an auto-update check or a remote version lookup.

## Build metadata

`internal/buildinfo` exposes three values injected at build time:

- `Version`: `git describe --tags --always --dirty`
- `Commit`: short commit hash
- `BuildDate`: UTC ISO-8601 timestamp

Run `make version` to see the values that will be embedded.

## Normal release flow

No tag is required.

```bash
git status          # clean or intentionally dirty; dirty builds are labeled dirty
make check
make release
./dist/rpgdeck-linux-amd64 -version
```

The resulting binaries are traceable by commit and build time even without a semantic version tag.

## Semantic version tags

Tags are optional. When a release deserves a stable version, tag it:

```bash
git tag -a v0.1.0 -m "v0.1.0"
make release
```

`git describe` then embeds `v0.1.0` (or `v0.1.0-N-gHASH` after later commits). The build number still tells the story; the tag adds a human milestone.

## Runtime notes

- Linux builds require WebKitGTK 4.1 at runtime (`webkit2_41` build tag).
- Windows builds use WebView2.
- The binary ships with the starter cartridge embedded. External cartridges are optional overrides.

## Future packaging

When CI publishes releases, it should:

- run `make check`
- run `make release`
- name artifacts with the embedded version, platform, and architecture
- publish binaries and SHA-256 checksums
- include `-version` output in release notes
- never contact an update service

AppImage/deb packaging and auto-update behavior are out of scope.
