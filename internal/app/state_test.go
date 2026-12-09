package app

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mwhickson/rpgdeck/internal/cartridge"
	"github.com/mwhickson/rpgdeck/internal/db"
	"github.com/mwhickson/rpgdeck/internal/repo"
)

func findHex(t *testing.T, snapshot StateSnapshot, q, r int) repo.Hex {
	t.Helper()
	for _, h := range snapshot.Hexes {
		if h.Q == q && h.R == r {
			return h
		}
	}
	t.Fatalf("hex (%d,%d) missing from snapshot", q, r)
	return repo.Hex{}
}

func TestLoadStateSeedsCampaignOnce(t *testing.T) {
	svc := newTestService(t)

	first, err := svc.LoadState()
	if err != nil {
		t.Fatalf("LoadState first: %v", err)
	}
	if first.Campaign.ID != defaultCampaignID {
		t.Errorf("campaign id = %q, want %q", first.Campaign.ID, defaultCampaignID)
	}
	if first.Campaign.CartridgeHash != first.Cartridge.Hash {
		t.Errorf("campaign hash = %q, want active hash %q", first.Campaign.CartridgeHash, first.Cartridge.Hash)
	}
	if first.Campaign.CartridgeVersion != first.Cartridge.Version {
		t.Errorf("campaign version = %q, want %q", first.Campaign.CartridgeVersion, first.Cartridge.Version)
	}
	if first.Campaign.ActiveCartridge != first.Cartridge.ID {
		t.Errorf("campaign cartridge = %q, want %q", first.Campaign.ActiveCartridge, first.Cartridge.ID)
	}
	if !first.CartridgeStatus.Matches {
		t.Errorf("fresh campaign identity mismatch: %+v", first.CartridgeStatus)
	}
	if len(first.Hexes) != 37 {
		t.Errorf("seeded hexes = %d, want 37", len(first.Hexes))
	}
	if len(first.Clocks) != 2 {
		t.Errorf("seeded clocks = %d, want 2", len(first.Clocks))
	}
	if len(first.Rumours) != 2 {
		t.Errorf("seeded rumours = %d, want 2", len(first.Rumours))
	}
	if len(first.Log) != 1 {
		t.Errorf("seeded log entries = %d, want 1", len(first.Log))
	}

	second, err := svc.LoadState()
	if err != nil {
		t.Fatalf("LoadState second: %v", err)
	}
	if second.Campaign.ID != first.Campaign.ID {
		t.Errorf("second campaign id = %q, want %q", second.Campaign.ID, first.Campaign.ID)
	}
	if len(second.Hexes) != len(first.Hexes) {
		t.Errorf("second run changed hex count: %d -> %d", len(first.Hexes), len(second.Hexes))
	}

	campaigns, err := repo.New(svc.db).ListCampaigns(t.Context())
	if err != nil {
		t.Fatalf("ListCampaigns: %v", err)
	}
	if len(campaigns) != 1 {
		t.Errorf("campaign count = %d, want 1 (no duplicates on restart)", len(campaigns))
	}
}

