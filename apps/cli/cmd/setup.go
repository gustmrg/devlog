package cmd

import (
	"bufio"
	"fmt"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"golang.org/x/term"
	"io"
	"os"
	"strings"
)

func setup(cmd *cobra.Command, _ []string) error {
	c, e := loadCredentials()
	if e != nil {
		return e
	}
	reader := bufio.NewReader(cmd.InOrStdin())
	prompt := func(label, value string) (string, error) {
		fmt.Fprintf(cmd.ErrOrStderr(), "%s [%s]: ", label, value)
		s, e := reader.ReadString('\n')
		if e != nil && !(e == io.EOF && len(s) > 0) {
			return "", e
		}
		if s = strings.TrimSpace(s); s != "" {
			return s, nil
		}
		return value, nil
	}
	oldURL := c.URL
	c.URL, e = prompt("Server URL", c.URL)
	if e != nil {
		return e
	}
	if oldURL != c.URL {
		c.Token = os.Getenv("DEVLOG_TOKEN")
	}
	if c.Token == "" {
		fmt.Fprint(cmd.ErrOrStderr(), "Access token: ")
		if f, ok := cmd.InOrStdin().(*os.File); ok && term.IsTerminal(int(f.Fd())) {
			b, e := term.ReadPassword(int(f.Fd()))
			fmt.Fprintln(cmd.ErrOrStderr())
			if e != nil {
				return e
			}
			c.Token = string(b)
		} else {
			s, e := reader.ReadString('\n')
			if e != nil {
				return e
			}
			c.Token = strings.TrimSpace(s)
		}
	}
	sources := configList("collect.sources")
	if len(sources) == 0 {
		sources = defaultCollectSources
	}
	line, e := prompt("Sources (comma-separated)", strings.Join(sources, ","))
	if e != nil {
		return e
	}
	sources = strings.Split(line, ",")
	if _, e = configuredCollectors(sources); e != nil {
		return e
	}
	roots, e := prompt("Repository folders (comma-separated)", strings.Join(configList("collect.git.roots"), ","))
	if e != nil {
		return e
	}
	emails, e := prompt("Commit author emails (comma-separated)", strings.Join(configList("collect.git.authoremails"), ","))
	if e != nil {
		return e
	}
	if e = saveLogin(cmd.Context(), c); e != nil {
		return e
	}
	viper.Set("collect.sources", sources)
	viper.Set("collect.git.roots", strings.Split(roots, ","))
	viper.Set("collect.git.authoremails", strings.Split(emails, ","))
	if e = persistConfig(); e != nil {
		return e
	}
	fmt.Fprintln(cmd.OutOrStdout(), "Device configured.")
	return nil
}
func init() {
	RootCmd.AddCommand(&cobra.Command{Use: "setup", Short: "Configure the server connection and local collectors", Args: cobra.NoArgs, RunE: setup})
}
