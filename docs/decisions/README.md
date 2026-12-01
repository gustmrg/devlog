# Architecture decisions

Each record states the context, the decision, and its consequences. A record
is not edited once accepted; a later record supersedes it.

| ADR | Decision | Status |
| --- | --- | --- |
| [001](001-personal-time-tracker.md) | A personal time tracker | Superseded by [009](009-personal-dev-hub.md) |
| [002](002-private-access-over-tailscale.md) | Private access over Tailscale | Accepted |
| [003](003-sqlite-storage.md) | SQLite storage | Accepted |
| [004](004-monorepo-with-apps.md) | One repository with an apps folder | Accepted |
| [005](005-separate-cli-and-server.md) | Separate CLI and server | Proposed |
| [006](006-docker-compose-deployment.md) | Docker Compose deployment | Accepted; registry superseded by [011](011-server-image-on-ghcr.md) |
| [007](007-collection-on-devices.md) | Collection runs on the user's devices | Accepted |
| [008](008-web-ui-served-by-server.md) | The server serves the web UI | Proposed |
| [009](009-personal-dev-hub.md) | Personal activity, time, metrics, and earnings hub | Accepted |
| [010](010-devices-enrolled-from-the-web-ui.md) | Devices are enrolled and configured from the web UI | Accepted |
| [011](011-server-image-on-ghcr.md) | The server image is published to the GitHub Container Registry | Accepted |
