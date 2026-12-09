package db

import (
	"context"
	"database/sql"
	"path/filepath"
	"strconv"
	"strings"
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

func TestFreshDatabaseReachesLatestVersion(t *testing.T) {
	ctx := context.Background()
	conn, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("Open(:memory:) failed: %v", err)
	}
	defer func() { _ = conn.Close() }()

	version, err := schemaVersion(ctx, conn)
	if err != nil {
		t.Fatalf("schemaVersion: %v", err)
	}
	want := migrations[len(migrations)-1].version
	if version != want {
		t.Fatalf("schema version = %d, want %d", version, want)
	}

	for _, table := range []string{"campaigns", "hexes", "clocks", "rumours", "session_log"} {
		var name string
		err := conn.QueryRowContext(ctx,
			"SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?", table,
		).Scan(&name)
		if err != nil {
			t.Errorf("table %q is missing: %v", table, err)
		}
	}

	if _, err := conn.ExecContext(ctx,
		"SELECT cartridge_version, cartridge_hash FROM campaigns LIMIT 0",
	); err != nil {
		t.Errorf("campaign cartridge identity columns missing: %v", err)
	}
}

func TestMigrateIsIdempotent(t *testing.T) {
	ctx := context.Background()
	conn, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("Open(:memory:) failed: %v", err)
	}
	defer func() { _ = conn.Close() }()

	if _, err := conn.ExecContext(ctx, `
		INSERT INTO campaigns (id, name, active_cartridge)
		VALUES ('camp-1', 'Test Frontier', 'starter-frontier')
	`); err != nil {
		t.Fatalf("insert campaign: %v", err)
	}

	if err := Migrate(ctx, conn); err != nil {
		t.Fatalf("second Migrate failed: %v", err)
	}

	var name string
	if err := conn.QueryRowContext(ctx,
		"SELECT name FROM campaigns WHERE id = 'camp-1'",
	).Scan(&name); err != nil {
		t.Fatalf("campaign did not survive second migrate: %v", err)
	}
	if name != "Test Frontier" {
		t.Fatalf("campaign name = %q, want Test Frontier", name)
	}
}

func TestMigrateUpgradesExistingDatabase(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "campaign.sqlite")

	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open raw sqlite: %v", err)
	}
	raw.SetMaxOpenConns(1)
	raw.SetMaxIdleConns(1)

	if err := applyMigration(ctx, raw, migrations[0]); err != nil {
		t.Fatalf("apply base migration: %v", err)
	}
	if _, err := raw.ExecContext(ctx, `
		INSERT INTO campaigns (id, name, active_cartridge)
		VALUES ('camp-1', 'Legacy Frontier', 'legacy.toml')
	`); err != nil {
		t.Fatalf("insert legacy campaign: %v", err)
	}
	if err := raw.Close(); err != nil {
		t.Fatalf("close raw sqlite: %v", err)
	}

	conn, err := Open(ctx, path)
	if err != nil {
		t.Fatalf("Open upgraded database: %v", err)
	}
	defer func() { _ = conn.Close() }()

	version, err := schemaVersion(ctx, conn)
	if err != nil {
		t.Fatalf("schemaVersion: %v", err)
	}
	if want := migrations[len(migrations)-1].version; version != want {
		t.Fatalf("schema version = %d, want %d", version, want)
	}

	var (
		name    string
		cartVer string
		cartSum string
	)
	if err := conn.QueryRowContext(ctx, `
		SELECT name, cartridge_version, cartridge_hash
		FROM campaigns WHERE id = 'camp-1'
	`).Scan(&name, &cartVer, &cartSum); err != nil {
		t.Fatalf("query upgraded campaign: %v", err)
	}
	if name != "Legacy Frontier" {
		t.Errorf("campaign name = %q, want Legacy Frontier", name)
	}
	if cartVer != "" || cartSum != "" {
		t.Errorf("new cartridge columns = (%q, %q), want empty defaults", cartVer, cartSum)
	}

	var rumourTable string
	if err := conn.QueryRowContext(ctx,
		"SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'rumours'",
	).Scan(&rumourTable); err != nil {
		t.Errorf("rumours table missing after upgrade: %v", err)
	}

	if _, err := conn.ExecContext(ctx, `
		INSERT INTO hexes (campaign_id, q, r, state, color)
		VALUES ('camp-1', 0, 0, 'revealed', '#33503a')
	`); err != nil {
		t.Errorf("hex color column missing after upgrade: %v", err)
	}
}

func TestMigrateRejectsNewerSchema(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "future.sqlite")

	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open raw sqlite: %v", err)
	}
	raw.SetMaxOpenConns(1)
	raw.SetMaxIdleConns(1)
	future := migrations[len(migrations)-1].version + 1
	if _, err := raw.ExecContext(ctx, "PRAGMA user_version = "+strconv.Itoa(future)); err != nil {
		_ = raw.Close()
		t.Fatalf("set future schema version: %v", err)
	}
	if err := raw.Close(); err != nil {
		t.Fatalf("close raw sqlite: %v", err)
	}

	_, err = Open(ctx, path)
	if err == nil {
		t.Fatal("Open accepted a newer schema version")
	}
	if !strings.Contains(err.Error(), "newer than supported") {
		t.Fatalf("Open error = %v, want a newer-schema error", err)
	}
}
