# `rpgdeck` — Initial Specification (v0.1 Solo Loop -> v1.0.0)

## 1. Vision & Design Philosophy

`rpgdeck` is a lightweight, offline-first desktop and mobile-friendly tabletop RPG workbench built with **Go** and **Wails**. It bridges the gap between high-prep virtual tabletops and text-only random generators by providing a **player-facing exploration board**, **automated resource/faction clocks**, and **hot-swappable "Rules-as-Data" TOML cartridges**.

* **Core Sensibility:** Sleek, dark-mode, high information density, 1px structural borders, monospace telemetry readouts, and zero visual bloat—even on compact viewports.
* **Single Binary, Zero Cloud:** Distributed as a self-contained cross-platform binary using pure-Go SQLite (`modernc.org/sqlite`).
* **Three Play Modes, One Engine:**
1. **Solo Mode (v0.1 Priority):** Integrated exploration board, Yes/No + Spark Oracles, and a Spoiler-Mask toggle to hide generated hex secrets until scouted.
2. **GM + Player Dual Window (v0.2):** Native Wails secondary window synced via Go events, exposing only revealed hexes, public rumours, and visible clocks.
3. **Local Companion View (v0.3):** Optional embedded HTTP/WebSocket view for players on tablets/phones at the physical table.



---

## 2. Visual Wireframes

### Desktop / Solo & GM Layout (`>= 768px`)

![mockup](assets/mockup.webp)

### Mobile / Compact Viewport Layout (`< 768px`)

---

## 3. System Architecture & Data Flow

```mermaid
flowchart TD
    subgraph UI["Frontend (Wails Webview / Responsive CSS Grid)"]
        Map["SVG Axial Hex Board"]
        Leads["Rumours & Progress Clocks"]
        Oracle["Dice, Oracle & Hex Generator"]
        Log["Chronological Session Log"]
    end

    subgraph Core["Go Backend Engine (rpgdeck/internal)"]
        AppService["Wails App Service / Event Bus"]
        HexEngine["Axial Hex & Fog-of-War Engine"]
        RuleEngine["TOML Cartridge & Dice/Table Evaluator"]
        ClockEngine["Watch, Supply & Faction Clock Ticker"]
        Repo["SQLite Repository (modernc.org/sqlite)"]
    end

    subgraph Storage["Local Filesystem"]
        DB[("campaign.sqlite")]
        Cartridges["cartridges/*.toml"]
        Exports["exports/session_*.md"]
    end

    UI <-->|"Wails Bindings & Events"| AppService
    AppService --> HexEngine
    AppService --> RuleEngine
    AppService --> ClockEngine
    HexEngine <--> Repo
    ClockEngine <--> Repo
    RuleEngine <--> Cartridges
    Repo <--> DB
    AppService --> Exports

```

### Core SQLite Schema (`v0.1`)

```mermaid
erDiagram
    CAMPAIGNS ||--o{ HEXES : contains
    CAMPAIGNS ||--o{ CLOCKS : tracks
    CAMPAIGNS ||--o{ RUMOURS : lists
    CAMPAIGNS ||--o{ SESSION_LOG : records

    CAMPAIGNS {
        string id PK
        string name
        string active_cartridge
        int world_day
        int world_watch
        int party_q
        int party_r
    }
    HEXES {
        string campaign_id PK, FK
        int q PK
        int r PK
        string state "fogged | rumoured | revealed"
        string terrain
        string color "optional #rgb or #rrggbb"
        string landmark
        string encounter_gm
        bool encounter_revealed
        string notes
    }
    CLOCKS {
        string id PK
        string campaign_id FK
        string name
        string category "supply | faction | danger"
        int current
        int max
        bool player_visible
    }
    RUMOURS {
        string id PK
        string campaign_id FK
        int target_q
        int target_r
        string title
        string stakes
        string status "active | resolved | expired"
    }
    SESSION_LOG {
        int id PK
        string campaign_id FK
        string timestamp
        string entry_type "move | roll | oracle | clock | note"
        string summary
        string details_json
    }

```

---

## 4. Development Sequence & Testing Gates

Each stage must pass both **Automated Verification** and **User Acceptance Testing (UAT)** before advancing.

