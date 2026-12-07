package app

import (
	"database/sql"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"sync"
	"time"

	"github.com/mwhickson/rpgdeck/internal/buildinfo"
	"github.com/mwhickson/rpgdeck/internal/cartridge"
	"github.com/mwhickson/rpgdeck/internal/dice"
)

type Service struct {
	db          *sql.DB
	cartridge   cartridge.Cartridge
	mu          sync.Mutex
	rng         *rand.Rand
	spoilerMask bool
	exportDir   string
}

type CartridgeInfo struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version string `json:"version"`
	System  string `json:"system"`
	Hash    string `json:"hash"`
}

// CartridgeIdentityStatus reports whether a stored campaign identity still
// matches the active cartridge.
type CartridgeIdentityStatus struct {
	Matches bool               `json:"matches"`
	Stored  cartridge.Identity `json:"stored"`
	Active  cartridge.Identity `json:"active"`
	Changed []string           `json:"changed"`
	Message string             `json:"message"`
}

func NewService(conn *sql.DB, cart cartridge.Cartridge) *Service {
	return &Service{
		db:          conn,
		cartridge:   cart,
		rng:         rand.New(rand.NewSource(time.Now().UnixNano())),
		spoilerMask: true,
	}
}

func (s *Service) Info() CartridgeInfo {
	meta := s.cartridge.Meta
	return CartridgeInfo{
		ID:      meta.ID,
		Name:    meta.Name,
		Version: meta.Version,
		System:  meta.System,
		Hash:    s.cartridge.Hash,
	}
}

// CartridgeIdentity returns the active cartridge's pinned identity.
func (s *Service) CartridgeIdentity() cartridge.Identity {
	return s.cartridge.Identity()
}

// CheckCartridgeIdentity compares a stored campaign identity with the active
// cartridge. A mismatch is reported, never applied silently.
func (s *Service) CheckCartridgeIdentity(stored cartridge.Identity) CartridgeIdentityStatus {
	active := s.cartridge.Identity()
	mismatch := cartridge.CompareIdentity(stored, active)
	if mismatch == nil {
		return CartridgeIdentityStatus{
			Matches: true,
			Stored:  stored,
			Active:  active,
			Message: "cartridge matches saved campaign",
		}
	}
	return CartridgeIdentityStatus{
		Matches: false,
		Stored:  stored,
		Active:  active,
		Changed: mismatch.Changed,
		Message: mismatch.Error(),
	}
}

// BuildInfo returns the local build identity embedded at compile time.
func (s *Service) BuildInfo() buildinfo.Info {
	return buildinfo.Current()
}

func (s *Service) RollDice(expr string) (dice.RollResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return dice.ParseAndRoll(s.rng, expr)
}

func (s *Service) AskOracle(likelihood string) (dice.OracleResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	target, ok := s.cartridge.OracleTarget(likelihood)
	if !ok {
		return dice.OracleResult{}, fmt.Errorf("unknown oracle likelihood %q", likelihood)
	}
	return dice.AskOracle(s.rng, likelihood, target, s.cartridge.Oracle.Sparks.Twists)
}

// EncounterCheck reports a watch encounter roll driven by the cartridge.
type EncounterCheck struct {
	Chance    string `json:"chance"`
	Rolls     []int  `json:"rolls"`
	Total     int    `json:"total"`
	Target    int    `json:"target"`
	Triggered bool   `json:"triggered"`
	Encounter string `json:"encounter,omitempty"`
}

// CheckWatchEncounter evaluates the cartridge's watch encounter chance and, on
// success, rolls an encounter from the cartridge.
func (s *Service) CheckWatchEncounter() (EncounterCheck, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return rollWatchEncounter(s.rng, s.cartridge)
}

func rollWatchEncounter(rng *rand.Rand, cart cartridge.Cartridge) (EncounterCheck, error) {
	chance := strings.TrimSpace(cart.Meta.WatchEncounterChance)
	if chance == "" {
		return EncounterCheck{}, errors.New("cartridge does not define watch_encounter_chance")
	}
	res, err := dice.ParseRollUnder(rng, chance)
	if err != nil {
		return EncounterCheck{}, fmt.Errorf("watch encounter chance: %w", err)
	}

	check := EncounterCheck{
		Chance:    chance,
		Rolls:     res.Rolls,
		Total:     res.Total,
		Target:    res.Target,
		Triggered: res.Success,
	}
	if res.Success {
		check.Encounter, err = cart.RollTable(rng, "encounter")
		if err != nil {
			return EncounterCheck{}, fmt.Errorf("roll encounter: %w", err)
		}
	}
	return check, nil
}

// OracleTiers returns the cartridge's likelihood options for UI use.
func (s *Service) OracleTiers() []cartridge.OracleTier {
	return s.cartridge.OracleTiers()
}

func (s *Service) RollTable(tableName string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cartridge.RollTable(s.rng, tableName)
}
