# Architecture

DevLog is a self-hosted personal hub for one developer: it collects development
activity from your machines, tracks time by project and category, computes
personal development metrics and billable earnings, and generates timesheet
and Markdown activity reports. A server on a private host keeps the data; a
browser UI, a command-line client, and AI agents read and write it over HTTP.

This describes the target architecture (v1). The CLI and server core exist; see
the [roadmap](roadmap.md).

## Components

| App | Language | Runs on | Role |
| --- | --- | --- | --- |
| [`apps/server`](../apps/server/) | Go | The droplet, in Docker | Stores data in SQLite; computes metrics, earnings, suggestions, and reports; serves the JSON API at `/api`, the MCP endpoint at `/mcp`, and the web UI at `/` |
| [`apps/web`](../apps/web/) | TypeScript, React | The browser | Logs time, runs the timer, browses collected activity, manages projects, rates, and tags, displays the metrics dashboard, and exports reports |
| [`apps/cli`](../apps/cli/) | Go | The user's machines | Collects development activity and sends it to the server; starts and stops the timer |

The server is the only component that touches the database. Everything else
is an HTTP client of it. See [ADR 005](decisions/005-separate-cli-and-server.md).

## How they communicate

```mermaid
flowchart TB
  subgraph personal["Personal machine (on the tailnet)"]
    browser["Browser"]
    cli["devlog CLI<br/>start · stop · status"]
    agent["AI agent<br/>MCP client"]
    collect["devlog collect<br/>scheduled"]
    sources[("Local repositories<br/>~/.claude · opencode")]
    sources -. reads .-> collect
  end

  subgraph droplet["DigitalOcean droplet · Docker Compose"]
    ts["tailscale container<br/>tailscale serve, HTTPS"]
    server["devlog server<br/>/ UI · /api · /mcp"]
    db[("SQLite<br/>Docker volume")]
    ts --> server --> db
  end

  subgraph company["Company machine (no Tailscale)"]
    push["git push"]
  end

  github["GitHub"]
  llm["LLM API<br/>optional"]
  proxy["Public reverse proxy<br/>other apps"]

  browser -- "session cookie" --> ts
  cli -- "bearer token" --> ts
  agent -- "bearer token" --> ts
  collect -- "bearer token" --> ts
  collect -. "optional source" .-> github
  server -. "optional polish" .-> llm
  push --> github
  proxy -. "no route" .- server
```

| From | To | Over | Authentication |
| --- | --- | --- | --- |
| Browser | `/` and `/api` | HTTPS on the tailnet | Session cookie |
| CLI | `/api` | HTTPS on the tailnet | Bearer token |
| `devlog collect` | `POST /api/activity` | HTTPS on the tailnet | Bearer token |
| AI agent | `/mcp` | HTTPS on the tailnet | Bearer token |
| `devlog collect` | GitHub API | HTTPS on the internet | GitHub token, optional |
| Server | LLM API | HTTPS on the internet | API key via env var, optional |

## Network boundary

The server has no published port. It shares the network of a Tailscale
container, which serves it over HTTPS on the tailnet only. The droplet's
public reverse proxy, which serves other applications, has no route to it.
See [ADR 002](decisions/002-private-access-over-tailscale.md) and
[ADR 006](decisions/006-docker-compose-deployment.md).

The company machine cannot join the tailnet, so it is not a client. Work
pushed from it reaches DevLog only if the GitHub source can read those
repositories, which company organizations often prevent. Time spent on it is
logged from the UI on another device.

## Data

SQLite holds projects (including hourly rates and repository mappings), tags,
time entries, collected activity, collector runs, and browser sessions. Time
entries are what the user curates and bills against; collected activity is the
evidence of what was developed and delivered. Both feed the dashboard and
activity reports, and collection never mutates a time entry. See
[ADR 003](decisions/003-sqlite-storage.md) and the [data model](data-model.md).

## Collection

`devlog collect` runs on a schedule on each machine where the user enables it.
It reads Git repositories, Claude Code transcripts, opencode sessions, and,
when a token allows, GitHub, and posts the result to the server. The server
merges activity by its source, so collecting the same commit from two places
stores it once. The server never collects by itself. See
[ADR 007](decisions/007-collection-on-devices.md).

## Optional LLM integration

Markdown activity reports and suggested time-entry descriptions work
deterministically with no external services. When an LLM API key is provided to
the server via environment variables, the user can request AI-synthesized
Markdown reports (in styles such as `concise`, `detailed`, `formal`, or
`impersonal`) and polished suggestion descriptions.

## Repository layout

```
apps/
  cli/      Go module: the devlog command and the collectors
  server/   Go module: API, MCP, SQLite, metrics/reports, serves the built web UI
  web/      Vite + React app
docs/
  decisions/  architecture decision records
  cli/        CLI reference
```

See [ADR 004](decisions/004-monorepo-with-apps.md).
