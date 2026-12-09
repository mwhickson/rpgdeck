# v0.1 Solo Playtest Checklist

Timebox: 30 minutes of actual play, plus setup. The goal is to prove the solo loop works end to end on your machine and that the exported Markdown reads back cleanly.

Record the build identity before you start; it appears in the topbar and from `rpgdeck -version`.

Release candidate: <https://github.com/mwhickson/rpgdeck/releases/tag/v0.1.0-rc.2> (or the newest `v0.1.0-rc.*` prerelease).

## Setup

Pick one path.

### From source

```bash
git pull
make check
make run ARGS="-data /tmp/rpgdeck-playtest"
```

### From a release artifact

Download the Linux or Windows binary and its checksum file from the GitHub release, then verify:

```bash
cd ~/Downloads
sha256sum -c rpgdeck-<version>-checksums.txt
./rpgdeck-<version>-linux-amd64 -data /tmp/rpgdeck-playtest
```

Windows: run the `.exe` from a terminal or Explorer. Use `-data` to keep the playtest database separate if you like.

## Launch and identity

- [ ] Window opens without a console error.
- [ ] Campaign name is `Frontier Sandbox`.
- [ ] Cartridge name shows `Frontier Starter (Demo)` and its ID.
- [ ] Build version in the topbar matches `rpgdeck -version`.
- [ ] World clock starts at day 01, watch 01/03.
- [ ] No cartridge warning banner on a fresh data directory.

## Board and fog

- [ ] The SVG board shows the full radius-3 hex grid with readable labels.
- [ ] The party marker sits on the starting hex.
- [ ] Revealed tiles use the cartridge terrain colour; fogged tiles stay neutral.
- [ ] `SPOILERS: MASKED` is the default.
- [ ] Selecting a fogged hex masks its generated terrain, landmark, and encounter in the inspector, even if it was stocked early.
- [ ] Clicking a hex selects it. Only `REVEAL HEX` or moving the party changes its state; the spoiler toggle is a display switch, not a reveal action.

## Movement loop

Move at least five times through adjacent hexes.

- [ ] Moving to a non-adjacent hex is rejected; the party does not move.
- [ ] Each valid move spends one watch and reveals the destination.
- [ ] Day rolls over after watch 03; the clock returns to watch 01 and increments the day.
- [ ] `Torches / Rations` advances each watch and clamps at 6/6.
- [ ] `Warden Patrols` advances only on day rollover and clamps at 6/6.
- [ ] The session log records each move with destination, day, and watch.
- [ ] Movement-triggered encounters appear on the revealed hex and in the log.

## Stocking, reveal, spoiler, and notes

- [ ] `ROLL ENCOUNTER` stocks a selected fogged hex without revealing it.
- [ ] `REVEAL HEX` marks the hex revealed and exposes its stored encounter.
- [ ] Toggling `SPOILERS: OPEN` shows hidden hex content in the inspector; toggling back masks it.
- [ ] The spoiler setting returns to masked after restarting the app.
- [ ] The session log never shows an `; encounter:` tail while spoilers are masked.
- [ ] Selecting a hex shows labeled `HEX`, `STATE`, `TERRAIN`, `LANDMARK`, and `ENCOUNTER` rows rather than colon-delimited CAPS text.
- [ ] The notes editor accepts Markdown, `SAVE NOTE` persists it, and the session log records the save.
- [ ] Clearing a note logs the clear and leaves the hex otherwise intact.

## Clocks, rumours, and board reset

- [ ] Each clock has `-` and `+` controls that clamp at `0` and `max`.
- [ ] Clock changes append a `Clock` entry to the session log.
- [ ] `RESOLVE` on a rumour removes it from the active list and logs the resolution.
- [ ] `RESET BOARD` arms to `CONFIRM RESET`, then re-rolls the board on the second click.
- [ ] A reset returns the party to the start hex, resets day/watch and the seed clocks, and keeps hex notes, rumours, and the session log.
- [ ] Reopening the app after a reset preserves the new board.

## Dice, oracle, and watch check

- [ ] `ROLL` with `3d6` returns rolls and a total and appends a log entry.
- [ ] The oracle select is populated from the cartridge tiers, and the selected option text is readable against the dark background.
- [ ] `ORACLE` returns a result and logs it.
- [ ] `WATCH CHECK` rolls the cartridge watch chance, logs the check, and does not spend a watch.

## Export

- [ ] `EXPORT MD` shows an absolute path under `<data-dir>/exports/`.
- [ ] The file exists and opens in a text editor.
- [ ] The header contains campaign name, cartridge identity/hash, day/watch, and the session log heading.
- [ ] Entry types render distinctly (`Move`, `Roll`, `Oracle`, `Clock`, `Note`).
- [ ] Move entries include from/to and day/watch details; triggered encounters appear under the move.
- [ ] Hex-note entries render the Markdown note body; clock and rumour entries render structured lines.
- [ ] Markdown special characters in summaries render literally.

## Restart persistence

- [ ] Close the app and reopen it with the same `-data` directory.
- [ ] Party position, day/watch, clocks, revealed hexes, and the session log persist.
- [ ] No duplicate campaign or duplicate seed data is created.
- [ ] The export after restart contains the prior entries in order.

## Optional: cartridge mismatch

- [ ] Copy the embedded starter cartridge to an external TOML, run with `-cartridge`, and change a table value.
- [ ] Relaunch: the warning banner appears and offers `CONTINUE WITH NEW CARTRIDGE` or `START NEW CAMPAIGN`.
- [ ] Continuing keeps saved hex content unchanged; starting new replaces the campaign.

## The 30-minute session

- [ ] Play continuously for 30 minutes.
- [ ] Afterward, export the log and read it back as if it were your only record.
- [ ] Note any moment where you had to guess what the app expected, or where the log was ambiguous.

## How the v0.1 model works

- **Watches:** a day has three watches. Each valid move spends one. Watch 03 rolls into day + 1, watch 01.
- **Clocks:** supply clocks advance every watch; faction clocks advance on day rollover. Both stop at `max`. The `-`/`+` buttons are a manual override for table rulings, not a replacement for the automatic ticks.
- **Rumours:** the seed campaign starts with two active leads. `RESOLVE` marks a lead resolved and drops it from the active list; there is no discovered-rumour workflow in v0.1.
- **Spoiler toggle:** a display mask for the solo log and inspector. It does not reveal hexes. Use `REVEAL HEX` (stock without moving) or `MOVE PARTY HERE` to change state.
- **Board structure:** fixed radius-3 axial grid (37 hexes). Configurable board sizes and cartridge-defined maps are post-v0.1.
- **Reset semantics:** `RESET BOARD` re-rolls the currently loaded cartridge. It does not re-read the cartridge file; reloading an edited external TOML is tracked in `ISSUE-0016`.

## Sign-off

- Build version:
- Commit:
- OS and runtime (Linux WebKitGTK / Windows WebView2):
- Export file:
- Bugs or friction:
- Verdict: ready for v0.1 / needs fixes (list issues)
