# Deploy on the private droplet

Use a Linux host with Docker Engine and Compose. Enable HTTPS certificates in
the Tailscale admin console. Check out the release repository so Compose can
mount `deploy/tailscale/serve.json`. Create a mode-0600 `.env` next to
`compose.yaml` with these values:

```dotenv
DEVLOG_IMAGE=ghcr.io/gustmrg/devlog-server:v1.2.0
TS_AUTHKEY=<Tailscale node registration key>
DEVLOG_TOKEN=<random shared token>
TZ=America/Sao_Paulo
DEVLOG_BACKUP_INTERVAL=24h
DEVLOG_DAILY_TARGET_MINUTES=480
```

Generate the DevLog token with `openssl rand -hex 32`. Set the image owner
to the account that publishes the GitHub Container Registry package. Before
release, build the matching Git revision with
`docker build -f apps/server/Dockerfile -t devlog-server:local .`
and set `DEVLOG_IMAGE=devlog-server:local`.

Run `docker compose config --quiet` and `docker compose up -d`. Inspect
`docker compose logs tailscale devlog` for registration and startup. From a
tailnet device, open the HTTPS name assigned to the devlog node and sign in.
Create a project, start and stop a timer, then confirm the entry on the Day
page. Add each collecting machine from Devices > Add device and run the
command it shows there ([device setup](cli/devices.md)). No public port or reverse proxy route is required.

Optional OpenAI-compatible synthesis uses `DEVLOG_LLM_URL` (API base),
`DEVLOG_LLM_MODEL`, and `DEVLOG_LLM_KEY`. An explicit polish request sends
the selected report or description to that provider.

The `devlog-data` volume contains the database and scheduled backups in
`/data/backups`. Copy completed snapshots off-host. Before an upgrade, take
a backup and retain the current image. For recovery, stop the app, restore a
snapshot to a clean volume as `/data/devlog.sqlite` owned by UID 10001, and
start the compatible image. Preserve the Tailscale state volume across updates.
