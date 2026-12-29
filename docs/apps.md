# Apps and Samples

Choose a resource to see its `spec` fields, or open a YAML sample to copy.
Each sample shows one kind. Adapt the namespace, URL, paths and Secret names.
**Samples can change live settings.** Start with [Observe](guide.md#observe-mode)
on the app resource when trying them against an existing installation.

Check [supported versions](https://github.com/kyleseneker/arrchitect#supported-apps)
and [where to get each credential](example-stack.md#other-apps).
The chart keys and `arrchitect export` arguments use lowercase app names.

## PVR Apps

| Resource | Example settings | Authentication | Sample |
| --- | --- | --- | --- |
| [Sonarr](api.md#sonarrspec) | Series folders, episode naming, profiles and notifications | API key | [YAML](https://github.com/kyleseneker/arrchitect/blob/main/config/samples/sonarr.yaml) |
| [Radarr](api.md#radarrspec) | Movie folders, naming, profiles and import lists | API key | [YAML](https://github.com/kyleseneker/arrchitect/blob/main/config/samples/radarr.yaml) |
| [Lidarr](api.md#lidarrspec) | Music folders, metadata profiles and release profiles | API key | [YAML](https://github.com/kyleseneker/arrchitect/blob/main/config/samples/lidarr.yaml) |
| [Readarr](api.md#readarrspec) | Book folders, metadata profiles and release profiles | API key | [YAML](https://github.com/kyleseneker/arrchitect/blob/main/config/samples/readarr.yaml) |

Sonarr, Radarr, Lidarr and Readarr use separate resources for download
clients and indexers. Each resource belongs to one app instance. Use the
[connection guide](connections.md) to choose between `appRef` and explicit
settings. If Prowlarr syncs your indexers, [let it own them](other-tools.md#prowlarr).

| Download client | Sample | Indexer | Sample |
| --- | --- | --- | --- |
| [SonarrDownloadClient](api.md#sonarrdownloadclientspec) | [YAML](https://github.com/kyleseneker/arrchitect/blob/main/config/samples/sonarrdownloadclient.yaml) | [SonarrIndexer](api.md#sonarrindexerspec) | [YAML](https://github.com/kyleseneker/arrchitect/blob/main/config/samples/sonarrindexer.yaml) |
| [RadarrDownloadClient](api.md#radarrdownloadclientspec) | [YAML](https://github.com/kyleseneker/arrchitect/blob/main/config/samples/radarrdownloadclient.yaml) | [RadarrIndexer](api.md#radarrindexerspec) | [YAML](https://github.com/kyleseneker/arrchitect/blob/main/config/samples/radarrindexer.yaml) |
| [LidarrDownloadClient](api.md#lidarrdownloadclientspec) | [YAML](https://github.com/kyleseneker/arrchitect/blob/main/config/samples/lidarrdownloadclient.yaml) | [LidarrIndexer](api.md#lidarrindexerspec) | [YAML](https://github.com/kyleseneker/arrchitect/blob/main/config/samples/lidarrindexer.yaml) |
| [ReadarrDownloadClient](api.md#readarrdownloadclientspec) | [YAML](https://github.com/kyleseneker/arrchitect/blob/main/config/samples/readarrdownloadclient.yaml) | [ReadarrIndexer](api.md#readarrindexerspec) | [YAML](https://github.com/kyleseneker/arrchitect/blob/main/config/samples/readarrindexer.yaml) |

Sonarr and Radarr create root folders by path. For Lidarr and Readarr, set
the default quality and metadata profile names as well. Create the directory
in the app's filesystem first.

All four support import lists and notifications, each with its app's own
settings and events. Only Sonarr and Radarr support `importListConfig`. Radarr
can disable an import list. On Sonarr, Lidarr and Readarr, use
`enableAutomaticAdd: false` to keep a list from adding items. Readarr lacks
`enableMediaInfo`, `useScriptImport` and `scriptImportPath` under media
management. Readarr is archived upstream and supported at its final releases.
It can't sign in to qBittorrent 5.2 or later. Turn on qBittorrent's
`bypassAuthSubnetWhitelistEnabled` with Readarr's address in
`bypassAuthSubnetWhitelist`, and leave the credentials out of Readarr's
download client.

## Indexers and Downloads

| Resource | Example settings | Authentication | Sample |
| --- | --- | --- | --- |
| [Prowlarr](api.md#prowlarrspec) | Indexers, sync profiles, applications, proxies and download clients | API key | [YAML](https://github.com/kyleseneker/arrchitect/blob/main/config/samples/prowlarr.yaml) |
| [FlareSolverr](api.md#flaresolverrspec) | Browser sessions | None | [YAML](https://github.com/kyleseneker/arrchitect/blob/main/config/samples/flaresolverr.yaml) |
| [QBittorrent](api.md#qbittorrentspec) | Preferences, categories, RSS feeds and rules | Web UI username and password | [YAML](https://github.com/kyleseneker/arrchitect/blob/main/config/samples/qbittorrent.yaml) |
| [Sabnzbd](api.md#sabnzbdspec) | Folders, categories and servers | API key | [YAML](https://github.com/kyleseneker/arrchitect/blob/main/config/samples/sabnzbd.yaml) |

The resource names for qBittorrent and SABnzbd are case-sensitive.
Use `QBittorrent` and `Sabnzbd` in `kind` and `appRef.kind`. Use the Web UI
port for qBittorrent. If a VPN sidecar manages the forwarded port, leave
`preferences.listenPort` out of the resource.

## Media Servers and Requests

| Resource | Example settings | Authentication | Sample |
| --- | --- | --- | --- |
| [Jellyfin](api.md#jellyfinspec) | Initial setup, libraries, encoding, branding and scheduled tasks | Admin login for setup, optional API key after setup | [YAML](https://github.com/kyleseneker/arrchitect/blob/main/config/samples/jellyfin.yaml) |
| [Plex](api.md#plexspec) | Libraries, server preferences and transcoding | Plex token | [YAML](https://github.com/kyleseneker/arrchitect/blob/main/config/samples/plex.yaml) |
| [Seerr](api.md#seerrspec) | Initial setup, libraries, request servers and notifications | Media server login for setup or API key for an existing server | [YAML](https://github.com/kyleseneker/arrchitect/blob/main/config/samples/seerr.yaml) |

Jellyfin requires `adminUser` even when you supply an API key. To start
from an empty database, let Arrchitect run the setup wizard with the admin
credentials. Once set up, you can create an API key in the dashboard and
reference it in `connection.apiKeySecretRef`.

Jellyfin and Plex match libraries by name. Declare every path you want to
keep in each listed library. Omitted paths are removed. The operator
doesn't delete libraries or change their type. A duplicate name stops
the update.

Seerr setup through Jellyfin waits for a library. By default, setup enables
every library. Set `spec.libraryNames` to maintain a specific selection.
Other libraries are disabled on each pass. A missing library name fails
the sync.

## Subtitles, Transcoding and Automation

| Resource | Example settings | Authentication | Sample |
| --- | --- | --- | --- |
| [Bazarr](api.md#bazarrspec) | Language profiles, providers and connections to other apps | API key | [YAML](https://github.com/kyleseneker/arrchitect/blob/main/config/samples/bazarr.yaml) |
| [Tdarr](api.md#tdarrspec) | Libraries, workers, flows and settings | API key for the server | [YAML](https://github.com/kyleseneker/arrchitect/blob/main/config/samples/tdarr.yaml) |
| [Autobrr](api.md#autobrrspec) | Feeds, filters, actions, indexers and download clients | API key with access to the sections you use | [YAML](https://github.com/kyleseneker/arrchitect/blob/main/config/samples/autobrr.yaml) |
| [Maintainerr](api.md#maintainerrspec) | Servers, rule groups, jobs and notifications | None for Maintainerr itself | [YAML](https://github.com/kyleseneker/arrchitect/blob/main/config/samples/maintainerr.yaml) |

Bazarr identifies language profiles by `profileId`. Check assignments after
a rebuild. Subtitle providers that aren't in `providers` stay on or off as
Bazarr has them, so set `enabled: false` to turn one off. Point Tdarr at its server API, typically port 8266. Review flow
steps, file replacement and worker settings on copies of your media before
allowing a flow to process a library. Review Maintainerr's actions and
exclusions before enabling scheduled cleanup.

## Profiles and Metadata

### Delay Profiles

Delay profiles have no name. Each one in the resource takes over an app profile
that holds its tags, and the one without tags matches the app's default
profile. Profiles the operator can't delete are matched first, so that each one
holding a declared tag is taken over. Then, in the order the resource lists
them, the rest take the profile holding most of their tags. A matching profile
is updated, even one made in the app, and changing its tags updates it
in place. The app allows a tag in only one profile, so a tag
moving to another profile is taken off the first one before it's added. The app
checks tagged profiles in the order the resource lists them.

When a declared tag sits in a profile the operator can't prune, and no declared
profile takes it over, the operator leaves every delay profile as it is and
names that profile. Move the tag in the app, or turn on prune if the operator
created that profile.

### Quality Definitions

Quality definitions are a fixed set. The operator updates the ones listed,
matched by `quality`, and leaves the rest alone. Sizes are in the app's units.
Sonarr and Radarr use megabytes per minute of runtime, and Lidarr uses
kilobits per second. A `maxSize` or `preferredSize` of 0 means unlimited.
Readarr has no preferred size.

### Metadata Consumers

Metadata consumers are a fixed set. Sonarr, Radarr and Lidarr keep one of
each type, off until turned on. The operator updates the ones listed, matched
by `implementation`, and leaves the rest alone. A listed consumer stays on or
off as the app has it unless `enable` is set. Readarr has none.

## Inspect the Installed Schema

The [API reference](api.md) follows the current source. To see the fields
the API server accepts in your cluster, inspect its installed CRDs.

```bash
kubectl explain sonarr.spec --api-version=arrchitect.dev/v1alpha1
kubectl explain sonarrdownloadclient.spec.appRef --api-version=arrchitect.dev/v1alpha1
```

For examples with several apps, see the [example stack](example-stack.md),
[Jellyfin stack](https://github.com/kyleseneker/arrchitect/blob/main/examples/jellyfin-stack.yaml)
and [Plex stack](https://github.com/kyleseneker/arrchitect/blob/main/examples/plex-stack.yaml).
