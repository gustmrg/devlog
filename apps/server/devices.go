package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// deviceSources are the collectors the CLI can run.
var deviceSources = []string{"git", "claude-code", "opencode", "github"}

const pairingTTL = 30 * time.Minute

type deviceConfig struct {
	Sources       []string `json:"sources"`
	Roots         []string `json:"roots"`
	AuthorEmails  []string `json:"author_emails"`
	IntervalHours int      `json:"interval_hours"`
}

// inventory is what the CLI found on the device. Paths are relative to the
// home folder ("~/projects/devlog") when they are inside it.
type inventory struct {
	OS           string   `json:"os"`
	Arch         string   `json:"arch"`
	Version      string   `json:"version"`
	Repositories []string `json:"repositories"`
	Emails       []string `json:"emails"`
	Sources      []string `json:"sources"`
}

type deviceKey struct{}

func withDevice(r *http.Request, id string) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), deviceKey{}, id))
}
func deviceOf(r *http.Request) string { id, _ := r.Context().Value(deviceKey{}).(string); return id }

func clean(values []string) []string {
	out := []string{}
	for _, v := range values {
		if v = strings.TrimSpace(v); v != "" && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}
func (c deviceConfig) normalized() (deviceConfig, error) {
	c.Sources, c.Roots, c.AuthorEmails = clean(c.Sources), clean(c.Roots), clean(c.AuthorEmails)
	for _, s := range c.Sources {
		if !slices.Contains(deviceSources, s) {
			return c, invalid("unknown source " + s)
		}
	}
	if c.IntervalHours == 0 {
		c.IntervalHours = 1
	}
	if c.IntervalHours < 1 || c.IntervalHours > 24 {
		return c, invalid("interval_hours must be between 1 and 24")
	}
	return c, nil
}

// defaultConfig collects every local source the device can run, from the
// folders that hold its repositories. A repository directly in the home
// folder is its own root, so the whole home folder is never searched.
func defaultConfig(inv inventory) deviceConfig {
	c := deviceConfig{IntervalHours: 1, AuthorEmails: clean(inv.Emails), Sources: []string{}, Roots: []string{}}
	for _, s := range inv.Sources {
		if s != "github" && slices.Contains(deviceSources, s) && !slices.Contains(c.Sources, s) {
			c.Sources = append(c.Sources, s)
		}
	}
	for _, repo := range inv.Repositories {
		folder := path.Dir(repo)
		if folder == "~" || folder == "." || folder == "/" {
			folder = repo
		}
		if !slices.Contains(c.Roots, folder) {
			c.Roots = append(c.Roots, folder)
		}
	}
	return c
}

func randomHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// pairingAlphabet leaves out characters that are easy to misread.
const pairingAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func pairingCode() string {
	b := make([]byte, 8)
	rand.Read(b)
	for i := range b {
		b[i] = pairingAlphabet[int(b[i])%len(pairingAlphabet)]
	}
	return string(b[:4]) + "-" + string(b[4:])
}
func normalizeCode(code string) string {
	return strings.NewReplacer("-", "", " ", "").Replace(strings.ToUpper(code))
}

func newPairing(tx *sql.Tx, id string) (record, error) {
	code := pairingCode()
	expires := time.Now().Add(pairingTTL)
	res, e := tx.Exec("UPDATE devices SET pairing_digest=?,pairing_expires=? WHERE id=?", digest(normalizeCode(code)), expires.Unix(), id)
	if e != nil {
		return nil, e
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, missing
	}
	return record{"code": code, "code_expires_at": expires.UTC().Format(stamp)}, nil
}

func readDevice(tx *sql.Tx, id string) (record, error) {
	var name, cfg, inv, created string
	var paired bool
	var pairing sql.NullInt64
	var inventoryAt, seen sql.NullString
	e := tx.QueryRow("SELECT name,token_digest IS NOT NULL,pairing_expires,config,inventory,inventory_at,created_at,last_seen FROM devices WHERE id=?", id).
		Scan(&name, &paired, &pairing, &cfg, &inv, &inventoryAt, &created, &seen)
	if errors.Is(e, sql.ErrNoRows) {
		return nil, missing
	}
	if e != nil {
		return nil, e
	}
	var c deviceConfig
	if e = json.Unmarshal([]byte(cfg), &c); e != nil {
		return nil, e
	}
	if c, e = c.normalized(); e != nil {
		return nil, e
	}
	runs := []record{}
	rows, e := tx.Query("SELECT collector,last_run,covered_to,detail FROM collector_runs WHERE device=? ORDER BY collector", id)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	for rows.Next() {
		var collector, last, to, detail string
		if e = rows.Scan(&collector, &last, &to, &detail); e != nil {
			return nil, e
		}
		runs = append(runs, record{"collector": collector, "last_run": last, "covered_to": to, "detail": json.RawMessage(detail)})
	}
	out := record{"id": id, "name": name, "paired": paired, "config": c, "inventory": json.RawMessage(inv), "inventory_at": inventoryAt.String, "created_at": created, "last_seen": seen.String, "runs": runs, "pairing_expires_at": ""}
	if pairing.Valid && pairing.Int64 > time.Now().Unix() {
		out["pairing_expires_at"] = time.Unix(pairing.Int64, 0).UTC().Format(stamp)
	}
	return out, rows.Err()
}

func (a *app) deviceRoutes(register func(string, int, endpoint)) {
	register("GET /api/devices", 200, func(tx *sql.Tx, r *http.Request) (any, error) {
		rows, e := tx.Query("SELECT id FROM devices ORDER BY name")
		if e != nil {
			return nil, e
		}
		var ids []string
		for rows.Next() {
			var id string
			if e = rows.Scan(&id); e != nil {
				rows.Close()
				return nil, e
			}
			ids = append(ids, id)
		}
		rows.Close()
		out := []record{}
		for _, id := range ids {
			d, e := readDevice(tx, id)
			if e != nil {
				return nil, e
			}
			out = append(out, d)
		}
		return out, nil
	})
	register("POST /api/devices", 201, func(tx *sql.Tx, r *http.Request) (any, error) {
		in, e := decode(r)
		if e != nil {
			return nil, e
		}
		name := strings.TrimSpace(str(in["name"]))
		if name == "" {
			return nil, invalid("name is required")
		}
		id := uuid.NewString()
		if _, e = tx.Exec("INSERT INTO devices(id,name,created_at) VALUES(?,?,?)", id, name, time.Now().UTC().Format(stamp)); e != nil {
			return nil, e
		}
		pairing, e := newPairing(tx, id)
		if e != nil {
			return nil, e
		}
		d, e := readDevice(tx, id)
		if e != nil {
			return nil, e
		}
		d["code"], d["code_expires_at"] = pairing["code"], pairing["code_expires_at"]
		return d, nil
	})
	register("POST /api/devices/{id}/pairing", 200, func(tx *sql.Tx, r *http.Request) (any, error) {
		return newPairing(tx, r.PathValue("id"))
	})
	register("PATCH /api/devices/{id}", 200, func(tx *sql.Tx, r *http.Request) (any, error) {
		var in struct {
			Name   *string
			Config *deviceConfig
		}
		if e := json.NewDecoder(r.Body).Decode(&in); e != nil {
			return nil, invalid("expected a JSON object")
		}
		id := r.PathValue("id")
		if _, e := readDevice(tx, id); e != nil {
			return nil, e
		}
		if in.Name != nil {
			name := strings.TrimSpace(*in.Name)
			if name == "" {
				return nil, invalid("name is required")
			}
			if _, e := tx.Exec("UPDATE devices SET name=? WHERE id=?", name, id); e != nil {
				return nil, e
			}
		}
		if in.Config != nil {
			c, e := in.Config.normalized()
			if e != nil {
				return nil, e
			}
			data, _ := json.Marshal(c)
			if _, e = tx.Exec("UPDATE devices SET config=? WHERE id=?", string(data), id); e != nil {
				return nil, e
			}
		}
		return readDevice(tx, id)
	})
	register("POST /api/devices/{id}/rescan", 204, func(tx *sql.Tx, r *http.Request) (any, error) {
		res, e := tx.Exec("UPDATE devices SET inventory_at=NULL WHERE id=?", r.PathValue("id"))
		if e != nil {
			return nil, e
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil, missing
		}
		return nil, nil
	})
	register("DELETE /api/devices/{id}", 204, func(tx *sql.Tx, r *http.Request) (any, error) {
		id := r.PathValue("id")
		if _, e := tx.Exec("DELETE FROM collector_runs WHERE device=?", id); e != nil {
			return nil, e
		}
		res, e := tx.Exec("DELETE FROM devices WHERE id=?", id)
		if e != nil {
			return nil, e
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil, missing
		}
		return nil, nil
	})
	register("POST /api/pair", 200, func(tx *sql.Tx, r *http.Request) (any, error) {
		in, e := decode(r)
		if e != nil {
			return nil, e
		}
		var id, name string
		e = tx.QueryRow("SELECT id,name FROM devices WHERE pairing_digest=? AND pairing_expires>?", digest(normalizeCode(str(in["code"]))), time.Now().Unix()).Scan(&id, &name)
		if errors.Is(e, sql.ErrNoRows) {
			return nil, problem{400, "invalid_code", "the pairing code is invalid or expired; create a new one in DevLog"}
		}
		if e != nil {
			return nil, e
		}
		token := randomHex(32)
		if _, e = tx.Exec("UPDATE devices SET token_digest=?,pairing_digest=NULL,pairing_expires=NULL,last_seen=? WHERE id=?", digest(token), time.Now().UTC().Format(stamp), id); e != nil {
			return nil, e
		}
		return record{"token": token, "device": record{"id": id, "name": name}}, nil
	})
	register("GET /api/device", 200, func(tx *sql.Tx, r *http.Request) (any, error) {
		return readDevice(tx, deviceOf(r))
	})
	register("PUT /api/device/inventory", 200, func(tx *sql.Tx, r *http.Request) (any, error) {
		var inv inventory
		if e := json.NewDecoder(r.Body).Decode(&inv); e != nil {
			return nil, invalid("expected an inventory object")
		}
		inv.Repositories, inv.Emails, inv.Sources = clean(inv.Repositories), clean(inv.Emails), clean(inv.Sources)
		data, _ := json.Marshal(inv)
		id := deviceOf(r)
		if _, e := tx.Exec("UPDATE devices SET inventory=?,inventory_at=? WHERE id=?", string(data), time.Now().UTC().Format(stamp), id); e != nil {
			return nil, e
		}
		config, _ := json.Marshal(defaultConfig(inv))
		if _, e := tx.Exec("UPDATE devices SET config=? WHERE id=? AND config='{}'", string(config), id); e != nil {
			return nil, e
		}
		return readDevice(tx, id)
	})
}
