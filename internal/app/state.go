package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mwhickson/rpgdeck/internal/buildinfo"
	"github.com/mwhickson/rpgdeck/internal/cartridge"
	"github.com/mwhickson/rpgdeck/internal/hex"
	"github.com/mwhickson/rpgdeck/internal/repo"
)

const (
	defaultCampaignID   = "campaign-1"
	defaultCampaignName = "Frontier Sandbox"
	boardRadius         = 3
	watchesPerDay       = 3
	recentLogLimit      = 200
)

// ErrNoCampaign is returned when state is requested before a campaign exists.
var ErrNoCampaign = errors.New("no campaign")

// StateSnapshot is the state the frontend hydrates from. The full snapshot
// includes hidden hex content so the solo UI can honour the spoiler toggle;
// LoadPlayerState strips it for player-facing views.
type StateSnapshot struct {
	Campaign        repo.Campaign           `json:"campaign"`
	Hexes           []repo.Hex              `json:"hexes"`
	Clocks          []repo.Clock            `json:"clocks"`
	Rumours         []repo.Rumour           `json:"rumours"`
	Log             []repo.SessionLog       `json:"log"`
	Cartridge       CartridgeInfo           `json:"cartridge"`
	Build           buildinfo.Info          `json:"build"`
	CartridgeStatus CartridgeIdentityStatus `json:"cartridgeStatus"`
	OracleTiers     []cartridge.OracleTier  `json:"oracleTiers"`
	SpoilerMask     bool                    `json:"spoilerMask"`
	WatchesPerDay   int                     `json:"watchesPerDay"`
}

// LoadState returns a full snapshot, creating the default campaign on first
// run so the frontend never renders hardcoded seed data.
func (s *Service) LoadState() (StateSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ctx := context.Background()
	r := repo.New(s.db)
	if _, err := s.ensureCampaign(ctx, r); err != nil {
		return StateSnapshot{}, err
	}
	return s.snapshot(ctx, r, false)
}

// LoadPlayerState returns the player-safe subset of the snapshot. Hidden hex
// content, hidden log details, non-visible clocks, and inactive rumours are
// removed before the payload leaves Go.
func (s *Service) LoadPlayerState() (StateSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ctx := context.Background()
	r := repo.New(s.db)
	if _, err := s.ensureCampaign(ctx, r); err != nil {
		return StateSnapshot{}, err
	}
	return s.snapshot(ctx, r, true)
}

func (s *Service) snapshot(ctx context.Context, r *repo.Repo, playerSafe bool) (StateSnapshot, error) {
	campaign, err := currentCampaign(ctx, r)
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

	mask := s.spoilerMask
	if playerSafe {
		mask = true
		for i := range hexes {
			hexes[i] = playerSafeHex(hexes[i])
		}

		visible := make([]repo.Clock, 0, len(clocks))
		for _, c := range clocks {
			if c.PlayerVisible {
				visible = append(visible, c)
			}
		}
		clocks = visible

		active := make([]repo.Rumour, 0, len(rumours))
		for _, rumour := range rumours {
			if rumour.Status == repo.RumourStatusActive {
				active = append(active, rumour)
			}
		}
		rumours = active

		// The session log can carry hidden encounter text in summaries or
		// details, so the player payload omits it entirely for now.
		log = nil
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
		OracleTiers:     s.cartridge.OracleTiers(),
		SpoilerMask:     mask,
		WatchesPerDay:   watchesPerDay,
	}, nil
}

// StockHex rolls terrain, landmark, and an encounter for a hex and persists the
// result. The hex stays fogged; the solo UI masks its encounter until reveal.
func (s *Service) StockHex(q, r int) (StateSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ctx := context.Background()
	rp := repo.New(s.db)

	err := rp.WithTx(ctx, func(tx *repo.Tx) error {
		campaign, err := currentCampaign(ctx, tx)
		if err != nil {
			return err
		}
		cell, err := getOrCreateHex(ctx, tx, campaign.ID, q, r)
		if err != nil {
			return err
		}

		if err := s.stockTerrainAndLandmark(&cell); err != nil {
			return err
		}
		if cell.EncounterGM, err = s.cartridge.RollTable(s.rng, "encounter"); err != nil {
			return fmt.Errorf("roll encounter: %w", err)
		}
		if err := tx.UpsertHex(ctx, cell); err != nil {
			return err
		}

		details, err := json.Marshal(hexDetails(cell))
		if err != nil {
			return err
		}
		entry := repo.SessionLog{
			CampaignID:  campaign.ID,
			Timestamp:   nowUTC(),
			EntryType:   repo.EntryTypeNote,
			Summary:     fmt.Sprintf("Stocked hex %s (%s)", hexLabel(q, r), cell.Terrain),
			DetailsJSON: string(details),
		}
		_, err = tx.AppendLog(ctx, entry)
		return err
	})
	if err != nil {
		return StateSnapshot{}, err
	}
	return s.snapshot(ctx, rp, false)
}

