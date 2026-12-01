# ADR 010: Devices are enrolled and configured from the web UI

- Status: Accepted
- Date: 2026-12-01
- Scope: How a device joins the server, which credentials it holds, and
  where its collection settings live
- Related: [ADR 007](007-collection-on-devices.md), [API](../api.md),
  [deployment](../deployment.md)

## Context

[ADR 007](007-collection-on-devices.md) keeps collection on the devices, so
every machine runs the CLI. Until v1.1 each device was configured in a
terminal with `devlog setup`. The user typed the server URL, the admin token,
the activity sources, the repository folders, and the commit emails, and then
installed a schedule as a separate step. The settings lived only in that
machine's `~/.devlog/config.json`.

Setting up the first device after the v1.1 release showed the weaknesses:

- The questions assume the user knows the API layout and what a repository
  root is. A URL ending in `/mcp` was accepted and broke every later command.
- The server only learned about a device after its first collection, from
  the name the device reported, and could not show or change its settings.
- Every device held the admin token, which also opens the web UI and the MCP
  endpoint. A lost laptop meant rotating the token everywhere, and no single
  device could be revoked.

DevLog should be usable by a developer who never opens a terminal beyond
pasting one command.

## Decision

The server keeps a record of each device, and that record's configuration is
the source of truth for what the device collects. The web UI creates,
configures, and revokes devices. The CLI only connects, reports what it found
on the machine, and collects.

**Enrollment.** "Add device" in the web UI creates a device and a one-time
pairing code that expires after 30 minutes. The UI shows one command per
operating system that installs the CLI and runs
`devlog connect <server> <code>`. The CLI exchanges the code at
`POST /api/pair` for a device token, saves it, sends its inventory, and
installs an hourly scheduled job. Creating a new code for an existing device
replaces its token once the code is used.

**Device tokens.** Each device has its own random token, stored as a digest.
A device token is accepted only for its own record (`GET /api/device`,
`PUT /api/device/inventory`), for `POST /api/activity`, for the timer, and
for `GET /api/status`. Those device routes no longer accept the admin token:
the admin token is for the web UI sign-in, the MCP endpoint, and the rest of
the API. Removing a device in the web UI revokes its token.

**Inventory.** The CLI scans the home folder for Git repositories, reads the
commit emails from Git, and checks which collectors can run (Claude Code,
opencode). It reports repository paths relative to the home folder. On the
first inventory the server derives a default configuration: the available
local sources, the folders that hold the repositories, and the emails. The
device starts collecting without any further step. The CLI sends a new
inventory once a day or when the web UI asks for a rescan.

**Configuration.** A device's configuration holds its sources, repository
folders, commit emails, and collection interval in hours. The web UI edits it
with checkboxes built from the inventory, plus free-form additions. The CLI
reads it from the server on every run and does not store it locally. The
`devlog config` keys that the server configuration covers no longer apply to
collection. Local settings that are specific to the machine, such as the
GitHub token variable or the ticket pattern, stay in `devlog config`.

**Schedule.** The scheduled job runs every hour. On each scheduled run the
CLI compares the device's last collection with the configured interval and
returns early when the next run is not due. Changing the interval in the web
UI takes effect without touching the operating system scheduler, and
collections stay incremental because each run continues from the time the
previous one covered.

`devlog setup` becomes a guided version of `devlog connect`: it asks for the
server address and a pairing code. `devlog login` and the local collection
prompts are removed.

## Consequences

- Adding a device is one copied command. A wrong server address fails before
  anything is saved, and no device ever holds the admin token.
- Repository paths and commit emails are stored on the server. The server is
  private to the tailnet ([ADR 002](002-private-access-over-tailscale.md)), so
  this is acceptable, and paths are kept relative to the home folder.
- Secrets that collectors need, such as a GitHub token, stay on the device.
- Devices configured with v1.1 or earlier must connect again with a pairing
  code. Their collection history is kept: the migration turns each device name
  found in `collector_runs` into a device record that is waiting for pairing.
- `POST /api/pair` is the only route that accepts no credentials. A pairing
  code is single-use, expires after 30 minutes, and has 40 bits of entropy,
  which is enough for a server that is only reachable from the tailnet.
- The hourly job wakes a device up to 24 times a day even with a longer
  interval. A run that is not due only makes one small request.
