# Connect Apps

Use an `appRef` when two apps share a Kubernetes namespace and you want to
maintain the target's address and credentials in one place. Arrchitect reads
the referenced resource's `spec.connection` and resolves the Secrets it
names. It writes the connection into the **source app** through that app's API.

## Add a Download Client

Suppose you have a [Sonarr resource](quickstart.md) named `sonarr` in
`media`. qBittorrent is already running. Its Web UI login is stored in
`qbittorrent-credentials` under `username` and `password`.

Save this as `download-client.yaml`. If you already have a `QBittorrent`
resource, use its name in `appRef` and keep only the second document.

```yaml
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
  deletionPolicy: Orphan
```

| Field on `SonarrDownloadClient` | What it identifies |
| --- | --- |
| `metadata.name` | The Kubernetes resource you inspect with kubectl |
| `spec.sonarrRef.name` | The Sonarr resource that controls the connection and drift policy |
| `spec.name` | The download client in Sonarr's UI. Match an existing name exactly to adopt it. |
| `spec.appRef.name` | The Kubernetes resource that supplies the qBittorrent address and credentials |

To preview the change, put **Sonarr** in [Observe mode](guide.md#observe-mode)
first. Putting only qBittorrent in Observe leaves Sonarr free to write.

```bash
kubectl apply -f download-client.yaml
kubectl -n media describe sonarrdownloadclient/sonarr-qbittorrent
```

Once you've reviewed the result, set Sonarr to `Enforce`. Check for
`Ready=True` with reason `Synced` on the download client and use **Test**
under **Settings → Download Clients** in Sonarr. If the test fails, verify
that Sonarr can reach the address in the qBittorrent resource.

## Let Prowlarr Sync Indexers

This resource gives Prowlarr a connection to the same Sonarr instance.
Prowlarr manages the indexers it syncs. Leave them out of your
[SonarrIndexer resources](other-tools.md#prowlarr).

```yaml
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
```

## Supported Connections

Use either `appRef` or the connection fields in the last column. Use
explicit fields if the app needs a different address from the one the
operator uses. You can still set unrelated fields, such as a notification's
`updateLibrary` option. Supplying a connection field both ways fails
admission or, for notification provider fields, reports `InvalidConfig`.

| Connection | `appRef` kinds | In place of |
| --- | --- | --- |
| Prowlarr `applications` | `Sonarr`, `Radarr`, `Lidarr`, `Readarr` | `implementation`, `baseUrl`, `apiKeySecretRef` |
| Prowlarr `downloadClients` | `QBittorrent`, `Sabnzbd` | `implementation`, `protocol`, `host`, `port`, `useSsl`, `urlBase` and the credentials |
| Seerr `sonarr`, `radarr` | `Sonarr` in `sonarr`, `Radarr` in `radarr` | `host`, `port`, `useSsl`, `baseUrl`, `apiKeySecretRef` |
| Seerr `jellyfinAuth` | `Jellyfin` | the address and the admin user |
| Seerr `plexAuth` | `Plex` | the address and the token |
| Bazarr `sonarr`, `radarr` | `Sonarr`, `Radarr` | `host`, `port`, `ssl`, `baseUrl`, `apiKeySecretRef` |
| Bazarr `jellyfin` | `Jellyfin` | `url`, `apiKeySecretRef` |
| Maintainerr `sonarr`, `radarr` | `Sonarr` in `sonarr`, `Radarr` in `radarr` | `url`, `apiKeySecretRef` |
| Maintainerr `seerr` | `Seerr` | `url`, `apiKeySecretRef` |
| Maintainerr `mediaServer.plex` | `Plex` | `host`, `port`, `ssl`, `tokenSecretRef` |
| Maintainerr `mediaServer.jellyfin` | `Jellyfin` | `url`, `apiKeySecretRef` |
| Sonarr, Radarr, Lidarr and Readarr download clients | `QBittorrent`, `Sabnzbd` | `implementation`, `protocol`, `host`, `port`, `useSsl`, `urlBase` and the credentials |
| Autobrr `downloadClients` | `QBittorrent`, `Sabnzbd`, `Sonarr`, `Radarr`, `Lidarr`, `Readarr` | `type`, `host`, `port`, `tls` and the credentials |
| Sonarr, Radarr and Lidarr `notifications` | `Jellyfin`, `Plex` | `implementation`, `configContract` and the `host`, `port`, `useSsl`, `urlBase` and `apiKey` or `authToken` fields |
| Readarr `notifications` | `Plex` | `implementation`, `configContract`, `host`, `port`, `useSsl`, `urlBase` and `authToken` |

For Prowlarr applications, `prowlarrUrl` defaults to the Prowlarr resource's
URL. Verify that the target app can reach that address.

Jellyfin connections from Bazarr, Maintainerr and PVR notifications need
`connection.apiKeySecretRef` on the Jellyfin resource. Maintainerr also
needs that field on the Seerr resource when connecting to Seerr.
Seerr's own `jellyfinAuth` uses the Jellyfin admin login.

## Resolve a Missing Connection

1. Check that the source and target resources share a namespace and that
   [both controllers are enabled](install.md#choose-namespaces-and-controllers).
2. Check the target's kind, resource name, URL and Secret keys. The operator
   reads the connection from the resource. It doesn't copy credentials into
   the referring manifest.
3. Read the source resource's conditions. `ReferenceNotFound` means the
   resource is missing. `InvalidConfig` can mean a disabled controller, an
   unusable URL or a missing credential reference in the target's spec.
   `SecretNotFound` names a missing Secret or key.

The operator holds back affected writes and pruning. Other sections can
still sync. A standalone download client or a Seerr resource that needs the
missing server to sign in can't proceed. Changes to a referenced resource or
its Secrets trigger another reconcile.

Changing a reference from one implementation to another, such as
qBittorrent to SABnzbd, rebuilds the item from its declared fields. Include
every setting the new implementation needs. This avoids carrying the old
client's fields and credentials into the new one.

## Credentials

Use a Kubernetes Secret in the resource's namespace. Sealed Secrets and
External Secrets work once their controllers have created that Secret.
Check [Apps and samples](apps.md) for the credential each app expects.

A missing connection Secret prevents the entire sync. If a Secret is needed
only for an item, the operator can still sync unrelated sections. To read
a value from a Secret, use `valueFrom` in place of `value`. For example,
this fragment sets the API key for an indexer.

```yaml
fields:
  - name: apiKey
    valueFrom:
      secretKeyRef:
        name: usenet-indexer-credentials
        key: api-key
```

This pattern also works in Autobrr indexer and Bazarr provider `settings`,
Seerr, Maintainerr and Autobrr notification `options`, and Tdarr library
`variables`. Conditions in custom formats and auto tags only take a `value`.

After Jellyfin setup, set `connection.apiKeySecretRef` to avoid creating a new
admin session on every reconcile. It also supplies the key for connections
that require a Jellyfin API key.

## TLS

For a private certificate authority, store the PEM CA bundle in a Secret
and add this fragment under `spec.connection` for an HTTPS URL.

```yaml
tls:
  caSecretRef:
    name: media-ca-credentials
    key: ca.crt
```

The bundle supplies the trust roots for the operator's connection. The
hostname in the URL must match the certificate. Apps that connect to each
other also need to trust the issuing CA. `insecureSkipVerify: true` disables
certificate verification on the operator's connection.

## References by Name

`appRef` selects a Kubernetes resource. A field ending in `Name` or `Names`
usually selects an item inside an app. For example, Seerr's `activeProfileName`
names a profile in Sonarr. Arrchitect looks up its current ID on every pass.

| App | Where to use a name |
|-----|---------------------|
| Sonarr, Radarr, Lidarr and Readarr | `downloadClientName` on indexers, `indexerName` on release profiles, custom format names in quality profiles and `qualityProfileName` in import lists |
| Sonarr | `importListConfig.listSyncTagLabel` for series removed from their import lists |
| Lidarr and Readarr | `metadataProfileName` on import lists, `defaultQualityProfileName`, `defaultMetadataProfileName` and `defaultTagLabels` on root folders |
| Sonarr, Radarr and Lidarr | `qualityProfileName` and `tagLabel` on auto tag conditions in place of a numeric `value`. Lidarr also supports `metadataProfileName`. |
| Prowlarr | `appProfileName` on indexers |
| Seerr | `libraryNames` for the media server, `activeProfileName` on Sonarr and Radarr connections and `activeAnimeProfileName` on Sonarr connections |
| Autobrr | `indexerNames` on filters, `indexerName` on feeds, `proxyName` on indexers and IRC networks, `downloadClientName` on actions and [lists](api.md#autobrrtitlelist), and `filterNames` on lists |
| Maintainerr | `libraryName`, `radarrServerName`, `sonarrServerName`, `qualityProfileName` and `notificationNames` on rule groups |
| Bazarr | `seriesDefaultProfileName` and `movieDefaultProfileName` under `general`, `movieLibraryNames` and `seriesLibraryNames` under `jellyfin` |
| Tdarr | `nodeName` on workers |

Seerr resolves profile names against the connected Sonarr or Radarr.
With `appRef` the lookup uses the referenced resource's `connection.tls`.
If a name is missing, the dependent resource reports `ReferenceNotFound`.
If several items match, it reports `InvalidConfig`. The operator skips the
dependent write. Other changes can still succeed. See [Rebuild Apps](rebuilding.md)
for the order in which items are created.

### Tag Labels

Declare tags under `spec.tags`. Arrchitect creates these before writing
items that use them. Use `tagLabels` on the following items.

- Sonarr, Radarr, Lidarr and Readarr download clients, indexers,
  notifications, import lists, delay profiles and release profiles
- Sonarr, Radarr and Lidarr auto tags
- Prowlarr applications, indexers, proxies, download clients and notifications

Use letters, digits and hyphens. The operator writes labels in lowercase,
including in Bazarr and Maintainerr. `Anime` and `anime` refer to the same tag.