// RevealHex stocks any missing terrain or landmark and marks the hex revealed,
// exposing its stored encounter.
func (s *Service) RevealHex(q, r int) (StateSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ctx := context.Background()
	rp := repo.New(s.db)

	err := rp.WithTx(ctx, func(tx *repo.Tx) error {
		campaign, err := currentCampaign(ctx, tx)
		if err != nil {
			return err
		}
		cell, err := getOrCreateHex(ctx, tx, campaign.ID, q, r)
		if err != nil {
			return err
		}

		if err := s.stockTerrainAndLandmark(&cell); err != nil {
			return err
		}
		cell.State = repo.HexStateRevealed
		cell.EncounterRevealed = true
		if err := tx.UpsertHex(ctx, cell); err != nil {
			return err
		}

		details, err := json.Marshal(hexDetails(cell))
		if err != nil {
			return err
		}
		entry := repo.SessionLog{
			CampaignID:  campaign.ID,
			Timestamp:   nowUTC(),
			EntryType:   repo.EntryTypeMove,
			Summary:     fmt.Sprintf("Revealed hex %s", hexLabel(q, r)),
			DetailsJSON: string(details),
		}
		_, err = tx.AppendLog(ctx, entry)
		return err
	})
	if err != nil {
		return StateSnapshot{}, err
	}
	return s.snapshot(ctx, rp, false)
}

type moveDetails struct {
	FromQ       int            `json:"fromQ"`
	FromR       int            `json:"fromR"`
	ToQ         int            `json:"toQ"`
	ToR         int            `json:"toR"`
	Day         int            `json:"day"`
	Watch       int            `json:"watch"`
	DayRollover bool           `json:"dayRollover"`
	Encounter   EncounterCheck `json:"encounter"`
}

// MoveParty moves the party to an adjacent hex, spends one watch, ticks
// clocks, checks for a watch encounter, and reveals the destination. All of
// those writes commit in a single transaction.
func (s *Service) MoveParty(q, r int) (StateSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ctx := context.Background()
	rp := repo.New(s.db)

	err := rp.WithTx(ctx, func(tx *repo.Tx) error {
		campaign, err := currentCampaign(ctx, tx)
		if err != nil {
			return err
		}

		from := hex.Coord{Q: campaign.PartyQ, R: campaign.PartyR}
		to := hex.Coord{Q: q, R: r}
		if to == from {
			return fmt.Errorf("party is already at %s", hexLabel(q, r))
		}
		if hex.Distance(hex.Coord{}, to) > boardRadius {
			return fmt.Errorf("hex %s is outside the board", hexLabel(q, r))
		}
		if hex.Distance(from, to) != 1 {
			return fmt.Errorf("hex %s is not adjacent to the party", hexLabel(q, r))
		}

		dest, err := getOrCreateHex(ctx, tx, campaign.ID, q, r)
		if err != nil {
			return err
		}
		if err := s.stockTerrainAndLandmark(&dest); err != nil {
			return err
		}

		check, err := rollWatchEncounter(s.rng, s.cartridge)
		if err != nil {
			return err
		}
		if check.Triggered && dest.EncounterGM == "" {
			dest.EncounterGM = check.Encounter
		}
		dest.State = repo.HexStateRevealed
		dest.EncounterRevealed = true
		if err := tx.UpsertHex(ctx, dest); err != nil {
			return err
		}

		dayRollover := advanceWatch(&campaign)
		if err := tickClocks(ctx, tx, campaign.ID, dayRollover); err != nil {
			return err
		}
		campaign.PartyQ = q
		campaign.PartyR = r

		summary := fmt.Sprintf("Moved to %s (day %d, watch %d)", hexLabel(q, r), campaign.WorldDay, campaign.WorldWatch)
		if check.Triggered {
			summary += fmt.Sprintf("; encounter: %s", check.Encounter)
		}
		details, err := json.Marshal(moveDetails{
			FromQ:       from.Q,
			FromR:       from.R,
			ToQ:         q,
			ToR:         r,
			Day:         campaign.WorldDay,
			Watch:       campaign.WorldWatch,
			DayRollover: dayRollover,
			Encounter:   check,
		})
		if err != nil {
			return err
		}
		if _, err := tx.AppendLog(ctx, repo.SessionLog{
			CampaignID:  campaign.ID,
			Timestamp:   nowUTC(),
			EntryType:   repo.EntryTypeMove,
			Summary:     summary,
			DetailsJSON: string(details),
		}); err != nil {
			return err
		}

		// Keep the campaign write last so a forced failure rolls back the
		// hex, clock, and log writes above.
		return tx.UpdateCampaign(ctx, campaign)
	})
	if err != nil {
		return StateSnapshot{}, err
	}
	return s.snapshot(ctx, rp, false)
}

