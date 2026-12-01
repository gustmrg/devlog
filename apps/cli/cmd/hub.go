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
func (c credentials) request(ctx context.Context, method, path string, body, out any) error {
	u, e := url.Parse(c.URL)
	if e != nil || u.Host == "" || u.User != nil || (u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1"))) {
		return fmt.Errorf("configure an HTTPS server with devlog login")
	}
	if c.Token == "" {
		return fmt.Errorf("missing access token")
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
	r.Header.Set("Authorization", "Bearer "+c.Token)
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Devlog-Version", versionInfo)
	client := http.Client{Timeout: 60 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, e := client.Do(r)
	if e != nil {
		return e
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		data, _ := io.ReadAll(io.LimitReader(res.Body, 1024))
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
func saveLogin(ctx context.Context, c credentials) error {
	c.URL = serverURL(c.URL)
	var status struct{ Version string }
	if e := c.request(ctx, "GET", "status", nil, &status); e != nil {
		var syntax *json.SyntaxError
		if errors.As(e, &syntax) {
			return fmt.Errorf("%s is not a DevLog server: use the address of the DevLog web app", c.URL)
		}
		return e
	}
	if status.Version == "" {
		return fmt.Errorf("%s is not a DevLog server: use the address of the DevLog web app", c.URL)
	}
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
	RootCmd.AddCommand(&cobra.Command{Use: "login <server-url>", Short: "Connect using DEVLOG_TOKEN or a token on stdin", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		token := os.Getenv("DEVLOG_TOKEN")
		if token == "" {
			fmt.Fprint(cmd.ErrOrStderr(), "Access token: ")
			if _, e := fmt.Fscanln(cmd.InOrStdin(), &token); e != nil {
				return e
			}
		}
		return saveLogin(cmd.Context(), credentials{args[0], token})
	}})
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
	sources, _ := flags.GetStringSlice("sources")
	cs, e := configuredCollectors(sources)
	if e != nil {
		return e
	}
	pattern, e := ticketPattern()
	if e != nil {
		return e
	}
	auth, e := loadCredentials()
	if e != nil {
		return e
	}
	dry, _ := flags.GetBool("dry-run")
	device := deviceName()
	var runs []struct {
		Device, Collector string
		To                string `json:"covered_to"`
	}
	auto := !flags.Changed("date") && !flags.Changed("from") && !dry
	if auto {
		if e := auth.request(cmd.Context(), "GET", "devices", nil, &runs); e != nil {
			return e
		}
	}
	var failures []error
	for _, c := range cs {
		window := base
		if auto {
			for _, r := range runs {
				if r.Device == device && r.Collector == c.Name() {
					t, e := time.Parse(time.RFC3339Nano, r.To)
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
			res := collector.Run(cmd.Context(), []collector.Collector{c}, day, collector.Options{DeviceID: device, DeviceName: device, Tickets: pattern})[0]
			msg := ""
			if res.Err != nil {
				msg = res.Err.Error()
				failures = append(failures, res.Err)
			}
			payload := struct {
				Device, Collector, Error, Skipped string
				CoveredTo                         time.Time
				Entries                           []store.Entry
			}{device, c.Name(), msg, res.Skipped, covered, res.Entries}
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