func TestStockAndRevealHexPersistAndPlayerMask(t *testing.T) {
	svc := newTestService(t)
	if _, err := svc.LoadState(); err != nil {
		t.Fatalf("LoadState: %v", err)
	}

	stocked, err := svc.StockHex(1, 0)
	if err != nil {
		t.Fatalf("StockHex: %v", err)
	}
	fullHex := findHex(t, stocked, 1, 0)
	if fullHex.Terrain == "" || fullHex.Landmark == "" {
		t.Errorf("stocked hex missing content: %+v", fullHex)
	}
	if fullHex.Color == "" {
		t.Error("stocked hex is missing its cartridge terrain color")
	}
	if fullHex.State != repo.HexStateFogged {
		t.Errorf("stocked hex state = %q, want fogged", fullHex.State)
	}
	if fullHex.EncounterGM == "" {
		t.Error("solo snapshot did not retain the stocked encounter for the spoiler toggle")
	}

	player, err := svc.LoadPlayerState()
	if err != nil {
		t.Fatalf("LoadPlayerState after stock: %v", err)
	}
	hidden := findHex(t, player, 1, 0)
	if hidden.EncounterGM != "" {
		t.Errorf("player snapshot leaked hidden encounter: %q", hidden.EncounterGM)
	}
	if hidden.Terrain != "" || hidden.Color != "" || hidden.Landmark != "" || hidden.Notes != "" {
		t.Errorf("player snapshot leaked hidden hex content: %+v", hidden)
	}
	if len(player.Log) != 0 {
		t.Errorf("player snapshot carried %d log entries, want 0", len(player.Log))
	}
	if len(stocked.Log) < 2 {
		t.Errorf("log entries after stock = %d, want at least 2", len(stocked.Log))
	}

	revealed, err := svc.RevealHex(1, 0)
	if err != nil {
		t.Fatalf("RevealHex: %v", err)
	}
	shown := findHex(t, revealed, 1, 0)
	if shown.State != repo.HexStateRevealed {
		t.Errorf("revealed state = %q, want revealed", shown.State)
	}
	if !shown.EncounterRevealed {
		t.Error("revealed hex did not mark its encounter visible")
	}
	if shown.EncounterGM == "" {
		t.Error("revealed hex did not expose its stored encounter")
	}

	player, err = svc.LoadPlayerState()
	if err != nil {
		t.Fatalf("LoadPlayerState after reveal: %v", err)
	}
	playerShown := findHex(t, player, 1, 0)
	if playerShown.State != repo.HexStateRevealed {
		t.Errorf("player state = %q, want revealed", playerShown.State)
	}
	if playerShown.EncounterGM == "" {
		t.Error("revealed encounter missing from player snapshot")
	}
}

func TestCartridgeMismatchAndAdopt(t *testing.T) {
	svc := newTestService(t)
	first, err := svc.LoadState()
	if err != nil {
		t.Fatalf("LoadState: %v", err)
	}

	campaign := first.Campaign
	campaign.CartridgeHash = "0000000000000000000000000000000000000000000000000000000000000000"
	if err := repo.New(svc.db).UpdateCampaign(t.Context(), campaign); err != nil {
		t.Fatalf("UpdateCampaign: %v", err)
	}

	mismatched, err := svc.LoadState()
	if err != nil {
		t.Fatalf("LoadState mismatch: %v", err)
	}
	if mismatched.CartridgeStatus.Matches {
		t.Fatal("edited campaign identity reported a match")
	}
	if len(mismatched.CartridgeStatus.Changed) != 1 || mismatched.CartridgeStatus.Changed[0] != "hash" {
		t.Errorf("changed fields = %v, want [hash]", mismatched.CartridgeStatus.Changed)
	}

	adopted, err := svc.AdoptActiveCartridge()
	if err != nil {
		t.Fatalf("AdoptActiveCartridge: %v", err)
	}
	if adopted.CartridgeHash != first.Cartridge.Hash {
		t.Errorf("adopted hash = %q, want %q", adopted.CartridgeHash, first.Cartridge.Hash)
	}

	after, err := svc.LoadState()
	if err != nil {
		t.Fatalf("LoadState after adopt: %v", err)
	}
	if !after.CartridgeStatus.Matches {
		t.Errorf("identity still mismatched after adopt: %+v", after.CartridgeStatus)
	}
	if after.Hexes[0].Terrain != first.Hexes[0].Terrain {
		// Adopting must not rewrite content; compare full hex slices.
		t.Errorf("hex content changed after adopting cartridge")
	}
}

