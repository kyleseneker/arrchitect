# Example Stack

This example builds a small stack in `media`. Sonarr sends TV downloads to
qBittorrent. Prowlarr syncs its indexers to Sonarr. Arrchitect configures
these connections once the three apps are running.

Already have the apps? Keep your deployments and Secrets. Adapt the
[connection manifests](#wiring-them-up) to your Service names or
[export the existing settings](export.md) first.

## Prepare storage

For a fresh stack, [install Arrchitect](install.md) and prepare these
prerequisites before applying the example.

- A `media` namespace and a default StorageClass for three 5 GiB
  configuration volumes.
- An existing PersistentVolumeClaim named `data` in `media` that Sonarr and
  qBittorrent can mount at the same time. Use `ReadWriteMany` storage if
  the pods can run on different nodes.
- Directories `media/tv` and `torrents/tv` on that claim, writable by
  UID and GID 1000. Adjust `PUID` and `PGID` in the workloads if needed.

Both apps mount the same filesystem at `/data`. They can agree on a path
without a [remote path mapping](rebuilding.md#remote-download-paths) and
use hardlinks for imports when the filesystem supports them.

## API keys

For **new** instances, create a random API key for each app. The same
Secret supplies the app's environment variable and Arrchitect's
`apiKeySecretRef`. Use Bash with OpenSSL.

```bash
for app in sonarr prowlarr; do
  openssl rand -hex 16 | tr -d '\n' |
    kubectl -n media create secret generic "$app-credentials" \
      --from-file=api-key=/dev/stdin
done
```

Sonarr reads `SONARR__AUTH__APIKEY` and Prowlarr reads `PROWLARR__AUTH__APIKEY`
at startup. Restart the affected app after rotating its Secret. Configure
the web UI login separately. Keep these Services private.

## Deploying the apps

Save [stack-apps.yaml](https://github.com/kyleseneker/arrchitect/blob/main/examples/stack-apps.yaml)
locally and review the images, storage and user IDs. This file contains
plain Kubernetes workloads, Services and configuration claims. Each
Deployment uses `Recreate` to avoid two pods opening one database during
an update. Applying this file to an existing stack could replace its settings.

```bash
kubectl apply -f stack-apps.yaml
for app in sonarr prowlarr qbittorrent; do
  kubectl -n media rollout status deployment/"$app" --timeout=5m
done
```

On first startup qBittorrent logs a temporary Web UI password. Read it in
a private terminal and forward the Web UI on its own port.

```bash
kubectl -n media logs deployment/qbittorrent
kubectl -n media port-forward svc/qbittorrent 8080:8080
```

Open `http://localhost:8080`, sign in as `admin` and set a permanent
password under **Tools → Options → Web UI**. Stop the port-forward with
Ctrl+C. Give Arrchitect the new login.

```bash
(
  set +x
  read -r -s -p 'qBittorrent password: ' password || exit 1
  printf '\n'
  [[ -n "$password" ]] || exit 1
  printf '%s' "$password" | kubectl -n media create secret generic qbittorrent-credentials \
    --from-literal=username=admin --from-file=password=/dev/stdin
)
```

## Using a chart

If a Helm chart already deploys an app, set the API key variable from
its Secret and use the actual Service name in the resources below.
Jellyfin, Plex and Seerr publish
[jellyfin-helm](https://github.com/jellyfin/jellyfin-helm),
[plex-media-server](https://github.com/plexinc/pms-docker/tree/HEAD/charts/plex-media-server)
and [seerr-chart](https://github.com/seerr-team/seerr/tree/HEAD/charts/seerr-chart).
You can also use a generic chart like
[app-template](https://bjw-s-labs.github.io/helm-charts/docs/app-template/).

## Wiring them up

Save these four resources as `media-config.yaml`. This example **enforces**
the settings. For a preview, set `spec.reconcile.driftPolicy: Observe` on
each of the three app resources. The download client follows Sonarr's
policy.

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
  rootFolders:
    - path: /data/media/tv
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
  categories:
    - name: tv
      savePath: /data/torrents/tv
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
  deletionPolicy: Orphan
  appRef:
    kind: QBittorrent
    name: qbittorrent
  category: tv
---
apiVersion: arrchitect.dev/v1alpha1
kind: Prowlarr
metadata:
  name: prowlarr
  namespace: media
spec:
  connection:
    url: http://prowlarr.media.svc.cluster.local:9696
    apiKeySecretRef:
      name: prowlarr-credentials
      key: api-key
  applications:
    - name: Sonarr
      appRef:
        kind: Sonarr
        name: sonarr
      syncLevel: fullSync
```

## Verify the connections

```bash
kubectl apply -f media-config.yaml
kubectl wait --for=condition=Ready --timeout=3m -f media-config.yaml
kubectl -n media get arrchitect
```

In Enforce mode, expect `Synced` on all four resources. Check the settings
in the apps as well.

| App | Where to look | Expected result |
| --- | --- | --- |
| qBittorrent | Categories | `tv` saves to `/data/torrents/tv`. |
| Sonarr | Settings → Media Management | The root folder is `/data/media/tv`. |
| Sonarr | Settings → Download Clients | qBittorrent uses category `tv` and passes the connection test. |
| Prowlarr | Settings → Apps | Sonarr passes the connection test with full sync enabled. |

This creates the Prowlarr connection. Add the indexers you use in
Prowlarr and [let it sync them](other-tools.md#prowlarr). If a connection
fails, [describe the failing resource](operations.md#troubleshooting) and
check network access from the source app as well as the operator.

For a larger setup, see the
[Jellyfin stack](https://github.com/kyleseneker/arrchitect/blob/main/examples/jellyfin-stack.yaml)
or [Plex and Seerr stack](https://github.com/kyleseneker/arrchitect/blob/main/examples/plex-stack.yaml).
These examples also configure naming, notifications and library paths.
Review those settings before applying them.

## Other apps

Use the following sources to populate your [Secrets](connections.md#credentials).

| App | Known at deploy time | Otherwise |
| --- | --- | --- |
| Sonarr, Radarr, Lidarr, Readarr, Prowlarr | `<APP>__AUTH__APIKEY` | |
| Seerr | `API_KEY` | |
| Tdarr | [`seededApiKey`](https://docs.tdarr.io/docs/other/authentication), starting with `tapi_` | |
| Jellyfin | The admin user, which the operator creates when it runs the setup wizard | An API key, created in the dashboard |
| Bazarr | | The key under Settings, General, Security |
| SABnzbd | | The key under Config, General |
| Autobrr | | A key created under Settings, API keys. From 1.91 it needs `config:read` and write access to `downloaders`, `indexers`, `irc`, `feeds`, `filters`, `notifications`, `lists` and `proxies`. Export needs only read access, and leaves out what the key can't read |
| qBittorrent | | The password you set after first start |
| Plex | | The token Plex stores after `PLEX_CLAIM`. See [finding a token](https://support.plex.tv/articles/204059436-finding-an-authentication-token-x-plex-token/) |
| FlareSolverr, Maintainerr | No key needed | |
