# DevLog web

The browser UI for tracking time and running the timer, browsing
collected activity, managing projects, rates, and tags, inspecting the
development metrics dashboard, calculating billable earnings, and generating
timesheet and Markdown activity reports. Built with Vite, React, TypeScript,
Zod, and shadcn/ui, and served by the [DevLog server](../server/) from the same
origin as the API.

- [Features](../../docs/features.md)
- [Architecture](../../docs/architecture.md)
- [Web UI decision](../../docs/decisions/008-web-ui-served-by-server.md)

Run `npm ci` and `npm run build` from this directory. Set DEVLOG_WEB to
the absolute dist directory when running the server outside Docker.
