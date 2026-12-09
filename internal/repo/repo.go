package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// ErrNotFound is returned (wrapped) when a requested row does not exist.
var ErrNotFound = errors.New("not found")

// executor is the subset of *sql.DB and *sql.Tx the store needs.
type executor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// store holds the query surface shared by Repo and Tx so CRUD lives in one place.
type store struct {
	exec executor
}

// Repo is the SQL-backed persistence layer for campaign state.
type Repo struct {
	db *sql.DB
	*store
}

// Tx exposes the same CRUD methods inside an explicit transaction.
type Tx struct {
	*store
}

// New wraps an open SQLite connection.
func New(db *sql.DB) *Repo {
	return &Repo{db: db, store: &store{exec: db}}
}

// WithTx runs fn inside a transaction. The transaction commits when fn returns
// nil and rolls back otherwise, including panics.
func (r *Repo) WithTx(ctx context.Context, fn func(*Tx) error) (err error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
	}()

	if err := fn(&Tx{store: &store{exec: tx}}); err != nil {
		_ = tx.Rollback()
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

// --- Campaigns ---

func (s *store) CreateCampaign(ctx context.Context, c Campaign) error {
	_, err := s.exec.ExecContext(ctx, `
		INSERT INTO campaigns
			(id, name, active_cartridge, cartridge_version, cartridge_hash,
			 world_day, world_watch, party_q, party_r)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		c.ID, c.Name, c.ActiveCartridge, c.CartridgeVersion, c.CartridgeHash,
		c.WorldDay, c.WorldWatch, c.PartyQ, c.PartyR,
	)
	if err != nil {
		return fmt.Errorf("create campaign %q: %w", c.ID, err)
	}
	return nil
}

func (s *store) GetCampaign(ctx context.Context, id string) (Campaign, error) {
	row := s.exec.QueryRowContext(ctx, `
		SELECT id, name, active_cartridge, cartridge_version, cartridge_hash,
		       world_day, world_watch, party_q, party_r
		FROM campaigns WHERE id = ?
	`, id)

	var c Campaign
	err := row.Scan(
		&c.ID, &c.Name, &c.ActiveCartridge, &c.CartridgeVersion, &c.CartridgeHash,
		&c.WorldDay, &c.WorldWatch, &c.PartyQ, &c.PartyR,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Campaign{}, fmt.Errorf("campaign %q: %w", id, ErrNotFound)
	}
	if err != nil {
		return Campaign{}, fmt.Errorf("get campaign %q: %w", id, err)
	}
	return c, nil
}

func (s *store) ListCampaigns(ctx context.Context) ([]Campaign, error) {
	rows, err := s.exec.QueryContext(ctx, `
		SELECT id, name, active_cartridge, cartridge_version, cartridge_hash,
		       world_day, world_watch, party_q, party_r
		FROM campaigns ORDER BY id
	`)
	if err != nil {
		return nil, fmt.Errorf("list campaigns: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []Campaign
	for rows.Next() {
		var c Campaign
		if err := rows.Scan(
			&c.ID, &c.Name, &c.ActiveCartridge, &c.CartridgeVersion, &c.CartridgeHash,
			&c.WorldDay, &c.WorldWatch, &c.PartyQ, &c.PartyR,
		); err != nil {
			return nil, fmt.Errorf("scan campaign: %w", err)
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate campaigns: %w", err)
	}
	return out, nil
}

func (s *store) UpdateCampaign(ctx context.Context, c Campaign) error {
	res, err := s.exec.ExecContext(ctx, `
		UPDATE campaigns SET
			name = ?, active_cartridge = ?, cartridge_version = ?, cartridge_hash = ?,
			world_day = ?, world_watch = ?, party_q = ?, party_r = ?
		WHERE id = ?
	`,
		c.Name, c.ActiveCartridge, c.CartridgeVersion, c.CartridgeHash,
		c.WorldDay, c.WorldWatch, c.PartyQ, c.PartyR, c.ID,
	)
	if err != nil {
		return fmt.Errorf("update campaign %q: %w", c.ID, err)
	}
	return requireAffected(res, "campaign", c.ID)
}

func (s *store) DeleteCampaign(ctx context.Context, id string) error {
	res, err := s.exec.ExecContext(ctx, `DELETE FROM campaigns WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete campaign %q: %w", id, err)
	}
	return requireAffected(res, "campaign", id)
}

// --- Hexes ---

func (s *store) UpsertHex(ctx context.Context, h Hex) error {
	_, err := s.exec.ExecContext(ctx, `
		INSERT INTO hexes
			(campaign_id, q, r, state, terrain, color, landmark, encounter_gm,
			 encounter_revealed, notes)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(campaign_id, q, r) DO UPDATE SET
			state = excluded.state,
			terrain = excluded.terrain,
			color = excluded.color,
			landmark = excluded.landmark,
			encounter_gm = excluded.encounter_gm,
			encounter_revealed = excluded.encounter_revealed,
			notes = excluded.notes
	`,
		h.CampaignID, h.Q, h.R, h.State, h.Terrain, h.Color, h.Landmark, h.EncounterGM,
		boolToInt(h.EncounterRevealed), h.Notes,
	)
	if err != nil {
		return fmt.Errorf("upsert hex (%d,%d) for %q: %w", h.Q, h.R, h.CampaignID, err)
	}
	return nil
}

func (s *store) GetHex(ctx context.Context, campaignID string, q, r int) (Hex, error) {
	row := s.exec.QueryRowContext(ctx, `
		SELECT campaign_id, q, r, state, terrain, color, landmark, encounter_gm,
		       encounter_revealed, notes
		FROM hexes WHERE campaign_id = ? AND q = ? AND r = ?
	`, campaignID, q, r)

	h, err := scanHex(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Hex{}, fmt.Errorf("hex (%d,%d) in %q: %w", q, r, campaignID, ErrNotFound)
	}
	if err != nil {
		return Hex{}, fmt.Errorf("get hex (%d,%d) in %q: %w", q, r, campaignID, err)
	}
	return h, nil
}

func (s *store) ListHexes(ctx context.Context, campaignID string) ([]Hex, error) {
	rows, err := s.exec.QueryContext(ctx, `
		SELECT campaign_id, q, r, state, terrain, color, landmark, encounter_gm,
		       encounter_revealed, notes
		FROM hexes WHERE campaign_id = ? ORDER BY q, r
	`, campaignID)
	if err != nil {
		return nil, fmt.Errorf("list hexes for %q: %w", campaignID, err)
	}
	defer func() { _ = rows.Close() }()

	var out []Hex
	for rows.Next() {
		h, err := scanHex(rows)
		if err != nil {
			return nil, fmt.Errorf("scan hex: %w", err)
		}
		out = append(out, h)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate hexes: %w", err)
	}
	return out, nil
}

func (s *store) DeleteHex(ctx context.Context, campaignID string, q, r int) error {
	res, err := s.exec.ExecContext(ctx,
		`DELETE FROM hexes WHERE campaign_id = ? AND q = ? AND r = ?`,
		campaignID, q, r,
	)
	if err != nil {
		return fmt.Errorf("delete hex (%d,%d) in %q: %w", q, r, campaignID, err)
	}
	return requireAffected(res, "hex", fmt.Sprintf("%s:%d,%d", campaignID, q, r))
}

// --- Clocks ---

func (s *store) UpsertClock(ctx context.Context, c Clock) error {
	_, err := s.exec.ExecContext(ctx, `
		INSERT INTO clocks
			(id, campaign_id, name, category, current, max, player_visible)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			campaign_id = excluded.campaign_id,
			name = excluded.name,
			category = excluded.category,
			current = excluded.current,
			max = excluded.max,
			player_visible = excluded.player_visible
	`,
		c.ID, c.CampaignID, c.Name, c.Category, c.Current, c.Max, boolToInt(c.PlayerVisible),
	)
	if err != nil {
		return fmt.Errorf("upsert clock %q: %w", c.ID, err)
	}
	return nil
}

func (s *store) GetClock(ctx context.Context, id string) (Clock, error) {
	row := s.exec.QueryRowContext(ctx, `
		SELECT id, campaign_id, name, category, current, max, player_visible
		FROM clocks WHERE id = ?
	`, id)

	c, err := scanClock(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Clock{}, fmt.Errorf("clock %q: %w", id, ErrNotFound)
	}
	if err != nil {
		return Clock{}, fmt.Errorf("get clock %q: %w", id, err)
	}
	return c, nil
}

func (s *store) ListClocks(ctx context.Context, campaignID string) ([]Clock, error) {
	rows, err := s.exec.QueryContext(ctx, `
		SELECT id, campaign_id, name, category, current, max, player_visible
		FROM clocks WHERE campaign_id = ? ORDER BY id
	`, campaignID)
	if err != nil {
		return nil, fmt.Errorf("list clocks for %q: %w", campaignID, err)
	}
	defer func() { _ = rows.Close() }()

	var out []Clock
	for rows.Next() {
		c, err := scanClock(rows)
		if err != nil {
			return nil, fmt.Errorf("scan clock: %w", err)
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate clocks: %w", err)
	}
	return out, nil
}

func (s *store) DeleteClock(ctx context.Context, id string) error {
	res, err := s.exec.ExecContext(ctx, `DELETE FROM clocks WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete clock %q: %w", id, err)
	}
	return requireAffected(res, "clock", id)
}

// --- Rumours ---

func (s *store) UpsertRumour(ctx context.Context, r Rumour) error {
	_, err := s.exec.ExecContext(ctx, `
		INSERT INTO rumours
			(id, campaign_id, target_q, target_r, title, stakes, status)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			campaign_id = excluded.campaign_id,
			target_q = excluded.target_q,
			target_r = excluded.target_r,
			title = excluded.title,
			stakes = excluded.stakes,
			status = excluded.status
	`,
		r.ID, r.CampaignID, r.TargetQ, r.TargetR, r.Title, r.Stakes, r.Status,
	)
	if err != nil {
		return fmt.Errorf("upsert rumour %q: %w", r.ID, err)
	}
	return nil
}

func (s *store) GetRumour(ctx context.Context, id string) (Rumour, error) {
	row := s.exec.QueryRowContext(ctx, `
		SELECT id, campaign_id, target_q, target_r, title, stakes, status
		FROM rumours WHERE id = ?
	`, id)

	r, err := scanRumour(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Rumour{}, fmt.Errorf("rumour %q: %w", id, ErrNotFound)
	}
	if err != nil {
		return Rumour{}, fmt.Errorf("get rumour %q: %w", id, err)
	}
	return r, nil
}

func (s *store) ListRumours(ctx context.Context, campaignID string) ([]Rumour, error) {
	rows, err := s.exec.QueryContext(ctx, `
		SELECT id, campaign_id, target_q, target_r, title, stakes, status
		FROM rumours WHERE campaign_id = ? ORDER BY id
	`, campaignID)
	if err != nil {
		return nil, fmt.Errorf("list rumours for %q: %w", campaignID, err)
	}
	defer func() { _ = rows.Close() }()

	var out []Rumour
	for rows.Next() {
		r, err := scanRumour(rows)
		if err != nil {
			return nil, fmt.Errorf("scan rumour: %w", err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rumours: %w", err)
	}
	return out, nil
}

func (s *store) DeleteRumour(ctx context.Context, id string) error {
	res, err := s.exec.ExecContext(ctx, `DELETE FROM rumours WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete rumour %q: %w", id, err)
	}
	return requireAffected(res, "rumour", id)
}

// --- Session log ---

func (s *store) AppendLog(ctx context.Context, e SessionLog) (int64, error) {
	details := e.DetailsJSON
	if details == "" {
		details = "{}"
	}
	res, err := s.exec.ExecContext(ctx, `
		INSERT INTO session_log
			(campaign_id, timestamp, entry_type, summary, details_json)
		VALUES (?, ?, ?, ?, ?)
	`, e.CampaignID, e.Timestamp, e.EntryType, e.Summary, details)
	if err != nil {
		return 0, fmt.Errorf("append log for %q: %w", e.CampaignID, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("log id: %w", err)
	}
	return id, nil
}

// ClearLog removes every stored entry for a campaign.
func (s *store) ClearLog(ctx context.Context, campaignID string) error {
	if _, err := s.exec.ExecContext(ctx,
		`DELETE FROM session_log WHERE campaign_id = ?`, campaignID,
	); err != nil {
		return fmt.Errorf("clear log for %q: %w", campaignID, err)
	}
	return nil
}

// ListLog returns entries in chronological order. A positive limit returns the
// most recent N entries, still ordered oldest to newest.
func (s *store) ListLog(ctx context.Context, campaignID string, limit int) ([]SessionLog, error) {
	query := `
		SELECT id, campaign_id, timestamp, entry_type, summary, details_json
		FROM session_log WHERE campaign_id = ? ORDER BY id ASC`
	args := []any{campaignID}
	if limit > 0 {
		query = `
			SELECT id, campaign_id, timestamp, entry_type, summary, details_json
			FROM session_log WHERE campaign_id = ? ORDER BY id DESC LIMIT ?`
		args = append(args, limit)
	}

	rows, err := s.exec.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list log for %q: %w", campaignID, err)
	}
	defer func() { _ = rows.Close() }()

	var out []SessionLog
	for rows.Next() {
		var e SessionLog
		if err := rows.Scan(
			&e.ID, &e.CampaignID, &e.Timestamp, &e.EntryType, &e.Summary, &e.DetailsJSON,
		); err != nil {
			return nil, fmt.Errorf("scan log entry: %w", err)
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate log: %w", err)
	}

	if limit > 0 {
		for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
			out[i], out[j] = out[j], out[i]
		}
	}
	return out, nil
}

// --- helpers ---

type scannable interface {
	Scan(dest ...any) error
}

func scanHex(src scannable) (Hex, error) {
	var (
		h        Hex
		revealed int
	)
	if err := src.Scan(
		&h.CampaignID, &h.Q, &h.R, &h.State, &h.Terrain, &h.Color, &h.Landmark,
		&h.EncounterGM, &revealed, &h.Notes,
	); err != nil {
		return Hex{}, err
	}
	h.EncounterRevealed = revealed != 0
	return h, nil
}

func scanClock(src scannable) (Clock, error) {
	var (
		c       Clock
		visible int
	)
	if err := src.Scan(
		&c.ID, &c.CampaignID, &c.Name, &c.Category, &c.Current, &c.Max, &visible,
	); err != nil {
		return Clock{}, err
	}
	c.PlayerVisible = visible != 0
	return c, nil
}

func scanRumour(src scannable) (Rumour, error) {
	var r Rumour
	if err := src.Scan(
		&r.ID, &r.CampaignID, &r.TargetQ, &r.TargetR, &r.Title, &r.Stakes, &r.Status,
	); err != nil {
		return Rumour{}, err
	}
	return r, nil
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func requireAffected(res sql.Result, kind, id string) error {
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s %q rows affected: %w", kind, id, err)
	}
	if n == 0 {
		return fmt.Errorf("%s %q: %w", kind, id, ErrNotFound)
	}
	return nil
}
