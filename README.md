# DevLog

![Latest Release](https://img.shields.io/github/v/release/gustmrg/devlog)
![License](https://img.shields.io/license/gustmrg/devlog)

A self-hosted personal hub for developers to collect development activity,
track time by project and category, explore personal development metrics,
calculate billable earnings, and generate activity and timesheet reports.

> DevLog is moving from a command-line activity log (v0.7) to the v1
> architecture described in the [docs](docs/). Only the CLI is released today;
> see the [roadmap](docs/roadmap.md).

## Apps

| App | What it is | Status |
| --- | --- | --- |
| [`apps/cli`](apps/cli/) | Command-line client and activity collector for your machines | Released (v0.7) |
| [`apps/server`](apps/server/) | Time-tracking API and SQLite storage, deployed with Docker | Core implemented |
| [`apps/web`](apps/web/) | React web UI | Planned |

## Documentation

- [Architecture](docs/architecture.md)
- [Features](docs/features.md)
- [Data model](docs/data-model.md)
- [API](docs/api.md)
- [Roadmap](docs/roadmap.md)
- [Architecture decisions](docs/decisions/)
- [CLI reference](docs/cli/commands.md)

## License

[MIT](LICENSE)
