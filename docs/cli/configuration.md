# Collector configuration

What a device collects is set in the web UI, on the device's page under
Devices: the sources (git, claude-code, opencode, github), the repository
folders, the commit emails, and the collection interval. The CLI reads them
from the server on every run ([ADR 010](../decisions/010-devices-enrolled-from-the-web-ui.md)).

`devlog connect` saves the server address and the device token in
`~/.devlog/server.json`; DEVLOG_URL and DEVLOG_TOKEN override them. The token
belongs to this device only: it cannot sign in to the web UI or use the MCP
endpoint. Removing the device in the web UI revokes it.

Settings that belong to the machine live in `~/.devlog/config.json`. Set them
with `devlog config set <key> <value>`. Use collect.timezone for the
collection day and collect.ticketPattern for ticket extraction. Override the
local Claude Code directory with collect.claudeCode.path or the opencode
executable with collect.opencode.command.

GitHub collection uses GITHUB_TOKEN or an authenticated GitHub CLI. Specify
github.tokenEnvVar to select a different environment variable and
github.username to override the account. Limit collection to repositories the
token can read. Collector records include titles and counts, excluding prompt
and reply content.
