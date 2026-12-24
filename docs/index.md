# Arrchitect

Arrchitect is a Kubernetes operator that configures self-hosted media apps
through their HTTP APIs. Deploy the apps with your existing charts or
manifests. Declare the settings you want to manage in Kubernetes, then
compare them with the live apps or let Arrchitect apply them.

## Getting Started

| Task | Guide |
|------|-------|
| Try one setting without changing Sonarr | [Quick Start](quickstart.md) |
| Install the operator and choose which namespaces it watches | [Install with Helm](install.md) |
| Bring an existing app's settings into Git | [Adopt an Existing App](export.md) |
| Deploy and connect Sonarr, qBittorrent and Prowlarr | [Example Stack](example-stack.md) |
| Find a manifest and credentials for any of the 15 apps | [Apps and Samples](apps.md) |

## How Apps Connect

In the [example stack](example-stack.md), Arrchitect reads resources and
Secrets in the `media` namespace. It configures each app through its API.
The apps then communicate directly.

```mermaid
flowchart LR
    Resources["Resources and Secrets"] -->|read by| Operator["Arrchitect"]
    Operator -->|configures| Prowlarr
    Operator -->|configures| Sonarr
    Operator -->|configures| qBittorrent
    Prowlarr -->|syncs indexers| Sonarr
    Sonarr -->|sends downloads| qBittorrent
```

For example, a `SonarrDownloadClient` resource connects two apps by name.
`sonarrRef` selects the Sonarr instance to configure. `appRef` points to
the qBittorrent resource that supplies the address and login.
[Connect Apps](connections.md) shows the manifest and how to test the
connection.

## Documentation

| Topic | What You'll Find |
|-------|------------------|
| [Reconciliation and Ownership](guide.md) | Observe and Enforce modes, status, pruning and deletion |
| [Sharing Apps with Other Tools](other-tools.md) | Which settings to leave to Recyclarr, Configarr, Profilarr or Prowlarr |
| [Troubleshooting and Monitoring](operations.md) | Conditions, retries, metrics and alerts |
| [Argo CD and Flux](gitops.md) | Sync order and health checks |
| [Upgrade or Uninstall](lifecycle.md) | Migrations, rollback and finalizers |
| [Rebuilding Apps](rebuilding.md) | What manifests can restore and what needs a backup |
| [API Reference](api.md#resource-types) | Resource types, fields, defaults and validation |
| [Stability and Support](stability.md) | Supported app and Kubernetes versions, API changes and release policy |

These docs follow [main](https://github.com/kyleseneker/arrchitect).
The `arrchitect.dev/v1alpha1` API can change in a minor release. Check the
[release notes](https://github.com/kyleseneker/arrchitect/releases)
for your installed version.
