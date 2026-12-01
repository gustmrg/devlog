package main

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"net/http"
	"net/url"
	"time"
)

type arguments struct {
	From    string `json:"from,omitempty"`
	To      string `json:"to,omitempty"`
	Date    string `json:"date,omitempty"`
	Project string `json:"project_id,omitempty"`
}

func (a *app) mcpHandler() http.Handler {
	s := mcp.NewServer(&mcp.Implementation{Name: "devlog", Version: version}, nil)
	for _, name := range []string{"get_activity", "list_projects", "list_tags", "get_timesheet", "get_dashboard", "generate_activity_report", "suggest_time_entries"} {
		mcp.AddTool(s, &mcp.Tool{Name: name, Description: name}, func(ctx context.Context, _ *mcp.CallToolRequest, in arguments) (*mcp.CallToolResult, any, error) {
			tx, e := a.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
			if e != nil {
				return nil, nil, e
			}
			defer tx.Rollback()
			q := url.Values{"from": {in.From}, "to": {in.To}, "project_id": {in.Project}}
			if in.Date != "" {
				q.Set("from", in.Date)
				q.Set("to", in.Date)
			}
			var data any
			switch name {
			case "get_dashboard", "generate_activity_report":
				report, err := a.report(tx, q)
				if err != nil {
					return nil, nil, err
				}
				data = report
				if name == "generate_activity_report" {
					data = report.markdown()
				}
			case "suggest_time_entries":
				data, e = a.suggestions(tx, in.Date)
			case "get_activity":
				data, e = activity(tx, q)
			case "get_timesheet":
				data, e = a.list(tx, entries, q)
			case "list_projects":
				data, e = a.list(tx, projects, q)
			case "list_tags":
				data, e = a.list(tx, tags, q)
			}
			if e != nil {
				return nil, nil, e
			}
			b, e := json.Marshal(data)
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(b)}}}, nil, e
		})
	}
	mcp.AddTool(s, &mcp.Tool{Name: "save_time_entry", Description: "Save an entry approved by the user"}, func(ctx context.Context, _ *mcp.CallToolRequest, in struct {
		Description string   `json:"description"`
		Start       string   `json:"start_at"`
		End         string   `json:"end_at"`
		Project     *string  `json:"project_id,omitempty"`
		Tickets     []string `json:"tickets,omitempty"`
		Billable    *bool    `json:"billable,omitempty"`
	}) (*mcp.CallToolResult, any, error) {
		tx, e := a.db.BeginTx(ctx, nil)
		if e != nil {
			return nil, nil, e
		}
		defer tx.Rollback()
		input := record{"description": in.Description, "start_at": in.Start, "end_at": in.End}
		if in.Project != nil {
			input["project_id"] = *in.Project
		}
		if in.Billable != nil {
			input["billable"] = *in.Billable
		}
		keys := []any{}
		for _, k := range in.Tickets {
			keys = append(keys, k)
		}
		input["tickets"] = keys
		v, e := a.save(tx, entries, "", input, false, time.Now().UTC())
		if e != nil {
			return nil, nil, e
		}
		if e = tx.Commit(); e != nil {
			return nil, nil, e
		}
		return nil, v, nil
	})
	mcp.AddTool(s, &mcp.Tool{Name: "delete_time_entry", Description: "Delete the time entry the user selected"}, func(ctx context.Context, _ *mcp.CallToolRequest, in struct {
		ID string `json:"id"`
	}) (*mcp.CallToolResult, any, error) { result, e := a.db.ExecContext(ctx, "DELETE FROM time_entries WHERE id=?", in.ID); if e != nil {
		return nil, nil, e
	}; n, e := result.RowsAffected(); if n == 0 {
		return nil, nil, missing
	}; return nil, record{"deleted": in.ID}, e })
	h := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return s }, &mcp.StreamableHTTPOptions{Stateless: true})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare(digest(r.Header.Get("Authorization")), digest("Bearer "+a.token)) != 1 {
			http.Error(w, "unauthorized", 401)
			return
		}
		h.ServeHTTP(w, r)
	})
}
