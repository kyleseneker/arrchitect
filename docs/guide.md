# Reconciliation and Ownership

<a id="user-guide"></a>An Arrchitect resource describes the parts of an app you want to manage.
For example, a Sonarr resource can declare a root folder while Recyclarr
manages quality profiles and Prowlarr supplies indexers.

## Reconciling

On each pass, the operator reads the resource and its Secrets, connects to
the app and compares the declared settings with the live configuration.
By default it writes differences back to the app. A change made in the web
UI to a managed field lasts until the next successful correction.

These are the defaults for an app resource. The fragment belongs under
`spec`.

```yaml
reconcile:
  driftPolicy: Enforce
  intervalSeconds: 300
  prune: false
  deletionPolicy: Orphan
```

Changes to the spec, a referenced resource or its Secrets can trigger a
pass before the next interval. The minimum interval is 30 seconds. See
[retry behavior](operations.md#retries) and the
[reconcile fields](api.md#reconcileconfig).

### What Happens When You Edit a Manifest?

| Edit | Effect in Enforce mode |
| --- | --- |
| Set a field | Arrchitect corrects that field whenever it differs. |
| Omit a setting | The app keeps its value. New items use the app's defaults for omitted fields. |
| Declare an existing item by name | Arrchitect adopts it and updates the fields you specify. Adoption doesn't add it to the list of items Arrchitect created. |
| Set `tagLabels: []` on an item | Clears that item's tags. Omitting the field leaves them alone. |
| Set a settings list to `[]`, such as Jellyfin's `knownProxies` | Clears the list. Omitting the field leaves it alone. Some lists, such as qBittorrent's `webUiDomainList`, refuse `[]`. |
| Set a text setting to `""`, such as Plex's `allowedNetworks` | Clears the setting. Omitting the field leaves it alone. A field that needs a value refuses `""`. |
| Set an entry in `fields` to `""`, such as `seedCriteria.seedRatio` | Clears text, or unsets an optional number. An entry needs a `value` or a `valueFrom`. |
| Remove an item from a managed list | Stops managing it. [Prune](#prune) can also remove it from the app. |
| Delete a Kubernetes resource | Its [deletion policy](#deletion) determines what stays in the app. |

Some lists describe the whole selection. For example, a declared Jellyfin
or Plex library loses paths you omit, and Seerr disables libraries outside
a declared `libraryNames` selection. Check [app-specific behavior](apps.md)
before trimming a list.

A pass can succeed for one section and fail for another. A missing Secret
for an item can hold back that kind of item and its pruning while unrelated
settings still change. Check the status of every resource you applied.

## Status

```bash
kubectl -n media get arrchitect
kubectl -n media describe sonarr/sonarr
```

Compare `status.observedGeneration` with `metadata.generation`. If they
differ, the operator hasn't reported on your latest spec. A matching
generation tells you which spec was processed. Read the conditions for
the outcome.

| Condition | Meaning |
| --- | --- |
| `Ready=True`, reason `Synced` | The enforce pass completed. Verify the result in the app, especially after an upgrade. |
| `Ready=True`, reason `Observed` | The comparison completed. Read `Drifted` to see whether it found changes. |
| `Ready=False` | The message identifies up to ten failures. Mixed causes report `SyncFailed`. [Look up the reason](operations.md#troubleshooting). |
| `Stalled=True` | A spec, credential or app change is needed. This accompanies `InvalidConfig`, `NameConflict` or `Unauthorized`. |

`lastSyncTime` is the last successful pass, including a successful
comparison. Events record changes to readiness. For automated health checks,
see [Argo CD and Flux](gitops.md).

## Observe Mode

Set `spec.reconcile.driftPolicy: Observe` to compare without changing the
app's configuration. The app's separate indexer and download client resources
inherit this choice. Other apps linked with `appRef` have their own policies.

| `Drifted` | Reason | What to do |
| --- | --- | --- |
| `True` | `DriftDetected` | Review the first ten differences in the message, such as `downloadClients(qBittorrent)` or `settings(mediaManagement)`. |
| `False` | `NoDriftDetected` | The observable settings match. Review masked credentials separately. |
| Missing | | Check that the resource is observing and has completed a comparison. Enforcing removes this condition. |

A failed comparison leaves the last `Drifted` result in place. Check
`Ready` first. The condition names items and settings. To see their planned
operations and reportable values, read `status.differences` or pipe the
resource JSON to `arrchitect diff`:

```sh
kubectl -n media get sonarr sonarr -o json | arrchitect diff
```

The command reads status only. It does not connect to the app. The status
uses the same `type` and `name` as `Drifted` and reports `Create`, `Update`
or `Delete`. Credential values are redacted. Large or structured values may
be omitted without being redacted. The command warns if a plan is stale,
partial or truncated.

### What a Comparison Can't Tell You

- **Masked passwords and API keys.** The operator can detect a rotation only
  after it has written the credential in the current process. The first
  enforce pass after adoption or a restart can write a masked credential
  once even if Observe reported no differences.
- **Missing dependencies.** Observe creates nothing. A reference to a tag or
  profile declared in the same resource can show drift until it exists.
  A missing name outside the declaration fails the lookup. New Maintainerr
  rule groups may need servers and notifications first.
- **First login.** The Jellyfin and Seerr setup wizards wait for Enforce.
  Reading protected settings still requires signing in to qBittorrent,
  Jellyfin or Seerr when using a login.
- **Incomplete app APIs.** Sonarr and Radarr root folders are compared by
  path. Plex preferences the app doesn't expose can't be compared.

Before switching to `Enforce`, review [other writers](other-tools.md) and
any planned deletions. [Adopting an app](export.md#applying-the-result)
walks through that decision.

## Indexers and Download Clients

Sonarr, Radarr, Lidarr and Readarr use separate resources for each indexer
and download client. For example, a `SonarrDownloadClient` uses
`spec.sonarrRef.name` to select its Sonarr resource in the same namespace.
It inherits that resource's connection, drift policy and interval.

- `spec.name` identifies the item in the app. `status.id` records the ID
  the app assigned it. If two resources claim the same item on the same
  instance, the older resource wins. The other reports `NameConflict`, and
  takes the item over once the older one is gone.
- Renaming `spec.name` replaces an item the operator created. The old item
  can be removed even with pruning off and `deletionPolicy: Orphan`.
  Orphan applies only when you delete the Kubernetes resource.
- An item stays in the app when another resource configures it by the time
  the first one lets go of it. The other resource takes it over. To rename a
  resource, create the new one before you delete the old one. See
  [how GitOps tools order this](gitops.md#renaming-an-indexer-or-download-client).
- The other resource also owns the item if the operator had created it, so its
  own `deletionPolicy` applies. It only adopts the item if you deleted the
  first one with `deletionPolicy: Orphan`, if the operator never recorded the
  item's ID for the first one, or if it restarted before the takeover finished.
  Check `status.managedResources` to see which.
- `status.managedIds` records the ID of each item the operator created. If
  someone replaces one in the app with another of the same name, the ID no longer
  matches. Arrchitect adopts the replacement and never deletes it.
- When the parent observes, its indexers and download clients have no
  Arrchitect finalizer. Deleting them during observation leaves the app alone.

## Connecting Apps

An indexer or client reports `ReferenceNotFound` until its parent exists.
The parent tells Arrchitect which app to configure. An `appRef` supplies
the address and login of the app at the other end. See the
[connection table](connections.md#supported-connections).

- <a id="credentials"></a>Keep [credentials](connections.md#credentials)
  and [CA certificates](connections.md#tls) in Secrets in the same
  namespace as the resource.
- <a id="references-by-name"></a>Use [references by name](connections.md#references-by-name)
  for items inside the app. Missing names report `ReferenceNotFound`.
  Ambiguous names report `InvalidConfig`.

## Prune

With `spec.reconcile.prune: true`, removing an item from a **nonempty**
list can also delete it in the app. Arrchitect compares the remaining
declarations with the items recorded in `status.managedResources`.
An omitted or empty list leaves the app's items in place.

For example, if Arrchitect created categories `tv` and `movies`, keeping
only `tv` with pruning on removes `movies`. Removing the entire categories
list removes neither. In Observe, prune candidates appear as differences.

!!! warning "Check for reused names before pruning or deleting"
    Ownership is tied to the app address and the recorded item key, often
    its name. If someone replaces an item with one of the same name at the
    same address, the replacement can still match the ownership record.
    Check the app and `status.managedResources` before renaming a client
    or allowing cleanup. Separate indexers and download clients also compare
    the item's ID, but a rebuilt app often gives out the same numbers again.

| App | Pruned |
|---|---|
| Sonarr, Radarr, Lidarr, Readarr | notifications, import lists, custom formats, quality profiles, remote path mappings, delay profiles, release profiles |
| Sonarr, Radarr and Lidarr | auto tags |
| Lidarr and Readarr | metadata profiles |
| Prowlarr | applications, indexers, proxies, download clients, notifications |
| FlareSolverr | sessions |
| Tdarr | library variables |
| Autobrr | download clients, indexers, IRC networks, feeds, filters and their actions, notifications, lists, proxies |
| Seerr | Sonarr and Radarr servers |
| SABnzbd | servers, categories |
| qBittorrent | categories, RSS feeds and rules |
| Bazarr | language profiles, matched by `profileId` |
| Maintainerr | rule groups, notifications, Sonarr and Radarr servers |

Jellyfin and Plex reject `prune: true`. Settings, root folders, tags,
quality definitions, metadata consumers, libraries, Prowlarr sync profiles
and the default delay profile are never pruned.

- Lidarr and Readarr match release profiles by their terms, indexer and tags.
- Deleting a Maintainerr rule group also deletes its collection.
- Removing a qBittorrent category leaves its torrents uncategorized.
- <a id="delay-profiles-quality-definitions-and-metadata-consumers"></a>Arrchitect
  tracks delay profiles by app ID. It prunes them before updating the others
  to free up their tags. See [profiles and metadata](apps.md#profiles-and-metadata)
  for matching rules, units and differences between apps.

## Deletion

| Resource | Policy field | Default when deleted |
| --- | --- | --- |
| App, such as `Sonarr` | `spec.reconcile.deletionPolicy` | `Orphan` leaves the app unchanged. |
| Separate indexer or download client | `spec.deletionPolicy` | `Delete` cleans up the recorded item. |

`Delete` uses the kinds in the [prune table](#prune) even when pruning
is off. Jellyfin and Plex reject `Delete`, as does an app in Observe mode.
Delete separate indexers and clients before their parent if you want
cleanup. If the parent is already gone, an `InstanceMissing` event explains
why the operator couldn't remove the item.

A finalizer keeps the resource around while the operator cleans up.
See [removing resources and handling failed cleanup](lifecycle.md#uninstalling)
before turning off controllers.

## Pointing a Resource at Another App

`status.appUrl` records the address of the app that `status.managedResources`
belongs to. When a pass reaches a different address, because `connection.url`
changed or an indexer's app resource now points elsewhere, it starts with
nothing owned. If the resource created anything at the old address, it records
an `OwnershipReset` warning event. The move itself deletes nothing.

- What the resource created at the old address stays there.
- The operator adopts matching items at the new address without recording
  them as created.
- Deleting the resource with `deletionPolicy: Delete` removes nothing until a
  pass has run at the new address.
- Pointing the resource back at the old address doesn't restore what it owned
  there.

A new address for the same app counts as a move too, such as `http://sonarr:8989`
changed to the full Service name. Its items stay in the app but are no longer
pruned or cleaned up. A new address that doesn't answer changes nothing until
it does.

## Operating the Controller

| Task | Guide |
|------|-------|
| <a id="access"></a>Limit access to Secrets and app resources | [Permissions and networking](install.md#permissions-and-networking) |
| <a id="metrics"></a>Check resource readiness and correction attempts | [Metrics](operations.md#metrics) |
| <a id="verifying-a-release"></a>Check signatures and checksums | [Verifying a release](install.md#verifying-a-release) |
| <a id="upgrading"></a>Upgrade the chart and CRDs | [Upgrading](lifecycle.md#upgrading) |
| <a id="uninstalling"></a>Resolve finalizers before removing the chart | [Uninstalling](lifecycle.md#uninstalling) |
