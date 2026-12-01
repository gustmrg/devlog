package main

import (
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTrackingAPI(t *testing.T) {
	dir := t.TempDir()
	db, e := openStore(filepath.Join(dir, "devlog.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	zone, e := time.LoadLocation("America/Sao_Paulo")
	if e != nil {
		t.Fatal(e)
	}
	a := app{db, zone, "secret"}
	h := a.handler()
	call := func(method, path, body string, status int) string {
		r := httptest.NewRequest(method, "https://devlog.test/api/"+path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer secret")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	id := func(body string) string {
		var o struct{ ID string }
		if e := json.Unmarshal([]byte(body), &o); e != nil || o.ID == "" {
			t.Fatal(body)
		}
		return o.ID
	}
	p := id(call("POST", "projects", `{"name":"DevLog","hourly_rate_cents":100,"currency":"BRL","repos":["devlog"]}`, 201))
	tag := id(call("POST", "tags", `{"name":"review"}`, 201))
	data := `{"description":"review","project_id":"` + p + `","tags":["` + tag + `"],"tickets":["D-1"]`
	entry := id(call("POST", "time-entries", data+`,"start_at":"2026-11-30T02:50:00Z","end_at":"2026-11-30T03:10:00Z"}`, 201))
	for _, day := range []string{"2026-11-29", "2026-11-30"} {
		if !strings.Contains(call("GET", "time-entries?billable=true&ticket=D-1&tag="+tag+"&from="+day+"&to="+day, "", 200), entry) {
			t.Fatal(day)
		}
	}
	call("DELETE", "projects/"+p, "", 409)
	timer := id(call("POST", "timer/start", data+"}", 200))
	call("POST", "timer/start", `{"project_id":"missing"}`, 400)
	if id(call("GET", "timer", "", 200)) != timer {
		t.Fatal("failed start changed timer")
	}
	replacement := id(call("POST", "timer/start", "{}", 200))
	if replacement == timer || id(call("POST", "timer/stop", "", 200)) != replacement {
		t.Fatal("timer replacement")
	}
	call("DELETE", "tags/"+tag, "", 204)
	if strings.Contains(call("GET", "time-entries", "", 200), tag) {
		t.Fatal("tag survived deletion")
	}
	copies := filepath.Join(dir, "backups")
	if e := backup(db, copies); e != nil {
		t.Fatal(e)
	}
	files, e := os.ReadDir(copies)
	if e != nil || len(files) != 1 {
		t.Fatal(files, e)
	}
	restored, e := sql.Open("sqlite", filepath.Join(copies, files[0].Name()))
	if e != nil {
		t.Fatal(e)
	}
	defer restored.Close()
	var count int
	if e = restored.QueryRow("select count(*) from time_entries").Scan(&count); e != nil || count != 3 {
		t.Fatal(count, e)
	}
}

func TestBrowserSession(t *testing.T) {
	db, e := openStore(":memory:")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	a := app{db, time.UTC, "secret"}
	h := a.handler()
	login := httptest.NewRequest("POST", "https://devlog.test/api/session", nil)
	login.Header.Set("Authorization", "Bearer secret")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, login)
	cookies := w.Result().Cookies()
	if w.Code != 204 || len(cookies) != 1 || !cookies[0].Secure || !cookies[0].HttpOnly {
		t.Fatal(w.Result())
	}
	for _, tc := range []struct {
		method, path, origin string
		code                 int
	}{
		{"GET", "status", "", 200}, {"POST", "tags", "https://other.test", 403}, {"DELETE", "session", "https://devlog.test", 204}, {"GET", "status", "", 401},
	} {
		r := httptest.NewRequest(tc.method, "https://devlog.test/api/"+tc.path, nil)
		r.AddCookie(cookies[0])
		r.Header.Set("Origin", tc.origin)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.code {
			t.Fatal(tc, w.Code)
		}
	}
}
