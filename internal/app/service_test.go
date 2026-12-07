package app

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/mwhickson/rpgdeck/internal/cartridge"
	"github.com/mwhickson/rpgdeck/internal/db"
)

func newTestService(t *testing.T) *Service {
	t.Helper()

	cart, err := cartridge.Starter()
	if err != nil {
		t.Fatalf("load starter cartridge: %v", err)
	}
	return newTestServiceWithCartridge(t, cart)
}

func newTestServiceWithCartridge(t *testing.T, cart cartridge.Cartridge) *Service {
	t.Helper()

	conn, err := db.Open(context.Background(), ":memory:")
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return NewService(conn, cart)
}

func TestServiceOperationsAreJSONSerializable(t *testing.T) {
	svc := newTestService(t)

	info := svc.Info()
	if !strings.Contains(info.Name, "Demo") {
		t.Errorf("starter cartridge name %q does not identify itself as demo content", info.Name)
	}

	build := svc.BuildInfo()
	if build.Version == "" {
		t.Error("BuildInfo returned an empty version")
	}

	roll, err := svc.RollDice("2d6+1")
	if err != nil {
		t.Fatalf("RollDice: %v", err)
	}

	oracle, err := svc.AskOracle("likely")
	if err != nil {
		t.Fatalf("AskOracle: %v", err)
	}

	table, err := svc.RollTable("encounter")
	if err != nil {
		t.Fatalf("RollTable: %v", err)
	}
	if table == "" {
		t.Fatal("RollTable returned an empty result")
	}

	for name, value := range map[string]any{
		"info":   info,
		"build":  build,
		"roll":   roll,
		"oracle": oracle,
		"table":  table,
	} {
		if _, err := json.Marshal(value); err != nil {
			t.Errorf("%s result is not JSON serializable: %v", name, err)
		}
	}
}

func TestServiceRejectsInvalidInput(t *testing.T) {
	svc := newTestService(t)

	if _, err := svc.RollDice("not-dice"); err == nil {
		t.Error("RollDice accepted an invalid expression")
	}
	if _, err := svc.RollTable("missing-table"); err == nil {
		t.Error("RollTable accepted an unknown table")
	}
}

func TestServiceCartridgeIdentityChecks(t *testing.T) {
	svc := newTestService(t)

	active := svc.CartridgeIdentity()
	if active.ID == "" || active.Version == "" || active.Hash == "" {
		t.Fatalf("active identity incomplete: %+v", active)
	}
	if svc.Info().Hash != active.Hash {
		t.Errorf("Info().Hash = %q, want %q", svc.Info().Hash, active.Hash)
	}

	match := svc.CheckCartridgeIdentity(active)
	if !match.Matches {
		t.Fatalf("matching identity reported mismatch: %+v", match)
	}
	if len(match.Changed) != 0 {
		t.Errorf("matching identity changed fields = %v, want none", match.Changed)
	}

	edited := active
	edited.Hash = "0000000000000000000000000000000000000000000000000000000000000000"
	mismatch := svc.CheckCartridgeIdentity(edited)
	if mismatch.Matches {
		t.Fatal("edited identity reported a match")
	}
	if len(mismatch.Changed) != 1 || mismatch.Changed[0] != "hash" {
		t.Errorf("changed fields = %v, want [hash]", mismatch.Changed)
	}
	if mismatch.Message == "" {
		t.Error("mismatch message is empty")
	}

	for name, value := range map[string]any{
		"active":   active,
		"match":    match,
		"mismatch": mismatch,
	} {
		if _, err := json.Marshal(value); err != nil {
			t.Errorf("%s identity status is not JSON serializable: %v", name, err)
		}
	}
}

func TestServiceOracleUsesCartridgeTiers(t *testing.T) {
	svc := newTestService(t)

	expected := map[string]int{
		"impossible":     4,
		"unlikely":       7,
		"even":           10,
		"likely":         13,
		"almost_certain": 16,
	}
	tiers := svc.OracleTiers()
	if len(tiers) != len(expected) {
		t.Fatalf("OracleTiers count = %d, want %d: %+v", len(tiers), len(expected), tiers)
	}
	for _, tier := range tiers {
		want, ok := expected[tier.Name]
		if !ok {
			t.Errorf("unexpected tier %+v", tier)
			continue
		}
		if tier.Target != want {
			t.Errorf("tier %q target = %d, want %d", tier.Name, tier.Target, want)
		}
		if tier.Label == "" {
			t.Errorf("tier %q has an empty label", tier.Name)
		}

		res, err := svc.AskOracle(tier.Name)
		if err != nil {
			t.Fatalf("AskOracle(%q): %v", tier.Name, err)
		}
		if res.Likelihood != tier.Name || res.Target != tier.Target {
			t.Errorf("oracle result = %+v, want likelihood %q target %d", res, tier.Name, tier.Target)
		}
		if res.Answer != "YES" && res.Answer != "NO" {
			t.Errorf("oracle answer = %q, want YES or NO", res.Answer)
		}
	}

	if _, err := svc.AskOracle("certain"); err == nil {
		t.Error("AskOracle accepted an unknown likelihood")
	}

	snapshot, err := svc.LoadState()
	if err != nil {
		t.Fatalf("LoadState: %v", err)
	}
	if len(snapshot.OracleTiers) != len(expected) {
		t.Errorf("snapshot oracle tiers = %d, want %d", len(snapshot.OracleTiers), len(expected))
	}
}

func TestServiceWatchEncounterUsesCartridgeChance(t *testing.T) {
	svc := newTestService(t)

	check, err := svc.CheckWatchEncounter()
	if err != nil {
		t.Fatalf("CheckWatchEncounter: %v", err)
	}
	if check.Chance != "1d6<=2" {
		t.Errorf("chance = %q, want 1d6<=2", check.Chance)
	}
	if check.Target != 2 {
		t.Errorf("target = %d, want 2", check.Target)
	}
	if len(check.Rolls) != 1 {
		t.Errorf("rolls = %v, want one die", check.Rolls)
	}
	if check.Triggered != (check.Total <= check.Target) {
		t.Errorf("triggered = %v, total %d, target %d", check.Triggered, check.Total, check.Target)
	}
	if check.Triggered && check.Encounter == "" {
		t.Error("triggered encounter returned no encounter text")
	}
	if _, err := json.Marshal(check); err != nil {
		t.Fatalf("encounter check is not JSON serializable: %v", err)
	}
}

func TestServiceRequiresCartridgeRules(t *testing.T) {
	bare := cartridge.Cartridge{
		Meta: cartridge.Meta{ID: "bare", Name: "Bare", Version: "1.0.0"},
	}
	svc := newTestServiceWithCartridge(t, bare)

	if _, err := svc.AskOracle("likely"); err == nil {
		t.Error("AskOracle succeeded without cartridge tiers")
	}
	if _, err := svc.CheckWatchEncounter(); err == nil {
		t.Error("CheckWatchEncounter succeeded without a watch chance")
	}

	malformed := cartridge.Cartridge{
		Meta: cartridge.Meta{ID: "bad", WatchEncounterChance: "not-a-roll"},
	}
	svc = newTestServiceWithCartridge(t, malformed)
	if _, err := svc.CheckWatchEncounter(); err == nil {
		t.Error("CheckWatchEncounter accepted a malformed chance")
	}
}
