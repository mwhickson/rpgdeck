package dice

import (
	"math/rand"
	"testing"
)

func TestParseAndRoll(t *testing.T) {
	rng := rand.New(rand.NewSource(42))

	res, err := ParseAndRoll(rng, "3d6+2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res.Rolls) != 3 {
		t.Fatalf("len(Rolls) = %d, want 3", len(res.Rolls))
	}
	if res.Modifier != 2 {
		t.Fatalf("Modifier = %d, want 2", res.Modifier)
	}

	sum := 0
	for _, r := range res.Rolls {
		if r < 1 || r > 6 {
			t.Fatalf("die value %d out of 1..6 range", r)
		}
		sum += r
	}
	if res.Total != sum+2 {
		t.Fatalf("Total = %d, want %d", res.Total, sum+2)
	}
}

func TestParseAndRollInvalid(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	invalid := []string{"", "d6", "0d6", "3d1", "2d6++1", "not-dice"}
	for _, expr := range invalid {
		if _, err := ParseAndRoll(rng, expr); err == nil {
			t.Errorf("expected error for invalid expression %q", expr)
		}
	}
}

func TestRollUnderMargin(t *testing.T) {
	// Seeded RNG to verify deterministic success/margin sign.
	rng := rand.New(rand.NewSource(7))
	res, err := RollUnder(rng, "3d6", 12)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if wantSuccess := res.Total <= 12; res.Success != wantSuccess {
		t.Fatalf("Success = %v, want %v (total=%d)", res.Success, wantSuccess, res.Total)
	}
	if wantMargin := 12 - res.Total; res.Margin != wantMargin {
		t.Fatalf("Margin = %d, want %d", res.Margin, wantMargin)
	}
}

func TestAskOracle(t *testing.T) {
	rng := rand.New(rand.NewSource(99))
	ans, err := AskOracle(rng, "likely", 13)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ans.Answer != "YES" && ans.Answer != "NO" {
		t.Fatalf("unexpected oracle answer %q", ans.Answer)
	}
	if len(ans.Rolls) != 3 {
		t.Fatalf("len(Rolls) = %d, want 3", len(ans.Rolls))
	}
}
