package app

import (
	"database/sql"
	"math/rand"
	"sync"
	"time"

	"github.com/mwhickson/rpgdeck/internal/buildinfo"
	"github.com/mwhickson/rpgdeck/internal/cartridge"
	"github.com/mwhickson/rpgdeck/internal/dice"
)

type Service struct {
	db        *sql.DB
	cartridge cartridge.Cartridge
	mu        sync.Mutex
	rng       *rand.Rand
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
		db:        conn,
		cartridge: cart,
		rng:       rand.New(rand.NewSource(time.Now().UnixNano())),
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

func (s *Service) AskOracle(likelihood string, target int) (dice.OracleResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return dice.AskOracle(s.rng, likelihood, target)
}

func (s *Service) RollTable(tableName string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cartridge.RollTable(s.rng, tableName)
}
