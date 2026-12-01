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
Compose uses `gustmrg/devlog-server:latest` by default. Set `DEVLOG_IMAGE`
to select another account or a specific release tag. Before the first image
release, build it locally with `docker build -f apps/server/Dockerfile -t gustmrg/devlog-server:latest .`.
The Tailscale sidecar serves the API over HTTPS using the device's tailnet name.

The database lives in the `devlog-data` volume. Every 24 hours the server
writes a complete SQLite file under `/data/backups`. Configure the interval
with `DEVLOG_BACKUP_INTERVAL` (for example `12h`). Copy completed files off
the host and manage their retention there. To restore, stop the server and
point `DEVLOG_DB` at a writable copy of the desired snapshot on the volume.

The release workflow publishes the server image on a version tag. Configure
the repository secrets `DOCKERHUB_USERNAME` and `DOCKERHUB_TOKEN` for an
account with write access to its `devlog-server` repository.

- [Architecture](../../docs/architecture.md)
- [API](../../docs/api.md)
- [Data model](../../docs/data-model.md)
- [Deployment decision](../../docs/decisions/006-docker-compose-deployment.md)
