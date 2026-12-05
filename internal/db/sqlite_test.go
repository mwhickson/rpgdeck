package db

import (
	"context"
	"testing"
)

func TestOpenAndInsertCampaignFlow(t *testing.T) {
	ctx := context.Background()
	conn, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("Open(:memory:) failed: %v", err)
	}
	defer func() { _ = conn.Close() }()

	_, err = conn.ExecContext(ctx, `
		INSERT INTO campaigns (id, name, active_cartridge, world_day, world_watch, party_q, party_r)
		VALUES ('camp-1', 'Test Frontier', 'starter.toml', 1, 1, 3, 3)
	`)
	if err != nil {
		t.Fatalf("insert campaign failed: %v", err)
	}

	_, err = conn.ExecContext(ctx, `
		INSERT INTO hexes (campaign_id, q, r, state, terrain, encounter_gm, encounter_revealed)
		VALUES ('camp-1', 3, 3, 'revealed', 'Open Plains', 'Quiet camp', 1)
	`)
	if err != nil {
		t.Fatalf("insert hex failed: %v", err)
	}

	var terrain string
	err = conn.QueryRowContext(ctx, `
		SELECT terrain FROM hexes WHERE campaign_id = ? AND q = ? AND r = ?
	`, "camp-1", 3, 3).Scan(&terrain)
	if err != nil {
		t.Fatalf("query hex failed: %v", err)
	}
	if terrain != "Open Plains" {
		t.Fatalf("terrain = %q, want %q", terrain, "Open Plains")
	}
}
