# Collector configuration

Run `devlog setup` to configure a device. Connection credentials live in
`~/.devlog/server.json`; DEVLOG_URL and DEVLOG_TOKEN override them. Collector
settings live in `~/.devlog/config.json`. Set individual settings with
`devlog config set <key> <value>`.

Select collectors with collect.sources (git, claude-code, opencode, github).
Set collect.git.roots and collect.git.authorEmails as comma-separated lists.
Use collect.timezone for the collection day and device.name for the device
identifier. Assign a unique name to each machine. collect.ticketPattern
controls ticket extraction. Override the local Claude Code directory with
collect.claudeCode.path or the opencode executable with collect.opencode.command.

GitHub collection uses GITHUB_TOKEN or an authenticated GitHub CLI. Specify
github.tokenEnvVar to select a different environment variable and
github.username to override the account. Limit collection to repositories the
token can read. Collector records include titles and counts, excluding prompt
and reply content.
