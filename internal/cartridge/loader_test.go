package cartridge

import (
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEmbeddedStarterLoadsAndRolls(t *testing.T) {
	c, err := Starter()
	if err != nil {
		t.Fatalf("Starter() failed: %v", err)
	}
	if c.Meta.ID != "starter-frontier" {
		t.Fatalf("starter meta.id = %q, want starter-frontier", c.Meta.ID)
	}
	if !strings.Contains(c.Meta.Name, "Demo") {
		t.Fatalf("starter meta.name = %q, want it to identify demo content", c.Meta.Name)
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

func TestEmbeddedStarterAllTablesRoll(t *testing.T) {
	c, err := Starter()
	if err != nil {
		t.Fatalf("Starter() failed: %v", err)
	}

	rng := rand.New(rand.NewSource(99))
	for name := range c.Tables {
		for i := 0; i < 20; i++ {
			out, err := c.RollTable(rng, name)
			if err != nil {
				t.Fatalf("RollTable(%q) failed: %v", name, err)
			}
			if strings.TrimSpace(out) == "" {
				t.Fatalf("RollTable(%q) returned an empty result", name)
			}
		}
	}
}

func TestLoadFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "starter.toml")
	if err := os.WriteFile(path, starterTOML, 0o600); err != nil {
		t.Fatalf("write cartridge fixture: %v", err)
	}

	c, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile failed: %v", err)
	}
	if c.Meta.ID != "starter-frontier" {
		t.Fatalf("loaded meta.id = %q, want starter-frontier", c.Meta.ID)
	}
}

func TestLoadFileMissing(t *testing.T) {
	if _, err := LoadFile(filepath.Join(t.TempDir(), "missing.toml")); err == nil {
		t.Fatal("LoadFile accepted a missing cartridge")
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

func TestRollEntryCarriesColorMetadata(t *testing.T) {
	c, err := Starter()
	if err != nil {
		t.Fatalf("Starter() failed: %v", err)
	}

	rng := rand.New(rand.NewSource(42))
	for i := 0; i < 50; i++ {
		entry, err := c.RollEntry(rng, "terrain")
		if err != nil {
			t.Fatalf("RollEntry(terrain): %v", err)
		}
		if entry.Value == "" {
			t.Fatal("RollEntry returned an empty value")
		}
		if entry.Color == "" {
			t.Fatalf("starter terrain entry %q has no color", entry.Value)
		}
		if !validHexColor(entry.Color) {
			t.Fatalf("starter terrain color %q is invalid", entry.Color)
		}
	}
}

func TestParseRejectsInvalidColor(t *testing.T) {
	for _, color := range []string{"red", "#12", "#12345", "#gggggg", "33503a"} {
		payload := `
[meta]
id = "bad-color"
name = "Bad Color"

[tables.terrain]
[[tables.terrain.entries]]
weight = 10
value = "Plains"
color = "` + color + `"
`
		if _, err := ParseBytes([]byte(payload)); err == nil {
			t.Errorf("ParseBytes accepted invalid color %q", color)
		}
	}
}

func TestParseAcceptsShortAndLongHexColors(t *testing.T) {
	for _, color := range []string{"#abc", "#aabbcc", ""} {
		payload := `
[meta]
id = "color-test"
name = "Color Test"

[tables.terrain]
[[tables.terrain.entries]]
weight = 10
value = "Plains"
color = "` + color + `"
`
		if _, err := ParseBytes([]byte(payload)); err != nil {
			t.Errorf("ParseBytes rejected color %q: %v", color, err)
		}
	}
}
