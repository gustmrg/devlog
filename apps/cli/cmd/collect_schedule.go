package cmd

import (
	"fmt"
	"os"
	"strings"
	"time"

	"devlog/internal/scheduler"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var collectScheduleCmd = &cobra.Command{
	Use:   "schedule",
	Short: "Collect activity automatically every hour",
	Long: `Install a job that runs devlog collect every hour. Each run checks the
collection interval set for this device in DevLog > Devices and returns early
when the next collection is not due. devlog connect installs this job; run
this command to install it again. It uses launchd on macOS, the user's crontab
on Linux, and Task Scheduler on Windows.

Scheduled jobs have a minimal environment. Use --env-file to load tokens
from a file containing KEY=VALUE lines that only its owner can read.`,
	Example: `  devlog collect schedule
  devlog collect schedule --env-file ~/.devlog/collect.env`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		envFile, _ := cmd.Flags().GetString("env-file")
		installedAt, logFile, err := installCollection(envFile)
		if err != nil {
			return fmt.Errorf("could not install automatic collection: %w", err)
		}
		fmt.Printf("Automatic collection installed (%s).\n", installedAt)
		fmt.Printf("Logs: %s\n", logFile)
		return nil
	},
}

var collectScheduleShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show the installed automatic collection",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		definition, installed, err := scheduler.Show("collect")
		if err != nil {
			return fmt.Errorf("could not show automatic collection: %w", err)
		}
		if !installed {
			fmt.Println("No automatic collection is installed.")
			return nil
		}
		fmt.Println(definition)
		return nil
	},
}

var collectScheduleRemoveCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove the installed automatic collection",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		removed, err := scheduler.Remove("collect")
		if err != nil {
			return fmt.Errorf("could not remove automatic collection: %w", err)
		}
		if !removed {
			fmt.Println("No automatic collection is installed.")
			return nil
		}
		fmt.Println("Automatic collection removed.")
		return nil
	},
}

// redirectOutput appends everything the command prints to path. Task
// Scheduler runs programs without a shell to redirect their output.
func redirectOutput(path string) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("could not open log file %s: %w", path, err)
	}
	os.Stdout, os.Stderr = file, file
	color.Output, color.Error = file, file
	color.NoColor = true
	fmt.Fprintf(file, "\n%s devlog %s\n", time.Now().Format(time.RFC3339), strings.Join(os.Args[1:], " "))
	return nil
}

func init() {
	collectCmd.AddCommand(collectScheduleCmd)
	collectScheduleCmd.AddCommand(collectScheduleShowCmd, collectScheduleRemoveCmd)
	collectScheduleCmd.Flags().String("env-file", "", "Protected KEY=VALUE file containing tokens")
}
