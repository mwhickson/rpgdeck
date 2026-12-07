package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mwhickson/rpgdeck/internal/buildinfo"
	"github.com/mwhickson/rpgdeck/internal/cartridge"
	"github.com/mwhickson/rpgdeck/internal/repo"
)

const (
	defaultCampaignID   = "campaign-1"
	defaultCampaignName = "Frontier Sandbox"
	boardRadius         = 3
	recentLogLimit      = 200
)

// ErrNoCampaign is returned when state is requested before a campaign exists.
var ErrNoCampaign = errors.New("no campaign")

// StateSnapshot is the player-safe state the frontend hydrates from.
type StateSnapshot struct {
	Campaign        repo.Campaign           `json:"campaign"`
	Hexes           []repo.Hex              `json:"hexes"`
	Clocks          []repo.Clock            `json:"clocks"`
	Rumours         []repo.Rumour           `json:"rumours"`
	Log             []repo.SessionLog       `json:"log"`
	Cartridge       CartridgeInfo           `json:"cartridge"`
	Build           buildinfo.Info          `json:"build"`
	CartridgeStatus CartridgeIdentityStatus `json:"cartridgeStatus"`
}

// HexActionResult is returned by actions that update a single hex.
type HexActionResult struct {
	Hex repo.Hex        `json:"hex"`
	Log repo.SessionLog `json:"log"`
}

// LoadState returns a full snapshot, creating the default campaign on first
// run so the frontend never renders hardcoded seed data.
func (s *Service) LoadState() (StateSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ctx := context.Background()
	r := repo.New(s.db)

	campaign, err := s.ensureCampaign(ctx, r)
	if err != nil {
		return StateSnapshot{}, err
	}

	hexes, err := r.ListHexes(ctx, campaign.ID)
	if err != nil {
		return StateSnapshot{}, err
	}
	clocks, err := r.ListClocks(ctx, campaign.ID)
	if err != nil {
		return StateSnapshot{}, err
	}
	rumours, err := r.ListRumours(ctx, campaign.ID)
	if err != nil {
		return StateSnapshot{}, err
	}
	log, err := r.ListLog(ctx, campaign.ID, recentLogLimit)
	if err != nil {
		return StateSnapshot{}, err
	}
	for i := range hexes {
		hexes[i] = playerSafeHex(hexes[i])
	}

	status := s.CheckCartridgeIdentity(campaignIdentity(campaign))

	return StateSnapshot{
		Campaign:        campaign,
		Hexes:           hexes,
		Clocks:          clocks,
		Rumours:         rumours,
		Log:             log,
		Cartridge:       s.Info(),
		Build:           buildinfo.Current(),
		CartridgeStatus: status,
	}, nil
}

// StockHex rolls terrain, landmark, and an encounter for a hex and persists the
// result. It is safe for fogged hexes: the returned payload is masked.
func (s *Service) StockHex(q, r int) (HexActionResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ctx := context.Background()
	rp := repo.New(s.db)

	var result HexActionResult
	err := rp.WithTx(ctx, func(tx *repo.Tx) error {
		campaign, err := currentCampaign(ctx, tx)
		if err != nil {
			return err
		}
		hex, err := getOrCreateHex(ctx, tx, campaign.ID, q, r)
		if err != nil {
			return err
		}

		if hex.Terrain == "" {
			if hex.Terrain, err = s.cartridge.RollTable(s.rng, "terrain"); err != nil {
				return fmt.Errorf("roll terrain: %w", err)
			}
		}
		if hex.Landmark == "" {
			if hex.Landmark, err = s.cartridge.RollTable(s.rng, "landmark"); err != nil {
				return fmt.Errorf("roll landmark: %w", err)
			}
		}
		if hex.EncounterGM, err = s.cartridge.RollTable(s.rng, "encounter"); err != nil {
			return fmt.Errorf("roll encounter: %w", err)
		}
		if err := tx.UpsertHex(ctx, hex); err != nil {
			return err
		}

		entry := repo.SessionLog{
			CampaignID: campaign.ID,
			Timestamp:  nowUTC(),
			EntryType:  repo.EntryTypeNote,
			Summary:    fmt.Sprintf("Stocked hex %s (%s)", hexLabel(q, r), hex.Terrain),
		}
		entry.ID, err = tx.AppendLog(ctx, entry)
		if err != nil {
			return err
		}
		result = HexActionResult{Hex: playerSafeHex(hex), Log: entry}
		return nil
	})
	return result, err
}

