# CLI commands

| Command | Purpose |
| --- | --- |
| `devlog setup` | Configure the server URL, token, collection sources and local Git settings. |
| `devlog login <server-url>` | Verify the token from DEVLOG_TOKEN or stdin and save the connection. |
| `devlog collect` | Collect device activity and post each source/day to the server. |
| `devlog collect --dry-run` | Preview activity locally. |
| `devlog collect --date YYYY-MM-DD` | Recollect a specific day. Use --from and --to together for a range. |
| `devlog collect schedule --at 12:15,18:15` | Install weekday collection. Add --every-day to include weekends. |
| `devlog collect schedule show` / `remove` | Inspect or remove the schedule. |
| `devlog start` | Start the timer, optionally with --project (ID) and --description. |
| `devlog stop` / `status` | Stop the shared timer or read its state. |
| `devlog config list` / `get` / `set` | Inspect and change collector settings. |
| `devlog version` / `update` | Show the installed version or update a released binary. |

Collection supports `--sources`, `--json`, and a protected `--env-file`.
Scheduled collection catches up from the last successful window when the
device returns. Use the web interface for time entries, projects and reports.
