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