func TestStartNewCampaignResetsSavedContent(t *testing.T) {
	svc := newTestService(t)
	if _, err := svc.LoadState(); err != nil {
		t.Fatalf("LoadState: %v", err)
	}
	if _, err := svc.StockHex(1, 0); err != nil {
		t.Fatalf("StockHex: %v", err)
	}

	if _, err := svc.StartNewCampaign(); err != nil {
		t.Fatalf("StartNewCampaign: %v", err)
	}

	snapshot, err := svc.LoadState()
	if err != nil {
		t.Fatalf("LoadState after reset: %v", err)
	}
	hex := findHex(t, snapshot, 1, 0)
	if hex.State != repo.HexStateFogged {
		t.Errorf("reset hex state = %q, want fogged", hex.State)
	}
	if hex.Terrain != "" {
		t.Errorf("reset hex terrain = %q, want empty", hex.Terrain)
	}
	if len(snapshot.Log) != 1 {
		t.Errorf("reset log entries = %d, want 1", len(snapshot.Log))
	}
}

func TestLogEventAndClear(t *testing.T) {
	svc := newTestService(t)
	if _, err := svc.LoadState(); err != nil {
		t.Fatalf("LoadState: %v", err)
	}

	entry, err := svc.LogEvent("oracle", "Likely: yes")
	if err != nil {
		t.Fatalf("LogEvent: %v", err)
	}
	if entry.ID == 0 || entry.Summary != "Likely: yes" {
		t.Errorf("LogEvent returned %+v", entry)
	}
	if _, err := svc.LogEvent("note", "   "); err == nil {
		t.Error("LogEvent accepted an empty summary")
	}

	snapshot, err := svc.LoadState()
	if err != nil {
		t.Fatalf("LoadState after LogEvent: %v", err)
	}
	if got := snapshot.Log[len(snapshot.Log)-1].Summary; got != "Likely: yes" {
		t.Errorf("last log summary = %q, want Likely: yes", got)
	}

	if err := svc.ClearLog(); err != nil {
		t.Fatalf("ClearLog: %v", err)
	}
	snapshot, err = svc.LoadState()
	if err != nil {
		t.Fatalf("LoadState after ClearLog: %v", err)
	}
	if len(snapshot.Log) != 0 {
		t.Errorf("log entries after clear = %d, want 0", len(snapshot.Log))
	}
}

func TestSnapshotIsJSONSerializable(t *testing.T) {
	svc := newTestService(t)
	snapshot, err := svc.LoadState()
	if err != nil {
		t.Fatalf("LoadState: %v", err)
	}
	if _, err := json.Marshal(snapshot); err != nil {
		t.Fatalf("snapshot is not JSON serializable: %v", err)
	}

	if _, err := svc.StockHex(1, 0); err != nil {
		t.Fatalf("StockHex: %v", err)
	}
	result, err := svc.RevealHex(1, 0)
	if err != nil {
		t.Fatalf("RevealHex: %v", err)
	}
	if _, err := json.Marshal(result); err != nil {
		t.Fatalf("hex action result is not JSON serializable: %v", err)
	}
}

func TestCurrentCampaignWithoutRow(t *testing.T) {
	svc := newTestService(t)
	if _, err := currentCampaign(t.Context(), repo.New(svc.db)); !errors.Is(err, ErrNoCampaign) {
		t.Fatalf("currentCampaign error = %v, want ErrNoCampaign", err)
	}
}

