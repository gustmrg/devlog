# CLI commands

| Command | Purpose |
| --- | --- |
| `devlog connect <server> <code>` | Connect this device with a pairing code from DevLog > Devices > Add device, report its repositories, and install hourly collection. |
| `devlog setup` | Ask for the server address and the pairing code, then connect. |
| `devlog collect` | Collect with the device's configuration from the server and post each source/day. |
| `devlog collect --dry-run` | Preview activity locally. |
| `devlog collect --date YYYY-MM-DD` | Recollect a specific day. Use --from and --to together for a range. |
| `devlog collect schedule` | Install the hourly collection job again. Each run waits for the interval set in the web UI. |
| `devlog collect schedule show` / `remove` | Inspect or remove the schedule. |
| `devlog start` | Start the timer, optionally with --project (ID) and --description. |
| `devlog stop` / `status` | Stop the shared timer or read its state. |
| `devlog config list` / `get` / `set` | Inspect and change settings that belong to this machine. |
| `devlog version` / `update` | Show the installed version or update a released binary. |

Collection supports `--sources`, `--json`, and a protected `--env-file`.
Scheduled collection catches up from the last successful window when the
device returns. Use the web interface for devices, time entries, projects and
reports.
