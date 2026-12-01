package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"modernc.org/sqlite"
)

type app struct {
	db    *sql.DB
	zone  *time.Location
	token string
}
type endpoint func(*sql.Tx, *http.Request) (any, error)

func decode(r *http.Request) (record, error) {
	dec := json.NewDecoder(r.Body)
	dec.UseNumber()
	var value record
	if e := dec.Decode(&value); e != nil || value == nil {
		return nil, invalid("expected a JSON object")
	}
	if dec.Decode(new(any)) != io.EOF {
		return nil, invalid("unexpected trailing JSON")
	}
	return value, nil
}
func digest(s string) []byte { h := sha256.Sum256([]byte(s)); return h[:] }

var denied = problem{401, "unauthorized", "valid credentials required"}

const cookieName = "__Host-devlog"

// access says which credentials a route takes. Routes are adminOnly unless
// listed in routeAccess.
type access int

const (
	adminOnly access = iota
	anyClient
	deviceOnly
	public
)

var routeAccess = map[string]access{
	"GET /api/status":           anyClient,
	"GET /api/timer":            anyClient,
	"POST /api/timer/start":     anyClient,
	"POST /api/timer/stop":      anyClient,
	"POST /api/activity":        deviceOnly,
	"GET /api/device":           deviceOnly,
	"PUT /api/device/inventory": deviceOnly,
	"POST /api/pair":            public,
}

