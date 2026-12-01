package cmd

import (
	"devlog/internal/collector"
	"devlog/internal/collector/claudecode"
	"devlog/internal/collector/gitlocal"
	"devlog/internal/collector/opencode"
	ghsync "devlog/internal/github"
	"fmt"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"os"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

// defaultCollectSources run when collect.sources is not configured.
var defaultCollectSources = []string{"git", "claude-code", "opencode"}

// collectorFactories build each collector from the configuration.
var collectorFactories = map[string]func() collector.Collector{
	"git": func() collector.Collector {
		return &gitlocal.Collector{
			Roots:        configList("collect.git.roots"),
			AuthorEmails: configList("collect.git.authoremails"),
		}
	},
	"github": func() collector.Collector {
		return &ghsync.Collector{Connect: connectGitHub}
	},
	"claude-code": func() collector.Collector {
		return &claudecode.Collector{Dir: viper.GetString("collect.claudecode.path")}
	},
	"opencode": func() collector.Collector {
		return &opencode.Collector{Roots: configList("collect.git.roots"), Command: viper.GetString("collect.opencode.command")}
	},
}

var collectCmd = &cobra.Command{Use: "collect", Short: "Send locally collected activity to the server", Args: cobra.NoArgs, RunE: runCollect}

// collectLocation is the time zone collected activity is filed under.
func collectLocation() (*time.Location, error) {
	name := strings.TrimSpace(viper.GetString("collect.timezone"))
	if name == "" {
		return time.Local, nil
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf("invalid collect.timezone %q: use an IANA name such as America/Los_Angeles", name)
	}
	return loc, nil
}

func collectWindow(cmd *cobra.Command, loc *time.Location) (collector.Window, error) {
	date, _ := cmd.Flags().GetString("date")
	from, _ := cmd.Flags().GetString("from")
	to, _ := cmd.Flags().GetString("to")
	parse := func(flag, value string) (time.Time, error) {
		parsed, err := time.ParseInLocation("2006-01-02", value, loc)
		if err != nil {
			return time.Time{}, fmt.Errorf("invalid --%s value %q: expected YYYY-MM-DD", flag, value)
		}
		return parsed, nil
	}
	switch {
	case date != "" && (from != "" || to != ""):
		return collector.Window{}, fmt.Errorf("use either --date or --from and --to")
	case date != "":
		day, err := parse("date", date)
		if err != nil {
			return collector.Window{}, err
		}
		return collector.DayWindow(day, loc), nil
	case from != "" || to != "":
		if from == "" || to == "" {
			return collector.Window{}, fmt.Errorf("--from and --to must be used together")
		}
		first, err := parse("from", from)
		if err != nil {
			return collector.Window{}, err
		}
		last, err := parse("to", to)
		if err != nil {
			return collector.Window{}, err
		}
		if last.Before(first) {
			return collector.Window{}, fmt.Errorf("--to must not be earlier than --from")
		}
		return collector.DaysWindow(first, last, loc), nil
	default:
		return collector.DayWindow(time.Now().In(loc), loc), nil
	}
}

func configuredCollectors(sources []string) ([]collector.Collector, error) {
	if len(sources) == 0 {
		sources = configList("collect.sources")
	}
	if len(sources) == 0 {
		sources = defaultCollectSources
	}
	var collectors []collector.Collector
	for _, source := range sources {
		name := strings.ToLower(strings.TrimSpace(source))
		factory, ok := collectorFactories[name]
		if !ok {
			known := make([]string, 0, len(collectorFactories))
			for candidate := range collectorFactories {
				known = append(known, candidate)
			}
			sort.Strings(known)
			return nil, fmt.Errorf("unknown activity source %q; choose from %s", source, strings.Join(known, ", "))
		}
		if !slices.ContainsFunc(collectors, func(c collector.Collector) bool { return c.Name() == name }) {
			collectors = append(collectors, factory())
		}
	}
	return collectors, nil
}

func ticketPattern() (*regexp.Regexp, error) {
	pattern := viper.GetString("collect.ticketpattern")
	if pattern == "" {
		pattern = collector.DefaultTicketPattern
	}
	compiled, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("invalid collect.ticketPattern %q: %w", pattern, err)
	}
	return compiled, nil
}

// deviceName labels this device in collected activity.
func deviceName() string {
	if name := strings.TrimSpace(viper.GetString("device.name")); name != "" {
		return name
	}
	if host, err := os.Hostname(); err == nil {
		return host
	}
	return "unknown"
}

// configList reads a list setting saved as a JSON array or written by hand as
// a comma-separated string.
func configList(key string) []string {
	var values []string
	if value, ok := viper.Get(key).(string); ok {
		values = strings.Split(value, ",")
	} else {
		values = viper.GetStringSlice(key)
	}
	var cleaned []string
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			cleaned = append(cleaned, trimmed)
		}
	}
	return cleaned
}

func init() {
	RootCmd.AddCommand(collectCmd)
	collectCmd.Flags().String("date", "", "Day to collect (YYYY-MM-DD, defaults to today)")
	collectCmd.Flags().String("from", "", "First day to collect (YYYY-MM-DD), with --to")
	collectCmd.Flags().String("to", "", "Last day to collect (YYYY-MM-DD), with --from")
	collectCmd.Flags().StringSlice("sources", nil, "Comma-separated sources to collect (defaults to collect.sources)")
	collectCmd.Flags().Bool("dry-run", false, "Print what would be collected without writing entries")

	collectCmd.Flags().Bool("json", false, "Print the collection report as JSON")
	collectCmd.Flags().String("env-file", "", "Load API credentials from a protected KEY=VALUE file")
	_ = collectCmd.Flags().MarkHidden("env-file")
	collectCmd.Flags().String("log-file", "", "Append all output to this file")
	_ = collectCmd.Flags().MarkHidden("log-file")
}