// RevealHex stocks any missing terrain or landmark and marks the hex revealed.
func (s *Service) RevealHex(q, r int) (HexActionResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ctx := context.Background()
	rp := repo.New(s.db)

	var result HexActionResult
	err := rp.WithTx(ctx, func(tx *repo.Tx) error {
		campaign, err := currentCampaign(ctx, tx)
		if err != nil {
			return err
		}
		hex, err := getOrCreateHex(ctx, tx, campaign.ID, q, r)
		if err != nil {
			return err
		}

		if hex.Terrain == "" {
			if hex.Terrain, err = s.cartridge.RollTable(s.rng, "terrain"); err != nil {
				return fmt.Errorf("roll terrain: %w", err)
			}
		}
		if hex.Landmark == "" {
			if hex.Landmark, err = s.cartridge.RollTable(s.rng, "landmark"); err != nil {
				return fmt.Errorf("roll landmark: %w", err)
			}
		}
		hex.State = repo.HexStateRevealed
		hex.EncounterRevealed = true
		if err := tx.UpsertHex(ctx, hex); err != nil {
			return err
		}

		entry := repo.SessionLog{
			CampaignID: campaign.ID,
			Timestamp:  nowUTC(),
			EntryType:  repo.EntryTypeMove,
			Summary:    fmt.Sprintf("Revealed hex %s", hexLabel(q, r)),
		}
		entry.ID, err = tx.AppendLog(ctx, entry)
		if err != nil {
			return err
		}
		result = HexActionResult{Hex: playerSafeHex(hex), Log: entry}
		return nil
	})
	return result, err
}

// LogEvent appends a session-log entry for a frontend action.
func (s *Service) LogEvent(entryType, summary string) (repo.SessionLog, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if strings.TrimSpace(summary) == "" {
		return repo.SessionLog{}, errors.New("log summary must not be empty")
	}
	entryType = strings.TrimSpace(entryType)
	if entryType == "" {
		entryType = repo.EntryTypeNote
	}

	ctx := context.Background()
	rp := repo.New(s.db)
	campaign, err := currentCampaign(ctx, rp)
	if err != nil {
		return repo.SessionLog{}, err
	}
	entry := repo.SessionLog{
		CampaignID: campaign.ID,
		Timestamp:  nowUTC(),
		EntryType:  entryType,
		Summary:    summary,
	}
	entry.ID, err = rp.AppendLog(ctx, entry)
	if err != nil {
		return repo.SessionLog{}, err
	}
	return entry, nil
}

// ClearLog removes every stored log entry for the active campaign.
func (s *Service) ClearLog() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	ctx := context.Background()
	rp := repo.New(s.db)
	campaign, err := currentCampaign(ctx, rp)
	if err != nil {
		return err
	}
	return rp.ClearLog(ctx, campaign.ID)
}

// AdoptActiveCartridge re-pins the current campaign to the active cartridge
// without rewriting saved hex content.
func (s *Service) AdoptActiveCartridge() (repo.Campaign, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ctx := context.Background()
	rp := repo.New(s.db)
	active := s.cartridge.Identity()

	var updated repo.Campaign
	err := rp.WithTx(ctx, func(tx *repo.Tx) error {
		campaign, err := currentCampaign(ctx, tx)
		if err != nil {
			return err
		}
		campaign.ActiveCartridge = active.ID
		campaign.CartridgeVersion = active.Version
		campaign.CartridgeHash = active.Hash
		if err := tx.UpdateCampaign(ctx, campaign); err != nil {
			return err
		}
		_, err = tx.AppendLog(ctx, repo.SessionLog{
			CampaignID: campaign.ID,
			Timestamp:  nowUTC(),
			EntryType:  repo.EntryTypeNote,
			Summary:    fmt.Sprintf("Adopted cartridge %s %s; saved content retained", active.ID, active.Version),
		})
		if err != nil {
			return err
		}
		updated = campaign
		return nil
	})
	return updated, err
}

// StartNewCampaign replaces the saved campaign with a fresh seeded one. This is
// the explicit choice offered when cartridge identity changes.
func (s *Service) StartNewCampaign() (repo.Campaign, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ctx := context.Background()
	rp := repo.New(s.db)

	var created repo.Campaign
	err := rp.WithTx(ctx, func(tx *repo.Tx) error {
		existing, err := tx.ListCampaigns(ctx)
		if err != nil {
			return err
		}
		for _, c := range existing {
			if err := tx.DeleteCampaign(ctx, c.ID); err != nil {
				return err
			}
		}
		created, err = s.seedCampaign(ctx, tx)
		return err
	})
	return created, err
}

func (s *Service) ensureCampaign(ctx context.Context, r *repo.Repo) (repo.Campaign, error) {
	list, err := r.ListCampaigns(ctx)
	if err != nil {
		return repo.Campaign{}, err
	}
	if len(list) > 0 {
		return list[0], nil
	}

	var created repo.Campaign
	err = r.WithTx(ctx, func(tx *repo.Tx) error {
		var seedErr error
		created, seedErr = s.seedCampaign(ctx, tx)
		return seedErr
	})
	return created, err
}

