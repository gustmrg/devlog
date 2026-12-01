package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type batch struct {
	Device    string
	Collector string
	CoveredTo time.Time
	Error     string
	Skipped   string
	Entries   []Entry
}

func (a *app) ingest(tx *sql.Tx, r *http.Request) (any, error) {
	var b batch
	if e := json.NewDecoder(r.Body).Decode(&b); e != nil || b.Device == "" || b.Collector == "" {
		return nil, invalid("invalid collection batch")
	}
	for _, entry := range b.Entries {
		if entry.Activity == nil || entry.Activity.OccurredAt.IsZero() || entry.Source == "" {
			return nil, invalid("activity needs source and occurrence time")
		}
		var raw string
		e := tx.QueryRow("SELECT body FROM activity WHERE source=?", entry.Source).Scan(&raw)
		if e == nil {
			var old Entry
			if e = json.Unmarshal([]byte(raw), &old); e != nil {
				return nil, e
			}
			entry = mergeEntry(old, entry)
		} else if !errors.Is(e, sql.ErrNoRows) {
			return nil, e
		}
		data, e := json.Marshal(entry)
		if e != nil {
			return nil, e
		}
		at := entry.Activity.OccurredAt
		_, e = tx.Exec("INSERT OR REPLACE INTO activity VALUES(?,?,?,?,?)", entry.Source, at.UTC().Format(stamp), at.In(a.zone).Format(time.DateOnly), entry.Activity.Repo, string(data))
		if e != nil {
			return nil, e
		}
	}
	detail, _ := json.Marshal(record{"entries": len(b.Entries), "error": b.Error, "skipped": b.Skipped})
	covered := ""
	if b.Error == "" && b.Skipped == "" && !b.CoveredTo.IsZero() {
		covered = b.CoveredTo.UTC().Format(stamp)
	}
	_, e := tx.Exec("INSERT INTO collector_runs VALUES(?,?,?,?,?) ON CONFLICT(device,collector) DO UPDATE SET last_run=excluded.last_run,covered_to=max(covered_to,excluded.covered_to),detail=excluded.detail", b.Device, b.Collector, time.Now().UTC().Format(stamp), covered, string(detail))
	return record{"received": len(b.Entries)}, e
}
func devices(tx *sql.Tx, r *http.Request) (any, error) {
	rows, e := tx.Query("SELECT device,collector,last_run,covered_to,detail FROM collector_runs ORDER BY device,collector")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []record{}
	for rows.Next() {
		var d, c, last, to, detail string
		if e = rows.Scan(&d, &c, &last, &to, &detail); e != nil {
			return nil, e
		}
		out = append(out, record{"device": d, "collector": c, "last_run": last, "covered_to": to, "detail": json.RawMessage(detail)})
	}
	return out, rows.Err()
}

type event struct {
	Entry
	ProjectID   string `json:"project_id"`
	Client      string `json:"client"`
	ProjectName string `json:"project_name"`
}

func activity(tx *sql.Tx, q url.Values) ([]event, error) {
	where := []string{"1=1"}
	args := []any{}
	for _, f := range []struct{ k, sql string }{{"from", "day>=?"}, {"to", "day<=?"}, {"repo", "a.repo=?"}, {"project_id", "p.id=?"}, {"client", "p.client=?"}, {"source", "json_extract(body,'$.activity.collector')=?"}, {"kind", "json_extract(body,'$.activity.kind')=?"}, {"ticket", "EXISTS(SELECT 1 FROM json_each(body,'$.activity.tickets') WHERE value=?)"}} {
		if v := q.Get(f.k); v != "" {
			where = append(where, f.sql)
			args = append(args, v)
		}
	}
	rows, e := tx.Query("SELECT body,coalesce(p.id,''),coalesce(p.client,''),coalesce(p.name,'') FROM activity a LEFT JOIN project_repos m ON a.repo=m.repo LEFT JOIN projects p ON m.project_id=p.id WHERE "+strings.Join(where, " AND ")+" ORDER BY occurred,source", args...)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []event{}
	for rows.Next() {
		var v event
		var body string
		if e = rows.Scan(&body, &v.ProjectID, &v.Client, &v.ProjectName); e != nil {
			return nil, e
		}
		if e = json.Unmarshal([]byte(body), &v.Entry); e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
