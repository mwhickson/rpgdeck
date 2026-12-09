package repo_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/mwhickson/rpgdeck/internal/db"
	"github.com/mwhickson/rpgdeck/internal/repo"
)

func openRepo(t *testing.T) (*repo.Repo, func()) {
	t.Helper()
	ctx := context.Background()
	conn, err := db.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("db.Open(:memory:): %v", err)
	}
	r := repo.New(conn)
	return r, func() { _ = conn.Close() }
}

func sampleCampaign(id string) repo.Campaign {
	return repo.Campaign{
		ID:               id,
		Name:             "Test Frontier",
		ActiveCartridge:  "starter-frontier",
		CartridgeVersion: "1.0.0",
		CartridgeHash:    "abc123",
		WorldDay:         2,
		WorldWatch:       3,
		PartyQ:           4,
		PartyR:           -1,
	}
}

func TestCampaignCRUD(t *testing.T) {
	ctx := context.Background()
	r, closeFn := openRepo(t)
	defer closeFn()

	want := sampleCampaign("camp-1")
	if err := r.CreateCampaign(ctx, want); err != nil {
		t.Fatalf("CreateCampaign: %v", err)
	}

	got, err := r.GetCampaign(ctx, want.ID)
	if err != nil {
		t.Fatalf("GetCampaign: %v", err)
	}
	if got != want {
		t.Errorf("GetCampaign = %+v, want %+v", got, want)
	}

	want.WorldDay = 5
	want.WorldWatch = 1
	want.Name = "Renamed Frontier"
	if err := r.UpdateCampaign(ctx, want); err != nil {
		t.Fatalf("UpdateCampaign: %v", err)
	}
	got, err = r.GetCampaign(ctx, want.ID)
	if err != nil {
		t.Fatalf("GetCampaign after update: %v", err)
	}
	if got != want {
		t.Errorf("GetCampaign after update = %+v, want %+v", got, want)
	}

	list, err := r.ListCampaigns(ctx)
	if err != nil {
		t.Fatalf("ListCampaigns: %v", err)
	}
	if len(list) != 1 || list[0].ID != want.ID {
		t.Errorf("ListCampaigns = %+v, want one %q", list, want.ID)
	}

	if err := r.DeleteCampaign(ctx, want.ID); err != nil {
		t.Fatalf("DeleteCampaign: %v", err)
	}
	if _, err := r.GetCampaign(ctx, want.ID); !errors.Is(err, repo.ErrNotFound) {
		t.Errorf("GetCampaign after delete error = %v, want ErrNotFound", err)
	}
	if err := r.DeleteCampaign(ctx, want.ID); !errors.Is(err, repo.ErrNotFound) {
		t.Errorf("second DeleteCampaign error = %v, want ErrNotFound", err)
	}
}

