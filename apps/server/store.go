package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/text/currency"
)

type record map[string]any
type relation struct{ field, table, owner, value string }
type resource struct {
	table  string
	fields []string
	links  []relation
}

var projects = resource{"projects", strings.Fields("name client color estimate_minutes hourly_rate_cents currency billable_default archived_at"), []relation{{"repos", "project_repos", "project_id", "repo"}}}
var tags = resource{"tags", strings.Fields("name color"), nil}
var entries = resource{"time_entries", strings.Fields("project_id description day start_at end_at minutes billable"), []relation{{"tickets", "time_entry_tickets", "entry_id", "ticket"}, {"tags", "time_entry_tags", "entry_id", "tag_id"}}}
var hexColor = regexp.MustCompile("^#[0-9a-fA-F]{6}$")

const stamp = "2006-01-02T15:04:05.000000000Z"

type problem struct {
	status        int
	code, message string
}

func (p problem) Error() string { return p.message }
func invalid(s string) error    { return problem{400, "invalid_input", s} }

var missing = problem{404, "not_found", "record not found"}

func (s resource) read(tx *sql.Tx, id string) (record, error) {
	cols := append(slices.Clone(s.fields), "created_at", "updated_at")
	vals := make([]any, len(cols))
	ptr := make([]any, len(cols))
	for i := range vals {
		ptr[i] = &vals[i]
	}
	err := tx.QueryRow("SELECT "+strings.Join(cols, ",")+" FROM "+s.table+" WHERE id=?", id).Scan(ptr...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, missing
	}
	if err != nil {
		return nil, err
	}
	obj := record{"id": id}
	for i, k := range cols {
		v := vals[i]
		if k == "billable" || k == "billable_default" {
			v = v == int64(1)
		}
		obj[k] = v
	}
	for _, link := range s.links {
		rows, err := tx.Query("SELECT "+link.value+" FROM "+link.table+" WHERE "+link.owner+"=? ORDER BY "+link.value, id)
		if err != nil {
			return nil, err
		}
		list := []any{}
		for rows.Next() {
			var value string
			if err := rows.Scan(&value); err != nil {
				rows.Close()
				return nil, err
			}
			list = append(list, value)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
		obj[link.field] = list
	}
	return obj, nil
}

func normalize(k string, v any) (any, error) {
	bad := invalid("invalid " + k)
	if v == nil {
		switch k {
		case "client", "currency", "archived_at", "estimate_minutes", "hourly_rate_cents", "project_id", "start_at", "end_at", "minutes":
			return nil, nil
		}
		return nil, bad
	}
	switch k {
	case "estimate_minutes", "hourly_rate_cents", "minutes":
		n, ok := v.(json.Number)
		if ok {
			i, e := n.Int64()
			if e == nil && i >= 0 {
				return i, nil
			}
		}
	case "billable", "billable_default":
		if b, ok := v.(bool); ok {
			return b, nil
		}
	case "repos", "tickets", "tags":
		list, ok := v.([]any)
		if ok {
			seen := map[string]bool{}
			for _, item := range list {
				x, ok := item.(string)
				if !ok || strings.TrimSpace(x) == "" || seen[x] {
					return nil, bad
				}
				seen[x] = true
			}
			return list, nil
		}
	default:
		x, ok := v.(string)
		if !ok {
			return nil, bad
		}
		switch k {
		case "name":
			x = strings.TrimSpace(x)
			if x == "" {
				return nil, bad
			}
		case "color":
			if !hexColor.MatchString(x) {
				return nil, bad
			}
		case "currency":
			unit, e := currency.ParseISO(x)
			if e != nil {
				return nil, bad
			}
			x = unit.String()
		case "day":
			if _, e := time.Parse(time.DateOnly, x); e != nil {
				return nil, bad
			}
		case "start_at", "end_at", "archived_at":
			t, e := time.Parse(time.RFC3339Nano, x)
			if e != nil {
				return nil, bad
			}
			x = t.UTC().Format(stamp)
		}
		return x, nil
	}
	return nil, bad
}

func (a *app) save(tx *sql.Tx, s resource, id string, input record, timer bool, now time.Time) (record, error) {
	fresh := id == ""
	obj := record{"color": "#64748b", "description": ""}
	if fresh {
		id = uuid.NewString()
	} else {
		var e error
		obj, e = s.read(tx, id)
		if e != nil {
			return nil, e
		}
	}
	for k, v := range input {
		if !slices.Contains(s.fields, k) && !slices.ContainsFunc(s.links, func(l relation) bool { return l.field == k }) {
			return nil, invalid("unknown field " + k)
		}
		val, e := normalize(k, v)
		if e != nil {
			return nil, e
		}
		obj[k] = val
	}
	if s.table != "time_entries" && obj["name"] == nil {
		return nil, invalid("name is required")
	}
	if s.table == "projects" && obj["billable_default"] == nil {
		obj["billable_default"] = obj["hourly_rate_cents"] != nil
	}
	if s.table == "time_entries" {
		if obj["billable"] == nil {
			var b bool
			if obj["project_id"] != nil {
				e := tx.QueryRow("SELECT billable_default FROM projects WHERE id=?", obj["project_id"]).Scan(&b)
				if errors.Is(e, sql.ErrNoRows) {
					return nil, invalid("unknown project")
				}
				if e != nil {
					return nil, e
				}
			}
			obj["billable"] = b
		}
		if timer {
			for _, k := range []string{"day", "start_at", "end_at", "minutes"} {
				if _, ok := input[k]; ok {
					return nil, invalid("timer manages " + k)
				}
			}
			obj["start_at"] = now.Format(stamp)
		}
		start, _ := obj["start_at"].(string)
		end, _ := obj["end_at"].(string)
		if start != "" {
			t, _ := time.Parse(stamp, start)
			obj["day"] = t.In(a.zone).Format(time.DateOnly)
			if end != "" {
				u, _ := time.Parse(stamp, end)
				if !u.After(t) {
					return nil, invalid("end must be after start")
				}
				obj["minutes"] = int64(u.Sub(t) / time.Minute)
			} else if !timer {
				return nil, invalid("use the timer endpoints for running entries")
			}
		} else if end != "" || obj["day"] == nil || obj["minutes"] == nil || obj["minutes"] == int64(0) {
			return nil, invalid("supply a day and positive minutes or a complete interval")
		}
	}
	cols := append(slices.Clone(s.fields), "updated_at")
	obj["updated_at"] = now.Format(stamp)
	if fresh {
		cols = append(cols, "created_at", "id")
		obj["created_at"] = obj["updated_at"]
		obj["id"] = id
	}
	args := []any{}
	marks := []string{}
	assign := []string{}
	for _, k := range cols {
		args = append(args, obj[k])
		marks = append(marks, "?")
		assign = append(assign, k+"=?")
	}
	query := "INSERT INTO " + s.table + "(" + strings.Join(cols, ",") + ") VALUES (" + strings.Join(marks, ",") + ")"
	if !fresh {
		query = "UPDATE " + s.table + " SET " + strings.Join(assign, ",") + " WHERE id=?"
		args = append(args, id)
	}
	if _, e := tx.Exec(query, args...); e != nil {
		return nil, e
	}
	for _, l := range s.links {
		if _, ok := input[l.field]; !ok {
			continue
		}
		if _, e := tx.Exec("DELETE FROM "+l.table+" WHERE "+l.owner+"=?", id); e != nil {
			return nil, e
		}
		for _, v := range obj[l.field].([]any) {
			if _, e := tx.Exec("INSERT INTO "+l.table+"("+l.owner+","+l.value+") VALUES (?,?)", id, v); e != nil {
				return nil, e
			}
		}
	}
	return s.read(tx, id)
}

func (a *app) list(tx *sql.Tx, s resource, q url.Values) (any, error) {
	where := []string{"1=1"}
	args := []any{}
	if s.table == "time_entries" {
		if q.Get("from") != "" && q.Get("to") != "" && q.Get("from") > q.Get("to") {
			return nil, invalid("invalid date range")
		}
		for _, k := range []string{"from", "to", "project_id", "tag", "ticket", "billable"} {
			v := q.Get(k)
			if v == "" {
				continue
			}
			switch k {
			case "from", "to":
				d, e := time.ParseInLocation(time.DateOnly, v, a.zone)
				if e != nil {
					return nil, invalid("invalid " + k)
				}
				if k == "from" {
					where = append(where, "((start_at IS NULL AND day>=?) OR (start_at IS NOT NULL AND coalesce(end_at,?)>?))")
					args = append(args, v, time.Now().UTC().Format(stamp), d.UTC().Format(stamp))
				} else {
					where = append(where, "day<=?")
					args = append(args, v)
				}
			case "tag":
				where = append(where, "id IN (SELECT entry_id FROM time_entry_tags WHERE tag_id=?)")
				args = append(args, v)
			case "ticket":
				where = append(where, "id IN (SELECT entry_id FROM time_entry_tickets WHERE ticket=?)")
				args = append(args, v)
			case "project_id":
				where = append(where, "project_id=?")
				args = append(args, v)
			case "billable":
				if v != "true" && v != "false" {
					return nil, invalid("invalid billable")
				}
				where = append(where, "billable=?")
				args = append(args, v == "true")
			}
		}
	}
	rows, e := tx.Query(fmt.Sprintf("SELECT id FROM %s WHERE %s ORDER BY created_at,id", s.table, strings.Join(where, " AND ")), args...)
	if e != nil {
		return nil, e
	}
	ids := []string{}
	for rows.Next() {
		var id string
		if e := rows.Scan(&id); e != nil {
			rows.Close()
			return nil, e
		}
		ids = append(ids, id)
	}
	rows.Close()
	if e := rows.Err(); e != nil {
		return nil, e
	}
	out := []record{}
	for _, id := range ids {
		o, e := s.read(tx, id)
		if e != nil {
			return nil, e
		}
		if s.table == "time_entries" && q.Get("from") != "" && q.Get("from") == q.Get("to") && o["minutes"] != nil {
			day := q.Get("from")
			start, _ := time.Parse(stamp, str(o["start_at"]))
			end, _ := time.Parse(stamp, str(o["end_at"]))
			if !start.IsZero() && !end.IsZero() {
				midnight, _ := time.ParseInLocation(time.DateOnly, day, a.zone)
				lo, hi := midnight, midnight.AddDate(0, 0, 1)
				if lo.Before(start) {
					lo = start
				}
				if hi.After(end) {
					hi = end
				}
				o["day_minutes"] = int64(hi.Sub(start)/time.Minute) - int64(lo.Sub(start)/time.Minute)
			} else {
				o["day_minutes"] = o["minutes"]
			}
		}
		out = append(out, o)
	}
	return out, nil
}
