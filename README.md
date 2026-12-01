<div align="center">
  <img src="apps/web/public/favicon.svg" alt="DevLog icon" width="88" height="88" />
  <h1>DevLog</h1>
  <p>
    <a href="https://github.com/gustmrg/devlog/releases/latest"><img src="https://img.shields.io/github/v/release/gustmrg/devlog" alt="Latest Release" /></a>
    <a href="https://github.com/gustmrg/devlog/actions/workflows/ci.yml"><img src="https://github.com/gustmrg/devlog/actions/workflows/ci.yml/badge.svg" alt="CI" /></a>
    <a href="LICENSE"><img src="https://img.shields.io/github/license/gustmrg/devlog" alt="License" /></a>
  </p>
</div>

A self-hosted personal hub for one developer to collect development activity,
track time by project and category, explore personal development metrics,
calculate billable earnings, and generate timesheet and activity reports —
served privately over your Tailscale network.

## Highlights

- **Activity collection:** Gather work from `git`, `claude-code`, `opencode`, and `github` on your devices and send it to your server. Session titles and prompt counts are recorded; prompt and reply contents are never stored.
- **Time tracking & shared timer:** Log manual entries, run a server-backed timer from either the browser or the CLI, and review time-entry suggestions built from collected activity.
- **Projects, tags & earnings:** Map repositories to projects, organize time with tags, configure hourly rates per project, and calculate receivables kept separate by currency.
- **Dashboard & reports:** Inspect tracked time and deliveries over any date range, export timesheets to CSV, and generate Markdown activity reports (deterministic by default, with optional LLM polishing).
- **Private & agent-ready:** Runs in Docker behind a Tailscale sidecar over HTTPS with no public ports, and exposes an MCP endpoint at `/mcp` for AI agents.

## Quick start

### 1. Deploy the server

Run the server and Tailscale sidecar with Docker Compose using [`compose.yaml`](compose.yaml).
Follow the [deployment guide](docs/deployment.md) to configure `.env` (`TS_AUTHKEY`, `DEVLOG_TOKEN`, `TZ`, and optional LLM settings) and bring the stack up:

```bash
docker compose up -d
```

### 2. Install and configure the CLI

On macOS or Linux:

```bash
curl -fsSL https://raw.githubusercontent.com/gustmrg/devlog/main/scripts/install.sh | sh
```

On Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/gustmrg/devlog/main/scripts/install.ps1 | iex
```

To connect a device, open **Devices > Add device** in the web UI and run the
command it shows on that machine. It installs the CLI, connects it with a
one-time pairing code, and starts hourly collection. With the CLI already
installed, run:

```bash
devlog connect https://devlog.example.ts.net K7QF-29XM
```

> Upgrading from v0.7? Read the [v1.0.0 release and upgrade notes](docs/releases/v1.0.0.md) before migrating.

## Components

| App | Stack | Role |
| --- | --- | --- |
| [`apps/server`](apps/server/) | Go, SQLite, Docker | Stores data in SQLite with scheduled backups; computes metrics, earnings, suggestions, and reports; serves the Web UI (`/`), JSON API (`/api`), and MCP endpoint (`/mcp`) |
| [`apps/web`](apps/web/) | React, TypeScript, Vite | Browser UI for daily tracking, shared timer, activity feed, devices, projects, tags, dashboard, and reports |
| [`apps/cli`](apps/cli/) | Go | Device-side activity collector (`devlog collect`) and remote timer control (`start`, `stop`, `status`) |

## Documentation

### Setup & usage

- [Deployment guide](docs/deployment.md)
- [CLI command reference](docs/cli/commands.md)
- [CLI configuration and integrations](docs/cli/configuration.md)
- [Setting up your devices](docs/cli/devices.md)
- [v1.0.0 release and upgrade notes](docs/releases/v1.0.0.md)

### Architecture & reference

- [Architecture](docs/architecture.md)
- [Features](docs/features.md)
- [Data model](docs/data-model.md)
- [API](docs/api.md)
- [Architecture decisions](docs/decisions/)
- [Roadmap](docs/roadmap.md)

## License

[MIT](LICENSE)
