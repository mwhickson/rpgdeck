# rpgdeck

`rpgdeck` is a lightweight, offline-first desktop and mobile-friendly tabletop RPG workbench built with **Go** and **Wails**. It bridges the gap between high-prep virtual tabletops and text-only random generators by providing a **player-facing exploration board**, **automated resource/faction clocks**, and **hot-swappable "Rules-as-Data" TOML cartridges**.

* **Core Sensibility:** Sleek, dark-mode, high information density, 1px structural borders, monospace telemetry readouts, and zero visual bloat—even on compact viewports.
* **Single Binary, Zero Cloud:** Distributed as a self-contained cross-platform binary using pure-Go SQLite (`modernc.org/sqlite`).
* **Three Play Modes, One Engine:**
1. **Solo Mode (v0.1 Priority):** Integrated exploration board, Yes/No + Spark Oracles, and a Spoiler-Mask toggle to hide generated hex secrets until scouted.
2. **GM + Player Dual Window (v0.2):** Native Wails secondary window synced via Go events, exposing only revealed hexes, public rumours, and visible clocks.
3. **Local Companion View (v0.3):** Optional embedded HTTP/WebSocket view for players on tablets/phones at the physical table.

![mockup](docs/assets/mockup.webp)

## Running

```bash
go run -tags 'production webkit2_41' .
```

## Building

```bash
go build ./...
```

## Testing

```bash
go test -race -v ./...
```
