package app

import (
	"context"
	"encoding/json"
	"math/rand"
	"strings"
	"testing"

	"github.com/mwhickson/rpgdeck/internal/repo"
)

func findClock(t *testing.T, snapshot StateSnapshot, id string) repo.Clock {
	t.Helper()
	for _, c := range snapshot.Clocks {
		if c.ID == id {
			return c
		}
	}
	t.Fatalf("clock %q missing from snapshot", id)
	return repo.Clock{}
}

func TestMovePartyRejectsInvalidMoves(t *testing.T) {
	svc := newTestService(t)
	before, err := svc.LoadState()
	if err != nil {
		t.Fatalf("LoadState: %v", err)
	}

	for _, target := range [][2]int{{0, 0}, {2, 0}, {4, 0}, {0, -3}} {
		if _, err := svc.MoveParty(target[0], target[1]); err == nil {
			t.Errorf("MoveParty(%d,%d) succeeded, want an error", target[0], target[1])
		}
	}

	after, err := svc.LoadState()
	if err != nil {
		t.Fatalf("LoadState after rejected moves: %v", err)
	}
	if after.Campaign.WorldDay != before.Campaign.WorldDay || after.Campaign.WorldWatch != before.Campaign.WorldWatch {
		t.Errorf("rejected moves changed the clock: %+v -> %+v", before.Campaign, after.Campaign)
	}
	if after.Campaign.PartyQ != before.Campaign.PartyQ || after.Campaign.PartyR != before.Campaign.PartyR {
		t.Errorf("rejected moves changed the party position")
	}
	if len(after.Log) != len(before.Log) {
		t.Errorf("rejected moves appended log entries: %d -> %d", len(before.Log), len(after.Log))
	}
}

func TestTenMoveExplorationLoop(t *testing.T) {
	svc := newTestService(t)
	// Force every watch check to trigger so encounter recording is exercised
	// on every move.
	svc.cartridge.Meta.WatchEncounterChance = "1d2<=2"
	svc.rng = rand.New(rand.NewSource(42))

	snapshot, err := svc.LoadState()
	if err != nil {
		t.Fatalf("LoadState: %v", err)
	}

	path := [][2]int{
		{1, 0}, {1, -1}, {0, -1}, {-1, 0}, {-1, 1},
		{0, 1}, {0, 2}, {1, 1}, {2, 0}, {2, -1},
	}
	for i, step := range path {
		snapshot, err = svc.MoveParty(step[0], step[1])
		if err != nil {
			t.Fatalf("move %d to (%d,%d): %v", i+1, step[0], step[1], err)
		}
	}

	if snapshot.Campaign.WorldDay != 4 || snapshot.Campaign.WorldWatch != 2 {
		t.Errorf("day/watch = %d/%d, want 4/2", snapshot.Campaign.WorldDay, snapshot.Campaign.WorldWatch)
	}
	if snapshot.Campaign.PartyQ != 2 || snapshot.Campaign.PartyR != -1 {
		t.Errorf("party = (%d,%d), want (2,-1)", snapshot.Campaign.PartyQ, snapshot.Campaign.PartyR)
	}

	torches := findClock(t, snapshot, "torches")
	if torches.Current != torches.Max {
		t.Errorf("supply clock = %d/%d, want clamped at max", torches.Current, torches.Max)
	}
	wardens := findClock(t, snapshot, "wardens")
	if wardens.Current != 5 {
		t.Errorf("faction clock = %d, want 5 after three day rollovers", wardens.Current)
	}

	for _, step := range path {
		cell := findHex(t, snapshot, step[0], step[1])
		if cell.State != repo.HexStateRevealed {
			t.Errorf("hex (%d,%d) state = %q, want revealed", step[0], step[1], cell.State)
		}
		if cell.Terrain == "" || cell.Landmark == "" {
			t.Errorf("hex (%d,%d) was not stocked: %+v", step[0], step[1], cell)
		}
		if cell.EncounterGM == "" {
			t.Errorf("hex (%d,%d) missing triggered encounter", step[0], step[1])
		}
		if !cell.EncounterRevealed {
			t.Errorf("hex (%d,%d) encounter not marked visible", step[0], step[1])
		}
	}

	moves := 0
	for _, entry := range snapshot.Log {
		if entry.EntryType != repo.EntryTypeMove {
			continue
		}
		var details moveDetails
		if err := json.Unmarshal([]byte(entry.DetailsJSON), &details); err != nil {
			t.Fatalf("move details are not valid JSON: %v", err)
		}
		if !details.Encounter.Triggered {
			t.Errorf("move log recorded an untriggered encounter: %+v", details)
		}
		if details.Encounter.Encounter == "" {
			t.Errorf("triggered encounter has no text: %+v", details)
		}
		moves++
	}
	if moves != len(path) {
		t.Errorf("move log entries = %d, want %d", moves, len(path))
	}

	// Stock a fogged hex that the party never visited, then verify the
	// player-safe payload strips its encounter.
	stocked, err := svc.StockHex(-2, 0)
	if err != nil {
		t.Fatalf("StockHex: %v", err)
	}
	fullHidden := findHex(t, stocked, -2, 0)
	if fullHidden.EncounterGM == "" {
		t.Fatal("solo snapshot did not keep the stocked encounter")
	}

	player, err := svc.LoadPlayerState()
	if err != nil {
		t.Fatalf("LoadPlayerState: %v", err)
	}
	hidden := findHex(t, player, -2, 0)
	if hidden.EncounterGM != "" {
		t.Errorf("player snapshot leaked hidden encounter: %q", hidden.EncounterGM)
	}
	if len(player.Log) != 0 {
		t.Errorf("player snapshot log entries = %d, want 0", len(player.Log))
	}
}

