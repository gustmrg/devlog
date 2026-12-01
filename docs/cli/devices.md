# Configure collecting devices

In the web UI, open Devices > Add device, name the machine, and run the
command shown for its operating system on that machine. The command installs
the CLI and connects it with a single-use pairing code that expires after 30
minutes. If the CLI is already installed, run `devlog connect <server> <code>`.

On connection the CLI looks for Git repositories in the home folder, reads
the commit emails Git is configured with, and checks for Claude Code and
opencode. The server turns that into a starting configuration, and the device
collects every hour. Review it on the device's page: choose the sources,
repository folders, commit emails, and interval. Choose github only on a
machine that has the appropriate token.

The device's page also shows when it was last seen and the result of each
collector. Use "Scan for repositories again" after cloning new projects,
"Reconnect with a new code" after reinstalling a machine, and "Remove device"
to revoke a lost one. Collected activity is kept.

Devices without tailnet access can contribute through pushed activity visible
to the GitHub collector. Log time for those devices in the web UI.
