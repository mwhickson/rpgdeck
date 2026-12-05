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
