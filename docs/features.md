# Features

The features planned for v1 ([ADR 009](decisions/009-personal-dev-hub.md)).
Each lists where it is available; the [roadmap](roadmap.md) says when it lands.

| # | Feature | Web | CLI | MCP | Status |
| --- | --- | --- | --- | --- | --- |
| F1 | [Activity collection and feed](#f1-activity-collection-and-feed) | yes | yes | read | CLI collection exists in v0.7. Server ingestion and feed are planned. |
| F2 | [Time entries](#f2-time-entries) | yes | no | yes | Planned |
| F3 | [Timer](#f3-timer) | yes | yes | no | Planned |
| F4 | [Projects and tags](#f4-projects-and-tags) | yes | no | read | Planned |
| F5 | [Dashboard and metrics](#f5-dashboard-and-metrics) | yes | no | read | Planned |
| F6 | [Earnings calculation](#f6-earnings-calculation) | yes | no | read | Planned |
| F7 | [Reports (CSV and Markdown)](#f7-reports-csv-and-markdown) | yes | no | read | Planned |
| F8 | [Suggestions](#f8-suggestions) | yes | no | yes | Planned |
| F9 | [Backup](#f9-backup) | no | no | no | Planned |

## F1. Activity collection and feed

`devlog collect` runs on the user's machines (manually or on a schedule) and
posts collected development activity to the server:

| Source | What it records |
| --- | --- |
| `git` | Commits, branch activity from the reflog, uncommitted and unpushed work |
| `claude-code` | Claude Code sessions: active intervals, repository, branch, title, prompt count |
| `opencode` | The same for opencode sessions |
| `github` | Pushed commits, pull requests, reviews, comments, created branches, when the token can read the repositories |

Collectors can inspect message structure to count prompts. DevLog stores
session titles and counts and never stores prompt or reply content.

Collected activity is a first-class record of what was built and delivered:

- **Activity feed:** Browse collected events by date range, project,
  repository, ticket, source, or kind to see where you worked and what you
  shipped.
- **Devices page:** Shows when each machine last collected each source, so a
  quiet day can be told apart from a machine that did not collect.
- **Downstream consumers:** Collected activity feeds the
  [dashboard](#f5-dashboard-and-metrics),
  [Markdown activity reports](#f7-reports-csv-and-markdown), and optional
  [time-entry suggestions](#f8-suggestions). Collection never modifies curated
  time entries.

## F2. Time entries

Create, edit, and delete the time spent on work. An entry has:

- an optional **project** (entries without a project are allowed and show up as
  unassigned),
- a **description**,
- zero or more **ticket keys** (such as `PROJ-236`),
- zero or more **tags/categories** (such as `feature`, `bugfix`, `review`,
  `meeting`, `architecture`),
- a **`billable`** flag (defaults from the project's `billable_default` when
  created, editable per entry),
- either a **start and end time** or **duration only** ("2h30 on Tuesday").

## F3. Timer

Start a timer with a project, description, tickets, tags, and `billable` flag,
and stop it to turn it into a time entry. One timer runs at a time; starting
another stops the current one. The timer lives on the server, so it can be
started in the browser and stopped from the terminal (and vice versa).

## F4. Projects and tags

### Projects

A project has a name, an optional client, a color, an optional estimate in
hours, an optional **hourly rate** and **currency** (ISO 4217 code such as
`BRL` or `USD`), a `billable_default` flag, and the repositories whose
collected activity maps to it.

Archived projects keep their time entries and history but leave the pickers.
Only projects with no time entries can be deleted. Archive a project with
recorded time to keep its history.

### Tags

Tags categorize where time goes across projects (for example `feature`,
`bugfix`, `review`, `meeting`, `architecture`). Each tag has a unique name and
a color. Deleting a tag removes it from existing time entries without deleting
the entries themselves.

## F5. Dashboard and metrics

An analytical view for any date range (this week, this month, or custom) that
combines **tracked time** and **collected activity** to answer four questions:

- **Where you act most:** Hours logged and deliveries (commits, pull requests,
  reviews, agent sessions) grouped by project and client.
- **What takes the most time:** Hours breakdown by tag/category and daily or
  weekly trends compared with a configurable daily target.
- **What you delivered:** Counts and highlights of shipped work — pull requests
  opened or merged, commits authored, reviews completed, tickets touched, and
  coding-agent sessions.
- **Billable overview:** Billable vs. non-billable hours and total amount
  receivable grouped by currency.

## F6. Earnings calculation

Calculates the amount receivable from logged hours:

- Each project can define an `hourly_rate_cents` and `currency`.
- Billable time entries belonging to a project with an hourly rate contribute
  `round(minutes * hourly_rate_cents / 60)` to that project's currency total.
- Non-billable entries, unassigned entries, and entries on projects without a
  rate contribute zero.
- When projects use different currencies, totals are always kept separate by
  currency rather than converted.
- Timed entries crossing local midnight apportion both hours and earnings
  across the calendar days they overlap.

## F7. Reports (CSV and Markdown)

### Timesheet summary and CSV export

Totals for a date range, grouped by project, client, ticket, tag, or day,
showing total hours, billable hours, and amount receivable per currency. The
week view compares each day against a configurable daily target, and the
project view shows hours spent against the estimate.

Intervals count toward each calendar day they overlap in the server's time
zone. A timer from Sunday 23:50 to Monday 00:20 contributes 10 minutes to
Sunday and 20 to Monday in the Day view, dashboard, reports, and daily CSV
rows.

CSV columns: `date, project, client, tickets, tags, description, start, end,
hours, billable, hourly_rate, currency, amount`.

### Activity and delivery report (Markdown)

Generates a structured Markdown report for a date range (optionally filtered by
project or client) that combines **curated time entries** and **collected
development activity** (commits, pull requests, reviews, tickets, and sessions)
into a readable summary ready to copy or download.

- Deterministic Markdown output works without any external API.
- Optional LLM synthesis rewrites or polishes the report using configurable
  styles (`concise`, `detailed`, `formal`, `impersonal`), when an LLM provider
  is configured on the server.

## F8. Suggestions

The Day page can propose time entries built from the day's collected activity:

1. Take the activity as points (commits, pull requests, reviews) and intervals
   (session spans, branch activity).
2. Merge them into blocks while the gap between neighbours is at most the idle
   gap (default 30 minutes). A lone point becomes a block of the minimum length
   (default 15 minutes) ending at that point.
3. Split a block where the project changes.
4. Remove the intervals already covered by time entries.
5. Round to the rounding step (default 15 minutes).
6. Propose the project (from the repository), the most frequent ticket, default
   `billable` from the project, and a description from commit messages and pull
   request titles, optionally rewritten by an LLM.

Suggestions are computed on request and never stored. Nothing becomes a time
entry until the user accepts or edits it. Meetings and reading leave no trace,
so the Day page also shows the gaps without evidence.

## F9. Backup

The server writes a consistent copy of the database (`VACUUM INTO`) on a
schedule, to a folder that can be copied off the host.

## Out of scope

Multiple users or workspaces, approvals, formal invoice issuance or payment
tracking, historical rate effective-date schedules, mobile apps, and access
from outside the tailnet. See [ADR 009](decisions/009-personal-dev-hub.md).