// WatchCheck rolls a standalone watch encounter check and records it. It does
// not spend a watch; movement is the only watch cost.
func (s *Service) WatchCheck() (StateSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ctx := context.Background()
	rp := repo.New(s.db)

	err := rp.WithTx(ctx, func(tx *repo.Tx) error {
		campaign, err := currentCampaign(ctx, tx)
		if err != nil {
			return err
		}
		check, err := rollWatchEncounter(s.rng, s.cartridge)
		if err != nil {
			return err
		}

		summary := fmt.Sprintf("Watch check %s -> %d", check.Chance, check.Total)
		if check.Triggered {
			summary += fmt.Sprintf("; encounter: %s", check.Encounter)
		}
		details, err := json.Marshal(check)
		if err != nil {
			return err
		}
		_, err = tx.AppendLog(ctx, repo.SessionLog{
			CampaignID:  campaign.ID,
			Timestamp:   nowUTC(),
			EntryType:   repo.EntryTypeNote,
			Summary:     summary,
			DetailsJSON: string(details),
		})
		return err
	})
	if err != nil {
		return StateSnapshot{}, err
	}
	return s.snapshot(ctx, rp, false)
}

// ToggleSpoilerMask flips the backend-owned spoiler preference and returns the
// refreshed full snapshot.
func (s *Service) ToggleSpoilerMask() (StateSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.spoilerMask = !s.spoilerMask

	ctx := context.Background()
	rp := repo.New(s.db)
	if _, err := s.ensureCampaign(ctx, rp); err != nil {
		return StateSnapshot{}, err
	}
	return s.snapshot(ctx, rp, false)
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
			cell := repo.Hex{
				CampaignID: campaign.ID,
				Q:          q,
				R:          r,
				State:      repo.HexStateFogged,
			}
			if q == campaign.PartyQ && r == campaign.PartyR {
				cell.State = repo.HexStateRevealed
				cell.Terrain = "Open Plains"
				cell.Landmark = "Weathered Waystone"
				cell.EncounterRevealed = true
			}
			if err := tx.UpsertHex(ctx, cell); err != nil {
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

func (s *Service) stockTerrainAndLandmark(h *repo.Hex) error {
	var err error
	if h.Terrain == "" {
		if h.Terrain, err = s.cartridge.RollTable(s.rng, "terrain"); err != nil {
			return fmt.Errorf("roll terrain: %w", err)
		}
	}
	if h.Landmark == "" {
		if h.Landmark, err = s.cartridge.RollTable(s.rng, "landmark"); err != nil {
			return fmt.Errorf("roll landmark: %w", err)
		}
	}
	return nil
}

// advanceWatch spends one watch and rolls over to the next day when the last
// watch is spent.
func advanceWatch(c *repo.Campaign) bool {
	c.WorldWatch++
	if c.WorldWatch <= watchesPerDay {
		return false
	}
	c.WorldWatch = 1
	c.WorldDay++
	return true
}

// tickClocks advances supply clocks on every watch and faction clocks on each
// day rollover. Clocks clamp at their maximum.
func tickClocks(ctx context.Context, tx *repo.Tx, campaignID string, dayRollover bool) error {
	clocks, err := tx.ListClocks(ctx, campaignID)
	if err != nil {
		return err
	}
	for _, c := range clocks {
		advance := c.Category == repo.ClockCategorySupply ||
			(dayRollover && c.Category == repo.ClockCategoryFaction)
		if !advance {
			continue
		}
		if c.Current < c.Max {
			c.Current++
		}
		if err := tx.UpsertClock(ctx, c); err != nil {
			return err
		}
	}
	return nil
}

type hexActionDetails struct {
	Q         int    `json:"q"`
	R         int    `json:"r"`
	Terrain   string `json:"terrain"`
	Landmark  string `json:"landmark"`
	Encounter string `json:"encounter,omitempty"`
}

func hexDetails(h repo.Hex) hexActionDetails {
	return hexActionDetails{
		Q:         h.Q,
		R:         h.R,
		Terrain:   h.Terrain,
		Landmark:  h.Landmark,
		Encounter: h.EncounterGM,
	}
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
