package dice

import (
	"errors"
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
	"strings"
)

var diceExprRe = regexp.MustCompile(`^\s*(\d+)[dD](\d+)\s*([+-]\s*\d+)?\s*$`)

// RollResult holds detailed roll output for UI and session logging.
type RollResult struct {
	Expr     string `json:"expr"`
	Rolls    []int  `json:"rolls"`
	Modifier int    `json:"modifier"`
	Total    int    `json:"total"`
}

// RollUnderResult captures 3d6-style roll-under outcomes and margin.
type RollUnderResult struct {
	RollResult
	Target  int  `json:"target"`
	Success bool `json:"success"`
	Margin  int  `json:"margin"` // Positive = succeeded by N; negative = missed by N.
}

// OracleResult represents a likelihood check outcome.
type OracleResult struct {
	Likelihood string `json:"likelihood"`
	Target     int    `json:"target"`
	Total      int    `json:"total"`
	Rolls      []int  `json:"rolls"`
	Answer     string `json:"answer"`
	Twist      string `json:"twist,omitempty"`
}

// ParseAndRoll evaluates expressions like "3d6", "1d20+3", or "2d6-1".
func ParseAndRoll(rng *rand.Rand, expr string) (RollResult, error) {
	if rng == nil {
		return RollResult{}, errors.New("rng must not be nil")
	}
	m := diceExprRe.FindStringSubmatch(expr)
	if m == nil {
		return RollResult{}, fmt.Errorf("invalid dice expression %q", expr)
	}

	count, err := strconv.Atoi(m[1])
	if err != nil || count < 1 || count > 100 {
		return RollResult{}, fmt.Errorf("invalid die count in %q", expr)
	}
	sides, err := strconv.Atoi(m[2])
	if err != nil || sides < 2 || sides > 1000 {
		return RollResult{}, fmt.Errorf("invalid die sides in %q", expr)
	}

	mod := 0
	if m[3] != "" {
		cleanMod := strings.ReplaceAll(m[3], " ", "")
		mod, err = strconv.Atoi(cleanMod)
		if err != nil {
			return RollResult{}, fmt.Errorf("invalid modifier in %q", expr)
		}
	}

	rolls := make([]int, count)
	sum := 0
	for i := 0; i < count; i++ {
		v := rng.Intn(sides) + 1
		rolls[i] = v
		sum += v
	}

	return RollResult{
		Expr:     strings.TrimSpace(expr),
		Rolls:    rolls,
		Modifier: mod,
		Total:    sum + mod,
	}, nil
}

// RollUnder evaluates a roll against a target number (lower or equal succeeds).
func RollUnder(rng *rand.Rand, expr string, target int) (RollUnderResult, error) {
	res, err := ParseAndRoll(rng, expr)
	if err != nil {
		return RollUnderResult{}, err
	}
	ok := res.Total <= target
	return RollUnderResult{
		RollResult: res,
		Target:     target,
		Success:    ok,
		Margin:     target - res.Total,
	}, nil
}

// AskOracle evaluates a 3d6 roll-under likelihood check with twist flags on doubles/extremes.
func AskOracle(rng *rand.Rand, likelihood string, target int) (OracleResult, error) {
	res, err := ParseAndRoll(rng, "3d6")
	if err != nil {
		return OracleResult{}, err
	}

	ok := res.Total <= target
	answer := "NO"
	if ok {
		answer = "YES"
	}

	hasDouble := len(res.Rolls) == 3 &&
		(res.Rolls[0] == res.Rolls[1] || res.Rolls[1] == res.Rolls[2] || res.Rolls[0] == res.Rolls[2])

	twist := ""
	if res.Total <= 4 || res.Total >= 17 || hasDouble {
		if ok && hasDouble {
			twist = "AND (favorable complication)"
		} else if ok && !hasDouble {
			twist = "BUT (catch or cost)"
		} else if !ok && hasDouble {
			twist = "AND (things escalate)"
		} else {
			twist = "BUT (silver lining or lead)"
		}
	}

	return OracleResult{
		Likelihood: likelihood,
		Target:     target,
		Total:      res.Total,
		Rolls:      res.Rolls,
		Answer:     answer,
		Twist:      twist,
	}, nil
}
