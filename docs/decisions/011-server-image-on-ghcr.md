# ADR 011: The server image is published to the GitHub Container Registry

- Status: Accepted
- Date: 2026-12-01
- Scope: Where the release workflow publishes the server image
- Related: [ADR 006](006-docker-compose-deployment.md),
  [deployment](../deployment.md)

## Context

[ADR 006](006-docker-compose-deployment.md) publishes the server image to
Docker Hub. The release workflow needed a Docker Hub account and two
repository secrets that were never configured, so the server job failed for
v1.0.0 and v1.1.0 and no image was published. The CLI archives already live
in GitHub Releases on the same repository.

## Decision

The release workflow publishes the server image to
`ghcr.io/gustmrg/devlog-server`, authenticated with the workflow's
`GITHUB_TOKEN`. A tag push publishes the tag and moves `latest`. The workflow
can also be run manually with an existing tag to publish that tag's image
again without moving `latest`. The rest of ADR 006 is unchanged.

## Consequences

- Releasing needs no external account or stored secret.
- The image and the CLI archives are published from the same repository and
  share its permissions.
- The package must be public, or the droplet must log in to `ghcr.io` before
  pulling. Its visibility is set once in the package settings after the
  first publish.
- Docker Hub never held a released image, so no deployment has to move.