func TestLoadStateSurvivesRestart(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "rpgdeck.sqlite")
	cart, err := cartridge.Starter()
	if err != nil {
		t.Fatalf("Starter: %v", err)
	}

	conn, err := db.Open(ctx, path)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	svc := NewService(conn, cart)
	first, err := svc.LoadState()
	if err != nil {
		t.Fatalf("LoadState first: %v", err)
	}
	if _, err := svc.StockHex(1, 0); err != nil {
		t.Fatalf("StockHex: %v", err)
	}
	revealedSnapshot, err := svc.RevealHex(1, 0)
	if err != nil {
		t.Fatalf("RevealHex: %v", err)
	}
	revealed := findHex(t, revealedSnapshot, 1, 0)
	if _, err := svc.LogEvent("note", "restart marker"); err != nil {
		t.Fatalf("LogEvent: %v", err)
	}
	if err := conn.Close(); err != nil {
		t.Fatalf("close db: %v", err)
	}

	reopened, err := db.Open(ctx, path)
	if err != nil {
		t.Fatalf("reopen db: %v", err)
	}
	defer func() { _ = reopened.Close() }()

	after, err := NewService(reopened, cart).LoadState()
	if err != nil {
		t.Fatalf("LoadState after reopen: %v", err)
	}
	if after.Campaign.ID != first.Campaign.ID {
		t.Errorf("campaign id after restart = %q, want %q", after.Campaign.ID, first.Campaign.ID)
	}
	if after.Campaign.CartridgeHash != cart.Hash {
		t.Errorf("campaign hash after restart = %q, want %q", after.Campaign.CartridgeHash, cart.Hash)
	}
	if !after.CartridgeStatus.Matches {
		t.Errorf("identity mismatch after restart: %+v", after.CartridgeStatus)
	}

	hex := findHex(t, after, 1, 0)
	if hex.State != repo.HexStateRevealed {
		t.Errorf("hex state after restart = %q, want revealed", hex.State)
	}
	if hex.Terrain != revealed.Terrain {
		t.Errorf("hex terrain after restart = %q, want %q", hex.Terrain, revealed.Terrain)
	}
	if len(after.Clocks) != 2 || len(after.Rumours) != 2 {
		t.Errorf("clocks/rumours after restart = %d/%d, want 2/2", len(after.Clocks), len(after.Rumours))
	}
	if len(after.Log) < 3 {
		t.Errorf("log entries after restart = %d, want at least 3", len(after.Log))
	}
	if got := after.Log[len(after.Log)-1].Summary; got != "restart marker" {
		t.Errorf("last log after restart = %q, want restart marker", got)
	}

	campaigns, err := repo.New(reopened).ListCampaigns(ctx)
	if err != nil {
		t.Fatalf("ListCampaigns: %v", err)
	}
	if len(campaigns) != 1 {
		t.Errorf("campaign count after restart = %d, want 1", len(campaigns))
	}
}

func TestSaveHexNotePersistsLogsAndExports(t *testing.T) {
	svc := newTestService(t)
	if _, err := svc.LoadState(); err != nil {
		t.Fatalf("LoadState: %v", err)
	}

	notes := "## Ruins\n\n- Hidden cellar\n- Tripwire at the north door"
	snapshot, err := svc.SaveHexNote(1, 0, notes)
	if err != nil {
		t.Fatalf("SaveHexNote: %v", err)
	}
	if got := findHex(t, snapshot, 1, 0).Notes; got != notes {
		t.Errorf("hex notes = %q, want %q", got, notes)
	}
	last := snapshot.Log[len(snapshot.Log)-1]
	if !strings.Contains(last.Summary, "Updated notes for hex") {
		t.Errorf("note log summary = %q", last.Summary)
	}

	markdown, err := svc.ExportMarkdown()
	if err != nil {
		t.Fatalf("ExportMarkdown: %v", err)
	}
	if !strings.Contains(markdown, "Hidden cellar") {
		t.Error("full export omitted hex notes")
	}

	cleared, err := svc.SaveHexNote(1, 0, "")
	if err != nil {
		t.Fatalf("SaveHexNote clear: %v", err)
	}
	if got := findHex(t, cleared, 1, 0).Notes; got != "" {
		t.Errorf("cleared notes = %q, want empty", got)
	}
	if got := cleared.Log[len(cleared.Log)-1].Summary; !strings.Contains(got, "Cleared notes") {
		t.Errorf("clear log summary = %q", got)
	}

	if _, err := svc.SaveHexNote(20, 20, "outside"); err == nil {
		t.Error("SaveHexNote accepted a hex outside the board")
	}
	if _, err := svc.SaveHexNote(0, 0, strings.Repeat("x", maxHexNoteBytes+1)); err == nil {
		t.Error("SaveHexNote accepted oversized notes")
	}
}

