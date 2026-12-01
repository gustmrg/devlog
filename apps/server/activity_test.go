package main

import (
	"encoding/json"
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
	as := func(token, method, path, body string, status int) string {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	var created struct{ Code string }
	json.Unmarshal([]byte(as("secret", "POST", "/api/devices", `{"name":"work"}`, 201)), &created)
	var paired struct{ Token string }
	json.Unmarshal([]byte(as("", "POST", "/api/pair", `{"code":"`+strings.ToLower(created.Code)+`"}`, 200)), &paired)
	as("", "POST", "/api/pair", `{"code":"`+created.Code+`"}`, 400)
	device := paired.Token
	body := `{"collector":"git","coveredTo":"2026-11-20T00:00:00Z","entries":[{"source":"commit:x","description":"change","activity":{"kind":"commit","collector":"git","occurredAt":"2026-11-19T01:00:00Z"}}]}`
	as("secret", "POST", "/api/activity", body, 403)
	as(device, "POST", "/api/activity", body, 200)
	as(device, "POST", "/api/activity", body, 200)
	as(device, "GET", "/api/activity", "", 403)
	if got := as("secret", "GET", "/api/activity?kind=commit", "", 200); strings.Count(got, "commit:x") != 1 {
		t.Fatal(got)
	}
	as(device, "POST", "/api/activity", `{"collector":"git","error":"offline"}`, 200)
	if got := as(device, "GET", "/api/device", "", 200); !strings.Contains(got, "2026-11-20") || !strings.Contains(got, "offline") {
		t.Fatal(got)
	}
	got := as(device, "PUT", "/api/device/inventory", `{"repositories":["~/projects/a","~/projects/b","~/dotfiles"],"emails":["me@x.dev"],"sources":["git","claude-code","github"]}`, 200)
	if !strings.Contains(got, `"roots":["~/projects","~/dotfiles"]`) || !strings.Contains(got, `"sources":["git","claude-code"]`) {
		t.Fatal(got)
	}
}
