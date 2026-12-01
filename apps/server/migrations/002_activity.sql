CREATE TABLE activity(source TEXT PRIMARY KEY, occurred TEXT NOT NULL, day TEXT NOT NULL, repo TEXT NOT NULL, body TEXT NOT NULL);
CREATE INDEX activity_by_day ON activity(day,occurred);
CREATE TABLE collector_runs(device TEXT,collector TEXT,last_run TEXT NOT NULL,covered_to TEXT NOT NULL,detail TEXT NOT NULL,PRIMARY KEY(device,collector));
