package cartridge

import (
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStarterCartridgeLoadsAndRolls(t *testing.T) {
	path := filepath.Join("..", "..", "cartridges", "starter.toml")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read starter.toml: %v", err)
	}

	c, err := ParseBytes(raw)
	if err != nil {
		t.Fatalf("ParseBytes(starter.toml) failed: %v", err)
	}

	rng := rand.New(rand.NewSource(1234))
	out, err := c.RollTable(rng, "encounter")
	if err != nil {
		t.Fatalf("RollTable(encounter) failed: %v", err)
	}
	if strings.TrimSpace(out) == "" || strings.Contains(out, "{table:") || strings.Contains(out, "{roll:") {
		t.Fatalf("unresolved tokens or empty output in %q", out)
	}
}

func TestCycleGuardPreventsInfiniteLoop(t *testing.T) {
	cyclicTOML := `
[meta]
id = "cycle-test"
name = "Cycle Test"

[tables.a]
[[tables.a.entries]]
weight = 10
value = "loop -> {table:b}"

[tables.b]
[[tables.b.entries]]
weight = 10
value = "loop -> {table:a}"
`
	c, err := ParseBytes([]byte(cyclicTOML))
	if err != nil {
		t.Fatalf("ParseBytes failed: %v", err)
	}

	rng := rand.New(rand.NewSource(1))
	if _, err := c.RollTable(rng, "a"); err == nil {
		t.Fatal("expected recursion guard error on cyclic table reference, got nil")
	}
}