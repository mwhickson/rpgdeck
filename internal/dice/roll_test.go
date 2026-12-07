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
	ans, err := AskOracle(rng, "likely", 13, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ans.Answer != "YES" && ans.Answer != "NO" {
		t.Fatalf("unexpected oracle answer %q", ans.Answer)
	}
	if len(ans.Rolls) != 3 {
		t.Fatalf("len(Rolls) = %d, want 3", len(ans.Rolls))
	}
	if ans.Twist != "" {
		t.Fatalf("twist = %q, want empty when no cartridge twists are supplied", ans.Twist)
	}
}

func TestParseRollUnder(t *testing.T) {
	tests := []struct {
		expr    string
		target  int
		count   int
		sides   int
		wantErr bool
	}{
		{expr: "1d6<=2", target: 2, count: 1, sides: 6},
		{expr: "3d6 <= 12", target: 12, count: 3, sides: 6},
		{expr: "2d20<=30", target: 30, count: 2, sides: 20},
		{expr: "1d6<=0", target: 0, count: 1, sides: 6},
		{expr: "1d6<=6", target: 6, count: 1, sides: 6},
		{expr: "1d6<=7", wantErr: true},
		{expr: "0d6<=2", wantErr: true},
		{expr: "1d1<=1", wantErr: true},
		{expr: "101d6<=2", wantErr: true},
		{expr: "1d1001<=2", wantErr: true},
		{expr: "1d6<2", wantErr: true},
		{expr: "1d6<=-1", wantErr: true},
		{expr: "1d6+1<=2", wantErr: true},
		{expr: "not-dice", wantErr: true},
	}

	rng := rand.New(rand.NewSource(7))
	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			res, err := ParseRollUnder(rng, tt.expr)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ParseRollUnder(%q) succeeded, want error", tt.expr)
				}
				if validateErr := ValidateRollUnder(tt.expr); validateErr == nil {
					t.Fatalf("ValidateRollUnder(%q) succeeded, want error", tt.expr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseRollUnder(%q): %v", tt.expr, err)
			}
			if len(res.Rolls) != tt.count {
				t.Errorf("len(Rolls) = %d, want %d", len(res.Rolls), tt.count)
			}
			for _, roll := range res.Rolls {
				if roll < 1 || roll > tt.sides {
					t.Errorf("roll %d outside 1..%d", roll, tt.sides)
				}
			}
			if res.Target != tt.target {
				t.Errorf("Target = %d, want %d", res.Target, tt.target)
			}
			if res.Success != (res.Total <= tt.target) {
				t.Errorf("Success = %v, want total %d <= %d", res.Success, res.Total, tt.target)
			}
			if res.Margin != tt.target-res.Total {
				t.Errorf("Margin = %d, want %d", res.Margin, tt.target-res.Total)
			}
			if err := ValidateRollUnder(tt.expr); err != nil {
				t.Errorf("ValidateRollUnder(%q): %v", tt.expr, err)
			}
		})
	}
}

func TestAskOracleUsesCartridgeTwistsWhenTriggered(t *testing.T) {
	twists := []string{"Yes, and momentum shifts.", "No, but you uncover a lead."}

	var triggered bool
	for seed := int64(0); seed < 200; seed++ {
		ans, err := AskOracle(rand.New(rand.NewSource(seed)), "even", 10, twists)
		if err != nil {
			t.Fatalf("AskOracle seed %d: %v", seed, err)
		}
		if ans.Twist == "" {
			continue
		}
		triggered = true
		found := false
		for _, twist := range twists {
			if ans.Twist == twist {
				found = true
			}
		}
		if !found {
			t.Fatalf("twist %q did not come from the cartridge list", ans.Twist)
		}
	}
	if !triggered {
		t.Fatal("no seeded oracle roll triggered a twist")
	}
}
