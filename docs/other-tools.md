# Sharing Apps with Other Tools

Start with one owner for each setting. A common split is to let Prowlarr
sync indexers, Recyclarr manage quality and naming, and Arrchitect configure
root folders, download clients, notifications and links between apps.

## What Arrchitect Touches

An omitted field keeps its current value. An item already in the app can
still be updated if you declare its name. [Prune and cleanup](guide.md#prune)
use the recorded ownership keys, so check for reused names when transferring
an item between tools.

For an existing quality profile, only the format scores you declare change.
A newly created profile needs a score for every format, so unlisted scores
start at zero.

Use [`arrchitect export --exclude`](export.md#usage) to omit entire
sections. Then remove any individual fields managed elsewhere. For example,
if Recyclarr handles propers and repacks, remove
`mediaManagement.downloadPropersAndRepacks` but keep
`mediaManagement.deleteEmptyFolders` if you want Arrchitect to set it.

## Who Writes What

| Section | Recyclarr | Configarr | Profilarr | Prowlarr |
| --- | --- | --- | --- | --- |
| Custom formats | Yes | Yes | Yes | |
| Quality profiles | Yes | Yes | Yes | |
| Quality definitions | Yes | Yes | Yes | |
| Naming | Yes | Yes | Yes | |
| Media management | Propers and repacks | Yes | Yes | |
| Delay profiles | | Yes | The default one | |
| Root folders, remote path mappings, release profiles | | Yes | | |
| Download clients, import lists, notifications, tags | | Yes | | |
| Indexers | | Edits existing ones | | Yes |
| Apps | Sonarr, Radarr | Sonarr, Radarr. Others experimental | Sonarr, Radarr | Sonarr, Radarr, Lidarr, Readarr |

## Recyclarr

[Recyclarr](https://recyclarr.dev/guide/sync-behavior/) syncs custom formats,
quality profiles, quality definition sizes and naming from the TRaSH guides,
plus the propers and repacks setting under media management.

- Leave `customFormats`, `qualityProfiles` and `qualityDefinitions` out of the
  resource, along with the `naming` fields and the
  `mediaManagement.downloadPropersAndRepacks` it sets. Other settings in those
  sections can stay.
- Since 8.4.0, Recyclarr takes over an existing custom format or quality profile
  with the same name as one in its config.
- `delete_old_custom_formats` deletes only custom formats Recyclarr has synced,
  including ones it took over.
- `reset_unmatched_scores` sets to 0 the score of every format a profile's
  config doesn't list. Keep the scores of a profile in one tool.
- Items that name a Recyclarr profile, such as an import list's
  `qualityProfileName` or a Seerr server's `activeProfileName`, fail until the
  profile exists and then sync on the next pass. On a rebuild, run Recyclarr
  first.

## Configarr

[Configarr](https://configarr.de/docs/configuration/config-file/) syncs the same
things as Recyclarr and can also manage most other settings, matching items by
name without tracking what it created.

- Configarr treats `root_folders`, `delay_profiles`, `release_profiles` and
  `remote_paths` as complete lists. It deletes unlisted items, including
  ones Arrchitect created. Give each list to one tool.
- Leave `delete_unmanaged_*` off for any kind of item Arrchitect manages.
  The same applies to `delete_unmanaged` on download clients, import lists
  and notifications. These options remove every item Configarr doesn't manage.
- Its Prowlarr support, still experimental, overlaps the `Prowlarr` resource.
  Pick one.

## Profilarr

[Profilarr](https://github.com/Dictionarry-Hub/profilarr) syncs custom formats,
quality profiles, naming, media management and quality definitions, and
overwrites the default delay profile.

- Leave those out of the resource, along with the delay profile without tags,
  which is the app's default.
- In every profile it syncs, it sets to 0 the score of each format it doesn't
  manage.
- Its Arr Cleanup job, off by default, deletes every custom format and quality
  profile it doesn't have selected, including Arrchitect's.

## Prowlarr

A Prowlarr application adds Prowlarr's indexers to the app, named
`{indexer} (Prowlarr)`, and tracks them by ID in its own database. Declare them
once, in the `Prowlarr` resource's `indexers` and `applications`, and let
Prowlarr sync them.

- Don't declare a synced indexer as a `SonarrIndexer` or similar. The operator
  would adopt it by name, and with `syncLevel: fullSync` the two would rewrite
  its settings on every pass.
- Prowlarr also takes over any Newznab or Torznab indexer in the app whose URL
  starts with Prowlarr's URL or whose API key is Prowlarr's. Point indexer
  resources at the indexer itself, not at Prowlarr.
- `syncLevel: addOnly` adds and removes indexers but never updates them, so an
  edit made in the app stays. `fullSync` also overwrites the
  [settings Prowlarr compares](https://wiki.servarr.com/prowlarr/faq#what-arr-indexer-settings-are-compared-for-app-full-sync).
- Prowlarr doesn't sync download clients, so `SonarrDownloadClient` and the
  others don't overlap with it.

## Finding Overlaps

Repeated corrections are a clue. They can also mean an app rejected or
ignored a write. Check the resource's [conditions](guide.md#status) first.

1. Check which fields each tool declares. Before changing ownership, review
   each tool's cleanup options. Dropping an item from a list can delete it.
2. On the app resource, switch to `driftPolicy: Observe` with
   `deletionPolicy: Orphan`. Wait for `Ready=True` and `Observed`.
3. Let the other tool run. [Request a comparison](operations.md#request-another-pass)
   and check `Drifted` on both the app and its separate resources.
4. Remove the overlap in the source configurations. Repeat the comparison,
   enable enforcement and check the app after both tools run again.
