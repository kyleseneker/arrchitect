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

Import lists, notifications and root folders in Sonarr, Radarr, Lidarr, Readarr
and Prowlarr now accept only what their own app has. Import list settings, and
some settings in Plex, SABnzbd and Bazarr, now use the app's own names. Check
your manifests before upgrading, and apply them right after the new CRDs.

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
- Remove everything except `path` from root folders in Sonarr and Radarr. The
  other settings are only for Lidarr and Readarr.
- Give every entry in `fields`, `settings`, `options` and Tdarr `variables` a
  `value` or a `valueFrom`. One with only a `name` is now refused. To clear a
  setting in Sonarr, Radarr, Lidarr, Readarr or Prowlarr, use `value: ""`.
- Replace `valueFrom` with `value` in the conditions of custom formats and auto
  tags. The operator never read the Secret, so the app got no value. The API
  server now refuses `valueFrom` there. A resource that's already stored with one
  reports `InvalidConfig` until you fix it.
- Remove `webhookHeaders` from Autobrr filter actions. Autobrr never saved or
  sent them.
- Use a value from the app's own list for `monitor` or `shouldMonitor`,
  `monitorNewItems`, `seriesType` and `minimumAvailability`. The
  [API Reference](api.md) has them.
- Fix any entry in qBittorrent's `bypassAuthSubnetWhitelist` that isn't a subnet
  or an address. qBittorrent ignored it. Now the resource reports
  `InvalidConfig` and applies none of its preferences until you fix it.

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

With server-side apply or `--validate=strict`, a manifest that still has any
other old field is refused too. Otherwise the API server drops the field, and
Arrchitect leaves that setting as it is in the app. `Ready` stays `True`, so
search your manifests for each name.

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
