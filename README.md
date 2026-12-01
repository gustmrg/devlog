# DevLog

![Latest Release](https://img.shields.io/github/v/release/gustmrg/devlog)
![License](https://img.shields.io/license/gustmrg/devlog)

A self-hosted personal hub for developers to collect development activity,
track time by project and category, explore personal development metrics,
calculate billable earnings, and generate activity and timesheet reports.

> The v1 release candidate is ready for review. See the [upgrade notes](docs/releases/v1.0.0.md)
> and [deployment guide](docs/deployment.md).

## Apps

| App | What it is | Status |
| --- | --- | --- |
| [`apps/cli`](apps/cli/) | Command-line client and activity collector for your machines | v1 client |
| [`apps/server`](apps/server/) | Time-tracking API and SQLite storage, deployed with Docker | Implemented |
| [`apps/web`](apps/web/) | React web UI | Implemented |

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
