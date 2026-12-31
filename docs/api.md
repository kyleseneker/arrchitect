# API Reference

## Packages
- [arrchitect.dev/v1alpha1](#arrchitectdevv1alpha1)


## arrchitect.dev/v1alpha1


Package v1alpha1 contains the types the arrchitect.dev/v1alpha1 kinds share.
The API configures self-hosted media apps, such as Sonarr, Prowlarr and
Jellyfin, that already run in or alongside the cluster.

### Resource Types
- [Autobrr](#autobrr)
- [Bazarr](#bazarr)
- [FlareSolverr](#flaresolverr)
- [Jellyfin](#jellyfin)
- [Lidarr](#lidarr)
- [LidarrDownloadClient](#lidarrdownloadclient)
- [LidarrIndexer](#lidarrindexer)
- [Maintainerr](#maintainerr)
- [Plex](#plex)
- [Prowlarr](#prowlarr)
- [QBittorrent](#qbittorrent)
- [Radarr](#radarr)
- [RadarrDownloadClient](#radarrdownloadclient)
- [RadarrIndexer](#radarrindexer)
- [Readarr](#readarr)
- [ReadarrDownloadClient](#readarrdownloadclient)
- [ReadarrIndexer](#readarrindexer)
- [Sabnzbd](#sabnzbd)
- [Seerr](#seerr)
- [Sonarr](#sonarr)
- [SonarrDownloadClient](#sonarrdownloadclient)
- [SonarrIndexer](#sonarrindexer)
- [Tdarr](#tdarr)



#### AppConnection



AppConnection defines how the operator connects to an app's API.



_Appears in:_

- [AutobrrSpec](#autobrrspec)
- [BazarrSpec](#bazarrspec)
- [LidarrSpec](#lidarrspec)
- [ProwlarrSpec](#prowlarrspec)
- [RadarrSpec](#radarrspec)
- [ReadarrSpec](#readarrspec)
- [SabnzbdSpec](#sabnzbdspec)
- [SonarrSpec](#sonarrspec)
- [TdarrSpec](#tdarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `url` _string_ | url is the base URL of the app (e.g., http://sonarr.media.svc.cluster.local:8989). |  | MinLength: 1 <br />Pattern: `^https?://` <br />Required: \{\} <br /> |
| `apiKeySecretRef` _[SecretKeyRef](#secretkeyref)_ | apiKeySecretRef references a Secret containing the API key. |  | Required: \{\} <br /> |
| `tls` _[TLSConfig](#tlsconfig)_ | tls configures TLS settings for the connection.<br />Only needed when the app uses HTTPS with self-signed or private CA certificates. |  | Optional: \{\} <br /> |


#### AppRef



AppRef names another app's resource in the same namespace, whose connection
is used in place of an address and credentials.



_Appears in:_

- [AutobrrDownloadClient](#autobrrdownloadclient)
- [BazarrAppConnection](#bazarrappconnection)
- [BazarrJellyfin](#bazarrjellyfin)
- [DownloadClient](#downloadclient)
- [LidarrDownloadClientSpec](#lidarrdownloadclientspec)
- [LidarrNotification](#lidarrnotification)
- [MaintainerrArrServer](#maintainerrarrserver)
- [MaintainerrJellyfin](#maintainerrjellyfin)
- [MaintainerrPlex](#maintainerrplex)
- [MaintainerrSeerrConnection](#maintainerrseerrconnection)
- [ProwlarrApplication](#prowlarrapplication)
- [ProwlarrDownloadClient](#prowlarrdownloadclient)
- [RadarrDownloadClientSpec](#radarrdownloadclientspec)
- [RadarrNotification](#radarrnotification)
- [ReadarrDownloadClientSpec](#readarrdownloadclientspec)
- [ReadarrNotification](#readarrnotification)
- [SeerrJellyfinAuth](#seerrjellyfinauth)
- [SeerrPlexAuth](#seerrplexauth)
- [SeerrServiceConnection](#seerrserviceconnection)
- [SonarrDownloadClientSpec](#sonarrdownloadclientspec)
- [SonarrNotification](#sonarrnotification)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `group` _string_ | group is the resource's API group. | arrchitect.dev | Enum: [arrchitect.dev] <br />Optional: \{\} <br /> |
| `kind` _string_ | kind is the resource's kind, such as Sonarr. |  | Enum: [Sonarr Radarr Lidarr Readarr Prowlarr Seerr Jellyfin Plex QBittorrent Sabnzbd] <br />Required: \{\} <br /> |
| `name` _string_ | name is the resource's name. |  | MaxLength: 253 <br />MinLength: 1 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$` <br />Required: \{\} <br /> |


#### AutoTag



AutoTag tags the series, movies or artists that match its conditions.



_Appears in:_

- [LidarrSpec](#lidarrspec)
- [RadarrSpec](#radarrspec)
- [SonarrSpec](#sonarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the auto tag's name. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `removeTagsAutomatically` _boolean_ | removeTagsAutomatically takes the tags off an item that stops matching. |  | Optional: \{\} <br /> |
| `tagLabels` _string array_ | tagLabels are the tags the auto tag applies, by label, resolved against<br />the app on each reconciliation. |  | MinItems: 1 <br />items:MinLength: 1 <br />items:Pattern: `^[a-zA-Z0-9-]+$` <br />Required: \{\} <br /> |
| `specifications` _[AutoTagSpecification](#autotagspecification) array_ | specifications are the conditions an item must match: every required one<br />and at least one of the others. Conditions left out are removed. |  | MinItems: 1 <br />Required: \{\} <br /> |


#### AutoTagSpecification



AutoTagSpecification is one condition of an auto tag. A condition on a
quality profile, metadata profile or tag names it rather than giving its id.



_Appears in:_

- [AutoTag](#autotag)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the condition's name. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `implementation` _string_ | implementation is the condition type: GenreSpecification,<br />MonitoredSpecification, QualityProfileSpecification,<br />RootFolderSpecification, StatusSpecification or TagSpecification;<br />OriginalLanguageSpecification and YearSpecification in Sonarr and Radarr;<br />SeriesTypeSpecification in Sonarr; KeywordSpecification,<br />RuntimeSpecification and StudioSpecification in Radarr;<br />MetadataProfileSpecification in Lidarr. |  | MaxLength: 64 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `negate` _boolean_ | negate inverts the condition. |  | Optional: \{\} <br /> |
| `required` _boolean_ | required makes the condition one every match must meet. |  | Optional: \{\} <br /> |
| `qualityProfileName` _string_ | qualityProfileName names the quality profile a<br />QualityProfileSpecification matches, in place of its value field. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `metadataProfileName` _string_ | metadataProfileName names the metadata profile a Lidarr<br />MetadataProfileSpecification matches, in place of its value field. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `tagLabel` _string_ | tagLabel names the tag a TagSpecification matches, in place of its value<br />field. |  | MinLength: 1 <br />Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |
| `fields` _[SpecificationField](#specificationfield) array_ | fields sets the condition's other values, such as a genre list in value,<br />a root folder path in value, or min and max for a year. |  | Optional: \{\} <br /> |


#### Autobrr



Autobrr configures an Autobrr instance the operator connects to.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `arrchitect.dev/v1alpha1` | | |
| `kind` _string_ | `Autobrr` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[AutobrrSpec](#autobrrspec)_ | spec is the desired state of the Autobrr. |  | Required: \{\} <br /> |
| `status` _[AutobrrStatus](#autobrrstatus)_ | status is the observed state of the Autobrr. |  | MinProperties: 1 <br />Optional: \{\} <br /> |


#### AutobrrDownloadClient



AutobrrDownloadClient defines a download client connection in Autobrr.



_Appears in:_

- [AutobrrSpec](#autobrrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name of the download client. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `appRef` _[AppRef](#appref)_ | appRef names the download client's resource, a QBittorrent, Sabnzbd,<br />Sonarr, Radarr, Lidarr or Readarr, whose kind and connection are used in<br />place of type, host, port, tls and the credentials. |  | Optional: \{\} <br /> |
| `enabled` _boolean_ | enabled controls whether this download client is active. A new download<br />client is enabled unless this is false. |  | Optional: \{\} <br /> |
| `type` _string_ | type is the download client type. Deluge means Deluge 2 (Autobrr's DELUGE_V2). |  | Enum: [qBittorrent Deluge Transmission rTorrent SABnzbd Sonarr Radarr Lidarr Readarr Whisparr] <br />Optional: \{\} <br /> |
| `host` _string_ | host is the hostname or URL of the download client. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `port` _integer_ | port is the port of the download client. 0 means none: Autobrr uses<br />host as it is, so a URL in host can carry its own port. Unset leaves<br />Autobrr's port as it is. |  | Maximum: 65535 <br />Minimum: 0 <br />Optional: \{\} <br /> |
| `tls` _boolean_ | tls enables TLS for the connection. |  | Optional: \{\} <br /> |
| `usernameSecretRef` _[SecretKeyRef](#secretkeyref)_ | usernameSecretRef references a Secret containing the username. |  | Optional: \{\} <br /> |
| `passwordSecretRef` _[SecretKeyRef](#secretkeyref)_ | passwordSecretRef references a Secret containing the password. |  | Optional: \{\} <br /> |
| `apiKeySecretRef` _[SecretKeyRef](#secretkeyref)_ | apiKeySecretRef references a Secret containing the API key, for Sonarr, Radarr, Lidarr,<br />Readarr and SABnzbd clients. |  | Optional: \{\} <br /> |
| `httpAuth` _[AutobrrHTTPAuth](#autobrrhttpauth)_ | httpAuth is the HTTP authentication in front of the client, such as a<br />reverse proxy's. Deluge and Transmission clients don't use it. |  | Optional: \{\} <br /> |
| `rules` _[AutobrrDownloadClientRules](#autobrrdownloadclientrules)_ | rules make Autobrr skip a release while the client is busy. |  | Optional: \{\} <br /> |
| `externalDownloadClient` _string_ | externalDownloadClient is the name of the download client in Sonarr,<br />Radarr, Lidarr, Readarr or Whisparr that releases sent through this client<br />go to, unless a filter action names another. An empty string names none. |  | Optional: \{\} <br /> |


#### AutobrrDownloadClientRules



AutobrrDownloadClientRules limit what Autobrr sends a download client.



_Appears in:_

- [AutobrrDownloadClient](#autobrrdownloadclient)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | enabled controls whether the rules apply. They apply unless this is false. |  | Optional: \{\} <br /> |
| `maxActiveDownloads` _integer_ | maxActiveDownloads is how many torrents may download at once before<br />Autobrr skips new releases. 0 means no limit. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `ignoreSlowTorrents` _boolean_ | ignoreSlowTorrents checks the client's transfer speeds against the<br />thresholds, sending a release only while they are below them. |  | Optional: \{\} <br /> |
| `ignoreSlowTorrentsCondition` _string_ | ignoreSlowTorrentsCondition is when the speeds are checked: Always, for<br />every release, or MaxDownloadsReached, once maxActiveDownloads torrents<br />are downloading. |  | Enum: [Always MaxDownloadsReached] <br />Optional: \{\} <br /> |
| `downloadSpeedThreshold` _integer_ | downloadSpeedThreshold is the total download speed, in KiB/s, at or above<br />which the client counts as busy. 0 doesn't check it. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `uploadSpeedThreshold` _integer_ | uploadSpeedThreshold is the total upload speed, in KiB/s, at or above<br />which the client counts as busy. 0 doesn't check it. |  | Minimum: 0 <br />Optional: \{\} <br /> |


#### AutobrrFeed



AutobrrFeed defines an RSS or Torznab feed source.



_Appears in:_

- [AutobrrSpec](#autobrrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name of the feed. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `enabled` _boolean_ | enabled controls whether this feed is active. A new feed is enabled unless<br />this is false. |  | Optional: \{\} <br /> |
| `type` _string_ | type is the feed type. |  | Enum: [RSS Torznab Newznab] <br />Required: \{\} <br /> |
| `url` _string_ | url is the feed URL. |  | MinLength: 1 <br />Pattern: `^https?://` <br />Required: \{\} <br /> |
| `apiKeySecretRef` _[SecretKeyRef](#secretkeyref)_ | apiKeySecretRef references a Secret containing the feed API key (for Torznab/Newznab). |  | Optional: \{\} <br /> |
| `interval` _integer_ | interval is the feed polling interval in minutes. A new feed polls every<br />15 minutes unless this is set. |  | Optional: \{\} <br /> |
| `timeout` _integer_ | timeout is how long, in seconds, a feed request may take. A new feed<br />waits 60 seconds unless this is set. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `maxAge` _integer_ | maxAge is the age, in seconds, past which feed items are skipped. 0<br />processes every item. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `cookieSecretRef` _[SecretKeyRef](#secretkeyref)_ | cookieSecretRef references a Secret containing the cookie sent with feed<br />requests, for feeds behind a login. |  | Optional: \{\} <br /> |
| `downloadType` _string_ | downloadType is whether the feed's releases are fetched as Torrent files<br />or Magnet links. Some feeds need Magnet. |  | Enum: [Torrent Magnet] <br />Optional: \{\} <br /> |
| `indexerName` _string_ | indexerName names the indexer this feed belongs to, a torznab, newznab<br />or rss indexer declared under indexers. |  | MinLength: 1 <br />Required: \{\} <br /> |


#### AutobrrFilter



AutobrrFilter defines a release filter with match criteria and actions.



_Appears in:_

- [AutobrrSpec](#autobrrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name of the filter. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `enabled` _boolean_ | enabled controls whether this filter is active. A new filter is enabled<br />unless this is false. |  | Optional: \{\} <br /> |
| `priority` _integer_ | priority controls filter evaluation order. Lower values are evaluated first. |  | Optional: \{\} <br /> |
| `matchReleases` _string_ | matchReleases is a comma-separated list of release name patterns to match<br />(supports wildcards). An empty string matches any. |  | Optional: \{\} <br /> |
| `exceptReleases` _string_ | exceptReleases is a comma-separated list of release name patterns to<br />exclude. An empty string excludes none. |  | Optional: \{\} <br /> |
| `matchCategories` _string_ | matchCategories is a comma-separated list of categories to match. An empty<br />string matches any. |  | Optional: \{\} <br /> |
| `resolutions` _string array_ | resolutions is a list of acceptable resolutions. |  | Optional: \{\} <br /> |
| `sources` _string array_ | sources is a list of acceptable sources (e.g., "BluRay", "WEB-DL"). |  | Optional: \{\} <br /> |
| `codecs` _string array_ | codecs is a list of acceptable codecs (e.g., "x264", "x265", "HEVC"). |  | Optional: \{\} <br /> |
| `minSize` _string_ | minSize is the minimum release size (e.g., "100MB", "1GB"). An empty string<br />means no minimum. |  | Optional: \{\} <br /> |
| `maxSize` _string_ | maxSize is the maximum release size (e.g., "50GB"). An empty string means no<br />maximum. |  | Optional: \{\} <br /> |
| `delay` _integer_ | delay is the delay in seconds before grabbing a matched release. |  | Optional: \{\} <br /> |
| `useRegex` _boolean_ | useRegex enables regex matching for release patterns. |  | Optional: \{\} <br /> |
| `tags` _string array_ | tags is a list of tags for organizational purposes. |  | Optional: \{\} <br /> |
| `indexerNames` _string array_ | indexerNames lists the indexers, by name, whose releases this filter<br />checks. Autobrr checks a filter only against the indexers it lists, so an<br />empty list stops the filter. |  | Optional: \{\} <br /> |
| `matchReleaseGroups` _string_ | matchReleaseGroups is a comma-separated list of release groups to match. An<br />empty string matches any. |  | Optional: \{\} <br /> |
| `exceptReleaseGroups` _string_ | exceptReleaseGroups is a comma-separated list of release groups to skip. An<br />empty string skips none. |  | Optional: \{\} <br /> |
| `exceptCategories` _string_ | exceptCategories is a comma-separated list of categories to skip. An empty<br />string skips none. |  | Optional: \{\} <br /> |
| `matchUploaders` _string_ | matchUploaders is a comma-separated list of uploaders to match. An empty<br />string matches any. |  | Optional: \{\} <br /> |
| `exceptUploaders` _string_ | exceptUploaders is a comma-separated list of uploaders to skip. An empty<br />string skips none. |  | Optional: \{\} <br /> |
| `matchReleaseTags` _string_ | matchReleaseTags is a comma-separated list of release tags to match. An<br />empty string matches any. |  | Optional: \{\} <br /> |
| `exceptReleaseTags` _string_ | exceptReleaseTags is a comma-separated list of release tags to skip. An<br />empty string skips none. |  | Optional: \{\} <br /> |
| `useRegexReleaseTags` _boolean_ | useRegexReleaseTags reads the release tag patterns as regular expressions. |  | Optional: \{\} <br /> |
| `matchDescription` _string_ | matchDescription is a comma-separated list of description patterns to match.<br />An empty string matches any. |  | Optional: \{\} <br /> |
| `exceptDescription` _string_ | exceptDescription is a comma-separated list of description patterns to skip.<br />An empty string skips none. |  | Optional: \{\} <br /> |
| `useRegexDescription` _boolean_ | useRegexDescription reads the description patterns as regular expressions. |  | Optional: \{\} <br /> |
| `containers` _string array_ | containers is a list of acceptable containers, such as mkv. |  | Optional: \{\} <br /> |
| `matchHdr` _string array_ | matchHdr is a list of HDR formats to match, such as DV or HDR10+. |  | Optional: \{\} <br /> |
| `exceptHdr` _string array_ | exceptHdr is a list of HDR formats to skip. |  | Optional: \{\} <br /> |
| `matchOther` _string array_ | matchOther is a list of other release attributes to match, such as REMUX. |  | Optional: \{\} <br /> |
| `exceptOther` _string array_ | exceptOther is a list of other release attributes to skip. |  | Optional: \{\} <br /> |
| `origins` _string array_ | origins is a list of origins to match, such as P2P, INTERNAL or SCENE. |  | Optional: \{\} <br /> |
| `exceptOrigins` _string array_ | exceptOrigins is a list of origins to skip. |  | Optional: \{\} <br /> |
| `announceTypes` _string array_ | announceTypes is a list of announce types to match, such as NEW or PROMO. |  | Optional: \{\} <br /> |
| `matchLanguage` _string array_ | matchLanguage is a list of languages to match. |  | Optional: \{\} <br /> |
| `exceptLanguage` _string array_ | exceptLanguage is a list of languages to skip. |  | Optional: \{\} <br /> |
| `shows` _string_ | shows is a comma-separated list of shows to match. An empty string matches any. |  | Optional: \{\} <br /> |
| `seasons` _string_ | seasons is a comma-separated list of seasons or ranges to match, such as<br />1,3-5. An empty string matches any. |  | Optional: \{\} <br /> |
| `episodes` _string_ | episodes is a comma-separated list of episodes or ranges to match. An empty<br />string matches any. |  | Optional: \{\} <br /> |
| `smartEpisode` _boolean_ | smartEpisode skips episodes older than ones already grabbed. |  | Optional: \{\} <br /> |
| `years` _string_ | years is a comma-separated list of years or ranges to match, such as<br />2018-2024. An empty string matches any. |  | Optional: \{\} <br /> |
| `months` _string_ | months is a comma-separated list of months to match. An empty string matches any. |  | Optional: \{\} <br /> |
| `days` _string_ | days is a comma-separated list of days to match. An empty string matches any. |  | Optional: \{\} <br /> |
| `freeleech` _boolean_ | freeleech matches only freeleech releases. |  | Optional: \{\} <br /> |
| `freeleechPercent` _string_ | freeleechPercent is the freeleech percentages to match, such as<br />50%,75%-100%. An empty string matches any. |  | Optional: \{\} <br /> |
| `maxDownloads` _integer_ | maxDownloads caps how many releases the filter grabs per maxDownloadsUnit. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `maxDownloadsUnit` _string_ | maxDownloadsUnit is the period maxDownloads counts over. |  | Enum: [MINUTE HOUR DAY WEEK MONTH EVER] <br />Optional: \{\} <br /> |
| `minSeeders` _integer_ | minSeeders is the fewest seeders a release may have. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `maxSeeders` _integer_ | maxSeeders is the most seeders a release may have. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `minLeechers` _integer_ | minLeechers is the fewest leechers a release may have. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `maxLeechers` _integer_ | maxLeechers is the most leechers a release may have. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `exceptTags` _string array_ | exceptTags is a list of tags to skip. |  | Optional: \{\} <br /> |
| `tagsMatchLogic` _string_ | tagsMatchLogic decides whether a release needs any or all of tags. |  | Enum: [ANY ALL] <br />Optional: \{\} <br /> |
| `exceptTagsMatchLogic` _string_ | exceptTagsMatchLogic decides whether any or all of exceptTags skip a release. |  | Enum: [ANY ALL] <br />Optional: \{\} <br /> |
| `artists` _string_ | artists is a comma-separated list of artists to match. An empty string matches any. |  | Optional: \{\} <br /> |
| `albums` _string_ | albums is a comma-separated list of albums to match. An empty string matches any. |  | Optional: \{\} <br /> |
| `matchReleaseTypes` _string array_ | matchReleaseTypes is a list of music release types to match, such as Album or EP. |  | Optional: \{\} <br /> |
| `exceptReleaseTypes` _string_ | exceptReleaseTypes is a comma-separated list of music release types to skip.<br />An empty string skips none. |  | Optional: \{\} <br /> |
| `formats` _string array_ | formats is a list of audio formats to match, such as FLAC or MP3. |  | Optional: \{\} <br /> |
| `quality` _string array_ | quality is a list of audio qualities to match, such as Lossless or 320. |  | Optional: \{\} <br /> |
| `media` _string array_ | media is a list of music media to match, such as CD or WEB. |  | Optional: \{\} <br /> |
| `perfectFlac` _boolean_ | perfectFlac matches only lossless rips with a log of 100 and a cue. |  | Optional: \{\} <br /> |
| `cue` _boolean_ | cue matches only releases with a cue file. |  | Optional: \{\} <br /> |
| `log` _boolean_ | log matches only releases with a rip log. |  | Optional: \{\} <br /> |
| `logScore` _integer_ | logScore is the lowest rip log score to match. |  | Maximum: 100 <br />Minimum: 0 <br />Optional: \{\} <br /> |
| `actions` _[AutobrrFilterAction](#autobrrfilteraction) array_ | actions defines what to do when a release matches this filter. |  | Optional: \{\} <br /> |


#### AutobrrFilterAction



AutobrrFilterAction defines an action to take when a filter matches.



_Appears in:_

- [AutobrrFilter](#autobrrfilter)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name of the action. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `enabled` _boolean_ | enabled controls whether this action is active. A new action is enabled<br />unless this is false. |  | Optional: \{\} <br /> |
| `type` _string_ | type is the action type. Deluge means Deluge 2 (Autobrr's DELUGE_V2). |  | Enum: [qBittorrent Deluge Transmission rTorrent SABnzbd Sonarr Radarr Lidarr Readarr Whisparr Webhook Exec WatchFolder] <br />Required: \{\} <br /> |
| `downloadClientName` _string_ | downloadClientName names the download client to use, one declared under<br />downloadClients. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `category` _string_ | category overrides the download client's default category. An empty string<br />means no override. |  | Optional: \{\} <br /> |
| `savePath` _string_ | savePath overrides the download client's default save path. An empty string<br />means no override. |  | Optional: \{\} <br /> |
| `webhookUrl` _string_ | webhookUrl is the URL a Webhook action calls. Use webhookUrlSecretRef<br />instead when the URL holds a credential. |  | MinLength: 1 <br />Pattern: `^https?://` <br />Optional: \{\} <br /> |
| `webhookUrlSecretRef` _[SecretKeyRef](#secretkeyref)_ | webhookUrlSecretRef references a Secret containing the URL a Webhook<br />action calls. |  | Optional: \{\} <br /> |
| `execCommand` _string_ | execCommand is the command to execute (for Exec action type). |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `execArgs` _string_ | execArgs is the arguments for the exec command. An empty string means none. |  | Optional: \{\} <br /> |
| `watchFolder` _string_ | watchFolder is the folder path (for WatchFolder action type). |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `tags` _string_ | tags is a comma-separated list of tags the download client gives the<br />torrent. An empty string means none. |  | Optional: \{\} <br /> |
| `label` _string_ | label is the label the download client gives the torrent. An empty string<br />means none. |  | Optional: \{\} <br /> |
| `downloadPath` _string_ | downloadPath is where the download client keeps the torrent while it<br />downloads. An empty string leaves that to the client. |  | Optional: \{\} <br /> |
| `paused` _boolean_ | paused adds the torrent paused. |  | Optional: \{\} <br /> |
| `ignoreRules` _boolean_ | ignoreRules sends the release even when the download client is past its limits. |  | Optional: \{\} <br /> |
| `skipHashCheck` _boolean_ | skipHashCheck adds the torrent without checking existing data. |  | Optional: \{\} <br /> |
| `firstLastPiecePrio` _boolean_ | firstLastPiecePrio downloads the first and last pieces first. |  | Optional: \{\} <br /> |
| `contentLayout` _string_ | contentLayout decides whether the torrent's files go in a folder of their own. |  | Enum: [ORIGINAL SUBFOLDER_CREATE SUBFOLDER_NONE] <br />Optional: \{\} <br /> |
| `priority` _string_ | priority is where the torrent goes in the download client's queue. |  | Enum: [MAX MIN LOW NORMAL HIGH] <br />Optional: \{\} <br /> |
| `limitUploadSpeed` _integer_ | limitUploadSpeed caps the torrent's upload speed, in KiB/s. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `limitDownloadSpeed` _integer_ | limitDownloadSpeed caps the torrent's download speed, in KiB/s. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `limitRatio` _[Decimal](#decimal)_ | limitRatio is the share ratio at which the torrent stops seeding. |  | Minimum: 0 <br />Type: number <br />Optional: \{\} <br /> |
| `limitSeedTime` _integer_ | limitSeedTime is how many minutes the torrent seeds. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `reannounceSkip` _boolean_ | reannounceSkip adds the torrent without waiting for it to announce. |  | Optional: \{\} <br /> |
| `reannounceDelete` _boolean_ | reannounceDelete removes the torrent if it never announces. |  | Optional: \{\} <br /> |
| `reannounceInterval` _integer_ | reannounceInterval is how many seconds to wait between reannounce attempts. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `reannounceMaxAttempts` _integer_ | reannounceMaxAttempts is how many times to reannounce. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `webhookType` _string_ | webhookType is the webhook's content type, such as JSON. Autobrr saves it,<br />but always sends application/json. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `webhookMethod` _string_ | webhookMethod is the webhook's HTTP method. Autobrr saves it, but always<br />sends a POST. |  | Enum: [GET POST PUT PATCH DELETE] <br />Optional: \{\} <br /> |
| `webhookData` _string_ | webhookData is the body the webhook sends; Autobrr fills in its macros. An<br />empty string sends none. |  | Optional: \{\} <br /> |
| `externalDownloadClient` _string_ | externalDownloadClient is the download client, by name in Sonarr, Radarr, Lidarr or Readarr,<br />that the app sends the release to. An empty string names none. |  | Optional: \{\} <br /> |


#### AutobrrHTTPAuth



AutobrrHTTPAuth is HTTP authentication in front of a download client.



_Appears in:_

- [AutobrrDownloadClient](#autobrrdownloadclient)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _string_ | type is Basic, or Digest for an rTorrent client. Basic unless set. |  | Enum: [Basic Digest] <br />Optional: \{\} <br /> |
| `usernameSecretRef` _[SecretKeyRef](#secretkeyref)_ | usernameSecretRef references a Secret containing the username. |  | Required: \{\} <br /> |
| `passwordSecretRef` _[SecretKeyRef](#secretkeyref)_ | passwordSecretRef references a Secret containing the password. |  | Required: \{\} <br /> |


#### AutobrrIRCChannel



AutobrrIRCChannel defines an IRC channel to monitor.



_Appears in:_

- [AutobrrIRCNetwork](#autobrrircnetwork)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the channel name (e.g., "#announce"). |  | MinLength: 1 <br />Required: \{\} <br /> |
| `passwordSecretRef` _[SecretKeyRef](#secretkeyref)_ | passwordSecretRef references a Secret containing the channel password/key. |  | Optional: \{\} <br /> |


#### AutobrrIRCNetwork



AutobrrIRCNetwork defines an IRC network connection for announce monitoring.



_Appears in:_

- [AutobrrSpec](#autobrrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name of the IRC network. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `enabled` _boolean_ | enabled controls whether this IRC network connection is active. A new<br />network is enabled unless this is false. |  | Optional: \{\} <br /> |
| `server` _string_ | server is the IRC server address (e.g., "irc.example.com"). |  | MinLength: 1 <br />Required: \{\} <br /> |
| `port` _integer_ | port is the IRC server port. |  | Maximum: 65535 <br />Minimum: 1 <br />Required: \{\} <br /> |
| `tls` _boolean_ | tls enables TLS for the IRC connection. |  | Optional: \{\} <br /> |
| `nick` _string_ | nick is the IRC nickname to use. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `authMechanism` _string_ | authMechanism is the authentication mechanism (SASL_PLAIN, NickServ, None).<br />A new network uses None unless this is set. |  | Enum: [SASL_PLAIN NickServ None] <br />Optional: \{\} <br /> |
| `authAccountSecretRef` _[SecretKeyRef](#secretkeyref)_ | authAccountSecretRef references a Secret containing the auth account name. |  | Optional: \{\} <br /> |
| `authPasswordSecretRef` _[SecretKeyRef](#secretkeyref)_ | authPasswordSecretRef references a Secret containing the auth password. |  | Optional: \{\} <br /> |
| `inviteCommand` _string_ | inviteCommand is the IRC command to send to request channel invites. An<br />empty string sends none. |  | Optional: \{\} <br /> |
| `proxyName` _string_ | proxyName names the proxy the network connects through. An empty string<br />means no proxy. |  | Optional: \{\} <br /> |
| `serverPasswordSecretRef` _[SecretKeyRef](#secretkeyref)_ | serverPasswordSecretRef references a Secret containing the server<br />password, which some networks and bouncers ask for when connecting. |  | Optional: \{\} <br /> |
| `bouncerAddress` _string_ | bouncerAddress is the host:port of a bouncer, such as ZNC, that the<br />network connects through instead of server and port. An empty string means<br />no bouncer. |  | Optional: \{\} <br /> |
| `botMode` _boolean_ | botMode marks the connection as a bot, IRCv3 bot mode, on networks that<br />support it. |  | Optional: \{\} <br /> |
| `channels` _[AutobrrIRCChannel](#autobrrircchannel) array_ | channels defines the IRC channels to join. |  | Optional: \{\} <br /> |


#### AutobrrIndexer



AutobrrIndexer defines an indexer/tracker connection in Autobrr.



_Appears in:_

- [AutobrrSpec](#autobrrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name of the indexer. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `enabled` _boolean_ | enabled controls whether this indexer is active. A new indexer is enabled<br />unless this is false. |  | Optional: \{\} <br /> |
| `identifier` _string_ | identifier is the Autobrr indexer definition, such as "ipt" or "btn", or<br />"torznab", "newznab" or "rss" for an indexer that a feed reads from. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `baseUrl` _string_ | baseUrl is the tracker's site URL. It defaults to the definition's first URL. |  | MinLength: 1 <br />Pattern: `^https?://` <br />Optional: \{\} <br /> |
| `proxyName` _string_ | proxyName names the proxy the indexer, and a feed on it, connects<br />through. An empty string means no proxy. |  | Optional: \{\} <br /> |
| `settings` _[ConfigField](#configfield) array_ | settings are the definition's settings, such as passkey or rsskey. |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |


#### AutobrrNotification



AutobrrNotification sends Autobrr's events to a service such as Discord.



_Appears in:_

- [AutobrrSpec](#autobrrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name identifies the notification. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `type` _string_ | type is the service. Webhook needs Autobrr 1.72.0 or later, and Bark<br />1.89.0 or later. |  | Enum: [Discord Notifiarr Pushover Slack Telegram Gotify Ntfy LunaSea Shoutrrr Webhook Bark] <br />Required: \{\} <br /> |
| `enabled` _boolean_ | enabled turns the notification on. A new notification is enabled unless<br />this is false. |  | Optional: \{\} <br /> |
| `events` _string array_ | events are the events it sends. |  | items:Enum: [pushApproved pushRejected pushError ircDisconnected ircReconnected ircUnhealthy ircHealthy listRefreshSuccess listRefreshError feedRefreshSuccess feedRefreshError releaseNew appUpdateAvailable] <br />Optional: \{\} <br /> |
| `options` _[ConfigField](#configfield) array_ | options are the service's settings under Autobrr's names: webhook,<br />token, api_key, channel, host, username, password, title, icon, rooms,<br />targets, devices, priority, topic, sound, method and headers; method and<br />headers need Autobrr 1.72.0 or later. Take secrets from a Secret with<br />valueFrom. |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |


#### AutobrrProxy



AutobrrProxy is a proxy Autobrr can connect through.



_Appears in:_

- [AutobrrSpec](#autobrrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name identifies the proxy. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `type` _string_ | type is the proxy protocol. |  | Enum: [Socks5 HTTP] <br />Required: \{\} <br /> |
| `addr` _string_ | addr is the proxy's address, such as socks5://proxy:1080. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `enabled` _boolean_ | enabled turns the proxy on. A new proxy is enabled unless this is false. |  | Optional: \{\} <br /> |
| `usernameSecretRef` _[SecretKeyRef](#secretkeyref)_ | usernameSecretRef references a Secret containing the proxy's username. |  | Optional: \{\} <br /> |
| `passwordSecretRef` _[SecretKeyRef](#secretkeyref)_ | passwordSecretRef references a Secret containing the proxy's password. |  | Optional: \{\} <br /> |
| `timeout` _integer_ | timeout is how long a connection through the proxy may take, in seconds. |  | Minimum: 1 <br />Optional: \{\} <br /> |


#### AutobrrSpec



AutobrrSpec defines the desired state of Autobrr.



_Appears in:_

- [Autobrr](#autobrr)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `connection` _[AppConnection](#appconnection)_ | connection defines how to connect to the Autobrr instance. |  | Required: \{\} <br /> |
| `reconcile` _[ReconcileConfig](#reconcileconfig)_ | reconcile configures reconciliation behavior (e.g., sync interval). |  | Optional: \{\} <br /> |
| `downloadClients` _[AutobrrDownloadClient](#autobrrdownloadclient) array_ | downloadClients defines download client connections in Autobrr. |  | Optional: \{\} <br /> |
| `indexers` _[AutobrrIndexer](#autobrrindexer) array_ | indexers defines indexer/tracker connections. |  | Optional: \{\} <br /> |
| `ircNetworks` _[AutobrrIRCNetwork](#autobrrircnetwork) array_ | ircNetworks defines IRC network connections for announce channel monitoring. |  | Optional: \{\} <br /> |
| `feeds` _[AutobrrFeed](#autobrrfeed) array_ | feeds defines RSS/Torznab feed sources. |  | Optional: \{\} <br /> |
| `filters` _[AutobrrFilter](#autobrrfilter) array_ | filters defines release filters with match criteria and actions. |  | Optional: \{\} <br /> |
| `notifications` _[AutobrrNotification](#autobrrnotification) array_ | notifications defines where Autobrr sends its events, matched by name. |  | Optional: \{\} <br /> |
| `lists` _[AutobrrTitleList](#autobrrtitlelist) array_ | lists feed titles into filters from Sonarr, Radarr, Trakt, MDBList and<br />other sources, matched by name. Changing a list that has never refreshed<br />needs Autobrr 1.84.0 or later. |  | Optional: \{\} <br /> |
| `proxies` _[AutobrrProxy](#autobrrproxy) array_ | proxies defines proxies, matched by name. |  | Optional: \{\} <br /> |


#### AutobrrStatus



AutobrrStatus defines the observed state of Autobrr.

_Validation:_

- MinProperties: 1

_Appears in:_

- [Autobrr](#autobrr)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | conditions represent the current state of the resource. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | observedGeneration is the most recent generation observed. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `differences` _[Difference](#difference) array_ | differences is the plan from the latest observe pass. When Ready is false,<br />the plan may cover only the sections that were successfully compared. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `differencesTruncated` _boolean_ | differencesTruncated indicates the observe plan exceeded the reporting limit. |  | Optional: \{\} <br /> |
| `lastSyncTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | lastSyncTime is the timestamp of the last successful reconciliation. |  | Optional: \{\} <br /> |
| `managedResources` _[ManagedResource](#managedresource) array_ | managedResources records the items the operator created, keyed by<br />resource type. Prune and deletion only remove items listed here, so<br />items created outside the operator are never deleted. |  | Optional: \{\} <br /> |
| `appUrl` _string_ | appUrl is the address of the app managedResources belongs to, as the<br />last pass reached it. A pass that reaches a different address starts<br />with nothing owned, so prune and deletion never touch another app's<br />items of the same names. |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### AutobrrTitleList



AutobrrTitleList feeds the titles from a source into filters.



_Appears in:_

- [AutobrrSpec](#autobrrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name identifies the list. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `type` _string_ | type is the source. |  | Enum: [Sonarr Radarr Lidarr Readarr Whisparr MDBList Metacritic Plaintext Trakt Steam AniList] <br />Required: \{\} <br /> |
| `enabled` _boolean_ | enabled turns the list on. A new list is enabled unless this is false. |  | Optional: \{\} <br /> |
| `downloadClientName` _string_ | downloadClientName names the download client a Sonarr, Radarr, Lidarr,<br />Readarr or Whisparr list reads from. Those types need it. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `url` _string_ | url is the list's address. The MDBList, Metacritic, Plaintext, Trakt,<br />Steam and AniList types need it. |  | MinLength: 1 <br />Pattern: `^https?://` <br />Optional: \{\} <br /> |
| `apiKeySecretRef` _[SecretKeyRef](#secretkeyref)_ | apiKeySecretRef references a Secret containing the list's API key, for<br />the types that take one. |  | Optional: \{\} <br /> |
| `filterNames` _string array_ | filterNames names the filters the list's titles go into. |  | MinItems: 1 <br />items:MinLength: 1 <br />Required: \{\} <br /> |
| `matchRelease` _boolean_ | matchRelease matches the titles against release names rather than show<br />or movie names. |  | Optional: \{\} <br /> |
| `tagsIncluded` _string array_ | tagsIncluded keeps only the items with one of these tags. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |
| `tagsExcluded` _string array_ | tagsExcluded leaves out the items with one of these tags. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |
| `includeUnmonitored` _boolean_ | includeUnmonitored includes items that aren't monitored. |  | Optional: \{\} <br /> |
| `includeAlternateTitles` _boolean_ | includeAlternateTitles includes each item's alternate titles. |  | Optional: \{\} <br /> |
| `includeYear` _boolean_ | includeYear adds the year to each title. |  | Optional: \{\} <br /> |
| `skipCleanSanitize` _boolean_ | skipCleanSanitize keeps the titles as the source gives them. |  | Optional: \{\} <br /> |


#### Bazarr



Bazarr configures a Bazarr instance the operator connects to.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `arrchitect.dev/v1alpha1` | | |
| `kind` _string_ | `Bazarr` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[BazarrSpec](#bazarrspec)_ | spec is the desired state of the Bazarr. |  | Required: \{\} <br /> |
| `status` _[BazarrStatus](#bazarrstatus)_ | status is the observed state of the Bazarr. |  | MinProperties: 1 <br />Optional: \{\} <br /> |


#### BazarrAppConnection



BazarrAppConnection defines a connection to a Sonarr or Radarr instance from Bazarr.

_Validation:_

- MinProperties: 1

_Appears in:_

- [BazarrSpec](#bazarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `appRef` _[AppRef](#appref)_ | appRef names the application's resource, whose connection is used in<br />place of host, port, baseUrl, ssl and apiKeySecretRef. |  | Optional: \{\} <br /> |
| `host` _string_ | host is the hostname or IP of the application. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `port` _integer_ | port is the port of the application. |  | Maximum: 65535 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `baseUrl` _string_ | baseUrl is the URL base path of the application, such as /sonarr. An empty<br />string means none. |  | Optional: \{\} <br /> |
| `ssl` _boolean_ | ssl enables HTTPS connections to the application. |  | Optional: \{\} <br /> |
| `apiKeySecretRef` _[SecretKeyRef](#secretkeyref)_ | apiKeySecretRef references a Secret containing the application's API key. |  | Optional: \{\} <br /> |
| `httpTimeout` _integer_ | httpTimeout is the HTTP request timeout in seconds. |  | Enum: [60 120 180 240 300 600] <br />Optional: \{\} <br /> |
| `fullUpdate` _string_ | fullUpdate controls how often a full library sync is performed. |  | Enum: [Daily Weekly Manually] <br />Optional: \{\} <br /> |
| `onlyMonitored` _boolean_ | onlyMonitored limits subtitle searches to monitored items only. |  | Optional: \{\} <br /> |
| `syncInterval` _integer_ | syncInterval is how often, in minutes, Bazarr syncs the library. |  | Enum: [15 60 180 360 720 1440 10080] <br />Optional: \{\} <br /> |
| `excludedTags` _string array_ | excludedTags leaves out items with any of these tags. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |
| `excludedSeriesTypes` _string array_ | excludedSeriesTypes leaves out series of these types. Only applicable<br />when used with Sonarr. |  | items:Enum: [standard anime daily] <br />Optional: \{\} <br /> |
| `excludeSeasonZero` _boolean_ | excludeSeasonZero leaves out specials. Only applicable when used with Sonarr. |  | Optional: \{\} <br /> |


#### BazarrGeneral



BazarrGeneral configures general Bazarr settings.



_Appears in:_

- [BazarrSpec](#bazarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `useSonarr` _boolean_ | useSonarr enables the Sonarr integration. |  | Optional: \{\} <br /> |
| `useRadarr` _boolean_ | useRadarr enables the Radarr integration. |  | Optional: \{\} <br /> |
| `minimumScore` _integer_ | minimumScore is the minimum subtitle match score for series. |  | Maximum: 100 <br />Minimum: 0 <br />Optional: \{\} <br /> |
| `minimumScoreMovie` _integer_ | minimumScoreMovie is the minimum subtitle match score for movies. |  | Maximum: 100 <br />Minimum: 0 <br />Optional: \{\} <br /> |
| `useScenename` _boolean_ | useScenename uses scene names for subtitle searching. |  | Optional: \{\} <br /> |
| `usePostprocessing` _boolean_ | usePostprocessing enables post-processing of downloaded subtitles. |  | Optional: \{\} <br /> |
| `adaptiveSearching` _boolean_ | adaptiveSearching enables adaptive searching for subtitles. |  | Optional: \{\} <br /> |
| `multithreading` _boolean_ | multithreading enables multithreaded subtitle downloading. |  | Optional: \{\} <br /> |
| `chmodEnabled` _boolean_ | chmodEnabled enables setting file permissions on subtitle files. |  | Optional: \{\} <br /> |
| `upgradeSubs` _boolean_ | upgradeSubs enables automatic subtitle upgrades when better ones are found. |  | Optional: \{\} <br /> |
| `upgradeFrequency` _integer_ | upgradeFrequency is how often, in hours, Bazarr looks for better<br />subtitles. 876000, a hundred years, is how Bazarr turns it off. |  | Enum: [6 12 24 168 876000] <br />Optional: \{\} <br /> |
| `daysToUpgradeSubs` _integer_ | daysToUpgradeSubs is how many days back Bazarr looks for subtitles to upgrade. |  | Maximum: 30 <br />Minimum: 0 <br />Optional: \{\} <br /> |
| `upgradeManual` _boolean_ | upgradeManual also upgrades subtitles that were downloaded or translated by hand. |  | Optional: \{\} <br /> |
| `wantedSearchFrequency` _integer_ | wantedSearchFrequency is how often, in hours, Bazarr searches for missing<br />episode subtitles. 876000, a hundred years, is how Bazarr turns it off. |  | Enum: [6 12 24 168 876000] <br />Optional: \{\} <br /> |
| `wantedSearchFrequencyMovie` _integer_ | wantedSearchFrequencyMovie is how often, in hours, Bazarr searches for<br />missing movie subtitles. 876000, a hundred years, is how Bazarr turns it off. |  | Enum: [6 12 24 168 876000] <br />Optional: \{\} <br /> |
| `adaptiveSearchingDelay` _string_ | adaptiveSearchingDelay is how long after the first search adaptiveSearching<br />starts searching less often. |  | Enum: [1w 2w 3w 4w] <br />Optional: \{\} <br /> |
| `adaptiveSearchingDelta` _string_ | adaptiveSearchingDelta is how often adaptiveSearching searches once it<br />searches less often. |  | Enum: [3d 1w 2w 3w 4w] <br />Optional: \{\} <br /> |
| `seriesTagEnabled` _boolean_ | seriesTagEnabled gives a series the language profile whose tag matches<br />one of its Sonarr tags. |  | Optional: \{\} <br /> |
| `movieTagEnabled` _boolean_ | movieTagEnabled gives a movie the language profile whose tag matches one<br />of its Radarr tags. |  | Optional: \{\} <br /> |
| `removeProfileTags` _string array_ | removeProfileTags lists Sonarr and Radarr tags that take a series' or<br />movie's language profile away when seriesTagEnabled or movieTagEnabled is on. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |
| `utf8Encode` _boolean_ | utf8Encode encodes subtitles to UTF-8. |  | Optional: \{\} <br /> |
| `ignorePgsSubs` _boolean_ | ignorePgsSubs ignores PGS (image-based) subtitles. |  | Optional: \{\} <br /> |
| `ignoreVobsubSubs` _boolean_ | ignoreVobsubSubs ignores VobSub (image-based) subtitles. |  | Optional: \{\} <br /> |
| `ignoreAssSubs` _boolean_ | ignoreAssSubs ignores ASS/SSA subtitles. |  | Optional: \{\} <br /> |
| `embeddedSubtitlesParser` _string_ | embeddedSubtitlesParser is the parser used for embedded subtitles. |  | Enum: [ffprobe mediainfo] <br />Optional: \{\} <br /> |
| `hiExtension` _string_ | hiExtension is the file extension used for hearing-impaired subtitle files. |  | Enum: [hi cc sdh] <br />Optional: \{\} <br /> |
| `pathMappings` _[BazarrPathMapping](#bazarrpathmapping) array_ | pathMappings translate Sonarr's paths into the paths Bazarr sees the same<br />files at. Bazarr separates the two with a comma, so neither may have one. |  | Optional: \{\} <br /> |
| `pathMappingsMovie` _[BazarrPathMapping](#bazarrpathmapping) array_ | pathMappingsMovie translate Radarr's paths into the paths Bazarr sees the<br />same files at. |  | Optional: \{\} <br /> |
| `seriesDefaultProfileName` _string_ | seriesDefaultProfileName is the language profile, by name, that new series<br />get. Setting it turns the default on, and an empty string turns it off. |  | Optional: \{\} <br /> |
| `movieDefaultProfileName` _string_ | movieDefaultProfileName is the language profile, by name, that new movies<br />get. Setting it turns the default on, and an empty string turns it off. |  | Optional: \{\} <br /> |
| `useEmbeddedSubs` _boolean_ | useEmbeddedSubs counts subtitles embedded in the media file as present. |  | Optional: \{\} <br /> |
| `subfolder` _string_ | subfolder is where subtitles are saved: next to the media file, in a<br />folder relative to it, or in an absolute folder. |  | Enum: [current relative absolute] <br />Optional: \{\} <br /> |
| `subfolderCustom` _string_ | subfolderCustom is the folder subfolder relative or absolute saves to. An<br />empty string saves next to the media file. |  | Optional: \{\} <br /> |
| `chmod` _string_ | chmod is the octal permissions chmodEnabled sets on subtitle files, such as 0640. |  | MinLength: 1 <br />Pattern: `^0?[0-7]\{3\}$` <br />Optional: \{\} <br /> |
| `postprocessingCmd` _string_ | postprocessingCmd is the command usePostprocessing runs after a subtitle<br />is downloaded. An empty string means none. |  | Optional: \{\} <br /> |
| `usePostprocessingThreshold` _boolean_ | usePostprocessingThreshold runs postprocessingCmd for an episode subtitle<br />only when its score is below postprocessingThreshold. |  | Optional: \{\} <br /> |
| `postprocessingThreshold` _integer_ | postprocessingThreshold is the episode subtitle score, in percent, below<br />which postprocessingCmd runs. |  | Maximum: 100 <br />Minimum: 0 <br />Optional: \{\} <br /> |
| `usePostprocessingThresholdMovie` _boolean_ | usePostprocessingThresholdMovie runs postprocessingCmd for a movie<br />subtitle only when its score is below postprocessingThresholdMovie. |  | Optional: \{\} <br /> |
| `postprocessingThresholdMovie` _integer_ | postprocessingThresholdMovie is the movie subtitle score, in percent,<br />below which postprocessingCmd runs. |  | Maximum: 100 <br />Minimum: 0 <br />Optional: \{\} <br /> |


#### BazarrJellyfin



BazarrJellyfin connects Bazarr to Jellyfin and names the libraries it
refreshes items in.



_Appears in:_

- [BazarrSpec](#bazarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `appRef` _[AppRef](#appref)_ | appRef names the Jellyfin resource whose connection URL and API key are<br />used in place of url and apiKeySecretRef. That resource must set its<br />connection's apiKeySecretRef. |  | Optional: \{\} <br /> |
| `url` _string_ | url is the Jellyfin URL as Bazarr reaches it (e.g., http://jellyfin.media.svc.cluster.local:8096). |  | MinLength: 1 <br />Pattern: `^https?://` <br />Optional: \{\} <br /> |
| `apiKeySecretRef` _[SecretKeyRef](#secretkeyref)_ | apiKeySecretRef references a Secret containing a Jellyfin API key. |  | Optional: \{\} <br /> |
| `movieLibraryNames` _string array_ | movieLibraryNames names the Jellyfin movie libraries Bazarr finds a movie<br />in, and turns on refreshing a movie whose subtitles change. An empty list<br />turns that off. Left out, Bazarr keeps its movie library settings. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |
| `seriesLibraryNames` _string array_ | seriesLibraryNames names the Jellyfin TV libraries Bazarr finds a series in,<br />and turns on refreshing an episode whose subtitles change. An empty list<br />turns that off. Left out, Bazarr keeps its series library settings. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |
| `refreshMethod` _string_ | refreshMethod is how Bazarr tells Jellyfin: immediate refreshes the item<br />at once, and async reports the changed file for Jellyfin to pick up with<br />other changes. |  | Enum: [immediate async] <br />Optional: \{\} <br /> |


#### BazarrLanguageItem



BazarrLanguageItem defines a language entry within a language profile.



_Appears in:_

- [BazarrLanguageProfile](#bazarrlanguageprofile)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `language` _string_ | language is the ISO 639-1 language code. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `hi` _boolean_ | hi indicates whether hearing-impaired subtitles are preferred. |  | Optional: \{\} <br /> |
| `forced` _boolean_ | forced indicates whether forced subtitles are preferred. |  | Optional: \{\} <br /> |
| `audioExclude` _boolean_ | audioExclude excludes this language if audio already matches. |  | Optional: \{\} <br /> |
| `audioOnlyInclude` _boolean_ | audioOnlyInclude wants this language only when the media has an audio<br />track in it. |  | Optional: \{\} <br /> |


#### BazarrLanguageProfile



BazarrLanguageProfile defines a language profile for subtitle selection.



_Appears in:_

- [BazarrLanguages](#bazarrlanguages)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `profileId` _integer_ | profileId is the ID Bazarr saves the profile under. Series and movies<br />keep their profile by this ID, so it stays the same when the name<br />changes. |  | Minimum: 1 <br />Required: \{\} <br /> |
| `name` _string_ | name is the display name of the language profile. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `items` _[BazarrLanguageItem](#bazarrlanguageitem) array_ | items defines the language items in this profile. |  | Optional: \{\} <br /> |
| `cutoff` _string_ | cutoff is the item whose subtitle ends the search for the others, named<br />as Bazarr shows it: the language code, with :hi or :forced for such an<br />item, such as en or en:hi. any ends it at whichever item is found first,<br />and none searches for every item. |  | MaxLength: 32 <br />MinLength: 1 <br />Optional: \{\} <br /> |
| `mustContain` _string array_ | mustContain lists words or regular expressions one of which a<br />subtitle's release information must contain. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |
| `mustNotContain` _string array_ | mustNotContain lists words or regular expressions that rule out a<br />subtitle whose release information contains one, ignoring case. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |
| `originalFormat` _boolean_ | originalFormat keeps downloaded subtitles in their own format instead<br />of converting them. |  | Optional: \{\} <br /> |
| `tag` _string_ | tag is the Sonarr or Radarr tag that gives a series or movie this<br />profile when general.seriesTagEnabled or movieTagEnabled is on. An empty<br />string means none. |  | Pattern: `^[a-zA-Z0-9-]*$` <br />Optional: \{\} <br /> |


#### BazarrLanguages



BazarrLanguages configures language settings and profiles.



_Appears in:_

- [BazarrSpec](#bazarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _string array_ | enabled is the list of enabled subtitle languages as ISO 639-1 codes. |  | Optional: \{\} <br /> |
| `profiles` _[BazarrLanguageProfile](#bazarrlanguageprofile) array_ | profiles defines language profiles for subtitle selection, one per<br />profileId. |  | Optional: \{\} <br /> |


#### BazarrNotification



BazarrNotification sets up one of Bazarr's notification providers.

_Validation:_

- MinProperties: 2

_Appears in:_

- [BazarrSpec](#bazarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the provider, as Bazarr lists it, such as Discord or Telegram. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `enabled` _boolean_ | enabled turns the provider on. |  | Optional: \{\} <br /> |
| `urlSecretRef` _[SecretKeyRef](#secretkeyref)_ | urlSecretRef references a Secret containing the provider's Apprise URL,<br />such as discord://webhook_id/webhook_token. |  | Optional: \{\} <br /> |


#### BazarrPathMapping



BazarrPathMapping translates a path Sonarr or Radarr reports into the path
Bazarr reads the same file at.



_Appears in:_

- [BazarrGeneral](#bazarrgeneral)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `remotePath` _string_ | remotePath is the path as Sonarr or Radarr reports it. |  | MinLength: 1 <br />Pattern: `^[^,]+$` <br />Required: \{\} <br /> |
| `localPath` _string_ | localPath is the path inside the Bazarr container. |  | MinLength: 1 <br />Pattern: `^[^,]+$` <br />Required: \{\} <br /> |


#### BazarrProvider



BazarrProvider defines a subtitle provider configuration.



_Appears in:_

- [BazarrSpec](#bazarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the provider key (e.g., opensubtitlescom, addic7ed). |  | MinLength: 1 <br />Required: \{\} <br /> |
| `enabled` _boolean_ | enabled turns the provider on or off, and defaults to on. Taking a<br />provider out of the list doesn't turn it off. |  | Optional: \{\} <br /> |
| `settings` _[ConfigField](#configfield) array_ | settings are the provider's settings, each a text value or read from a<br />Secret in the resource's namespace, such as a password or API key. |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |


#### BazarrSpec



BazarrSpec defines the desired state of Bazarr.



_Appears in:_

- [Bazarr](#bazarr)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `connection` _[AppConnection](#appconnection)_ | connection defines how to connect to the Bazarr instance. |  | Required: \{\} <br /> |
| `reconcile` _[ReconcileConfig](#reconcileconfig)_ | reconcile configures reconciliation behavior (e.g., sync interval). |  | Optional: \{\} <br /> |
| `general` _[BazarrGeneral](#bazarrgeneral)_ | general configures general Bazarr settings. |  | Optional: \{\} <br /> |
| `sonarr` _[BazarrAppConnection](#bazarrappconnection)_ | sonarr connects Bazarr to Sonarr. |  | MinProperties: 1 <br />Optional: \{\} <br /> |
| `radarr` _[BazarrAppConnection](#bazarrappconnection)_ | radarr connects Bazarr to Radarr. |  | MinProperties: 1 <br />Optional: \{\} <br /> |
| `jellyfin` _[BazarrJellyfin](#bazarrjellyfin)_ | jellyfin has Bazarr refresh a movie or episode in Jellyfin after its<br />subtitles change, so they show without waiting for a library scan.<br />Setting it turns Bazarr's Jellyfin integration on. Needs Bazarr 1.6.0 or<br />later. |  | Optional: \{\} <br /> |
| `subSync` _[BazarrSubSync](#bazarrsubsync)_ | subSync configures subtitle synchronization settings. |  | Optional: \{\} <br /> |
| `notifications` _[BazarrNotification](#bazarrnotification) array_ | notifications sets up Bazarr's notification providers, matched by name.<br />Bazarr lists every provider Apprise supports, and one left out keeps its<br />settings. |  | MinProperties: 2 <br />Optional: \{\} <br /> |
| `providers` _[BazarrProvider](#bazarrprovider) array_ | providers sets up subtitle providers, matched by name. One left out keeps<br />its settings, and stays on or off as Bazarr has it. |  | Optional: \{\} <br /> |
| `languages` _[BazarrLanguages](#bazarrlanguages)_ | languages configures language settings and profiles. |  | Optional: \{\} <br /> |


#### BazarrStatus



BazarrStatus defines the observed state of Bazarr.

_Validation:_

- MinProperties: 1

_Appears in:_

- [Bazarr](#bazarr)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | conditions represent the current state of the resource. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | observedGeneration is the most recent generation observed. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `differences` _[Difference](#difference) array_ | differences is the plan from the latest observe pass. When Ready is false,<br />the plan may cover only the sections that were successfully compared. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `differencesTruncated` _boolean_ | differencesTruncated indicates the observe plan exceeded the reporting limit. |  | Optional: \{\} <br /> |
| `lastSyncTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | lastSyncTime is the timestamp of the last successful reconciliation. |  | Optional: \{\} <br /> |
| `managedResources` _[ManagedResource](#managedresource) array_ | managedResources records the items the operator created, keyed by<br />resource type. Prune and deletion only remove items listed here, so<br />items created outside the operator are never deleted. |  | Optional: \{\} <br /> |
| `appUrl` _string_ | appUrl is the address of the app managedResources belongs to, as the<br />last pass reached it. A pass that reaches a different address starts<br />with nothing owned, so prune and deletion never touch another app's<br />items of the same names. |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### BazarrSubSync



BazarrSubSync configures subtitle synchronization settings.



_Appears in:_

- [BazarrSpec](#bazarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `useSubsync` _boolean_ | useSubsync enables automatic subtitle synchronization. |  | Optional: \{\} <br /> |
| `useSubsyncThreshold` _boolean_ | useSubsyncThreshold enables a score threshold for series subtitle sync. |  | Optional: \{\} <br /> |
| `subsyncThreshold` _integer_ | subsyncThreshold is the minimum score threshold for series subtitle sync. |  | Maximum: 100 <br />Minimum: 0 <br />Optional: \{\} <br /> |
| `useSubsyncMovieThreshold` _boolean_ | useSubsyncMovieThreshold enables a score threshold for movie subtitle sync. |  | Optional: \{\} <br /> |
| `subsyncMovieThreshold` _integer_ | subsyncMovieThreshold is the minimum score threshold for movie subtitle sync. |  | Maximum: 100 <br />Minimum: 0 <br />Optional: \{\} <br /> |


#### ConfigField



ConfigField is a named field of a provider's configuration. It sets value
or valueFrom, and not both.

_Validation:_

- MaxProperties: 2
- MinProperties: 2

_Appears in:_

- [AutobrrIndexer](#autobrrindexer)
- [AutobrrNotification](#autobrrnotification)
- [BazarrProvider](#bazarrprovider)
- [DownloadClient](#downloadclient)
- [ImportList](#importlist)
- [Indexer](#indexer)
- [LidarrDownloadClientSpec](#lidarrdownloadclientspec)
- [LidarrImportList](#lidarrimportlist)
- [LidarrIndexerSpec](#lidarrindexerspec)
- [LidarrNotification](#lidarrnotification)
- [MaintainerrNotification](#maintainerrnotification)
- [Notification](#notification)
- [ProwlarrDownloadClient](#prowlarrdownloadclient)
- [ProwlarrIndexer](#prowlarrindexer)
- [ProwlarrNotification](#prowlarrnotification)
- [RadarrDownloadClientSpec](#radarrdownloadclientspec)
- [RadarrImportList](#radarrimportlist)
- [RadarrIndexerSpec](#radarrindexerspec)
- [RadarrNotification](#radarrnotification)
- [ReadarrDownloadClientSpec](#readarrdownloadclientspec)
- [ReadarrImportList](#readarrimportlist)
- [ReadarrIndexerSpec](#readarrindexerspec)
- [ReadarrNotification](#readarrnotification)
- [SeerrNotificationAgent](#seerrnotificationagent)
- [SonarrDownloadClientSpec](#sonarrdownloadclientspec)
- [SonarrImportList](#sonarrimportlist)
- [SonarrIndexerSpec](#sonarrindexerspec)
- [SonarrNotification](#sonarrnotification)
- [TdarrVariables](#tdarrvariables)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the field name. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `value` _[FieldValue](#fieldvalue)_ | value is the field value: a string, number, boolean or list. An empty<br />string clears text and unsets an optional number, such as a seed ratio. |  | Type:  <br />Optional: \{\} <br /> |
| `valueFrom` _[ValueSource](#valuesource)_ | valueFrom reads the field value from a source. |  | Optional: \{\} <br /> |


#### ConfigStatus



ConfigStatus holds the status fields every resource reports.



_Appears in:_

- [AutobrrStatus](#autobrrstatus)
- [BazarrStatus](#bazarrstatus)
- [FlareSolverrStatus](#flaresolverrstatus)
- [JellyfinStatus](#jellyfinstatus)
- [LidarrDownloadClientStatus](#lidarrdownloadclientstatus)
- [LidarrIndexerStatus](#lidarrindexerstatus)
- [LidarrStatus](#lidarrstatus)
- [MaintainerrStatus](#maintainerrstatus)
- [PlexStatus](#plexstatus)
- [ProwlarrStatus](#prowlarrstatus)
- [QBittorrentStatus](#qbittorrentstatus)
- [RadarrDownloadClientStatus](#radarrdownloadclientstatus)
- [RadarrIndexerStatus](#radarrindexerstatus)
- [RadarrStatus](#radarrstatus)
- [ReadarrDownloadClientStatus](#readarrdownloadclientstatus)
- [ReadarrIndexerStatus](#readarrindexerstatus)
- [ReadarrStatus](#readarrstatus)
- [SabnzbdStatus](#sabnzbdstatus)
- [SeerrStatus](#seerrstatus)
- [SonarrDownloadClientStatus](#sonarrdownloadclientstatus)
- [SonarrIndexerStatus](#sonarrindexerstatus)
- [SonarrStatus](#sonarrstatus)
- [TdarrStatus](#tdarrstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | conditions represent the current state of the resource. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | observedGeneration is the most recent generation observed. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `differences` _[Difference](#difference) array_ | differences is the plan from the latest observe pass. When Ready is false,<br />the plan may cover only the sections that were successfully compared. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `differencesTruncated` _boolean_ | differencesTruncated indicates the observe plan exceeded the reporting limit. |  | Optional: \{\} <br /> |
| `lastSyncTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | lastSyncTime is the timestamp of the last successful reconciliation. |  | Optional: \{\} <br /> |
| `managedResources` _[ManagedResource](#managedresource) array_ | managedResources records the items the operator created, keyed by<br />resource type. Prune and deletion only remove items listed here, so<br />items created outside the operator are never deleted. |  | Optional: \{\} <br /> |
| `appUrl` _string_ | appUrl is the address of the app managedResources belongs to, as the<br />last pass reached it. A pass that reaches a different address starts<br />with nothing owned, so prune and deletion never touch another app's<br />items of the same names. |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### CustomFormat



CustomFormat defines a custom format with matching specifications.
Custom formats score releases based on matching conditions and are used
within quality profiles to guide upgrade decisions.



_Appears in:_

- [LidarrSpec](#lidarrspec)
- [RadarrSpec](#radarrspec)
- [ReadarrSpec](#readarrspec)
- [SonarrSpec](#sonarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name of the custom format. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `includeCustomFormatWhenRenaming` _boolean_ | includeCustomFormatWhenRenaming includes this format's name in renamed filenames<br />via the \{Custom Formats\} naming token. |  | Optional: \{\} <br /> |
| `specifications` _[CustomFormatSpecification](#customformatspecification) array_ | specifications defines the matching conditions for this custom format.<br />A release matches if all required specs match and at least one non-required spec matches. |  | Optional: \{\} <br /> |


#### CustomFormatSpecification



CustomFormatSpecification defines a single matching condition within a custom format.



_Appears in:_

- [CustomFormat](#customformat)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is a human-readable label for this condition. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `implementation` _string_ | implementation is the specification type.<br />Common values: ReleaseTitleSpecification, SourceSpecification, ResolutionSpecification,<br />QualityModifierSpecification, LanguageSpecification, ReleaseGroupSpecification,<br />EditionSpecification (Radarr), ReleaseTypeSpecification (Sonarr), SizeSpecification,<br />IndexerFlagSpecification. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `negate` _boolean_ | negate inverts the match logic. If true, the spec matches when the condition is NOT met. |  | Optional: \{\} <br /> |
| `required` _boolean_ | required makes this spec mandatory. If true, the custom format only matches when<br />this spec matches. If false, this spec participates in OR logic with other non-required specs. |  | Optional: \{\} <br /> |
| `fields` _[SpecificationField](#specificationfield) array_ | fields defines the specification's configuration values.<br />Most specs have a single field named "value" (e.g., a regex pattern or enum int).<br />SizeSpecification has "min" and "max" fields (floats in GB). |  | Optional: \{\} <br /> |


#### Decimal

_Underlying type:_ _string_

Decimal is a number that may have a fractional part, such as 17.1.

_Validation:_

- Minimum: 0
- Type: number

_Appears in:_

- [AutobrrFilterAction](#autobrrfilteraction)
- [JellyfinEncoding](#jellyfinencoding)
- [QBittorrentPreferences](#qbittorrentpreferences)
- [QualityDefinition](#qualitydefinition)



#### DelayProfile



DelayProfile holds a release back for a while, so a better one can turn up
before the app grabs it. A profile is matched to the app's by its tags, and
the app allows a tag in only one profile.



_Appears in:_

- [LidarrSpec](#lidarrspec)
- [RadarrSpec](#radarrspec)
- [ReadarrSpec](#readarrspec)
- [SonarrSpec](#sonarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `tagLabels` _string array_ | tagLabels limits the profile to items with one of these tags. The profile<br />without tags is the app's default, which covers everything the others don't. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |
| `enableUsenet` _boolean_ | enableUsenet allows Usenet releases. |  | Optional: \{\} <br /> |
| `enableTorrent` _boolean_ | enableTorrent allows torrent releases. |  | Optional: \{\} <br /> |
| `preferredProtocol` _string_ | preferredProtocol is the protocol the app picks when a release is on both. |  | Enum: [usenet torrent] <br />Optional: \{\} <br /> |
| `usenetDelay` _integer_ | usenetDelay is how many minutes the app waits before grabbing a Usenet release. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `torrentDelay` _integer_ | torrentDelay is how many minutes the app waits before grabbing a torrent release. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `bypassIfHighestQuality` _boolean_ | bypassIfHighestQuality skips the delay for a release at the quality<br />profile's highest allowed quality. |  | Optional: \{\} <br /> |
| `bypassIfAboveCustomFormatScore` _boolean_ | bypassIfAboveCustomFormatScore skips the delay for a release whose custom<br />format score reaches minimumCustomFormatScore. |  | Optional: \{\} <br /> |
| `minimumCustomFormatScore` _integer_ | minimumCustomFormatScore is the score bypassIfAboveCustomFormatScore needs. |  | Optional: \{\} <br /> |


#### Difference



Difference describes a planned mutation. A missing path means the app only
reports a change at item level.



_Appears in:_

- [AutobrrStatus](#autobrrstatus)
- [BazarrStatus](#bazarrstatus)
- [ConfigStatus](#configstatus)
- [FlareSolverrStatus](#flaresolverrstatus)
- [JellyfinStatus](#jellyfinstatus)
- [LidarrDownloadClientStatus](#lidarrdownloadclientstatus)
- [LidarrIndexerStatus](#lidarrindexerstatus)
- [LidarrStatus](#lidarrstatus)
- [MaintainerrStatus](#maintainerrstatus)
- [PlexStatus](#plexstatus)
- [ProwlarrStatus](#prowlarrstatus)
- [QBittorrentStatus](#qbittorrentstatus)
- [RadarrDownloadClientStatus](#radarrdownloadclientstatus)
- [RadarrIndexerStatus](#radarrindexerstatus)
- [RadarrStatus](#radarrstatus)
- [ReadarrDownloadClientStatus](#readarrdownloadclientstatus)
- [ReadarrIndexerStatus](#readarrindexerstatus)
- [ReadarrStatus](#readarrstatus)
- [SabnzbdStatus](#sabnzbdstatus)
- [SeerrStatus](#seerrstatus)
- [SonarrDownloadClientStatus](#sonarrdownloadclientstatus)
- [SonarrIndexerStatus](#sonarrindexerstatus)
- [SonarrStatus](#sonarrstatus)
- [TdarrStatus](#tdarrstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _string_ | type is the configuration type shown in the Drifted condition. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `name` _string_ | name is the item or setting name shown in the Drifted condition. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `operation` _string_ | operation is the kind of mutation planned. |  | Enum: [Create Update Delete] <br />Required: \{\} <br /> |
| `path` _string_ | path is the affected field, relative to the item. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `current` _string_ | current is the current value when safe to display, encoded as JSON. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `desired` _string_ | desired is the desired value when safe to display, encoded as JSON. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `sensitive` _boolean_ | sensitive indicates this difference may involve sensitive data. Its values are omitted. |  | Optional: \{\} <br /> |


#### DownloadClient



DownloadClient defines a download client connection.



_Appears in:_

- [LidarrDownloadClientSpec](#lidarrdownloadclientspec)
- [RadarrDownloadClientSpec](#radarrdownloadclientspec)
- [ReadarrDownloadClientSpec](#readarrdownloadclientspec)
- [SonarrDownloadClientSpec](#sonarrdownloadclientspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name of the download client. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `appRef` _[AppRef](#appref)_ | appRef names the download client's resource, a QBittorrent or Sabnzbd,<br />whose kind and connection are used in place of implementation, protocol,<br />host, port, useSsl, urlBase and the credentials. |  | Optional: \{\} <br /> |
| `enable` _boolean_ | enable controls whether this download client is active. A new download<br />client is enabled unless this is false. |  | Optional: \{\} <br /> |
| `protocol` _string_ | protocol is the download protocol. |  | Enum: [torrent usenet] <br />Optional: \{\} <br /> |
| `implementation` _string_ | implementation is the download client type (e.g., QBittorrent, Sabnzbd, NzbGet, Transmission, Deluge). |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `configContract` _string_ | configContract is the configuration contract name for the implementation.<br />Defaults to the contract the app's schema lists for the implementation. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `host` _string_ | host is the hostname or IP of the download client. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `port` _integer_ | port is the port of the download client. |  | Maximum: 65535 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `useSsl` _boolean_ | useSsl enables SSL/TLS for the download client connection. |  | Optional: \{\} <br /> |
| `urlBase` _string_ | urlBase is the base URL path for the download client (e.g., "/qbittorrent").<br />An empty string means none. |  | Optional: \{\} <br /> |
| `category` _string_ | category is the download category to use. An empty string means none, which<br />some download clients refuse. |  | Optional: \{\} <br /> |
| `priority` _integer_ | priority is the download client priority. Lower values are higher priority.<br />A new download client gets 1. |  | Maximum: 50 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `removeCompletedDownloads` _boolean_ | removeCompletedDownloads controls whether completed downloads are removed.<br />A new download client removes them unless this is false. |  | Optional: \{\} <br /> |
| `removeFailedDownloads` _boolean_ | removeFailedDownloads controls whether failed downloads are removed. A new<br />download client removes them unless this is false. |  | Optional: \{\} <br /> |
| `usernameSecretRef` _[SecretKeyRef](#secretkeyref)_ | usernameSecretRef references a Secret containing the username for authentication. |  | Optional: \{\} <br /> |
| `passwordSecretRef` _[SecretKeyRef](#secretkeyref)_ | passwordSecretRef references a Secret containing the password for authentication. |  | Optional: \{\} <br /> |
| `apiKeySecretRef` _[SecretKeyRef](#secretkeyref)_ | apiKeySecretRef references a Secret containing the API key (for Usenet clients like SABnzbd/NzbGet). |  | Optional: \{\} <br /> |
| `tagLabels` _string array_ | tagLabels references tags by label, resolved against the app on each<br />reconciliation. A missing or ambiguous label blocks writes, and an empty<br />list clears the tags. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |
| `fields` _[ConfigField](#configfield) array_ | fields defines additional implementation-specific configuration fields.<br />Use these for settings not covered by first-class fields (e.g., initialState, sequentialOrder). |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |


#### FieldValue



FieldValue wraps a value that can be a string, int, or bool.

_Validation:_

- Type: 

_Appears in:_

- [ConfigField](#configfield)
- [MetadataConsumerField](#metadataconsumerfield)
- [SpecificationField](#specificationfield)



#### FlareSolverr



FlareSolverr configures a FlareSolverr instance the operator connects to.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `arrchitect.dev/v1alpha1` | | |
| `kind` _string_ | `FlareSolverr` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[FlareSolverrSpec](#flaresolverrspec)_ | spec is the desired state of the FlareSolverr. |  | Required: \{\} <br /> |
| `status` _[FlareSolverrStatus](#flaresolverrstatus)_ | status is the observed state of the FlareSolverr. |  | MinProperties: 1 <br />Optional: \{\} <br /> |


#### FlareSolverrConnection



FlareSolverrConnection defines how the operator connects to a FlareSolverr instance.
FlareSolverr typically has no authentication; it is expected to be network-isolated.



_Appears in:_

- [FlareSolverrSpec](#flaresolverrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `url` _string_ | url is the base URL of the FlareSolverr instance (e.g., http://flaresolverr.media.svc.cluster.local:8191). |  | MinLength: 1 <br />Pattern: `^https?://` <br />Required: \{\} <br /> |
| `tls` _[TLSConfig](#tlsconfig)_ | tls configures TLS settings for the connection.<br />Only needed when FlareSolverr uses HTTPS with self-signed or private CA certificates. |  | Optional: \{\} <br /> |


#### FlareSolverrSession



FlareSolverrSession defines a named browser session to maintain in FlareSolverr.



_Appears in:_

- [FlareSolverrSpec](#flaresolverrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the session identifier. Must be unique across sessions. A client<br />reuses the session by sending this name with its requests; Prowlarr's<br />FlareSolverr proxy doesn't. |  | MinLength: 1 <br />Required: \{\} <br /> |


#### FlareSolverrSpec



FlareSolverrSpec defines the desired state of FlareSolverr.



_Appears in:_

- [FlareSolverr](#flaresolverr)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `connection` _[FlareSolverrConnection](#flaresolverrconnection)_ | connection defines how to connect to the FlareSolverr instance.<br />FlareSolverr does not require authentication by default. |  | Required: \{\} <br /> |
| `reconcile` _[ReconcileConfig](#reconcileconfig)_ | reconcile configures reconciliation behavior (e.g., sync interval). |  | Optional: \{\} <br /> |
| `sessions` _[FlareSolverrSession](#flaresolverrsession) array_ | sessions defines persistent browser sessions to maintain.<br />Named sessions are reused across requests and survive between solves,<br />improving performance for repeated requests to the same site. |  | Optional: \{\} <br /> |


#### FlareSolverrStatus



FlareSolverrStatus defines the observed state of FlareSolverr.

_Validation:_

- MinProperties: 1

_Appears in:_

- [FlareSolverr](#flaresolverr)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | conditions represent the current state of the resource. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | observedGeneration is the most recent generation observed. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `differences` _[Difference](#difference) array_ | differences is the plan from the latest observe pass. When Ready is false,<br />the plan may cover only the sections that were successfully compared. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `differencesTruncated` _boolean_ | differencesTruncated indicates the observe plan exceeded the reporting limit. |  | Optional: \{\} <br /> |
| `lastSyncTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | lastSyncTime is the timestamp of the last successful reconciliation. |  | Optional: \{\} <br /> |
| `managedResources` _[ManagedResource](#managedresource) array_ | managedResources records the items the operator created, keyed by<br />resource type. Prune and deletion only remove items listed here, so<br />items created outside the operator are never deleted. |  | Optional: \{\} <br /> |
| `appUrl` _string_ | appUrl is the address of the app managedResources belongs to, as the<br />last pass reached it. A pass that reaches a different address starts<br />with nothing owned, so prune and deletion never touch another app's<br />items of the same names. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `activeSessions` _integer_ | activeSessions is the number of active sessions managed by this resource. |  | Minimum: 1 <br />Optional: \{\} <br /> |


#### ImportList



ImportList holds the import list fields Sonarr, Radarr, Lidarr and Readarr
share.



_Appears in:_

- [LidarrImportList](#lidarrimportlist)
- [RadarrImportList](#radarrimportlist)
- [ReadarrImportList](#readarrimportlist)
- [SonarrImportList](#sonarrimportlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name of the import list. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `implementation` _string_ | implementation is the import list type (e.g., TraktListImport, IMDbListImport, SonarrImport). |  | MinLength: 1 <br />Required: \{\} <br /> |
| `configContract` _string_ | configContract is the configuration contract name for the implementation.<br />Defaults to the contract the app's schema lists for the implementation. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `qualityProfileName` _string_ | qualityProfileName is the quality profile for imported items, resolved<br />against the app on each reconciliation. It must match an existing quality<br />profile. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `rootFolderPath` _string_ | rootFolderPath is the root folder path for imported items. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `tagLabels` _string array_ | tagLabels references tags by label, resolved against the app on each<br />reconciliation. A missing or ambiguous label blocks writes, and an empty<br />list clears the tags. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |
| `fields` _[ConfigField](#configfield) array_ | fields defines the import list's configuration fields (e.g., API URL, access token, list ID). |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |


#### Indexer



Indexer defines an indexer in Sonarr, Radarr, Lidarr or Readarr.



_Appears in:_

- [LidarrIndexerSpec](#lidarrindexerspec)
- [RadarrIndexerSpec](#radarrindexerspec)
- [ReadarrIndexerSpec](#readarrindexerspec)
- [SonarrIndexerSpec](#sonarrindexerspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name of the indexer. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `enable` _boolean_ | enable controls whether this indexer is active. False turns off RSS,<br />automatic and interactive search; true turns on those not set below. |  | Optional: \{\} <br /> |
| `protocol` _string_ | protocol is the indexer protocol. |  | Enum: [torrent usenet] <br />Required: \{\} <br /> |
| `implementation` _string_ | implementation is the indexer type (e.g., Newznab, Torznab). |  | MinLength: 1 <br />Required: \{\} <br /> |
| `configContract` _string_ | configContract is the configuration contract name for the implementation.<br />Defaults to the contract the app's schema lists for the implementation. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `priority` _integer_ | priority is the indexer priority. Lower values are higher priority. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `enableRss` _boolean_ | enableRss enables RSS feed polling for this indexer. A new indexer<br />polls unless this or enable is false. |  | Optional: \{\} <br /> |
| `enableAutomaticSearch` _boolean_ | enableAutomaticSearch enables automatic search for this indexer. A new<br />indexer searches unless this or enable is false. |  | Optional: \{\} <br /> |
| `enableInteractiveSearch` _boolean_ | enableInteractiveSearch enables interactive (manual) search for this<br />indexer. A new indexer allows it unless this or enable is false. |  | Optional: \{\} <br /> |
| `downloadClientName` _string_ | downloadClientName names the download client that gets this indexer's<br />releases, resolved against the app on each reconciliation. An empty string<br />lets the app pick a client for the release's protocol, as it does for a new<br />indexer. |  | Optional: \{\} <br /> |
| `tagLabels` _string array_ | tagLabels references tags by label, resolved against the app on each<br />reconciliation. A missing or ambiguous label blocks writes, and an empty<br />list clears the tags. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |
| `fields` _[ConfigField](#configfield) array_ | fields defines the indexer's configuration fields (e.g., baseUrl, apiKey, categories). |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |


#### ItemStatus



ItemStatus holds the status fields of a resource that configures one item.



_Appears in:_

- [LidarrDownloadClientStatus](#lidarrdownloadclientstatus)
- [LidarrIndexerStatus](#lidarrindexerstatus)
- [RadarrDownloadClientStatus](#radarrdownloadclientstatus)
- [RadarrIndexerStatus](#radarrindexerstatus)
- [ReadarrDownloadClientStatus](#readarrdownloadclientstatus)
- [ReadarrIndexerStatus](#readarrindexerstatus)
- [SonarrDownloadClientStatus](#sonarrdownloadclientstatus)
- [SonarrIndexerStatus](#sonarrindexerstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _integer_ | id is the item's ID in the app. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `managedIds` _[ManagedID](#managedid) array_ | managedIds records the ID of each item the operator created, by its<br />name in managedResources. The operator never deletes an item of that<br />name with another ID. |  | Optional: \{\} <br /> |


#### Jellyfin



Jellyfin configures a Jellyfin instance the operator connects to.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `arrchitect.dev/v1alpha1` | | |
| `kind` _string_ | `Jellyfin` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[JellyfinSpec](#jellyfinspec)_ | spec is the desired state of the Jellyfin. |  | Required: \{\} <br /> |
| `status` _[JellyfinStatus](#jellyfinstatus)_ | status is the observed state of the Jellyfin. |  | MinProperties: 1 <br />Optional: \{\} <br /> |


#### JellyfinAdminUser



JellyfinAdminUser defines the admin user credentials for Jellyfin.



_Appears in:_

- [JellyfinSpec](#jellyfinspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `usernameSecretRef` _[SecretKeyRef](#secretkeyref)_ | usernameSecretRef references a Secret containing the admin username. |  | Required: \{\} <br /> |
| `passwordSecretRef` _[SecretKeyRef](#secretkeyref)_ | passwordSecretRef references a Secret containing the admin password. |  | Required: \{\} <br /> |


#### JellyfinBranding



JellyfinBranding configures Jellyfin's branding. The splash screen image is
uploaded in Jellyfin, so it stays out.



_Appears in:_

- [JellyfinSpec](#jellyfinspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `loginDisclaimer` _string_ | loginDisclaimer is shown below the login form, and can hold HTML. |  | Optional: \{\} <br /> |
| `customCss` _string_ | customCss is CSS the web client applies to every page. |  | Optional: \{\} <br /> |
| `splashscreenEnabled` _boolean_ | splashscreenEnabled shows the splash screen while the web client loads. |  | Optional: \{\} <br /> |


#### JellyfinConnection



JellyfinConnection defines how the operator connects to Jellyfin.



_Appears in:_

- [JellyfinSpec](#jellyfinspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `url` _string_ | url is the base URL of the Jellyfin instance (e.g., http://jellyfin.media.svc.cluster.local:8096). |  | MinLength: 1 <br />Pattern: `^https?://` <br />Required: \{\} <br /> |
| `apiKeySecretRef` _[SecretKeyRef](#secretkeyref)_ | apiKeySecretRef references a Secret containing a Jellyfin API key, from<br />the API Keys page of Jellyfin's dashboard. Once Jellyfin is set up, the<br />operator uses it instead of signing in as adminUser, and an appRef to this<br />resource passes it to apps that connect with a key, such as Maintainerr. |  | Optional: \{\} <br /> |
| `tls` _[TLSConfig](#tlsconfig)_ | tls configures TLS settings for the connection.<br />Only needed when Jellyfin uses HTTPS with self-signed or private CA certificates. |  | Optional: \{\} <br /> |


#### JellyfinEncoding



JellyfinEncoding configures hardware-accelerated transcoding settings.



_Appears in:_

- [JellyfinSpec](#jellyfinspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `hardwareAccelerationType` _string_ | hardwareAccelerationType is the hardware acceleration method to use. |  | Enum: [none amf qsv nvenc v4l2m2m vaapi videotoolbox rkmpp] <br />Optional: \{\} <br /> |
| `vaapiDevice` _string_ | vaapiDevice is the VAAPI render device path (e.g., "/dev/dri/renderD128"). |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `enableHardwareEncoding` _boolean_ | enableHardwareEncoding enables hardware-accelerated encoding. |  | Optional: \{\} <br /> |
| `allowHevcEncoding` _boolean_ | allowHevcEncoding allows HEVC/H.265 hardware encoding. |  | Optional: \{\} <br /> |
| `enableTonemapping` _boolean_ | enableTonemapping enables HDR to SDR tone mapping. |  | Optional: \{\} <br /> |
| `enableVppTonemapping` _boolean_ | enableVppTonemapping enables VPP-based tone mapping (Intel QSV). |  | Optional: \{\} <br /> |
| `h264Crf` _integer_ | h264Crf is the CRF value for H.264 encoding. |  | Optional: \{\} <br /> |
| `h265Crf` _integer_ | h265Crf is the CRF value for H.265/HEVC encoding. |  | Optional: \{\} <br /> |
| `encoderPreset` _string_ | encoderPreset is the encoder speed preset (e.g., "auto", "fast", "medium", "slow"). |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `hardwareDecodingCodecs` _string array_ | hardwareDecodingCodecs is the list of codecs to decode in hardware. |  | Optional: \{\} <br /> |
| `enableIntelLowPowerH264HwEncoder` _boolean_ | enableIntelLowPowerH264HwEncoder enables the Intel low-power H.264 hardware encoder. |  | Optional: \{\} <br /> |
| `enableIntelLowPowerHevcHwEncoder` _boolean_ | enableIntelLowPowerHevcHwEncoder enables the Intel low-power HEVC hardware encoder. |  | Optional: \{\} <br /> |
| `enableSubtitleExtraction` _boolean_ | enableSubtitleExtraction enables extracting subtitles from media files. |  | Optional: \{\} <br /> |
| `enableThrottling` _boolean_ | enableThrottling enables transcoding throttling. |  | Optional: \{\} <br /> |
| `throttleDelaySeconds` _integer_ | throttleDelaySeconds is the delay in seconds before throttling begins. |  | Optional: \{\} <br /> |
| `qsvDevice` _string_ | qsvDevice is the Intel Quick Sync device, when there's more than one. An<br />empty string leaves the choice to Jellyfin. |  | Optional: \{\} <br /> |
| `encodingThreadCount` _integer_ | encodingThreadCount is how many threads ffmpeg uses. -1 picks one from the CPU count. |  | Minimum: -1 <br />Optional: \{\} <br /> |
| `enableDecodingColorDepth10Hevc` _boolean_ | enableDecodingColorDepth10Hevc decodes 10-bit HEVC in hardware. |  | Optional: \{\} <br /> |
| `enableDecodingColorDepth10Vp9` _boolean_ | enableDecodingColorDepth10Vp9 decodes 10-bit VP9 in hardware. |  | Optional: \{\} <br /> |
| `enableDecodingColorDepth10HevcRext` _boolean_ | enableDecodingColorDepth10HevcRext decodes 10-bit HEVC range extensions in hardware. |  | Optional: \{\} <br /> |
| `enableDecodingColorDepth12HevcRext` _boolean_ | enableDecodingColorDepth12HevcRext decodes 12-bit HEVC range extensions in hardware. |  | Optional: \{\} <br /> |
| `preferSystemNativeHwDecoder` _boolean_ | preferSystemNativeHwDecoder uses the operating system's hardware decoder<br />where there is one. |  | Optional: \{\} <br /> |
| `enableEnhancedNvdecDecoder` _boolean_ | enableEnhancedNvdecDecoder uses NVIDIA's own decoder instead of CUVID. |  | Optional: \{\} <br /> |
| `allowAv1Encoding` _boolean_ | allowAv1Encoding allows AV1 hardware encoding. |  | Optional: \{\} <br /> |
| `tonemappingAlgorithm` _string_ | tonemappingAlgorithm is the algorithm for HDR to SDR tone mapping. |  | Enum: [none clip linear gamma reinhard hable mobius bt2390] <br />Optional: \{\} <br /> |
| `tonemappingMode` _string_ | tonemappingMode is what tone mapping applies to. |  | Enum: [auto max rgb lum itp] <br />Optional: \{\} <br /> |
| `tonemappingRange` _string_ | tonemappingRange is the output color range of tone mapping. |  | Enum: [auto tv pc] <br />Optional: \{\} <br /> |
| `tonemappingDesat` _[Decimal](#decimal)_ | tonemappingDesat desaturates highlights brighter than this level. |  | Minimum: 0 <br />Type: number <br />Optional: \{\} <br /> |
| `tonemappingPeak` _[Decimal](#decimal)_ | tonemappingPeak is the signal peak to assume, in nits, when the video doesn't say. |  | Minimum: 0 <br />Type: number <br />Optional: \{\} <br /> |
| `tonemappingParam` _[Decimal](#decimal)_ | tonemappingParam tunes the tone mapping algorithm. 0 uses its default. |  | Minimum: 0 <br />Type: number <br />Optional: \{\} <br /> |
| `vppTonemappingBrightness` _[Decimal](#decimal)_ | vppTonemappingBrightness is the brightness gain of VPP tone mapping. |  | Minimum: 0 <br />Type: number <br />Optional: \{\} <br /> |
| `vppTonemappingContrast` _[Decimal](#decimal)_ | vppTonemappingContrast is the contrast gain of VPP tone mapping. |  | Minimum: 0 <br />Type: number <br />Optional: \{\} <br /> |
| `deinterlaceMethod` _string_ | deinterlaceMethod is the deinterlacing filter. |  | Enum: [yadif bwdif] <br />Optional: \{\} <br /> |
| `deinterlaceDoubleRate` _boolean_ | deinterlaceDoubleRate doubles the frame rate when deinterlacing. |  | Optional: \{\} <br /> |
| `enableSegmentDeletion` _boolean_ | enableSegmentDeletion deletes transcoded segments once clients have them. |  | Optional: \{\} <br /> |
| `segmentKeepSeconds` _integer_ | segmentKeepSeconds is how many seconds of segments enableSegmentDeletion keeps. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `enableAudioVbr` _boolean_ | enableAudioVbr encodes audio at a variable bitrate. |  | Optional: \{\} <br /> |
| `downMixAudioBoost` _[Decimal](#decimal)_ | downMixAudioBoost is the volume gain when downmixing to stereo. |  | Minimum: 0 <br />Type: number <br />Optional: \{\} <br /> |
| `downMixStereoAlgorithm` _string_ | downMixStereoAlgorithm is the algorithm for downmixing to stereo. |  | Enum: [None Dave750 NightmodeDialogue Rfc7845 Ac4] <br />Optional: \{\} <br /> |
| `maxMuxingQueueSize` _integer_ | maxMuxingQueueSize is the most packets ffmpeg buffers while muxing. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `subtitleExtractionTimeoutMinutes` _integer_ | subtitleExtractionTimeoutMinutes is how long subtitle extraction may take. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `allowOnDemandMetadataBasedKeyframeExtractionForExtensions` _string array_ | allowOnDemandMetadataBasedKeyframeExtractionForExtensions lists the file<br />extensions, such as mkv, whose key frames Jellyfin reads from metadata<br />when it needs them. |  | Optional: \{\} <br /> |


#### JellyfinLibrary



JellyfinLibrary defines a media library in Jellyfin.



_Appears in:_

- [JellyfinSpec](#jellyfinspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name of the library. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `collectionType` _string_ | collectionType is the type of media in this library. |  | Enum: [movies tvshows music musicvideos homevideos books mixed] <br />Required: \{\} <br /> |
| `paths` _string array_ | paths is the list of filesystem paths containing media for this library. |  | Required: \{\} <br /> |
| `enableRealtimeMonitor` _boolean_ | enableRealtimeMonitor enables real-time monitoring of library paths for changes. |  | Optional: \{\} <br /> |
| `enableTrickplayImageExtraction` _boolean_ | enableTrickplayImageExtraction enables generation of trickplay (scrubbing preview) images. |  | Optional: \{\} <br /> |
| `automaticRefreshIntervalDays` _integer_ | automaticRefreshIntervalDays is the number of days between automatic library scans. |  | Optional: \{\} <br /> |
| `preferredMetadataLanguage` _string_ | preferredMetadataLanguage overrides the server-level preferred metadata language for this library.<br />An empty string uses the server's. |  | Optional: \{\} <br /> |
| `metadataCountryCode` _string_ | metadataCountryCode overrides the server-level metadata country code for this library.<br />An empty string uses the server's. |  | Optional: \{\} <br /> |
| `saveLocalMetadata` _boolean_ | saveLocalMetadata saves artwork into the media folders. |  | Optional: \{\} <br /> |
| `metadataSavers` _string array_ | metadataSavers are the formats metadata is saved in next to the media,<br />such as Nfo for Kodi and other players. An empty list saves none. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |
| `enableEmbeddedTitles` _boolean_ | enableEmbeddedTitles uses the titles embedded in files when there is no<br />other metadata. |  | Optional: \{\} <br /> |
| `enableEmbeddedExtrasTitles` _boolean_ | enableEmbeddedExtrasTitles uses the titles embedded in extras' files. |  | Optional: \{\} <br /> |
| `enableEmbeddedEpisodeInfos` _boolean_ | enableEmbeddedEpisodeInfos uses the episode information embedded in files<br />when there is no other metadata. |  | Optional: \{\} <br /> |
| `seasonZeroDisplayName` _string_ | seasonZeroDisplayName is what season 0 is shown as, such as Specials. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `enableChapterImageExtraction` _boolean_ | enableChapterImageExtraction extracts chapter images from videos. |  | Optional: \{\} <br /> |
| `extractChapterImagesDuringLibraryScan` _boolean_ | extractChapterImagesDuringLibraryScan extracts chapter images while the<br />library is scanned rather than in the nightly task. |  | Optional: \{\} <br /> |
| `extractTrickplayImagesDuringLibraryScan` _boolean_ | extractTrickplayImagesDuringLibraryScan extracts trickplay images while<br />the library is scanned rather than in the nightly task. |  | Optional: \{\} <br /> |
| `saveTrickplayWithMedia` _boolean_ | saveTrickplayWithMedia saves trickplay images next to the media. |  | Optional: \{\} <br /> |
| `subtitleDownloadLanguages` _string array_ | subtitleDownloadLanguages are the ISO 639-2 codes of the languages to<br />download subtitles in, such as eng. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |
| `saveSubtitlesWithMedia` _boolean_ | saveSubtitlesWithMedia saves downloaded subtitles next to the media. |  | Optional: \{\} <br /> |
| `requirePerfectSubtitleMatch` _boolean_ | requirePerfectSubtitleMatch downloads only subtitles that match the file<br />exactly. |  | Optional: \{\} <br /> |
| `skipSubtitlesIfEmbeddedSubtitlesPresent` _boolean_ | skipSubtitlesIfEmbeddedSubtitlesPresent skips the download when the file<br />already has subtitles in the language. |  | Optional: \{\} <br /> |
| `skipSubtitlesIfAudioTrackMatches` _boolean_ | skipSubtitlesIfAudioTrackMatches skips the download when the default<br />audio track is in the language. |  | Optional: \{\} <br /> |
| `allowEmbeddedSubtitles` _string_ | allowEmbeddedSubtitles is which embedded subtitles players may use. |  | Enum: [AllowAll AllowText AllowImage AllowNone] <br />Optional: \{\} <br /> |
| `enableLUFSScan` _boolean_ | enableLUFSScan measures loudness so audio plays back at an even volume. |  | Optional: \{\} <br /> |
| `automaticallyAddToCollection` _boolean_ | automaticallyAddToCollection adds items to their box set collection. |  | Optional: \{\} <br /> |
| `enablePhotos` _boolean_ | enablePhotos picks up photos alongside the other media. |  | Optional: \{\} <br /> |
| `enableAutomaticSeriesGrouping` _boolean_ | enableAutomaticSeriesGrouping merges a series spread across several<br />folders into one. |  | Optional: \{\} <br /> |
| `saveLyricsWithMedia` _boolean_ | saveLyricsWithMedia saves downloaded lyrics next to the media. |  | Optional: \{\} <br /> |
| `preferNonstandardArtistsTag` _boolean_ | preferNonstandardArtistsTag reads artists from the ARTISTS tag, when a<br />file has one, instead of ARTIST. |  | Optional: \{\} <br /> |
| `useCustomTagDelimiters` _boolean_ | useCustomTagDelimiters splits artist and genre tags on<br />customTagDelimiters. |  | Optional: \{\} <br /> |
| `customTagDelimiters` _string array_ | customTagDelimiters are the characters artist and genre tags are split<br />on. A new library takes /, \|, ; and \. |  | MinItems: 1 <br />items:MinLength: 1 <br />Optional: \{\} <br /> |
| `delimiterWhitelist` _string array_ | delimiterWhitelist are artist and genre names never split, such as AC/DC.<br />An empty list means none. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |
| `typeOptions` _[JellyfinTypeOptions](#jellyfintypeoptions) array_ | typeOptions picks, for each kind of item in the library, the metadata and<br />image fetchers it uses, matched by type. |  | MaxItems: 4 <br />Optional: \{\} <br /> |
| `subtitleFetchers` _string array_ | subtitleFetchers are the subtitle downloaders used, in priority order,<br />such as Open Subtitles. The rest are disabled, and an empty list disables<br />them all. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |
| `lyricFetchers` _string array_ | lyricFetchers are the lyric downloaders used, in priority order. The<br />rest are disabled, and an empty list disables them all. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |
| `mediaSegmentProviders` _string array_ | mediaSegmentProviders are the providers of intro, credits and other<br />segments used, in priority order. The rest are disabled, and an empty list<br />disables them all. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |
| `localMetadataReaders` _string array_ | localMetadataReaders are the readers of metadata files next to the<br />media used, in priority order, such as Nfo. The rest are disabled, and an<br />empty list disables them all. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |


#### JellyfinNetwork



JellyfinNetwork configures Jellyfin's network settings. Ports, the base URL,
HTTPS and bind addresses aren't here: changing them needs a restart and has
to match the Service and connection.url.



_Appears in:_

- [JellyfinSpec](#jellyfinspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enableRemoteAccess` _boolean_ | enableRemoteAccess allows connections from outside localNetworkSubnets.<br />With it off, localNetworkSubnets must include the operator's pod network. |  | Optional: \{\} <br /> |
| `localNetworkSubnets` _string array_ | localNetworkSubnets are the networks, in CIDR form, whose clients count as<br />local. Empty means the private address ranges. |  | Optional: \{\} <br /> |
| `knownProxies` _string array_ | knownProxies are the reverse proxies, by address or host name, whose<br />forwarded headers Jellyfin trusts for the client's address. |  | Optional: \{\} <br /> |
| `autoDiscovery` _boolean_ | autoDiscovery answers clients looking for servers on the local network. |  | Optional: \{\} <br /> |
| `enableUPnP` _boolean_ | enableUPnP forwards Jellyfin's public ports on the router. |  | Optional: \{\} <br /> |
| `ignoreVirtualInterfaces` _boolean_ | ignoreVirtualInterfaces leaves the interfaces named in<br />virtualInterfaceNames out of auto-detection. |  | Optional: \{\} <br /> |
| `virtualInterfaceNames` _string array_ | virtualInterfaceNames are interface name prefixes, such as veth, that<br />ignoreVirtualInterfaces skips. |  | Optional: \{\} <br /> |
| `enablePublishedServerUriByRequest` _boolean_ | enablePublishedServerUriByRequest tells clients the address they reached<br />Jellyfin on, instead of one Jellyfin works out. |  | Optional: \{\} <br /> |
| `publishedServerUriBySubnet` _string array_ | publishedServerUriBySubnet overrides the address Jellyfin gives clients,<br />as subnet=URL entries, such as all=https://jellyfin.example.com. |  | Optional: \{\} <br /> |
| `remoteIPFilter` _string array_ | remoteIPFilter lists remote addresses or subnets to allow, or to block when<br />isRemoteIPFilterBlacklist is on. An empty list lets every address in. |  | Optional: \{\} <br /> |
| `isRemoteIPFilterBlacklist` _boolean_ | isRemoteIPFilterBlacklist blocks the addresses in remoteIPFilter instead<br />of allowing only them. |  | Optional: \{\} <br /> |


#### JellyfinScheduledTask



JellyfinScheduledTask sets when one of Jellyfin's scheduled tasks runs.



_Appears in:_

- [JellyfinSpec](#jellyfinspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `key` _string_ | key is the task's key as Jellyfin's /ScheduledTasks lists it, such as<br />RefreshLibrary (Scan Media Library) or RefreshChapterImages. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `triggers` _[JellyfinTaskTrigger](#jellyfintasktrigger) array_ | triggers are when the task runs. Left out or empty, the task runs only<br />when started by hand. |  | MaxItems: 16 <br />Optional: \{\} <br /> |


#### JellyfinServer



JellyfinServer configures Jellyfin server settings.



_Appears in:_

- [JellyfinSpec](#jellyfinspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `serverName` _string_ | serverName is the friendly name of the server. An empty string uses the<br />name of the machine Jellyfin runs on. |  | Optional: \{\} <br /> |
| `preferredMetadataLanguage` _string_ | preferredMetadataLanguage is the preferred language for metadata (e.g., "en"). |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `metadataCountryCode` _string_ | metadataCountryCode is the country code for metadata lookups (e.g., "US"). |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `logFileRetentionDays` _integer_ | logFileRetentionDays is the number of days to retain log files. |  | Optional: \{\} <br /> |
| `enableGroupingMoviesIntoCollections` _boolean_ | enableGroupingMoviesIntoCollections enables automatic grouping of movies into collections. |  | Optional: \{\} <br /> |
| `displaySpecialsWithinSeasons` _boolean_ | displaySpecialsWithinSeasons displays special episodes within their respective seasons. |  | Optional: \{\} <br /> |
| `libraryMonitorDelay` _integer_ | libraryMonitorDelay is the delay in seconds before processing library changes. |  | Optional: \{\} <br /> |
| `enableMetrics` _boolean_ | enableMetrics serves Prometheus metrics at /metrics. |  | Optional: \{\} <br /> |
| `quickConnectAvailable` _boolean_ | quickConnectAvailable lets users sign in on a new device with a code. |  | Optional: \{\} <br /> |
| `remoteClientBitrateLimit` _integer_ | remoteClientBitrateLimit caps the bitrate of each remote stream, in bits<br />per second. 0 means no limit. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `enableGroupingShowsIntoCollections` _boolean_ | enableGroupingShowsIntoCollections shows series in collections instead of<br />on their own. |  | Optional: \{\} <br /> |
| `enableFolderView` _boolean_ | enableFolderView shows a Folders view of the media folders. |  | Optional: \{\} <br /> |
| `enableExternalContentInSuggestions` _boolean_ | enableExternalContentInSuggestions includes internet trailers and live TV<br />in suggestions. |  | Optional: \{\} <br /> |
| `minResumePct` _integer_ | minResumePct is how far, in percent, playback must get before it can be resumed. |  | Maximum: 100 <br />Minimum: 0 <br />Optional: \{\} <br /> |
| `maxResumePct` _integer_ | maxResumePct is how far, in percent, playback must get to count as played. |  | Maximum: 100 <br />Minimum: 0 <br />Optional: \{\} <br /> |
| `minResumeDurationSeconds` _integer_ | minResumeDurationSeconds is the shortest item, in seconds, that can be resumed. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `minAudiobookResume` _integer_ | minAudiobookResume is how many minutes an audiobook must play before it<br />can be resumed. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `maxAudiobookResume` _integer_ | maxAudiobookResume is how many minutes from the end an audiobook counts as played. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `activityLogRetentionDays` _integer_ | activityLogRetentionDays is how many days the activity log keeps entries. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `libraryScanFanoutConcurrency` _integer_ | libraryScanFanoutConcurrency is how many library scan tasks run at once.<br />0 picks one from the CPU count. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `libraryMetadataRefreshConcurrency` _integer_ | libraryMetadataRefreshConcurrency is how many metadata refreshes run at<br />once. 0 picks one from the CPU count. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `parallelImageEncodingLimit` _integer_ | parallelImageEncodingLimit is how many images are encoded at once. 0<br />picks one from the CPU count. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `enableSlowResponseWarning` _boolean_ | enableSlowResponseWarning logs requests slower than slowResponseThresholdMs. |  | Optional: \{\} <br /> |
| `slowResponseThresholdMs` _integer_ | slowResponseThresholdMs is how many milliseconds a request takes before<br />it's logged as slow. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `imageSavingConvention` _string_ | imageSavingConvention is how Jellyfin names the artwork it saves with media. |  | Enum: [Legacy Compatible] <br />Optional: \{\} <br /> |
| `trickplayOptions` _[JellyfinTrickplay](#jellyfintrickplay)_ | trickplayOptions configures the preview thumbnails shown while seeking. |  | Optional: \{\} <br /> |


#### JellyfinSpec



JellyfinSpec defines the desired state of Jellyfin.



_Appears in:_

- [Jellyfin](#jellyfin)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `connection` _[JellyfinConnection](#jellyfinconnection)_ | connection defines how to connect to the Jellyfin instance. |  | Required: \{\} <br /> |
| `reconcile` _[ReconcileConfig](#reconcileconfig)_ | reconcile configures reconciliation behavior (e.g., sync interval). |  | Optional: \{\} <br /> |
| `adminUser` _[JellyfinAdminUser](#jellyfinadminuser)_ | adminUser defines the admin credentials used for initial setup and API access. |  | Required: \{\} <br /> |
| `server` _[JellyfinServer](#jellyfinserver)_ | server configures Jellyfin server settings. |  | Optional: \{\} <br /> |
| `encoding` _[JellyfinEncoding](#jellyfinencoding)_ | encoding configures hardware-accelerated transcoding settings. |  | Optional: \{\} <br /> |
| `network` _[JellyfinNetwork](#jellyfinnetwork)_ | network configures how Jellyfin tells local clients from remote ones and<br />which proxies it trusts. |  | Optional: \{\} <br /> |
| `branding` _[JellyfinBranding](#jellyfinbranding)_ | branding configures the login page and the web client's look. |  | Optional: \{\} <br /> |
| `scheduledTasks` _[JellyfinScheduledTask](#jellyfinscheduledtask) array_ | scheduledTasks sets when Jellyfin runs its scheduled tasks. A listed<br />task's triggers replace the ones it has; tasks left out keep theirs. |  | Optional: \{\} <br /> |
| `libraries` _[JellyfinLibrary](#jellyfinlibrary) array_ | libraries defines media libraries, matched by name. An existing library<br />keeps the declared folders and options: folders it doesn't list are<br />removed. Libraries are never deleted, and a library's type can't change<br />in place. |  | Optional: \{\} <br /> |


#### JellyfinStatus



JellyfinStatus defines the observed state of Jellyfin.

_Validation:_

- MinProperties: 1

_Appears in:_

- [Jellyfin](#jellyfin)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | conditions represent the current state of the resource. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | observedGeneration is the most recent generation observed. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `differences` _[Difference](#difference) array_ | differences is the plan from the latest observe pass. When Ready is false,<br />the plan may cover only the sections that were successfully compared. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `differencesTruncated` _boolean_ | differencesTruncated indicates the observe plan exceeded the reporting limit. |  | Optional: \{\} <br /> |
| `lastSyncTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | lastSyncTime is the timestamp of the last successful reconciliation. |  | Optional: \{\} <br /> |
| `managedResources` _[ManagedResource](#managedresource) array_ | managedResources records the items the operator created, keyed by<br />resource type. Prune and deletion only remove items listed here, so<br />items created outside the operator are never deleted. |  | Optional: \{\} <br /> |
| `appUrl` _string_ | appUrl is the address of the app managedResources belongs to, as the<br />last pass reached it. A pass that reaches a different address starts<br />with nothing owned, so prune and deletion never touch another app's<br />items of the same names. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `initialized` _boolean_ | initialized indicates whether the Jellyfin setup wizard has been completed. |  | Optional: \{\} <br /> |


#### JellyfinTaskTrigger



JellyfinTaskTrigger is one time a scheduled task runs.



_Appears in:_

- [JellyfinScheduledTask](#jellyfinscheduledtask)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _string_ | type is DailyTrigger, WeeklyTrigger, IntervalTrigger, or StartupTrigger<br />to run when Jellyfin starts. |  | Enum: [DailyTrigger WeeklyTrigger IntervalTrigger StartupTrigger] <br />Required: \{\} <br /> |
| `timeOfDay` _string_ | timeOfDay is when a daily or weekly trigger fires, as HH:MM in the<br />server's time zone. |  | MaxLength: 5 <br />MinLength: 5 <br />Pattern: `^([01][0-9]\|2[0-3]):[0-5][0-9]$` <br />Optional: \{\} <br /> |
| `dayOfWeek` _string_ | dayOfWeek is the day a weekly trigger fires. |  | Enum: [Sunday Monday Tuesday Wednesday Thursday Friday Saturday] <br />Optional: \{\} <br /> |
| `intervalMinutes` _integer_ | intervalMinutes is how often an interval trigger fires. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `maxRuntimeHours` _integer_ | maxRuntimeHours stops the task after it has run this many hours. |  | Minimum: 1 <br />Optional: \{\} <br /> |


#### JellyfinTrickplay



JellyfinTrickplay configures how Jellyfin makes trickplay thumbnails.



_Appears in:_

- [JellyfinServer](#jellyfinserver)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enableHwAcceleration` _boolean_ | enableHwAcceleration decodes video in hardware while making thumbnails. |  | Optional: \{\} <br /> |
| `enableHwEncoding` _boolean_ | enableHwEncoding encodes thumbnails in hardware. |  | Optional: \{\} <br /> |
| `enableKeyFrameOnlyExtraction` _boolean_ | enableKeyFrameOnlyExtraction takes thumbnails only at key frames, which is<br />faster and less precise. |  | Optional: \{\} <br /> |
| `scanBehavior` _string_ | scanBehavior decides whether a library scan waits for thumbnails. |  | Enum: [Blocking NonBlocking] <br />Optional: \{\} <br /> |
| `processPriority` _string_ | processPriority is the priority of the process making thumbnails. |  | Enum: [Idle BelowNormal Normal AboveNormal High] <br />Optional: \{\} <br /> |
| `interval` _integer_ | interval is the time between thumbnails, in milliseconds. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `widthResolutions` _integer array_ | widthResolutions are the thumbnail widths to make, in pixels. |  | Optional: \{\} <br /> |
| `tileWidth` _integer_ | tileWidth is how many thumbnails go across each tile image. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `tileHeight` _integer_ | tileHeight is how many thumbnails go down each tile image. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `qscale` _integer_ | qscale is the thumbnails' encoding quality, from 2 (best) to 31. |  | Maximum: 31 <br />Minimum: 2 <br />Optional: \{\} <br /> |
| `jpegQuality` _integer_ | jpegQuality is the JPEG quality of the tile images. |  | Maximum: 100 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `processThreads` _integer_ | processThreads is how many threads making thumbnails uses. |  | Minimum: 0 <br />Optional: \{\} <br /> |


#### JellyfinTypeOptions



JellyfinTypeOptions picks the fetchers one kind of item uses. Fetchers left
out are disabled; a list left out stays as it is, or for a type the library
has no options for yet, takes the fetchers Jellyfin enables by default.



_Appears in:_

- [JellyfinLibrary](#jellyfinlibrary)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _string_ | type is the kind of item, which the library's collectionType must hold. |  | Enum: [Movie Series Season Episode MusicArtist MusicAlbum Audio MusicVideo Video Photo Book] <br />MaxLength: 11 <br />Required: \{\} <br /> |
| `metadataFetchers` _string array_ | metadataFetchers are the metadata fetchers used, in priority order, such<br />as TheMovieDb. An empty list uses none. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |
| `imageFetchers` _string array_ | imageFetchers are the image fetchers used, in priority order. An empty<br />list uses none. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |


#### Lidarr



Lidarr configures a Lidarr instance the operator connects to.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `arrchitect.dev/v1alpha1` | | |
| `kind` _string_ | `Lidarr` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[LidarrSpec](#lidarrspec)_ | spec is the desired state of the Lidarr. |  | Required: \{\} <br /> |
| `status` _[LidarrStatus](#lidarrstatus)_ | status is the observed state of the Lidarr. |  | MinProperties: 1 <br />Optional: \{\} <br /> |


#### LidarrDownloadClient



LidarrDownloadClient is one download client in a Lidarr instance.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `arrchitect.dev/v1alpha1` | | |
| `kind` _string_ | `LidarrDownloadClient` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[LidarrDownloadClientSpec](#lidarrdownloadclientspec)_ | spec is the desired state of the LidarrDownloadClient. |  | Required: \{\} <br /> |
| `status` _[LidarrDownloadClientStatus](#lidarrdownloadclientstatus)_ | status is the observed state of the LidarrDownloadClient. |  | MinProperties: 1 <br />Optional: \{\} <br /> |


#### LidarrDownloadClientConfig



LidarrDownloadClientConfig configures global download client behavior.



_Appears in:_

- [LidarrSpec](#lidarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enableCompletedDownloadHandling` _boolean_ | enableCompletedDownloadHandling auto-imports completed downloads. |  | Optional: \{\} <br /> |
| `autoRedownloadFailed` _boolean_ | autoRedownloadFailed automatically searches when a download fails. |  | Optional: \{\} <br /> |
| `autoRedownloadFailedFromInteractiveSearch` _boolean_ | autoRedownloadFailedFromInteractiveSearch auto-searches failed interactive searches. |  | Optional: \{\} <br /> |
| `downloadClientWorkingFolders` _string_ | downloadClientWorkingFolders lists, separated by \|, the folders download<br />clients unpack and fail into, which imports skip. The app's default is<br />_UNPACK_\|_FAILED_. |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### LidarrDownloadClientSpec



LidarrDownloadClientSpec is one download client in a Lidarr instance.



_Appears in:_

- [LidarrDownloadClient](#lidarrdownloadclient)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `lidarrRef` _[LocalObjectReference](#localobjectreference)_ | lidarrRef names the Lidarr this download client belongs to, in the same namespace. |  | Required: \{\} <br /> |
| `deletionPolicy` _string_ | deletionPolicy controls what deleting this resource does in Lidarr:<br />"Delete" removes the download client, "Orphan" leaves it. One that existed before<br />the operator adopted it is never deleted. The lowercase spellings from<br />before 0.12 are still accepted. | Delete | Enum: [Delete Orphan delete orphan] <br />Optional: \{\} <br /> |
| `name` _string_ | name is the display name of the download client. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `appRef` _[AppRef](#appref)_ | appRef names the download client's resource, a QBittorrent or Sabnzbd,<br />whose kind and connection are used in place of implementation, protocol,<br />host, port, useSsl, urlBase and the credentials. |  | Optional: \{\} <br /> |
| `enable` _boolean_ | enable controls whether this download client is active. A new download<br />client is enabled unless this is false. |  | Optional: \{\} <br /> |
| `protocol` _string_ | protocol is the download protocol. |  | Enum: [torrent usenet] <br />Optional: \{\} <br /> |
| `implementation` _string_ | implementation is the download client type (e.g., QBittorrent, Sabnzbd, NzbGet, Transmission, Deluge). |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `configContract` _string_ | configContract is the configuration contract name for the implementation.<br />Defaults to the contract the app's schema lists for the implementation. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `host` _string_ | host is the hostname or IP of the download client. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `port` _integer_ | port is the port of the download client. |  | Maximum: 65535 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `useSsl` _boolean_ | useSsl enables SSL/TLS for the download client connection. |  | Optional: \{\} <br /> |
| `urlBase` _string_ | urlBase is the base URL path for the download client (e.g., "/qbittorrent").<br />An empty string means none. |  | Optional: \{\} <br /> |
| `category` _string_ | category is the download category to use. An empty string means none, which<br />some download clients refuse. |  | Optional: \{\} <br /> |
| `priority` _integer_ | priority is the download client priority. Lower values are higher priority.<br />A new download client gets 1. |  | Maximum: 50 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `removeCompletedDownloads` _boolean_ | removeCompletedDownloads controls whether completed downloads are removed.<br />A new download client removes them unless this is false. |  | Optional: \{\} <br /> |
| `removeFailedDownloads` _boolean_ | removeFailedDownloads controls whether failed downloads are removed. A new<br />download client removes them unless this is false. |  | Optional: \{\} <br /> |
| `usernameSecretRef` _[SecretKeyRef](#secretkeyref)_ | usernameSecretRef references a Secret containing the username for authentication. |  | Optional: \{\} <br /> |
| `passwordSecretRef` _[SecretKeyRef](#secretkeyref)_ | passwordSecretRef references a Secret containing the password for authentication. |  | Optional: \{\} <br /> |
| `apiKeySecretRef` _[SecretKeyRef](#secretkeyref)_ | apiKeySecretRef references a Secret containing the API key (for Usenet clients like SABnzbd/NzbGet). |  | Optional: \{\} <br /> |
| `tagLabels` _string array_ | tagLabels references tags by label, resolved against the app on each<br />reconciliation. A missing or ambiguous label blocks writes, and an empty<br />list clears the tags. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |
| `fields` _[ConfigField](#configfield) array_ | fields defines additional implementation-specific configuration fields.<br />Use these for settings not covered by first-class fields (e.g., initialState, sequentialOrder). |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |


#### LidarrDownloadClientStatus



LidarrDownloadClientStatus is the observed state of a LidarrDownloadClient.

_Validation:_

- MinProperties: 1

_Appears in:_

- [LidarrDownloadClient](#lidarrdownloadclient)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | conditions represent the current state of the resource. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | observedGeneration is the most recent generation observed. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `differences` _[Difference](#difference) array_ | differences is the plan from the latest observe pass. When Ready is false,<br />the plan may cover only the sections that were successfully compared. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `differencesTruncated` _boolean_ | differencesTruncated indicates the observe plan exceeded the reporting limit. |  | Optional: \{\} <br /> |
| `lastSyncTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | lastSyncTime is the timestamp of the last successful reconciliation. |  | Optional: \{\} <br /> |
| `managedResources` _[ManagedResource](#managedresource) array_ | managedResources records the items the operator created, keyed by<br />resource type. Prune and deletion only remove items listed here, so<br />items created outside the operator are never deleted. |  | Optional: \{\} <br /> |
| `appUrl` _string_ | appUrl is the address of the app managedResources belongs to, as the<br />last pass reached it. A pass that reaches a different address starts<br />with nothing owned, so prune and deletion never touch another app's<br />items of the same names. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `id` _integer_ | id is the item's ID in the app. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `managedIds` _[ManagedID](#managedid) array_ | managedIds records the ID of each item the operator created, by its<br />name in managedResources. The operator never deletes an item of that<br />name with another ID. |  | Optional: \{\} <br /> |


#### LidarrImportList



LidarrImportList is an import list that adds artists and albums to Lidarr.



_Appears in:_

- [LidarrSpec](#lidarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name of the import list. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `implementation` _string_ | implementation is the import list type (e.g., TraktListImport, IMDbListImport, SonarrImport). |  | MinLength: 1 <br />Required: \{\} <br /> |
| `configContract` _string_ | configContract is the configuration contract name for the implementation.<br />Defaults to the contract the app's schema lists for the implementation. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `qualityProfileName` _string_ | qualityProfileName is the quality profile for imported items, resolved<br />against the app on each reconciliation. It must match an existing quality<br />profile. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `rootFolderPath` _string_ | rootFolderPath is the root folder path for imported items. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `tagLabels` _string array_ | tagLabels references tags by label, resolved against the app on each<br />reconciliation. A missing or ambiguous label blocks writes, and an empty<br />list clears the tags. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |
| `fields` _[ConfigField](#configfield) array_ | fields defines the import list's configuration fields (e.g., API URL, access token, list ID). |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |
| `enableAutomaticAdd` _boolean_ | enableAutomaticAdd adds artists and albums from this list automatically. Lidarr can't<br />turn a list off, so set this to false to keep one from adding anything. |  | Optional: \{\} <br /> |
| `shouldSearch` _boolean_ | shouldSearch searches for what this list adds. |  | Optional: \{\} <br /> |
| `shouldMonitor` _string_ | shouldMonitor controls how imported artists are monitored. |  | Enum: [entireArtist specificAlbum none] <br />Optional: \{\} <br /> |
| `monitorNewItems` _string_ | monitorNewItems monitors albums added later to imported artists: all, none or<br />new. |  | Enum: [all none new] <br />Optional: \{\} <br /> |
| `shouldMonitorExisting` _boolean_ | shouldMonitorExisting also applies shouldMonitor to artists already in the<br />library. |  | Optional: \{\} <br /> |
| `metadataProfileName` _string_ | metadataProfileName is the metadata profile for imported artists, resolved<br />against the app on each reconciliation. |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### LidarrIndexer



LidarrIndexer is one indexer in a Lidarr instance.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `arrchitect.dev/v1alpha1` | | |
| `kind` _string_ | `LidarrIndexer` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[LidarrIndexerSpec](#lidarrindexerspec)_ | spec is the desired state of the LidarrIndexer. |  | Required: \{\} <br /> |
| `status` _[LidarrIndexerStatus](#lidarrindexerstatus)_ | status is the observed state of the LidarrIndexer. |  | MinProperties: 1 <br />Optional: \{\} <br /> |


#### LidarrIndexerConfig



LidarrIndexerConfig configures global indexer settings.



_Appears in:_

- [LidarrSpec](#lidarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `minimumAge` _integer_ | minimumAge is the minimum age in minutes before downloading. |  | Optional: \{\} <br /> |
| `retention` _integer_ | retention is the usenet retention in days. 0 means unlimited. |  | Optional: \{\} <br /> |
| `maximumSize` _integer_ | maximumSize is the maximum release size in MB. 0 means unlimited. |  | Optional: \{\} <br /> |
| `rssSyncInterval` _integer_ | rssSyncInterval is the RSS sync interval in minutes. 0 disables RSS. |  | Optional: \{\} <br /> |


#### LidarrIndexerSpec



LidarrIndexerSpec is one indexer in a Lidarr instance.



_Appears in:_

- [LidarrIndexer](#lidarrindexer)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `lidarrRef` _[LocalObjectReference](#localobjectreference)_ | lidarrRef names the Lidarr this indexer belongs to, in the same namespace. |  | Required: \{\} <br /> |
| `deletionPolicy` _string_ | deletionPolicy controls what deleting this resource does in Lidarr:<br />"Delete" removes the indexer, "Orphan" leaves it. One that existed before<br />the operator adopted it is never deleted. The lowercase spellings from<br />before 0.12 are still accepted. | Delete | Enum: [Delete Orphan delete orphan] <br />Optional: \{\} <br /> |
| `name` _string_ | name is the display name of the indexer. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `enable` _boolean_ | enable controls whether this indexer is active. False turns off RSS,<br />automatic and interactive search; true turns on those not set below. |  | Optional: \{\} <br /> |
| `protocol` _string_ | protocol is the indexer protocol. |  | Enum: [torrent usenet] <br />Required: \{\} <br /> |
| `implementation` _string_ | implementation is the indexer type (e.g., Newznab, Torznab). |  | MinLength: 1 <br />Required: \{\} <br /> |
| `configContract` _string_ | configContract is the configuration contract name for the implementation.<br />Defaults to the contract the app's schema lists for the implementation. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `priority` _integer_ | priority is the indexer priority. Lower values are higher priority. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `enableRss` _boolean_ | enableRss enables RSS feed polling for this indexer. A new indexer<br />polls unless this or enable is false. |  | Optional: \{\} <br /> |
| `enableAutomaticSearch` _boolean_ | enableAutomaticSearch enables automatic search for this indexer. A new<br />indexer searches unless this or enable is false. |  | Optional: \{\} <br /> |
| `enableInteractiveSearch` _boolean_ | enableInteractiveSearch enables interactive (manual) search for this<br />indexer. A new indexer allows it unless this or enable is false. |  | Optional: \{\} <br /> |
| `downloadClientName` _string_ | downloadClientName names the download client that gets this indexer's<br />releases, resolved against the app on each reconciliation. An empty string<br />lets the app pick a client for the release's protocol, as it does for a new<br />indexer. |  | Optional: \{\} <br /> |
| `tagLabels` _string array_ | tagLabels references tags by label, resolved against the app on each<br />reconciliation. A missing or ambiguous label blocks writes, and an empty<br />list clears the tags. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |
| `fields` _[ConfigField](#configfield) array_ | fields defines the indexer's configuration fields (e.g., baseUrl, apiKey, categories). |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |


#### LidarrIndexerStatus



LidarrIndexerStatus is the observed state of a LidarrIndexer.

_Validation:_

- MinProperties: 1

_Appears in:_

- [LidarrIndexer](#lidarrindexer)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | conditions represent the current state of the resource. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | observedGeneration is the most recent generation observed. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `differences` _[Difference](#difference) array_ | differences is the plan from the latest observe pass. When Ready is false,<br />the plan may cover only the sections that were successfully compared. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `differencesTruncated` _boolean_ | differencesTruncated indicates the observe plan exceeded the reporting limit. |  | Optional: \{\} <br /> |
| `lastSyncTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | lastSyncTime is the timestamp of the last successful reconciliation. |  | Optional: \{\} <br /> |
| `managedResources` _[ManagedResource](#managedresource) array_ | managedResources records the items the operator created, keyed by<br />resource type. Prune and deletion only remove items listed here, so<br />items created outside the operator are never deleted. |  | Optional: \{\} <br /> |
| `appUrl` _string_ | appUrl is the address of the app managedResources belongs to, as the<br />last pass reached it. A pass that reaches a different address starts<br />with nothing owned, so prune and deletion never touch another app's<br />items of the same names. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `id` _integer_ | id is the item's ID in the app. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `managedIds` _[ManagedID](#managedid) array_ | managedIds records the ID of each item the operator created, by its<br />name in managedResources. The operator never deletes an item of that<br />name with another ID. |  | Optional: \{\} <br /> |


#### LidarrMediaManagement



LidarrMediaManagement configures how Lidarr handles media files.



_Appears in:_

- [LidarrSpec](#lidarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `copyUsingHardlinks` _boolean_ | copyUsingHardlinks uses hardlinks instead of copies when importing. |  | Optional: \{\} <br /> |
| `deleteEmptyFolders` _boolean_ | deleteEmptyFolders removes empty artist folders after cleanup. |  | Optional: \{\} <br /> |
| `importExtraFiles` _boolean_ | importExtraFiles imports additional files alongside media. |  | Optional: \{\} <br /> |
| `extraFileExtensions` _string_ | extraFileExtensions is a comma-separated list of extra file extensions to import. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `downloadPropersAndRepacks` _string_ | downloadPropersAndRepacks controls how proper/repack releases are handled. |  | Enum: [preferAndUpgrade doNotPrefer doNotUpgrade] <br />Optional: \{\} <br /> |
| `recycleBin` _string_ | recycleBin is the path to the recycling bin folder. An empty string<br />turns the recycling bin off. |  | Optional: \{\} <br /> |
| `recycleBinCleanupDays` _integer_ | recycleBinCleanupDays is how many days files stay in the recycling bin. |  | Optional: \{\} <br /> |
| `minimumFreeSpaceWhenImporting` _integer_ | minimumFreeSpaceWhenImporting is the minimum free space in MB required to import. |  | Optional: \{\} <br /> |
| `rescanAfterRefresh` _string_ | rescanAfterRefresh controls when to rescan artist folders. |  | Enum: [always afterManual never] <br />Optional: \{\} <br /> |
| `setPermissionsLinux` _boolean_ | setPermissionsLinux enables setting file permissions on import. |  | Optional: \{\} <br /> |
| `createEmptyArtistFolders` _boolean_ | createEmptyArtistFolders creates folders for artists with no files. |  | Optional: \{\} <br /> |
| `fileDate` _string_ | fileDate sets an imported file's modified date: none keeps it,<br />albumReleaseDate uses the album's release date. |  | Enum: [none albumReleaseDate] <br />Optional: \{\} <br /> |
| `chmodFolder` _string_ | chmodFolder is the octal mode, such as 755, given to media folders<br />when setPermissionsLinux is on. Files get it without the execute bits. |  | MinLength: 3 <br />Pattern: `^[0-7]\{3,4\}$` <br />Optional: \{\} <br /> |
| `chownGroup` _string_ | chownGroup is the group name or gid given to imported files when<br />setPermissionsLinux is on. An empty string leaves the group alone. |  | Optional: \{\} <br /> |
| `autoUnmonitorPreviouslyDownloadedTracks` _boolean_ | autoUnmonitorPreviouslyDownloadedTracks unmonitors tracks deleted from<br />disk. |  | Optional: \{\} <br /> |
| `watchLibraryForChanges` _boolean_ | watchLibraryForChanges rescans when files in a root folder change. |  | Optional: \{\} <br /> |
| `allowFingerprinting` _string_ | allowFingerprinting matches tracks by audio fingerprint: never, for new<br />files, or for all files. |  | Enum: [never newFiles allFiles] <br />Optional: \{\} <br /> |
| `skipFreeSpaceCheckWhenImporting` _boolean_ | skipFreeSpaceCheckWhenImporting skips free space check during import. |  | Optional: \{\} <br /> |
| `enableMediaInfo` _boolean_ | enableMediaInfo enables media info scanning. |  | Optional: \{\} <br /> |
| `useScriptImport` _boolean_ | useScriptImport imports with the script at scriptImportPath instead of<br />copying or hardlinking. |  | Optional: \{\} <br /> |
| `scriptImportPath` _string_ | scriptImportPath is the script run for each import when useScriptImport<br />is on. An empty string means none. |  | Optional: \{\} <br /> |


#### LidarrMetadataProfile



LidarrMetadataProfile defines a Lidarr metadata profile. Each list names
what to allow, and Lidarr disallows the rest; a list left out keeps what the
profile has, or Lidarr's defaults for a new profile.



_Appears in:_

- [LidarrSpec](#lidarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name identifies the profile. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `primaryAlbumTypes` _string array_ | primaryAlbumTypes are the primary album types to allow, such as Album,<br />EP or Single. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |
| `secondaryAlbumTypes` _string array_ | secondaryAlbumTypes are the secondary album types to allow, such as<br />Studio, Live or Compilation. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |
| `releaseStatuses` _string array_ | releaseStatuses are the release statuses to allow, such as Official. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |


#### LidarrMetadataProvider



LidarrMetadataProvider configures Lidarr's metadata settings.



_Appears in:_

- [LidarrSpec](#lidarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `metadataSource` _string_ | metadataSource is the URL of a metadata server Lidarr uses in place of<br />its own. An empty string means its own. Lidarr's UI doesn't show this<br />setting. |  | Pattern: `^$\|^https?://` <br />Optional: \{\} <br /> |
| `writeAudioTags` _string_ | writeAudioTags is when Lidarr tags audio files with metadata: no, newFiles<br />for new downloads only, allFiles when files are first imported (altering<br />existing files), or sync to keep every file in sync with MusicBrainz. |  | Enum: [no newFiles allFiles sync] <br />Optional: \{\} <br /> |
| `scrubAudioTags` _boolean_ | scrubAudioTags removes existing tags from files, leaving only those<br />Lidarr adds. |  | Optional: \{\} <br /> |
| `embedCoverArt` _boolean_ | embedCoverArt embeds album art into audio files when Lidarr writes tags. |  | Optional: \{\} <br /> |


#### LidarrNaming



LidarrNaming configures artist and track naming conventions.



_Appears in:_

- [LidarrSpec](#lidarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `renameTracks` _boolean_ | renameTracks enables automatic track file renaming. |  | Optional: \{\} <br /> |
| `replaceIllegalCharacters` _boolean_ | replaceIllegalCharacters replaces illegal characters in filenames. |  | Optional: \{\} <br /> |
| `standardTrackFormat` _string_ | standardTrackFormat is the naming format for standard tracks. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `multiDiscTrackFormat` _string_ | multiDiscTrackFormat is the naming format for multi-disc tracks. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `artistFolderFormat` _string_ | artistFolderFormat is the naming format for artist folders. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `colonReplacementFormat` _string_ | colonReplacementFormat defines how colons are replaced in filenames. |  | Enum: [delete dash spaceDash spaceDashSpace smart] <br />Optional: \{\} <br /> |


#### LidarrNotification



LidarrNotification is a notification (a "Connect" entry) in Lidarr.



_Appears in:_

- [LidarrSpec](#lidarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name of the notification. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `implementation` _string_ | implementation is the notification type (e.g., Discord, Slack, Webhook, Email). |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `configContract` _string_ | configContract is the configuration contract name for the implementation.<br />Defaults to the contract the app's schema lists for the implementation. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `tagLabels` _string array_ | tagLabels references tags by label, resolved against the app on each<br />reconciliation. A missing or ambiguous label blocks writes, and an empty<br />list clears the tags. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |
| `fields` _[ConfigField](#configfield) array_ | fields defines the notification's configuration fields (e.g., webhook URL, API token). |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |
| `onGrab` _boolean_ | onGrab fires when a release is grabbed (sent to download client). |  | Optional: \{\} <br /> |
| `onHealthIssue` _boolean_ | onHealthIssue fires when a health check fails. |  | Optional: \{\} <br /> |
| `includeHealthWarnings` _boolean_ | includeHealthWarnings includes health warnings (not just errors) in notifications. |  | Optional: \{\} <br /> |
| `onApplicationUpdate` _boolean_ | onApplicationUpdate fires when the application is updated. |  | Optional: \{\} <br /> |
| `appRef` _[AppRef](#appref)_ | appRef names the media server's resource, a Jellyfin or Plex, whose<br />connection is used in place of implementation, configContract and the<br />host, port, useSsl, urlBase and apiKey or authToken fields. That Jellyfin<br />must set its connection's apiKeySecretRef. |  | Optional: \{\} <br /> |
| `onReleaseImport` _boolean_ | onReleaseImport fires when a release is imported. |  | Optional: \{\} <br /> |
| `onUpgrade` _boolean_ | onUpgrade fires when an existing file is upgraded. |  | Optional: \{\} <br /> |
| `onRename` _boolean_ | onRename fires when files are renamed. |  | Optional: \{\} <br /> |
| `onArtistAdd` _boolean_ | onArtistAdd fires when an artist is added. |  | Optional: \{\} <br /> |
| `onArtistDelete` _boolean_ | onArtistDelete fires when an artist is deleted. |  | Optional: \{\} <br /> |
| `onAlbumDelete` _boolean_ | onAlbumDelete fires when an album is deleted. |  | Optional: \{\} <br /> |
| `onTrackRetag` _boolean_ | onTrackRetag fires when track tags are rewritten. |  | Optional: \{\} <br /> |
| `onDownloadFailure` _boolean_ | onDownloadFailure fires when a download fails. |  | Optional: \{\} <br /> |
| `onImportFailure` _boolean_ | onImportFailure fires when an import fails. |  | Optional: \{\} <br /> |
| `onHealthRestored` _boolean_ | onHealthRestored fires when a health check recovers. |  | Optional: \{\} <br /> |


#### LidarrRootFolder



LidarrRootFolder is a root folder in Lidarr, with the settings for what is added to
it.



_Appears in:_

- [LidarrSpec](#lidarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `path` _string_ | path is the filesystem path for the root folder inside the container. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `name` _string_ | name labels the root folder. A new folder is named after the last element<br />of path unless this is set. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `defaultQualityProfileName` _string_ | defaultQualityProfileName is the quality profile for artists added to this<br />folder, resolved against the app on each reconciliation after declared<br />quality profiles are applied. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `defaultMetadataProfileName` _string_ | defaultMetadataProfileName is the metadata profile for artists added to<br />this folder, resolved against the app on each reconciliation. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `defaultMonitorOption` _string_ | defaultMonitorOption is what to monitor of an artist added to this folder. |  | Enum: [all future missing existing latest first none] <br />Optional: \{\} <br /> |
| `defaultNewItemMonitorOption` _string_ | defaultNewItemMonitorOption is whether albums released later are monitored:<br />all, none or new. |  | Enum: [all none new] <br />Optional: \{\} <br /> |
| `defaultTagLabels` _string array_ | defaultTagLabels tags artists added to this folder, by label. An empty list<br />clears the tags. |  | items:MinLength: 1 <br />items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |


#### LidarrSpec



LidarrSpec is a Lidarr instance's connection and app-wide settings. Indexers
and download clients are resources of their own that refer to it.



_Appears in:_

- [Lidarr](#lidarr)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `connection` _[AppConnection](#appconnection)_ | connection defines how to connect to the Lidarr instance. |  | Required: \{\} <br /> |
| `reconcile` _[ReconcileConfig](#reconcileconfig)_ | reconcile configures reconciliation behavior (e.g., sync interval). |  | Optional: \{\} <br /> |
| `mediaManagement` _[LidarrMediaManagement](#lidarrmediamanagement)_ | mediaManagement configures media management settings. |  | Optional: \{\} <br /> |
| `naming` _[LidarrNaming](#lidarrnaming)_ | naming configures artist and track naming formats. |  | Optional: \{\} <br /> |
| `indexerConfig` _[LidarrIndexerConfig](#lidarrindexerconfig)_ | indexerConfig configures global indexer settings. |  | Optional: \{\} <br /> |
| `downloadClientConfig` _[LidarrDownloadClientConfig](#lidarrdownloadclientconfig)_ | downloadClientConfig configures global download client behavior. |  | Optional: \{\} <br /> |
| `ui` _[LidarrUI](#lidarrui)_ | ui configures UI display settings. |  | Optional: \{\} <br /> |
| `metadataProvider` _[LidarrMetadataProvider](#lidarrmetadataprovider)_ | metadataProvider configures the tags Lidarr writes into audio files and<br />the metadata server it uses. |  | Optional: \{\} <br /> |
| `rootFolders` _[LidarrRootFolder](#lidarrrootfolder) array_ | rootFolders defines music library root folder paths. |  | Optional: \{\} <br /> |
| `remotePathMappings` _[RemotePathMapping](#remotepathmapping) array_ | remotePathMappings translates paths reported by remote download clients.<br />Entries are matched by host and remotePath. Only operator-created entries can be pruned. |  | Optional: \{\} <br /> |
| `qualityProfiles` _[QualityProfile](#qualityprofile) array_ | qualityProfiles defines quality profiles for controlling download quality preferences. |  | MaxItems: 50 <br />Optional: \{\} <br /> |
| `customFormats` _[CustomFormat](#customformat) array_ | customFormats defines custom format scoring rules for release selection. |  | Optional: \{\} <br /> |
| `qualityDefinitions` _[QualityDefinition](#qualitydefinition) array_ | qualityDefinitions sets the size limits of the app's qualities. The app<br />has a fixed set of qualities, so none is created or pruned, and qualities<br />left out keep their limits. |  | Optional: \{\} <br /> |
| `metadataConsumers` _[MetadataConsumer](#metadataconsumer) array_ | metadataConsumers configures the app's metadata writers, which it keeps<br />one of per type: none is created or pruned, and consumers left out keep<br />their settings. |  | Optional: \{\} <br /> |
| `autoTags` _[AutoTag](#autotag) array_ | autoTags tags the app's items that match each auto tag's conditions. |  | Optional: \{\} <br /> |
| `delayProfiles` _[DelayProfile](#delayprofile) array_ | delayProfiles defines delay profiles. The app checks tagged profiles in<br />the order listed, and the default profile, the one without tags, last.<br />Only operator-created profiles can be pruned, so the default never is. |  | MaxItems: 50 <br />Optional: \{\} <br /> |
| `metadataProfiles` _[LidarrMetadataProfile](#lidarrmetadataprofile) array_ | metadataProfiles defines metadata profiles, matched by name: which album<br />types and release statuses Lidarr considers for an artist. Root folders<br />and import lists can name a profile declared here. |  | Optional: \{\} <br /> |
| `releaseProfiles` _[UnnamedReleaseProfile](#unnamedreleaseprofile) array_ | releaseProfiles defines release profiles: terms a release must or must<br />not contain. The app gives them no name, so each is matched by its terms,<br />indexer and tags. Changing any of those makes a new profile, and prune<br />deletes the old one if the operator created it. |  | MaxItems: 50 <br />Optional: \{\} <br /> |
| `tags` _[Tag](#tag) array_ | tags defines tags for linking resources together. |  | Optional: \{\} <br /> |
| `notifications` _[LidarrNotification](#lidarrnotification) array_ | notifications defines notification/connection configurations. |  | Optional: \{\} <br /> |
| `importLists` _[LidarrImportList](#lidarrimportlist) array_ | importLists defines import list configurations for automatic content addition. |  | Optional: \{\} <br /> |


#### LidarrStatus



LidarrStatus defines the observed state of Lidarr.

_Validation:_

- MinProperties: 1

_Appears in:_

- [Lidarr](#lidarr)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | conditions represent the current state of the resource. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | observedGeneration is the most recent generation observed. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `differences` _[Difference](#difference) array_ | differences is the plan from the latest observe pass. When Ready is false,<br />the plan may cover only the sections that were successfully compared. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `differencesTruncated` _boolean_ | differencesTruncated indicates the observe plan exceeded the reporting limit. |  | Optional: \{\} <br /> |
| `lastSyncTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | lastSyncTime is the timestamp of the last successful reconciliation. |  | Optional: \{\} <br /> |
| `managedResources` _[ManagedResource](#managedresource) array_ | managedResources records the items the operator created, keyed by<br />resource type. Prune and deletion only remove items listed here, so<br />items created outside the operator are never deleted. |  | Optional: \{\} <br /> |
| `appUrl` _string_ | appUrl is the address of the app managedResources belongs to, as the<br />last pass reached it. A pass that reaches a different address starts<br />with nothing owned, so prune and deletion never touch another app's<br />items of the same names. |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### LidarrUI



LidarrUI configures UI display settings.



_Appears in:_

- [LidarrSpec](#lidarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `firstDayOfWeek` _integer_ | firstDayOfWeek is the first day of the week. 0=Sunday, 1=Monday. |  | Maximum: 1 <br />Minimum: 0 <br />Optional: \{\} <br /> |
| `shortDateFormat` _string_ | shortDateFormat is the short date display format. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `longDateFormat` _string_ | longDateFormat is the long date display format. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `timeFormat` _string_ | timeFormat is the time display format. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `showRelativeDates` _boolean_ | showRelativeDates shows relative dates (today, yesterday). |  | Optional: \{\} <br /> |
| `theme` _string_ | theme is the UI theme. |  | Enum: [auto dark light] <br />Optional: \{\} <br /> |
| `enableColorImpairedMode` _boolean_ | enableColorImpairedMode enables color-impaired accessibility mode. |  | Optional: \{\} <br /> |
| `uiLanguage` _integer_ | uiLanguage is the UI language ID. 1=English. |  | Optional: \{\} <br /> |


#### LocalObjectReference



LocalObjectReference names another resource of a known kind in the same
namespace.



_Appears in:_

- [LidarrDownloadClientSpec](#lidarrdownloadclientspec)
- [LidarrIndexerSpec](#lidarrindexerspec)
- [RadarrDownloadClientSpec](#radarrdownloadclientspec)
- [RadarrIndexerSpec](#radarrindexerspec)
- [ReadarrDownloadClientSpec](#readarrdownloadclientspec)
- [ReadarrIndexerSpec](#readarrindexerspec)
- [SonarrDownloadClientSpec](#sonarrdownloadclientspec)
- [SonarrIndexerSpec](#sonarrindexerspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the referenced resource's name. |  | MaxLength: 253 <br />MinLength: 1 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$` <br />Required: \{\} <br /> |


#### Maintainerr



Maintainerr configures a Maintainerr instance the operator connects to.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `arrchitect.dev/v1alpha1` | | |
| `kind` _string_ | `Maintainerr` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[MaintainerrSpec](#maintainerrspec)_ | spec is the desired state of the Maintainerr. |  | Required: \{\} <br /> |
| `status` _[MaintainerrStatus](#maintainerrstatus)_ | status is the observed state of the Maintainerr. |  | MinProperties: 1 <br />Optional: \{\} <br /> |


#### MaintainerrArrServer



MaintainerrArrServer is a Sonarr or Radarr server in Maintainerr.



_Appears in:_

- [MaintainerrSpec](#maintainerrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name identifies the server here and in ruleGroups[].sonarrServerName and<br />ruleGroups[].radarrServerName. It is the server name Maintainerr shows. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `appRef` _[AppRef](#appref)_ | appRef names the server's resource, a Sonarr in sonarr or a Radarr in<br />radarr, whose connection is used in place of url and apiKeySecretRef. |  | Optional: \{\} <br /> |
| `url` _string_ | url is the server URL as Maintainerr reaches it (e.g., http://radarr.media.svc.cluster.local:7878). |  | MinLength: 1 <br />Pattern: `^https?://` <br />Optional: \{\} <br /> |
| `apiKeySecretRef` _[SecretKeyRef](#secretkeyref)_ | apiKeySecretRef references a Secret containing the server's API key. |  | Optional: \{\} <br /> |
| `tagExclusions` _boolean_ | tagExclusions excludes media carrying exclusionTag in this server from<br />every rule group. |  | Optional: \{\} <br /> |
| `exclusionTag` _string_ | exclusionTag is the tag tagExclusions looks for. Maintainerr uses "dnd"<br />when it is unset. |  | MinLength: 1 <br />Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |
| `untagOnUnexclude` _boolean_ | untagOnUnexclude removes exclusionTag from media when it is no longer<br />excluded in Maintainerr. |  | Optional: \{\} <br /> |


#### MaintainerrConnection



MaintainerrConnection defines how the operator reaches Maintainerr. Maintainerr
has no API authentication; restrict access to it at the network level.



_Appears in:_

- [MaintainerrSpec](#maintainerrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `url` _string_ | url is the base URL of Maintainerr, including any BASE_PATH<br />(e.g., http://maintainerr.media.svc.cluster.local:6246). |  | MinLength: 1 <br />Pattern: `^https?://` <br />Required: \{\} <br /> |
| `tls` _[TLSConfig](#tlsconfig)_ | tls configures TLS settings for the connection.<br />Only needed when Maintainerr uses HTTPS with self-signed or private CA certificates. |  | Optional: \{\} <br /> |


#### MaintainerrCustomValue



MaintainerrCustomValue is a literal rule value.



_Appears in:_

- [MaintainerrRule](#maintainerrrule)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _string_ | type is how value is read. custom_days is a number of days, which date<br />properties compare relative to now. date takes an ISO date. boolean takes<br />"true" or "false". text_list takes a JSON array or a single value. |  | Enum: [number custom_days date text text_list boolean] <br />Required: \{\} <br /> |
| `value` _[IntOrString](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#intorstring-intstr-util)_ | value is the literal. Quote booleans: value: "true". |  | Required: \{\} <br /> |


#### MaintainerrJellyfin



MaintainerrJellyfin connects Maintainerr to a Jellyfin server.

_Validation:_

- MinProperties: 1

_Appears in:_

- [MaintainerrMediaServer](#maintainerrmediaserver)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `appRef` _[AppRef](#appref)_ | appRef names the Jellyfin resource whose connection URL and API key are<br />used in place of url and apiKeySecretRef. That resource must set its<br />connection's apiKeySecretRef. |  | Optional: \{\} <br /> |
| `url` _string_ | url is the Jellyfin URL as Maintainerr reaches it (e.g., http://jellyfin.media.svc.cluster.local:8096). |  | MinLength: 1 <br />Pattern: `^https?://` <br />Optional: \{\} <br /> |
| `apiKeySecretRef` _[SecretKeyRef](#secretkeyref)_ | apiKeySecretRef references a Secret containing a Jellyfin API key. |  | Optional: \{\} <br /> |
| `userId` _string_ | userId is the Jellyfin administrator Maintainerr acts as. Maintainerr<br />picks the first administrator when it is unset. |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### MaintainerrJobs



MaintainerrJobs sets Maintainerr's job schedules as cron expressions.



_Appears in:_

- [MaintainerrSpec](#maintainerrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `rules` _string_ | rules is when Maintainerr evaluates rule groups (e.g., "0 0-23/8 * * *"). |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `collections` _string_ | collections is when Maintainerr acts on media whose time in a collection<br />has run out (e.g., "0 0-23/12 * * *"). |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### MaintainerrMediaServer



MaintainerrMediaServer selects the media server Maintainerr manages.



_Appears in:_

- [MaintainerrSpec](#maintainerrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `plex` _[MaintainerrPlex](#maintainerrplex)_ | plex connects Maintainerr to a Plex server. |  | MinProperties: 1 <br />Optional: \{\} <br /> |
| `jellyfin` _[MaintainerrJellyfin](#maintainerrjellyfin)_ | jellyfin connects Maintainerr to a Jellyfin server. Maintainerr tests the<br />connection before saving it, so Jellyfin must be reachable from Maintainerr. |  | MinProperties: 1 <br />Optional: \{\} <br /> |


#### MaintainerrNotification



MaintainerrNotification is one place Maintainerr sends notifications to.



_Appears in:_

- [MaintainerrSpec](#maintainerrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name identifies the notification. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `agent` _string_ | agent is the service notifications go to. |  | Enum: [discord email gotify ntfy pushbullet pushover slack telegram webhook lunasea] <br />Required: \{\} <br /> |
| `enabled` _boolean_ | enabled turns the notification on. A new one is on unless this says otherwise. |  | Optional: \{\} <br /> |
| `types` _string array_ | types are the events that send a notification. |  | items:Enum: [mediaAddedToCollection mediaRemovedFromCollection mediaAboutToBeHandled mediaHandled ruleHandlingFailed collectionHandlingFailed overlayApplied overlayReverted updateAvailable] <br />Optional: \{\} <br /> |
| `aboutScale` _integer_ | aboutScale is how many days before media is handled mediaAboutToBeHandled<br />is sent. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `options` _[ConfigField](#configfield) array_ | options are the agent's settings, such as botUsername or jsonPayload,<br />each a value or read from a Secret, such as webhookUrl or authPass.<br />Values keep their type. |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |


#### MaintainerrPlex



MaintainerrPlex connects Maintainerr to a Plex server. The operator turns on
Maintainerr's manual mode, so Maintainerr does not replace these values with
another address it discovers through plex.tv.

_Validation:_

- MinProperties: 1

_Appears in:_

- [MaintainerrMediaServer](#maintainerrmediaserver)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `appRef` _[AppRef](#appref)_ | appRef names the Plex resource whose connection URL and token are used in<br />place of host, port, ssl and tokenSecretRef. |  | Optional: \{\} <br /> |
| `host` _string_ | host is the Plex host as Maintainerr reaches it, without a scheme<br />(e.g., plex.media.svc.cluster.local). |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `port` _integer_ | port is the Plex port. Defaults to 32400. |  | Maximum: 65535 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `ssl` _boolean_ | ssl connects to Plex over HTTPS. |  | Optional: \{\} <br /> |
| `tokenSecretRef` _[SecretKeyRef](#secretkeyref)_ | tokenSecretRef references a Secret containing a Plex token for an account<br />with access to the server. |  | Optional: \{\} <br /> |


#### MaintainerrRule



MaintainerrRule compares a property of the media with a value or with another
property. It uses the names Maintainerr's rule YAML export uses.

_Validation:_

- AtMostOneOf: [lastValue customValue]

_Appears in:_

- [MaintainerrRuleSection](#maintainerrrulesection)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `operator` _string_ | operator combines this rule with the rules before it in the section.<br />Required on every rule but a section's first, and not allowed on the first. |  | Enum: [AND OR] <br />Optional: \{\} <br /> |
| `firstValue` _string_ | firstValue is the property compared, as Application.property (e.g.,<br />Plex.addDate, Jellyfin.viewCount, Radarr.fileSize). Plex and Jellyfin<br />properties must belong to the configured media server. A name Maintainerr<br />lists twice resolves to the one not marked deprecated. |  | MinLength: 1 <br />Pattern: `^[A-Za-z]+\.[A-Za-z0-9_]+$` <br />Required: \{\} <br /> |
| `action` _string_ | action is the comparison. |  | Enum: [BIGGER SMALLER EQUALS NOT_EQUALS CONTAINS BEFORE AFTER IN_LAST IN_NEXT NOT_CONTAINS CONTAINS_PARTIAL NOT_CONTAINS_PARTIAL CONTAINS_ALL NOT_CONTAINS_ALL COUNT_EQUALS COUNT_NOT_EQUALS COUNT_BIGGER COUNT_SMALLER EXISTS NOT_EXISTS] <br />Required: \{\} <br /> |
| `lastValue` _string_ | lastValue is a second property to compare against, as Application.property.<br />Set lastValue or customValue, not both. |  | MinLength: 1 <br />Pattern: `^[A-Za-z]+\.[A-Za-z0-9_]+$` <br />Optional: \{\} <br /> |
| `customValue` _[MaintainerrCustomValue](#maintainerrcustomvalue)_ | customValue is a literal value to compare against. |  | Optional: \{\} <br /> |
| `arrDiskPath` _string_ | arrDiskPath limits disk-space properties to one Sonarr or Radarr root folder. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `username` _string_ | username is the media server user that per-user properties (viewCountByUser,<br />watchTimeByUser, lastViewedAtByUser) are read for. Required by those<br />properties and not allowed on others. |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### MaintainerrRuleGroup



MaintainerrRuleGroup is a set of rules, the collection the matching media goes
into and what Maintainerr does with it.



_Appears in:_

- [MaintainerrSpec](#maintainerrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name identifies the rule group and names its collection. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `description` _string_ | description is shown on the collection. An empty string means none. |  | Optional: \{\} <br /> |
| `libraryName` _string_ | libraryName is the title of the media server library the rules run<br />against. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `dataType` _string_ | dataType is what a show library's rules match: whole shows, seasons or<br />episodes. Movie libraries always match movies. Changing it empties the<br />collection. |  | Enum: [movie show season episode] <br />Optional: \{\} <br /> |
| `active` _boolean_ | active runs the rule group. Inactive groups keep their collection but are<br />not evaluated or acted on. A new group is active unless this is false. |  | Optional: \{\} <br /> |
| `arrAction` _string_ | arrAction is what Maintainerr does with media once actionAfterDays have<br />passed. It runs through radarrServerName for movies and sonarrServerName for shows,<br />seasons and episodes. Without either, the media server acts and only delete<br />and doNothing apply. Through Radarr, movies take delete,<br />unmonitorDeleteAll, unmonitor, doNothing or changeQualityProfile. Through<br />Sonarr, shows take the same and unmonitorDeleteExisting; seasons take<br />delete, deleteShowIfEmpty, unmonitorDeleteExisting, unmonitor,<br />unmonitorShowIfEmpty or doNothing; episodes take delete, unmonitor or<br />doNothing. changeQualityProfile needs qualityProfileName. |  | Enum: [delete unmonitorDeleteAll unmonitorDeleteExisting unmonitor doNothing deleteShowIfEmpty unmonitorShowIfEmpty changeQualityProfile] <br />Required: \{\} <br /> |
| `actionAfterDays` _integer_ | actionAfterDays is how long media stays in the collection before arrAction<br />runs. A new group without it fills its collection but never acts. Removing<br />it later leaves Maintainerr's value in place: Maintainerr cannot clear it. |  | Maximum: 36500 <br />Minimum: 0 <br />Optional: \{\} <br /> |
| `radarrServerName` _string_ | radarrServerName names the spec.radarr server to act through. Required when a<br />rule reads Radarr. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `sonarrServerName` _string_ | sonarrServerName names the spec.sonarr server to act through. Required when a<br />rule reads Sonarr. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `qualityProfileName` _string_ | qualityProfileName is the name of the Sonarr or Radarr quality profile<br />that<br />changeQualityProfile switches media to. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `listExclusions` _boolean_ | listExclusions adds deleted media to the Sonarr or Radarr import list<br />exclusions, so lists do not add it again. |  | Optional: \{\} <br /> |
| `cleanupLeftoverFolders` _boolean_ | cleanupLeftoverFolders deletes folders a deleting action leaves behind.<br />Maintainerr supports it for unmonitorDeleteAll on movies and shows,<br />unmonitorDeleteExisting on shows and seasons, and delete or<br />deleteShowIfEmpty on seasons. |  | Optional: \{\} <br /> |
| `forceSeerr` _boolean_ | forceSeerr removes the media's requests from Seerr when it is acted on,<br />even if Seerr is not otherwise involved. Not supported for episodes. |  | Optional: \{\} <br /> |
| `tagInArr` _boolean_ | tagInArr tags collection members in Sonarr or Radarr. |  | Optional: \{\} <br /> |
| `keepInMaintainerrOnly` _boolean_ | keepInMaintainerrOnly keeps the collection in Maintainerr without creating<br />it on the media server. |  | Optional: \{\} <br /> |
| `visibleOnHome` _boolean_ | visibleOnHome shows the collection on the media server's home screen. |  | Optional: \{\} <br /> |
| `visibleOnRecommended` _boolean_ | visibleOnRecommended shows the collection in the library's recommendations. |  | Optional: \{\} <br /> |
| `schedule` _string_ | schedule is a cron expression for this group's rule runs. An empty string<br />runs the group on spec.jobs.rules, as a new group does. |  | Optional: \{\} <br /> |
| `notificationNames` _string array_ | notificationNames names the spec.notifications, or notifications made<br />in Maintainerr, that report on this group. Unset, the group keeps the<br />ones it has. |  | Optional: \{\} <br /> |
| `sections` _[MaintainerrRuleSection](#maintainerrrulesection) array_ | sections are evaluated in order. Rules within a section combine with each<br />other first; each section then combines with the result of the ones before<br />it. |  | MinItems: 1 <br />Required: \{\} <br /> |


#### MaintainerrRuleSection



MaintainerrRuleSection is a group of rules evaluated together.



_Appears in:_

- [MaintainerrRuleGroup](#maintainerrrulegroup)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `operator` _string_ | operator combines this section with the sections before it. Required on<br />every section but the first, and not allowed on the first. |  | Enum: [AND OR] <br />Optional: \{\} <br /> |
| `rules` _[MaintainerrRule](#maintainerrrule) array_ | rules are combined in order, each with the result of the ones before it. |  | AtMostOneOf: [lastValue customValue] <br />MinItems: 1 <br />Required: \{\} <br /> |


#### MaintainerrSeerrConnection



MaintainerrSeerrConnection connects Maintainerr to Seerr.

_Validation:_

- MinProperties: 1

_Appears in:_

- [MaintainerrSpec](#maintainerrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `appRef` _[AppRef](#appref)_ | appRef names the Seerr resource whose connection URL and API key are used<br />in place of url and apiKeySecretRef. That resource must set its<br />connection's apiKeySecretRef. |  | Optional: \{\} <br /> |
| `url` _string_ | url is Seerr's URL as Maintainerr reaches it. |  | MinLength: 1 <br />Pattern: `^https?://` <br />Optional: \{\} <br /> |
| `apiKeySecretRef` _[SecretKeyRef](#secretkeyref)_ | apiKeySecretRef references a Secret containing Seerr's API key. |  | Optional: \{\} <br /> |


#### MaintainerrServiceConnection



MaintainerrServiceConnection connects Maintainerr to a service by URL and API key.



_Appears in:_

- [MaintainerrSpec](#maintainerrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `url` _string_ | url is the service URL as Maintainerr reaches it. |  | MinLength: 1 <br />Pattern: `^https?://` <br />Required: \{\} <br /> |
| `apiKeySecretRef` _[SecretKeyRef](#secretkeyref)_ | apiKeySecretRef references a Secret containing the service's API key. |  | Required: \{\} <br /> |


#### MaintainerrSpec



MaintainerrSpec defines the desired state of Maintainerr.



_Appears in:_

- [Maintainerr](#maintainerr)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `connection` _[MaintainerrConnection](#maintainerrconnection)_ | connection defines how to connect to the Maintainerr instance. |  | Required: \{\} <br /> |
| `reconcile` _[ReconcileConfig](#reconcileconfig)_ | reconcile configures reconciliation behavior (e.g., sync interval). |  | Optional: \{\} <br /> |
| `mediaServer` _[MaintainerrMediaServer](#maintainerrmediaserver)_ | mediaServer connects Maintainerr to Plex or Jellyfin. The operator sets the<br />media server on a fresh Maintainerr only: switching an existing one deletes<br />every collection, so a different server already in use is reported as an<br />error instead. |  | Optional: \{\} <br /> |
| `sonarr` _[MaintainerrArrServer](#maintainerrarrserver) array_ | sonarr lists the Sonarr servers rule groups can act through. |  | Optional: \{\} <br /> |
| `radarr` _[MaintainerrArrServer](#maintainerrarrserver) array_ | radarr lists the Radarr servers rule groups can act through. |  | Optional: \{\} <br /> |
| `seerr` _[MaintainerrSeerrConnection](#maintainerrseerrconnection)_ | seerr connects Maintainerr to Seerr (or Overseerr or Jellyseerr), which<br />rules can read and which Maintainerr clears requests in. |  | MinProperties: 1 <br />Optional: \{\} <br /> |
| `tautulli` _[MaintainerrServiceConnection](#maintainerrserviceconnection)_ | tautulli connects Maintainerr to Tautulli. Rules can read it only when<br />Plex is the media server. |  | Optional: \{\} <br /> |
| `jobs` _[MaintainerrJobs](#maintainerrjobs)_ | jobs sets when Maintainerr runs its rules and acts on its collections. |  | Optional: \{\} <br /> |
| `ruleGroups` _[MaintainerrRuleGroup](#maintainerrrulegroup) array_ | ruleGroups are the rules that put media into a collection and the action<br />Maintainerr takes on it. Each group is matched by name. |  | Optional: \{\} <br /> |
| `notifications` _[MaintainerrNotification](#maintainerrnotification) array_ | notifications defines where Maintainerr sends notifications, matched by<br />name. A notification reports only on the rule groups that name it. |  | Optional: \{\} <br /> |


#### MaintainerrStatus



MaintainerrStatus defines the observed state of Maintainerr.

_Validation:_

- MinProperties: 1

_Appears in:_

- [Maintainerr](#maintainerr)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | conditions represent the current state of the resource. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | observedGeneration is the most recent generation observed. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `differences` _[Difference](#difference) array_ | differences is the plan from the latest observe pass. When Ready is false,<br />the plan may cover only the sections that were successfully compared. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `differencesTruncated` _boolean_ | differencesTruncated indicates the observe plan exceeded the reporting limit. |  | Optional: \{\} <br /> |
| `lastSyncTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | lastSyncTime is the timestamp of the last successful reconciliation. |  | Optional: \{\} <br /> |
| `managedResources` _[ManagedResource](#managedresource) array_ | managedResources records the items the operator created, keyed by<br />resource type. Prune and deletion only remove items listed here, so<br />items created outside the operator are never deleted. |  | Optional: \{\} <br /> |
| `appUrl` _string_ | appUrl is the address of the app managedResources belongs to, as the<br />last pass reached it. A pass that reaches a different address starts<br />with nothing owned, so prune and deletion never touch another app's<br />items of the same names. |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### ManagedID



ManagedID is the ID of an item the operator created.



_Appears in:_

- [ItemStatus](#itemstatus)
- [LidarrDownloadClientStatus](#lidarrdownloadclientstatus)
- [LidarrIndexerStatus](#lidarrindexerstatus)
- [RadarrDownloadClientStatus](#radarrdownloadclientstatus)
- [RadarrIndexerStatus](#radarrindexerstatus)
- [ReadarrDownloadClientStatus](#readarrdownloadclientstatus)
- [ReadarrIndexerStatus](#readarrindexerstatus)
- [SonarrDownloadClientStatus](#sonarrdownloadclientstatus)
- [SonarrIndexerStatus](#sonarrindexerstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the item's name. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `id` _integer_ | id is the ID the app gave the item. |  | Minimum: 1 <br />Required: \{\} <br /> |


#### ManagedResource



ManagedResource lists the items of one type the operator created.



_Appears in:_

- [AutobrrStatus](#autobrrstatus)
- [BazarrStatus](#bazarrstatus)
- [ConfigStatus](#configstatus)
- [FlareSolverrStatus](#flaresolverrstatus)
- [JellyfinStatus](#jellyfinstatus)
- [LidarrDownloadClientStatus](#lidarrdownloadclientstatus)
- [LidarrIndexerStatus](#lidarrindexerstatus)
- [LidarrStatus](#lidarrstatus)
- [MaintainerrStatus](#maintainerrstatus)
- [PlexStatus](#plexstatus)
- [ProwlarrStatus](#prowlarrstatus)
- [QBittorrentStatus](#qbittorrentstatus)
- [RadarrDownloadClientStatus](#radarrdownloadclientstatus)
- [RadarrIndexerStatus](#radarrindexerstatus)
- [RadarrStatus](#radarrstatus)
- [ReadarrDownloadClientStatus](#readarrdownloadclientstatus)
- [ReadarrIndexerStatus](#readarrindexerstatus)
- [ReadarrStatus](#readarrstatus)
- [SabnzbdStatus](#sabnzbdstatus)
- [SeerrStatus](#seerrstatus)
- [SonarrDownloadClientStatus](#sonarrdownloadclientstatus)
- [SonarrIndexerStatus](#sonarrindexerstatus)
- [SonarrStatus](#sonarrstatus)
- [TdarrStatus](#tdarrstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _string_ | type is the kind of item, such as downloadClients. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `names` _string array_ | names are the items of that type the operator created. |  | Required: \{\} <br /> |


#### MetadataConsumer



MetadataConsumer configures one of the metadata writers the app keeps one
of per type, such as the Kodi (XBMC) / Emby one that writes NFO files and
images beside the media.



_Appears in:_

- [LidarrSpec](#lidarrspec)
- [RadarrSpec](#radarrspec)
- [SonarrSpec](#sonarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `implementation` _string_ | implementation is the consumer's type: XbmcMetadata (Kodi (XBMC) / Emby),<br />RoksboxMetadata or WdtvMetadata; PlexMetadata or KometaMetadata in Sonarr;<br />MediaBrowserMetadata (Emby legacy) in Radarr. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `enable` _boolean_ | enable turns the consumer on. Left out, the consumer stays on or off as the<br />app has it. |  | Optional: \{\} <br /> |
| `fields` _[MetadataConsumerField](#metadataconsumerfield) array_ | fields sets the consumer's settings by name, such as seriesMetadata or<br />movieImages, as the app's /metadata/schema lists them. Fields left out<br />keep their values. |  | Optional: \{\} <br /> |


#### MetadataConsumerField



MetadataConsumerField is one setting of a metadata consumer.



_Appears in:_

- [MetadataConsumer](#metadataconsumer)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the field name. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `value` _[FieldValue](#fieldvalue)_ | value is the field value: a string, number or boolean. |  | Type:  <br />Required: \{\} <br /> |


#### Notification



Notification holds the notification fields Sonarr, Radarr, Lidarr, Readarr
and Prowlarr share.



_Appears in:_

- [LidarrNotification](#lidarrnotification)
- [ProwlarrNotification](#prowlarrnotification)
- [RadarrNotification](#radarrnotification)
- [ReadarrNotification](#readarrnotification)
- [SonarrNotification](#sonarrnotification)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name of the notification. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `implementation` _string_ | implementation is the notification type (e.g., Discord, Slack, Webhook, Email). |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `configContract` _string_ | configContract is the configuration contract name for the implementation.<br />Defaults to the contract the app's schema lists for the implementation. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `tagLabels` _string array_ | tagLabels references tags by label, resolved against the app on each<br />reconciliation. A missing or ambiguous label blocks writes, and an empty<br />list clears the tags. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |
| `fields` _[ConfigField](#configfield) array_ | fields defines the notification's configuration fields (e.g., webhook URL, API token). |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |
| `onGrab` _boolean_ | onGrab fires when a release is grabbed (sent to download client). |  | Optional: \{\} <br /> |
| `onHealthIssue` _boolean_ | onHealthIssue fires when a health check fails. |  | Optional: \{\} <br /> |
| `includeHealthWarnings` _boolean_ | includeHealthWarnings includes health warnings (not just errors) in notifications. |  | Optional: \{\} <br /> |
| `onApplicationUpdate` _boolean_ | onApplicationUpdate fires when the application is updated. |  | Optional: \{\} <br /> |


#### Plex



Plex configures a Plex instance the operator connects to.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `arrchitect.dev/v1alpha1` | | |
| `kind` _string_ | `Plex` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[PlexSpec](#plexspec)_ | spec is the desired state of the Plex. |  | Required: \{\} <br /> |
| `status` _[PlexStatus](#plexstatus)_ | status is the observed state of the Plex. |  | MinProperties: 1 <br />Optional: \{\} <br /> |


#### PlexConnection



PlexConnection defines how the operator connects to Plex.



_Appears in:_

- [PlexSpec](#plexspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `url` _string_ | url is the base URL of the Plex server (e.g., http://plex.media.svc.cluster.local:32400). |  | MinLength: 1 <br />Pattern: `^https?://` <br />Required: \{\} <br /> |
| `tokenSecretRef` _[SecretKeyRef](#secretkeyref)_ | tokenSecretRef references a Secret containing a Plex token. |  | Required: \{\} <br /> |
| `tls` _[TLSConfig](#tlsconfig)_ | tls configures TLS settings for the connection.<br />Only needed when Plex uses HTTPS with self-signed or private CA certificates. |  | Optional: \{\} <br /> |


#### PlexLibrary



PlexLibrary defines a Plex media library.



_Appears in:_

- [PlexSpec](#plexspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name of the library. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `type` _string_ | type is the library type. |  | Enum: [movie show artist photo] <br />Required: \{\} <br /> |
| `paths` _string array_ | paths is the list of media folder paths. |  | Required: \{\} <br /> |
| `language` _string_ | language is the library language (ISO 639-1). |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `scanner` _string_ | scanner is the scanner type. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `agent` _string_ | agent is the metadata agent to use. |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### PlexNetwork



PlexNetwork configures Plex network settings.



_Appears in:_

- [PlexSpec](#plexspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `secureConnections` _string_ | secureConnections controls whether clients must, should or can't use<br />secure connections. |  | Enum: [required preferred disabled] <br />Optional: \{\} <br /> |
| `customServerAccessUrls` _string_ | customServerAccessUrls is a comma-separated list of custom access URLs. An<br />empty string clears the list. |  | Optional: \{\} <br /> |
| `allowedNetworks` _string_ | allowedNetworks is a comma-separated list of networks allowed without auth.<br />An empty string allows none. |  | Optional: \{\} <br /> |
| `enableIPv6` _boolean_ | enableIPv6 enables IPv6 support. |  | Optional: \{\} <br /> |
| `manualPortMappingMode` _boolean_ | manualPortMappingMode uses manualPortMappingPort as the public port for<br />remote access instead of finding one. |  | Optional: \{\} <br /> |
| `manualPortMappingPort` _integer_ | manualPortMappingPort is the public port for remote access. |  | Maximum: 65535 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `relayEnabled` _boolean_ | relayEnabled lets clients that can't connect directly go through Plex's relay. |  | Optional: \{\} <br /> |
| `gdmEnabled` _boolean_ | gdmEnabled announces the server to clients on the local network. |  | Optional: \{\} <br /> |
| `webhooksEnabled` _boolean_ | webhooksEnabled sends events to the webhooks set up in the Plex account. |  | Optional: \{\} <br /> |
| `preferredNetworkInterface` _string_ | preferredNetworkInterface is the interface Plex uses, such as eth0. An<br />empty string means any. |  | Optional: \{\} <br /> |


#### PlexServer



PlexServer configures Plex server settings.



_Appears in:_

- [PlexSpec](#plexspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `friendlyName` _string_ | friendlyName is the server's display name. An empty string means the<br />computer's name. |  | Optional: \{\} <br /> |
| `enableRemoteAccess` _boolean_ | enableRemoteAccess allows access from outside the local network. |  | Optional: \{\} <br /> |
| `logDebug` _boolean_ | logDebug enables debug logging. |  | Optional: \{\} <br /> |
| `autoEmptyTrash` _boolean_ | autoEmptyTrash automatically empties the trash. |  | Optional: \{\} <br /> |
| `scanMyLibraryAutomatically` _boolean_ | scanMyLibraryAutomatically enables automatic library scanning. |  | Optional: \{\} <br /> |
| `scanMyLibraryPeriodically` _boolean_ | scanMyLibraryPeriodically enables periodic library scanning. |  | Optional: \{\} <br /> |
| `runPartialScan` _boolean_ | runPartialScan scans only the folders that changed when changes<br />are detected. |  | Optional: \{\} <br /> |
| `libraryScanInterval` _integer_ | libraryScanInterval is how often, in seconds, scanMyLibraryPeriodically scans. |  | Enum: [900 1800 3600 7200 21600 43200 86400] <br />Optional: \{\} <br /> |
| `scannerLowPriority` _boolean_ | scannerLowPriority runs scans at a lower priority. |  | Optional: \{\} <br /> |
| `allowMediaDeletion` _boolean_ | allowMediaDeletion lets the server owner delete media from Plex apps. |  | Optional: \{\} <br /> |
| `videoPlayedThreshold` _integer_ | videoPlayedThreshold is how far, in percent, a video must play to count as watched. |  | Enum: [70 75 80 85 90 95] <br />Optional: \{\} <br /> |
| `generateVideoPreviewThumbnails` _string_ | generateVideoPreviewThumbnails is when Plex makes the thumbnails shown<br />while seeking: never, as a scheduled task, or also as media is added. |  | Enum: [never scheduled asap] <br />Optional: \{\} <br /> |
| `generateChapterThumbnails` _string_ | generateChapterThumbnails is when Plex makes chapter thumbnails. |  | Enum: [never scheduled asap] <br />Optional: \{\} <br /> |
| `loudnessAnalysis` _string_ | loudnessAnalysis is when Plex analyzes audio loudness. |  | Enum: [never scheduled asap] <br />Optional: \{\} <br /> |
| `butlerStartHour` _integer_ | butlerStartHour is the hour scheduled maintenance tasks may start. |  | Maximum: 23 <br />Minimum: 0 <br />Optional: \{\} <br /> |
| `butlerEndHour` _integer_ | butlerEndHour is the hour scheduled maintenance tasks must stop. |  | Maximum: 23 <br />Minimum: 0 <br />Optional: \{\} <br /> |
| `butlerTaskBackupDatabase` _boolean_ | butlerTaskBackupDatabase backs up the database every three days. |  | Optional: \{\} <br /> |
| `butlerDatabaseBackupPath` _string_ | butlerDatabaseBackupPath is where database backups go. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `butlerTaskOptimizeDatabase` _boolean_ | butlerTaskOptimizeDatabase optimizes the database every week. |  | Optional: \{\} <br /> |
| `butlerTaskCleanOldBundles` _boolean_ | butlerTaskCleanOldBundles removes old metadata bundles every week. |  | Optional: \{\} <br /> |
| `butlerTaskCleanOldCacheFiles` _boolean_ | butlerTaskCleanOldCacheFiles removes old cache files every week. |  | Optional: \{\} <br /> |
| `butlerTaskRefreshLocalMedia` _boolean_ | butlerTaskRefreshLocalMedia refreshes local metadata every three days. |  | Optional: \{\} <br /> |
| `butlerTaskRefreshLibraries` _boolean_ | butlerTaskRefreshLibraries scans the libraries during maintenance. |  | Optional: \{\} <br /> |
| `butlerTaskUpgradeMediaAnalysis` _boolean_ | butlerTaskUpgradeMediaAnalysis upgrades media analysis during maintenance. |  | Optional: \{\} <br /> |
| `butlerTaskRefreshPeriodicMetadata` _boolean_ | butlerTaskRefreshPeriodicMetadata refreshes metadata periodically. |  | Optional: \{\} <br /> |
| `butlerTaskDeepMediaAnalysis` _boolean_ | butlerTaskDeepMediaAnalysis analyzes media in depth during maintenance. |  | Optional: \{\} <br /> |
| `dlnaEnabled` _boolean_ | dlnaEnabled runs the DLNA server. |  | Optional: \{\} <br /> |
| `sendCrashReports` _boolean_ | sendCrashReports sends crash reports to Plex. |  | Optional: \{\} <br /> |
| `logVerbose` _boolean_ | logVerbose enables verbose logging. |  | Optional: \{\} <br /> |


#### PlexSpec



PlexSpec defines the desired state of Plex.



_Appears in:_

- [Plex](#plex)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `connection` _[PlexConnection](#plexconnection)_ | connection defines how to connect to the Plex instance. |  | Required: \{\} <br /> |
| `reconcile` _[ReconcileConfig](#reconcileconfig)_ | reconcile configures reconciliation behavior (e.g., sync interval). |  | Optional: \{\} <br /> |
| `server` _[PlexServer](#plexserver)_ | server configures Plex server settings. |  | Optional: \{\} <br /> |
| `transcoder` _[PlexTranscoder](#plextranscoder)_ | transcoder configures transcoding and hardware acceleration. |  | Optional: \{\} <br /> |
| `libraries` _[PlexLibrary](#plexlibrary) array_ | libraries defines media libraries, matched by name. An existing library<br />keeps the declared agent, scanner, language and folders: folders it<br />doesn't list are removed. Libraries are never deleted, and a library's<br />type can't change in place. |  | Optional: \{\} <br /> |
| `network` _[PlexNetwork](#plexnetwork)_ | network configures network settings. |  | Optional: \{\} <br /> |


#### PlexStatus



PlexStatus defines the observed state of Plex.

_Validation:_

- MinProperties: 1

_Appears in:_

- [Plex](#plex)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | conditions represent the current state of the resource. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | observedGeneration is the most recent generation observed. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `differences` _[Difference](#difference) array_ | differences is the plan from the latest observe pass. When Ready is false,<br />the plan may cover only the sections that were successfully compared. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `differencesTruncated` _boolean_ | differencesTruncated indicates the observe plan exceeded the reporting limit. |  | Optional: \{\} <br /> |
| `lastSyncTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | lastSyncTime is the timestamp of the last successful reconciliation. |  | Optional: \{\} <br /> |
| `managedResources` _[ManagedResource](#managedresource) array_ | managedResources records the items the operator created, keyed by<br />resource type. Prune and deletion only remove items listed here, so<br />items created outside the operator are never deleted. |  | Optional: \{\} <br /> |
| `appUrl` _string_ | appUrl is the address of the app managedResources belongs to, as the<br />last pass reached it. A pass that reaches a different address starts<br />with nothing owned, so prune and deletion never touch another app's<br />items of the same names. |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### PlexTranscoder



PlexTranscoder configures transcoding settings.



_Appears in:_

- [PlexSpec](#plexspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `hardwareAcceleratedCodecs` _boolean_ | hardwareAcceleratedCodecs has Plex use hardware acceleration for<br />transcoding when available. |  | Optional: \{\} <br /> |
| `hardwareAccelerationType` _string_ | hardwareAccelerationType sets the HW acceleration type. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `maxSimultaneousVideoTranscodes` _integer_ | maxSimultaneousVideoTranscodes limits concurrent transcodes. 0 = unlimited. |  | Optional: \{\} <br /> |
| `hardwareAcceleratedEncoders` _boolean_ | hardwareAcceleratedEncoders has Plex use hardware-accelerated video encoding. |  | Optional: \{\} <br /> |
| `transcoderTempDirectory` _string_ | transcoderTempDirectory sets the transcoder temporary directory. An empty<br />string means Plex's default. |  | Optional: \{\} <br /> |
| `transcoderQuality` _string_ | transcoderQuality trades encoding speed for quality. maximumQuality is<br />what Plex calls "make my CPU hurt". |  | Enum: [automatic preferSpeed preferQuality maximumQuality] <br />Optional: \{\} <br /> |
| `transcoderThrottleBuffer` _integer_ | transcoderThrottleBuffer is how many seconds ahead of playback the<br />transcoder works before slowing down. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `transcoderH264BackgroundPreset` _string_ | transcoderH264BackgroundPreset is the encoder preset for background<br />transcodes such as optimizing and downloads. |  | Enum: [ultrafast superfast veryfast faster fast medium slow slower veryslow] <br />Optional: \{\} <br /> |
| `transcoderHevcEncoding` _boolean_ | transcoderHevcEncoding allows HEVC encoding. |  | Optional: \{\} <br /> |
| `downloadsTempDirectory` _string_ | downloadsTempDirectory is where transcodes for downloads are kept. An<br />empty string means Plex's default. |  | Optional: \{\} <br /> |


#### Prowlarr



Prowlarr configures a Prowlarr instance the operator connects to.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `arrchitect.dev/v1alpha1` | | |
| `kind` _string_ | `Prowlarr` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[ProwlarrSpec](#prowlarrspec)_ | spec is the desired state of the Prowlarr. |  | Required: \{\} <br /> |
| `status` _[ProwlarrStatus](#prowlarrstatus)_ | status is the observed state of the Prowlarr. |  | MinProperties: 1 <br />Optional: \{\} <br /> |


#### ProwlarrAppProfile



ProwlarrAppProfile configures which searches an indexer supports.



_Appears in:_

- [ProwlarrSpec](#prowlarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name uniquely identifies the sync profile. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `enableRss` _boolean_ | enableRss enables RSS sync. |  | Optional: \{\} <br /> |
| `enableAutomaticSearch` _boolean_ | enableAutomaticSearch enables automatic searches. |  | Optional: \{\} <br /> |
| `enableInteractiveSearch` _boolean_ | enableInteractiveSearch enables interactive searches. |  | Optional: \{\} <br /> |
| `minimumSeeders` _integer_ | minimumSeeders is the minimum number of seeders for torrent results. |  | Minimum: 0 <br />Optional: \{\} <br /> |


#### ProwlarrApplication



ProwlarrApplication defines an application connection managed by Prowlarr.



_Appears in:_

- [ProwlarrSpec](#prowlarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name of the application. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `syncLevel` _string_ | syncLevel controls how indexers are synced to this application. |  | Enum: [disabled addOnly fullSync] <br />Optional: \{\} <br /> |
| `appRef` _[AppRef](#appref)_ | appRef names the application's resource, a Sonarr, Radarr, Lidarr or<br />Readarr, whose kind and connection are used in place of implementation,<br />baseUrl and apiKeySecretRef. prowlarrUrl then defaults to this resource's<br />connection URL. |  | Optional: \{\} <br /> |
| `implementation` _string_ | implementation is the application type (e.g., Sonarr, Radarr). |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `configContract` _string_ | configContract is the configuration contract name for the implementation.<br />Defaults to "&lt;implementation&gt;Settings" if not set. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `prowlarrUrl` _string_ | prowlarrUrl is the URL Prowlarr uses to reach itself (for callbacks). |  | MinLength: 1 <br />Pattern: `^https?://` <br />Optional: \{\} <br /> |
| `baseUrl` _string_ | baseUrl is the base URL of the application. |  | MinLength: 1 <br />Pattern: `^https?://` <br />Optional: \{\} <br /> |
| `apiKeySecretRef` _[SecretKeyRef](#secretkeyref)_ | apiKeySecretRef references a Secret containing the application's API key. |  | Optional: \{\} <br /> |
| `authUsernameSecretRef` _[SecretKeyRef](#secretkeyref)_ | authUsernameSecretRef references a Secret containing the username for<br />HTTP basic auth in front of the application, such as at a reverse proxy.<br />Needs Prowlarr 2.4.0 or later. |  | Optional: \{\} <br /> |
| `authPasswordSecretRef` _[SecretKeyRef](#secretkeyref)_ | authPasswordSecretRef references a Secret containing the password for<br />HTTP basic auth in front of the application. Needs Prowlarr 2.4.0 or<br />later. |  | Optional: \{\} <br /> |
| `syncCategories` _integer array_ | syncCategories is the list of category IDs to sync to this application. |  | Optional: \{\} <br /> |
| `animeSyncCategories` _integer array_ | animeSyncCategories is the list of category IDs to sync as anime to a<br />Sonarr application. |  | Optional: \{\} <br /> |
| `syncAnimeStandardFormatSearch` _boolean_ | syncAnimeStandardFormatSearch lets a Sonarr application also search for<br />anime by standard numbering. |  | Optional: \{\} <br /> |
| `syncRejectBlocklistedTorrentHashesWhileGrabbing` _boolean_ | syncRejectBlocklistedTorrentHashesWhileGrabbing rejects a torrent the<br />application blocklisted by hash after it is grabbed, for indexers that<br />don't reject it during RSS or search. |  | Optional: \{\} <br /> |
| `tagLabels` _string array_ | tagLabels references tags by label, resolved against Prowlarr on each<br />reconciliation. A missing or ambiguous label blocks writes, and an empty<br />list clears the tags. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |


#### ProwlarrDownloadClient



ProwlarrDownloadClient defines a download client for Prowlarr manual grabs.



_Appears in:_

- [ProwlarrSpec](#prowlarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name of the download client. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `appRef` _[AppRef](#appref)_ | appRef names the download client's resource, a QBittorrent or Sabnzbd,<br />whose kind and connection are used in place of implementation, protocol,<br />host, port, useSsl, urlBase and the credentials. |  | Optional: \{\} <br /> |
| `enable` _boolean_ | enable controls whether this download client is active. A new download<br />client is enabled unless this is false. |  | Optional: \{\} <br /> |
| `protocol` _string_ | protocol is the download protocol. |  | Enum: [torrent usenet] <br />Optional: \{\} <br /> |
| `implementation` _string_ | implementation is the download client type (e.g., QBittorrent, Sabnzbd). |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `configContract` _string_ | configContract is the configuration contract name.<br />Defaults to "&lt;implementation&gt;Settings" if not set. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `host` _string_ | host is the hostname or IP of the download client. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `port` _integer_ | port is the port of the download client. |  | Maximum: 65535 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `useSsl` _boolean_ | useSsl enables SSL/TLS for the download client connection. |  | Optional: \{\} <br /> |
| `urlBase` _string_ | urlBase is the base URL path for the download client (e.g., "/qbittorrent").<br />An empty string means none. |  | Optional: \{\} <br /> |
| `category` _string_ | category is the download category for grabs that categories doesn't map. An<br />empty string means none, which some download clients refuse. |  | Optional: \{\} <br /> |
| `priority` _integer_ | priority is the download client priority. Lower values are higher priority. |  | Maximum: 50 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `usernameSecretRef` _[SecretKeyRef](#secretkeyref)_ | usernameSecretRef references a Secret containing the username for authentication. |  | Optional: \{\} <br /> |
| `passwordSecretRef` _[SecretKeyRef](#secretkeyref)_ | passwordSecretRef references a Secret containing the password for authentication. |  | Optional: \{\} <br /> |
| `apiKeySecretRef` _[SecretKeyRef](#secretkeyref)_ | apiKeySecretRef references a Secret containing the API key (for Usenet clients like SABnzbd). |  | Optional: \{\} <br /> |
| `categories` _[ProwlarrDownloadClientCategory](#prowlarrdownloadclientcategory) array_ | categories defines the category mappings for this download client. |  | Optional: \{\} <br /> |
| `tagLabels` _string array_ | tagLabels references tags by label, resolved against Prowlarr on each<br />reconciliation. A missing or ambiguous label blocks writes, and an empty<br />list clears the tags. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |
| `fields` _[ConfigField](#configfield) array_ | fields defines additional implementation-specific configuration fields.<br />Use these for settings not covered by first-class fields (e.g., initialState, sequentialOrder). |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |


#### ProwlarrDownloadClientCategory



ProwlarrDownloadClientCategory maps Prowlarr categories to download client categories.



_Appears in:_

- [ProwlarrDownloadClient](#prowlarrdownloadclient)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `clientCategory` _string_ | clientCategory is the category name in the download client. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `categories` _integer array_ | categories is the list of Prowlarr category IDs to map. |  | Optional: \{\} <br /> |


#### ProwlarrIndexer



ProwlarrIndexer defines an indexer configuration in Prowlarr.



_Appears in:_

- [ProwlarrSpec](#prowlarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name of the indexer. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `implementation` _string_ | implementation is the indexer type (e.g., Newznab, Torznab). |  | MinLength: 1 <br />Required: \{\} <br /> |
| `configContract` _string_ | configContract is the configuration contract name.<br />Defaults to "&lt;implementation&gt;Settings" if not set. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `enable` _boolean_ | enable controls whether this indexer is active. A new indexer is enabled<br />unless this is false. |  | Optional: \{\} <br /> |
| `appProfileName` _string_ | appProfileName is the sync profile's name, resolved against Prowlarr on<br />each reconciliation. A missing or ambiguous name blocks writes. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `priority` _integer_ | priority is the indexer priority. Lower values are higher priority. |  | Optional: \{\} <br /> |
| `fields` _[ConfigField](#configfield) array_ | fields defines configuration fields for the indexer. |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |
| `tagLabels` _string array_ | tagLabels references tags by label, resolved against Prowlarr on each<br />reconciliation. A missing or ambiguous label blocks writes, and an empty<br />list clears the tags. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |


#### ProwlarrNotification



ProwlarrNotification is a notification (a "Connect" entry) in Prowlarr.



_Appears in:_

- [ProwlarrSpec](#prowlarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name of the notification. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `implementation` _string_ | implementation is the notification type (e.g., Discord, Slack, Webhook, Email). |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `configContract` _string_ | configContract is the configuration contract name for the implementation.<br />Defaults to the contract the app's schema lists for the implementation. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `tagLabels` _string array_ | tagLabels references tags by label, resolved against the app on each<br />reconciliation. A missing or ambiguous label blocks writes, and an empty<br />list clears the tags. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |
| `fields` _[ConfigField](#configfield) array_ | fields defines the notification's configuration fields (e.g., webhook URL, API token). |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |
| `onGrab` _boolean_ | onGrab fires when a release is grabbed (sent to download client). |  | Optional: \{\} <br /> |
| `onHealthIssue` _boolean_ | onHealthIssue fires when a health check fails. |  | Optional: \{\} <br /> |
| `includeHealthWarnings` _boolean_ | includeHealthWarnings includes health warnings (not just errors) in notifications. |  | Optional: \{\} <br /> |
| `onApplicationUpdate` _boolean_ | onApplicationUpdate fires when the application is updated. |  | Optional: \{\} <br /> |
| `includeManualGrabs` _boolean_ | includeManualGrabs also notifies of grabs made in Prowlarr's UI. |  | Optional: \{\} <br /> |
| `onHealthRestored` _boolean_ | onHealthRestored fires when a health check recovers. |  | Optional: \{\} <br /> |


#### ProwlarrProxy



ProwlarrProxy defines a proxy configuration for Prowlarr.



_Appears in:_

- [ProwlarrSpec](#prowlarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name of the proxy. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `implementation` _string_ | implementation is the proxy type (e.g., Http, Socks4, Socks5). |  | MinLength: 1 <br />Required: \{\} <br /> |
| `configContract` _string_ | configContract is the configuration contract name for the implementation.<br />Defaults to "&lt;implementation&gt;Settings" if not set. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `host` _string_ | host is the hostname or IP of the proxy, or FlareSolverr's URL. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `port` _integer_ | port is the port of an Http, Socks4 or Socks5 proxy. |  | Maximum: 65535 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `usernameSecretRef` _[SecretKeyRef](#secretkeyref)_ | usernameSecretRef references a Secret containing an Http, Socks4 or<br />Socks5 proxy's username. |  | Optional: \{\} <br /> |
| `passwordSecretRef` _[SecretKeyRef](#secretkeyref)_ | passwordSecretRef references a Secret containing an Http, Socks4 or<br />Socks5 proxy's password. |  | Optional: \{\} <br /> |
| `requestTimeout` _integer_ | requestTimeout is FlareSolverr's request timeout in seconds. |  | Optional: \{\} <br /> |
| `tagLabels` _string array_ | tagLabels references tags by label, resolved against Prowlarr on each<br />reconciliation. A missing or ambiguous label blocks writes, and an empty<br />list clears the tags. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |


#### ProwlarrSpec



ProwlarrSpec defines the desired state of Prowlarr.



_Appears in:_

- [Prowlarr](#prowlarr)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `connection` _[AppConnection](#appconnection)_ | connection defines how to connect to the Prowlarr instance. |  | Required: \{\} <br /> |
| `reconcile` _[ReconcileConfig](#reconcileconfig)_ | reconcile configures reconciliation behavior (e.g., sync interval). |  | Optional: \{\} <br /> |
| `applications` _[ProwlarrApplication](#prowlarrapplication) array_ | applications defines application connections managed by Prowlarr. |  | Optional: \{\} <br /> |
| `appProfiles` _[ProwlarrAppProfile](#prowlarrappprofile) array_ | appProfiles defines indexer sync profiles, applied before indexers.<br />Profiles are not pruned because indexers outside this CR may reference them. |  | Optional: \{\} <br /> |
| `indexers` _[ProwlarrIndexer](#prowlarrindexer) array_ | indexers defines indexer configurations managed by Prowlarr. |  | Optional: \{\} <br /> |
| `proxies` _[ProwlarrProxy](#prowlarrproxy) array_ | proxies defines proxy configurations for Prowlarr. |  | Optional: \{\} <br /> |
| `tags` _[Tag](#tag) array_ | tags defines tags for linking resources together. |  | Optional: \{\} <br /> |
| `downloadClients` _[ProwlarrDownloadClient](#prowlarrdownloadclient) array_ | downloadClients defines download client connections for manual grabs. |  | Optional: \{\} <br /> |
| `notifications` _[ProwlarrNotification](#prowlarrnotification) array_ | notifications defines notification/connection configurations. |  | Optional: \{\} <br /> |


#### ProwlarrStatus



ProwlarrStatus defines the observed state of Prowlarr.

_Validation:_

- MinProperties: 1

_Appears in:_

- [Prowlarr](#prowlarr)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | conditions represent the current state of the resource. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | observedGeneration is the most recent generation observed. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `differences` _[Difference](#difference) array_ | differences is the plan from the latest observe pass. When Ready is false,<br />the plan may cover only the sections that were successfully compared. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `differencesTruncated` _boolean_ | differencesTruncated indicates the observe plan exceeded the reporting limit. |  | Optional: \{\} <br /> |
| `lastSyncTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | lastSyncTime is the timestamp of the last successful reconciliation. |  | Optional: \{\} <br /> |
| `managedResources` _[ManagedResource](#managedresource) array_ | managedResources records the items the operator created, keyed by<br />resource type. Prune and deletion only remove items listed here, so<br />items created outside the operator are never deleted. |  | Optional: \{\} <br /> |
| `appUrl` _string_ | appUrl is the address of the app managedResources belongs to, as the<br />last pass reached it. A pass that reaches a different address starts<br />with nothing owned, so prune and deletion never touch another app's<br />items of the same names. |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### QBittorrent



QBittorrent configures a QBittorrent instance the operator connects to.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `arrchitect.dev/v1alpha1` | | |
| `kind` _string_ | `QBittorrent` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[QBittorrentSpec](#qbittorrentspec)_ | spec is the desired state of the QBittorrent. |  | Required: \{\} <br /> |
| `status` _[QBittorrentStatus](#qbittorrentstatus)_ | status is the observed state of the QBittorrent. |  | MinProperties: 1 <br />Optional: \{\} <br /> |


#### QBittorrentCategory



QBittorrentCategory defines a download category with its save path.



_Appears in:_

- [QBittorrentSpec](#qbittorrentspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the category name. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `savePath` _string_ | savePath is the save path for this category. An empty string means a folder<br />named after the category in the default save path. |  | Optional: \{\} <br /> |


#### QBittorrentConnection



QBittorrentConnection defines how the operator connects to qBittorrent.
Unlike AppConnection, qBittorrent uses username/password authentication.



_Appears in:_

- [QBittorrentSpec](#qbittorrentspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `url` _string_ | url is the base URL of the qBittorrent Web UI (e.g., http://qbittorrent.media.svc.cluster.local:8080). |  | MinLength: 1 <br />Pattern: `^https?://` <br />Required: \{\} <br /> |
| `usernameSecretRef` _[SecretKeyRef](#secretkeyref)_ | usernameSecretRef references a Secret containing the username. |  | Required: \{\} <br /> |
| `passwordSecretRef` _[SecretKeyRef](#secretkeyref)_ | passwordSecretRef references a Secret containing the password. |  | Required: \{\} <br /> |
| `tls` _[TLSConfig](#tlsconfig)_ | tls configures TLS settings for the connection.<br />Only needed when qBittorrent uses HTTPS with self-signed or private CA certificates. |  | Optional: \{\} <br /> |


#### QBittorrentPreferences



QBittorrentPreferences configures qBittorrent application preferences.



_Appears in:_

- [QBittorrentSpec](#qbittorrentspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `savePath` _string_ | savePath is the default save path for downloads. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `tempPathEnabled` _boolean_ | tempPathEnabled enables using a temporary path for incomplete downloads. |  | Optional: \{\} <br /> |
| `dht` _boolean_ | dht enables the DHT (Distributed Hash Table) network. |  | Optional: \{\} <br /> |
| `pex` _boolean_ | pex enables Peer Exchange. |  | Optional: \{\} <br /> |
| `lsd` _boolean_ | lsd enables Local Service Discovery. |  | Optional: \{\} <br /> |
| `encryption` _string_ | encryption controls whether peers may, must or must not encrypt connections. |  | Enum: [allow require disable] <br />Optional: \{\} <br /> |
| `maxConnec` _integer_ | maxConnec is the global maximum number of connections. -1 means unlimited. |  | Optional: \{\} <br /> |
| `maxConnecPerTorrent` _integer_ | maxConnecPerTorrent is the maximum connections per torrent. -1 means unlimited. |  | Optional: \{\} <br /> |
| `maxUploads` _integer_ | maxUploads is the global maximum number of upload slots. -1 means unlimited. |  | Optional: \{\} <br /> |
| `maxUploadsPerTorrent` _integer_ | maxUploadsPerTorrent is the maximum upload slots per torrent. -1 means unlimited. |  | Optional: \{\} <br /> |
| `maxRatioEnabled` _boolean_ | maxRatioEnabled enables the global share ratio limit. |  | Optional: \{\} <br /> |
| `maxRatio` _[Decimal](#decimal)_ | maxRatio is the global share ratio limit, such as 2.5. It applies while<br />maxRatioEnabled is true, here or in qBittorrent. |  | Minimum: 0 <br />Type: number <br />Optional: \{\} <br /> |
| `maxRatioAction` _string_ | maxRatioAction is what qBittorrent does when a share limit is reached. |  | Enum: [stop remove enableSuperSeeding removeWithContent] <br />Optional: \{\} <br /> |
| `maxSeedingTimeEnabled` _boolean_ | maxSeedingTimeEnabled enables the global seeding time limit. |  | Optional: \{\} <br /> |
| `maxSeedingTime` _integer_ | maxSeedingTime is the global seeding time limit in minutes. It applies<br />while maxSeedingTimeEnabled is true, here or in qBittorrent. |  | Optional: \{\} <br /> |
| `preallocateAll` _boolean_ | preallocateAll enables disk space pre-allocation for all files. |  | Optional: \{\} <br /> |
| `locale` _string_ | locale is the UI locale (e.g., "en"). |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `webUiPort` _integer_ | webUiPort is the Web UI listening port. |  | Maximum: 65535 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `bypassAuthSubnetWhitelistEnabled` _boolean_ | bypassAuthSubnetWhitelistEnabled lets clients in the whitelisted subnets skip<br />the WebUI login, so an authenticating proxy does not produce a second prompt. |  | Optional: \{\} <br /> |
| `bypassAuthSubnetWhitelist` _string_ | bypassAuthSubnetWhitelist is the list of subnets allowed to skip the WebUI<br />login, separated by commas or newlines. An empty string allows none. |  | Optional: \{\} <br /> |
| `bypassLocalAuth` _boolean_ | bypassLocalAuth lets clients on localhost skip the WebUI login, such as a<br />VPN sidecar that sets listenPort to the port the VPN forwards. |  | Optional: \{\} <br /> |
| `webUiHostHeaderValidationEnabled` _boolean_ | webUiHostHeaderValidationEnabled has the Web UI refuse requests whose<br />Host header names another port than its own, or a host not in<br />webUiDomainList. List the Service name the operator connects through<br />there as well, and give the Service the Web UI's port, or the operator's<br />requests are refused too. |  | Optional: \{\} <br /> |
| `webUiDomainList` _string array_ | webUiDomainList are the host names the Web UI accepts when Host header<br />validation is on; * accepts any. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |
| `webUiCsrfProtectionEnabled` _boolean_ | webUiCsrfProtectionEnabled has the Web UI refuse requests made from<br />another site. |  | Optional: \{\} <br /> |
| `webUiClickjackingProtectionEnabled` _boolean_ | webUiClickjackingProtectionEnabled has the Web UI refuse to be shown in a<br />frame on another site. |  | Optional: \{\} <br /> |
| `webUiSecureCookieEnabled` _boolean_ | webUiSecureCookieEnabled marks the Web UI's session cookie Secure, so<br />browsers only send it over HTTPS. |  | Optional: \{\} <br /> |
| `webUiReverseProxyEnabled` _boolean_ | webUiReverseProxyEnabled has the Web UI take client addresses from the<br />proxies in webUiReverseProxiesList, such as an ingress controller. |  | Optional: \{\} <br /> |
| `webUiReverseProxiesList` _string array_ | webUiReverseProxiesList are the addresses or subnets of the proxies the<br />Web UI trusts when webUiReverseProxyEnabled is on. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |
| `tempPath` _string_ | tempPath is where incomplete downloads go while tempPathEnabled is on. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `incompleteFilesExt` _boolean_ | incompleteFilesExt adds .!qB to the names of files still downloading. |  | Optional: \{\} <br /> |
| `autoTmmEnabled` _boolean_ | autoTmmEnabled puts new torrents in automatic management, which saves<br />them under their category's path. |  | Optional: \{\} <br /> |
| `torrentChangedTmmEnabled` _boolean_ | torrentChangedTmmEnabled moves a torrent in automatic management when its<br />category changes. When off, the torrent switches to manual management. |  | Optional: \{\} <br /> |
| `savePathChangedTmmEnabled` _boolean_ | savePathChangedTmmEnabled moves torrents in automatic management when<br />savePath changes. When off, they switch to manual management. |  | Optional: \{\} <br /> |
| `categoryChangedTmmEnabled` _boolean_ | categoryChangedTmmEnabled moves a category's torrents in automatic<br />management when its save path changes. When off, they switch to manual<br />management. |  | Optional: \{\} <br /> |
| `torrentContentLayout` _string_ | torrentContentLayout decides whether a torrent's files go in a folder of<br />their own. |  | Enum: [Original Subfolder NoSubfolder] <br />Optional: \{\} <br /> |
| `addStoppedEnabled` _boolean_ | addStoppedEnabled adds new torrents stopped. |  | Optional: \{\} <br /> |
| `torrentStopCondition` _string_ | torrentStopCondition stops a new torrent once it gets this far. |  | Enum: [None MetadataReceived FilesChecked] <br />Optional: \{\} <br /> |
| `excludedFileNamesEnabled` _boolean_ | excludedFileNamesEnabled skips files whose names match excludedFileNames. |  | Optional: \{\} <br /> |
| `excludedFileNames` _string array_ | excludedFileNames are file name patterns to skip, such as *.lnk. |  | Optional: \{\} <br /> |
| `dlLimit` _integer_ | dlLimit is the global download speed limit in KiB/s. 0 means unlimited. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `upLimit` _integer_ | upLimit is the global upload speed limit in KiB/s. 0 means unlimited. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `altDlLimit` _integer_ | altDlLimit is the download speed limit in KiB/s while the alternative<br />limits are on. 0 means unlimited. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `altUpLimit` _integer_ | altUpLimit is the upload speed limit in KiB/s while the alternative limits<br />are on. 0 means unlimited. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `schedulerEnabled` _boolean_ | schedulerEnabled turns the alternative limits on and off on a schedule. |  | Optional: \{\} <br /> |
| `scheduleFromHour` _integer_ | scheduleFromHour is the hour the alternative limits start. |  | Maximum: 23 <br />Minimum: 0 <br />Optional: \{\} <br /> |
| `scheduleFromMin` _integer_ | scheduleFromMin is the minute the alternative limits start. |  | Maximum: 59 <br />Minimum: 0 <br />Optional: \{\} <br /> |
| `scheduleToHour` _integer_ | scheduleToHour is the hour the alternative limits end. |  | Maximum: 23 <br />Minimum: 0 <br />Optional: \{\} <br /> |
| `scheduleToMin` _integer_ | scheduleToMin is the minute the alternative limits end. |  | Maximum: 59 <br />Minimum: 0 <br />Optional: \{\} <br /> |
| `schedulerDays` _string_ | schedulerDays is the days the schedule runs. |  | Enum: [everyDay weekdays weekends monday tuesday wednesday thursday friday saturday sunday] <br />Optional: \{\} <br /> |
| `limitUtpRate` _boolean_ | limitUtpRate applies the speed limits to µTP connections. |  | Optional: \{\} <br /> |
| `limitTcpOverhead` _boolean_ | limitTcpOverhead counts transport overhead against the speed limits. |  | Optional: \{\} <br /> |
| `limitLanPeers` _boolean_ | limitLanPeers applies the speed limits to peers on the local network. |  | Optional: \{\} <br /> |
| `queueingEnabled` _boolean_ | queueingEnabled limits how many torrents are active at once. |  | Optional: \{\} <br /> |
| `maxActiveDownloads` _integer_ | maxActiveDownloads is how many torrents can download at once. -1 means unlimited. |  | Optional: \{\} <br /> |
| `maxActiveUploads` _integer_ | maxActiveUploads is how many torrents can seed at once. -1 means unlimited. |  | Optional: \{\} <br /> |
| `maxActiveTorrents` _integer_ | maxActiveTorrents is how many torrents can be active at once. -1 means unlimited. |  | Optional: \{\} <br /> |
| `dontCountSlowTorrents` _boolean_ | dontCountSlowTorrents leaves slow torrents out of the active limits. |  | Optional: \{\} <br /> |
| `slowTorrentDlRateThreshold` _integer_ | slowTorrentDlRateThreshold is the download speed in KiB/s below which a<br />torrent counts as slow. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `slowTorrentUlRateThreshold` _integer_ | slowTorrentUlRateThreshold is the upload speed in KiB/s below which a<br />torrent counts as slow. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `slowTorrentInactiveTimer` _integer_ | slowTorrentInactiveTimer is how many seconds a torrent stays under the<br />thresholds before it counts as slow. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `listenPort` _integer_ | listenPort is the port for incoming connections. |  | Maximum: 65535 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `randomPort` _boolean_ | randomPort picks a different listening port on each start. |  | Optional: \{\} <br /> |
| `upnp` _boolean_ | upnp forwards the listening port on the router with UPnP or NAT-PMP. |  | Optional: \{\} <br /> |
| `networkInterface` _string_ | networkInterface binds connections to one network interface, such as a<br />VPN's tun0. Empty means any interface. |  | Optional: \{\} <br /> |
| `networkInterfaceAddress` _string_ | networkInterfaceAddress binds connections to one address of<br />networkInterface. Empty means all of them. |  | Optional: \{\} <br /> |
| `anonymousMode` _boolean_ | anonymousMode hides the client's identity from peers and trackers. |  | Optional: \{\} <br /> |
| `maxInactiveSeedingTimeEnabled` _boolean_ | maxInactiveSeedingTimeEnabled enables the global limit on seeding time<br />without uploads. |  | Optional: \{\} <br /> |
| `maxInactiveSeedingTime` _integer_ | maxInactiveSeedingTime is the global inactive seeding time limit in<br />minutes. It applies while maxInactiveSeedingTimeEnabled is true, here or<br />in qBittorrent. |  | Optional: \{\} <br /> |
| `proxyType` _string_ | proxyType is the kind of proxy qBittorrent connects through. None turns<br />the proxy off. |  | Enum: [None HTTP SOCKS5 SOCKS4] <br />Optional: \{\} <br /> |
| `proxyIp` _string_ | proxyIp is the proxy's host name or address. An empty string clears it. |  | Optional: \{\} <br /> |
| `proxyPort` _integer_ | proxyPort is the proxy's port. |  | Maximum: 65535 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `proxyAuthEnabled` _boolean_ | proxyAuthEnabled signs in to the proxy with proxyUsernameSecretRef and<br />proxyPasswordSecretRef. SOCKS4 has no sign-in. |  | Optional: \{\} <br /> |
| `proxyUsernameSecretRef` _[SecretKeyRef](#secretkeyref)_ | proxyUsernameSecretRef references a Secret containing the proxy's username. |  | Optional: \{\} <br /> |
| `proxyPasswordSecretRef` _[SecretKeyRef](#secretkeyref)_ | proxyPasswordSecretRef references a Secret containing the proxy's password. |  | Optional: \{\} <br /> |
| `proxyHostnameLookup` _boolean_ | proxyHostnameLookup has the proxy, rather than qBittorrent, resolve host<br />names. |  | Optional: \{\} <br /> |
| `proxyBittorrent` _boolean_ | proxyBittorrent sends BitTorrent traffic through the proxy. |  | Optional: \{\} <br /> |
| `proxyPeerConnections` _boolean_ | proxyPeerConnections sends connections to peers, not only to trackers,<br />through the proxy. |  | Optional: \{\} <br /> |
| `proxyRss` _boolean_ | proxyRss sends RSS feed requests through the proxy. |  | Optional: \{\} <br /> |
| `proxyMisc` _boolean_ | proxyMisc sends qBittorrent's other requests, such as update checks and<br />tracker lists, through the proxy. |  | Optional: \{\} <br /> |
| `rssProcessingEnabled` _boolean_ | rssProcessingEnabled has qBittorrent fetch its RSS feeds. |  | Optional: \{\} <br /> |
| `rssRefreshInterval` _integer_ | rssRefreshInterval is how often, in minutes, qBittorrent fetches each<br />feed. |  | Maximum: 999999 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `rssFetchDelay` _integer_ | rssFetchDelay is the delay, in seconds, between two requests to the same<br />host. |  | Maximum: 2.147483646e+09 <br />Minimum: 0 <br />Optional: \{\} <br /> |
| `rssMaxArticlesPerFeed` _integer_ | rssMaxArticlesPerFeed is how many articles qBittorrent keeps per feed. |  | Maximum: 2.147483646e+09 <br />Minimum: 0 <br />Optional: \{\} <br /> |
| `rssAutoDownloadingEnabled` _boolean_ | rssAutoDownloadingEnabled has qBittorrent download what its RSS rules<br />match. |  | Optional: \{\} <br /> |
| `rssDownloadRepackProperEpisodes` _boolean_ | rssDownloadRepackProperEpisodes downloads REPACK and PROPER releases of<br />episodes a rule with the smart filter already matched. |  | Optional: \{\} <br /> |
| `rssSmartEpisodeFilters` _string array_ | rssSmartEpisodeFilters are the regular expressions the smart filter finds<br />season and episode numbers with. An empty list finds none, so the smart<br />filter lets every episode through. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |
| `ipFilterEnabled` _boolean_ | ipFilterEnabled blocks the peers ipFilterPath lists. |  | Optional: \{\} <br /> |
| `ipFilterPath` _string_ | ipFilterPath is the blocklist file, in .dat, .p2p or .p2b format, as<br />qBittorrent sees it. An empty string means none. |  | Optional: \{\} <br /> |
| `ipFilterTrackers` _boolean_ | ipFilterTrackers applies the IP filter to trackers as well as peers. |  | Optional: \{\} <br /> |
| `bannedIps` _string array_ | bannedIps are peer addresses qBittorrent refuses, IPv4 or IPv6. An empty<br />list unbans them all. |  | MaxItems: 1000 <br />items:MaxLength: 45 <br />Optional: \{\} <br /> |
| `autorunOnTorrentAddedEnabled` _boolean_ | autorunOnTorrentAddedEnabled runs autorunOnTorrentAddedProgram when a<br />torrent is added. |  | Optional: \{\} <br /> |
| `autorunOnTorrentAddedProgram` _string_ | autorunOnTorrentAddedProgram is the command run when a torrent is added,<br />with qBittorrent's parameters such as %N for its name and %I for its hash.<br />An empty string means none. |  | Optional: \{\} <br /> |
| `autorunEnabled` _boolean_ | autorunEnabled runs autorunProgram when a torrent finishes. |  | Optional: \{\} <br /> |
| `autorunProgram` _string_ | autorunProgram is the command run when a torrent finishes, with the same<br />parameters as autorunOnTorrentAddedProgram. An empty string means none. |  | Optional: \{\} <br /> |
| `addTrackersEnabled` _boolean_ | addTrackersEnabled adds addTrackers to every new torrent. |  | Optional: \{\} <br /> |
| `addTrackers` _string array_ | addTrackers are tracker URLs added to new torrents, each in its own tier.<br />An empty list means none. |  | items:MinLength: 1 <br />items:Pattern: `^\S+$` <br />Optional: \{\} <br /> |
| `addTrackersFromUrlEnabled` _boolean_ | addTrackersFromUrlEnabled adds the trackers listed at addTrackersUrl to<br />every new torrent. |  | Optional: \{\} <br /> |
| `addTrackersUrl` _string_ | addTrackersUrl is a tracker list qBittorrent downloads, one tracker a<br />line. An empty string means none. |  | Pattern: `^$\|^https?://` <br />Optional: \{\} <br /> |


#### QBittorrentRSSFeed



QBittorrentRSSFeed is an RSS feed qBittorrent reads.



_Appears in:_

- [QBittorrentSpec](#qbittorrentspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the feed's path in qBittorrent's RSS list, with a backslash<br />between folders, such as Anime\SubsPlease. |  | MinLength: 1 <br />Pattern: `^[^\\]+(\\[^\\]+)*$` <br />Required: \{\} <br /> |
| `url` _string_ | url is the feed's address. |  | MinLength: 1 <br />Pattern: `^https?://` <br />Required: \{\} <br /> |


#### QBittorrentRSSRule



QBittorrentRSSRule is an RSS download rule: qBittorrent downloads what its
feeds publish that the rule matches.



_Appears in:_

- [QBittorrentSpec](#qbittorrentspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the rule's name. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `enabled` _boolean_ | enabled turns the rule on. |  | Optional: \{\} <br /> |
| `priority` _integer_ | priority orders the rules: higher goes first. |  | Optional: \{\} <br /> |
| `affectedFeeds` _string array_ | affectedFeeds are the URLs of the feeds the rule applies to. |  | items:Pattern: `^https?://` <br />Optional: \{\} <br /> |
| `mustContain` _string_ | mustContain is what an article's title must contain: words, wildcards<br />and \| for alternatives, or a regular expression with useRegex. |  | Optional: \{\} <br /> |
| `mustNotContain` _string_ | mustNotContain is what an article's title must not contain. |  | Optional: \{\} <br /> |
| `useRegex` _boolean_ | useRegex reads mustContain and mustNotContain as regular expressions. |  | Optional: \{\} <br /> |
| `episodeFilter` _string_ | episodeFilter limits matches to seasons and episodes, such as 1x2;8-15;<br />or 2x25-;. |  | Optional: \{\} <br /> |
| `smartFilter` _boolean_ | smartFilter downloads each episode once, using the smart episode filters. |  | Optional: \{\} <br /> |
| `ignoreDays` _integer_ | ignoreDays ignores further matches for this many days after one; 0<br />disables it. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `torrentParams` _[QBittorrentRSSTorrentParams](#qbittorrentrsstorrentparams)_ | torrentParams sets how the torrents the rule adds are added. |  | Optional: \{\} <br /> |


#### QBittorrentRSSTorrentParams



QBittorrentRSSTorrentParams sets how an RSS rule adds torrents. Left out,
qBittorrent's defaults apply.



_Appears in:_

- [QBittorrentRSSRule](#qbittorrentrssrule)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `category` _string_ | category is the category the torrents get. |  | Optional: \{\} <br /> |
| `tags` _string array_ | tags are the tags the torrents get. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |
| `savePath` _string_ | savePath is where the torrents are saved, in place of the category's or<br />the default path. An empty string means one of those. |  | Optional: \{\} <br /> |
| `useAutoTmm` _boolean_ | useAutoTmm has automatic torrent management choose the torrents' paths<br />from their category. |  | Optional: \{\} <br /> |
| `stopped` _boolean_ | stopped adds the torrents stopped. |  | Optional: \{\} <br /> |
| `addToTopOfQueue` _boolean_ | addToTopOfQueue puts the torrents first in the queue. |  | Optional: \{\} <br /> |
| `contentLayout` _string_ | contentLayout arranges the torrents' files: Original, Subfolder, or<br />NoSubfolder. |  | Enum: [Original Subfolder NoSubfolder] <br />Optional: \{\} <br /> |


#### QBittorrentSpec



QBittorrentSpec defines the desired state of QBittorrent.



_Appears in:_

- [QBittorrent](#qbittorrent)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `connection` _[QBittorrentConnection](#qbittorrentconnection)_ | connection defines how to connect to the qBittorrent instance. |  | Required: \{\} <br /> |
| `reconcile` _[ReconcileConfig](#reconcileconfig)_ | reconcile configures reconciliation behavior (e.g., sync interval). |  | Optional: \{\} <br /> |
| `preferences` _[QBittorrentPreferences](#qbittorrentpreferences)_ | preferences configures qBittorrent application preferences. |  | Optional: \{\} <br /> |
| `categories` _[QBittorrentCategory](#qbittorrentcategory) array_ | categories defines download categories and their save paths. |  | Optional: \{\} <br /> |
| `rssFeeds` _[QBittorrentRSSFeed](#qbittorrentrssfeed) array_ | rssFeeds are the RSS feeds qBittorrent reads. Folders a feed's name puts<br />it in are created. Turn on preferences.rssProcessingEnabled for<br />qBittorrent to fetch them. |  | Optional: \{\} <br /> |
| `rssRules` _[QBittorrentRSSRule](#qbittorrentrssrule) array_ | rssRules are qBittorrent's RSS download rules. Turn on<br />preferences.rssAutoDownloadingEnabled for qBittorrent to apply them. |  | Optional: \{\} <br /> |


#### QBittorrentStatus



QBittorrentStatus defines the observed state of QBittorrent.

_Validation:_

- MinProperties: 1

_Appears in:_

- [QBittorrent](#qbittorrent)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | conditions represent the current state of the resource. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | observedGeneration is the most recent generation observed. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `differences` _[Difference](#difference) array_ | differences is the plan from the latest observe pass. When Ready is false,<br />the plan may cover only the sections that were successfully compared. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `differencesTruncated` _boolean_ | differencesTruncated indicates the observe plan exceeded the reporting limit. |  | Optional: \{\} <br /> |
| `lastSyncTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | lastSyncTime is the timestamp of the last successful reconciliation. |  | Optional: \{\} <br /> |
| `managedResources` _[ManagedResource](#managedresource) array_ | managedResources records the items the operator created, keyed by<br />resource type. Prune and deletion only remove items listed here, so<br />items created outside the operator are never deleted. |  | Optional: \{\} <br /> |
| `appUrl` _string_ | appUrl is the address of the app managedResources belongs to, as the<br />last pass reached it. A pass that reaches a different address starts<br />with nothing owned, so prune and deletion never touch another app's<br />items of the same names. |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### QualityDefinition



QualityDefinition sets the size limits of one of the app's qualities. Sizes
use the units of the app's quality settings: megabytes per minute of runtime
in Sonarr and Radarr, kilobits per second in Lidarr.



_Appears in:_

- [LidarrSpec](#lidarrspec)
- [RadarrSpec](#radarrspec)
- [ReadarrSpec](#readarrspec)
- [SonarrSpec](#sonarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `quality` _string_ | quality is the quality's name in the app, such as WEBDL-1080p. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `title` _string_ | title is the name the app shows for the quality. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `minSize` _[Decimal](#decimal)_ | minSize is the smallest release the app grabs at this quality. |  | Minimum: 0 <br />Type: number <br />Optional: \{\} <br /> |
| `maxSize` _[Decimal](#decimal)_ | maxSize is the largest release the app grabs at this quality. 0 means unlimited. |  | Minimum: 0 <br />Type: number <br />Optional: \{\} <br /> |
| `preferredSize` _[Decimal](#decimal)_ | preferredSize is the size the app prefers among acceptable releases. 0<br />means unlimited, so the largest release wins. Readarr has no preferred size. |  | Minimum: 0 <br />Type: number <br />Optional: \{\} <br /> |


#### QualityProfile



QualityProfile defines a quality profile that controls which qualities are acceptable
and when upgrades should occur.



_Appears in:_

- [LidarrSpec](#lidarrspec)
- [RadarrSpec](#radarrspec)
- [ReadarrSpec](#readarrspec)
- [SonarrSpec](#sonarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name of the quality profile. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `upgradeAllowed` _boolean_ | upgradeAllowed controls whether upgrades to better qualities are allowed. |  | Optional: \{\} <br /> |
| `cutoff` _string_ | cutoff is the quality or group name at which quality upgrades stop.<br />Must match a quality name or group name in the items list. |  | MaxLength: 100 <br />MinLength: 1 <br />Optional: \{\} <br /> |
| `minFormatScore` _integer_ | minFormatScore is the minimum custom format score required to grab a release. |  | Optional: \{\} <br /> |
| `cutoffFormatScore` _integer_ | cutoffFormatScore is the custom format score at which upgrades stop. |  | Optional: \{\} <br /> |
| `minUpgradeFormatScore` _integer_ | minUpgradeFormatScore is the minimum score improvement required for a format-based upgrade. |  | Optional: \{\} <br /> |
| `language` _string_ | language is the language a release must be in, by the name Radarr gives<br />it, such as English, Original or Any. Radarr only. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `items` _[QualityProfileItem](#qualityprofileitem) array_ | items defines the quality ordering and allowed states.<br />Items at the end of the list are higher priority. Each item is either<br />an individual quality (with quality set) or a quality group (with name and items set). |  | ExactlyOneOf: [name quality] <br />MaxItems: 100 <br />Optional: \{\} <br /> |
| `formatItems` _[QualityProfileFormatItem](#qualityprofileformatitem) array_ | formatItems assigns custom format scores within this profile.<br />Reference custom formats by name; IDs are resolved automatically. |  | Optional: \{\} <br /> |


#### QualityProfileFormatItem



QualityProfileFormatItem assigns a score to a custom format within a quality profile.



_Appears in:_

- [QualityProfile](#qualityprofile)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the custom format name. Must match an existing custom format. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `score` _integer_ | score is the score to assign. Positive values prefer, negative values penalize. |  | Required: \{\} <br /> |


#### QualityProfileGroupItem



QualityProfileGroupItem represents an individual quality within a quality group.



_Appears in:_

- [QualityProfileItem](#qualityprofileitem)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `quality` _[QualityReference](#qualityreference)_ | quality identifies the quality level. |  | Required: \{\} <br /> |
| `allowed` _boolean_ | allowed controls whether this quality is enabled. |  | Optional: \{\} <br /> |


#### QualityProfileItem



QualityProfileItem represents a quality or quality group in a profile.
Set quality for an individual quality, or set name+items for a group.

_Validation:_

- ExactlyOneOf: [name quality]

_Appears in:_

- [QualityProfile](#qualityprofile)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the group name. Set only for quality groups, not individual qualities. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `quality` _[QualityReference](#qualityreference)_ | quality identifies a specific quality level.<br />Set for individual qualities, omit for groups. |  | Optional: \{\} <br /> |
| `allowed` _boolean_ | allowed controls whether this quality or group is enabled in the profile. |  | Optional: \{\} <br /> |
| `items` _[QualityProfileGroupItem](#qualityprofilegroupitem) array_ | items contains the child qualities when this is a group.<br />Only set for quality groups. |  | Optional: \{\} <br /> |


#### QualityReference



QualityReference identifies a quality level by the name the app gives it.



_Appears in:_

- [QualityProfileGroupItem](#qualityprofilegroupitem)
- [QualityProfileItem](#qualityprofileitem)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _integer_ | id is the app's ID for the quality, such as 7 for Bluray-1080p in Radarr.<br />Left out, it's read from the app by name. Set, it must match the app's. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `name` _string_ | name is the quality's name in the app, such as Bluray-1080p. |  | MinLength: 1 <br />Required: \{\} <br /> |


#### Radarr



Radarr configures a Radarr instance the operator connects to.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `arrchitect.dev/v1alpha1` | | |
| `kind` _string_ | `Radarr` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[RadarrSpec](#radarrspec)_ | spec is the desired state of the Radarr. |  | Required: \{\} <br /> |
| `status` _[RadarrStatus](#radarrstatus)_ | status is the observed state of the Radarr. |  | MinProperties: 1 <br />Optional: \{\} <br /> |


#### RadarrDownloadClient



RadarrDownloadClient is one download client in a Radarr instance.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `arrchitect.dev/v1alpha1` | | |
| `kind` _string_ | `RadarrDownloadClient` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[RadarrDownloadClientSpec](#radarrdownloadclientspec)_ | spec is the desired state of the RadarrDownloadClient. |  | Required: \{\} <br /> |
| `status` _[RadarrDownloadClientStatus](#radarrdownloadclientstatus)_ | status is the observed state of the RadarrDownloadClient. |  | MinProperties: 1 <br />Optional: \{\} <br /> |


#### RadarrDownloadClientConfig



RadarrDownloadClientConfig configures global download client behavior.



_Appears in:_

- [RadarrSpec](#radarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enableCompletedDownloadHandling` _boolean_ | enableCompletedDownloadHandling auto-imports completed downloads. |  | Optional: \{\} <br /> |
| `autoRedownloadFailed` _boolean_ | autoRedownloadFailed automatically searches when a download fails. |  | Optional: \{\} <br /> |
| `autoRedownloadFailedFromInteractiveSearch` _boolean_ | autoRedownloadFailedFromInteractiveSearch auto-searches failed interactive searches. |  | Optional: \{\} <br /> |
| `checkForFinishedDownloadInterval` _integer_ | checkForFinishedDownloadInterval is the interval in minutes to check for finished downloads. |  | Optional: \{\} <br /> |
| `downloadClientWorkingFolders` _string_ | downloadClientWorkingFolders lists, separated by \|, the folders download<br />clients unpack and fail into, which imports skip. The app's default is<br />_UNPACK_\|_FAILED_. |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### RadarrDownloadClientSpec



RadarrDownloadClientSpec is one download client in a Radarr instance.



_Appears in:_

- [RadarrDownloadClient](#radarrdownloadclient)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `radarrRef` _[LocalObjectReference](#localobjectreference)_ | radarrRef names the Radarr this download client belongs to, in the same namespace. |  | Required: \{\} <br /> |
| `deletionPolicy` _string_ | deletionPolicy controls what deleting this resource does in Radarr:<br />"Delete" removes the download client, "Orphan" leaves it. One that existed before<br />the operator adopted it is never deleted. The lowercase spellings from<br />before 0.12 are still accepted. | Delete | Enum: [Delete Orphan delete orphan] <br />Optional: \{\} <br /> |
| `name` _string_ | name is the display name of the download client. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `appRef` _[AppRef](#appref)_ | appRef names the download client's resource, a QBittorrent or Sabnzbd,<br />whose kind and connection are used in place of implementation, protocol,<br />host, port, useSsl, urlBase and the credentials. |  | Optional: \{\} <br /> |
| `enable` _boolean_ | enable controls whether this download client is active. A new download<br />client is enabled unless this is false. |  | Optional: \{\} <br /> |
| `protocol` _string_ | protocol is the download protocol. |  | Enum: [torrent usenet] <br />Optional: \{\} <br /> |
| `implementation` _string_ | implementation is the download client type (e.g., QBittorrent, Sabnzbd, NzbGet, Transmission, Deluge). |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `configContract` _string_ | configContract is the configuration contract name for the implementation.<br />Defaults to the contract the app's schema lists for the implementation. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `host` _string_ | host is the hostname or IP of the download client. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `port` _integer_ | port is the port of the download client. |  | Maximum: 65535 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `useSsl` _boolean_ | useSsl enables SSL/TLS for the download client connection. |  | Optional: \{\} <br /> |
| `urlBase` _string_ | urlBase is the base URL path for the download client (e.g., "/qbittorrent").<br />An empty string means none. |  | Optional: \{\} <br /> |
| `category` _string_ | category is the download category to use. An empty string means none, which<br />some download clients refuse. |  | Optional: \{\} <br /> |
| `priority` _integer_ | priority is the download client priority. Lower values are higher priority.<br />A new download client gets 1. |  | Maximum: 50 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `removeCompletedDownloads` _boolean_ | removeCompletedDownloads controls whether completed downloads are removed.<br />A new download client removes them unless this is false. |  | Optional: \{\} <br /> |
| `removeFailedDownloads` _boolean_ | removeFailedDownloads controls whether failed downloads are removed. A new<br />download client removes them unless this is false. |  | Optional: \{\} <br /> |
| `usernameSecretRef` _[SecretKeyRef](#secretkeyref)_ | usernameSecretRef references a Secret containing the username for authentication. |  | Optional: \{\} <br /> |
| `passwordSecretRef` _[SecretKeyRef](#secretkeyref)_ | passwordSecretRef references a Secret containing the password for authentication. |  | Optional: \{\} <br /> |
| `apiKeySecretRef` _[SecretKeyRef](#secretkeyref)_ | apiKeySecretRef references a Secret containing the API key (for Usenet clients like SABnzbd/NzbGet). |  | Optional: \{\} <br /> |
| `tagLabels` _string array_ | tagLabels references tags by label, resolved against the app on each<br />reconciliation. A missing or ambiguous label blocks writes, and an empty<br />list clears the tags. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |
| `fields` _[ConfigField](#configfield) array_ | fields defines additional implementation-specific configuration fields.<br />Use these for settings not covered by first-class fields (e.g., initialState, sequentialOrder). |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |


#### RadarrDownloadClientStatus



RadarrDownloadClientStatus is the observed state of a RadarrDownloadClient.

_Validation:_

- MinProperties: 1

_Appears in:_

- [RadarrDownloadClient](#radarrdownloadclient)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | conditions represent the current state of the resource. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | observedGeneration is the most recent generation observed. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `differences` _[Difference](#difference) array_ | differences is the plan from the latest observe pass. When Ready is false,<br />the plan may cover only the sections that were successfully compared. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `differencesTruncated` _boolean_ | differencesTruncated indicates the observe plan exceeded the reporting limit. |  | Optional: \{\} <br /> |
| `lastSyncTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | lastSyncTime is the timestamp of the last successful reconciliation. |  | Optional: \{\} <br /> |
| `managedResources` _[ManagedResource](#managedresource) array_ | managedResources records the items the operator created, keyed by<br />resource type. Prune and deletion only remove items listed here, so<br />items created outside the operator are never deleted. |  | Optional: \{\} <br /> |
| `appUrl` _string_ | appUrl is the address of the app managedResources belongs to, as the<br />last pass reached it. A pass that reaches a different address starts<br />with nothing owned, so prune and deletion never touch another app's<br />items of the same names. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `id` _integer_ | id is the item's ID in the app. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `managedIds` _[ManagedID](#managedid) array_ | managedIds records the ID of each item the operator created, by its<br />name in managedResources. The operator never deletes an item of that<br />name with another ID. |  | Optional: \{\} <br /> |


#### RadarrImportList



RadarrImportList is an import list that adds movies to Radarr.



_Appears in:_

- [RadarrSpec](#radarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name of the import list. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `implementation` _string_ | implementation is the import list type (e.g., TraktListImport, IMDbListImport, SonarrImport). |  | MinLength: 1 <br />Required: \{\} <br /> |
| `configContract` _string_ | configContract is the configuration contract name for the implementation.<br />Defaults to the contract the app's schema lists for the implementation. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `qualityProfileName` _string_ | qualityProfileName is the quality profile for imported items, resolved<br />against the app on each reconciliation. It must match an existing quality<br />profile. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `rootFolderPath` _string_ | rootFolderPath is the root folder path for imported items. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `tagLabels` _string array_ | tagLabels references tags by label, resolved against the app on each<br />reconciliation. A missing or ambiguous label blocks writes, and an empty<br />list clears the tags. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |
| `fields` _[ConfigField](#configfield) array_ | fields defines the import list's configuration fields (e.g., API URL, access token, list ID). |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |
| `enabled` _boolean_ | enabled controls whether this import list is active. A new import list is<br />enabled unless this is false. |  | Optional: \{\} <br /> |
| `enableAuto` _boolean_ | enableAuto adds movies from this list automatically. |  | Optional: \{\} <br /> |
| `searchOnAdd` _boolean_ | searchOnAdd searches for the movies this list adds. |  | Optional: \{\} <br /> |
| `monitor` _string_ | monitor controls how imported movies are monitored. |  | Enum: [movieOnly movieAndCollection none] <br />Optional: \{\} <br /> |
| `minimumAvailability` _string_ | minimumAvailability controls when imported movies are considered available. |  | Enum: [announced inCinemas released] <br />Optional: \{\} <br /> |


#### RadarrImportListConfig



RadarrImportListConfig configures Radarr's import list sync.



_Appears in:_

- [RadarrSpec](#radarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `listSyncLevel` _string_ | listSyncLevel is what Radarr does with a movie no import list has any<br />more: disabled, logOnly, keepAndUnmonitor, removeAndKeep to remove it and<br />keep its files, or removeAndDelete to remove it and delete its files. |  | Enum: [disabled logOnly keepAndUnmonitor removeAndKeep removeAndDelete] <br />Required: \{\} <br /> |


#### RadarrIndexer



RadarrIndexer is one indexer in a Radarr instance.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `arrchitect.dev/v1alpha1` | | |
| `kind` _string_ | `RadarrIndexer` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[RadarrIndexerSpec](#radarrindexerspec)_ | spec is the desired state of the RadarrIndexer. |  | Required: \{\} <br /> |
| `status` _[RadarrIndexerStatus](#radarrindexerstatus)_ | status is the observed state of the RadarrIndexer. |  | MinProperties: 1 <br />Optional: \{\} <br /> |


#### RadarrIndexerConfig



RadarrIndexerConfig configures global indexer settings.



_Appears in:_

- [RadarrSpec](#radarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `minimumAge` _integer_ | minimumAge is the minimum age in minutes before downloading. |  | Optional: \{\} <br /> |
| `retention` _integer_ | retention is the usenet retention in days. 0 means unlimited. |  | Optional: \{\} <br /> |
| `maximumSize` _integer_ | maximumSize is the maximum release size in MB. 0 means unlimited. |  | Optional: \{\} <br /> |
| `rssSyncInterval` _integer_ | rssSyncInterval is the RSS sync interval in minutes. 0 disables RSS. |  | Optional: \{\} <br /> |
| `preferIndexerFlags` _boolean_ | preferIndexerFlags prefers releases with indexer flags. |  | Optional: \{\} <br /> |
| `availabilityDelay` _integer_ | availabilityDelay is the number of days to wait after a movie is available before searching. |  | Optional: \{\} <br /> |
| `allowHardcodedSubs` _boolean_ | allowHardcodedSubs allows importing releases with hardcoded subtitles. |  | Optional: \{\} <br /> |
| `whitelistedHardcodedSubs` _string_ | whitelistedHardcodedSubs is a comma-separated list of subtitle languages to<br />allow when hardcoded. An empty string means none. |  | Optional: \{\} <br /> |


#### RadarrIndexerSpec



RadarrIndexerSpec is one indexer in a Radarr instance.



_Appears in:_

- [RadarrIndexer](#radarrindexer)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `radarrRef` _[LocalObjectReference](#localobjectreference)_ | radarrRef names the Radarr this indexer belongs to, in the same namespace. |  | Required: \{\} <br /> |
| `deletionPolicy` _string_ | deletionPolicy controls what deleting this resource does in Radarr:<br />"Delete" removes the indexer, "Orphan" leaves it. One that existed before<br />the operator adopted it is never deleted. The lowercase spellings from<br />before 0.12 are still accepted. | Delete | Enum: [Delete Orphan delete orphan] <br />Optional: \{\} <br /> |
| `name` _string_ | name is the display name of the indexer. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `enable` _boolean_ | enable controls whether this indexer is active. False turns off RSS,<br />automatic and interactive search; true turns on those not set below. |  | Optional: \{\} <br /> |
| `protocol` _string_ | protocol is the indexer protocol. |  | Enum: [torrent usenet] <br />Required: \{\} <br /> |
| `implementation` _string_ | implementation is the indexer type (e.g., Newznab, Torznab). |  | MinLength: 1 <br />Required: \{\} <br /> |
| `configContract` _string_ | configContract is the configuration contract name for the implementation.<br />Defaults to the contract the app's schema lists for the implementation. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `priority` _integer_ | priority is the indexer priority. Lower values are higher priority. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `enableRss` _boolean_ | enableRss enables RSS feed polling for this indexer. A new indexer<br />polls unless this or enable is false. |  | Optional: \{\} <br /> |
| `enableAutomaticSearch` _boolean_ | enableAutomaticSearch enables automatic search for this indexer. A new<br />indexer searches unless this or enable is false. |  | Optional: \{\} <br /> |
| `enableInteractiveSearch` _boolean_ | enableInteractiveSearch enables interactive (manual) search for this<br />indexer. A new indexer allows it unless this or enable is false. |  | Optional: \{\} <br /> |
| `downloadClientName` _string_ | downloadClientName names the download client that gets this indexer's<br />releases, resolved against the app on each reconciliation. An empty string<br />lets the app pick a client for the release's protocol, as it does for a new<br />indexer. |  | Optional: \{\} <br /> |
| `tagLabels` _string array_ | tagLabels references tags by label, resolved against the app on each<br />reconciliation. A missing or ambiguous label blocks writes, and an empty<br />list clears the tags. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |
| `fields` _[ConfigField](#configfield) array_ | fields defines the indexer's configuration fields (e.g., baseUrl, apiKey, categories). |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |


#### RadarrIndexerStatus



RadarrIndexerStatus is the observed state of a RadarrIndexer.

_Validation:_

- MinProperties: 1

_Appears in:_

- [RadarrIndexer](#radarrindexer)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | conditions represent the current state of the resource. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | observedGeneration is the most recent generation observed. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `differences` _[Difference](#difference) array_ | differences is the plan from the latest observe pass. When Ready is false,<br />the plan may cover only the sections that were successfully compared. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `differencesTruncated` _boolean_ | differencesTruncated indicates the observe plan exceeded the reporting limit. |  | Optional: \{\} <br /> |
| `lastSyncTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | lastSyncTime is the timestamp of the last successful reconciliation. |  | Optional: \{\} <br /> |
| `managedResources` _[ManagedResource](#managedresource) array_ | managedResources records the items the operator created, keyed by<br />resource type. Prune and deletion only remove items listed here, so<br />items created outside the operator are never deleted. |  | Optional: \{\} <br /> |
| `appUrl` _string_ | appUrl is the address of the app managedResources belongs to, as the<br />last pass reached it. A pass that reaches a different address starts<br />with nothing owned, so prune and deletion never touch another app's<br />items of the same names. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `id` _integer_ | id is the item's ID in the app. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `managedIds` _[ManagedID](#managedid) array_ | managedIds records the ID of each item the operator created, by its<br />name in managedResources. The operator never deletes an item of that<br />name with another ID. |  | Optional: \{\} <br /> |


#### RadarrMediaManagement



RadarrMediaManagement configures how Radarr handles media files.



_Appears in:_

- [RadarrSpec](#radarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `autoUnmonitorPreviouslyDownloadedMovies` _boolean_ | autoUnmonitorPreviouslyDownloadedMovies unmonitors movies deleted from<br />disk. |  | Optional: \{\} <br /> |
| `createEmptyMovieFolders` _boolean_ | createEmptyMovieFolders creates folders for movies with no files. |  | Optional: \{\} <br /> |
| `autoRenameFolders` _boolean_ | autoRenameFolders automatically renames movie folders when the movie title changes. |  | Optional: \{\} <br /> |
| `pathsDefaultStatic` _boolean_ | pathsDefaultStatic prevents Radarr from updating paths when the root folder changes. |  | Optional: \{\} <br /> |
| `copyUsingHardlinks` _boolean_ | copyUsingHardlinks uses hardlinks instead of copies when importing. |  | Optional: \{\} <br /> |
| `deleteEmptyFolders` _boolean_ | deleteEmptyFolders removes empty movie folders after cleanup. |  | Optional: \{\} <br /> |
| `importExtraFiles` _boolean_ | importExtraFiles imports additional files (subtitles, etc.) alongside media. |  | Optional: \{\} <br /> |
| `extraFileExtensions` _string_ | extraFileExtensions is a comma-separated list of extra file extensions to import. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `downloadPropersAndRepacks` _string_ | downloadPropersAndRepacks controls how proper/repack releases are handled. |  | Enum: [preferAndUpgrade doNotPrefer doNotUpgrade] <br />Optional: \{\} <br /> |
| `recycleBin` _string_ | recycleBin is the path to the recycling bin folder. An empty string<br />turns the recycling bin off. |  | Optional: \{\} <br /> |
| `recycleBinCleanupDays` _integer_ | recycleBinCleanupDays is how many days files stay in the recycling bin. |  | Optional: \{\} <br /> |
| `minimumFreeSpaceWhenImporting` _integer_ | minimumFreeSpaceWhenImporting is the minimum free space in MB required to import. |  | Optional: \{\} <br /> |
| `enableMediaInfo` _boolean_ | enableMediaInfo enables media info scanning. |  | Optional: \{\} <br /> |
| `rescanAfterRefresh` _string_ | rescanAfterRefresh controls when to rescan movie folders. |  | Enum: [always afterManual never] <br />Optional: \{\} <br /> |
| `setPermissionsLinux` _boolean_ | setPermissionsLinux enables setting file permissions on import. |  | Optional: \{\} <br /> |
| `skipFreeSpaceCheckWhenImporting` _boolean_ | skipFreeSpaceCheckWhenImporting skips free space check during import. |  | Optional: \{\} <br /> |
| `fileDate` _string_ | fileDate sets an imported file's modified date: none keeps it, cinemas and<br />release use the movie's cinema or physical release date. |  | Enum: [none cinemas release] <br />Optional: \{\} <br /> |
| `chmodFolder` _string_ | chmodFolder is the octal mode, such as 755, given to media folders<br />when setPermissionsLinux is on. Files get it without the execute bits. |  | MinLength: 3 <br />Pattern: `^[0-7]\{3,4\}$` <br />Optional: \{\} <br /> |
| `chownGroup` _string_ | chownGroup is the group name or gid given to imported files when<br />setPermissionsLinux is on. An empty string leaves the group alone. |  | Optional: \{\} <br /> |
| `useScriptImport` _boolean_ | useScriptImport imports with the script at scriptImportPath instead of<br />copying or hardlinking. |  | Optional: \{\} <br /> |
| `scriptImportPath` _string_ | scriptImportPath is the script run for each import when useScriptImport<br />is on. An empty string means none. |  | Optional: \{\} <br /> |


#### RadarrMetadataConfig



RadarrMetadataConfig configures Radarr's metadata options.



_Appears in:_

- [RadarrSpec](#radarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `certificationCountry` _string_ | certificationCountry is the country whose movie certifications (age<br />ratings) Radarr uses. |  | Enum: [au br ca fr de gb in ie it nz ro es us] <br />Required: \{\} <br /> |


#### RadarrNaming



RadarrNaming configures movie and folder naming conventions.



_Appears in:_

- [RadarrSpec](#radarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `renameMovies` _boolean_ | renameMovies enables automatic movie file renaming. |  | Optional: \{\} <br /> |
| `replaceIllegalCharacters` _boolean_ | replaceIllegalCharacters replaces illegal characters in filenames. |  | Optional: \{\} <br /> |
| `colonReplacementFormat` _string_ | colonReplacementFormat defines how colons are replaced in filenames. |  | Enum: [delete dash spaceDash spaceDashSpace smart] <br />Optional: \{\} <br /> |
| `standardMovieFormat` _string_ | standardMovieFormat is the naming format for movies. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `movieFolderFormat` _string_ | movieFolderFormat is the naming format for movie folders. |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### RadarrNotification



RadarrNotification is a notification (a "Connect" entry) in Radarr.



_Appears in:_

- [RadarrSpec](#radarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name of the notification. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `implementation` _string_ | implementation is the notification type (e.g., Discord, Slack, Webhook, Email). |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `configContract` _string_ | configContract is the configuration contract name for the implementation.<br />Defaults to the contract the app's schema lists for the implementation. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `tagLabels` _string array_ | tagLabels references tags by label, resolved against the app on each<br />reconciliation. A missing or ambiguous label blocks writes, and an empty<br />list clears the tags. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |
| `fields` _[ConfigField](#configfield) array_ | fields defines the notification's configuration fields (e.g., webhook URL, API token). |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |
| `onGrab` _boolean_ | onGrab fires when a release is grabbed (sent to download client). |  | Optional: \{\} <br /> |
| `onHealthIssue` _boolean_ | onHealthIssue fires when a health check fails. |  | Optional: \{\} <br /> |
| `includeHealthWarnings` _boolean_ | includeHealthWarnings includes health warnings (not just errors) in notifications. |  | Optional: \{\} <br /> |
| `onApplicationUpdate` _boolean_ | onApplicationUpdate fires when the application is updated. |  | Optional: \{\} <br /> |
| `appRef` _[AppRef](#appref)_ | appRef names the media server's resource, a Jellyfin or Plex, whose<br />connection is used in place of implementation, configContract and the<br />host, port, useSsl, urlBase and apiKey or authToken fields. That Jellyfin<br />must set its connection's apiKeySecretRef. |  | Optional: \{\} <br /> |
| `onDownload` _boolean_ | onDownload fires when a download is imported. |  | Optional: \{\} <br /> |
| `onUpgrade` _boolean_ | onUpgrade fires when an existing file is upgraded. |  | Optional: \{\} <br /> |
| `onRename` _boolean_ | onRename fires when files are renamed. |  | Optional: \{\} <br /> |
| `onMovieAdded` _boolean_ | onMovieAdded fires when a new movie is added. |  | Optional: \{\} <br /> |
| `onMovieDelete` _boolean_ | onMovieDelete fires when a movie is deleted. |  | Optional: \{\} <br /> |
| `onMovieFileDelete` _boolean_ | onMovieFileDelete fires when a movie file is deleted. |  | Optional: \{\} <br /> |
| `onMovieFileDeleteForUpgrade` _boolean_ | onMovieFileDeleteForUpgrade fires when a movie file is deleted for upgrade. |  | Optional: \{\} <br /> |
| `onHealthRestored` _boolean_ | onHealthRestored fires when a health check recovers. |  | Optional: \{\} <br /> |
| `onManualInteractionRequired` _boolean_ | onManualInteractionRequired fires when manual interaction is needed. |  | Optional: \{\} <br /> |


#### RadarrSpec



RadarrSpec is a Radarr instance's connection and app-wide settings. Indexers
and download clients are resources of their own that refer to it.



_Appears in:_

- [Radarr](#radarr)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `connection` _[AppConnection](#appconnection)_ | connection defines how to connect to the Radarr instance. |  | Required: \{\} <br /> |
| `reconcile` _[ReconcileConfig](#reconcileconfig)_ | reconcile configures reconciliation behavior (e.g., sync interval). |  | Optional: \{\} <br /> |
| `mediaManagement` _[RadarrMediaManagement](#radarrmediamanagement)_ | mediaManagement configures media management settings. |  | Optional: \{\} <br /> |
| `naming` _[RadarrNaming](#radarrnaming)_ | naming configures movie and folder naming formats. |  | Optional: \{\} <br /> |
| `indexerConfig` _[RadarrIndexerConfig](#radarrindexerconfig)_ | indexerConfig configures global indexer settings. |  | Optional: \{\} <br /> |
| `downloadClientConfig` _[RadarrDownloadClientConfig](#radarrdownloadclientconfig)_ | downloadClientConfig configures global download client behavior. |  | Optional: \{\} <br /> |
| `ui` _[RadarrUI](#radarrui)_ | ui configures UI display settings. |  | Optional: \{\} <br /> |
| `metadataConfig` _[RadarrMetadataConfig](#radarrmetadataconfig)_ | metadataConfig configures Radarr's metadata options. |  | Optional: \{\} <br /> |
| `importListConfig` _[RadarrImportListConfig](#radarrimportlistconfig)_ | importListConfig configures what Radarr does with a movie its import<br />lists no longer have. |  | Optional: \{\} <br /> |
| `rootFolders` _[RootFolder](#rootfolder) array_ | rootFolders defines media library root folder paths. |  | Optional: \{\} <br /> |
| `remotePathMappings` _[RemotePathMapping](#remotepathmapping) array_ | remotePathMappings translates paths reported by remote download clients.<br />Entries are matched by host and remotePath. Only operator-created entries can be pruned. |  | Optional: \{\} <br /> |
| `qualityProfiles` _[QualityProfile](#qualityprofile) array_ | qualityProfiles defines quality profiles for controlling download quality preferences. |  | MaxItems: 50 <br />Optional: \{\} <br /> |
| `customFormats` _[CustomFormat](#customformat) array_ | customFormats defines custom format scoring rules for release selection. |  | Optional: \{\} <br /> |
| `qualityDefinitions` _[QualityDefinition](#qualitydefinition) array_ | qualityDefinitions sets the size limits of the app's qualities. The app<br />has a fixed set of qualities, so none is created or pruned, and qualities<br />left out keep their limits. |  | Optional: \{\} <br /> |
| `metadataConsumers` _[MetadataConsumer](#metadataconsumer) array_ | metadataConsumers configures the app's metadata writers, which it keeps<br />one of per type: none is created or pruned, and consumers left out keep<br />their settings. |  | Optional: \{\} <br /> |
| `autoTags` _[AutoTag](#autotag) array_ | autoTags tags the app's items that match each auto tag's conditions. |  | Optional: \{\} <br /> |
| `delayProfiles` _[DelayProfile](#delayprofile) array_ | delayProfiles defines delay profiles. The app checks tagged profiles in<br />the order listed, and the default profile, the one without tags, last.<br />Only operator-created profiles can be pruned, so the default never is. |  | MaxItems: 50 <br />Optional: \{\} <br /> |
| `releaseProfiles` _[ReleaseProfile](#releaseprofile) array_ | releaseProfiles defines release profiles: terms a release must or must not<br />contain, matched by name. |  | Optional: \{\} <br /> |
| `tags` _[Tag](#tag) array_ | tags defines tags for linking resources together. |  | Optional: \{\} <br /> |
| `notifications` _[RadarrNotification](#radarrnotification) array_ | notifications defines notification/connection configurations. |  | Optional: \{\} <br /> |
| `importLists` _[RadarrImportList](#radarrimportlist) array_ | importLists defines import list configurations for automatic content addition. |  | Optional: \{\} <br /> |


#### RadarrStatus



RadarrStatus defines the observed state of Radarr.

_Validation:_

- MinProperties: 1

_Appears in:_

- [Radarr](#radarr)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | conditions represent the current state of the resource. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | observedGeneration is the most recent generation observed. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `differences` _[Difference](#difference) array_ | differences is the plan from the latest observe pass. When Ready is false,<br />the plan may cover only the sections that were successfully compared. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `differencesTruncated` _boolean_ | differencesTruncated indicates the observe plan exceeded the reporting limit. |  | Optional: \{\} <br /> |
| `lastSyncTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | lastSyncTime is the timestamp of the last successful reconciliation. |  | Optional: \{\} <br /> |
| `managedResources` _[ManagedResource](#managedresource) array_ | managedResources records the items the operator created, keyed by<br />resource type. Prune and deletion only remove items listed here, so<br />items created outside the operator are never deleted. |  | Optional: \{\} <br /> |
| `appUrl` _string_ | appUrl is the address of the app managedResources belongs to, as the<br />last pass reached it. A pass that reaches a different address starts<br />with nothing owned, so prune and deletion never touch another app's<br />items of the same names. |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### RadarrUI



RadarrUI configures UI display settings.



_Appears in:_

- [RadarrSpec](#radarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `firstDayOfWeek` _integer_ | firstDayOfWeek is the first day of the week. 0=Sunday, 1=Monday. |  | Maximum: 1 <br />Minimum: 0 <br />Optional: \{\} <br /> |
| `shortDateFormat` _string_ | shortDateFormat is the short date display format. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `longDateFormat` _string_ | longDateFormat is the long date display format. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `timeFormat` _string_ | timeFormat is the time display format. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `showRelativeDates` _boolean_ | showRelativeDates shows relative dates (today, yesterday). |  | Optional: \{\} <br /> |
| `theme` _string_ | theme is the UI theme. |  | Enum: [auto dark light] <br />Optional: \{\} <br /> |
| `enableColorImpairedMode` _boolean_ | enableColorImpairedMode enables color-impaired accessibility mode. |  | Optional: \{\} <br /> |
| `uiLanguage` _integer_ | uiLanguage is the UI language ID. 1=English. |  | Optional: \{\} <br /> |
| `movieRuntimeFormat` _string_ | movieRuntimeFormat controls how movie runtimes are displayed. |  | Enum: [hoursMinutes minutes] <br />Optional: \{\} <br /> |
| `movieInfoLanguage` _integer_ | movieInfoLanguage is the language ID for movie information. -2=Original,<br />which needs Radarr 7.1.1 or later. |  | Optional: \{\} <br /> |


#### Readarr



Readarr configures a Readarr instance the operator connects to.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `arrchitect.dev/v1alpha1` | | |
| `kind` _string_ | `Readarr` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[ReadarrSpec](#readarrspec)_ | spec is the desired state of the Readarr. |  | Required: \{\} <br /> |
| `status` _[ReadarrStatus](#readarrstatus)_ | status is the observed state of the Readarr. |  | MinProperties: 1 <br />Optional: \{\} <br /> |


#### ReadarrDevelopment



ReadarrDevelopment configures the settings on Readarr's hidden development
page.



_Appears in:_

- [ReadarrSpec](#readarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `metadataSource` _string_ | metadataSource is the URL of a metadata server Readarr uses in place of<br />its own, such as a replacement for the retired official one. An empty string<br />means its own. |  | Pattern: `^$\|^https?://` <br />Required: \{\} <br /> |


#### ReadarrDownloadClient



ReadarrDownloadClient is one download client in a Readarr instance.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `arrchitect.dev/v1alpha1` | | |
| `kind` _string_ | `ReadarrDownloadClient` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[ReadarrDownloadClientSpec](#readarrdownloadclientspec)_ | spec is the desired state of the ReadarrDownloadClient. |  | Required: \{\} <br /> |
| `status` _[ReadarrDownloadClientStatus](#readarrdownloadclientstatus)_ | status is the observed state of the ReadarrDownloadClient. |  | MinProperties: 1 <br />Optional: \{\} <br /> |


#### ReadarrDownloadClientConfig



ReadarrDownloadClientConfig configures global download client behavior.



_Appears in:_

- [ReadarrSpec](#readarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enableCompletedDownloadHandling` _boolean_ | enableCompletedDownloadHandling auto-imports completed downloads. |  | Optional: \{\} <br /> |
| `autoRedownloadFailed` _boolean_ | autoRedownloadFailed automatically searches when a download fails. |  | Optional: \{\} <br /> |
| `autoRedownloadFailedFromInteractiveSearch` _boolean_ | autoRedownloadFailedFromInteractiveSearch auto-searches failed interactive searches. |  | Optional: \{\} <br /> |
| `downloadClientWorkingFolders` _string_ | downloadClientWorkingFolders lists, separated by \|, the folders download<br />clients unpack and fail into, which imports skip. The app's default is<br />_UNPACK_\|_FAILED_. |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### ReadarrDownloadClientSpec



ReadarrDownloadClientSpec is one download client in a Readarr instance.



_Appears in:_

- [ReadarrDownloadClient](#readarrdownloadclient)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `readarrRef` _[LocalObjectReference](#localobjectreference)_ | readarrRef names the Readarr this download client belongs to, in the same namespace. |  | Required: \{\} <br /> |
| `deletionPolicy` _string_ | deletionPolicy controls what deleting this resource does in Readarr:<br />"Delete" removes the download client, "Orphan" leaves it. One that existed before<br />the operator adopted it is never deleted. The lowercase spellings from<br />before 0.12 are still accepted. | Delete | Enum: [Delete Orphan delete orphan] <br />Optional: \{\} <br /> |
| `name` _string_ | name is the display name of the download client. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `appRef` _[AppRef](#appref)_ | appRef names the download client's resource, a QBittorrent or Sabnzbd,<br />whose kind and connection are used in place of implementation, protocol,<br />host, port, useSsl, urlBase and the credentials. |  | Optional: \{\} <br /> |
| `enable` _boolean_ | enable controls whether this download client is active. A new download<br />client is enabled unless this is false. |  | Optional: \{\} <br /> |
| `protocol` _string_ | protocol is the download protocol. |  | Enum: [torrent usenet] <br />Optional: \{\} <br /> |
| `implementation` _string_ | implementation is the download client type (e.g., QBittorrent, Sabnzbd, NzbGet, Transmission, Deluge). |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `configContract` _string_ | configContract is the configuration contract name for the implementation.<br />Defaults to the contract the app's schema lists for the implementation. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `host` _string_ | host is the hostname or IP of the download client. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `port` _integer_ | port is the port of the download client. |  | Maximum: 65535 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `useSsl` _boolean_ | useSsl enables SSL/TLS for the download client connection. |  | Optional: \{\} <br /> |
| `urlBase` _string_ | urlBase is the base URL path for the download client (e.g., "/qbittorrent").<br />An empty string means none. |  | Optional: \{\} <br /> |
| `category` _string_ | category is the download category to use. An empty string means none, which<br />some download clients refuse. |  | Optional: \{\} <br /> |
| `priority` _integer_ | priority is the download client priority. Lower values are higher priority.<br />A new download client gets 1. |  | Maximum: 50 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `removeCompletedDownloads` _boolean_ | removeCompletedDownloads controls whether completed downloads are removed.<br />A new download client removes them unless this is false. |  | Optional: \{\} <br /> |
| `removeFailedDownloads` _boolean_ | removeFailedDownloads controls whether failed downloads are removed. A new<br />download client removes them unless this is false. |  | Optional: \{\} <br /> |
| `usernameSecretRef` _[SecretKeyRef](#secretkeyref)_ | usernameSecretRef references a Secret containing the username for authentication. |  | Optional: \{\} <br /> |
| `passwordSecretRef` _[SecretKeyRef](#secretkeyref)_ | passwordSecretRef references a Secret containing the password for authentication. |  | Optional: \{\} <br /> |
| `apiKeySecretRef` _[SecretKeyRef](#secretkeyref)_ | apiKeySecretRef references a Secret containing the API key (for Usenet clients like SABnzbd/NzbGet). |  | Optional: \{\} <br /> |
| `tagLabels` _string array_ | tagLabels references tags by label, resolved against the app on each<br />reconciliation. A missing or ambiguous label blocks writes, and an empty<br />list clears the tags. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |
| `fields` _[ConfigField](#configfield) array_ | fields defines additional implementation-specific configuration fields.<br />Use these for settings not covered by first-class fields (e.g., initialState, sequentialOrder). |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |


#### ReadarrDownloadClientStatus



ReadarrDownloadClientStatus is the observed state of a ReadarrDownloadClient.

_Validation:_

- MinProperties: 1

_Appears in:_

- [ReadarrDownloadClient](#readarrdownloadclient)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | conditions represent the current state of the resource. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | observedGeneration is the most recent generation observed. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `differences` _[Difference](#difference) array_ | differences is the plan from the latest observe pass. When Ready is false,<br />the plan may cover only the sections that were successfully compared. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `differencesTruncated` _boolean_ | differencesTruncated indicates the observe plan exceeded the reporting limit. |  | Optional: \{\} <br /> |
| `lastSyncTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | lastSyncTime is the timestamp of the last successful reconciliation. |  | Optional: \{\} <br /> |
| `managedResources` _[ManagedResource](#managedresource) array_ | managedResources records the items the operator created, keyed by<br />resource type. Prune and deletion only remove items listed here, so<br />items created outside the operator are never deleted. |  | Optional: \{\} <br /> |
| `appUrl` _string_ | appUrl is the address of the app managedResources belongs to, as the<br />last pass reached it. A pass that reaches a different address starts<br />with nothing owned, so prune and deletion never touch another app's<br />items of the same names. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `id` _integer_ | id is the item's ID in the app. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `managedIds` _[ManagedID](#managedid) array_ | managedIds records the ID of each item the operator created, by its<br />name in managedResources. The operator never deletes an item of that<br />name with another ID. |  | Optional: \{\} <br /> |


#### ReadarrImportList



ReadarrImportList is an import list that adds authors and books to Readarr.



_Appears in:_

- [ReadarrSpec](#readarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name of the import list. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `implementation` _string_ | implementation is the import list type (e.g., TraktListImport, IMDbListImport, SonarrImport). |  | MinLength: 1 <br />Required: \{\} <br /> |
| `configContract` _string_ | configContract is the configuration contract name for the implementation.<br />Defaults to the contract the app's schema lists for the implementation. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `qualityProfileName` _string_ | qualityProfileName is the quality profile for imported items, resolved<br />against the app on each reconciliation. It must match an existing quality<br />profile. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `rootFolderPath` _string_ | rootFolderPath is the root folder path for imported items. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `tagLabels` _string array_ | tagLabels references tags by label, resolved against the app on each<br />reconciliation. A missing or ambiguous label blocks writes, and an empty<br />list clears the tags. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |
| `fields` _[ConfigField](#configfield) array_ | fields defines the import list's configuration fields (e.g., API URL, access token, list ID). |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |
| `enableAutomaticAdd` _boolean_ | enableAutomaticAdd adds authors and books from this list automatically. Readarr can't<br />turn a list off, so set this to false to keep one from adding anything. |  | Optional: \{\} <br /> |
| `shouldSearch` _boolean_ | shouldSearch searches for what this list adds. |  | Optional: \{\} <br /> |
| `shouldMonitor` _string_ | shouldMonitor controls how imported authors are monitored. |  | Enum: [entireAuthor specificBook none] <br />Optional: \{\} <br /> |
| `monitorNewItems` _string_ | monitorNewItems monitors books added later to imported authors: all, none or<br />new. |  | Enum: [all none new] <br />Optional: \{\} <br /> |
| `shouldMonitorExisting` _boolean_ | shouldMonitorExisting also applies shouldMonitor to authors already in the<br />library. |  | Optional: \{\} <br /> |
| `metadataProfileName` _string_ | metadataProfileName is the metadata profile for imported authors, resolved<br />against the app on each reconciliation. |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### ReadarrIndexer



ReadarrIndexer is one indexer in a Readarr instance.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `arrchitect.dev/v1alpha1` | | |
| `kind` _string_ | `ReadarrIndexer` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[ReadarrIndexerSpec](#readarrindexerspec)_ | spec is the desired state of the ReadarrIndexer. |  | Required: \{\} <br /> |
| `status` _[ReadarrIndexerStatus](#readarrindexerstatus)_ | status is the observed state of the ReadarrIndexer. |  | MinProperties: 1 <br />Optional: \{\} <br /> |


#### ReadarrIndexerConfig



ReadarrIndexerConfig configures global indexer settings.



_Appears in:_

- [ReadarrSpec](#readarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `minimumAge` _integer_ | minimumAge is the minimum age in minutes before downloading. |  | Optional: \{\} <br /> |
| `retention` _integer_ | retention is the usenet retention in days. 0 means unlimited. |  | Optional: \{\} <br /> |
| `maximumSize` _integer_ | maximumSize is the maximum release size in MB. 0 means unlimited. |  | Optional: \{\} <br /> |
| `rssSyncInterval` _integer_ | rssSyncInterval is the RSS sync interval in minutes. 0 disables RSS. |  | Optional: \{\} <br /> |


#### ReadarrIndexerSpec



ReadarrIndexerSpec is one indexer in a Readarr instance.



_Appears in:_

- [ReadarrIndexer](#readarrindexer)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `readarrRef` _[LocalObjectReference](#localobjectreference)_ | readarrRef names the Readarr this indexer belongs to, in the same namespace. |  | Required: \{\} <br /> |
| `deletionPolicy` _string_ | deletionPolicy controls what deleting this resource does in Readarr:<br />"Delete" removes the indexer, "Orphan" leaves it. One that existed before<br />the operator adopted it is never deleted. The lowercase spellings from<br />before 0.12 are still accepted. | Delete | Enum: [Delete Orphan delete orphan] <br />Optional: \{\} <br /> |
| `name` _string_ | name is the display name of the indexer. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `enable` _boolean_ | enable controls whether this indexer is active. False turns off RSS,<br />automatic and interactive search; true turns on those not set below. |  | Optional: \{\} <br /> |
| `protocol` _string_ | protocol is the indexer protocol. |  | Enum: [torrent usenet] <br />Required: \{\} <br /> |
| `implementation` _string_ | implementation is the indexer type (e.g., Newznab, Torznab). |  | MinLength: 1 <br />Required: \{\} <br /> |
| `configContract` _string_ | configContract is the configuration contract name for the implementation.<br />Defaults to the contract the app's schema lists for the implementation. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `priority` _integer_ | priority is the indexer priority. Lower values are higher priority. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `enableRss` _boolean_ | enableRss enables RSS feed polling for this indexer. A new indexer<br />polls unless this or enable is false. |  | Optional: \{\} <br /> |
| `enableAutomaticSearch` _boolean_ | enableAutomaticSearch enables automatic search for this indexer. A new<br />indexer searches unless this or enable is false. |  | Optional: \{\} <br /> |
| `enableInteractiveSearch` _boolean_ | enableInteractiveSearch enables interactive (manual) search for this<br />indexer. A new indexer allows it unless this or enable is false. |  | Optional: \{\} <br /> |
| `downloadClientName` _string_ | downloadClientName names the download client that gets this indexer's<br />releases, resolved against the app on each reconciliation. An empty string<br />lets the app pick a client for the release's protocol, as it does for a new<br />indexer. |  | Optional: \{\} <br /> |
| `tagLabels` _string array_ | tagLabels references tags by label, resolved against the app on each<br />reconciliation. A missing or ambiguous label blocks writes, and an empty<br />list clears the tags. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |
| `fields` _[ConfigField](#configfield) array_ | fields defines the indexer's configuration fields (e.g., baseUrl, apiKey, categories). |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |


#### ReadarrIndexerStatus



ReadarrIndexerStatus is the observed state of a ReadarrIndexer.

_Validation:_

- MinProperties: 1

_Appears in:_

- [ReadarrIndexer](#readarrindexer)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | conditions represent the current state of the resource. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | observedGeneration is the most recent generation observed. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `differences` _[Difference](#difference) array_ | differences is the plan from the latest observe pass. When Ready is false,<br />the plan may cover only the sections that were successfully compared. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `differencesTruncated` _boolean_ | differencesTruncated indicates the observe plan exceeded the reporting limit. |  | Optional: \{\} <br /> |
| `lastSyncTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | lastSyncTime is the timestamp of the last successful reconciliation. |  | Optional: \{\} <br /> |
| `managedResources` _[ManagedResource](#managedresource) array_ | managedResources records the items the operator created, keyed by<br />resource type. Prune and deletion only remove items listed here, so<br />items created outside the operator are never deleted. |  | Optional: \{\} <br /> |
| `appUrl` _string_ | appUrl is the address of the app managedResources belongs to, as the<br />last pass reached it. A pass that reaches a different address starts<br />with nothing owned, so prune and deletion never touch another app's<br />items of the same names. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `id` _integer_ | id is the item's ID in the app. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `managedIds` _[ManagedID](#managedid) array_ | managedIds records the ID of each item the operator created, by its<br />name in managedResources. The operator never deletes an item of that<br />name with another ID. |  | Optional: \{\} <br /> |


#### ReadarrMediaManagement



ReadarrMediaManagement configures how Readarr handles media files.



_Appears in:_

- [ReadarrSpec](#readarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `copyUsingHardlinks` _boolean_ | copyUsingHardlinks uses hardlinks instead of copies when importing. |  | Optional: \{\} <br /> |
| `deleteEmptyFolders` _boolean_ | deleteEmptyFolders removes empty author folders after cleanup. |  | Optional: \{\} <br /> |
| `importExtraFiles` _boolean_ | importExtraFiles imports additional files alongside media. |  | Optional: \{\} <br /> |
| `extraFileExtensions` _string_ | extraFileExtensions is a comma-separated list of extra file extensions to import. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `downloadPropersAndRepacks` _string_ | downloadPropersAndRepacks controls how proper/repack releases are handled. |  | Enum: [preferAndUpgrade doNotPrefer doNotUpgrade] <br />Optional: \{\} <br /> |
| `recycleBin` _string_ | recycleBin is the path to the recycling bin folder. An empty string<br />turns the recycling bin off. |  | Optional: \{\} <br /> |
| `recycleBinCleanupDays` _integer_ | recycleBinCleanupDays is how many days files stay in the recycling bin. |  | Optional: \{\} <br /> |
| `minimumFreeSpaceWhenImporting` _integer_ | minimumFreeSpaceWhenImporting is the minimum free space in MB required to import. |  | Optional: \{\} <br /> |
| `rescanAfterRefresh` _string_ | rescanAfterRefresh controls when to rescan author folders. |  | Enum: [always afterManual never] <br />Optional: \{\} <br /> |
| `setPermissionsLinux` _boolean_ | setPermissionsLinux enables setting file permissions on import. |  | Optional: \{\} <br /> |
| `createEmptyAuthorFolders` _boolean_ | createEmptyAuthorFolders creates folders for authors with no files. |  | Optional: \{\} <br /> |
| `fileDate` _string_ | fileDate sets an imported file's modified date: none keeps it,<br />bookReleaseDate uses the book's release date. |  | Enum: [none bookReleaseDate] <br />Optional: \{\} <br /> |
| `chmodFolder` _string_ | chmodFolder is the octal mode, such as 755, given to media folders<br />when setPermissionsLinux is on. Files get it without the execute bits. |  | MinLength: 3 <br />Pattern: `^[0-7]\{3,4\}$` <br />Optional: \{\} <br /> |
| `chownGroup` _string_ | chownGroup is the group name or gid given to imported files when<br />setPermissionsLinux is on. An empty string leaves the group alone. |  | Optional: \{\} <br /> |
| `autoUnmonitorPreviouslyDownloadedBooks` _boolean_ | autoUnmonitorPreviouslyDownloadedBooks unmonitors books deleted from<br />disk. |  | Optional: \{\} <br /> |
| `watchLibraryForChanges` _boolean_ | watchLibraryForChanges rescans when files in a root folder change. |  | Optional: \{\} <br /> |
| `allowFingerprinting` _string_ | allowFingerprinting matches books by fingerprint: never, for new<br />files, or for all files. |  | Enum: [never newFiles allFiles] <br />Optional: \{\} <br /> |
| `skipFreeSpaceCheckWhenImporting` _boolean_ | skipFreeSpaceCheckWhenImporting skips free space check during import. |  | Optional: \{\} <br /> |


#### ReadarrMetadataProfile



ReadarrMetadataProfile defines a Readarr metadata profile. A setting left
out keeps what the profile has, or Readarr's default for a new profile.



_Appears in:_

- [ReadarrSpec](#readarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name identifies the profile. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `minPopularity` _integer_ | minPopularity skips books whose popularity, ratings times rating count,<br />is below it. Readarr's own None profile sets 10000000000. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `skipMissingDate` _boolean_ | skipMissingDate skips books without a release date. |  | Optional: \{\} <br /> |
| `skipMissingIsbn` _boolean_ | skipMissingIsbn skips books without an ISBN or ASIN. |  | Optional: \{\} <br /> |
| `skipPartsAndSets` _boolean_ | skipPartsAndSets skips books that are parts of a book or sets of books. |  | Optional: \{\} <br /> |
| `skipSeriesSecondary` _boolean_ | skipSeriesSecondary skips secondary books in a series, such as companions. |  | Optional: \{\} <br /> |
| `allowedLanguages` _string array_ | allowedLanguages are the ISO 639-3 codes of the editions to allow, such<br />as eng; "null" allows editions without a language. An empty list allows<br />every language. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |
| `minPages` _integer_ | minPages skips editions with fewer pages. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `ignored` _string array_ | ignored are terms that skip a book whose title contains one. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |


#### ReadarrMetadataProvider



ReadarrMetadataProvider configures Readarr's metadata settings.



_Appears in:_

- [ReadarrSpec](#readarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `writeBookTags` _string_ | writeBookTags is when Readarr sends metadata to Calibre: newFiles for new<br />downloads only, allFiles when files are first imported (altering existing<br />files), or sync to keep every file in sync. |  | Enum: [newFiles allFiles sync] <br />Optional: \{\} <br /> |
| `updateCovers` _boolean_ | updateCovers sets book covers in Calibre to match Readarr's. |  | Optional: \{\} <br /> |
| `embedMetadata` _boolean_ | embedMetadata has Calibre write metadata into the book files themselves. |  | Optional: \{\} <br /> |
| `writeAudioTags` _string_ | writeAudioTags is when Readarr tags audiobook files with metadata: no,<br />newFiles for new downloads only, allFiles when files are first imported<br />(altering existing files), or sync to keep every file in sync. |  | Enum: [no newFiles allFiles sync] <br />Optional: \{\} <br /> |
| `scrubAudioTags` _boolean_ | scrubAudioTags removes existing tags from audiobook files, leaving only<br />those Readarr adds. |  | Optional: \{\} <br /> |


#### ReadarrNaming



ReadarrNaming configures author and book naming conventions.



_Appears in:_

- [ReadarrSpec](#readarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `renameBooks` _boolean_ | renameBooks enables automatic book file renaming. |  | Optional: \{\} <br /> |
| `replaceIllegalCharacters` _boolean_ | replaceIllegalCharacters replaces illegal characters in filenames. |  | Optional: \{\} <br /> |
| `standardBookFormat` _string_ | standardBookFormat is the naming format for book files. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `authorFolderFormat` _string_ | authorFolderFormat is the naming format for author folders. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `colonReplacementFormat` _string_ | colonReplacementFormat defines how colons are replaced in filenames. |  | Enum: [delete dash spaceDash spaceDashSpace smart] <br />Optional: \{\} <br /> |


#### ReadarrNotification



ReadarrNotification is a notification (a "Connect" entry) in Readarr.



_Appears in:_

- [ReadarrSpec](#readarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name of the notification. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `implementation` _string_ | implementation is the notification type (e.g., Discord, Slack, Webhook, Email). |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `configContract` _string_ | configContract is the configuration contract name for the implementation.<br />Defaults to the contract the app's schema lists for the implementation. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `tagLabels` _string array_ | tagLabels references tags by label, resolved against the app on each<br />reconciliation. A missing or ambiguous label blocks writes, and an empty<br />list clears the tags. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |
| `fields` _[ConfigField](#configfield) array_ | fields defines the notification's configuration fields (e.g., webhook URL, API token). |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |
| `onGrab` _boolean_ | onGrab fires when a release is grabbed (sent to download client). |  | Optional: \{\} <br /> |
| `onHealthIssue` _boolean_ | onHealthIssue fires when a health check fails. |  | Optional: \{\} <br /> |
| `includeHealthWarnings` _boolean_ | includeHealthWarnings includes health warnings (not just errors) in notifications. |  | Optional: \{\} <br /> |
| `onApplicationUpdate` _boolean_ | onApplicationUpdate fires when the application is updated. |  | Optional: \{\} <br /> |
| `appRef` _[AppRef](#appref)_ | appRef names the Plex resource whose connection is used in place of<br />implementation, configContract and the host, port, useSsl, urlBase and<br />authToken fields. |  | Optional: \{\} <br /> |
| `onReleaseImport` _boolean_ | onReleaseImport fires when a release is imported. |  | Optional: \{\} <br /> |
| `onUpgrade` _boolean_ | onUpgrade fires when an existing file is upgraded. |  | Optional: \{\} <br /> |
| `onRename` _boolean_ | onRename fires when files are renamed. |  | Optional: \{\} <br /> |
| `onAuthorAdded` _boolean_ | onAuthorAdded fires when an author is added. |  | Optional: \{\} <br /> |
| `onAuthorDelete` _boolean_ | onAuthorDelete fires when an author is deleted. |  | Optional: \{\} <br /> |
| `onBookDelete` _boolean_ | onBookDelete fires when a book is deleted. |  | Optional: \{\} <br /> |
| `onBookFileDelete` _boolean_ | onBookFileDelete fires when a book file is deleted. |  | Optional: \{\} <br /> |
| `onBookFileDeleteForUpgrade` _boolean_ | onBookFileDeleteForUpgrade fires when a book file is deleted for an upgrade. |  | Optional: \{\} <br /> |
| `onBookRetag` _boolean_ | onBookRetag fires when book file tags are rewritten. |  | Optional: \{\} <br /> |
| `onDownloadFailure` _boolean_ | onDownloadFailure fires when a download fails. |  | Optional: \{\} <br /> |
| `onImportFailure` _boolean_ | onImportFailure fires when an import fails. |  | Optional: \{\} <br /> |


#### ReadarrRootFolder



ReadarrRootFolder is a root folder in Readarr, with the settings for what is added to
it.



_Appears in:_

- [ReadarrSpec](#readarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `path` _string_ | path is the filesystem path for the root folder inside the container. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `name` _string_ | name labels the root folder. A new folder is named after the last element<br />of path unless this is set. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `defaultQualityProfileName` _string_ | defaultQualityProfileName is the quality profile for authors added to this<br />folder, resolved against the app on each reconciliation after declared<br />quality profiles are applied. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `defaultMetadataProfileName` _string_ | defaultMetadataProfileName is the metadata profile for authors added to<br />this folder, resolved against the app on each reconciliation. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `defaultMonitorOption` _string_ | defaultMonitorOption is what to monitor of an author added to this folder. |  | Enum: [all future missing existing latest first none] <br />Optional: \{\} <br /> |
| `defaultNewItemMonitorOption` _string_ | defaultNewItemMonitorOption is whether books released later are monitored:<br />all, none or new. |  | Enum: [all none new] <br />Optional: \{\} <br /> |
| `defaultTagLabels` _string array_ | defaultTagLabels tags authors added to this folder, by label. An empty list<br />clears the tags. |  | items:MinLength: 1 <br />items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |


#### ReadarrSpec



ReadarrSpec is a Readarr instance's connection and app-wide settings. Indexers
and download clients are resources of their own that refer to it.



_Appears in:_

- [Readarr](#readarr)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `connection` _[AppConnection](#appconnection)_ | connection defines how to connect to the Readarr instance. |  | Required: \{\} <br /> |
| `reconcile` _[ReconcileConfig](#reconcileconfig)_ | reconcile configures reconciliation behavior (e.g., sync interval). |  | Optional: \{\} <br /> |
| `mediaManagement` _[ReadarrMediaManagement](#readarrmediamanagement)_ | mediaManagement configures media management settings. |  | Optional: \{\} <br /> |
| `naming` _[ReadarrNaming](#readarrnaming)_ | naming configures author and book naming formats. |  | Optional: \{\} <br /> |
| `indexerConfig` _[ReadarrIndexerConfig](#readarrindexerconfig)_ | indexerConfig configures global indexer settings. |  | Optional: \{\} <br /> |
| `downloadClientConfig` _[ReadarrDownloadClientConfig](#readarrdownloadclientconfig)_ | downloadClientConfig configures global download client behavior. |  | Optional: \{\} <br /> |
| `ui` _[ReadarrUI](#readarrui)_ | ui configures UI display settings. |  | Optional: \{\} <br /> |
| `metadataProvider` _[ReadarrMetadataProvider](#readarrmetadataprovider)_ | metadataProvider configures the metadata Readarr sends to Calibre and<br />writes into audio files. |  | Optional: \{\} <br /> |
| `development` _[ReadarrDevelopment](#readarrdevelopment)_ | development holds the settings on Readarr's hidden development page. |  | Optional: \{\} <br /> |
| `rootFolders` _[ReadarrRootFolder](#readarrrootfolder) array_ | rootFolders defines book library root folder paths. |  | Optional: \{\} <br /> |
| `remotePathMappings` _[RemotePathMapping](#remotepathmapping) array_ | remotePathMappings translates paths reported by remote download clients.<br />Entries are matched by host and remotePath. Only operator-created entries can be pruned. |  | Optional: \{\} <br /> |
| `qualityProfiles` _[QualityProfile](#qualityprofile) array_ | qualityProfiles defines quality profiles for controlling download quality preferences. |  | MaxItems: 50 <br />Optional: \{\} <br /> |
| `customFormats` _[CustomFormat](#customformat) array_ | customFormats defines custom format scoring rules for release selection. |  | Optional: \{\} <br /> |
| `qualityDefinitions` _[QualityDefinition](#qualitydefinition) array_ | qualityDefinitions sets the size limits of the app's qualities. The app<br />has a fixed set of qualities, so none is created or pruned, and qualities<br />left out keep their limits. |  | Optional: \{\} <br /> |
| `delayProfiles` _[DelayProfile](#delayprofile) array_ | delayProfiles defines delay profiles. The app checks tagged profiles in<br />the order listed, and the default profile, the one without tags, last.<br />Only operator-created profiles can be pruned, so the default never is. |  | MaxItems: 50 <br />Optional: \{\} <br /> |
| `metadataProfiles` _[ReadarrMetadataProfile](#readarrmetadataprofile) array_ | metadataProfiles defines metadata profiles, matched by name: which books<br />Readarr considers for an author. Root folders and import lists can name a<br />profile declared here. |  | Optional: \{\} <br /> |
| `releaseProfiles` _[UnnamedReleaseProfile](#unnamedreleaseprofile) array_ | releaseProfiles defines release profiles: terms a release must or must<br />not contain. The app gives them no name, so each is matched by its terms,<br />indexer and tags. Changing any of those makes a new profile, and prune<br />deletes the old one if the operator created it. |  | MaxItems: 50 <br />Optional: \{\} <br /> |
| `tags` _[Tag](#tag) array_ | tags defines tags for linking resources together. |  | Optional: \{\} <br /> |
| `notifications` _[ReadarrNotification](#readarrnotification) array_ | notifications defines notification/connection configurations. |  | Optional: \{\} <br /> |
| `importLists` _[ReadarrImportList](#readarrimportlist) array_ | importLists defines import list configurations for automatic content addition. |  | Optional: \{\} <br /> |


#### ReadarrStatus



ReadarrStatus defines the observed state of Readarr.

_Validation:_

- MinProperties: 1

_Appears in:_

- [Readarr](#readarr)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | conditions represent the current state of the resource. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | observedGeneration is the most recent generation observed. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `differences` _[Difference](#difference) array_ | differences is the plan from the latest observe pass. When Ready is false,<br />the plan may cover only the sections that were successfully compared. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `differencesTruncated` _boolean_ | differencesTruncated indicates the observe plan exceeded the reporting limit. |  | Optional: \{\} <br /> |
| `lastSyncTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | lastSyncTime is the timestamp of the last successful reconciliation. |  | Optional: \{\} <br /> |
| `managedResources` _[ManagedResource](#managedresource) array_ | managedResources records the items the operator created, keyed by<br />resource type. Prune and deletion only remove items listed here, so<br />items created outside the operator are never deleted. |  | Optional: \{\} <br /> |
| `appUrl` _string_ | appUrl is the address of the app managedResources belongs to, as the<br />last pass reached it. A pass that reaches a different address starts<br />with nothing owned, so prune and deletion never touch another app's<br />items of the same names. |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### ReadarrUI



ReadarrUI configures UI display settings.



_Appears in:_

- [ReadarrSpec](#readarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `firstDayOfWeek` _integer_ | firstDayOfWeek is the first day of the week. 0=Sunday, 1=Monday. |  | Maximum: 1 <br />Minimum: 0 <br />Optional: \{\} <br /> |
| `shortDateFormat` _string_ | shortDateFormat is the short date display format. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `longDateFormat` _string_ | longDateFormat is the long date display format. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `timeFormat` _string_ | timeFormat is the time display format. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `showRelativeDates` _boolean_ | showRelativeDates shows relative dates (today, yesterday). |  | Optional: \{\} <br /> |
| `theme` _string_ | theme is the UI theme. |  | Enum: [auto dark light] <br />Optional: \{\} <br /> |
| `enableColorImpairedMode` _boolean_ | enableColorImpairedMode enables color-impaired accessibility mode. |  | Optional: \{\} <br /> |
| `uiLanguage` _integer_ | uiLanguage is the UI language ID. 1=English. |  | Optional: \{\} <br /> |


#### ReconcileConfig



ReconcileConfig holds the reconcile settings every resource shares.



_Appears in:_

- [AutobrrSpec](#autobrrspec)
- [BazarrSpec](#bazarrspec)
- [FlareSolverrSpec](#flaresolverrspec)
- [JellyfinSpec](#jellyfinspec)
- [LidarrSpec](#lidarrspec)
- [MaintainerrSpec](#maintainerrspec)
- [PlexSpec](#plexspec)
- [ProwlarrSpec](#prowlarrspec)
- [QBittorrentSpec](#qbittorrentspec)
- [RadarrSpec](#radarrspec)
- [ReadarrSpec](#readarrspec)
- [SabnzbdSpec](#sabnzbdspec)
- [SeerrSpec](#seerrspec)
- [SonarrSpec](#sonarrspec)
- [TdarrSpec](#tdarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `intervalSeconds` _integer_ | intervalSeconds is how often the operator reconciles, in seconds.<br />Defaults to 300, and is at least 30. |  | Minimum: 30 <br />Optional: \{\} <br /> |
| `prune` _boolean_ | prune deletes the items the operator created in the app, as<br />status.managedResources records them, once they leave the spec. Items it<br />didn't create are never deleted, and a kind of item with none declared is<br />left alone. Settings and some kinds of item, such as root folders and<br />tags, are never pruned. Jellyfin and Plex don't support prune, and the API<br />server rejects it there.<br />Default: false. |  | Optional: \{\} <br /> |
| `driftPolicy` _string_ | driftPolicy is whether the operator corrects drift or only reports it.<br />"Enforce" writes the spec over whatever differs in the app. "Observe"<br />leaves the app untouched and reports each difference, so drift can be<br />measured before the operator is trusted to write.<br />The lowercase spellings from before 0.12 are still accepted.<br />Default: Enforce. |  | Enum: [Enforce Observe enforce observe] <br />Optional: \{\} <br /> |
| `deletionPolicy` _string_ | deletionPolicy is what happens to the items the operator created in the<br />app when this resource is deleted. "Orphan" leaves them in place, and<br />"Delete" deletes them. The lowercase spellings from before 0.12 are still<br />accepted.<br />Default: Orphan. |  | Enum: [Orphan Delete orphan delete] <br />Optional: \{\} <br /> |


#### ReleaseProfile



ReleaseProfile defines a release profile in Sonarr or Radarr: terms a
release must or must not contain.



_Appears in:_

- [RadarrSpec](#radarrspec)
- [SonarrSpec](#sonarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name identifies the profile. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `enabled` _boolean_ | enabled turns the profile on. A new profile is enabled unless this is<br />false. |  | Optional: \{\} <br /> |
| `required` _string array_ | required are terms a release must contain at least one of. A term between<br />slashes is a regular expression. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |
| `ignored` _string array_ | ignored are terms a release must not contain. A term between slashes is a<br />regular expression. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |
| `indexerName` _string_ | indexerName limits the profile to releases from one indexer, resolved by<br />name against the app on each reconciliation. An empty string applies it to<br />every indexer, as a new profile does. |  | Optional: \{\} <br /> |
| `tagLabels` _string array_ | tagLabels references tags by label, resolved against the app on each<br />reconciliation; the profile applies to series or movies with any of them.<br />A missing or ambiguous label blocks writes, and an empty list clears the<br />tags. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |


#### RemotePathMapping



RemotePathMapping translates a download client's path into a path visible to the app.
Identity is the pair (host, remotePath); localPath can be updated in place.



_Appears in:_

- [LidarrSpec](#lidarrspec)
- [RadarrSpec](#radarrspec)
- [ReadarrSpec](#readarrspec)
- [SonarrSpec](#sonarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `host` _string_ | host must match the download client's configured hostname. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `remotePath` _string_ | remotePath is the directory reported by the download client. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `localPath` _string_ | localPath is the existing directory as seen by the app. |  | MinLength: 1 <br />Required: \{\} <br /> |


#### RootFolder



RootFolder is a root folder, which Lidarr and Readarr add settings to.



_Appears in:_

- [LidarrRootFolder](#lidarrrootfolder)
- [RadarrSpec](#radarrspec)
- [ReadarrRootFolder](#readarrrootfolder)
- [SonarrSpec](#sonarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `path` _string_ | path is the filesystem path for the root folder inside the container. |  | MinLength: 1 <br />Required: \{\} <br /> |


#### Sabnzbd



Sabnzbd configures a Sabnzbd instance the operator connects to.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `arrchitect.dev/v1alpha1` | | |
| `kind` _string_ | `Sabnzbd` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[SabnzbdSpec](#sabnzbdspec)_ | spec is the desired state of the Sabnzbd. |  | Required: \{\} <br /> |
| `status` _[SabnzbdStatus](#sabnzbdstatus)_ | status is the observed state of the Sabnzbd. |  | MinProperties: 1 <br />Optional: \{\} <br /> |


#### SabnzbdApprise



SabnzbdApprise configures SABnzbd's Apprise notifications.



_Appears in:_

- [SabnzbdSpec](#sabnzbdspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enable` _boolean_ | enable turns Apprise notifications on. |  | Optional: \{\} <br /> |
| `urlsSecretRef` _[SecretKeyRef](#secretkeyref)_ | urlsSecretRef references a Secret containing the Apprise URLs to notify,<br />separated by commas, such as discord://webhook_id/webhook_token. |  | Optional: \{\} <br /> |
| `categories` _string array_ | categories limits notifications to jobs in these categories; * is every<br />category. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |
| `events` _string array_ | events are the events to notify about. Those listed are turned on and the<br />rest off. |  | items:Enum: [startup download pauseResume pp complete failed diskFull quota newLogin warning error queueDone other] <br />Optional: \{\} <br /> |


#### SabnzbdCategory



SabnzbdCategory defines a download category.



_Appears in:_

- [SabnzbdSpec](#sabnzbdspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the category name. SABnzbd keeps it in lowercase. |  | MaxLength: 255 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `dir` _string_ | dir is the subdirectory for this category (relative to complete dir). An<br />empty string means the Default category's. |  | Optional: \{\} <br /> |
| `script` _string_ | script is the post-processing script for this category. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `priority` _string_ | priority is the download priority. default uses SABnzbd's default<br />category's priority. |  | Enum: [default paused low normal high force] <br />Optional: \{\} <br /> |
| `postProcessing` _string_ | postProcessing is how far SABnzbd processes the category's jobs: download<br />only, repair, unpack, or unpack and delete the archives. |  | Enum: [download repair unpack delete] <br />Optional: \{\} <br /> |


#### SabnzbdFolders



SabnzbdFolders configures folder paths.



_Appears in:_

- [SabnzbdSpec](#sabnzbdspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `completeDir` _string_ | completeDir is the path for completed downloads. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `downloadDir` _string_ | downloadDir is the temporary download folder, for incomplete downloads. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `nzbBackupDir` _string_ | nzbBackupDir is the path for NZB backups. An empty string keeps none. |  | Optional: \{\} <br /> |
| `scriptDir` _string_ | scriptDir is the path for scripts. An empty string means none. |  | Optional: \{\} <br /> |


#### SabnzbdGeneral



SabnzbdGeneral configures general SABnzbd settings.



_Appears in:_

- [SabnzbdSpec](#sabnzbdspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `bandwidthMax` _string_ | bandwidthMax is the maximum line speed, such as 100M. An empty string or 0<br />means unlimited. |  | Optional: \{\} <br /> |
| `pauseOnPostProcessing` _boolean_ | pauseOnPostProcessing pauses downloading during post-processing. |  | Optional: \{\} <br /> |
| `autoSort` _boolean_ | autoSort sorts the queue by age whenever an NZB is added. |  | Optional: \{\} <br /> |
| `preCheck` _boolean_ | preCheck enables NZB pre-check for completion. |  | Optional: \{\} <br /> |
| `topOnly` _boolean_ | topOnly fetches articles only for the job at the top of the queue. |  | Optional: \{\} <br /> |
| `failHopelessJobs` _boolean_ | failHopelessJobs fails a job as soon as it can't be completed. |  | Optional: \{\} <br /> |
| `encryptedRarAction` _string_ | encryptedRarAction is what SABnzbd does with a job containing an encrypted RAR. |  | Enum: [off pause fail] <br />Optional: \{\} <br /> |
| `unwantedExtensions` _string array_ | unwantedExtensions lists file extensions, without the dot, that<br />unwantedExtensionsAction applies to. |  | Optional: \{\} <br /> |
| `unwantedExtensionsMode` _string_ | unwantedExtensionsMode decides whether unwantedExtensions lists the<br />extensions to act on or the only ones allowed. |  | Enum: [blocklist allowlist] <br />Optional: \{\} <br /> |
| `unwantedExtensionsAction` _string_ | unwantedExtensionsAction is what SABnzbd does with a job containing an<br />unwanted extension. |  | Enum: [off pause fail] <br />Optional: \{\} <br /> |
| `directUnpack` _boolean_ | directUnpack unpacks a job while it's still downloading. |  | Optional: \{\} <br /> |
| `enableAllPar` _boolean_ | enableAllPar downloads every par2 file, not only those a repair needs. |  | Optional: \{\} <br /> |
| `sfvCheck` _boolean_ | sfvCheck verifies jobs without par2 files against their SFV files. |  | Optional: \{\} <br /> |
| `safePostProcessing` _boolean_ | safePostProcessing post-processes only jobs that passed verification. |  | Optional: \{\} <br /> |
| `enableRecursive` _boolean_ | enableRecursive unpacks archives found inside archives. |  | Optional: \{\} <br /> |
| `flatUnpack` _boolean_ | flatUnpack ignores the folders inside archives when unpacking. |  | Optional: \{\} <br /> |
| `ignoreSamples` _boolean_ | ignoreSamples skips sample files. |  | Optional: \{\} <br /> |
| `deobfuscateFinalFilenames` _boolean_ | deobfuscateFinalFilenames renames obfuscated files after the job. |  | Optional: \{\} <br /> |
| `scriptCanFail` _boolean_ | scriptCanFail lets a job's post-processing script fail without failing the job. |  | Optional: \{\} <br /> |
| `cleanupList` _string array_ | cleanupList lists file extensions, without the dot, to delete after a job. |  | Optional: \{\} <br /> |
| `historyRetention` _string_ | historyRetention decides how long jobs stay in the history. |  | Enum: [all number-archive number-delete days-archive days-delete all-archive all-delete] <br />Optional: \{\} <br /> |
| `historyRetentionNumber` _integer_ | historyRetentionNumber is the number of jobs or days historyRetention keeps. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `permissions` _string_ | permissions are the octal permissions set on completed downloads, such as<br />775. An empty string leaves them as the system sets them. |  | Pattern: `^([0-7]\{3,4\})?$` <br />Optional: \{\} <br /> |
| `downloadFree` _string_ | downloadFree is the free space the incomplete folder needs to keep<br />downloading, such as 500M. An empty string or 0 sets no minimum. |  | Optional: \{\} <br /> |
| `completeFree` _string_ | completeFree is the free space the complete folder needs to keep<br />downloading, such as 10G. An empty string or 0 sets no minimum. |  | Optional: \{\} <br /> |
| `cacheLimit` _string_ | cacheLimit is the memory used to cache articles, such as 1G. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `propagationDelay` _integer_ | propagationDelay holds back jobs posted less than this many minutes ago. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `hostWhitelist` _string array_ | hostWhitelist lists the host names SABnzbd answers on besides IP<br />addresses, localhost and names ending in .local, which cover<br />*.svc.cluster.local. It replaces SABnzbd's list, so it must include the<br />host in connection.url unless that is one of those. |  | Optional: \{\} <br /> |
| `duplicateDetection` _string_ | duplicateDetection is what SABnzbd does with a job whose name or NZB<br />matches one it has downloaded before. |  | Enum: [off discard pause fail tag] <br />Optional: \{\} <br /> |
| `smartDuplicateDetection` _string_ | smartDuplicateDetection is what SABnzbd does with a job its file name<br />analysis finds is a duplicate, such as the same episode in another release. |  | Enum: [off discard pause fail tag] <br />Optional: \{\} <br /> |
| `allowProperReleases` _boolean_ | allowProperReleases lets a PROPER, REAL or REPACK release past smart<br />duplicate detection. |  | Optional: \{\} <br /> |
| `preQueueScript` _string_ | preQueueScript is the script, in folders.scriptDir, that runs before an<br />NZB enters the queue. None runs no script. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `endQueueScript` _string_ | endQueueScript is the script, in folders.scriptDir, that runs when<br />the queue finishes downloading. None runs no script. |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### SabnzbdLogin



SabnzbdLogin is SABnzbd's web interface login. Empty values in the Secret
turn the login off.



_Appears in:_

- [SabnzbdSpec](#sabnzbdspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `usernameSecretRef` _[SecretKeyRef](#secretkeyref)_ | usernameSecretRef references a Secret containing the username. |  | Required: \{\} <br /> |
| `passwordSecretRef` _[SecretKeyRef](#secretkeyref)_ | passwordSecretRef references a Secret containing the password. |  | Required: \{\} <br /> |


#### SabnzbdQuota



SabnzbdQuota limits how much SABnzbd downloads in a period.

_Validation:_

- MinProperties: 1

_Appears in:_

- [SabnzbdSpec](#sabnzbdspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enable` _boolean_ | enable turns the quota on. It is on unless this is false. |  | Optional: \{\} <br /> |
| `size` _string_ | size is how much SABnzbd downloads in a period before it pauses, such as 500G. |  | MaxLength: 20 <br />MinLength: 1 <br />Pattern: `^[0-9]+(\.[0-9]+)?[KMGTPkmgtp]?$` <br />Optional: \{\} <br /> |
| `period` _string_ | period is how often the quota resets. manual resets it only by hand. |  | Enum: [day week month manual] <br />Optional: \{\} <br /> |
| `resetDay` _integer_ | resetDay is the day the quota resets: 1 (Monday) to 7 for a weekly quota,<br />or the day of the month for a monthly one. Without it the quota resets on<br />day 1. |  | Maximum: 31 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `resetTime` _string_ | resetTime is the time of day the quota resets, as hh:mm. Without it the<br />quota resets at midnight. |  | MaxLength: 5 <br />MinLength: 4 <br />Pattern: `^([01]?[0-9]\|2[0-3]):[0-5][0-9]$` <br />Optional: \{\} <br /> |
| `resume` _boolean_ | resume resumes downloading when the quota resets. |  | Optional: \{\} <br /> |


#### SabnzbdServer



SabnzbdServer defines a Usenet server connection.



_Appears in:_

- [SabnzbdSpec](#sabnzbdspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name of the server. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `host` _string_ | host is the hostname of the Usenet server. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `port` _integer_ | port is the port number. |  | Maximum: 65535 <br />Minimum: 1 <br />Required: \{\} <br /> |
| `ssl` _boolean_ | ssl enables SSL/TLS connection. |  | Optional: \{\} <br /> |
| `usernameSecretRef` _[SecretKeyRef](#secretkeyref)_ | usernameSecretRef references a Secret containing the username. |  | Optional: \{\} <br /> |
| `passwordSecretRef` _[SecretKeyRef](#secretkeyref)_ | passwordSecretRef references a Secret containing the password. |  | Optional: \{\} <br /> |
| `connections` _integer_ | connections is the number of simultaneous connections. |  | Maximum: 500 <br />Minimum: 0 <br />Optional: \{\} <br /> |
| `priority` _integer_ | priority is the server priority. 0 = highest. |  | Maximum: 99 <br />Minimum: 0 <br />Optional: \{\} <br /> |
| `retention` _integer_ | retention is the server retention in days. 0 = unlimited. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `enable` _boolean_ | enable controls whether this server is active. A new server is enabled<br />unless this is false. |  | Optional: \{\} <br /> |
| `sslVerify` _string_ | sslVerify is how strictly the server's certificate is checked when ssl is on. |  | Enum: [strict medium minimal disabled] <br />Optional: \{\} <br /> |
| `optional` _boolean_ | optional lets SABnzbd stop using the server for a while when it fails. |  | Optional: \{\} <br /> |
| `required` _boolean_ | required makes SABnzbd wait for the server when it fails instead of<br />skipping it. |  | Optional: \{\} <br /> |
| `timeout` _integer_ | timeout is how many seconds SABnzbd waits for the server to answer. |  | Maximum: 240 <br />Minimum: 20 <br />Optional: \{\} <br /> |
| `sslCiphers` _string_ | sslCiphers is the OpenSSL cipher list for the server's TLS connection,<br />such as AES128; a weaker cipher can be faster on a slow CPU. An empty<br />string means the default list. |  | Optional: \{\} <br /> |


#### SabnzbdSpec



SabnzbdSpec defines the desired state of Sabnzbd.



_Appears in:_

- [Sabnzbd](#sabnzbd)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `connection` _[AppConnection](#appconnection)_ | connection defines how to connect to the SABnzbd instance. |  | Required: \{\} <br /> |
| `reconcile` _[ReconcileConfig](#reconcileconfig)_ | reconcile configures reconciliation behavior (e.g., sync interval). |  | Optional: \{\} <br /> |
| `general` _[SabnzbdGeneral](#sabnzbdgeneral)_ | general configures general SABnzbd settings. |  | Optional: \{\} <br /> |
| `servers` _[SabnzbdServer](#sabnzbdserver) array_ | servers defines Usenet server connections. |  | Optional: \{\} <br /> |
| `categories` _[SabnzbdCategory](#sabnzbdcategory) array_ | categories defines download categories. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `folders` _[SabnzbdFolders](#sabnzbdfolders)_ | folders configures folder paths. |  | Optional: \{\} <br /> |
| `apprise` _[SabnzbdApprise](#sabnzbdapprise)_ | apprise sends SABnzbd's notifications through Apprise, to services such<br />as Discord or Telegram. |  | Optional: \{\} <br /> |
| `login` _[SabnzbdLogin](#sabnzbdlogin)_ | login is the username and password SABnzbd's web interface asks for.<br />The operator connects with the API key, so the login doesn't affect it. |  | Optional: \{\} <br /> |
| `quota` _[SabnzbdQuota](#sabnzbdquota)_ | quota limits how much SABnzbd downloads in a period; it pauses when the<br />quota is used up. |  | MinProperties: 1 <br />Optional: \{\} <br /> |


#### SabnzbdStatus



SabnzbdStatus defines the observed state of Sabnzbd.

_Validation:_

- MinProperties: 1

_Appears in:_

- [Sabnzbd](#sabnzbd)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | conditions represent the current state of the resource. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | observedGeneration is the most recent generation observed. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `differences` _[Difference](#difference) array_ | differences is the plan from the latest observe pass. When Ready is false,<br />the plan may cover only the sections that were successfully compared. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `differencesTruncated` _boolean_ | differencesTruncated indicates the observe plan exceeded the reporting limit. |  | Optional: \{\} <br /> |
| `lastSyncTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | lastSyncTime is the timestamp of the last successful reconciliation. |  | Optional: \{\} <br /> |
| `managedResources` _[ManagedResource](#managedresource) array_ | managedResources records the items the operator created, keyed by<br />resource type. Prune and deletion only remove items listed here, so<br />items created outside the operator are never deleted. |  | Optional: \{\} <br /> |
| `appUrl` _string_ | appUrl is the address of the app managedResources belongs to, as the<br />last pass reached it. A pass that reaches a different address starts<br />with nothing owned, so prune and deletion never touch another app's<br />items of the same names. |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### SecretKeyRef



SecretKeyRef references a key within a Kubernetes Secret.



_Appears in:_

- [AppConnection](#appconnection)
- [AutobrrDownloadClient](#autobrrdownloadclient)
- [AutobrrFeed](#autobrrfeed)
- [AutobrrFilterAction](#autobrrfilteraction)
- [AutobrrHTTPAuth](#autobrrhttpauth)
- [AutobrrIRCChannel](#autobrrircchannel)
- [AutobrrIRCNetwork](#autobrrircnetwork)
- [AutobrrProxy](#autobrrproxy)
- [AutobrrTitleList](#autobrrtitlelist)
- [BazarrAppConnection](#bazarrappconnection)
- [BazarrJellyfin](#bazarrjellyfin)
- [BazarrNotification](#bazarrnotification)
- [DownloadClient](#downloadclient)
- [JellyfinAdminUser](#jellyfinadminuser)
- [JellyfinConnection](#jellyfinconnection)
- [LidarrDownloadClientSpec](#lidarrdownloadclientspec)
- [MaintainerrArrServer](#maintainerrarrserver)
- [MaintainerrJellyfin](#maintainerrjellyfin)
- [MaintainerrPlex](#maintainerrplex)
- [MaintainerrSeerrConnection](#maintainerrseerrconnection)
- [MaintainerrServiceConnection](#maintainerrserviceconnection)
- [PlexConnection](#plexconnection)
- [ProwlarrApplication](#prowlarrapplication)
- [ProwlarrDownloadClient](#prowlarrdownloadclient)
- [ProwlarrProxy](#prowlarrproxy)
- [QBittorrentConnection](#qbittorrentconnection)
- [QBittorrentPreferences](#qbittorrentpreferences)
- [RadarrDownloadClientSpec](#radarrdownloadclientspec)
- [ReadarrDownloadClientSpec](#readarrdownloadclientspec)
- [SabnzbdApprise](#sabnzbdapprise)
- [SabnzbdLogin](#sabnzbdlogin)
- [SabnzbdServer](#sabnzbdserver)
- [SeerrConnection](#seerrconnection)
- [SeerrJellyfinAuth](#seerrjellyfinauth)
- [SeerrPlexAuth](#seerrplexauth)
- [SeerrServiceConnection](#seerrserviceconnection)
- [SonarrDownloadClientSpec](#sonarrdownloadclientspec)
- [TLSConfig](#tlsconfig)
- [TdarrSettings](#tdarrsettings)
- [ValueSource](#valuesource)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the name of the Secret. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `key` _string_ | key is the key within the Secret. |  | MinLength: 1 <br />Required: \{\} <br /> |


#### Seerr



Seerr configures a Seerr instance the operator connects to.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `arrchitect.dev/v1alpha1` | | |
| `kind` _string_ | `Seerr` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[SeerrSpec](#seerrspec)_ | spec is the desired state of the Seerr. |  | Required: \{\} <br /> |
| `status` _[SeerrStatus](#seerrstatus)_ | status is the observed state of the Seerr. |  | MinProperties: 1 <br />Optional: \{\} <br /> |


#### SeerrConnection



SeerrConnection defines how the operator connects to Seerr.



_Appears in:_

- [SeerrSpec](#seerrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `url` _string_ | url is the base URL of the Seerr instance (e.g., http://seerr.media.svc.cluster.local:5055). |  | MinLength: 1 <br />Pattern: `^https?://` <br />Required: \{\} <br /> |
| `apiKeySecretRef` _[SecretKeyRef](#secretkeyref)_ | apiKeySecretRef references a Secret containing Seerr's API key. When set,<br />it is used instead of logging in through the media server. |  | Optional: \{\} <br /> |
| `tls` _[TLSConfig](#tlsconfig)_ | tls configures TLS settings for the connection.<br />Only needed when Seerr uses HTTPS with self-signed or private CA certificates. |  | Optional: \{\} <br /> |


#### SeerrDefaultQuotas



SeerrDefaultQuotas sets the request quotas users get unless they have their own.



_Appears in:_

- [SeerrMain](#seerrmain)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `movie` _[SeerrQuota](#seerrquota)_ | movie limits movie requests. |  | Optional: \{\} <br /> |
| `tv` _[SeerrQuota](#seerrquota)_ | tv limits series requests, counted in seasons. |  | Optional: \{\} <br /> |


#### SeerrJellyfinAuth



SeerrJellyfinAuth defines the Jellyfin authentication configuration for Seerr.

_Validation:_

- MinProperties: 1

_Appears in:_

- [SeerrSpec](#seerrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `appRef` _[AppRef](#appref)_ | appRef names the Jellyfin resource whose connection URL and admin user are<br />used in place of host, port, useSsl, urlBase, usernameSecretRef and<br />passwordSecretRef. |  | Optional: \{\} <br /> |
| `host` _string_ | host is the hostname or IP of the Jellyfin server. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `port` _integer_ | port is the Jellyfin server port. |  | Maximum: 65535 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `useSsl` _boolean_ | useSsl enables SSL for the Jellyfin connection. |  | Optional: \{\} <br /> |
| `urlBase` _string_ | urlBase is the subpath Jellyfin is served under, if any. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `usernameSecretRef` _[SecretKeyRef](#secretkeyref)_ | usernameSecretRef references a Secret containing the Jellyfin username. |  | Optional: \{\} <br /> |
| `passwordSecretRef` _[SecretKeyRef](#secretkeyref)_ | passwordSecretRef references a Secret containing the Jellyfin password. |  | Optional: \{\} <br /> |


#### SeerrJobSchedule



SeerrJobSchedule sets when Seerr runs one of its jobs.



_Appears in:_

- [SeerrSpec](#seerrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | id is the job. Seerr runs the plex- jobs only with Plex, and the<br />jellyfin- jobs only with Jellyfin or Emby. |  | Enum: [plex-recently-added-scan plex-full-scan plex-watchlist-sync plex-refresh-token radarr-scan sonarr-scan download-sync download-sync-reset jellyfin-recently-added-scan jellyfin-full-scan image-cache-cleanup availability-sync process-blocklisted-tags] <br />Required: \{\} <br /> |
| `schedule` _string_ | schedule is a cron expression with a leading seconds field, such as<br />"0 */5 * * * *" for every five minutes. |  | MinLength: 1 <br />Required: \{\} <br /> |


#### SeerrMain



SeerrMain configures general Seerr application settings.



_Appears in:_

- [SeerrSpec](#seerrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `applicationTitle` _string_ | applicationTitle is the application display title. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `applicationUrl` _string_ | applicationUrl is the external URL for the application. An empty string<br />means none. |  | Pattern: `^$\|^https?://` <br />Optional: \{\} <br /> |
| `hideAvailable` _boolean_ | hideAvailable hides already-available media from discovery. |  | Optional: \{\} <br /> |
| `localLogin` _boolean_ | localLogin enables local user login. |  | Optional: \{\} <br /> |
| `mediaServerLogin` _boolean_ | mediaServerLogin enables login via the media server (Jellyfin or Plex).<br />The operator signs in the same way, so false needs<br />connection.apiKeySecretRef. |  | Optional: \{\} <br /> |
| `defaultPermissions` _integer_ | defaultPermissions is the default permission bitmask for new users. |  | Optional: \{\} <br /> |
| `partialRequestsEnabled` _boolean_ | partialRequestsEnabled enables partial season/episode requests. |  | Optional: \{\} <br /> |
| `locale` _string_ | locale is the application locale (e.g., "en"). |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `newMediaServerLogin` _boolean_ | newMediaServerLogin lets media server users sign in before they're<br />imported, creating their Seerr user. |  | Optional: \{\} <br /> |
| `defaultQuotas` _[SeerrDefaultQuotas](#seerrdefaultquotas)_ | defaultQuotas limits how much users without a quota of their own can<br />request. |  | Optional: \{\} <br /> |
| `hideRequested` _boolean_ | hideRequested hides requested media from discovery. |  | Optional: \{\} <br /> |
| `hideBlocklisted` _boolean_ | hideBlocklisted hides blocklisted media from discovery for users who<br />manage the blocklist. |  | Optional: \{\} <br /> |
| `enableSpecialEpisodes` _boolean_ | enableSpecialEpisodes lets users request a series' specials. |  | Optional: \{\} <br /> |
| `cacheImages` _boolean_ | cacheImages caches images from TMDB and other sources, which takes a lot<br />of disk space. |  | Optional: \{\} <br /> |
| `versionCheck` _boolean_ | versionCheck checks GitHub for new Seerr releases. |  | Optional: \{\} <br /> |
| `youtubeUrl` _string_ | youtubeUrl is the base URL trailers play from, for a self-hosted<br />YouTube frontend. An empty string means YouTube. |  | Pattern: `^$\|^https?://` <br />Optional: \{\} <br /> |
| `discoverRegion` _string_ | discoverRegion limits discovery to what's released in this ISO 3166-1<br />region, such as US. An empty string means every region. |  | MaxLength: 2 <br />Pattern: `^([A-Z]\{2\})?$` <br />Optional: \{\} <br /> |
| `streamingRegion` _string_ | streamingRegion is the ISO 3166-1 region whose streaming services Seerr<br />shows. An empty string means Seerr's default. |  | MaxLength: 2 <br />Pattern: `^([A-Z]\{2\})?$` <br />Optional: \{\} <br /> |
| `originalLanguages` _string array_ | originalLanguages limits discovery to media originally in these ISO<br />639-1 languages, such as en. An empty list means every language. |  | items:Pattern: `^[a-z]\{2\}$` <br />Optional: \{\} <br /> |
| `blocklistedTags` _integer array_ | blocklistedTags are TMDB keyword IDs whose media Seerr's Process<br />Blocklisted Tags job adds to the blocklist. The job drops an ID TMDB<br />doesn't know, and the operator puts it back. An empty list means none. |  | items:Minimum: 1 <br />Optional: \{\} <br /> |
| `blocklistedTagsLimit` _integer_ | blocklistedTagsLimit is how many pages of results the job blocklists<br />per tag and sort order. A new Seerr takes 50. |  | Maximum: 250 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `blocklistRegion` _string_ | blocklistRegion is the ISO 3166-1 region the job searches, apart from<br />discoverRegion. An empty string means every region. |  | MaxLength: 2 <br />Pattern: `^([A-Z]\{2\})?$` <br />Optional: \{\} <br /> |
| `blocklistLanguages` _string array_ | blocklistLanguages limits the job to media originally in these ISO<br />639-1 languages, apart from originalLanguages. An empty list means every<br />language. |  | items:Pattern: `^[a-z]\{2\}$` <br />Optional: \{\} <br /> |


#### SeerrMetadataProviders



SeerrMetadataProviders chooses Seerr's metadata providers.



_Appears in:_

- [SeerrSpec](#seerrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `tv` _string_ | tv is the provider for series: tmdb or tvdb. |  | Enum: [tmdb tvdb] <br />Optional: \{\} <br /> |
| `anime` _string_ | anime is the provider for anime series: tmdb or tvdb. |  | Enum: [tmdb tvdb] <br />Optional: \{\} <br /> |


#### SeerrNetwork



SeerrNetwork configures Seerr's network settings. CSRF protection is left
out: Seerr then blocks API writes from other applications, the operator's
included, and requires HTTPS.



_Appears in:_

- [SeerrSpec](#seerrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `trustProxy` _boolean_ | trustProxy has Seerr take client addresses from the proxy in front of it,<br />such as an ingress controller. Seerr applies it when it restarts. |  | Optional: \{\} <br /> |


#### SeerrNotificationAgent



SeerrNotificationAgent configures a single notification agent in Seerr.



_Appears in:_

- [SeerrSpec](#seerrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `agent` _string_ | agent is the notification agent type.<br />Supported values: discord, slack, telegram, pushover, email, webhook,<br />gotify, ntfy, pushbullet, webpush. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `enabled` _boolean_ | enabled enables this notification agent. |  | Optional: \{\} <br /> |
| `types` _string array_ | types are the events that send a notification. An empty list sends none. |  | items:Enum: [mediaPending mediaApproved mediaAutoApproved mediaAutoRequested mediaAvailable mediaFailed mediaDeclined issueCreated issueComment issueResolved issueReopened] <br />Optional: \{\} <br /> |
| `options` _[ConfigField](#configfield) array_ | options are the agent's settings, such as botUsername or chatId, each a<br />value or read from a Secret, such as webhookUrl or botAPI. Values keep<br />their type, so enableMentions: false is off. |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |


#### SeerrPlexAuth



SeerrPlexAuth defines Plex authentication for Seerr setup.

_Validation:_

- MinProperties: 1

_Appears in:_

- [SeerrSpec](#seerrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `appRef` _[AppRef](#appref)_ | appRef names the Plex resource whose connection URL and token are used in<br />place of host, port, useSsl and tokenSecretRef. |  | Optional: \{\} <br /> |
| `host` _string_ | host is the hostname or IP of the Plex server. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `port` _integer_ | port is the Plex server port. Defaults to 32400. |  | Maximum: 65535 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `useSsl` _boolean_ | useSsl enables SSL for the Plex connection. |  | Optional: \{\} <br /> |
| `tokenSecretRef` _[SecretKeyRef](#secretkeyref)_ | tokenSecretRef references a Secret containing a Plex token. |  | Optional: \{\} <br /> |


#### SeerrQuota



SeerrQuota limits requests over a rolling window.



_Appears in:_

- [SeerrDefaultQuotas](#seerrdefaultquotas)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `limit` _integer_ | limit is how many requests count before the user is stopped. 0 is<br />unlimited. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `days` _integer_ | days is the window, in days, that requests count toward limit. 0 counts<br />every request ever made. |  | Minimum: 0 <br />Optional: \{\} <br /> |


#### SeerrServiceConnection



SeerrServiceConnection defines a connection to a Sonarr or Radarr instance.



_Appears in:_

- [SeerrSpec](#seerrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name for this service connection. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `appRef` _[AppRef](#appref)_ | appRef names the server's resource, a Sonarr in sonarr or a Radarr in<br />radarr, whose connection is used in place of host, port, useSsl,<br />baseUrl and apiKeySecretRef. |  | Optional: \{\} <br /> |
| `host` _string_ | host is the hostname or IP of the server. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `port` _integer_ | port is the service port. |  | Maximum: 65535 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `apiKeySecretRef` _[SecretKeyRef](#secretkeyref)_ | apiKeySecretRef references a Secret containing the service API key. |  | Optional: \{\} <br /> |
| `useSsl` _boolean_ | useSsl enables SSL for the service connection. |  | Optional: \{\} <br /> |
| `baseUrl` _string_ | baseUrl is the URL base path for the service, such as /sonarr. An empty<br />string means none. |  | Optional: \{\} <br /> |
| `activeProfileName` _string_ | activeProfileName is the quality profile's name, resolved against the<br />server on each reconciliation. A missing or ambiguous name blocks writes. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `activeDirectory` _string_ | activeDirectory is the root folder path for media. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `is4k` _boolean_ | is4k indicates this is a 4K instance. |  | Optional: \{\} <br /> |
| `isDefault` _boolean_ | isDefault indicates this is the default service for its type. Seerr keeps<br />one default server, and one default 4K server. |  | Optional: \{\} <br /> |
| `seriesType` _string_ | seriesType is the series type for Sonarr (e.g., "standard", "anime").<br />Only applicable when used with Sonarr. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `minimumAvailability` _string_ | minimumAvailability is the minimum availability for Radarr.<br />Only applicable when used with Radarr. |  | Enum: [announced inCinemas released] <br />Optional: \{\} <br /> |
| `enableSeasonFolders` _boolean_ | enableSeasonFolders enables season folder organization in Sonarr.<br />Only applicable when used with Sonarr. |  | Optional: \{\} <br /> |
| `externalUrl` _string_ | externalUrl is the address users open the server at, for links in Seerr. An<br />empty string means the address Seerr uses. |  | Pattern: `^$\|^https?://` <br />Optional: \{\} <br /> |
| `syncEnabled` _boolean_ | syncEnabled scans the server for media and request status. |  | Optional: \{\} <br /> |
| `preventSearch` _boolean_ | preventSearch stops the server from searching as soon as a request is approved. |  | Optional: \{\} <br /> |
| `tagRequests` _boolean_ | tagRequests tags each request with the requesting user. |  | Optional: \{\} <br /> |
| `activeAnimeProfileName` _string_ | activeAnimeProfileName is the quality profile for anime, resolved against<br />the server on each reconciliation. An empty string means<br />activeProfileName's. Only applicable when used with Sonarr. |  | Optional: \{\} <br /> |
| `activeAnimeDirectory` _string_ | activeAnimeDirectory is the root folder for anime. An empty string means<br />activeDirectory. Only applicable when used with Sonarr. |  | Optional: \{\} <br /> |
| `animeSeriesType` _string_ | animeSeriesType is the series type for anime. Only applicable when used<br />with Sonarr. |  | Enum: [standard daily anime] <br />Optional: \{\} <br /> |
| `monitorNewItems` _string_ | monitorNewItems decides whether seasons added to a series later are<br />monitored. Only applicable when used with Sonarr. |  | Enum: [all none] <br />Optional: \{\} <br /> |


#### SeerrSpec



SeerrSpec defines the desired state of Seerr.



_Appears in:_

- [Seerr](#seerr)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `connection` _[SeerrConnection](#seerrconnection)_ | connection defines how to connect to the Seerr instance. |  | Required: \{\} <br /> |
| `reconcile` _[ReconcileConfig](#reconcileconfig)_ | reconcile configures reconciliation behavior (e.g., sync interval). |  | Optional: \{\} <br /> |
| `jellyfinAuth` _[SeerrJellyfinAuth](#seerrjellyfinauth)_ | jellyfinAuth defines Jellyfin authentication settings.<br />Set this for Jellyfin-based Seerr instances. Mutually exclusive with plexAuth. |  | MinProperties: 1 <br />Optional: \{\} <br /> |
| `plexAuth` _[SeerrPlexAuth](#seerrplexauth)_ | plexAuth defines Plex authentication settings.<br />Set this for Plex-based Seerr instances. Mutually exclusive with jellyfinAuth. |  | MinProperties: 1 <br />Optional: \{\} <br /> |
| `libraryNames` _string array_ | libraryNames names the media server's libraries Seerr shows and takes<br />requests for. Those are enabled and the rest disabled, on every pass.<br />Left out, first-time setup enables every library and later passes leave<br />them as they are. |  | MinItems: 1 <br />items:MinLength: 1 <br />Optional: \{\} <br /> |
| `main` _[SeerrMain](#seerrmain)_ | main configures general application settings. |  | Optional: \{\} <br /> |
| `network` _[SeerrNetwork](#seerrnetwork)_ | network configures how Seerr treats the network in front of it. |  | Optional: \{\} <br /> |
| `metadataProviders` _[SeerrMetadataProviders](#seerrmetadataproviders)_ | metadataProviders chooses where Seerr gets series and anime metadata.<br />Seerr checks it can reach the providers chosen before it saves them. |  | Optional: \{\} <br /> |
| `jobSchedules` _[SeerrJobSchedule](#seerrjobschedule) array_ | jobSchedules sets when Seerr runs its scheduled jobs. Jobs left out keep<br />their schedules. |  | Optional: \{\} <br /> |
| `sonarr` _[SeerrServiceConnection](#seerrserviceconnection) array_ | sonarr lists the Sonarr servers Seerr sends TV requests to, matched by<br />name. Seerr uses the default server, and the default 4K server for 4K<br />requests. |  | Optional: \{\} <br /> |
| `radarr` _[SeerrServiceConnection](#seerrserviceconnection) array_ | radarr lists the Radarr servers Seerr sends movie requests to, matched by<br />name. Seerr uses the default server, and the default 4K server for 4K<br />requests. |  | Optional: \{\} <br /> |
| `notifications` _[SeerrNotificationAgent](#seerrnotificationagent) array_ | notifications configures notification agents (Discord, Slack, Telegram, etc.).<br />Each agent takes one configuration. |  | Optional: \{\} <br /> |


#### SeerrStatus



SeerrStatus defines the observed state of Seerr.

_Validation:_

- MinProperties: 1

_Appears in:_

- [Seerr](#seerr)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | conditions represent the current state of the resource. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | observedGeneration is the most recent generation observed. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `differences` _[Difference](#difference) array_ | differences is the plan from the latest observe pass. When Ready is false,<br />the plan may cover only the sections that were successfully compared. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `differencesTruncated` _boolean_ | differencesTruncated indicates the observe plan exceeded the reporting limit. |  | Optional: \{\} <br /> |
| `lastSyncTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | lastSyncTime is the timestamp of the last successful reconciliation. |  | Optional: \{\} <br /> |
| `managedResources` _[ManagedResource](#managedresource) array_ | managedResources records the items the operator created, keyed by<br />resource type. Prune and deletion only remove items listed here, so<br />items created outside the operator are never deleted. |  | Optional: \{\} <br /> |
| `appUrl` _string_ | appUrl is the address of the app managedResources belongs to, as the<br />last pass reached it. A pass that reaches a different address starts<br />with nothing owned, so prune and deletion never touch another app's<br />items of the same names. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `initialized` _boolean_ | initialized indicates whether the Seerr initial setup has been completed. |  | Optional: \{\} <br /> |


#### Sonarr



Sonarr configures a Sonarr instance the operator connects to.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `arrchitect.dev/v1alpha1` | | |
| `kind` _string_ | `Sonarr` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[SonarrSpec](#sonarrspec)_ | spec is the desired state of the Sonarr. |  | Required: \{\} <br /> |
| `status` _[SonarrStatus](#sonarrstatus)_ | status is the observed state of the Sonarr. |  | MinProperties: 1 <br />Optional: \{\} <br /> |


#### SonarrDownloadClient



SonarrDownloadClient is one download client in a Sonarr instance.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `arrchitect.dev/v1alpha1` | | |
| `kind` _string_ | `SonarrDownloadClient` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[SonarrDownloadClientSpec](#sonarrdownloadclientspec)_ | spec is the desired state of the SonarrDownloadClient. |  | Required: \{\} <br /> |
| `status` _[SonarrDownloadClientStatus](#sonarrdownloadclientstatus)_ | status is the observed state of the SonarrDownloadClient. |  | MinProperties: 1 <br />Optional: \{\} <br /> |


#### SonarrDownloadClientConfig



SonarrDownloadClientConfig configures global download client behavior.



_Appears in:_

- [SonarrSpec](#sonarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enableCompletedDownloadHandling` _boolean_ | enableCompletedDownloadHandling auto-imports completed downloads. |  | Optional: \{\} <br /> |
| `autoRedownloadFailed` _boolean_ | autoRedownloadFailed automatically searches when a download fails. |  | Optional: \{\} <br /> |
| `autoRedownloadFailedFromInteractiveSearch` _boolean_ | autoRedownloadFailedFromInteractiveSearch auto-searches failed interactive searches. |  | Optional: \{\} <br /> |
| `downloadClientWorkingFolders` _string_ | downloadClientWorkingFolders lists, separated by \|, the folders download<br />clients unpack and fail into, which imports skip. The app's default is<br />_UNPACK_\|_FAILED_. |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### SonarrDownloadClientSpec



SonarrDownloadClientSpec is one download client in a Sonarr instance.



_Appears in:_

- [SonarrDownloadClient](#sonarrdownloadclient)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `sonarrRef` _[LocalObjectReference](#localobjectreference)_ | sonarrRef names the Sonarr this download client belongs to, in the same namespace. |  | Required: \{\} <br /> |
| `deletionPolicy` _string_ | deletionPolicy controls what deleting this resource does in Sonarr:<br />"Delete" removes the download client, "Orphan" leaves it. One that existed before<br />the operator adopted it is never deleted. The lowercase spellings from<br />before 0.12 are still accepted. | Delete | Enum: [Delete Orphan delete orphan] <br />Optional: \{\} <br /> |
| `name` _string_ | name is the display name of the download client. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `appRef` _[AppRef](#appref)_ | appRef names the download client's resource, a QBittorrent or Sabnzbd,<br />whose kind and connection are used in place of implementation, protocol,<br />host, port, useSsl, urlBase and the credentials. |  | Optional: \{\} <br /> |
| `enable` _boolean_ | enable controls whether this download client is active. A new download<br />client is enabled unless this is false. |  | Optional: \{\} <br /> |
| `protocol` _string_ | protocol is the download protocol. |  | Enum: [torrent usenet] <br />Optional: \{\} <br /> |
| `implementation` _string_ | implementation is the download client type (e.g., QBittorrent, Sabnzbd, NzbGet, Transmission, Deluge). |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `configContract` _string_ | configContract is the configuration contract name for the implementation.<br />Defaults to the contract the app's schema lists for the implementation. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `host` _string_ | host is the hostname or IP of the download client. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `port` _integer_ | port is the port of the download client. |  | Maximum: 65535 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `useSsl` _boolean_ | useSsl enables SSL/TLS for the download client connection. |  | Optional: \{\} <br /> |
| `urlBase` _string_ | urlBase is the base URL path for the download client (e.g., "/qbittorrent").<br />An empty string means none. |  | Optional: \{\} <br /> |
| `category` _string_ | category is the download category to use. An empty string means none, which<br />some download clients refuse. |  | Optional: \{\} <br /> |
| `priority` _integer_ | priority is the download client priority. Lower values are higher priority.<br />A new download client gets 1. |  | Maximum: 50 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `removeCompletedDownloads` _boolean_ | removeCompletedDownloads controls whether completed downloads are removed.<br />A new download client removes them unless this is false. |  | Optional: \{\} <br /> |
| `removeFailedDownloads` _boolean_ | removeFailedDownloads controls whether failed downloads are removed. A new<br />download client removes them unless this is false. |  | Optional: \{\} <br /> |
| `usernameSecretRef` _[SecretKeyRef](#secretkeyref)_ | usernameSecretRef references a Secret containing the username for authentication. |  | Optional: \{\} <br /> |
| `passwordSecretRef` _[SecretKeyRef](#secretkeyref)_ | passwordSecretRef references a Secret containing the password for authentication. |  | Optional: \{\} <br /> |
| `apiKeySecretRef` _[SecretKeyRef](#secretkeyref)_ | apiKeySecretRef references a Secret containing the API key (for Usenet clients like SABnzbd/NzbGet). |  | Optional: \{\} <br /> |
| `tagLabels` _string array_ | tagLabels references tags by label, resolved against the app on each<br />reconciliation. A missing or ambiguous label blocks writes, and an empty<br />list clears the tags. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |
| `fields` _[ConfigField](#configfield) array_ | fields defines additional implementation-specific configuration fields.<br />Use these for settings not covered by first-class fields (e.g., initialState, sequentialOrder). |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |


#### SonarrDownloadClientStatus



SonarrDownloadClientStatus is the observed state of a SonarrDownloadClient.

_Validation:_

- MinProperties: 1

_Appears in:_

- [SonarrDownloadClient](#sonarrdownloadclient)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | conditions represent the current state of the resource. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | observedGeneration is the most recent generation observed. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `differences` _[Difference](#difference) array_ | differences is the plan from the latest observe pass. When Ready is false,<br />the plan may cover only the sections that were successfully compared. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `differencesTruncated` _boolean_ | differencesTruncated indicates the observe plan exceeded the reporting limit. |  | Optional: \{\} <br /> |
| `lastSyncTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | lastSyncTime is the timestamp of the last successful reconciliation. |  | Optional: \{\} <br /> |
| `managedResources` _[ManagedResource](#managedresource) array_ | managedResources records the items the operator created, keyed by<br />resource type. Prune and deletion only remove items listed here, so<br />items created outside the operator are never deleted. |  | Optional: \{\} <br /> |
| `appUrl` _string_ | appUrl is the address of the app managedResources belongs to, as the<br />last pass reached it. A pass that reaches a different address starts<br />with nothing owned, so prune and deletion never touch another app's<br />items of the same names. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `id` _integer_ | id is the item's ID in the app. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `managedIds` _[ManagedID](#managedid) array_ | managedIds records the ID of each item the operator created, by its<br />name in managedResources. The operator never deletes an item of that<br />name with another ID. |  | Optional: \{\} <br /> |


#### SonarrImportList



SonarrImportList is an import list that adds series to Sonarr.



_Appears in:_

- [SonarrSpec](#sonarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name of the import list. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `implementation` _string_ | implementation is the import list type (e.g., TraktListImport, IMDbListImport, SonarrImport). |  | MinLength: 1 <br />Required: \{\} <br /> |
| `configContract` _string_ | configContract is the configuration contract name for the implementation.<br />Defaults to the contract the app's schema lists for the implementation. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `qualityProfileName` _string_ | qualityProfileName is the quality profile for imported items, resolved<br />against the app on each reconciliation. It must match an existing quality<br />profile. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `rootFolderPath` _string_ | rootFolderPath is the root folder path for imported items. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `tagLabels` _string array_ | tagLabels references tags by label, resolved against the app on each<br />reconciliation. A missing or ambiguous label blocks writes, and an empty<br />list clears the tags. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |
| `fields` _[ConfigField](#configfield) array_ | fields defines the import list's configuration fields (e.g., API URL, access token, list ID). |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |
| `enableAutomaticAdd` _boolean_ | enableAutomaticAdd adds series from this list automatically. Sonarr can't<br />turn a list off, so set this to false to keep one from adding anything. |  | Optional: \{\} <br /> |
| `searchForMissingEpisodes` _boolean_ | searchForMissingEpisodes searches for the episodes of series this list adds. |  | Optional: \{\} <br /> |
| `shouldMonitor` _string_ | shouldMonitor controls how imported series are monitored. |  | Enum: [all future missing existing firstSeason lastSeason latestSeason pilot recent monitorSpecials unmonitorSpecials none] <br />Optional: \{\} <br /> |
| `monitorNewItems` _string_ | monitorNewItems monitors seasons added later to imported series: all or none. |  | Enum: [all none] <br />Optional: \{\} <br /> |
| `seriesType` _string_ | seriesType is the series type for imported series. |  | Enum: [standard daily anime] <br />Optional: \{\} <br /> |
| `seasonFolder` _boolean_ | seasonFolder enables season folders for imported series. |  | Optional: \{\} <br /> |


#### SonarrImportListConfig



SonarrImportListConfig configures Sonarr's import list sync.



_Appears in:_

- [SonarrSpec](#sonarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `listSyncLevel` _string_ | listSyncLevel is what Sonarr does with a series no import list has any<br />more: disabled, logOnly, keepAndUnmonitor, or keepAndTag to tag it with<br />listSyncTagLabel. |  | Enum: [disabled logOnly keepAndUnmonitor keepAndTag] <br />Required: \{\} <br /> |
| `listSyncTagLabel` _string_ | listSyncTagLabel is the tag, by label, that keepAndTag puts on such a<br />series, resolved against Sonarr on each reconciliation. |  | MinLength: 1 <br />Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |


#### SonarrIndexer



SonarrIndexer is one indexer in a Sonarr instance.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `arrchitect.dev/v1alpha1` | | |
| `kind` _string_ | `SonarrIndexer` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[SonarrIndexerSpec](#sonarrindexerspec)_ | spec is the desired state of the SonarrIndexer. |  | Required: \{\} <br /> |
| `status` _[SonarrIndexerStatus](#sonarrindexerstatus)_ | status is the observed state of the SonarrIndexer. |  | MinProperties: 1 <br />Optional: \{\} <br /> |


#### SonarrIndexerConfig



SonarrIndexerConfig configures global indexer settings.



_Appears in:_

- [SonarrSpec](#sonarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `minimumAge` _integer_ | minimumAge is the minimum age in minutes before downloading. |  | Optional: \{\} <br /> |
| `retention` _integer_ | retention is the usenet retention in days. 0 means unlimited. |  | Optional: \{\} <br /> |
| `maximumSize` _integer_ | maximumSize is the maximum release size in MB. 0 means unlimited. |  | Optional: \{\} <br /> |
| `rssSyncInterval` _integer_ | rssSyncInterval is the RSS sync interval in minutes. 0 disables RSS. |  | Optional: \{\} <br /> |


#### SonarrIndexerSpec



SonarrIndexerSpec is one indexer in a Sonarr instance.



_Appears in:_

- [SonarrIndexer](#sonarrindexer)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `sonarrRef` _[LocalObjectReference](#localobjectreference)_ | sonarrRef names the Sonarr this indexer belongs to, in the same namespace. |  | Required: \{\} <br /> |
| `deletionPolicy` _string_ | deletionPolicy controls what deleting this resource does in Sonarr:<br />"Delete" removes the indexer, "Orphan" leaves it. One that existed before<br />the operator adopted it is never deleted. The lowercase spellings from<br />before 0.12 are still accepted. | Delete | Enum: [Delete Orphan delete orphan] <br />Optional: \{\} <br /> |
| `name` _string_ | name is the display name of the indexer. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `enable` _boolean_ | enable controls whether this indexer is active. False turns off RSS,<br />automatic and interactive search; true turns on those not set below. |  | Optional: \{\} <br /> |
| `protocol` _string_ | protocol is the indexer protocol. |  | Enum: [torrent usenet] <br />Required: \{\} <br /> |
| `implementation` _string_ | implementation is the indexer type (e.g., Newznab, Torznab). |  | MinLength: 1 <br />Required: \{\} <br /> |
| `configContract` _string_ | configContract is the configuration contract name for the implementation.<br />Defaults to the contract the app's schema lists for the implementation. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `priority` _integer_ | priority is the indexer priority. Lower values are higher priority. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `enableRss` _boolean_ | enableRss enables RSS feed polling for this indexer. A new indexer<br />polls unless this or enable is false. |  | Optional: \{\} <br /> |
| `enableAutomaticSearch` _boolean_ | enableAutomaticSearch enables automatic search for this indexer. A new<br />indexer searches unless this or enable is false. |  | Optional: \{\} <br /> |
| `enableInteractiveSearch` _boolean_ | enableInteractiveSearch enables interactive (manual) search for this<br />indexer. A new indexer allows it unless this or enable is false. |  | Optional: \{\} <br /> |
| `downloadClientName` _string_ | downloadClientName names the download client that gets this indexer's<br />releases, resolved against the app on each reconciliation. An empty string<br />lets the app pick a client for the release's protocol, as it does for a new<br />indexer. |  | Optional: \{\} <br /> |
| `tagLabels` _string array_ | tagLabels references tags by label, resolved against the app on each<br />reconciliation. A missing or ambiguous label blocks writes, and an empty<br />list clears the tags. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |
| `fields` _[ConfigField](#configfield) array_ | fields defines the indexer's configuration fields (e.g., baseUrl, apiKey, categories). |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |


#### SonarrIndexerStatus



SonarrIndexerStatus is the observed state of a SonarrIndexer.

_Validation:_

- MinProperties: 1

_Appears in:_

- [SonarrIndexer](#sonarrindexer)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | conditions represent the current state of the resource. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | observedGeneration is the most recent generation observed. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `differences` _[Difference](#difference) array_ | differences is the plan from the latest observe pass. When Ready is false,<br />the plan may cover only the sections that were successfully compared. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `differencesTruncated` _boolean_ | differencesTruncated indicates the observe plan exceeded the reporting limit. |  | Optional: \{\} <br /> |
| `lastSyncTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | lastSyncTime is the timestamp of the last successful reconciliation. |  | Optional: \{\} <br /> |
| `managedResources` _[ManagedResource](#managedresource) array_ | managedResources records the items the operator created, keyed by<br />resource type. Prune and deletion only remove items listed here, so<br />items created outside the operator are never deleted. |  | Optional: \{\} <br /> |
| `appUrl` _string_ | appUrl is the address of the app managedResources belongs to, as the<br />last pass reached it. A pass that reaches a different address starts<br />with nothing owned, so prune and deletion never touch another app's<br />items of the same names. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `id` _integer_ | id is the item's ID in the app. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `managedIds` _[ManagedID](#managedid) array_ | managedIds records the ID of each item the operator created, by its<br />name in managedResources. The operator never deletes an item of that<br />name with another ID. |  | Optional: \{\} <br /> |


#### SonarrMediaManagement



SonarrMediaManagement configures how Sonarr handles media files.



_Appears in:_

- [SonarrSpec](#sonarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `copyUsingHardlinks` _boolean_ | copyUsingHardlinks uses hardlinks instead of copies when importing. |  | Optional: \{\} <br /> |
| `deleteEmptyFolders` _boolean_ | deleteEmptyFolders removes empty series folders after cleanup. |  | Optional: \{\} <br /> |
| `importExtraFiles` _boolean_ | importExtraFiles imports additional files (subtitles, etc.) alongside media. |  | Optional: \{\} <br /> |
| `extraFileExtensions` _string_ | extraFileExtensions is a comma-separated list of extra file extensions to import. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `downloadPropersAndRepacks` _string_ | downloadPropersAndRepacks controls how proper/repack releases are handled. |  | Enum: [preferAndUpgrade doNotPrefer doNotUpgrade] <br />Optional: \{\} <br /> |
| `recycleBin` _string_ | recycleBin is the path to the recycling bin folder. An empty string<br />turns the recycling bin off. |  | Optional: \{\} <br /> |
| `recycleBinCleanupDays` _integer_ | recycleBinCleanupDays is how many days files stay in the recycling bin. |  | Optional: \{\} <br /> |
| `minimumFreeSpaceWhenImporting` _integer_ | minimumFreeSpaceWhenImporting is the minimum free space in MB required to import. |  | Optional: \{\} <br /> |
| `enableMediaInfo` _boolean_ | enableMediaInfo enables media info scanning. |  | Optional: \{\} <br /> |
| `rescanAfterRefresh` _string_ | rescanAfterRefresh controls when to rescan series folders. |  | Enum: [always afterManual never] <br />Optional: \{\} <br /> |
| `setPermissionsLinux` _boolean_ | setPermissionsLinux enables setting file permissions on import. |  | Optional: \{\} <br /> |
| `episodeTitleRequired` _string_ | episodeTitleRequired controls when episode titles are required. |  | Enum: [always bulkSeasonReleases never] <br />Optional: \{\} <br /> |
| `skipFreeSpaceCheckWhenImporting` _boolean_ | skipFreeSpaceCheckWhenImporting skips free space check during import. |  | Optional: \{\} <br /> |
| `createEmptySeriesFolders` _boolean_ | createEmptySeriesFolders creates folders for series with no files. |  | Optional: \{\} <br /> |
| `fileDate` _string_ | fileDate sets an imported file's modified date: none keeps it,<br />localAirDate and utcAirDate use the episode's air date. |  | Enum: [none localAirDate utcAirDate] <br />Optional: \{\} <br /> |
| `chmodFolder` _string_ | chmodFolder is the octal mode, such as 755, given to media folders<br />when setPermissionsLinux is on. Files get it without the execute bits. |  | MinLength: 3 <br />Pattern: `^[0-7]\{3,4\}$` <br />Optional: \{\} <br /> |
| `chownGroup` _string_ | chownGroup is the group name or gid given to imported files when<br />setPermissionsLinux is on. An empty string leaves the group alone. |  | Optional: \{\} <br /> |
| `autoUnmonitorPreviouslyDownloadedEpisodes` _boolean_ | autoUnmonitorPreviouslyDownloadedEpisodes unmonitors episodes deleted from<br />disk. |  | Optional: \{\} <br /> |
| `useScriptImport` _boolean_ | useScriptImport imports with the script at scriptImportPath instead of<br />copying or hardlinking. |  | Optional: \{\} <br /> |
| `scriptImportPath` _string_ | scriptImportPath is the script run for each import when useScriptImport<br />is on. An empty string means none. |  | Optional: \{\} <br /> |


#### SonarrNaming



SonarrNaming configures episode and folder naming conventions.



_Appears in:_

- [SonarrSpec](#sonarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `renameEpisodes` _boolean_ | renameEpisodes enables automatic episode file renaming. |  | Optional: \{\} <br /> |
| `replaceIllegalCharacters` _boolean_ | replaceIllegalCharacters replaces illegal characters in filenames. |  | Optional: \{\} <br /> |
| `colonReplacementFormat` _string_ | colonReplacementFormat defines how colons are replaced in filenames:<br />custom uses customColonReplacementFormat. |  | Enum: [delete dash spaceDash spaceDashSpace smart custom] <br />Optional: \{\} <br /> |
| `customColonReplacementFormat` _string_ | customColonReplacementFormat replaces each colon when<br />colonReplacementFormat is custom. An empty string removes it. |  | Optional: \{\} <br /> |
| `multiEpisodeStyle` _string_ | multiEpisodeStyle defines how multi-episode files are named: extend<br />(S01E01-02-03), duplicate (S01E01.S01E02), repeat (S01E01E02E03), scene<br />(S01E01-E02-E03), range (S01E01-03) or prefixedRange (S01E01-E03). |  | Enum: [extend duplicate repeat scene range prefixedRange] <br />Optional: \{\} <br /> |
| `standardEpisodeFormat` _string_ | standardEpisodeFormat is the naming format for standard episodes. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `dailyEpisodeFormat` _string_ | dailyEpisodeFormat is the naming format for daily episodes. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `animeEpisodeFormat` _string_ | animeEpisodeFormat is the naming format for anime episodes. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `seriesFolderFormat` _string_ | seriesFolderFormat is the naming format for series folders. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `seasonFolderFormat` _string_ | seasonFolderFormat is the naming format for season folders. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `specialsFolderFormat` _string_ | specialsFolderFormat is the naming format for specials folders. |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### SonarrNotification



SonarrNotification is a notification (a "Connect" entry) in Sonarr.



_Appears in:_

- [SonarrSpec](#sonarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the display name of the notification. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `implementation` _string_ | implementation is the notification type (e.g., Discord, Slack, Webhook, Email). |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `configContract` _string_ | configContract is the configuration contract name for the implementation.<br />Defaults to the contract the app's schema lists for the implementation. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `tagLabels` _string array_ | tagLabels references tags by label, resolved against the app on each<br />reconciliation. A missing or ambiguous label blocks writes, and an empty<br />list clears the tags. |  | items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |
| `fields` _[ConfigField](#configfield) array_ | fields defines the notification's configuration fields (e.g., webhook URL, API token). |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |
| `onGrab` _boolean_ | onGrab fires when a release is grabbed (sent to download client). |  | Optional: \{\} <br /> |
| `onHealthIssue` _boolean_ | onHealthIssue fires when a health check fails. |  | Optional: \{\} <br /> |
| `includeHealthWarnings` _boolean_ | includeHealthWarnings includes health warnings (not just errors) in notifications. |  | Optional: \{\} <br /> |
| `onApplicationUpdate` _boolean_ | onApplicationUpdate fires when the application is updated. |  | Optional: \{\} <br /> |
| `appRef` _[AppRef](#appref)_ | appRef names the media server's resource, a Jellyfin or Plex, whose<br />connection is used in place of implementation, configContract and the<br />host, port, useSsl, urlBase and apiKey or authToken fields. That Jellyfin<br />must set its connection's apiKeySecretRef. |  | Optional: \{\} <br /> |
| `onDownload` _boolean_ | onDownload fires when a download is imported. |  | Optional: \{\} <br /> |
| `onUpgrade` _boolean_ | onUpgrade fires when an existing file is upgraded. |  | Optional: \{\} <br /> |
| `onImportComplete` _boolean_ | onImportComplete fires when every file of a download has been imported. |  | Optional: \{\} <br /> |
| `onRename` _boolean_ | onRename fires when files are renamed. |  | Optional: \{\} <br /> |
| `onSeriesAdd` _boolean_ | onSeriesAdd fires when a new series is added. |  | Optional: \{\} <br /> |
| `onSeriesDelete` _boolean_ | onSeriesDelete fires when a series is deleted. |  | Optional: \{\} <br /> |
| `onEpisodeFileDelete` _boolean_ | onEpisodeFileDelete fires when an episode file is deleted. |  | Optional: \{\} <br /> |
| `onEpisodeFileDeleteForUpgrade` _boolean_ | onEpisodeFileDeleteForUpgrade fires when an episode file is deleted for upgrade. |  | Optional: \{\} <br /> |
| `onHealthRestored` _boolean_ | onHealthRestored fires when a health check recovers. |  | Optional: \{\} <br /> |
| `onManualInteractionRequired` _boolean_ | onManualInteractionRequired fires when manual interaction is needed. |  | Optional: \{\} <br /> |


#### SonarrSpec



SonarrSpec is a Sonarr instance's connection and app-wide settings. Indexers
and download clients are resources of their own that refer to it.



_Appears in:_

- [Sonarr](#sonarr)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `connection` _[AppConnection](#appconnection)_ | connection defines how to connect to the Sonarr instance. |  | Required: \{\} <br /> |
| `reconcile` _[ReconcileConfig](#reconcileconfig)_ | reconcile configures reconciliation behavior (e.g., sync interval). |  | Optional: \{\} <br /> |
| `mediaManagement` _[SonarrMediaManagement](#sonarrmediamanagement)_ | mediaManagement configures media management settings. |  | Optional: \{\} <br /> |
| `naming` _[SonarrNaming](#sonarrnaming)_ | naming configures episode and series naming formats. |  | Optional: \{\} <br /> |
| `indexerConfig` _[SonarrIndexerConfig](#sonarrindexerconfig)_ | indexerConfig configures global indexer settings. |  | Optional: \{\} <br /> |
| `downloadClientConfig` _[SonarrDownloadClientConfig](#sonarrdownloadclientconfig)_ | downloadClientConfig configures global download client behavior. |  | Optional: \{\} <br /> |
| `ui` _[SonarrUI](#sonarrui)_ | ui configures UI display settings. |  | Optional: \{\} <br /> |
| `importListConfig` _[SonarrImportListConfig](#sonarrimportlistconfig)_ | importListConfig configures what Sonarr does with a series its import<br />lists no longer have. |  | Optional: \{\} <br /> |
| `rootFolders` _[RootFolder](#rootfolder) array_ | rootFolders defines media library root folder paths. |  | Optional: \{\} <br /> |
| `remotePathMappings` _[RemotePathMapping](#remotepathmapping) array_ | remotePathMappings translates paths reported by remote download clients.<br />Entries are matched by host and remotePath. Only operator-created entries can be pruned. |  | Optional: \{\} <br /> |
| `qualityProfiles` _[QualityProfile](#qualityprofile) array_ | qualityProfiles defines quality profiles for controlling download quality preferences. |  | MaxItems: 50 <br />Optional: \{\} <br /> |
| `customFormats` _[CustomFormat](#customformat) array_ | customFormats defines custom format scoring rules for release selection. |  | Optional: \{\} <br /> |
| `qualityDefinitions` _[QualityDefinition](#qualitydefinition) array_ | qualityDefinitions sets the size limits of the app's qualities. The app<br />has a fixed set of qualities, so none is created or pruned, and qualities<br />left out keep their limits. |  | Optional: \{\} <br /> |
| `metadataConsumers` _[MetadataConsumer](#metadataconsumer) array_ | metadataConsumers configures the app's metadata writers, which it keeps<br />one of per type: none is created or pruned, and consumers left out keep<br />their settings. |  | Optional: \{\} <br /> |
| `autoTags` _[AutoTag](#autotag) array_ | autoTags tags the app's items that match each auto tag's conditions. |  | Optional: \{\} <br /> |
| `delayProfiles` _[DelayProfile](#delayprofile) array_ | delayProfiles defines delay profiles. The app checks tagged profiles in<br />the order listed, and the default profile, the one without tags, last.<br />Only operator-created profiles can be pruned, so the default never is. |  | MaxItems: 50 <br />Optional: \{\} <br /> |
| `releaseProfiles` _[ReleaseProfile](#releaseprofile) array_ | releaseProfiles defines release profiles: terms a release must or must not<br />contain, matched by name. |  | Optional: \{\} <br /> |
| `tags` _[Tag](#tag) array_ | tags defines tags for linking resources together. |  | Optional: \{\} <br /> |
| `notifications` _[SonarrNotification](#sonarrnotification) array_ | notifications defines notification/connection configurations. |  | Optional: \{\} <br /> |
| `importLists` _[SonarrImportList](#sonarrimportlist) array_ | importLists defines import list configurations for automatic content addition. |  | Optional: \{\} <br /> |


#### SonarrStatus



SonarrStatus defines the observed state of Sonarr.

_Validation:_

- MinProperties: 1

_Appears in:_

- [Sonarr](#sonarr)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | conditions represent the current state of the resource. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | observedGeneration is the most recent generation observed. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `differences` _[Difference](#difference) array_ | differences is the plan from the latest observe pass. When Ready is false,<br />the plan may cover only the sections that were successfully compared. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `differencesTruncated` _boolean_ | differencesTruncated indicates the observe plan exceeded the reporting limit. |  | Optional: \{\} <br /> |
| `lastSyncTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | lastSyncTime is the timestamp of the last successful reconciliation. |  | Optional: \{\} <br /> |
| `managedResources` _[ManagedResource](#managedresource) array_ | managedResources records the items the operator created, keyed by<br />resource type. Prune and deletion only remove items listed here, so<br />items created outside the operator are never deleted. |  | Optional: \{\} <br /> |
| `appUrl` _string_ | appUrl is the address of the app managedResources belongs to, as the<br />last pass reached it. A pass that reaches a different address starts<br />with nothing owned, so prune and deletion never touch another app's<br />items of the same names. |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### SonarrUI



SonarrUI configures UI display settings.



_Appears in:_

- [SonarrSpec](#sonarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `firstDayOfWeek` _integer_ | firstDayOfWeek is the first day of the week. 0=Sunday, 1=Monday. |  | Maximum: 1 <br />Minimum: 0 <br />Optional: \{\} <br /> |
| `shortDateFormat` _string_ | shortDateFormat is the short date display format. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `longDateFormat` _string_ | longDateFormat is the long date display format. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `timeFormat` _string_ | timeFormat is the time display format. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `showRelativeDates` _boolean_ | showRelativeDates shows relative dates (today, yesterday). |  | Optional: \{\} <br /> |
| `theme` _string_ | theme is the UI theme. |  | Enum: [auto dark light] <br />Optional: \{\} <br /> |
| `enableColorImpairedMode` _boolean_ | enableColorImpairedMode enables color-impaired accessibility mode. |  | Optional: \{\} <br /> |
| `uiLanguage` _integer_ | uiLanguage is the UI language ID. 1=English. |  | Optional: \{\} <br /> |


#### SpecificationField



SpecificationField is one value of a custom format's or auto tag's
condition. It can't come from a Secret, because the app shows it as text.



_Appears in:_

- [AutoTagSpecification](#autotagspecification)
- [CustomFormatSpecification](#customformatspecification)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the field name. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `value` _[FieldValue](#fieldvalue)_ | value is the field value: a string, number, boolean or list. |  | Type:  <br />Required: \{\} <br /> |


#### TLSConfig



TLSConfig configures TLS for connections to an app's API.
Use this when the target app uses HTTPS with a self-signed certificate or a private CA.



_Appears in:_

- [AppConnection](#appconnection)
- [FlareSolverrConnection](#flaresolverrconnection)
- [JellyfinConnection](#jellyfinconnection)
- [MaintainerrConnection](#maintainerrconnection)
- [PlexConnection](#plexconnection)
- [QBittorrentConnection](#qbittorrentconnection)
- [SeerrConnection](#seerrconnection)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `insecureSkipVerify` _boolean_ | insecureSkipVerify disables TLS certificate verification.<br />WARNING: This makes the connection susceptible to machine-in-the-middle attacks.<br />Only use for testing or when the target app uses a self-signed certificate and<br />providing a CA is not practical. |  | Optional: \{\} <br /> |
| `caSecretRef` _[SecretKeyRef](#secretkeyref)_ | caSecretRef references a Secret containing a PEM-encoded CA certificate bundle<br />used to verify the target app's TLS certificate.<br />The Secret must contain the CA certificate under the specified key. |  | Optional: \{\} <br /> |


#### Tag



Tag defines a tag that can be used to link resources together
(download clients, indexers, notifications, etc.).



_Appears in:_

- [LidarrSpec](#lidarrspec)
- [ProwlarrSpec](#prowlarrspec)
- [RadarrSpec](#radarrspec)
- [ReadarrSpec](#readarrspec)
- [SonarrSpec](#sonarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `label` _string_ | label is the tag's name: letters, digits and hyphens. The app keeps it<br />in lowercase. |  | MinLength: 1 <br />Pattern: `^[a-zA-Z0-9-]+$` <br />Required: \{\} <br /> |


#### Tdarr



Tdarr configures a Tdarr instance the operator connects to.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `arrchitect.dev/v1alpha1` | | |
| `kind` _string_ | `Tdarr` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[TdarrSpec](#tdarrspec)_ | spec is the desired state of the Tdarr. |  | Required: \{\} <br /> |
| `status` _[TdarrStatus](#tdarrstatus)_ | status is the observed state of the Tdarr. |  | MinProperties: 1 <br />Optional: \{\} <br /> |


#### TdarrFlow



TdarrFlow defines a transcoding flow with plugins and edges.



_Appears in:_

- [TdarrSpec](#tdarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | id is the Tdarr document ID for this flow. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `name` _string_ | name is the display name of the flow. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `description` _string_ | description is a human-readable description of the flow. An empty string<br />clears it. |  | Optional: \{\} <br /> |
| `flowPlugins` _[RawExtension](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#rawextension-runtime-pkg) array_ | flowPlugins is the raw JSON definition of flow plugin nodes, as Tdarr<br />exports it. Quote the y key of each node's position ("y": 200): YAML 1.1<br />parsers, kubectl's included, read a bare y as the boolean true. |  | Required: \{\} <br /> |
| `flowEdges` _[RawExtension](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#rawextension-runtime-pkg) array_ | flowEdges is the raw JSON definition of flow edge connections. |  | Required: \{\} <br /> |


#### TdarrLibrary



TdarrLibrary defines a media library in Tdarr.



_Appears in:_

- [TdarrSpec](#tdarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | id is the Tdarr document ID for this library. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `name` _string_ | name is the display name of the library. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `folder` _string_ | folder is the source media folder path. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `cache` _string_ | cache is the transcode cache folder path. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `container` _string_ | container is the output container format (e.g., "mkv", "mp4"). |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `containerFilter` _string_ | containerFilter is the container filter for scanning (e.g., "mkv,mp4,avi"). |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `foldersToIgnore` _string_ | foldersToIgnore is a comma-separated list of folder names to skip while<br />scanning. An empty string means none. |  | Optional: \{\} <br /> |
| `foldersToIgnoreCaseInsensitive` _boolean_ | foldersToIgnoreCaseInsensitive matches foldersToIgnore regardless of case. |  | Optional: \{\} <br /> |
| `filterResolutionsSkip` _string_ | filterResolutionsSkip is a comma-separated list of resolutions, such as<br />720p,1080p, whose files the server skips without sending them to a worker.<br />An empty string means none. |  | Optional: \{\} <br /> |
| `filterCodecsSkip` _string_ | filterCodecsSkip is a comma-separated list of video codecs, such as<br />hevc,vp9, whose files the server skips. An empty string means none. |  | Optional: \{\} <br /> |
| `filterContainersSkip` _string_ | filterContainersSkip is a comma-separated list of containers, such as<br />mkv,mp4, whose files the server skips. An empty string means none. |  | Optional: \{\} <br /> |
| `filterHardlinked` _boolean_ | filterHardlinked skips files linked in more than one place until they no<br />longer are. |  | Optional: \{\} <br /> |
| `useFsEvents` _boolean_ | useFsEvents watches the folder with file system events instead of polling. |  | Optional: \{\} <br /> |
| `folderWatchScanInterval` _integer_ | folderWatchScanInterval is how often, in seconds, folder watching polls. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `folderWatching` _boolean_ | folderWatching enables watching the folder for new files. |  | Optional: \{\} <br /> |
| `processLibrary` _boolean_ | processLibrary enables processing of files in this library. |  | Optional: \{\} <br /> |
| `processTranscodes` _boolean_ | processTranscodes enables transcode jobs for this library. |  | Optional: \{\} <br /> |
| `processHealthChecks` _boolean_ | processHealthChecks enables health check jobs for this library. |  | Optional: \{\} <br /> |
| `healthCheckMode` _string_ | healthCheckMode selects the health check to run. quick uses HandBrake to<br />read file headers; thorough decodes every frame with FFmpeg. |  | Enum: [quick thorough] <br />Optional: \{\} <br /> |
| `decisionMode` _string_ | decisionMode selects how Tdarr decides what to do with a file. |  | Enum: [flows plugins] <br />Optional: \{\} <br /> |
| `scanOnStart` _boolean_ | scanOnStart enables scanning the library when Tdarr starts. |  | Optional: \{\} <br /> |
| `scheduledScanFindNew` _boolean_ | scheduledScanFindNew enables scheduled scans for new files. |  | Optional: \{\} <br /> |
| `scannerThreadCount` _integer_ | scannerThreadCount is the number of threads used for scanning. |  | Optional: \{\} <br /> |
| `ffmpeg` _boolean_ | ffmpeg enables using FFmpeg (true) vs HandBrake (false) for transcoding. |  | Optional: \{\} <br /> |
| `priority` _integer_ | priority is the processing priority for this library. Lower values are higher priority. |  | Optional: \{\} <br /> |
| `flowId` _string_ | flowId is the Tdarr flow this library processes files with. Flows are the<br />current mechanism; classic plugin stacks are the older alternative. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `pluginStack` _string array_ | pluginStack lists the community plugin IDs to run, in order, for libraries<br />not using a flow. An empty list removes them all. |  | Optional: \{\} <br /> |
| `variables` _[TdarrVariables](#tdarrvariables)_ | variables are user-defined library variables. Flows read them as<br />\{\{\{args.variables.user.&lt;name&gt;\}\}\}, which is how community flows are<br />configured without editing the flow itself. Take secrets from a Secret<br />with valueFrom. A variable removed from this list is deleted from Tdarr<br />only with spec.reconcile.prune, and only if the operator created it. |  | MaxProperties: 2 <br />MinProperties: 2 <br />Optional: \{\} <br /> |


#### TdarrSettings



TdarrSettings configures Tdarr's server-wide options.



_Appears in:_

- [TdarrSpec](#tdarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `autoAcceptTranscodes` _boolean_ | autoAcceptTranscodes moves a successful transcode into the library or<br />output folder without waiting in staging for review. |  | Optional: \{\} <br /> |
| `stagedFileLimit` _integer_ | stagedFileLimit is how many files can wait in staging for review. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `autoPauseIfCacheFull` _boolean_ | autoPauseIfCacheFull pauses every node when a library cache has less<br />free space than autoPauseIfCacheFullThreshold. |  | Optional: \{\} <br /> |
| `autoPauseIfCacheFullThreshold` _integer_ | autoPauseIfCacheFullThreshold is the free cache space, in GB, below which<br />autoPauseIfCacheFull pauses the nodes. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `workerStallDetector` _boolean_ | workerStallDetector cancels workers that stall. |  | Optional: \{\} <br /> |
| `workerStallDetectorInterval` _integer_ | workerStallDetectorInterval is how often, in seconds, workers are checked<br />for stalls. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `ignoreSchedules` _boolean_ | ignoreSchedules runs workers outside their libraries' schedules. |  | Optional: \{\} <br /> |
| `alternateLibraries` _boolean_ | alternateLibraries takes queued files from each library in turn. |  | Optional: \{\} <br /> |
| `prioritiseLibraries` _boolean_ | prioritiseLibraries takes queued files by library priority. |  | Optional: \{\} <br /> |
| `prioritiseTranscodes` _boolean_ | prioritiseTranscodes takes transcodes before health checks. |  | Optional: \{\} <br /> |
| `prioritiseHealthChecks` _boolean_ | prioritiseHealthChecks takes health checks before transcodes. |  | Optional: \{\} <br /> |
| `runMkvpropedit` _boolean_ | runMkvpropedit runs mkvpropedit on files before the plugins. |  | Optional: \{\} <br /> |
| `pluginAutoUpdate` _boolean_ | pluginAutoUpdate keeps the community plugins up to date. |  | Optional: \{\} <br /> |
| `jobHistorySizeLimitGB` _integer_ | jobHistorySizeLimitGB caps the job history, in GB. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `backupLimit` _integer_ | backupLimit is how many server backups are kept. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `logFullCliOutput` _boolean_ | logFullCliOutput logs the whole FFmpeg and HandBrake output of each job. |  | Optional: \{\} <br /> |
| `verboseLogs` _boolean_ | verboseLogs enables verbose logging. |  | Optional: \{\} <br /> |
| `notificationsDiscordWebhookSecretRef` _[SecretKeyRef](#secretkeyref)_ | notificationsDiscordWebhookSecretRef references a Secret containing the<br />Discord webhook URL notifications go to. |  | Optional: \{\} <br /> |
| `notificationsTranscodeSuccess` _boolean_ | notificationsTranscodeSuccess notifies when a transcode succeeds. |  | Optional: \{\} <br /> |
| `notificationsTranscodeError` _boolean_ | notificationsTranscodeError notifies when a transcode fails. |  | Optional: \{\} <br /> |
| `notificationsTranscodeCancelled` _boolean_ | notificationsTranscodeCancelled notifies when a transcode is cancelled. |  | Optional: \{\} <br /> |
| `notificationsHealthcheckSuccess` _boolean_ | notificationsHealthcheckSuccess notifies when a health check succeeds. |  | Optional: \{\} <br /> |
| `notificationsHealthcheckError` _boolean_ | notificationsHealthcheckError notifies when a health check fails. |  | Optional: \{\} <br /> |
| `notificationsHealthcheckCancelled` _boolean_ | notificationsHealthcheckCancelled notifies when a health check is cancelled. |  | Optional: \{\} <br /> |
| `notificationsRequireReview` _boolean_ | notificationsRequireReview notifies when a file waits in staging for review. |  | Optional: \{\} <br /> |
| `notificationsServerStarted` _boolean_ | notificationsServerStarted notifies when the server starts. |  | Optional: \{\} <br /> |
| `notificationsServerUpdateReady` _boolean_ | notificationsServerUpdateReady notifies when a server update is ready. |  | Optional: \{\} <br /> |
| `notificationsCustomText` _string_ | notificationsCustomText is added to every notification. An empty string<br />means none. |  | Optional: \{\} <br /> |


#### TdarrSpec



TdarrSpec defines the desired state of Tdarr.



_Appears in:_

- [Tdarr](#tdarr)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `connection` _[AppConnection](#appconnection)_ | connection defines how to connect to the Tdarr instance using an API key. |  | Required: \{\} <br /> |
| `reconcile` _[ReconcileConfig](#reconcileconfig)_ | reconcile configures reconciliation behavior (e.g., sync interval). |  | Optional: \{\} <br /> |
| `libraries` _[TdarrLibrary](#tdarrlibrary) array_ | libraries defines media libraries to manage in Tdarr. |  | Optional: \{\} <br /> |
| `flows` _[TdarrFlow](#tdarrflow) array_ | flows defines transcoding flows (plugins and edges). |  | Optional: \{\} <br /> |
| `workers` _[TdarrWorkers](#tdarrworkers) array_ | workers configures the number of worker threads on each Tdarr node. |  | Optional: \{\} <br /> |
| `settings` _[TdarrSettings](#tdarrsettings)_ | settings configures Tdarr's server-wide options. Pausing nodes is left to<br />whoever runs Tdarr. |  | Optional: \{\} <br /> |


#### TdarrStatus



TdarrStatus defines the observed state of Tdarr.

_Validation:_

- MinProperties: 1

_Appears in:_

- [Tdarr](#tdarr)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | conditions represent the current state of the resource. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | observedGeneration is the most recent generation observed. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `differences` _[Difference](#difference) array_ | differences is the plan from the latest observe pass. When Ready is false,<br />the plan may cover only the sections that were successfully compared. |  | MaxItems: 100 <br />Optional: \{\} <br /> |
| `differencesTruncated` _boolean_ | differencesTruncated indicates the observe plan exceeded the reporting limit. |  | Optional: \{\} <br /> |
| `lastSyncTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | lastSyncTime is the timestamp of the last successful reconciliation. |  | Optional: \{\} <br /> |
| `managedResources` _[ManagedResource](#managedresource) array_ | managedResources records the items the operator created, keyed by<br />resource type. Prune and deletion only remove items listed here, so<br />items created outside the operator are never deleted. |  | Optional: \{\} <br /> |
| `appUrl` _string_ | appUrl is the address of the app managedResources belongs to, as the<br />last pass reached it. A pass that reaches a different address starts<br />with nothing owned, so prune and deletion never touch another app's<br />items of the same names. |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### TdarrVariables

_Underlying type:_ _[ConfigField](#configfield)_

TdarrVariables are a library's variables. It also reads the map of names to
values the field used to be, so a resource stored that way still reconciles.

_Validation:_

- MaxProperties: 2
- MinProperties: 2

_Appears in:_

- [TdarrLibrary](#tdarrlibrary)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the field name. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `value` _[FieldValue](#fieldvalue)_ | value is the field value: a string, number, boolean or list. An empty<br />string clears text and unsets an optional number, such as a seed ratio. |  | Type:  <br />Optional: \{\} <br /> |
| `valueFrom` _[ValueSource](#valuesource)_ | valueFrom reads the field value from a source. |  | Optional: \{\} <br /> |


#### TdarrWorkers



TdarrWorkers configures the number of worker threads on one Tdarr node.



_Appears in:_

- [TdarrSpec](#tdarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `nodeName` _string_ | nodeName is the name of the Tdarr node these limits are for. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `transcodeGpu` _integer_ | transcodeGpu is the number of GPU transcode workers. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `transcodeCpu` _integer_ | transcodeCpu is the number of CPU transcode workers. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `healthcheckGpu` _integer_ | healthcheckGpu is the number of GPU health check workers. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `healthcheckCpu` _integer_ | healthcheckCpu is the number of CPU health check workers. |  | Minimum: 0 <br />Optional: \{\} <br /> |


#### UnnamedReleaseProfile



UnnamedReleaseProfile defines a release profile in Lidarr or Readarr, which
give release profiles no name: terms a release must or must not contain.



_Appears in:_

- [LidarrSpec](#lidarrspec)
- [ReadarrSpec](#readarrspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | enabled turns the profile on. A new profile is enabled unless this is<br />false. |  | Optional: \{\} <br /> |
| `required` _string array_ | required are terms a release must contain at least one of. A term between<br />slashes is a regular expression. |  | MaxItems: 100 <br />items:MaxLength: 256 <br />items:MinLength: 1 <br />Optional: \{\} <br /> |
| `ignored` _string array_ | ignored are terms a release must not contain. A term between slashes is a<br />regular expression. |  | MaxItems: 100 <br />items:MaxLength: 256 <br />items:MinLength: 1 <br />Optional: \{\} <br /> |
| `indexerName` _string_ | indexerName limits the profile to releases from one indexer, resolved by<br />name against the app on each reconciliation. Left out or empty, the profile<br />applies to every indexer. |  | MaxLength: 256 <br />Optional: \{\} <br /> |
| `tagLabels` _string array_ | tagLabels references tags by label, resolved against the app on each<br />reconciliation; the profile applies to artists or authors with any of<br />them. Left out, it applies to all of them. |  | MaxItems: 20 <br />items:MaxLength: 256 <br />items:Pattern: `^[a-zA-Z0-9-]+$` <br />Optional: \{\} <br /> |


#### ValueSource



ValueSource names where a value is read from.



_Appears in:_

- [ConfigField](#configfield)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `secretKeyRef` _[SecretKeyRef](#secretkeyref)_ | secretKeyRef reads the value from a key of a Secret in the resource's namespace. |  | Required: \{\} <br /> |