func TestHexClockRumourCRUD(t *testing.T) {
	ctx := context.Background()
	r, closeFn := openRepo(t)
	defer closeFn()

	if err := r.CreateCampaign(ctx, sampleCampaign("camp-1")); err != nil {
		t.Fatalf("CreateCampaign: %v", err)
	}

	hex := repo.Hex{
		CampaignID:        "camp-1",
		Q:                 3,
		R:                 3,
		State:             repo.HexStateRevealed,
		Terrain:           "Open Plains",
		Color:             "#33503a",
		Landmark:          "Old Tower",
		EncounterGM:       "Quiet camp",
		EncounterRevealed: true,
		Notes:             "scouted",
	}
	if err := r.UpsertHex(ctx, hex); err != nil {
		t.Fatalf("UpsertHex insert: %v", err)
	}
	gotHex, err := r.GetHex(ctx, "camp-1", 3, 3)
	if err != nil {
		t.Fatalf("GetHex: %v", err)
	}
	if gotHex != hex {
		t.Errorf("GetHex = %+v, want %+v", gotHex, hex)
	}

	hex.State = repo.HexStateRumoured
	hex.EncounterRevealed = false
	hex.Notes = "rumoured only"
	if err := r.UpsertHex(ctx, hex); err != nil {
		t.Fatalf("UpsertHex update: %v", err)
	}
	gotHex, err = r.GetHex(ctx, "camp-1", 3, 3)
	if err != nil {
		t.Fatalf("GetHex after update: %v", err)
	}
	if gotHex != hex {
		t.Errorf("GetHex after update = %+v, want %+v", gotHex, hex)
	}

	hexes, err := r.ListHexes(ctx, "camp-1")
	if err != nil {
		t.Fatalf("ListHexes: %v", err)
	}
	if len(hexes) != 1 || hexes[0] != hex {
		t.Errorf("ListHexes = %+v, want one %+v", hexes, hex)
	}

	clock := repo.Clock{
		ID:            "clock-1",
		CampaignID:    "camp-1",
		Name:          "Supplies",
		Category:      repo.ClockCategorySupply,
		Current:       2,
		Max:           6,
		PlayerVisible: true,
	}
	if err := r.UpsertClock(ctx, clock); err != nil {
		t.Fatalf("UpsertClock: %v", err)
	}
	clock.Current = 3
	if err := r.UpsertClock(ctx, clock); err != nil {
		t.Fatalf("UpsertClock update: %v", err)
	}
	gotClock, err := r.GetClock(ctx, clock.ID)
	if err != nil {
		t.Fatalf("GetClock: %v", err)
	}
	if gotClock != clock {
		t.Errorf("GetClock = %+v, want %+v", gotClock, clock)
	}
	clocks, err := r.ListClocks(ctx, "camp-1")
	if err != nil {
		t.Fatalf("ListClocks: %v", err)
	}
	if len(clocks) != 1 || clocks[0] != clock {
		t.Errorf("ListClocks = %+v, want one %+v", clocks, clock)
	}

	rumour := repo.Rumour{
		ID:         "rumour-1",
		CampaignID: "camp-1",
		TargetQ:    5,
		TargetR:    -2,
		Title:      "Smoke on the ridge",
		Stakes:     "A warband gathers",
		Status:     repo.RumourStatusActive,
	}
	if err := r.UpsertRumour(ctx, rumour); err != nil {
		t.Fatalf("UpsertRumour: %v", err)
	}
	rumour.Status = repo.RumourStatusResolved
	if err := r.UpsertRumour(ctx, rumour); err != nil {
		t.Fatalf("UpsertRumour update: %v", err)
	}
	gotRumour, err := r.GetRumour(ctx, rumour.ID)
	if err != nil {
		t.Fatalf("GetRumour: %v", err)
	}
	if gotRumour != rumour {
		t.Errorf("GetRumour = %+v, want %+v", gotRumour, rumour)
	}
	rumours, err := r.ListRumours(ctx, "camp-1")
	if err != nil {
		t.Fatalf("ListRumours: %v", err)
	}
	if len(rumours) != 1 || rumours[0] != rumour {
		t.Errorf("ListRumours = %+v, want one %+v", rumours, rumour)
	}

	if err := r.DeleteHex(ctx, "camp-1", 3, 3); err != nil {
		t.Fatalf("DeleteHex: %v", err)
	}
	if err := r.DeleteClock(ctx, clock.ID); err != nil {
		t.Fatalf("DeleteClock: %v", err)
	}
	if err := r.DeleteRumour(ctx, rumour.ID); err != nil {
		t.Fatalf("DeleteRumour: %v", err)
	}
	if _, err := r.GetHex(ctx, "camp-1", 3, 3); !errors.Is(err, repo.ErrNotFound) {
		t.Errorf("GetHex after delete error = %v, want ErrNotFound", err)
	}
	if _, err := r.GetClock(ctx, clock.ID); !errors.Is(err, repo.ErrNotFound) {
		t.Errorf("GetClock after delete error = %v, want ErrNotFound", err)
	}
	if _, err := r.GetRumour(ctx, rumour.ID); !errors.Is(err, repo.ErrNotFound) {
		t.Errorf("GetRumour after delete error = %v, want ErrNotFound", err)
	}
}