func TestMovePartyRollsBackOnForcedError(t *testing.T) {
	svc := newTestService(t)
	if _, err := svc.LoadState(); err != nil {
		t.Fatalf("LoadState: %v", err)
	}

	ctx := context.Background()
	rp := repo.New(svc.db)
	campaign, err := currentCampaign(ctx, rp)
	if err != nil {
		t.Fatalf("currentCampaign: %v", err)
	}
	campaign.Name = "force-fail"
	if err := rp.UpdateCampaign(ctx, campaign); err != nil {
		t.Fatalf("UpdateCampaign: %v", err)
	}

	before, err := svc.LoadState()
	if err != nil {
		t.Fatalf("LoadState before: %v", err)
	}

	if _, err := svc.db.ExecContext(ctx, `
		CREATE TRIGGER force_move_fail
		BEFORE UPDATE ON campaigns
		WHEN NEW.name = 'force-fail'
		BEGIN
			SELECT RAISE(ABORT, 'forced rollback');
		END;
	`); err != nil {
		t.Fatalf("create trigger: %v", err)
	}
	t.Cleanup(func() {
		_, _ = svc.db.ExecContext(context.Background(), `DROP TRIGGER IF EXISTS force_move_fail`)
	})

	if _, err := svc.MoveParty(1, 0); err == nil {
		t.Fatal("MoveParty succeeded despite the forced trigger")
	} else if !strings.Contains(err.Error(), "forced rollback") {
		t.Fatalf("MoveParty error = %v, want the forced trigger error", err)
	}

	after, err := svc.LoadState()
	if err != nil {
		t.Fatalf("LoadState after: %v", err)
	}
	if after.Campaign != before.Campaign {
		t.Errorf("campaign changed after rollback: %+v -> %+v", before.Campaign, after.Campaign)
	}
	if got, want := findHex(t, after, 1, 0), findHex(t, before, 1, 0); got != want {
		t.Errorf("hex changed after rollback: %+v -> %+v", want, got)
	}
	for _, id := range []string{"torches", "wardens"} {
		if got, want := findClock(t, after, id), findClock(t, before, id); got != want {
			t.Errorf("clock %q changed after rollback: %+v -> %+v", id, want, got)
		}
	}
	if len(after.Log) != len(before.Log) {
		t.Errorf("log changed after rollback: %d -> %d entries", len(before.Log), len(after.Log))
	}
}

func TestSpoilerMaskComesFromBackend(t *testing.T) {
	svc := newTestService(t)

	first, err := svc.LoadState()
	if err != nil {
		t.Fatalf("LoadState: %v", err)
	}
	if !first.SpoilerMask {
		t.Error("spoiler mask should default to on")
	}

	toggled, err := svc.ToggleSpoilerMask()
	if err != nil {
		t.Fatalf("ToggleSpoilerMask: %v", err)
	}
	if toggled.SpoilerMask {
		t.Error("spoiler mask stayed on after toggle")
	}

	reloaded, err := svc.LoadState()
	if err != nil {
		t.Fatalf("LoadState after toggle: %v", err)
	}
	if reloaded.SpoilerMask {
		t.Error("reloaded snapshot lost the backend spoiler setting")
	}

	player, err := svc.LoadPlayerState()
	if err != nil {
		t.Fatalf("LoadPlayerState: %v", err)
	}
	if !player.SpoilerMask {
		t.Error("player snapshot must always be masked")
	}
}
