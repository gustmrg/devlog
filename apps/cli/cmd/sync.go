package cmd

import (
	"context"
	ghsync "devlog/internal/github"
	"fmt"
	"github.com/spf13/viper"
	"os"
	"os/exec"
	"strings"
)

func connectGitHub(ctx context.Context) (*ghsync.Client, string, error) {
	tokenEnvVar := viper.GetString("github.tokenEnvVar")
	if tokenEnvVar == "" {
		tokenEnvVar = "GITHUB_TOKEN"
	}
	token, tokenSource, err := resolveGitHubToken(ctx, tokenEnvVar)
	if err != nil {
		return nil, "", err
	}
	if tokenSource == "gh" {
		fmt.Fprintln(os.Stderr, "Using authentication from GitHub CLI.")
	}
	client := ghsync.NewClient(ctx, token)
	username := viper.GetString("github.username")
	if username == "" {
		user, _, err := client.REST.Users.Get(ctx, "")
		if err != nil {
			return nil, "", fmt.Errorf("could not determine the GitHub username for the authenticated account: %w; set it with devlog config set github.username <username>", err)
		}
		username = user.GetLogin()
		if username == "" {
			return nil, "", fmt.Errorf("GitHub returned an empty username; set one with devlog config set github.username <username>")
		}
		fmt.Fprintf(os.Stderr, "Using authenticated GitHub user %s.\n", username)
	}
	return client, username, nil
}

func resolveGitHubToken(ctx context.Context, envVar string) (string, string, error) {
	if token := strings.TrimSpace(os.Getenv(envVar)); token != "" {
		return token, "environment", nil
	}

	path, err := exec.LookPath("gh")
	if err != nil {
		return "", "", fmt.Errorf("GitHub authentication is required; set %s or install and authenticate the GitHub CLI", envVar)
	}
	output, err := exec.CommandContext(ctx, path, "auth", "token").Output()
	if err != nil {
		return "", "", fmt.Errorf("GitHub authentication is required; set %s or run gh auth login", envVar)
	}
	token := strings.TrimSpace(string(output))
	if token == "" {
		return "", "", fmt.Errorf("GitHub CLI returned an empty token; run gh auth login again or set %s", envVar)
	}
	return token, "gh", nil
}
