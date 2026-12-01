# Roadmap

Each phase is one or more pull requests that leave `main` working. Phases 1 and
2 build the server core and daily time-tracking UI beside the current CLI. In
phase 3 the CLI sends locally collected activity to the server, unlocks the
Activity feed, and retires the v0.7 store. Phase 4 builds the development
metrics dashboard, earnings calculation, and CSV/Markdown reports on top of
both tracked time and collected activity. v1.0.0 breaks compatibility with v0.7
([ADR 009](decisions/009-personal-dev-hub.md)).

| Phase | Delivers | Status |
| --- | --- | --- |
| 0. Repository layout and specs | `apps/` folders, architecture, specs, decisions | Complete |
| 1. Server core | Core time-tracking API (projects, rates, tags, entries, timer) packaged for Docker | Complete |
| 2. Web UI core | Daily time tracking, timer, projects, rates, and tags from the browser | Implemented; deployment pending |
| 3. Activity collection and feed | CLI sends activity to the server; Activity and Devices pages; `/mcp`; v0.7 store removed | Implemented |
| 4. Dashboard, earnings, and reports | Dev metrics dashboard, receivable totals, week view, CSV export, and Markdown activity reports | Implemented |
| 5. Suggestions | Proposed time entries on the Day page | Implemented |
| 6. Release | v1.0.0 | Prepared; tag after merge |

## 0. Repository layout and specs

- Move the CLI into `apps/cli`; adapt CI and GoReleaser.
- Document the v1 architecture, features, data model, API, roadmap, and
  decision records.

## 1. Server core

- `apps/server` Go module with `net/http`, SQLite (`modernc.org/sqlite`), and
  embedded migrations.
- Token authentication and browser sessions.
- Endpoints for projects (including hourly rate, currency, `billable_default`,
  and repository mappings), tags, time entries (with tickets, tags, and
  `billable`), and the timer.
- Dockerfile and a Compose file with the Tailscale container; the image is
  published to the GitHub Container Registry on release.
- Scheduled database backup (`VACUUM INTO`).
- CI job for the server.

## 2. Web UI core

- `apps/web` with Vite, React, TypeScript, Zod, shadcn/ui, and React Router.
- The server image builds the UI and serves it from the same origin.
- Sign-in, Day page with the timer and manual entry form (project, tickets,
  tags, billable), Projects page (rates, currency, repo mappings, archive), and
  Tags management.
- Deploy on the server host. From here DevLog is usable every day for time
  tracking.
- CI job for the web app.

## 3. Activity collection and feed

- Activity tables and `POST /api/activity` / `GET /api/activity` with the v0.7
  merge rules.
- `devlog login`; `devlog collect` posts to the server and catches up from the
  last covered time instead of only today.
- `devlog start`, `stop`, and `status`.
- Activity feed page (filter by date range, project, repo, source, kind, or
  ticket) and Devices status page in the web UI.
- MCP moves to the server's `/mcp`.
- One-time `devlog import` of v0.7 data, if it is worth keeping.
- Remove the v0.7 local JSON store, Git synchronization, local-only summary
  storage, and retired commands.

## 4. Dashboard, earnings, and reports

- `GET /api/dashboard` and the **Dashboard** page: where you act most (hours
  and deliveries by project/client), what takes the most time (breakdown by
  tag/category and daily/weekly trend vs. target), what you delivered (commits,
  PRs, reviews, tickets, agent sessions), and billable/receivable overview by
  currency.
- Week grid against the configurable daily target.
- Reports page grouped by project, client, ticket, tag, or day, with project
  hours vs. estimate and receivable totals by currency.
- Timesheet CSV export (`GET /api/reports/export.csv`) with tags, billable
  flag, hourly rate, currency, and calculated amount.
- Markdown activity and delivery report generator (`POST /api/reports/activity`)
  combining tracked time and collected activity, deterministic by default with
  optional LLM synthesis (`concise`, `detailed`, `formal`, `impersonal`).

## 5. Suggestions

- Collectors record the active intervals of sessions instead of only the first
  and last time of the day.
- The suggestion algorithm ([F8](features.md#f8-suggestions)) and
  `GET /api/suggestions`.
- Accept and adjust suggestions on the Day page; MCP tools to suggest and save
  time entries.
- Optional LLM-written descriptions.

This phase is a heuristic to tune against real days, so it carries the most
risk.

## 6. Release

- `devlog setup` for the new configuration (server URL, token, sources).
- Deployment guide for the server host (including optional LLM env vars).
- Release notes and v1.0.0.

## Later

Considered and left out of v1: formal invoice issuance and payment-status
tracking, historical rate effective-date schedules, time entry/project/report
commands in the CLI (the web UI covers them), access from outside the tailnet
with password sign-in, and per-device tokens.
