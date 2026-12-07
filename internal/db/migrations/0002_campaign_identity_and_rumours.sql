ALTER TABLE campaigns ADD COLUMN cartridge_version TEXT NOT NULL DEFAULT '';
ALTER TABLE campaigns ADD COLUMN cartridge_hash TEXT NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS rumours (
    id TEXT PRIMARY KEY,
    campaign_id TEXT NOT NULL,
    target_q INTEGER NOT NULL,
    target_r INTEGER NOT NULL,
    title TEXT NOT NULL,
    stakes TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'active', -- active | resolved | expired
    FOREIGN KEY (campaign_id) REFERENCES campaigns(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_session_log_campaign_id
    ON session_log(campaign_id, id);

CREATE INDEX IF NOT EXISTS idx_hexes_campaign_state
    ON hexes(campaign_id, state);

CREATE INDEX IF NOT EXISTS idx_rumours_campaign_status
    ON rumours(campaign_id, status);
