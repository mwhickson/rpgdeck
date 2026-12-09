package cartridge

import (
	"errors"
	"fmt"
	"math/rand"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/mwhickson/rpgdeck/internal/dice"
)

const DefaultMaxDepth = 10

var (
	tokenRe    = regexp.MustCompile(`\{(table|roll|oracle):([a-zA-Z0-9_-]+)\}`)
	hexColorRe = regexp.MustCompile(`^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{6})$`)
)

type Meta struct {
	ID                   string `toml:"id"`
	Name                 string `toml:"name"`
	Version              string `toml:"version"`
	System               string `toml:"system"`
	WatchEncounterChance string `toml:"watch_encounter_chance"`
}

type Sparks struct {
	Actions  []string `toml:"actions"`
	Subjects []string `toml:"subjects"`
	Twists   []string `toml:"twists"`
}

type OracleConfig struct {
	Tiers  map[string]int `toml:"tiers"`
	Sparks Sparks         `toml:"sparks"`
}

type Entry struct {
	Weight int    `toml:"weight"`
	Value  string `toml:"value"`
	// Color is an optional hex colour for map rendering, e.g. "#3f6b43".
	Color string `toml:"color"`
}

type Table struct {
	Entries []Entry `toml:"entries"`
}

func (t Table) totalWeight() int {
	total := 0
	for _, e := range t.Entries {
		total += e.Weight
	}
	return total
}

type Cartridge struct {
	Meta   Meta             `toml:"meta"`
	Oracle OracleConfig     `toml:"oracle"`
	Tables map[string]Table `toml:"tables"`

	// Hash is the SHA-256 of the raw TOML bytes that produced this cartridge.
	// It is computed during parsing and never read from the file itself.
	Hash string `toml:"-"`
}

// LoadFile reads and parses a TOML cartridge from disk.
func LoadFile(path string) (Cartridge, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Cartridge{}, fmt.Errorf("read cartridge %q: %w", path, err)
	}
	return ParseBytes(raw)
}

// ParseBytes parses and validates a TOML cartridge payload.
func ParseBytes(data []byte) (Cartridge, error) {
	var c Cartridge
	if err := toml.Unmarshal(data, &c); err != nil {
		return Cartridge{}, fmt.Errorf("parse cartridge toml: %w", err)
	}
	if len(c.Tables) == 0 {
		return Cartridge{}, errors.New("cartridge must define at least one table")
	}
	for name, tbl := range c.Tables {
		if len(tbl.Entries) == 0 {
			return Cartridge{}, fmt.Errorf("table %q has no entries", name)
		}
		for _, e := range tbl.Entries {
			if e.Weight <= 0 {
				return Cartridge{}, fmt.Errorf("table %q entry has non-positive weight %d", name, e.Weight)
			}
			if e.Color != "" && !validHexColor(e.Color) {
				return Cartridge{}, fmt.Errorf("table %q entry has invalid color %q (want #rgb or #rrggbb)", name, e.Color)
			}
		}
		if tbl.totalWeight() <= 0 {
			return Cartridge{}, fmt.Errorf("table %q total weight must be positive", name)
		}
	}
	if chance := strings.TrimSpace(c.Meta.WatchEncounterChance); chance != "" {
		if err := dice.ValidateRollUnder(chance); err != nil {
			return Cartridge{}, fmt.Errorf("meta.watch_encounter_chance: %w", err)
		}
	}
	for name, target := range c.Oracle.Tiers {
		if strings.TrimSpace(name) == "" {
			return Cartridge{}, errors.New("oracle tier name must not be empty")
		}
		if target < 0 {
			return Cartridge{}, fmt.Errorf("oracle tier %q target must not be negative", name)
		}
	}
	c.Hash = contentHash(data)
	return c, nil
}

func validHexColor(value string) bool {
	return hexColorRe.MatchString(value)
}

// RollTable picks a weighted entry from a named table and expands inline tokens.
func (c Cartridge) RollTable(rng *rand.Rand, tableName string) (string, error) {
	entry, err := c.RollEntry(rng, tableName)
	return entry.Value, err
}

// RollEntry is RollTable plus the entry metadata, so callers can persist
// presentation hints such as a terrain colour alongside the rolled value.
func (c Cartridge) RollEntry(rng *rand.Rand, tableName string) (Entry, error) {
	if rng == nil {
		return Entry{}, errors.New("rng must not be nil")
	}
	return c.resolveEntry(rng, tableName, 0)
}

func (c Cartridge) resolveEntry(rng *rand.Rand, tableName string, depth int) (Entry, error) {
	if depth > DefaultMaxDepth {
		return Entry{}, fmt.Errorf("max table expansion depth (%d) exceeded at %q", DefaultMaxDepth, tableName)
	}
	tbl, ok := c.Tables[tableName]
	if !ok {
		return Entry{}, fmt.Errorf("unknown table %q", tableName)
	}

	pick := rng.Intn(tbl.totalWeight())
	running := 0
	var chosen Entry
	for _, e := range tbl.Entries {
		running += e.Weight
		if pick < running {
			chosen = e
			break
		}
	}

	value, err := c.interpolate(rng, chosen.Value, depth+1)
	if err != nil {
		return Entry{}, err
	}
	chosen.Value = value
	return chosen, nil
}

func (c Cartridge) resolveTable(rng *rand.Rand, tableName string, depth int) (string, error) {
	entry, err := c.resolveEntry(rng, tableName, depth)
	return entry.Value, err
}

func (c Cartridge) interpolate(rng *rand.Rand, template string, depth int) (string, error) {
	var resolveErr error
	out := tokenRe.ReplaceAllStringFunc(template, func(match string) string {
		if resolveErr != nil {
			return match
		}
		parts := tokenRe.FindStringSubmatch(match)
		if len(parts) != 3 {
			return match
		}
		kind, arg := parts[1], parts[2]
		switch kind {
		case "table":
			val, err := c.resolveTable(rng, arg, depth)
			if err != nil {
				resolveErr = err
				return match
			}
			return val
		case "roll":
			res, err := dice.ParseAndRoll(rng, arg)
			if err != nil {
				resolveErr = err
				return match
			}
			return strconv.Itoa(res.Total)
		case "oracle":
			val, err := c.pickSpark(rng, arg)
			if err != nil {
				resolveErr = err
				return match
			}
			return val
		default:
			resolveErr = fmt.Errorf("unsupported token kind %q", kind)
			return match
		}
	})

	if resolveErr != nil {
		return "", resolveErr
	}
	return out, nil
}

func (c Cartridge) pickSpark(rng *rand.Rand, kind string) (string, error) {
	var list []string
	switch kind {
	case "action":
		list = c.Oracle.Sparks.Actions
	case "subject":
		list = c.Oracle.Sparks.Subjects
	case "twist":
		list = c.Oracle.Sparks.Twists
	default:
		return "", fmt.Errorf("unknown oracle spark %q", kind)
	}
	if len(list) == 0 {
		return "", fmt.Errorf("oracle spark list %q is empty", kind)
	}
	return list[rng.Intn(len(list))], nil
}
