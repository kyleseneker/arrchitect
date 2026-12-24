<p align="center">
  <img src="docs/assets/logo.svg" height="160" alt="">
</p>

<h1 align="center">Arrchitect</h1>

<p align="center">The keystone of your arr stack</p>

<p align="center">
  <a href="https://github.com/kyleseneker/arrchitect/actions/workflows/ci.yml"><img src="https://github.com/kyleseneker/arrchitect/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/kyleseneker/arrchitect/releases"><img src="https://img.shields.io/github/v/release/kyleseneker/arrchitect" alt="Release"></a>
  <a href="https://artifacthub.io/packages/helm/arrchitect/arrchitect"><img src="https://img.shields.io/endpoint?url=https://artifacthub.io/badge/repository/arrchitect" alt="Artifact Hub"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/kyleseneker/arrchitect" alt="License"></a>
</p>

<p align="center">
  <a href="https://kyle.seneker.io/arrchitect/">Documentation</a> ·
  <a href="docs/quickstart.md">Quick Start</a> ·
  <a href="#supported-apps">Supported Apps</a> ·
  <a href="docs/api.md">API Reference</a>
</p>

<hr>

> **Status:** The API is `v1alpha1`. Minor releases can require manifest changes. Read the [upgrade guide](docs/lifecycle.md) before changing versions.

## Why Arrchitect?

Arrchitect is a Kubernetes operator that configures Sonarr, Radarr,
Prowlarr, Jellyfin, Plex and other self-hosted media apps through their
HTTP APIs. Keep deploying your apps with the charts or manifests you use
today. Put the settings you want Arrchitect to manage in Git.

- **Adopt an existing app.** Export its configuration and compare it with
  the live app before enabling writes.
- **Connect apps by name.** Store each address and credential once. When you
  rotate a Secret, Arrchitect updates the connections that use it.
- **Rebuild from the same manifests.** Refer to profiles, tags and libraries
  by name so the operator can look up their new IDs.

## Quick Start

With Helm, kubectl and an existing `media` namespace, install the operator
in its own namespace. This limits its access to app resources and Secrets
to `media`.

```bash
helm install arrchitect oci://ghcr.io/kyleseneker/charts/arrchitect \
  --namespace arrchitect --create-namespace --wait \
  --set watchNamespace=media
```

| I want to… | Start here |
| --- | --- |
| Try one setting without changing the app | [Compare a Sonarr root folder](docs/quickstart.md) |
| Move my existing configuration into Git | [Export an app and review the result](docs/export.md) |
| Set up a new stack | [Deploy and connect Sonarr, qBittorrent and Prowlarr](docs/example-stack.md) |
| Find a complete manifest for my app | [Apps and samples](docs/apps.md) |

## What It Looks Like

Here Sonarr uses qBittorrent for TV downloads. Both apps already run in
`media` and their credentials are in [Secrets](examples/secrets.yaml).
The example starts in Observe mode.

```yaml
apiVersion: arrchitect.dev/v1alpha1
kind: Sonarr
metadata:
  name: sonarr
  namespace: media
spec:
  connection:
    url: http://sonarr.media.svc.cluster.local:8989
    apiKeySecretRef:
      name: sonarr-credentials
      key: api-key
  reconcile:
    driftPolicy: Observe
---
apiVersion: arrchitect.dev/v1alpha1
kind: QBittorrent
metadata:
  name: qbittorrent
  namespace: media
spec:
  connection:
    url: http://qbittorrent.media.svc.cluster.local:8080
    usernameSecretRef:
      name: qbittorrent-credentials
      key: username
    passwordSecretRef:
      name: qbittorrent-credentials
      key: password
  reconcile:
    driftPolicy: Observe
---
apiVersion: arrchitect.dev/v1alpha1
kind: SonarrDownloadClient
metadata:
  name: sonarr-qbittorrent
  namespace: media
spec:
  sonarrRef:
    name: sonarr
  name: qBittorrent
  appRef:
    kind: QBittorrent
    name: qbittorrent
  category: tv
```

