package main

import (
	"database/sql"
	"net/url"
	"slices"
	"sort"
	"strings"
	"time"
)

type block struct {
	Span
	project string
	tickets []string
	titles  []string
}

func subtract(base Span, busy []Span) []Span {
	out := []Span{}
	cursor := base.Start
	for _, b := range busy {
		if !b.End.After(cursor) {
			continue
		}
		if !b.Start.Before(base.End) {
			break
		}
		if b.Start.After(cursor) {
			out = append(out, Span{cursor, b.Start})
		}
		cursor = b.End
		if !cursor.Before(base.End) {
			break
		}
	}
	if cursor.Before(base.End) {
		out = append(out, Span{cursor, base.End})
	}
	return out
}
func ticketWinner(keys []string) []string {
	counts := map[string]int{}
	winner := ""
	for _, key := range keys {
		counts[key]++
		if counts[key] > counts[winner] || (counts[key] == counts[winner] && key < winner) {
			winner = key
		}
	}
	if winner == "" {
		return []string{}
	}
	return []string{winner}
}
func (a *app) suggestions(tx *sql.Tx, date string) (record, error) {
	day, e := time.ParseInLocation(time.DateOnly, date, a.zone)
	if e != nil {
		return nil, invalid("date must be YYYY-MM-DD")
	}
	end := day.AddDate(0, 0, 1)
	q := url.Values{"from": {date}, "to": {date}}
	events, e := activity(tx, q)
	if e != nil {
		return nil, e
	}
	rows, e := a.list(tx, entries, q)
	if e != nil {
		return nil, e
	}
	var busy []Span
	for _, r := range rows.([]record) {
		if r["start_at"] == nil {
			continue
		}
		start, _ := time.Parse(stamp, str(r["start_at"]))
		stop := time.Now()
		if r["end_at"] != nil {
			stop, _ = time.Parse(stamp, str(r["end_at"]))
		}
		busy = append(busy, Span{start, stop})
	}
	sort.Slice(busy, func(i, j int) bool { return busy[i].Start.Before(busy[j].Start) })
	var points []block
	for _, v := range events {
		spans := v.Activity.Intervals
		if len(spans) == 0 {
			stop := v.Activity.OccurredAt
			if v.Activity.EndedAt != nil {
				stop = *v.Activity.EndedAt
			}
			spans = []Span{{v.Activity.OccurredAt, stop}}
		}
		for _, s := range spans {
			points = append(points, block{s, v.ProjectID, v.Activity.Tickets, []string{v.Description}})
		}
	}
	sort.SliceStable(points, func(i, j int) bool { return points[i].Start.Before(points[j].Start) })
	var blocks []block
	for _, b := range points {
		if len(blocks) > 0 {
			last := &blocks[len(blocks)-1]
			if b.project == last.project && b.Start.Sub(last.End) <= 30*time.Minute {
				if b.End.After(last.End) {
					last.End = b.End
				}
				last.tickets = append(last.tickets, b.tickets...)
				for _, title := range b.titles {
					if !slices.Contains(last.titles, title) {
						last.titles = append(last.titles, title)
					}
				}
				continue
			}
			if b.Start.Before(last.End) {
				last.End = b.Start
			}
		}
		blocks = append(blocks, b)
	}
	proposed := []record{}
	occupied := slices.Clone(busy)
	previous := day
	for _, b := range blocks {
		if b.End.Equal(b.Start) {
			b.Start = b.Start.Add(-15 * time.Minute)
		}
		if b.Start.Before(previous) {
			b.Start = previous
		}
		if b.End.After(end) {
			b.End = end
		}
		if !b.Start.Before(b.End) {
			continue
		}
		previous = b.End
		for _, free := range subtract(b.Span, busy) {
			start := day.Add(free.Start.Sub(day).Round(15 * time.Minute))
			stop := day.Add(free.End.Sub(day).Round(15 * time.Minute))
			if start.Before(day) {
				start = day
			}
			if stop.After(end) {
				stop = end
			}
			if !stop.After(start) {
				start = free.Start
				stop = free.End
			}
			// Clip rounded candidates against occupied intervals and adjacent projects.
			if len(proposed) > 0 {
				last, _ := time.Parse(stamp, str(proposed[len(proposed)-1]["end_at"]))
				if start.Before(last) {
					start = last
				}
			}
			for _, s := range subtract(Span{start, stop}, busy) {
				if !s.End.After(s.Start) {
					continue
				}
				var project any
				billable := false
				if b.project != "" {
					project = b.project
					if e := tx.QueryRow("SELECT billable_default FROM projects WHERE id=?", project).Scan(&billable); e != nil {
						return nil, e
					}
				}
				proposed = append(proposed, record{"project_id": project, "start_at": s.Start.UTC().Format(stamp), "end_at": s.End.UTC().Format(stamp), "description": strings.Join(b.titles, " ? "), "tickets": ticketWinner(b.tickets), "billable": billable})
				occupied = append(occupied, s)
			}
		}
	}
	sort.Slice(occupied, func(i, j int) bool { return occupied[i].Start.Before(occupied[j].Start) })
	return record{"suggestions": proposed, "gaps": subtract(Span{day, end}, occupied)}, nil
}
