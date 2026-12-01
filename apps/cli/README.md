# DevLog CLI

The v1 CLI collects activity on your devices and controls the timer on the
[DevLog server](../server/).

## Installation

On macOS or Linux:

```bash
curl -fsSL https://raw.githubusercontent.com/gustmrg/devlog/main/scripts/install.sh | sh
```

On Windows, in PowerShell:

```powershell
irm https://raw.githubusercontent.com/gustmrg/devlog/main/scripts/install.ps1 | iex
```

The installers verify the release checksum. Then connect the device with a
pairing code from DevLog > Devices > Add device, which also shows a single
command that installs and connects:

```bash
devlog connect https://devlog.example.ts.net K7QF-29XM
```

What the device collects is configured on its page in the web UI.

## Quick start

```bash
devlog collect --dry-run
devlog collect
devlog start --description "Review pagination"
devlog stop
```

## Development

Requires Go 1.26 or later.

```bash
cd apps/cli
go build ./...
go test ./...
```

Releases are built by GoReleaser from this folder when a `v*` tag is pushed.

## Documentation

- [Command reference](../../docs/cli/commands.md)
- [Configuration and integrations](../../docs/cli/configuration.md)
- [Setting up your devices](../../docs/cli/devices.md)

## Data and privacy

Collector configuration and the saved connection live under `~/.devlog/`.
The server stores collected activity and time entries. Collected
entries include commit messages, branch and repository names, pull request
titles, and the titles of coding agent sessions; prompts and replies are never
stored.
