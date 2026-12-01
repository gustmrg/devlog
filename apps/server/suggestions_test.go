package main

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSuggestionsExcludeRecordedTime(t *testing.T) {
	db, e := openStore(":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	a := app{db, time.UTC, "secret"}
	tx, e := db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	body := `{"device":"pc","collector":"git","entries":[{"source":"x","description":"Review","activity":{"occurredAt":"2026-10-03T12:00:00Z","endedAt":"2026-10-03T13:00:00Z","tickets":["DEV-1"]}}]}`
	if _, e = a.ingest(tx, httptest.NewRequest("POST", "/", strings.NewReader(body))); e != nil {
		t.Fatal(e)
	}
	if _, e = a.save(tx, entries, "", record{"start_at": "2026-10-03T12:13:00Z", "end_at": "2026-10-03T12:43:00Z"}, false, time.Now().UTC()); e != nil {
		t.Fatal(e)
	}
	got, e := a.suggestions(tx, "2026-10-03")
	if e != nil {
		t.Fatal(e)
	}
	rows := got["suggestions"].([]record)
	if len(rows) != 2 || rows[0]["end_at"].(string) > "2026-10-03T12:13:00.000000000Z" || rows[1]["start_at"].(string) < "2026-10-03T12:43:00.000000000Z" {
		t.Fatal(rows)
	}
}
