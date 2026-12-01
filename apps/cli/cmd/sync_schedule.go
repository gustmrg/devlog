package cmd

import (
	"bufio"
	"devlog/internal/scheduler"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// installSchedule runs devlog with args every hour at minute.
func installSchedule(name string, minute int, args []string, envFile string) (string, string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", "", fmt.Errorf("could not locate the DevLog executable: %w", err)
	}
	executable, err = filepath.Abs(executable)
	if err != nil {
		return "", "", err
	}
	if envFile != "" {
		envFile, err = absolutePath(envFile)
		if err != nil {
			return "", "", fmt.Errorf("could not resolve environment file: %w", err)
		}
		if err := validateEnvFile(envFile); err != nil {
			return "", "", err
		}
		args = append(args, "--env-file", envFile)
	}
	home, err := configDir()
	if err != nil {
		return "", "", err
	}
	logFile := filepath.Join(home, name+".log")
	installedAt, err := scheduler.Install(scheduler.Options{
		Name:       name,
		Executable: executable,
		Times:      []scheduler.Clock{{Minute: minute}},
		Hourly:     true,
		Args:       args,
		LogFile:    logFile,
	})
	return installedAt, logFile, err
}

func absolutePath(path string) (string, error) {
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		path = filepath.Join(home, strings.TrimPrefix(path, "~/"))
	}
	return filepath.Abs(path)
}

func validateEnvFile(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("could not access environment file: %w", err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("environment file %s is not a regular file", path)
	}
	if info.Mode().Perm()&0077 != 0 {
		return fmt.Errorf("environment file permissions are too open; run chmod 600 %s", path)
	}
	return nil
}

func loadEnvFile(path string) error {
	if err := validateEnvFile(path); err != nil {
		return err
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		key, value, ok := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if !ok || key == "" {
			return fmt.Errorf("invalid environment line %q: expected KEY=VALUE", line)
		}
		value = strings.TrimSpace(value)
		if len(value) >= 2 && ((value[0] == '\'' && value[len(value)-1] == '\'') || (value[0] == '"' && value[len(value)-1] == '"')) {
			value = value[1 : len(value)-1]
		}
		if err := os.Setenv(key, value); err != nil {
			return fmt.Errorf("could not set %s: %w", key, err)
		}
	}
	return scanner.Err()
}
