CREATE TABLE projects (
 id TEXT PRIMARY KEY, name TEXT NOT NULL UNIQUE CHECK(trim(name) <> ''), client TEXT,
 color TEXT NOT NULL, estimate_minutes INTEGER CHECK(estimate_minutes >= 0),
 hourly_rate_cents INTEGER CHECK(hourly_rate_cents >= 0), currency TEXT,
 billable_default INTEGER NOT NULL, archived_at TEXT, created_at TEXT NOT NULL, updated_at TEXT NOT NULL,
 CHECK(hourly_rate_cents IS NULL OR currency IS NOT NULL)
);
CREATE TABLE project_repos (repo TEXT PRIMARY KEY, project_id TEXT NOT NULL REFERENCES projects ON DELETE CASCADE);
CREATE TABLE tags (
 id TEXT PRIMARY KEY, name TEXT NOT NULL UNIQUE COLLATE NOCASE CHECK(trim(name) <> ''), color TEXT NOT NULL,
 created_at TEXT NOT NULL, updated_at TEXT NOT NULL
);
CREATE TABLE time_entries (
 id TEXT PRIMARY KEY, project_id TEXT REFERENCES projects ON DELETE RESTRICT, description TEXT NOT NULL,
 day TEXT NOT NULL, start_at TEXT, end_at TEXT, minutes INTEGER, billable INTEGER NOT NULL,
 created_at TEXT NOT NULL, updated_at TEXT NOT NULL,
 CHECK ((start_at IS NULL AND end_at IS NULL AND minutes > 0 AND minutes IS NOT NULL)
 OR (start_at IS NOT NULL AND ((end_at IS NULL AND minutes IS NULL)
 OR (end_at > start_at AND minutes IS NOT NULL AND minutes >= 0))))
);
CREATE UNIQUE INDEX one_running_timer ON time_entries((1)) WHERE start_at IS NOT NULL AND end_at IS NULL;
CREATE TABLE time_entry_tags (entry_id TEXT REFERENCES time_entries ON DELETE CASCADE, tag_id TEXT REFERENCES tags ON DELETE CASCADE, PRIMARY KEY(entry_id, tag_id));
CREATE TABLE time_entry_tickets (entry_id TEXT REFERENCES time_entries ON DELETE CASCADE, ticket TEXT, PRIMARY KEY(entry_id,ticket));
CREATE TABLE sessions (digest BLOB PRIMARY KEY, expires INTEGER NOT NULL);