func TestSessionLogOrderingAndLimit(t *testing.T) {
	ctx := context.Background()
	r, closeFn := openRepo(t)
	defer closeFn()

	if err := r.CreateCampaign(ctx, sampleCampaign("camp-1")); err != nil {
		t.Fatalf("CreateCampaign: %v", err)
	}

	for _, summary := range []string{"first", "second", "third", "fourth"} {
		id, err := r.AppendLog(ctx, repo.SessionLog{
			CampaignID: "camp-1",
			Timestamp:  "2026-12-06T00:00:00Z",
			EntryType:  repo.EntryTypeNote,
			Summary:    summary,
		})
		if err != nil {
			t.Fatalf("AppendLog(%q): %v", summary, err)
		}
		if id == 0 {
			t.Fatalf("AppendLog(%q) returned zero id", summary)
		}
	}

	all, err := r.ListLog(ctx, "camp-1", 0)
	if err != nil {
		t.Fatalf("ListLog all: %v", err)
	}
	if len(all) != 4 {
		t.Fatalf("ListLog all length = %d, want 4", len(all))
	}
	for i, want := range []string{"first", "second", "third", "fourth"} {
		if all[i].Summary != want {
			t.Errorf("ListLog[%d].Summary = %q, want %q", i, all[i].Summary, want)
		}
		if all[i].DetailsJSON != "{}" {
			t.Errorf("ListLog[%d].DetailsJSON = %q, want {}", i, all[i].DetailsJSON)
		}
	}

	recent, err := r.ListLog(ctx, "camp-1", 2)
	if err != nil {
		t.Fatalf("ListLog limit: %v", err)
	}
	if len(recent) != 2 || recent[0].Summary != "third" || recent[1].Summary != "fourth" {
		t.Errorf("ListLog limit = %+v, want [third fourth]", recent)
	}
}

func TestDeleteCampaignCascades(t *testing.T) {
	ctx := context.Background()
	r, closeFn := openRepo(t)
	defer closeFn()

	if err := r.CreateCampaign(ctx, sampleCampaign("camp-1")); err != nil {
		t.Fatalf("CreateCampaign: %v", err)
	}
	if err := r.UpsertHex(ctx, repo.Hex{CampaignID: "camp-1", Q: 0, R: 0, State: repo.HexStateFogged}); err != nil {
		t.Fatalf("UpsertHex: %v", err)
	}
	if err := r.UpsertClock(ctx, repo.Clock{ID: "clock-1", CampaignID: "camp-1", Name: "Doom", Max: 6}); err != nil {
		t.Fatalf("UpsertClock: %v", err)
	}
	if err := r.UpsertRumour(ctx, repo.Rumour{ID: "rumour-1", CampaignID: "camp-1", Title: "Lead"}); err != nil {
		t.Fatalf("UpsertRumour: %v", err)
	}
	if _, err := r.AppendLog(ctx, repo.SessionLog{
		CampaignID: "camp-1", Timestamp: "2026-12-06T00:00:00Z",
		EntryType: repo.EntryTypeNote, Summary: "start",
	}); err != nil {
		t.Fatalf("AppendLog: %v", err)
	}

	if err := r.DeleteCampaign(ctx, "camp-1"); err != nil {
		t.Fatalf("DeleteCampaign: %v", err)
	}

	if hexes, err := r.ListHexes(ctx, "camp-1"); err != nil || len(hexes) != 0 {
		t.Errorf("ListHexes after cascade = %+v, %v; want empty", hexes, err)
	}
	if clocks, err := r.ListClocks(ctx, "camp-1"); err != nil || len(clocks) != 0 {
		t.Errorf("ListClocks after cascade = %+v, %v; want empty", clocks, err)
	}
	if rumours, err := r.ListRumours(ctx, "camp-1"); err != nil || len(rumours) != 0 {
		t.Errorf("ListRumours after cascade = %+v, %v; want empty", rumours, err)
	}
	if entries, err := r.ListLog(ctx, "camp-1", 0); err != nil || len(entries) != 0 {
		t.Errorf("ListLog after cascade = %+v, %v; want empty", entries, err)
	}
}

