package cmd

import (
	"bufio"
	"context"
	"devlog/internal/collector/claudecode"
	"devlog/internal/collector/gitlocal"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// device is this device's record on the server. Its configuration decides
// what collect does.
type device struct {
	ID     string
	Name   string
	Config struct {
		Sources       []string `json:"sources"`
		Roots         []string `json:"roots"`
		AuthorEmails  []string `json:"author_emails"`
		IntervalHours int      `json:"interval_hours"`
	}
	InventoryAt string `json:"inventory_at"`
	Runs        []struct {
		Collector string
		LastRun   string `json:"last_run"`
		CoveredTo string `json:"covered_to"`
	}
}

// inventoryAge is how long a scan of the device stays current. The web app
// can ask for a rescan sooner.
const inventoryAge = 24 * time.Hour

func (d device) inventoryStale(now time.Time) bool {
	t, e := time.Parse(time.RFC3339Nano, d.InventoryAt)
	return e != nil || now.Sub(t) > inventoryAge
}

// skippedHomeFolders hold media, applications, or caches, not projects.
var skippedHomeFolders = map[string]bool{
	"AppData": true, "Applications": true, "Library": true, "Movies": true, "Music": true,
	"Pictures": true, "Videos": true, "go": true, "snap": true,
}

type inventory struct {
	OS           string   `json:"os"`
	Arch         string   `json:"arch"`
	Version      string   `json:"version"`
	Repositories []string `json:"repositories"`
	Emails       []string `json:"emails"`
	Sources      []string `json:"sources"`
}

// scanInventory lists the Git repositories in the home folder, the commit
// emails Git is configured with, and the collectors that can run here.
func scanInventory(ctx context.Context) inventory {
	inv := inventory{OS: runtime.GOOS, Arch: runtime.GOARCH, Version: versionInfo, Repositories: []string{}, Emails: []string{}, Sources: []string{}}
	home, err := os.UserHomeDir()
	if err != nil {
		return inv
	}
	entries, _ := os.ReadDir(home)
	var repos []string
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") || skippedHomeFolders[entry.Name()] {
			continue
		}
		if found, err := gitlocal.Discover([]string{filepath.Join(home, entry.Name())}, 0); err == nil {
			repos = append(repos, found...)
		}
	}
	git, gitErr := exec.LookPath("git")
	email := func(args ...string) {
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, git, args...).Output()
		if v := strings.TrimSpace(string(out)); err == nil && v != "" && !slices.Contains(inv.Emails, v) {
			inv.Emails = append(inv.Emails, v)
		}
	}
	if gitErr == nil {
		inv.Sources = append(inv.Sources, "git")
		email("config", "--global", "user.email")
	}
	for _, repo := range repos {
		if gitErr == nil {
			email("-C", repo, "config", "user.email")
		}
		if rel, err := filepath.Rel(home, repo); err == nil {
			repo = "~/" + filepath.ToSlash(rel)
		}
		inv.Repositories = append(inv.Repositories, repo)
	}
	if dir, err := claudecode.DefaultDir(); err == nil {
		if _, err := os.Stat(dir); err == nil {
			inv.Sources = append(inv.Sources, "claude-code")
		}
	}
	command := viper.GetString("collect.opencode.command")
	if command == "" {
		command = "opencode"
	}
	if _, err := exec.LookPath(command); err == nil {
		inv.Sources = append(inv.Sources, "opencode")
	}
	if _, err := exec.LookPath("gh"); err == nil || os.Getenv("GITHUB_TOKEN") != "" {
		inv.Sources = append(inv.Sources, "github")
	}
	return inv
}

func sendInventory(ctx context.Context, auth credentials) (device, error) {
	var d device
	err := auth.request(ctx, "PUT", "device/inventory", scanInventory(ctx), &d)
	return d, err
}

// installCollection runs collect every hour at the current minute, which
// spreads the devices of one server over the hour.
func installCollection(envFile string) (string, string, error) {
	return installSchedule("collect", time.Now().Minute(), []string{"collect", "--scheduled"}, envFile)
}

func connect(ctx context.Context, out io.Writer, address, code string) error {
	auth := credentials{URL: serverURL(address)}
	var paired struct {
		Token  string
		Device struct{ ID, Name string }
	}
	if err := auth.request(ctx, "POST", "pair", map[string]string{"code": code}, &paired); err != nil {
		var syntax *json.SyntaxError
		if errors.As(err, &syntax) {
			return fmt.Errorf("%s is not a DevLog server: use the address of the DevLog web app", auth.URL)
		}
		return err
	}
	if paired.Token == "" {
		return fmt.Errorf("%s is not a DevLog server: use the address of the DevLog web app", auth.URL)
	}
	auth.Token = paired.Token
	if err := saveCredentials(auth); err != nil {
		return err
	}
	fmt.Fprintf(out, "Connected to %s as %q.\n", auth.URL, paired.Device.Name)
	fmt.Fprintln(out, "Looking for repositories in your home folder...")
	d, err := sendInventory(ctx, auth)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Collecting %s from %d folder(s).\n", strings.Join(d.Config.Sources, ", "), len(d.Config.Roots))
	if _, logFile, err := installCollection(""); err != nil {
		fmt.Fprintf(out, "Could not install automatic collection: %v\nRun devlog collect schedule to try again.\n", err)
	} else {
		fmt.Fprintf(out, "Automatic collection installed. Logs: %s\n", logFile)
	}
	fmt.Fprintf(out, "Review what this device collects at %s/devices/%s\n", auth.URL, d.ID)
	return nil
}

func setup(cmd *cobra.Command, _ []string) error {
	reader := bufio.NewReader(cmd.InOrStdin())
	prompt := func(label, value string) (string, error) {
		if value != "" {
			fmt.Fprintf(cmd.ErrOrStderr(), "%s [%s]: ", label, value)
		} else {
			fmt.Fprintf(cmd.ErrOrStderr(), "%s: ", label)
		}
		s, e := reader.ReadString('\n')
		if e != nil && !(e == io.EOF && len(s) > 0) {
			return "", e
		}
		if s = strings.TrimSpace(s); s != "" {
			return s, nil
		}
		return value, nil
	}
	c, e := loadCredentials()
	if e != nil {
		return e
	}
	address, e := prompt("DevLog address, as in your browser", c.URL)
	if e != nil {
		return e
	}
	fmt.Fprintln(cmd.ErrOrStderr(), "In DevLog, open Devices > Add device to get a pairing code.")
	code, e := prompt("Pairing code", "")
	if e != nil {
		return e
	}
	return connect(cmd.Context(), cmd.OutOrStdout(), address, code)
}

func init() {
	RootCmd.AddCommand(&cobra.Command{
		Use:     "connect <server> <pairing-code>",
		Short:   "Connect this device with a pairing code from DevLog > Devices",
		Example: "  devlog connect https://devlog.example.ts.net K7QF-29XM",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return connect(cmd.Context(), cmd.OutOrStdout(), args[0], args[1])
		},
	})
	RootCmd.AddCommand(&cobra.Command{Use: "setup", Short: "Connect this device step by step", Args: cobra.NoArgs, RunE: setup})
}