`sonarrRef` selects the Sonarr instance. `appRef` tells Arrchitect where
to get the download client's address and login. The download client follows
**Sonarr's** drift policy. To configure the connection, change Sonarr to
`Enforce` after [reviewing the differences](docs/guide.md#observe-mode).

## Features

Arrchitect checks each resource when it changes, when a referenced Secret
changes and every five minutes by default. It reports differences in
`Observe` mode and corrects them in `Enforce` mode. Check all resources
with `kubectl -n media get arrchitect`.

You can [opt into pruning](docs/guide.md#prune), use [health checks in
Argo CD and Flux](docs/gitops.md) and [monitor the operator with
Prometheus](docs/operations.md#alerting). CI tests real app containers
at both ends of each supported version range.

## Supported Apps

See [stability and support](docs/stability.md) for how the version ranges
move and which Kubernetes versions are tested.

| App | Resource | Supported versions |
| --- | --- | --- |
| Sonarr | `Sonarr`, `SonarrIndexer`, `SonarrDownloadClient` | 4.0.16 to 4.0.20 |
| Radarr | `Radarr`, `RadarrIndexer`, `RadarrDownloadClient` | 6.0.4 to 7.0.3 |
| Lidarr | `Lidarr`, `LidarrIndexer`, `LidarrDownloadClient` | 3.1.0 to 3.1.6 |
| Readarr | `Readarr`, `ReadarrIndexer`, `ReadarrDownloadClient` | 0.4.17 to 0.4.18 |
| Prowlarr | `Prowlarr` | 2.3.0 to 3.2.1 |
| FlareSolverr | `FlareSolverr` | 3.4.6 to 3.5.2 |
| Bazarr | `Bazarr` | 1.5.3 to 1.6.3 |
| qBittorrent | `QBittorrent` | 5.1.4 to 5.3.1 |
| SABnzbd | `Sabnzbd` | 4.5.5 to 5.2.0 |
| Jellyfin | `Jellyfin` | 10.11.5 to 12.4 |
| Plex | `Plex` | 1.42.2 to 1.43.6 |
| Seerr | `Seerr` | 3.5.0 to 3.5.2 |
| Maintainerr | `Maintainerr` | 3.30.0 to 3.34.0 |
| Tdarr | `Tdarr` | 3.00.00 to 3.14.00 |
| Autobrr | `Autobrr` | 1.71.0 to 1.94.0 |

## Other Tools

Keep one owner per setting. For example, let Prowlarr sync indexers and
Recyclarr manage quality profiles while Arrchitect configures download
clients, root folders and notifications. See [sharing apps with other
tools](docs/other-tools.md) for the settings each tool writes.

## Documentation

| Document | Description |
| --- | --- |
| [Quick Start](docs/quickstart.md) | Comparing one setting without changing the app |
| [Install with Helm](docs/install.md) | Namespaces, permissions and verifying a release |
| [Adopt an Existing App](docs/export.md) | Bringing an app's settings into Git |
| [Example Stack](docs/example-stack.md) | Deploying and connecting Sonarr, qBittorrent and Prowlarr |
| [Apps and Samples](docs/apps.md) | A manifest and credentials for every app |
| [Connect Apps](docs/connections.md) | Connecting apps by name, and testing the connection |
| [Reconciliation and Ownership](docs/guide.md) | Observe and Enforce modes, status, pruning and deletion |
| [Sharing Apps with Other Tools](docs/other-tools.md) | Which settings to leave to Recyclarr, Configarr, Profilarr or Prowlarr |
| [Troubleshooting and Monitoring](docs/operations.md) | Conditions, retries, metrics and alerts |
| [Argo CD and Flux](docs/gitops.md) | Sync order and health checks |
| [Upgrade or Uninstall](docs/lifecycle.md) | Migrations, rollback and finalizers |
| [Rebuilding Apps](docs/rebuilding.md) | What manifests can restore and what needs a backup |
| [API Reference](docs/api.md) | Resource types, fields, defaults and validation |
| [Stability and Support](docs/stability.md) | Supported app and Kubernetes versions, API changes and release policy |

There's a manifest for a [Jellyfin stack](examples/jellyfin-stack.yaml) and a
[Plex stack](examples/plex-stack.yaml) in [the examples](examples/), and
[one sample per kind](config/samples/).

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) and the
[code of conduct](CODE_OF_CONDUCT.md). Report security issues as described in
[SECURITY.md](SECURITY.md).

## License

[Apache 2.0](LICENSE)