func (s *Service) seedCampaign(ctx context.Context, tx *repo.Tx) (repo.Campaign, error) {
	identity := s.cartridge.Identity()
	campaign := repo.Campaign{
		ID:               defaultCampaignID,
		Name:             defaultCampaignName,
		ActiveCartridge:  identity.ID,
		CartridgeVersion: identity.Version,
		CartridgeHash:    identity.Hash,
		WorldDay:         1,
		WorldWatch:       1,
		PartyQ:           0,
		PartyR:           0,
	}
	if err := tx.CreateCampaign(ctx, campaign); err != nil {
		return repo.Campaign{}, err
	}

	for q := -boardRadius; q <= boardRadius; q++ {
		rMin := max(-boardRadius, -q-boardRadius)
		rMax := min(boardRadius, -q+boardRadius)
		for r := rMin; r <= rMax; r++ {
			hex := repo.Hex{
				CampaignID: campaign.ID,
				Q:          q,
				R:          r,
				State:      repo.HexStateFogged,
			}
			if q == campaign.PartyQ && r == campaign.PartyR {
				hex.State = repo.HexStateRevealed
				hex.Terrain = "Open Plains"
				hex.Landmark = "Weathered Waystone"
				hex.EncounterRevealed = true
			}
			if err := tx.UpsertHex(ctx, hex); err != nil {
				return repo.Campaign{}, err
			}
		}
	}

	clocks := []repo.Clock{
		{
			ID:            "torches",
			CampaignID:    campaign.ID,
			Name:          "Torches / Rations",
			Category:      repo.ClockCategorySupply,
			Current:       1,
			Max:           6,
			PlayerVisible: true,
		},
		{
			ID:            "wardens",
			CampaignID:    campaign.ID,
			Name:          "Warden Patrols",
			Category:      repo.ClockCategoryFaction,
			Current:       2,
			Max:           6,
			PlayerVisible: true,
		},
	}
	for _, c := range clocks {
		if err := tx.UpsertClock(ctx, c); err != nil {
			return repo.Campaign{}, err
		}
	}

	rumours := []repo.Rumour{
		{
			ID:         "rumour-1",
			CampaignID: campaign.ID,
			TargetQ:    0,
			TargetR:    -2,
			Title:      "Smoke rising past Timberland ridge",
			Status:     repo.RumourStatusActive,
		},
		{
			ID:         "rumour-2",
			CampaignID: campaign.ID,
			TargetQ:    2,
			TargetR:    0,
			Title:      "Missing courier near old ferry",
			Status:     repo.RumourStatusActive,
		},
	}
	for _, rumour := range rumours {
		if err := tx.UpsertRumour(ctx, rumour); err != nil {
			return repo.Campaign{}, err
		}
	}

	if _, err := tx.AppendLog(ctx, repo.SessionLog{
		CampaignID: campaign.ID,
		Timestamp:  nowUTC(),
		EntryType:  repo.EntryTypeNote,
		Summary:    fmt.Sprintf("Campaign created with %s %s", identity.ID, identity.Version),
	}); err != nil {
		return repo.Campaign{}, err
	}

	return campaign, nil
}

type campaignLister interface {
	ListCampaigns(ctx context.Context) ([]repo.Campaign, error)
}

func currentCampaign(ctx context.Context, lister campaignLister) (repo.Campaign, error) {
	list, err := lister.ListCampaigns(ctx)
	if err != nil {
		return repo.Campaign{}, err
	}
	if len(list) == 0 {
		return repo.Campaign{}, ErrNoCampaign
	}
	return list[0], nil
}

func campaignIdentity(c repo.Campaign) cartridge.Identity {
	return cartridge.Identity{
		ID:      c.ActiveCartridge,
		Version: c.CartridgeVersion,
		Hash:    c.CartridgeHash,
	}
}

func getOrCreateHex(ctx context.Context, tx *repo.Tx, campaignID string, q, r int) (repo.Hex, error) {
	hex, err := tx.GetHex(ctx, campaignID, q, r)
	if err == nil {
		return hex, nil
	}
	if errors.Is(err, repo.ErrNotFound) {
		return repo.Hex{
			CampaignID: campaignID,
			Q:          q,
			R:          r,
			State:      repo.HexStateFogged,
		}, nil
	}
	return repo.Hex{}, err
}

func playerSafeHex(h repo.Hex) repo.Hex {
	if h.State != repo.HexStateRevealed && !h.EncounterRevealed {
		h.EncounterGM = ""
		h.Notes = ""
	}
	return h
}

func hexLabel(q, r int) string {
	return fmt.Sprintf("%02d.%02d", q+boardRadius, r+boardRadius)
}

func nowUTC() string {
	return time.Now().UTC().Format(time.RFC3339)
}