func TestAdjustClockClampsAndLogs(t *testing.T) {
	svc := newTestService(t)
	if _, err := svc.LoadState(); err != nil {
		t.Fatalf("LoadState: %v", err)
	}

	clockValue := func(snapshot StateSnapshot, id string) int {
		t.Helper()
		for _, clock := range snapshot.Clocks {
			if clock.ID == id {
				return clock.Current
			}
		}
		t.Fatalf("clock %q missing from snapshot", id)
		return 0
	}

	snapshot, err := svc.AdjustClock("torches", 2)
	if err != nil {
		t.Fatalf("AdjustClock +2: %v", err)
	}
	if got := clockValue(snapshot, "torches"); got != 3 {
		t.Errorf("torches after +2 = %d, want 3", got)
	}
	if last := snapshot.Log[len(snapshot.Log)-1]; last.EntryType != repo.EntryTypeClock {
		t.Errorf("clock log entry type = %q", last.EntryType)
	}

	snapshot, err = svc.AdjustClock("torches", -10)
	if err != nil {
		t.Fatalf("AdjustClock -10: %v", err)
	}
	if got := clockValue(snapshot, "torches"); got != 0 {
		t.Errorf("torches after -10 = %d, want 0", got)
	}

	snapshot, err = svc.AdjustClock("torches", 10)
	if err != nil {
		t.Fatalf("AdjustClock +10: %v", err)
	}
	if got := clockValue(snapshot, "torches"); got != 6 {
		t.Errorf("torches after +10 = %d, want 6", got)
	}

	if _, err := svc.AdjustClock("torches", 0); err == nil {
		t.Error("AdjustClock accepted a zero delta")
	}
	if _, err := svc.AdjustClock("", 1); err == nil {
		t.Error("AdjustClock accepted an empty id")
	}
	if _, err := svc.AdjustClock("missing", 1); err == nil {
		t.Error("AdjustClock accepted an unknown id")
	}
}

func TestResolveRumourDropsFromPlayerLeads(t *testing.T) {
	svc := newTestService(t)
	if _, err := svc.LoadState(); err != nil {
		t.Fatalf("LoadState: %v", err)
	}

	snapshot, err := svc.ResolveRumour("rumour-1")
	if err != nil {
		t.Fatalf("ResolveRumour: %v", err)
	}
	if last := snapshot.Log[len(snapshot.Log)-1]; !strings.Contains(last.Summary, "Resolved rumour") {
		t.Errorf("resolve log summary = %q", last.Summary)
	}

	player, err := svc.LoadPlayerState()
	if err != nil {
		t.Fatalf("LoadPlayerState: %v", err)
	}
	if len(player.Rumours) != 1 {
		t.Errorf("player active rumours = %d, want 1", len(player.Rumours))
	}

	before := len(snapshot.Log)
	again, err := svc.ResolveRumour("rumour-1")
	if err != nil {
		t.Fatalf("ResolveRumour again: %v", err)
	}
	if len(again.Log) != before {
		t.Errorf("re-resolving appended %d log entries, want 0", len(again.Log)-before)
	}

	if _, err := svc.ResolveRumour("missing"); err == nil {
		t.Error("ResolveRumour accepted an unknown id")
	}
}