// authorize returns the device the request comes from, or "" for the admin
// token and browser sessions.
func (a *app) authorize(tx *sql.Tx, r *http.Request) (string, error) {
	if h := r.Header.Get("Authorization"); h != "" {
		if subtle.ConstantTimeCompare(digest(h), digest("Bearer "+a.token)) == 1 {
			return "", nil
		}
		token, ok := strings.CutPrefix(h, "Bearer ")
		if !ok {
			return "", denied
		}
		var id string
		e := tx.QueryRow("SELECT id FROM devices WHERE token_digest=?", digest(token)).Scan(&id)
		if errors.Is(e, sql.ErrNoRows) {
			return "", denied
		}
		if e != nil {
			return "", e
		}
		_, e = tx.Exec("UPDATE devices SET last_seen=? WHERE id=?", time.Now().UTC().Format(stamp), id)
		return id, e
	}
	c, e := r.Cookie(cookieName)
	if e != nil {
		return "", denied
	}
	if r.Method != "GET" && r.Method != "HEAD" && r.Header.Get("Origin") != "https://"+r.Host {
		return "", problem{403, "forbidden", "same-origin request required"}
	}
	var one int
	e = tx.QueryRow("SELECT 1 FROM sessions WHERE digest=? AND expires>?", digest(c.Value), time.Now().Unix()).Scan(&one)
	if errors.Is(e, sql.ErrNoRows) {
		return "", denied
	}
	return "", e
}
func respondError(w http.ResponseWriter, e error) {
	p := problem{500, "internal_error", "server error"}
	var dbErr *sqlite.Error
	if !errors.As(e, &p) {
		if errors.As(e, &dbErr) && dbErr.Code()&255 == 19 {
			p = problem{400, "invalid_input", "value violates a data constraint"}
		} else {
			log.Print(e)
		}
	}
	w.WriteHeader(p.status)
	json.NewEncoder(w).Encode(record{"error": record{"code": p.code, "message": p.message}})
}
func (a *app) handler() http.Handler {
	mux := http.NewServeMux()
	register := func(pattern string, status int, fn endpoint) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("X-Devlog-Version", version)
			r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
			tx, e := a.db.BeginTx(r.Context(), nil)
			if e != nil {
				respondError(w, e)
				return
			}
			defer tx.Rollback()
			if scope := routeAccess[pattern]; scope != public {
				device, e := a.authorize(tx, r)
				if e == nil && device == "" && scope == deviceOnly {
					e = problem{403, "device_token_required", "connect this device with devlog connect"}
				}
				if e == nil && device != "" && scope == adminOnly {
					e = problem{403, "forbidden", "device tokens cannot use this route"}
				}
				if e != nil {
					respondError(w, e)
					return
				}
				r = withDevice(r, device)
			}
			value, e := fn(tx, r)
			if e == nil {
				e = tx.Commit()
			}
			if e != nil {
				respondError(w, e)
				return
			}
			if draft, ok := value.(descriptionDraft); ok {
				v, err := polish(r.Context(), string(draft), "concise")
				if err != nil {
					respondError(w, err)
					return
				}
				value = record{"description": v}
			}
			if d, ok := value.(download); ok {
				if d.style != "" {
					d.body, e = polish(r.Context(), d.body, d.style)
					if e != nil {
						respondError(w, e)
						return
					}
				}
				w.Header().Set("Content-Type", d.mime+"; charset=utf-8")
				w.Header().Set("Content-Disposition", "attachment; filename="+d.name)
				w.Write([]byte(d.body))
				return
			}
			if c, ok := value.(*http.Cookie); ok {
				http.SetCookie(w, c)
				value = nil
			}
			w.WriteHeader(status)
			if status != 204 {
				json.NewEncoder(w).Encode(value)
			}
		})
	}
	register("GET /api/status", 200, func(*sql.Tx, *http.Request) (any, error) {
		return record{"version": version, "timezone": a.zone.String(), "llm_available": os.Getenv("DEVLOG_LLM_KEY") != "" && os.Getenv("DEVLOG_LLM_MODEL") != ""}, nil
	})
	register("POST /api/session", 204, func(tx *sql.Tx, r *http.Request) (any, error) {
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			return nil, denied
		}
		var token [32]byte
		rand.Read(token[:])
		value := hex.EncodeToString(token[:])
		expiry := time.Now().Add(30 * 24 * time.Hour)
		if _, e := tx.Exec("DELETE FROM sessions WHERE expires<=?", time.Now().Unix()); e != nil {
			return nil, e
		}
		_, e := tx.Exec("INSERT INTO sessions VALUES (?,?)", digest(value), expiry.Unix())
		return sessionCookie(value, expiry, 0), e
	})
	register("DELETE /api/session", 204, func(tx *sql.Tx, r *http.Request) (any, error) {
		if c, e := r.Cookie(cookieName); e == nil {
			if _, e = tx.Exec("DELETE FROM sessions WHERE digest=?", digest(c.Value)); e != nil {
				return nil, e
			}
		}
		return sessionCookie("", time.Unix(1, 0), -1), nil
	})
	for _, s := range []resource{projects, tags, entries} {
		path := "/api/" + strings.ReplaceAll(s.table, "_", "-")
		register("GET "+path, 200, func(tx *sql.Tx, r *http.Request) (any, error) { return a.list(tx, s, r.URL.Query()) })
		save := func(tx *sql.Tx, r *http.Request) (any, error) {
			input, e := decode(r)
			if e != nil {
				return nil, e
			}
			return a.save(tx, s, r.PathValue("id"), input, false, time.Now().UTC())
		}
		register("POST "+path, 201, save)
		register("PATCH "+path+"/{id}", 200, save)
		register("DELETE "+path+"/{id}", 204, func(tx *sql.Tx, r *http.Request) (any, error) {
			id := r.PathValue("id")
			if s.table == "projects" {
				var used bool
				if e := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM time_entries WHERE project_id=?)", id).Scan(&used); e != nil {
					return nil, e
				}
				if used {
					return nil, problem{409, "project_has_entries", "archive projects with recorded time"}
				}
			}
			result, e := tx.Exec("DELETE FROM "+s.table+" WHERE id=?", id)
			if e != nil {
				return nil, e
			}
			n, e := result.RowsAffected()
			if n == 0 {
				return nil, missing
			}
			return nil, e
		})
	}
	for _, action := range []string{"GET /api/timer", "POST /api/timer/start", "POST /api/timer/stop"} {
		register(action, 200, func(tx *sql.Tx, r *http.Request) (any, error) {
			now := time.Now().UTC()
			var id string
			e := tx.QueryRow("SELECT id FROM time_entries WHERE start_at IS NOT NULL AND end_at IS NULL").Scan(&id)
			if e != nil && !errors.Is(e, sql.ErrNoRows) {
				return nil, e
			}
			if r.Method == "GET" {
				if id == "" {
					return nil, nil
				}
				return entries.read(tx, id)
			}
			var stopped record
			if id != "" {
				stopped, e = a.save(tx, entries, id, record{"end_at": now.Format(stamp)}, false, now)
				if e != nil {
					return nil, e
				}
			}
			if r.URL.Path == "/api/timer/stop" {
				if id == "" {
					return nil, problem{409, "no_running_timer", "no timer is running"}
				}
				return stopped, nil
			}
			input, e := decode(r)
			if e != nil {
				return nil, e
			}
			return a.save(tx, entries, "", input, true, now)
		})
	}
	register("GET /api/suggestions", 200, func(tx *sql.Tx, r *http.Request) (any, error) { return a.suggestions(tx, r.URL.Query().Get("date")) })
	register("POST /api/suggestions/description", 200, func(tx *sql.Tx, r *http.Request) (any, error) {
		in, e := decode(r)
		if e != nil {
			return nil, e
		}
		return descriptionDraft(str(in["description"])), nil
	})
	a.reportRoutes(register)
	mcp := a.mcpHandler()
	for _, method := range []string{"GET", "POST", "DELETE"} {
		mux.Handle(method+" /mcp", mcp)
	}
	register("POST /api/activity", 200, a.ingest)
	register("GET /api/activity", 200, func(tx *sql.Tx, r *http.Request) (any, error) { return activity(tx, r.URL.Query()) })
	a.deviceRoutes(register)
	if dir := os.Getenv("DEVLOG_WEB"); dir != "" {
		mux.Handle("GET /assets/", http.FileServer(http.Dir(dir)))
		mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/api/") {
				http.NotFound(w, r)
				return
			}
			http.ServeFile(w, r, dir+"/index.html")
		})
	}
	return mux
}
func sessionCookie(value string, expires time.Time, age int) *http.Cookie {
	return &http.Cookie{Name: cookieName, Value: value, Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode, Expires: expires, MaxAge: age}
}
