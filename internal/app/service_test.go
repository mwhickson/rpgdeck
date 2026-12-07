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

	conn, err := db.Open(context.Background(), ":memory:")
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	cart, err := cartridge.Starter()
	if err != nil {
		t.Fatalf("load starter cartridge: %v", err)
	}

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

	oracle, err := svc.AskOracle("likely", 13)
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
