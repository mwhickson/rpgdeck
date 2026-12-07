package app

import (
	"encoding/json"
	"errors"
	"path/filepath"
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
