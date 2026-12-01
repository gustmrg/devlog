package main

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCollectionReplay(t *testing.T) {
	t.Setenv("DEVLOG_WEB", t.TempDir())
	db, e := openStore(":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	a := app{db, time.UTC, "secret"}
	h := a.handler()
	call := func(method, path, body string) string {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer secret")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatalf("%d %s", w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	body := `{"device":"work","collector":"git","coveredTo":"2026-11-20T00:00:00Z","entries":[{"source":"commit:x","description":"change","activity":{"kind":"commit","collector":"git","occurredAt":"2026-11-19T01:00:00Z"}}]}`
	call("POST", "/api/activity", body)
	call("POST", "/api/activity", body)
	if got := call("GET", "/api/activity?kind=commit", ""); strings.Count(got, "commit:x") != 1 {
		t.Fatal(got)
	}
	call("POST", "/api/activity", `{"device":"work","collector":"git","error":"offline"}`)
	if got := call("GET", "/api/devices", ""); !strings.Contains(got, "2026-11-20") || !strings.Contains(got, "offline") {
		t.Fatal(got)
	}
}
