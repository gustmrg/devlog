# DevLog server

The Go server stores projects, tags, time entries, timers, and browser sessions
in SQLite. It listens on loopback port 8080.

## Local development

From this directory, set `DEVLOG_TOKEN` to a random token, then run
`go test ./...` and `go run .`. The default database is `devlog.sqlite`.
Set `DEVLOG_DB` to change its location and `TZ` to the IANA time zone used
for calendar days (default UTC).

## Private deployment

In the repository root, set `TS_AUTHKEY`, `DEVLOG_TOKEN`, and `TZ` in the
environment. Enable HTTPS for the tailnet and run `docker compose up -d`.
Compose uses `ghcr.io/gustmrg/devlog-server:latest` by default. Set
`DEVLOG_IMAGE` to select another owner or a specific release tag. To run an
unreleased revision, build it locally with `docker build -f apps/server/Dockerfile -t devlog-server:local .`.
The Tailscale sidecar serves the API over HTTPS using the device's tailnet name.

The database lives in the `devlog-data` volume. Every 24 hours the server
writes a complete SQLite file under `/data/backups`. Configure the interval
with `DEVLOG_BACKUP_INTERVAL` (for example `12h`). Copy completed files off
the host and manage their retention there. To restore, stop the server and
point `DEVLOG_DB` at a writable copy of the desired snapshot on the volume.

The release workflow publishes the server image to the GitHub Container
Registry on a version tag, authenticated with the workflow's `GITHUB_TOKEN`.
To publish the image for an existing tag again, run the Release workflow
manually with that tag.

- [Architecture](../../docs/architecture.md)
- [API](../../docs/api.md)
- [Data model](../../docs/data-model.md)
- [Deployment decision](../../docs/decisions/006-docker-compose-deployment.md)
