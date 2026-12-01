package main

import (
	"bytes"
	"database/sql"
	"encoding/csv"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

type segment struct {
	Day, Project, Client, Description, Start, End, Currency string
	Tags, Tickets                                           []string
	Minutes, Rate, Amount                                   int64
	Billable                                                bool
	Rated                                                   bool
}
type total struct {
	Minutes    int64            `json:"minutes"`
	Billable   int64            `json:"billable_minutes"`
	Amount     map[string]int64 `json:"amount_cents"`
	Deliveries map[string]int   `json:"deliveries"`
	Estimate   int64            `json:"estimate_minutes,omitempty"`
}
type report struct {
	Total       *total                       `json:"total"`
	Groups      map[string]map[string]*total `json:"groups"`
	Highlights  []event                      `json:"highlights"`
	DailyTarget int                          `json:"daily_target_minutes"`
	segments    []segment
}

func newTotal() *total { return &total{Amount: map[string]int64{}, Deliveries: map[string]int{}} }
func (r *report) group(k, v string) *total {
	if v == "" {
		v = "Unassigned"
	}
	if r.Groups[k] == nil {
		r.Groups[k] = map[string]*total{}
	}
	if r.Groups[k][v] == nil {
		r.Groups[k][v] = newTotal()
	}
	return r.Groups[k][v]
}
func (t *total) add(s segment) {
	t.Minutes += s.Minutes
	if s.Billable {
		t.Billable += s.Minutes
		if s.Rated {
			t.Amount[s.Currency] += s.Amount
		}
	}
}
func money(minutes, rate int64) int64 { return (minutes*rate + 30) / 60 }
func slicesByDay(s segment, zone *time.Location) []segment {
	if s.Start == "" {
		if s.Billable {
			s.Amount = money(s.Minutes, s.Rate)
		}
		return []segment{s}
	}
	start, _ := time.Parse(stamp, s.Start)
	end, _ := time.Parse(stamp, s.End)
	out := []segment{}
	for at := start; at.Before(end); {
		local := at.In(zone)
		midnight := time.Date(local.Year(), local.Month(), local.Day()+1, 0, 0, 0, 0, zone)
		stop := end
		if midnight.Before(stop) {
			stop = midnight
		}
		before, after := int64(at.Sub(start)/time.Minute), int64(stop.Sub(start)/time.Minute)
		part := s
		part.Day = local.Format(time.DateOnly)
		part.Start = at.In(zone).Format(time.RFC3339)
		part.End = stop.In(zone).Format(time.RFC3339)
		part.Minutes = after - before
		if s.Billable {
			part.Amount = money(after, s.Rate) - money(before, s.Rate)
		}
		out = append(out, part)
		at = stop
	}
	return out
}
func str(v any) string { s, _ := v.(string); return s }
func stringList(v any) []string {
	out := []string{}
	for _, s := range v.([]any) {
		out = append(out, str(s))
	}
	return out
}
func (a *app) report(tx *sql.Tx, q url.Values) (*report, error) {
	target, e := strconv.Atoi(env("DEVLOG_DAILY_TARGET_MINUTES", "480"))
	if e != nil || target <= 0 {
		return nil, invalid("invalid daily target")
	}
	r := &report{Total: newTotal(), Groups: map[string]map[string]*total{}, DailyTarget: target}
	lookup := func(s resource) (map[string]record, error) {
		rows, e := a.list(tx, s, nil)
		if e != nil {
			return nil, e
		}
		m := map[string]record{}
		for _, v := range rows.([]record) {
			m[str(v["id"])] = v
		}
		return m, nil
	}
	ps, e := lookup(projects)
	if e != nil {
		return nil, e
	}
	ts, e := lookup(tags)
	if e != nil {
		return nil, e
	}
	rows, e := a.list(tx, entries, q)
	if e != nil {
		return nil, e
	}
	for _, row := range rows.([]record) {
		if row["minutes"] == nil {
			continue
		}
		p := ps[str(row["project_id"])]
		if c := q.Get("client"); c != "" && c != str(p["client"]) {
			continue
		}
		rate, rated := p["hourly_rate_cents"].(int64)
		s := segment{Project: str(p["name"]), Client: str(p["client"]), Currency: str(p["currency"]), Rate: rate, Rated: rated, Description: str(row["description"]), Start: str(row["start_at"]), End: str(row["end_at"]), Day: str(row["day"]), Minutes: row["minutes"].(int64), Billable: row["billable"].(bool), Tickets: stringList(row["tickets"])}
		for _, id := range stringList(row["tags"]) {
			s.Tags = append(s.Tags, str(ts[id]["name"]))
		}
		for _, part := range slicesByDay(s, a.zone) {
			if from, to := q.Get("from"), q.Get("to"); part.Day < from || (to != "" && part.Day > to) {
				continue
			}
			r.segments = append(r.segments, part)
			r.Total.add(part)
			project := r.group("project", s.Project)
			project.add(part)
			project.Estimate, _ = p["estimate_minutes"].(int64)
			r.group("client", s.Client).add(part)
			r.group("day", part.Day).add(part)
			for k, values := range map[string][]string{"tag": s.Tags, "ticket": s.Tickets} {
				if len(values) == 0 {
					values = []string{"Unassigned"}
				}
				for _, v := range values {
					r.group(k, v).add(part)
				}
			}
		}
	}
	sort.SliceStable(r.segments, func(i, j int) bool { return r.segments[i].Day < r.segments[j].Day })
	r.Highlights, e = activity(tx, q)
	if e != nil {
		return nil, e
	}
	tickets := map[string]bool{}
	for _, v := range r.Highlights {
		k := v.Activity.Kind
		if k == "pr" && v.Activity.Action != "" {
			k += "-" + v.Activity.Action
		}
		for _, t := range []*total{r.Total, r.group("project", v.ProjectName), r.group("client", v.Client)} {
			t.Deliveries[k]++
		}
		for _, key := range v.Activity.Tickets {
			tickets[key] = true
		}
	}
	r.Total.Deliveries["tickets_touched"] = len(tickets)
	return r, nil
}

type download struct{ mime, name, body, style string }

func (r *report) csv() (download, error) {
	var b bytes.Buffer
	w := csv.NewWriter(&b)
	w.Write(strings.Split("date,project,client,tickets,tags,description,start,end,hours,billable,hourly_rate,currency,amount", ","))
	for _, s := range r.segments {
		rate := ""
		if s.Rated {
			rate = fmt.Sprintf("%.2f", float64(s.Rate)/100)
		}
		w.Write([]string{s.Day, s.Project, s.Client, strings.Join(s.Tickets, ", "), strings.Join(s.Tags, ", "), s.Description, s.Start, s.End, fmt.Sprintf("%.4f", float64(s.Minutes)/60), strconv.FormatBool(s.Billable), rate, s.Currency, fmt.Sprintf("%.2f", float64(s.Amount)/100)})
	}
	w.Flush()
	return download{"text/csv", "timesheet.csv", b.String(), ""}, w.Error()
}
func (r *report) markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Development report\n\n## Tracked time\n\n%d minutes (%d billable)\n", r.Total.Minutes, r.Total.Billable)
	for _, s := range r.segments {
		fmt.Fprintf(&b, "\n- %s | %s | %d min | %s", s.Day, s.Project, s.Minutes, s.Description)
	}
	b.WriteString("\n\n## Activity and deliveries\n")
	for _, v := range r.Highlights {
		fmt.Fprintf(&b, "\n- %s | %s | %s", v.Activity.Kind, v.Activity.Repo, v.Description)
	}
	return b.String() + "\n"
}
func (a *app) reportRoutes(register func(string, int, endpoint)) {
	for _, path := range []string{"/dashboard", "/reports/summary", "/reports/export.csv", "/reports/activity"} {
		method := "GET"
		if path == "/reports/activity" {
			method = "POST"
		}
		register(method+" /api"+path, 200, func(tx *sql.Tx, req *http.Request) (any, error) {
			q := req.URL.Query()
			style := ""
			if method == "POST" {
				input, e := decode(req)
				if e != nil {
					return nil, e
				}
				for _, k := range []string{"from", "to", "project_id", "client"} {
					if v := str(input[k]); v != "" {
						q.Set(k, v)
					}
				}
				if input["ai"] == true {
					style = str(input["style"])
					if style == "" {
						style = "concise"
					}
					if !validStyle(style) {
						return nil, invalid("unsupported style")
					}
				}
			}
			r, e := a.report(tx, q)
			if e != nil {
				return nil, e
			}
			switch path {
			case "/reports/export.csv":
				return r.csv()
			case "/reports/activity":
				return download{"text/markdown", "activity.md", r.markdown(), style}, nil
			}
			return r, nil
		})
	}
}
