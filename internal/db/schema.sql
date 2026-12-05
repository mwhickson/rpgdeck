PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS campaigns (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    active_cartridge TEXT NOT NULL,
    world_day INTEGER NOT NULL DEFAULT 1,
    world_watch INTEGER NOT NULL DEFAULT 1,
    party_q INTEGER NOT NULL DEFAULT 3,
    party_r INTEGER NOT NULL DEFAULT 3
);

CREATE TABLE IF NOT EXISTS hexes (
    campaign_id TEXT NOT NULL,
    q INTEGER NOT NULL,
    r INTEGER NOT NULL,
    state TEXT NOT NULL DEFAULT 'fogged', -- fogged | rumoured | revealed
    terrain TEXT NOT NULL DEFAULT '',
    landmark TEXT NOT NULL DEFAULT '',
    encounter_gm TEXT NOT NULL DEFAULT '',
    encounter_revealed INTEGER NOT NULL DEFAULT 0,
    notes TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (campaign_id, q, r),
    FOREIGN KEY (campaign_id) REFERENCES campaigns(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS clocks (
    id TEXT PRIMARY KEY,
    campaign_id TEXT NOT NULL,
    name TEXT NOT NULL,
    category TEXT NOT NULL DEFAULT 'supply', -- supply | faction | danger
    current INTEGER NOT NULL DEFAULT 0,
    max INTEGER NOT NULL DEFAULT 6,
    player_visible INTEGER NOT NULL DEFAULT 1,
    FOREIGN KEY (campaign_id) REFERENCES campaigns(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS session_log (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    campaign_id TEXT NOT NULL,
    timestamp TEXT NOT NULL,
    entry_type TEXT NOT NULL, -- move | roll | oracle | clock | note
    summary TEXT NOT NULL,
    details_json TEXT NOT NULL DEFAULT '{}',
    FOREIGN KEY (campaign_id) REFERENCES campaigns(id) ON DELETE CASCADE
);