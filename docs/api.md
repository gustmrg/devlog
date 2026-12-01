# API

Draft. The server's HTTP API, to be refined while phase 1 is built. Routes are
under `/api`, take and return JSON (except CSV and Markdown exports), and
report failures as:

```json
{ "error": { "code": "invalid_input", "message": "end must be after start" } }
```

Requests carry `Authorization: Bearer <token>`, or the session cookie from the
browser. Changes made with a cookie must come from the server's own origin.

| Route | Purpose | Phase |
| --- | --- | --- |
| `GET /status` | Server version, time zone, and optional LLM availability | 1 |
| `POST /session`, `DELETE /session` | Browser sign-in with the token, and sign-out | 1 |
| `GET /projects`, `POST /projects` | List and create projects (with optional hourly rate, currency, and repo mappings) | 1 |
| `PATCH /projects/{id}`, `DELETE /projects/{id}` | Edit, archive, or delete a project | 1 |
| `GET /tags`, `POST /tags` | List and create tags/categories | 1 |
| `PATCH /tags/{id}`, `DELETE /tags/{id}` | Edit or delete a tag | 1 |
| `GET /time-entries` | List by date range, project, ticket, tag, or `billable` | 1 |
| `POST /time-entries` | Create an entry (with project, tickets, tags, and `billable`) | 1 |
| `PATCH /time-entries/{id}`, `DELETE /time-entries/{id}` | Edit or delete an entry | 1 |
| `GET /timer`, `POST /timer/start`, `POST /timer/stop` | The running timer | 1 |
| `GET /activity` | Collected activity by date range, project, repo, source, kind, or ticket | 3 |
| `POST /activity` | Upsert a batch of activity with the device's collector runs | 3 |
| `GET /devices` | When each device last collected each source | 3 |
| `GET /dashboard` | Aggregated time, tag, delivery, and earnings metrics for a date range | 4 |
| `GET /reports/summary` | Totals for a range, grouped by project, client, ticket, tag, or day, including billable hours and earnings by currency | 4 |
| `GET /reports/export.csv` | Entries for a range as CSV with tags, billable flag, hourly rate, currency, and amount | 4 |
| `POST /reports/activity` | Generate a Markdown activity and delivery report for a date range (optional project/client filter and optional LLM synthesis with `ai` and `style`) | 4 |
| `GET /suggestions?date=` | Suggested time entries for a day | 5 |

Phase 1 sign-in uses a bearer token on `POST /api/session` and returns a
Secure, HttpOnly cookie. Cookie-authenticated writes require an HTTPS
`Origin` matching the request host. Successful create requests return the
record with HTTP 201. PATCH returns the updated record. DELETE returns 204.

Project writes accept `repos` as an array of repository names. Entry and timer
writes accept `tags` as tag IDs and `tickets` as ticket keys. PATCH replaces
only the supplied fields, including whole arrays. Entry list filters are
`from` and `to` (inclusive local dates), `project_id`, `ticket`, `tag`
(ID), and `billable` (true or false). Starting a timer takes a JSON object
with optional entry metadata. GET /timer returns null while idle.

The server returns its version in `X-Devlog-Version`. The CLI will send its version so it can
warn when they differ.

Deleting a project with any time entries returns HTTP 409 with error code
`project_has_entries`. Clients can offer to archive it using `PATCH`.

Date-range queries include timed entries that overlap the range. Dashboard
metrics, summaries, earnings calculations, and CSV exports allocate elapsed
time (and derived earnings) by local calendar day as described in the
[data model](data-model.md#time_entries).

## MCP

`/mcp` serves the Model Context Protocol over Streamable HTTP with the same
bearer token. Planned tools: `get_timesheet`, `get_activity`, `get_dashboard`,
`generate_activity_report`, `list_projects`, `list_tags`,
`suggest_time_entries`, `save_time_entry`, and `delete_time_entry`.
