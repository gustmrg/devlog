# Data model

Draft. The server's SQLite schema, to be refined while phase 1 is built. Times
are stored in UTC; a day is a calendar day in the server's configured time
zone.

```mermaid
erDiagram
  projects ||--o{ project_repos : "maps"
  projects ||--o{ time_entries : "has"
  time_entries ||--o{ time_entry_tickets : "has"
  time_entries ||--o{ time_entry_tags : "tagged"
  tags ||--o{ time_entry_tags : "applied to"
  activity ||--o{ activity_tickets : "has"
```

## projects

| Column | Type | Notes |
| --- | --- | --- |
| `id` | text | UUID |
| `name` | text | Unique |
| `client` | text | Free text, optional |
| `color` | text | Hex color |
| `estimate_minutes` | integer | Optional |
| `hourly_rate_cents` | integer | Optional; minor currency units (e.g. `15000` = `150.00`) |
| `currency` | text | Optional ISO 4217 code (e.g. `USD`, `EUR`); required when `hourly_rate_cents` is set |
| `billable_default` | integer | Boolean (`0` or `1`); defaults to `1` when `hourly_rate_cents` is set, `0` otherwise |
| `archived_at` | text | Null while active |
| `created_at`, `updated_at` | text | RFC 3339 |

Time entries reference projects with a foreign key that restricts deletion
while any entry, including a running timer, references the project.

## project_repos

Maps a collected repository (`owner/repo`, or a directory name without a
remote) to a project, so collected activity, dashboard metrics, activity
reports, and suggestions resolve to the right project.

| Column | Type |
| --- | --- |
| `project_id` | text |
| `repo` | text, unique |

## tags

Categories used to classify where time goes across projects (e.g. `feature`,
`bugfix`, `review`, `meeting`, `architecture`).

| Column | Type | Notes |
| --- | --- | --- |
| `id` | text | UUID |
| `name` | text | Unique (case-insensitive) |
| `color` | text | Hex color |
| `created_at`, `updated_at` | text | RFC 3339 |

## time_entries

| Column | Type | Notes |
| --- | --- | --- |
| `id` | text | UUID |
| `project_id` | text | Optional |
| `description` | text | |
| `day` | text | `YYYY-MM-DD` |
| `start_at` | text | Optional |
| `end_at` | text | Optional |
| `minutes` | integer | Optional |
| `billable` | integer | Boolean (`0` or `1`); defaults to the project's `billable_default` on creation if omitted |
| `created_at`, `updated_at` | text | RFC 3339 |

An entry takes one of three shapes:

| Shape | `start_at` | `end_at` | `minutes` |
| --- | --- | --- | --- |
| Interval | set | set | derived from the interval |
| Duration only | null | null | set |
| Running timer | set | null | null |

A partial unique index on the running shape allows one timer at a time.

For a timed entry, `day` identifies the local start date. Keep one row for
the whole interval. Day views, dashboard metrics, reports, earnings
calculations, and CSV exports apportion elapsed time at local midnight and
include intervals that started before the requested range if they overlap it.
Duration-only entries belong wholly to their specified day.

Earnings for a billable entry are derived on read from its apportioned minutes
and its project's `hourly_rate_cents` (`round(minutes * hourly_rate_cents /
60)`), grouped by the project's `currency`.

## time_entry_tickets

Ticket keys such as `PROJ-236`. They play the role of tasks; there is no task
table.

| Column | Type |
| --- | --- |
| `entry_id` | text |
| `ticket` | text |

## time_entry_tags

Many-to-many link between `time_entries` and `tags`. Both foreign keys use
`ON DELETE CASCADE`, so deleting a tag cleanly unlinks it without removing
time entries.

| Column | Type |
| --- | --- |
| `entry_id` | text |
| `tag_id` | text |

## activity

Collected development activity, one row per source (such as `commit:<sha>` or
`claude-code:session:<id>:<day>`). It carries the fields the CLI collects
today: kind, collector, occurred and ended times, repository, branch, device,
URL, SHA, number, action, directory, change counts, item count, and, from
phase 5, the active intervals of a session as JSON. `activity_tickets` holds
its ticket keys.

Activity feeds the Activity view, Dashboard metrics, Markdown activity
reports, and time-entry suggestions. A later collection of the same source
merges into the stored row: snapshot kinds (sessions, branch activity,
comments) replace it, other kinds only fill missing fields.

## collector_runs

Per device and collector: the last run, the last success, the window it
covered, the number of entries, and the skip reason or error.

## sessions

Browser sessions: a hash of the session ID and its expiry.

Deletes are hard deletes; nothing is synchronized, so no tombstones are
needed.
