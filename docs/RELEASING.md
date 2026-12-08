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
./dist/rpgdeck-<version>-linux-amd64 -version
```

`make release` writes these files under `dist/`:

- `rpgdeck-<version>-linux-amd64`
- `rpgdeck-<version>-windows-amd64.exe`
- `rpgdeck-<version>-checksums.txt` (SHA-256)
- `rpgdeck-<version>-release-notes.md` (contains the `rpgdeck -version` output)

Verify the artifacts before shipping:

```bash
cd dist
sha256sum -c rpgdeck-<version>-checksums.txt
```

The resulting binaries are traceable by commit and build time even without a semantic version tag.

## CI releases

`.github/workflows/release.yml` runs `make check` and `make release` on either:

- a push of a `v*` tag, or
- a manual `workflow_dispatch` run.

Both paths upload the versioned binaries, checksum file, and release notes as workflow artifacts. Tag builds additionally publish a GitHub release and attach the binaries and checksum file. Manual runs stop at the workflow artifacts and do not create a release. Tags containing a hyphen (for example `v0.1.0-rc.1`) are published as GitHub prereleases.

The workflow never contacts an update service. It only writes local build metadata and uploads the files it just produced.

## Semantic version tags

Tags are optional. When a release deserves a stable version, tag it:

```bash
git tag -a v0.1.0 -m "v0.1.0"
make release
```

`git describe` then embeds `v0.1.0` (or `v0.1.0-N-gHASH` after later commits). The build number still tells the story; the tag adds a human milestone.

## Runtime notes

- Linux builds are dynamically linked against GTK3 and WebKitGTK 4.1 (`webkit2_41` build tag). On Debian/Ubuntu the runtime packages are `libgtk-3-0` and `libwebkit2gtk-4.1-0`; build-time development packages are `libgtk-3-dev` and `libwebkit2gtk-4.1-dev`. `rpgdeck -version` still needs those shared libraries present because the binary links them at load time.
- Windows builds use the WebView2 Evergreen Runtime, which ships with current Windows 10/11 installations. It is not bundled into the binary; users on stripped-down systems may need the WebView2 Runtime installer from Microsoft.
- The binary ships with the starter cartridge embedded. External cartridges are optional overrides.
- Supported release targets are `linux/amd64` and `windows/amd64`, built from an `amd64` Linux host with `x86_64-w64-mingw32-gcc` for the Windows cross-build.

## No auto-update

rpgdeck never checks for updates, phones home, or fetches version metadata. Version information comes only from the values embedded at build time. Keep it that way.

## Future packaging

Out of scope for v0.1: AppImage/deb packaging, code signing, and auto-update behavior.
