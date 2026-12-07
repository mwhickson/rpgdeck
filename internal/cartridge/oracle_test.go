package cartridge

import (
	"strings"
	"testing"
)

func TestStarterOracleTiersAreOrderedAndLabelled(t *testing.T) {
	c, err := Starter()
	if err != nil {
		t.Fatalf("Starter: %v", err)
	}

	tiers := c.OracleTiers()
	want := []OracleTier{
		{Name: "impossible", Label: "Impossible", Target: 4},
		{Name: "unlikely", Label: "Unlikely", Target: 7},
		{Name: "even", Label: "Even (50/50)", Target: 10},
		{Name: "likely", Label: "Likely", Target: 13},
		{Name: "almost_certain", Label: "Almost Certain", Target: 16},
	}
	if len(tiers) != len(want) {
		t.Fatalf("tier count = %d, want %d: %+v", len(tiers), len(want), tiers)
	}
	for i := range want {
		if tiers[i] != want[i] {
			t.Errorf("tier[%d] = %+v, want %+v", i, tiers[i], want[i])
		}
	}
}

func TestOracleTargetIsCaseInsensitive(t *testing.T) {
	c, err := Starter()
	if err != nil {
		t.Fatalf("Starter: %v", err)
	}
	for _, name := range []string{"likely", "LIKELY", " Likely "} {
		target, ok := c.OracleTarget(name)
		if !ok || target != 13 {
			t.Errorf("OracleTarget(%q) = %d, %v; want 13, true", name, target, ok)
		}
	}
	if _, ok := c.OracleTarget("certain"); ok {
		t.Error("OracleTarget accepted an unknown tier")
	}
}

func TestOracleLabelFallback(t *testing.T) {
	tests := map[string]string{
		"even":           "Even (50/50)",
		"almost_certain": "Almost Certain",
		"very_likely":    "Very Likely",
		"homebrew":       "Homebrew",
	}
	for name, want := range tests {
		if got := oracleLabel(name); got != want {
			t.Errorf("oracleLabel(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestParseBytesValidatesWatchEncounterChance(t *testing.T) {
	base := `[meta]
id = "fixture"
name = "Fixture"
version = "1.0.0"
watch_encounter_chance = "%s"

[[tables.encounter.entries]]
value = "Something"
weight = 1
`
	valid := []string{"1d6<=2", "2d6<=7", ""}
	for _, chance := range valid {
		src := strings.Replace(base, "%s", chance, 1)
		if _, err := ParseBytes([]byte(src)); err != nil {
			t.Errorf("ParseBytes with chance %q: %v", chance, err)
		}
	}

	invalid := []string{"1d6", "1d6<2", "0d6<=2", "1d6<=9", "garbage"}
	for _, chance := range invalid {
		src := strings.Replace(base, "%s", chance, 1)
		if _, err := ParseBytes([]byte(src)); err == nil {
			t.Errorf("ParseBytes accepted invalid chance %q", chance)
		}
	}
}

func TestParseBytesRejectsNegativeOracleTarget(t *testing.T) {
	src := `[meta]
id = "fixture"
name = "Fixture"
version = "1.0.0"

[oracle]
tiers = { impossible = -1 }

[[tables.encounter.entries]]
value = "Something"
weight = 1
`
	if _, err := ParseBytes([]byte(src)); err == nil {
		t.Fatal("ParseBytes accepted a negative oracle target")
	}
}

func TestCartridgeWithoutOracleRules(t *testing.T) {
	c, err := ParseBytes([]byte(`[meta]
id = "bare"
name = "Bare"
version = "1.0.0"

[[tables.encounter.entries]]
value = "Something"
weight = 1
`))
	if err != nil {
		t.Fatalf("ParseBytes: %v", err)
	}
	if tiers := c.OracleTiers(); len(tiers) != 0 {
		t.Errorf("OracleTiers = %+v, want empty", tiers)
	}
	if _, ok := c.OracleTarget("likely"); ok {
		t.Error("OracleTarget found a tier in a cartridge without oracle rules")
	}
}