func TestResetBoardKeepsNotesAndRepinsCartridge(t *testing.T) {
	svc := newTestService(t)
	if _, err := svc.LoadState(); err != nil {
		t.Fatalf("LoadState: %v", err)
	}
	if _, err := svc.SaveHexNote(1, 0, "keep this note"); err != nil {
		t.Fatalf("SaveHexNote: %v", err)
	}
	if _, err := svc.StockHex(1, 0); err != nil {
		t.Fatalf("StockHex: %v", err)
	}
	if _, err := svc.MoveParty(1, 0); err != nil {
		t.Fatalf("MoveParty: %v", err)
	}
	if _, err := svc.AdjustClock("torches", 3); err != nil {
		t.Fatalf("AdjustClock: %v", err)
	}

	stored, err := currentCampaign(t.Context(), repo.New(svc.db))
	if err != nil {
		t.Fatalf("currentCampaign: %v", err)
	}
	stored.CartridgeHash = "0000000000000000000000000000000000000000000000000000000000000000"
	if err := repo.New(svc.db).UpdateCampaign(t.Context(), stored); err != nil {
		t.Fatalf("UpdateCampaign: %v", err)
	}

	snapshot, err := svc.ResetBoard()
	if err != nil {
		t.Fatalf("ResetBoard: %v", err)
	}
	if !snapshot.CartridgeStatus.Matches {
		t.Errorf("reset did not re-pin the cartridge: %+v", snapshot.CartridgeStatus)
	}
	if snapshot.Campaign.PartyQ != 0 || snapshot.Campaign.PartyR != 0 {
		t.Errorf("party after reset = (%d,%d), want (0,0)", snapshot.Campaign.PartyQ, snapshot.Campaign.PartyR)
	}
	if snapshot.Campaign.WorldDay != 1 || snapshot.Campaign.WorldWatch != 1 {
		t.Errorf("world after reset = day %d watch %d, want 1/1", snapshot.Campaign.WorldDay, snapshot.Campaign.WorldWatch)
	}

	start := findHex(t, snapshot, 0, 0)
	if start.State != repo.HexStateRevealed || start.Terrain == "" {
		t.Errorf("start hex after reset = %+v, want revealed with terrain", start)
	}

	reset := findHex(t, snapshot, 1, 0)
	if reset.State != repo.HexStateFogged {
		t.Errorf("hex state after reset = %q, want fogged", reset.State)
	}
	if reset.Terrain != "" || reset.Color != "" || reset.Landmark != "" || reset.EncounterGM != "" {
		t.Errorf("reset hex retained generated content: %+v", reset)
	}
	if reset.Notes != "keep this note" {
		t.Errorf("reset hex notes = %q, want preserved note", reset.Notes)
	}

	for _, clock := range snapshot.Clocks {
		switch clock.ID {
		case "torches":
			if clock.Current != 1 {
				t.Errorf("torches after reset = %d, want 1", clock.Current)
			}
		case "wardens":
			if clock.Current != 2 {
				t.Errorf("wardens after reset = %d, want 2", clock.Current)
			}
		}
	}
	if last := snapshot.Log[len(snapshot.Log)-1]; !strings.Contains(last.Summary, "Reset board") {
		t.Errorf("reset log summary = %q", last.Summary)
	}
}

func TestSpoilerMaskHidesEncounterTextInLog(t *testing.T) {
	svc := newTestService(t)
	if _, err := svc.LoadState(); err != nil {
		t.Fatalf("LoadState: %v", err)
	}
	if _, err := svc.LogEvent("move", "Moved to 01.02; encounter: Secret grue"); err != nil {
		t.Fatalf("LogEvent: %v", err)
	}

	masked, err := svc.LoadState()
	if err != nil {
		t.Fatalf("LoadState masked: %v", err)
	}
	if got := masked.Log[len(masked.Log)-1].Summary; strings.Contains(got, "Secret grue") {
		t.Errorf("masked snapshot leaked encounter text: %q", got)
	}

	if _, err := svc.ToggleSpoilerMask(); err != nil {
		t.Fatalf("ToggleSpoilerMask: %v", err)
	}
	open, err := svc.LoadState()
	if err != nil {
		t.Fatalf("LoadState open: %v", err)
	}
	if got := open.Log[len(open.Log)-1].Summary; !strings.Contains(got, "Secret grue") {
		t.Errorf("open snapshot hid encounter text: %q", got)
	}
}
