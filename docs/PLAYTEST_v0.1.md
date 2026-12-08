# v0.1 Solo Playtest Checklist

Timebox: 30 minutes of actual play, plus setup. The goal is to prove the solo loop works end to end on your machine and that the exported Markdown reads back cleanly.

Record the build identity before you start; it appears in the topbar and from `rpgdeck -version`.

Release candidate: <https://github.com/mwhickson/rpgdeck/releases/tag/v0.1.0-rc.1>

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
- [ ] `SPOILERS: MASKED` is the default.
- [ ] Selecting a fogged hex shows terrain/landmark only if previously stocked; encounter text stays masked until revealed.

## Movement loop

Move at least five times through adjacent hexes.

- [ ] Moving to a non-adjacent hex is rejected; the party does not move.
- [ ] Each valid move spends one watch and reveals the destination.
- [ ] Day rolls over after watch 03; the clock returns to watch 01 and increments the day.
- [ ] `Torches / Rations` advances each watch and clamps at 6/6.
- [ ] `Warden Patrols` advances only on day rollover and clamps at 6/6.
- [ ] The session log records each move with destination, day, and watch.
- [ ] Movement-triggered encounters appear on the revealed hex and in the log.

## Stocking, reveal, and spoiler

- [ ] `ROLL ENCOUNTER` stocks a selected fogged hex without revealing it.
- [ ] `REVEAL HEX` marks the hex revealed and exposes its stored encounter.
- [ ] Toggling `SPOILERS: OPEN` shows hidden encounters in the inspector; toggling back masks them.
- [ ] The spoiler setting returns to masked after restarting the app.

## Dice, oracle, and watch check

- [ ] `ROLL` with `3d6` returns rolls and a total and appends a log entry.
- [ ] The oracle select is populated from the cartridge tiers; `ORACLE` returns a result and logs it.
- [ ] `WATCH CHECK` rolls the cartridge watch chance, logs the check, and does not spend a watch.

## Export

- [ ] `EXPORT MD` shows an absolute path under `<data-dir>/exports/`.
- [ ] The file exists and opens in a text editor.
- [ ] The header contains campaign name, cartridge identity/hash, day/watch, and the session log heading.
- [ ] Entry types render distinctly (`Move`, `Roll`, `Oracle`, `Clock`, `Note`).
- [ ] Move entries include from/to and day/watch details; triggered encounters appear under the move.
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

## Sign-off

- Build version:
- Commit:
- OS and runtime (Linux WebKitGTK / Windows WebView2):
- Export file:
- Bugs or friction:
- Verdict: ready for v0.1 / needs fixes (list issues)
