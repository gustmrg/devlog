CREATE TABLE devices(
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  token_digest BLOB UNIQUE,
  pairing_digest BLOB UNIQUE,
  pairing_expires INTEGER,
  config TEXT NOT NULL DEFAULT '{}',
  inventory TEXT NOT NULL DEFAULT '{}',
  inventory_at TEXT,
  created_at TEXT NOT NULL,
  last_seen TEXT
);
INSERT INTO devices(id,name,created_at) SELECT lower(hex(randomblob(16))),device,min(last_run) FROM collector_runs GROUP BY device;
UPDATE collector_runs SET device=(SELECT id FROM devices WHERE name=collector_runs.device);
