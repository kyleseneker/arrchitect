# Arrchitect

Configure and wire Sonarr, Radarr, Prowlarr, Jellyfin, Plex and other
self-hosted media apps as Kubernetes resources. Arrchitect doesn't deploy the
apps. It configures the ones you already run, however you deploy them, and
connects them to each other.

Arrchitect is alpha. The API is `v1alpha1` and can change in any minor release.
See [stability and support](stability.md) for details.

## Getting started

Install the chart in a namespace of its own:

```bash
helm install arrchitect oci://ghcr.io/kyleseneker/charts/arrchitect \
  --namespace arrchitect --create-namespace
```

The [README](https://github.com/kyleseneker/arrchitect#getting-started) has a
first resource to try and the
[supported versions](https://github.com/kyleseneker/arrchitect#supported-apps)
of each app. To start from the apps you already run, see
[Exporting an existing app](export.md).

## Documentation

| Page | What it covers |
| --- | --- |
| [Example stack](example-stack.md) | Deploying the apps and wiring them together |
| [User guide](guide.md) | How resources reconcile, connect apps and report status |
| [Running the operator](operations.md) | Health checks for Argo CD and Flux, troubleshooting, retries, alerts and tuning |
| [Exporting an existing app](export.md) | Generating resources from apps you already run |
| [Rebuilding apps](rebuilding.md) | Getting a rebuilt app configured again |
| [Sharing apps with other tools](other-tools.md) | Recyclarr, Configarr, Profilarr and Prowlarr |
| [API reference](api.md) | Every kind and field |
| [Stability and support](stability.md) | Versioning, and the app and Kubernetes versions supported |
