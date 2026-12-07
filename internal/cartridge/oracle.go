package cartridge

import (
	"sort"
	"strings"
)

// OracleTier is one likelihood option supplied by the cartridge.
type OracleTier struct {
	Name   string `json:"name"`
	Label  string `json:"label"`
	Target int    `json:"target"`
}

// OracleTiers returns the cartridge's tiers in stable target order so the UI
// never hardcodes its own list.
func (c Cartridge) OracleTiers() []OracleTier {
	tiers := make([]OracleTier, 0, len(c.Oracle.Tiers))
	for name, target := range c.Oracle.Tiers {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		tiers = append(tiers, OracleTier{
			Name:   name,
			Label:  oracleLabel(name),
			Target: target,
		})
	}
	sort.Slice(tiers, func(i, j int) bool {
		if tiers[i].Target != tiers[j].Target {
			return tiers[i].Target < tiers[j].Target
		}
		return tiers[i].Name < tiers[j].Name
	})
	return tiers
}

// OracleTarget resolves a likelihood name to its cartridge target.
func (c Cartridge) OracleTarget(name string) (int, bool) {
	name = strings.TrimSpace(name)
	for candidate, target := range c.Oracle.Tiers {
		if strings.EqualFold(strings.TrimSpace(candidate), name) {
			return target, true
		}
	}
	return 0, false
}

func oracleLabel(name string) string {
	if strings.EqualFold(name, "even") {
		return "Even (50/50)"
	}

	parts := strings.Fields(strings.ReplaceAll(name, "_", " "))
	for i, part := range parts {
		if part == "" {
			continue
		}
		parts[i] = strings.ToUpper(part[:1]) + strings.ToLower(part[1:])
	}
	return strings.Join(parts, " ")
}
