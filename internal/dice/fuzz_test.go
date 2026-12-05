package dice

import (
	"math/rand"
	"testing"
)

func FuzzParseAndRoll(f *testing.F) {
	for _, expr := range []string{
		"3d6",
		"1d20+3",
		"2d6-1",
		"100d1000",
		"",
		"d6",
		"0d6",
		"3d1",
		"101d6",
		"3d6++1",
	} {
		f.Add(expr)
	}

	f.Fuzz(func(t *testing.T, expr string) {
		rng := rand.New(rand.NewSource(1))
		res, err := ParseAndRoll(rng, expr)
		if err != nil {
			return
		}

		if len(res.Rolls) == 0 {
			t.Fatal("successful roll returned no dice")
		}
		sum := 0
		for _, roll := range res.Rolls {
			if roll < 1 {
				t.Fatalf("die value %d is below 1", roll)
			}
			sum += roll
		}
		if res.Total != sum+res.Modifier {
			t.Fatalf("total = %d, want sum %d + modifier %d", res.Total, sum, res.Modifier)
		}
	})
}
