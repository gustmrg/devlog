# ADR 009: Personal activity, time, metrics, and earnings hub

- Status: Accepted
- Date: 2026-11-30
- Scope: Product scope for v1, superseding [ADR 001](001-personal-time-tracker.md)
- Related: [features](../features.md), [data model](../data-model.md), [roadmap](../roadmap.md)

## Context

[ADR 001](001-personal-time-tracker.md) narrowed DevLog v1 to a minimal time
tracker where activity collection only existed to propose time entries, and
explicitly left out tags, hourly rates, analytics, and narrative activity
reports.

In practice, tracking hours is only half of the problem. Understanding how work
time is actually spent, seeing what was delivered across repositories and
projects, calculating how much is receivable from logged hours, and producing
clear activity reports for clients or managers all rely on the same underlying
data: curated time entries paired with collected development activity.

## Decision

DevLog v1 expands from a bare time tracker into a self-hosted personal hub for
one developer built around five core capabilities:

1. **Activity collector and feed:** `devlog collect` runs on the user's
   machines (`git`, `github`, `claude-code`, `opencode`) and sends activity to
   the server. Collected activity is browsable directly to inspect deliveries
   and effort across projects, and also feeds the dashboard, activity reports,
   and optional time-entry suggestions.
2. **Timer and time entries:** Clockify-style time tracking from the browser
   and CLI, with projects, ticket keys, **tags/categories** (such as `feature`,
   `bugfix`, `review`, `meeting`, `architecture`), and a `billable` flag.
3. **Development metrics dashboard:** An analytical view combining tracked time
   and collected activity to show where time goes, which projects and
   categories consume the most effort, what was delivered, and billable totals.
4. **Earnings calculation:** Optional hourly rate and currency per project,
   combined with each entry's `billable` flag, to calculate amounts receivable
   by period, project, and client (grouped by currency).
5. **Activity and timesheet reports:** Both structured timesheet exports (CSV
   with hours, tags, rates, and amounts) and Markdown activity/delivery reports
   combining time entries and collected activity, optionally synthesized by an
   LLM.

What remains out of scope for v1: multiple users or workspaces, approvals,
formal invoice issuance or payment-status tracking, historical effective-date
rate schedules, mobile apps, and public access outside the tailnet.

Compatibility with v0.7 data, configuration, and local-only commands is still
dropped in v1.0.0.

## Consequences

- Single-user architecture, SQLite storage, Docker + Tailscale deployment, and
  device-side collection ([ADR 002](002-private-access-over-tailscale.md) to
  [ADR 008](008-web-ui-served-by-server.md)) remain unchanged.
- Projects gain optional `hourly_rate_cents`, `currency`, and
  `billable_default`; time entries gain `billable` and many-to-many `tags`.
- Activity ingestion moves ahead of the dashboard and reporting phase in the
  [roadmap](../roadmap.md), because metrics and Markdown activity reports draw
  on both tracked hours and collected activity.
- Historical rate changes and invoice tracking can be added later without
  breaking the core schema, though changing a project's rate in v1 recalculates
  displayed amounts for that project's billable entries.
