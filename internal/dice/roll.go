package dice

import (
	"errors"
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
	"strings"
)

var (
	diceExprRe      = regexp.MustCompile(`^\s*(\d+)[dD](\d+)\s*([+-]\s*\d+)?\s*$`)
	rollUnderExprRe = regexp.MustCompile(`^\s*(\d+)[dD](\d+)\s*<=\s*(\d+)\s*$`)
)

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

type rollUnderExpr struct {
	count  int
	sides  int
	target int
}

func parseRollUnderExpr(expr string) (rollUnderExpr, error) {
	m := rollUnderExprRe.FindStringSubmatch(expr)
	if m == nil {
		return rollUnderExpr{}, fmt.Errorf("invalid roll-under expression %q (want NdS<=T)", expr)
	}
	count, err := strconv.Atoi(m[1])
	if err != nil || count < 1 || count > 100 {
		return rollUnderExpr{}, fmt.Errorf("invalid die count in %q", expr)
	}
	sides, err := strconv.Atoi(m[2])
	if err != nil || sides < 2 || sides > 1000 {
		return rollUnderExpr{}, fmt.Errorf("invalid die sides in %q", expr)
	}
	target, err := strconv.Atoi(m[3])
	if err != nil || target < 0 || target > count*sides {
		return rollUnderExpr{}, fmt.Errorf("invalid target in %q (want 0..%d)", expr, count*sides)
	}
	return rollUnderExpr{count: count, sides: sides, target: target}, nil
}

// ValidateRollUnder checks an NdS<=T expression without rolling.
func ValidateRollUnder(expr string) error {
	_, err := parseRollUnderExpr(expr)
	return err
}

// ParseRollUnder rolls an NdS<=T expression and reports success and margin.
func ParseRollUnder(rng *rand.Rand, expr string) (RollUnderResult, error) {
	if rng == nil {
		return RollUnderResult{}, errors.New("rng must not be nil")
	}
	parsed, err := parseRollUnderExpr(expr)
	if err != nil {
		return RollUnderResult{}, err
	}

	rolls := make([]int, parsed.count)
	total := 0
	for i := 0; i < parsed.count; i++ {
		v := rng.Intn(parsed.sides) + 1
		rolls[i] = v
		total += v
	}

	return RollUnderResult{
		RollResult: RollResult{
			Expr:  strings.TrimSpace(expr),
			Rolls: rolls,
			Total: total,
		},
		Target:  parsed.target,
		Success: total <= parsed.target,
		Margin:  parsed.target - total,
	}, nil
}

// AskOracle evaluates a roll-under likelihood check. Twists are drawn from the
// supplied cartridge list; an empty list disables twist text.
func AskOracle(rng *rand.Rand, likelihood string, target int, twists []string) (OracleResult, error) {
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
		if len(twists) > 0 {
			twist = twists[rng.Intn(len(twists))]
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
