package cmd

import (
	"bytes"
	"context"
	"devlog/internal/collector"
	"devlog/internal/store"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type credentials struct {
	URL   string
	Token string
}

func configDir() (string, error) {
	home, e := os.UserHomeDir()
	if e != nil {
		return "", e
	}
	dir := filepath.Join(home, ".devlog")
	return dir, os.MkdirAll(dir, 0700)
}
func persistConfig() error {
	dir, e := configDir()
	if e != nil {
		return e
	}
	return viper.WriteConfigAs(filepath.Join(dir, "config.json"))
}
func loadCredentials() (credentials, error) {
	var c credentials
	dir, e := configDir()
	if e != nil {
		return c, e
	}
	data, e := os.ReadFile(filepath.Join(dir, "server.json"))
	if e == nil {
		if e = json.Unmarshal(data, &c); e != nil {
			return c, e
		}
	} else if !errors.Is(e, os.ErrNotExist) {
		return c, e
	}
	if v := os.Getenv("DEVLOG_URL"); v != "" {
		c.URL = v
	}
	if v := os.Getenv("DEVLOG_TOKEN"); v != "" {
		c.Token = v
	}
	return c, nil
}

var errNotConnected = errors.New("this device is not connected; in DevLog open Devices > Add device and run the command it shows")

func (c credentials) request(ctx context.Context, method, path string, body, out any) error {
	if c.URL == "" {
		return errNotConnected
	}
	u, e := url.Parse(c.URL)
	if e != nil || u.Host == "" || u.User != nil || (u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1"))) {
		return fmt.Errorf("%s is not an HTTPS address", c.URL)
	}
	if c.Token == "" && path != "pair" {
		return errNotConnected
	}
	var buf bytes.Buffer
	if body != nil {
		if e = json.NewEncoder(&buf).Encode(body); e != nil {
			return e
		}
	}
	r, e := http.NewRequestWithContext(ctx, method, strings.TrimRight(c.URL, "/")+"/api/"+path, &buf)
	if e != nil {
		return e
	}
	if c.Token != "" {
		r.Header.Set("Authorization", "Bearer "+c.Token)
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Devlog-Version", versionInfo)
	client := http.Client{Timeout: 60 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, e := client.Do(r)
	if e != nil {
		return e
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		var problem struct {
			Error struct{ Code, Message string }
		}
		data, _ := io.ReadAll(io.LimitReader(res.Body, 1024))
		if json.Unmarshal(data, &problem) == nil && problem.Error.Message != "" {
			if problem.Error.Code == "unauthorized" {
				return fmt.Errorf("the server no longer accepts this device; connect it again from DevLog > Devices")
			}
			return errors.New(problem.Error.Message)
		}
		return fmt.Errorf("server %s: %s", res.Status, data)
	}
	if out != nil {
		return json.NewDecoder(res.Body).Decode(out)
	}
	return nil
}

// serverURL accepts the address people copy from the browser or from an MCP
// client and keeps only the base the API paths are added to.
func serverURL(s string) string {
	s = strings.TrimRight(strings.TrimSpace(s), "/")
	for _, suffix := range []string{"/mcp", "/api"} {
		s = strings.TrimSuffix(s, suffix)
	}
	return s
}
func saveCredentials(c credentials) error {
	dir, e := configDir()
	if e != nil {
		return e
	}
	data, _ := json.Marshal(c)
	f, e := os.CreateTemp(dir, ".login-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(data)
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), filepath.Join(dir, "server.json"))
}
func init() {
	for _, name := range []string{"start", "stop", "status"} {
		c := &cobra.Command{Use: name, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
			auth, e := loadCredentials()
			if e != nil {
				return e
			}
			method, path := "GET", "timer"
			var body any
			if name != "status" {
				method, path = "POST", "timer/"+name
			}
			if name == "start" {
				description, _ := cmd.Flags().GetString("description")
				project, _ := cmd.Flags().GetString("project")
				meta := map[string]any{"description": description}
				if project != "" {
					meta["project_id"] = project
				}
				body = meta
			}
			var out any
			if e = auth.request(cmd.Context(), method, path, body, &out); e != nil {
				return e
			}
			return json.NewEncoder(cmd.OutOrStdout()).Encode(out)
		}}
		if name == "start" {
			c.Flags().String("description", "", "Timer description")
			c.Flags().String("project", "", "Project ID")
		}
		RootCmd.AddCommand(c)
	}
}

// dueSlack lets an hourly job that starts a little earlier than the previous
// one still count as an hour later.
const dueSlack = 10 * time.Minute

// due reports whether the device's interval has passed since its last
// collection.
func (d device) due(now time.Time) bool {
	var last time.Time
	for _, r := range d.Runs {
		if t, e := time.Parse(time.RFC3339Nano, r.LastRun); e == nil && t.After(last) {
			last = t
		}
	}
	interval := time.Duration(max(d.Config.IntervalHours, 1)) * time.Hour
	return last.IsZero() || now.Sub(last) >= interval-dueSlack
}

func runCollect(cmd *cobra.Command, _ []string) error {
	flags := cmd.Flags()
	if path, _ := flags.GetString("log-file"); path != "" {
		if e := redirectOutput(path); e != nil {
			return e
		}
	}
	if file, _ := flags.GetString("env-file"); file != "" {
		if e := loadEnvFile(file); e != nil {
			return e
		}
	}
	loc, e := collectLocation()
	if e != nil {
		return e
	}
	base, e := collectWindow(cmd, loc)
	if e != nil {
		return e
	}
	auth, e := loadCredentials()
	if e != nil {
		return e
	}
	var d device
	if e = auth.request(cmd.Context(), "GET", "device", nil, &d); e != nil {
		return e
	}
	if d.inventoryStale(time.Now()) {
		if d, e = sendInventory(cmd.Context(), auth); e != nil {
			return e
		}
	}
	if scheduled, _ := flags.GetBool("scheduled"); scheduled && !d.due(time.Now()) {
		fmt.Fprintln(cmd.OutOrStdout(), "Collection is not due yet.")
		return nil
	}
	sources, _ := flags.GetStringSlice("sources")
	if len(sources) == 0 && len(d.Config.Sources) == 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "No sources are enabled for this device. Choose them in DevLog > Devices.")
		return nil
	}
	viper.Set("collect.sources", d.Config.Sources)
	viper.Set("collect.git.roots", d.Config.Roots)
	viper.Set("collect.git.authoremails", d.Config.AuthorEmails)
	cs, e := configuredCollectors(sources)
	if e != nil {
		return e
	}
	pattern, e := ticketPattern()
	if e != nil {
		return e
	}
	dry, _ := flags.GetBool("dry-run")
	auto := !flags.Changed("date") && !flags.Changed("from") && !dry
	var failures []error
	for _, c := range cs {
		window := base
		if auto {
			for _, r := range d.Runs {
				if r.Collector == c.Name() {
					t, e := time.Parse(time.RFC3339Nano, r.CoveredTo)
					if e == nil && t.Before(window.From) {
						window.From = collector.DayWindow(t.In(loc), loc).From
					}
				}
			}
		}
		for first := window.From; first.Before(window.To); first = first.AddDate(0, 0, 1) {
			day := collector.DayWindow(first, loc)
			covered := time.Now()
			if covered.After(day.To) {
				covered = day.To
			}
			res := collector.Run(cmd.Context(), []collector.Collector{c}, day, collector.Options{DeviceID: d.ID, DeviceName: d.Name, Tickets: pattern})[0]
			msg := ""
			if res.Err != nil {
				msg = res.Err.Error()
				failures = append(failures, res.Err)
			}
			payload := struct {
				Collector, Error, Skipped string
				CoveredTo                 time.Time
				Entries                   []store.Entry
			}{c.Name(), msg, res.Skipped, covered, res.Entries}
			if !dry {
				if e := auth.request(cmd.Context(), "POST", "activity", payload, nil); e != nil {
					return e
				}
			}
			if printJSON, _ := flags.GetBool("json"); dry || printJSON {
				if e := json.NewEncoder(cmd.OutOrStdout()).Encode(payload); e != nil {
					return e
				}
			} else {
				fmt.Fprintf(cmd.OutOrStdout(), "%s %s: %d events %s %s\n", first.Format(time.DateOnly), c.Name(), len(res.Entries), msg, res.Skipped)
			}
			if msg != "" || res.Skipped != "" {
				break
			}
		}
	}
	return errors.Join(failures...)
}