```mermaid
flowchart LR
    S1["Stage 1: Headless Go Engine"] --> G1{"Gate 1: go test ./internal/..."}
    G1 --> S2["Stage 2: Wails Shell & SVG Board"]
    S2 --> G2{"Gate 2: UI Binding & Grid Check"}
    G2 --> S3["Stage 3: Solo Exploration Loop"]
    S3 --> G3{"Gate 3: State & Clock Integration"}
    G3 --> S4["Stage 4: Dogfooding & v0.1 Tag"]

```

### Stage 1: Headless Go Engine & SQLite Persistence

* **Scope:** SQLite migrations, `Campaign`/`Hex`/`Clock`/`Log` repositories, axial hex math (distance, neighbors, coordinate formatting), dice parser (`NdS+M`, `3d6<=T` margin calculation), 5-tier Yes/No Oracle, and `starter.toml` table loader with `{table:ref}` recursion guard.
* **Automated Gate:**
* Table-driven Go unit tests (`go test -race ./...`) covering dice edge cases, circular table reference protection, hex neighbor math, and SQLite CRUD using `:memory:` databases.
* Minimum 80% coverage across `internal/engine` and `internal/dice`.


* **Human UAT Gate:** Review `starter.toml` schema readability and inspect sample CLI/test output for oracle and hex generation tone.

### Stage 2: Wails Shell & Information-Dense Frontend

* **Scope:** Wails initialization, three-pane desktop CSS Grid + `< 768px` bottom-tab responsive layout, interactive 7x7 flat-top SVG hex map, and live Session Log panel wired to Go bindings.
* **Automated Gate:**
* Frontend TypeScript typecheck (`tsc --noEmit`) and zero console errors on Wails dev boot.
* Go integration test verifying every Wails-bound service method cleanly serializes to JSON.


* **Human UAT Gate:** Visual check of information density (no oversized padding/buttons), legibility on dark background, and clean collapse on narrow window widths.

### Stage 3: The Solo Exploration Loop

* **Scope:** Party token placement, adjacent hex movement (`1 Watch` cost), automated clock ticking (`Torches/Supply`), terrain-weighted encounter checks, and Spoiler-Masked hex stocking (`[Reveal Encounter]`).
* **Automated Gate:**
* End-to-end backend state test simulating 10 consecutive hex moves: verifying watch/day rollover, clock segment increments, encounter trigger recording, and fog-of-war state transitions in SQLite.


* **Human UAT Gate:** Click through a 5-move exploration sequence in the GUI to verify flow, pacing, and spoiler-mask behavior.

### Stage 4: Playtest Polish & Markdown Export

* **Scope:** One-click `.md` session log export, bug fixes from solo playtesting, and tagging `v0.1.0`.
* **Automated Gate:** Golden-file test verifying Markdown export formatting against sample `session_log` rows.
* **Human UAT Gate:** Complete a 30-minute solo session using only `rpgdeck` and review the exported Markdown log.

---

## 5. AI Agent Operating Guidelines ("Free, Not Wild")

To minimize human micro-management while preventing architectural drift or dependency bloat, any coding agent operating in this repository must follow these rules:

### Autonomous Zone (Agent Runs Free)

* **Implementation Details:** Writing Go packages, SQLite queries, table-driven tests, SVG geometry calculations, and CSS Grid rules within the established architecture.
* **Refactoring & Bug Fixes:** Splitting large files, improving error messages, and fixing failing tests without asking permission.
* **Test Scaffolding:** Creating test fixtures, mock TOML cartridges, and `:memory:` SQLite test helpers.

### Hard Guardrails (Requires Explicit Human Sign-Off)

1. **Zero Unapproved Dependencies:** Do not add new Go modules or npm packages (no UI component libraries, no Tailwind, no ORMs) without approval. Stick to Go stdlib, Wails, `modernc.org/sqlite`, and a single lightweight TOML parser (`[github.com/BurntSushi/toml](https://github.com/BurntSushi/toml)`).
2. **Schema & Cartridge Contract Changes:** Any alteration to SQLite table columns or `starter.toml` top-level keys must be proposed before modifying code.
3. **UI Aesthetic Constraints:** Never introduce rounded card shadows, large hero headers, or multi-step modals. Keep controls compact, flat, and keyboard/mouse efficient.
4. **Scope Fence:** Do not implement v0.2+ features (second Player Window, LAN HTTP server, character sheet builders) during v0.1 stages.
5. **Synthetic Scars (`SCARS.md`):** Whenever a bug or edge case is resolved after failing once, append a concise entry to `SCARS.md` in the repo root so future agent runs do not repeat the mistake.
