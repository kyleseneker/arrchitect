# Rebuilding Apps

A fresh app can have all its settings back and still have an empty library
database. Decide which state you need before replacing a configuration
volume.

| What you want back | Source |
| --- | --- |
| Declared settings, connections, profiles and libraries | Arrchitect manifests and any other configuration tools |
| Login credentials and API keys | Your Secret manager or separately backed-up Secrets |
| Users, watch history, requests, download queues and unmodeled settings | App database or configuration backup |
| Media, downloads and directories | Your storage and its backups |

For a database restore, keep writers paused until the restored credentials
and endpoints match the Secrets and resources. For a fresh database, prepare
the paths and credentials as you would for a [new stack](example-stack.md).

## References by name

Apps assign new IDs when you recreate them. Use the
[supported name fields](connections.md#references-by-name) to look up
the current IDs on each pass. For example, Seerr can use
`activeProfileName` to select a Sonarr profile even when its ID changes.

Arrchitect creates tags before items using them, Prowlarr sync profiles
before indexers, custom formats before quality profiles, and quality profiles
before import lists. It keeps Prowlarr sync profiles because unmanaged
indexers may still use them. If another tool owns a dependency, run that
tool first. For example, let Recyclarr create the profiles Seerr needs.

If a name matches nothing or several items, the dependent write waits.
Items created earlier in the pass remain in `status.managedResources`.
Observe mode creates nothing, so references to items you plan to create can
still show differences.

**Reusing a Service address preserves the previous ownership record.**
After a database replacement, review [recorded items](guide.md#prune)
against the new app before enabling prune, renaming clients or deleting
resources. A [different address](guide.md#pointing-a-resource-at-another-app)
resets ownership when a pass reaches it.

## Remote download paths

If your download client and Sonarr see the same files at different paths,
add a mapping under Sonarr's `spec`. Radarr, Lidarr and Readarr support
the same fields.

```yaml
remotePathMappings:
  - host: seedbox.example.com
    remotePath: /downloads/tv
    localPath: /data/seedbox/tv
```

The host must match the hostname configured on the download client in
Sonarr. Sonarr must already have access to the files at the local path.
A mapping translates a path. It doesn't mount storage or transfer files.

The key is `host` plus `remotePath`. Changing `localPath` updates a mapping.
Changing either key creates a new one. The operator adds the trailing
separator the app stores, including on Windows paths. To prune an owned
mapping, keep at least one other mapping declared. An empty or omitted
list leaves all mappings alone.

See [portable-references.yaml](https://github.com/kyleseneker/arrchitect/blob/main/examples/portable-references.yaml)
for a download client, tag and mapping together.

## Rehearsing a rebuild

Use disposable instances, empty configuration volumes and test paths.
Choose distinct endpoints and Secrets so the rehearsal can't change your
running apps.

1. Record app versions and the intended links between apps. Provision the
   directories, Services and [credentials](example-stack.md#other-apps).
   Only Jellyfin and Seerr have setup wizards the operator can run.
2. Restore any settings supplied by [other tools](other-tools.md). Apply
   the app resources in Observe mode. Review the current generation, `Ready` and
   [drift](guide.md#observe-mode) before allowing writes.
3. Enforce the reviewed configuration. Check connections in each app and
   [request another pass](operations.md#request-another-pass). A settled
   stack should need no more configuration writes.
4. Recreate the test apps with different IDs. Repeat with the same
   manifests. Check that Seerr selects the right profile and Prowlarr
   still reaches Sonarr.
5. Remove one test dependency or stop one app. Look for `ReferenceNotFound`
   or `AppUnreachable` and verify existing links survive. Restore the
   dependency and check that the next pass recovers without manifest edits.

The [compatibility suite](https://github.com/kyleseneker/arrchitect/tree/main/test/compat)
covers initial setup, readback and repeat reconciliation against real app
containers. It doesn't recreate the apps or interrupt dependencies. Keep
those checks in your own recovery rehearsal.

## Limits

- Bazarr language profiles are identified by an explicit `profileId`. After a rebuild, check existing media assignments.
- Maintainerr's `mediaServer.jellyfin.userId` is a Jellyfin user ID, and a
  rebuilt Jellyfin gives its users new ones. Set it to the new ID after
  rebuilding Jellyfin. Leaving it out doesn't clear the ID Maintainerr already
  has.
- Users, history, media assignments and settings the resources don't cover
  need backups or separate provisioning.
