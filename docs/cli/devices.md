# Configure collecting devices

Run `devlog setup` on each machine that can reach the server on the tailnet.
Choose git, claude-code and opencode where you develop. Choose github on a
machine that has the appropriate token. Run `devlog collect --dry-run` to
inspect the result, then `devlog collect` and open Devices to check coverage.
Run `devlog collect schedule --at 12:15,18:15` for automatic collection.

Devices without tailnet access can contribute through pushed activity visible
to the GitHub collector. Log time for those devices in the web UI.