func TestWithTxCommitAndRollback(t *testing.T) {
	ctx := context.Background()
	r, closeFn := openRepo(t)
	defer closeFn()

	commitErr := r.WithTx(ctx, func(tx *repo.Tx) error {
		if err := tx.CreateCampaign(ctx, sampleCampaign("camp-commit")); err != nil {
			return err
		}
		return tx.UpsertHex(ctx, repo.Hex{
			CampaignID: "camp-commit", Q: 1, R: 1, State: repo.HexStateFogged,
		})
	})
	if commitErr != nil {
		t.Fatalf("WithTx commit: %v", commitErr)
	}
	if _, err := r.GetCampaign(ctx, "camp-commit"); err != nil {
		t.Fatalf("campaign missing after commit: %v", err)
	}
	if _, err := r.GetHex(ctx, "camp-commit", 1, 1); err != nil {
		t.Fatalf("hex missing after commit: %v", err)
	}

	sentinel := errors.New("boom")
	rollbackErr := r.WithTx(ctx, func(tx *repo.Tx) error {
		if err := tx.CreateCampaign(ctx, sampleCampaign("camp-rollback")); err != nil {
			return err
		}
		return sentinel
	})
	if !errors.Is(rollbackErr, sentinel) {
		t.Fatalf("WithTx rollback error = %v, want %v", rollbackErr, sentinel)
	}
	if _, err := r.GetCampaign(ctx, "camp-rollback"); !errors.Is(err, repo.ErrNotFound) {
		t.Errorf("campaign present after rollback: %v", err)
	}

	// Foreign-key failure inside the transaction must roll back earlier writes.
	fkErr := r.WithTx(ctx, func(tx *repo.Tx) error {
		if err := tx.CreateCampaign(ctx, sampleCampaign("camp-fk")); err != nil {
			return err
		}
		return tx.UpsertClock(ctx, repo.Clock{
			ID: "ghost-clock", CampaignID: "missing-campaign", Name: "Nope",
		})
	})
	if fkErr == nil {
		t.Fatal("WithTx accepted a foreign-key violation")
	}
	if _, err := r.GetCampaign(ctx, "camp-fk"); !errors.Is(err, repo.ErrNotFound) {
		t.Errorf("campaign present after FK rollback: %v", err)
	}
}

func TestFileBackedPersistence(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "campaign.sqlite")

	conn, err := db.Open(ctx, path)
	if err != nil {
		t.Fatalf("open file db: %v", err)
	}
	r := repo.New(conn)

	want := sampleCampaign("camp-1")
	if err := r.CreateCampaign(ctx, want); err != nil {
		t.Fatalf("CreateCampaign: %v", err)
	}
	if err := r.UpsertHex(ctx, repo.Hex{
		CampaignID: want.ID, Q: 0, R: 0, State: repo.HexStateRevealed, Terrain: "Marsh",
	}); err != nil {
		t.Fatalf("UpsertHex: %v", err)
	}
	if err := conn.Close(); err != nil {
		t.Fatalf("close file db: %v", err)
	}

	reopened, err := db.Open(ctx, path)
	if err != nil {
		t.Fatalf("reopen file db: %v", err)
	}
	defer func() { _ = reopened.Close() }()

	got, err := repo.New(reopened).GetCampaign(ctx, want.ID)
	if err != nil {
		t.Fatalf("GetCampaign after reopen: %v", err)
	}
	if got != want {
		t.Errorf("GetCampaign after reopen = %+v, want %+v", got, want)
	}

	hex, err := repo.New(reopened).GetHex(ctx, want.ID, 0, 0)
	if err != nil {
		t.Fatalf("GetHex after reopen: %v", err)
	}
	if hex.Terrain != "Marsh" {
		t.Errorf("hex terrain after reopen = %q, want Marsh", hex.Terrain)
	}
}
