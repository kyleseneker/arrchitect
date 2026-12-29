# Upgrade or Uninstall

The chart installs the operator and the custom resource definitions (CRDs)
for its enabled apps. It keeps those CRDs on uninstall. Your resources and
the settings inside your apps have separate lifecycles.

## Upgrading

**Read the [release notes](https://github.com/kyleseneker/arrchitect/releases)
for every minor version you cross.** The `v1alpha1` API can change in a
minor release. Follow version-specific steps before a generic Helm upgrade.

### Before Changing the Chart

1. Check your release, installed values and resources. Use the release name
   and namespaces from your installation.
2. Keep the previous manifests, chart values and app backups available.
   An export can't reconstruct all of an app's state.
3. Check [support ranges](stability.md). Before disabling an app, resolve
   its [finalizers](#uninstalling) while the controller still runs.
4. Prepare any required manifest edits. If GitOps manages the chart, make
   changes through it and follow the required sync order.

```bash
helm -n arrchitect list
helm -n arrchitect get values arrchitect
kubectl get arrchitect -A
```

### Apply and Verify

For a compatible upgrade, use the chart and image from the same release.
With `crds.enabled: false`, update the CRDs from the release assets yourself
first. Set `VERSION` to the target version without `v` and use your complete
values file.

```bash
helm upgrade arrchitect oci://ghcr.io/kyleseneker/charts/arrchitect \
  --namespace arrchitect --version "$VERSION" \
  --values arrchitect-values.yaml --wait
kubectl -n media get arrchitect
```

Validate the updated manifests against the new CRDs before applying them.
This example checks one file without saving changes.

```bash
kubectl apply --server-side --dry-run=server --validate=strict -f sonarr.yaml
```

After syncing, compare the stored spec with the intended manifest. Check
the [current generation and conditions](guide.md#status), then read the
settings back in the app. A field the API server dropped may be absent even
when `Ready=True`.

If a release stops shipping a CRD, its existing resources can remain in
the cluster without a controller. Migrate them before considering CRD
removal. Deleting a CRD deletes **all** resources of that kind cluster-wide.

### Moving from 0.12 to 0.13

This release has three kinds of breaking change. Check your manifests for all
three before upgrading.

1. [Renamed and removed settings](#renamed-and-removed-settings). Change these
   right after the new CRDs are installed, apart from the first item, which has
   to come before the upgrade.
2. [Settings that are now refused](#settings-that-are-now-refused). You can fix
   these before you upgrade.
3. [Settings that now work differently](#settings-that-now-work-differently).
   Change these before you upgrade, because some of them change your apps on the
   first sync.

#### Renamed and Removed Settings

Import lists, notifications and root folders in Sonarr, Radarr, Lidarr, Readarr
and Prowlarr now accept only what their own app has. Import list settings, and
some settings in Plex, SABnzbd and Bazarr, now use the app's own names. Apply
the updated manifests right after the new CRDs.

- **Set `enableAutomaticAdd: false` on any Sonarr, Lidarr or Readarr import
  list with `enabled: false`, before you upgrade.** Only Radarr can turn a list
  off. The others lose `enabled`, and a list that relied on it can start
  adding items.
- Rename the settings in the two tables below.
- Remove `listOrder` and `enabled: true` from import lists. Radarr keeps
  `enabled`.
- Remove import list settings and notification events that belong to another
  app, such as `minimumAvailability` in Sonarr or `onDownload` in Lidarr. They
  never had an effect.
- In import lists, use a value from the app's own list for `monitor` or
  `shouldMonitor`, `monitorNewItems`, `seriesType` and `minimumAvailability`. The
  [API Reference](api.md) has them.
- Remove notifications with an `appRef` from Prowlarr, and any that refer to a
  Jellyfin from Readarr. Those apps don't have that kind of notification.
- Remove everything except `path` from root folders in Sonarr and Radarr. The
  other settings are only for Lidarr and Readarr.
- Remove `webhookHeaders` from Autobrr filter actions. Autobrr never saved or
  sent them.

| 0.12 | Sonarr | Radarr | Lidarr and Readarr |
|------|--------|--------|--------------------|
| `enableAutomaticAdd` | No change | `enableAuto` | No change |
| `searchOnAdd` | `searchForMissingEpisodes` | No change | `shouldSearch` |
| `monitor` | `shouldMonitor` | No change | `shouldMonitor` |
| `monitorExisting` | Removed | Removed | `shouldMonitorExisting` |

| Resource | 0.12 | 0.13 |
|----------|------|------|
| Plex `server` | `scanMyLibraryPartially` | `runPartialScan` |
| Plex `transcoder` | `transcodeHwRequested` | `hardwareAcceleratedCodecs` |
| Plex `transcoder` | `transcodeHwEncodingEnabled` | `hardwareAcceleratedEncoders` |
| Sabnzbd `folders` | `incompleteDir` | `downloadDir` |
| Sabnzbd `general` | `downloadSpeedLimit` | `bandwidthMax` |
| Sabnzbd `general` | `queueCompleteScript` | `endQueueScript` |
| Sabnzbd `general` | `allowProperDuplicates` | `allowProperReleases` |
| Bazarr `sonarr` and `radarr` | `basePath` | `baseUrl` |

With server-side apply or `--validate=strict`, a manifest that still has an
old field is refused. Otherwise the API server drops the field, and Arrchitect
leaves that setting as it is in the app. `Ready` stays `True`, so search your
manifests for each name.

#### Settings That Are Now Refused

The API server refuses a manifest with any of these. 0.12 accepts the corrected
manifests too, so you can fix them before you upgrade. Most resources that are
already stored with one report `InvalidConfig` until you fix it.

- **Any app with `fields`, `settings`, `options` or Tdarr `variables`:** an entry
  with only a `name`. Give it a `value` or a `valueFrom`. To clear a setting in
  Sonarr, Radarr, Lidarr, Readarr or Prowlarr, use `value: ""`.
- **Sonarr, Radarr, Lidarr and Readarr:**
    - `valueFrom` in the conditions of custom formats and auto tags. Use `value`.
      The operator never read the Secret, so the app got no value.
    - A quality profile `cutoff` that isn't a quality or group at the top level
      of the profile's `items`. The operator used to leave it out and report the
      sync as successful.
    - More than 50 quality profiles, or more than 100 `items` in one.
    - A root folder in Lidarr or Readarr without `defaultQualityProfileName` and
      `defaultMetadataProfileName`.
- **Seerr:**
    - No `jellyfinAuth`, `plexAuth` or `connection.apiKeySecretRef`.
    - `main.mediaServerLogin: false` without `connection.apiKeySecretRef`. The
      operator can't sign in through the media server once that's off. The key is
      under Settings > General in Seerr.
    - Two default servers of the same kind in `sonarr` or in `radarr`. Each list
      can have one default 4K server and one default that isn't 4K. A server
      without `is4k` counts as not 4K.
- **Bazarr:** a provider named `auth` or `general`. Move `general` settings to
  `spec.general`. The operator doesn't manage Bazarr's `auth` settings, so set
  those in Bazarr.
- **SABnzbd:** two categories that differ only in capitals. SABnzbd saves both
  under one name, so keep one. A resource also takes at most 100 categories.
- **qBittorrent:** `webUiDomainList: []`. Remove it, since it never had an effect.
- **Maintainerr:** a rule with both `lastValue` and `customValue`. Keep one.
- **Tdarr:** a negative worker count.

#### Settings That Now Work Differently

**Apply any changes for this section before you upgrade.** The operator syncs the
stored resources as soon as the new version starts, so a later edit can be too
late. 0.12 accepts all of these changes.

- **Lists set to `[]` are now cleared in the app.** 0.12 ignored `[]` in the lists
  below. To keep what the app has, remove the field from the resource before you
  upgrade.

    | Resource | Lists |
    |----------|-------|
    | Jellyfin `network` | `localNetworkSubnets`, `knownProxies`, `virtualInterfaceNames`, `publishedServerUriBySubnet`, `remoteIPFilter` |
    | Jellyfin `encoding` | `hardwareDecodingCodecs`, `allowOnDemandMetadataBasedKeyframeExtractionForExtensions` |
    | Jellyfin `server.trickplayOptions` | `widthResolutions` |
    | Jellyfin `libraries` | `metadataSavers`, `subtitleDownloadLanguages` |
    | QBittorrent `preferences` | `webUiReverseProxiesList`, `excludedFileNames`, `rssSmartEpisodeFilters` |
    | Autobrr `filters` | Every list except `actions` |
    | Tdarr `libraries` | `pluginStack` |

    Check `remoteIPFilter` first. An empty one lets every address into Jellyfin,
    unless `enableRemoteAccess` is off. An Autobrr filter with fewer conditions can
    match more releases, and one with no indexers matches nothing.

- **A Readarr download client's `category` now takes effect.** Readarr only
  follows its own category, so let downloads in the old one finish before you
  upgrade, or move them to the new one in the download client. If a
  `ReadarrDownloadClient` sets `musicCategory` under `fields`, move its value to
  `category`. The entry under `fields` is now ignored.
- **Removing a provider from a Bazarr resource no longer turns it off.** To turn
  one off, keep it in `providers` with `enabled: false`. A provider that 0.12
  turned off stays off until someone turns it on.
- **Autobrr filters with an action of the same name each get their own.** In 0.12
  such a filter could go without its action, and it gets one on the first sync.
  Before Autobrr 1.84, changing an action could also add a copy of it. Delete
  the extra copies in Autobrr by hand.
- **An entry in qBittorrent's `bypassAuthSubnetWhitelist` that isn't a subnet or
  an address now holds back the preferences.** qBittorrent ignored it. Now the
  resource reports `InvalidConfig` and applies none of its preferences until you
  fix it.

### Moving from 0.11 to 0.12

Follow the [0.12.0 migration instructions](https://github.com/kyleseneker/arrchitect/releases/tag/v0.12.0#upgrading)
for the complete field list and order of operations.

- Review exported Sonarr, Radarr and Lidarr notification headers for
  exposed credentials. Rotate any token that was committed.
- Apply the new CRDs before the renamed fields. Check Bazarr connections,
  Seerr libraries and Tdarr variables even if those resources stay ready.
- qBittorrent's `preferences.maxRatio`, Autobrr's `webhookHeaders` and
  Tdarr's library `variables` changed shape. Existing objects can fail
  server-side apply with `failed to create typed live object`. The release
  notes cover the one-time migration, large Tdarr resources and extra
  field ownership steps on Kubernetes 1.35 and 1.36.

## Rolling Back

Check the rollback instructions for the specific release **before**
starting an older controller. Restoring just the image can leave the
operator with unsupported chart flags. Restoring the chart alone can leave
incompatible resources in storage.

In particular, 0.11 can treat `Observe` as permission to write. It can also
stop reconciling when it reads objects saved in the 0.12 format. Pause
GitOps reconciliation and follow the
[0.12 rollback procedure](https://github.com/kyleseneker/arrchitect/releases/tag/v0.12.0#rolling-back)
to stop the operator and restore compatible manifests in order.

To go back from 0.13 to 0.12, roll back the chart and then apply your 0.12
manifests, with any change you made since the upgrade. The 0.12 CRDs drop the
names that 0.13 introduced. Until you apply the old ones, Arrchitect leaves
those settings as they are in the app and `Ready` stays `True`. With
`crds.enabled: false`, apply the 0.12 CRDs yourself before the manifests.

0.12 tracks indexers and download clients by name only. If someone replaced one
in the app, let 0.13 sync once before you roll back, then check that its name is
gone from the resource's `status.managedResources`. If the name is still there,
0.12 deletes the replacement when you delete the resource. To keep it, set
`deletionPolicy: Orphan` on the resource first.

Releases before 0.10 don't manage the `Stalled` condition. After a rollback
to one of those versions, a stale `Stalled=True` can keep Flux reporting a
failure. Check the app first and remove only that stale condition from the
affected resource's status.

## Uninstalling

Keep the operator running while you decide what should happen to the app
configuration. Keep the relevant Secrets and app resources available too.
Review each watched namespace.

```bash
kubectl -n media get arrchitect \
  -o custom-columns='KIND:.kind,NAME:.metadata.name,APP:.spec.reconcile.deletionPolicy,ITEM:.spec.deletionPolicy,FINALIZERS:.metadata.finalizers'
```

The app policy defaults to `Orphan`. Separate indexers and download clients
default to `Delete`. Review [ownership and reused names](guide.md#prune)
before allowing deletions.

### Keep the Settings in the Apps

Set `spec.reconcile.deletionPolicy: Orphan` on app resources and
`spec.deletionPolicy: Orphan` on separate indexers and download clients.
Apply those edits while the operator is running. Repeat the inventory
until `arrchitect.dev/finalizer` is gone from every affected resource.

You can now remove the resources or leave them in Kubernetes. If you keep
them, reinstalling the controller can resume writes. To keep them read-only,
set the app resources to `Observe` before uninstalling.

### Remove the Items Arrchitect Created

For resources that support cleanup, set the appropriate policy to `Delete`
and confirm that `arrchitect.dev/finalizer` appears. The app must be
enforcing. Switching to Enforce can apply pending changes, so review them
first. Delete indexer and download client resources before their parent.
Then delete the app resources you selected. Verify the result in each app.

Finish this before you delete the namespace. Deleting it also deletes the
Secrets, and the apps if they run there, so cleanup fails. What happens next
depends on `watchNamespace`:

- If it's empty, the operator releases the finalizers after the ten-minute
  cleanup window.
- If it's set, the operator's permissions in that namespace are deleted too.
  It can't release the finalizers, and the namespace can stay terminating until
  you [remove them by hand](#remove-the-chart-last).

| Event | Meaning |
| --- | --- |
| `ResourcePruned` | The operator removed the listed items. |
| `ResourceKept` | The app refused removal, the name was ambiguous, the parent was observing or another resource configures the item now. Read the event for details. |
| `OwnershipReset` | The item belongs to another app address, or someone replaced it in the app. The resource no longer owns it and didn't delete it. |
| `InstanceMissing` | The owning app resource was gone, so cleanup couldn't reach the app. |
| `CleanupFailed` | Cleanup will retry with backoff. Restore connectivity or the missing credentials. |
| `FinalizerReleased` | A retry still failed after the ten-minute cleanup window. Check for items left behind. |

### Remove the Chart Last

After cleanup has finished or all remaining resources have released their
Arrchitect finalizers, remove the chart through your GitOps tool or Helm.

```bash
helm uninstall arrchitect --namespace arrchitect
```

If a resource is already stuck terminating because you removed the operator
first, restore the matching operator with the same controllers and namespace
scope to complete cleanup. If you deliberately want to abandon cleanup,
inspect the individual resource with `kubectl edit` and remove only
`arrchitect.dev/finalizer` from `metadata.finalizers`. Preserve all other
finalizers. That decision can leave configuration in the app.
