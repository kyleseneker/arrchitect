package envtest

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	utilyaml "k8s.io/apimachinery/pkg/util/yaml"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
	"sigs.k8s.io/yaml"
)

const group = "arrchitect.dev/v1alpha1"

func TestSamplesApply(t *testing.T) {
	if os.Getenv("KUBEBUILDER_ASSETS") == "" {
		t.Skip("KUBEBUILDER_ASSETS unset; run via `make test`")
	}

	env := &envtest.Environment{
		CRDDirectoryPaths:     []string{filepath.Join("..", "..", "config", "crd", "bases")},
		ErrorIfCRDPathMissing: true,
	}
	cfg, err := env.Start()
	require.NoError(t, err, "starting control plane")
	t.Cleanup(func() { _ = env.Stop() })

	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme), "building scheme")
	c, err := client.New(cfg, client.Options{Scheme: scheme})
	require.NoError(t, err, "building client")

	ctx := context.Background()

	dirs := []string{"config/samples", "examples"}
	patterns := make([]string, 0, len(dirs))
	for _, dir := range dirs {
		patterns = append(patterns, filepath.Join("..", "..", dir, "*.yaml"))
	}

	applied := 0
	for _, pattern := range patterns {
		paths, err := filepath.Glob(pattern)
		require.NoError(t, err, "globbing %s", pattern)
		for _, path := range paths {
			// Each file gets its own namespace. Samples reuse names across files
			// and span several namespaces; isolating them keeps a collision from
			// masking a genuine schema rejection.
			ns := namespaceFor(path)
			require.NoError(t, c.Create(ctx, &corev1.Namespace{Name: ns}), "creating namespace %s", ns)
			for _, obj := range decode(t, path) {
				if obj.GetAPIVersion() != group {
					continue
				}
				obj.SetNamespace(ns)
				name := obj.GetKind() + "/" + obj.GetName()
				err := c.Create(ctx, obj, client.FieldValidation("Strict"))
				if !assert.NoError(t, err, "%s: applying %s", filepath.Base(path), name) {
					continue
				}
				applied++
			}
		}
	}
	t.Logf("applied %d resources", applied)
	require.NotZero(t, applied, "no resources applied; sample discovery is broken")
}

// namespaceFor derives a DNS-1123 namespace name from a manifest path.
func namespaceFor(path string) string {
	base := strings.TrimSuffix(filepath.Base(path), ".yaml")
	base = strings.ToLower(strings.ReplaceAll(base, "_", "-"))
	if parent := filepath.Base(filepath.Dir(path)); parent != "" {
		base = parent + "-" + base
	}
	if len(base) > 63 {
		base = base[:63]
	}
	return strings.Trim(base, "-")
}

func decode(t *testing.T, path string) []*unstructured.Unstructured {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err, "reading %s", path)
	var out []*unstructured.Unstructured
	reader := utilyaml.NewYAMLReader(bufio.NewReader(bytes.NewReader(data)))
	for {
		doc, err := reader.Read()
		if err != nil {
			break
		}
		if len(strings.TrimSpace(string(doc))) == 0 {
			continue
		}
		obj := &unstructured.Unstructured{}
		require.NoError(t, yaml.Unmarshal(doc, obj), "parsing %s", path)
		if obj.GetKind() == "" {
			continue
		}
		out = append(out, obj)
	}
	return out
}

// TestAdmissionRules checks what the API server accepts and rejects for the
// rules the CRDs carry: list keys, CEL rules, patterns and property limits.
func TestAdmissionRules(t *testing.T) {
	c := startAPIServerWith(t)
	const conn = `
  connection:
    url: http://app:8080
    apiKeySecretRef: {name: app, key: api-key}`
	ruleGroup := func(fields string) string {
		return `
  connection: {url: http://maintainerr:6246}
  ruleGroups:
    - {name: g, libraryName: L, sections: [{rules: [{firstValue: Plex.viewCount, action: EQUALS}]}], ` + fields + `}`
	}
	for i, tt := range []struct {
		name, kind, spec string
		rejected         string
	}{
		{name: "one delay profile without tags", kind: "Sonarr", spec: conn + `
  delayProfiles: [{tagLabels: [anime]}, {usenetDelay: 30}]`},
		{name: "two delay profiles without tags", kind: "Sonarr", spec: conn + `
  delayProfiles: [{usenetDelay: 30}, {tagLabels: []}]`,
			rejected: "only one delay profile can be without tags"},
		{name: "a cutoff naming a quality", kind: "Radarr", spec: conn + `
  qualityProfiles: [{name: HD, cutoff: Bluray-1080p, items: [{quality: {name: Bluray-1080p}}]}]`},
		{name: "a cutoff naming a group", kind: "Sonarr", spec: conn + `
  qualityProfiles: [{name: HD, cutoff: WEB, items: [{name: WEB, items: [{quality: {name: WEBDL-1080p}}]}]}]`},
		{name: "a cutoff its items lack", kind: "Lidarr", spec: conn + `
  qualityProfiles: [{name: HD, cutoff: FLAC, items: [{quality: {name: MP3-320}}]}]`,
			rejected: "cutoff must be a quality or group at the top level of items"},
		{name: "a cutoff inside a group", kind: "Readarr", spec: conn + `
  qualityProfiles: [{name: HD, cutoff: EPUB, items: [{name: Books, items: [{quality: {name: EPUB}}]}]}]`,
			rejected: "cutoff must be a quality or group at the top level of items"},
		{name: "a cutoff without items", kind: "Radarr", spec: conn + `
  qualityProfiles: [{name: HD, cutoff: Bluray-1080p}]`,
			rejected: "cutoff must be a quality or group at the top level of items"},
		{name: "duplicate notification names", kind: "Radarr", spec: conn + `
  notifications: [{name: Hook, implementation: Webhook}, {name: Hook, implementation: Discord}]`,
			rejected: "Duplicate value"},
		{name: "duplicate field names", kind: "SonarrIndexer", spec: `
  sonarrRef: {name: tv}
  name: x
  protocol: torrent
  implementation: Torznab
  fields: [{name: baseUrl, value: a}, {name: baseUrl, value: b}]`,
			rejected: "Duplicate value"},
		{name: "duplicate tag labels", kind: "SonarrIndexer", spec: `
  sonarrRef: {name: tv}
  name: x
  protocol: torrent
  implementation: Torznab
  tagLabels: [anime, anime]`,
			rejected: "Duplicate value"},
		{name: "a field with both value and valueFrom", kind: "SonarrIndexer", spec: `
  sonarrRef: {name: tv}
  name: x
  protocol: torrent
  implementation: Torznab
  fields: [{name: apiKey, value: a, valueFrom: {secretKeyRef: {name: s, key: k}}}]`,
			rejected: "must have at most 2 items"},
		{name: "a field with no value", kind: "SonarrIndexer", spec: `
  sonarrRef: {name: tv}
  name: x
  protocol: torrent
  implementation: Torznab
  fields: [{name: apiKey}]`,
			rejected: "spec.fields[0] in body should have at least 2 properties"},
		{name: "a field with a null value", kind: "SonarrIndexer", spec: `
  sonarrRef: {name: tv}
  name: x
  protocol: torrent
  implementation: Torznab
  fields: [{name: seedCriteria.seedRatio, value: null}]`,
			rejected: "spec.fields[0] in body should have at least 2 properties"},
		{name: "a field with an empty value", kind: "SonarrIndexer", spec: `
  sonarrRef: {name: tv}
  name: x
  protocol: torrent
  implementation: Torznab
  fields: [{name: seedCriteria.seedRatio, value: ""}]`},
		{name: "a tag label with a space", kind: "SonarrIndexer", spec: `
  sonarrRef: {name: tv}
  name: x
  protocol: torrent
  implementation: Torznab
  tagLabels: [Anime, "kids tv"]`,
			rejected: "should match"},
		{name: "an indexer naming its Sonarr by an invalid name", kind: "SonarrIndexer", spec: `
  sonarrRef: {name: TV_Shows}
  name: x
  protocol: torrent
  implementation: Torznab`,
			rejected: "should match"},
		{name: "an indexer that names no Sonarr", kind: "SonarrIndexer", spec: `
  name: x
  protocol: torrent
  implementation: Torznab`,
			rejected: "sonarrRef: Required value"},
		{name: "an unknown deletion policy", kind: "SonarrDownloadClient", spec: `
  sonarrRef: {name: tv}
  deletionPolicy: keep
  name: x
  protocol: torrent
  implementation: QBittorrent
  host: qbittorrent
  port: 8080`,
			rejected: "Unsupported value"},
		{name: "an interval under 30s", kind: "Sonarr", spec: conn + `
  reconcile: {intervalSeconds: 10}`,
			rejected: "should be greater than or equal to 30"},
		{name: "delete in observe mode", kind: "Sonarr", spec: conn + `
  reconcile: {deletionPolicy: Delete, driftPolicy: Observe}`,
			rejected: "deletionPolicy Delete conflicts with driftPolicy Observe"},
		{name: "the policies' spelling from before 0.12", kind: "Sonarr", spec: conn + `
  reconcile: {driftPolicy: observe, deletionPolicy: orphan}`},
		{name: "delete in observe mode, spelled as before 0.12", kind: "Sonarr", spec: conn + `
  reconcile: {deletionPolicy: delete, driftPolicy: Observe}`,
			rejected: "deletionPolicy Delete conflicts with driftPolicy Observe"},
		{name: "a URL without a scheme", kind: "Sonarr", spec: `
  connection:
    url: sonarr:8989
    apiKeySecretRef: {name: app, key: api-key}`,
			rejected: "should match '^https?://'"},
		{name: "a Radarr quality profile language", kind: "Radarr", spec: conn + `
  qualityProfiles: [{name: HD, language: English}]`},
		{name: "a Sonarr quality profile language", kind: "Sonarr", spec: conn + `
  qualityProfiles: [{name: HD, language: English}]`,
			rejected: "only Radarr quality profiles take a language"},
		{name: "a quality named without its ID", kind: "Sonarr", spec: conn + `
  qualityProfiles:
    - name: HD
      items: [{quality: {name: Bluray-1080p}}, {name: WEB, items: [{quality: {name: WEBDL-1080p}}]}]`},
		{name: "a quality profile item with both a name and a quality", kind: "Sonarr", spec: conn + `
  qualityProfiles: [{name: HD, items: [{name: WEB, quality: {name: WEBDL-1080p}}]}]`,
			rejected: "exactly one of the fields in [name quality] must be set"},
		{name: "a quality with only an ID", kind: "Sonarr", spec: conn + `
  qualityProfiles: [{name: HD, items: [{quality: {id: 7}}]}]`,
			rejected: "Required value"},
		{name: "Lidarr release profiles", kind: "Lidarr", spec: conn + `
  releaseProfiles:
    - {required: [FLAC], indexerName: Geek, tagLabels: [lossless]}
    - {required: [FLAC]}
    - {ignored: [MP3], enabled: false}`},
		{name: "two Readarr release profiles that hold the same", kind: "Readarr", spec: conn + `
  releaseProfiles: [{required: [EPUB], ignored: [PDF]}, {required: [EPUB], ignored: [PDF], enabled: false}]`,
			rejected: "two release profiles have the same terms, indexer and tags"},
		{name: "two Lidarr release profiles that differ only by an empty indexer", kind: "Lidarr", spec: conn + `
  releaseProfiles: [{required: [FLAC]}, {required: [FLAC], indexerName: ""}]`,
			rejected: "two release profiles have the same terms, indexer and tags"},
		{name: "Sonarr settings cleared", kind: "Sonarr", spec: conn + `
  mediaManagement: {useScriptImport: false, scriptImportPath: ""}
  naming: {customColonReplacementFormat: ""}
  releaseProfiles: [{name: No x265, ignored: [x265], indexerName: ""}]`},
		{name: "Radarr settings cleared", kind: "Radarr", spec: conn + `
  mediaManagement: {scriptImportPath: ""}
  indexerConfig: {whitelistedHardcodedSubs: ""}`},
		{name: "Lidarr settings cleared", kind: "Lidarr", spec: conn + `
  mediaManagement: {scriptImportPath: ""}
  metadataProvider: {metadataSource: ""}`},
		{name: "Readarr's metadata source cleared", kind: "Readarr", spec: conn + `
  development: {metadataSource: ""}`},
		{name: "script import on without a script", kind: "Sonarr", spec: conn + `
  mediaManagement: {useScriptImport: true, scriptImportPath: ""}`,
			rejected: "useScriptImport needs a scriptImportPath"},
		{name: "an indexer that names no download client", kind: "SonarrIndexer", spec: `
  sonarrRef: {name: tv}
  name: x
  protocol: torrent
  implementation: Torznab
  downloadClientName: ""`},
		{name: "a Deluge without a category or URL base", kind: "SonarrDownloadClient", spec: `
  sonarrRef: {name: tv}
  name: x
  protocol: torrent
  implementation: Deluge
  host: deluge
  port: 8112
  urlBase: ""
  category: ""`},
		{name: "a qBittorrent with an empty category", kind: "SonarrDownloadClient", spec: `
  sonarrRef: {name: tv}
  name: x
  protocol: torrent
  implementation: QBittorrent
  host: qbittorrent
  port: 8080
  category: ""`,
			rejected: "qBittorrent, SABnzbd, NZBGet, NZBVortex, rTorrent and uTorrent need a category"},
		{name: "a qBittorrent reference with an empty category", kind: "LidarrDownloadClient", spec: `
  lidarrRef: {name: music}
  name: x
  appRef: {kind: QBittorrent, name: qbittorrent}
  category: ""`,
			rejected: "rTorrent and uTorrent need a category"},
		{name: "an NZBGet with an empty category", kind: "RadarrDownloadClient", spec: `
  radarrRef: {name: movies}
  name: x
  protocol: usenet
  implementation: Nzbget
  host: nzbget
  port: 6789
  category: ""`,
			rejected: "rTorrent and uTorrent need a category"},
		{name: "a SABnzbd reference with an empty category", kind: "ReadarrDownloadClient", spec: `
  readarrRef: {name: books}
  name: x
  appRef: {kind: Sabnzbd, name: sabnzbd}
  category: ""`,
			rejected: "rTorrent and uTorrent need a category"},
		{name: "Prowlarr download clients with an empty category", kind: "Prowlarr", spec: conn + `
  downloadClients:
    - {name: qBittorrent, appRef: {kind: QBittorrent, name: qbittorrent}, category: ""}
    - {name: Deluge, implementation: Deluge, protocol: torrent, host: deluge, port: 8112, urlBase: "", category: ""}`},
		{name: "a Prowlarr SABnzbd with an empty category", kind: "Prowlarr", spec: conn + `
  downloadClients:
    - {name: SABnzbd, implementation: Sabnzbd, protocol: usenet, host: sabnzbd, port: 8080, category: ""}`,
			rejected: "rTorrent and uTorrent need a category"},
		{name: "a Lidarr release profile without terms", kind: "Lidarr", spec: conn + `
  releaseProfiles: [{indexerName: Geek}]`,
			rejected: "set required, ignored or both"},
		{name: "a symbolic folder mode", kind: "Sonarr", spec: conn + `
  mediaManagement: {chmodFolder: rwxr-xr-x}`,
			rejected: "should match '^[0-7]{3,4}$'"},
		{name: "a Lidarr root folder without profiles", kind: "Lidarr", spec: conn + `
  rootFolders: [{path: /music}]`,
			rejected: "rootFolders[0].defaultMetadataProfileName: Required value"},
		{name: "a Lidarr root folder", kind: "Lidarr", spec: conn + `
  rootFolders:
    - {path: /music, name: Music, defaultQualityProfileName: Any, defaultMetadataProfileName: Standard,
       defaultMonitorOption: latest, defaultNewItemMonitorOption: new, defaultTagLabels: [flac]}`},
		{name: "a Sonarr root folder with Lidarr's profiles", kind: "Sonarr", spec: conn + `
  rootFolders: [{path: /tv, defaultQualityProfileName: Any}]`,
			rejected: `unknown field "spec.rootFolders[0].defaultQualityProfileName"`},
		{name: "Jellyfin branding and scheduled tasks", kind: "Jellyfin", spec: `
  connection: {url: http://jellyfin:8096}
  adminUser:
    usernameSecretRef: {name: app, key: username}
    passwordSecretRef: {name: app, key: password}
  branding: {loginDisclaimer: Members only, splashscreenEnabled: true}
  scheduledTasks:
    - key: RefreshLibrary
      triggers: [{type: IntervalTrigger, intervalMinutes: 720}]
    - key: RefreshChapterImages
      triggers: [{type: WeeklyTrigger, timeOfDay: "03:30", dayOfWeek: Sunday, maxRuntimeHours: 4}]
    - key: CleanCache
      triggers: []`},
		{name: "a Jellyfin daily trigger without a time", kind: "Jellyfin", spec: `
  connection: {url: http://jellyfin:8096}
  adminUser:
    usernameSecretRef: {name: app, key: username}
    passwordSecretRef: {name: app, key: password}
  scheduledTasks: [{key: RefreshLibrary, triggers: [{type: DailyTrigger}]}]`,
			rejected: "timeOfDay goes with a DailyTrigger or WeeklyTrigger"},
		{name: "a Jellyfin interval trigger with a day", kind: "Jellyfin", spec: `
  connection: {url: http://jellyfin:8096}
  adminUser:
    usernameSecretRef: {name: app, key: username}
    passwordSecretRef: {name: app, key: password}
  scheduledTasks: [{key: RefreshLibrary, triggers: [{type: IntervalTrigger, intervalMinutes: 60, dayOfWeek: Monday}]}]`,
			rejected: "dayOfWeek goes with a WeeklyTrigger"},
		{name: "a Jellyfin startup trigger with an interval", kind: "Jellyfin", spec: `
  connection: {url: http://jellyfin:8096}
  adminUser:
    usernameSecretRef: {name: app, key: username}
    passwordSecretRef: {name: app, key: password}
  scheduledTasks: [{key: RefreshLibrary, triggers: [{type: StartupTrigger, intervalMinutes: 60}]}]`,
			rejected: "intervalMinutes goes with an IntervalTrigger"},
		{name: "a Jellyfin trigger time past midnight", kind: "Jellyfin", spec: `
  connection: {url: http://jellyfin:8096}
  adminUser:
    usernameSecretRef: {name: app, key: username}
    passwordSecretRef: {name: app, key: password}
  scheduledTasks: [{key: RefreshLibrary, triggers: [{type: DailyTrigger, timeOfDay: "24:00"}]}]`,
			rejected: "should match"},
		{name: "a Jellyfin task left to run by hand", kind: "Jellyfin", spec: `
  connection: {url: http://jellyfin:8096}
  adminUser:
    usernameSecretRef: {name: app, key: username}
    passwordSecretRef: {name: app, key: password}
  scheduledTasks: [{key: RefreshLibrary}]`},
		{name: "prune on Jellyfin", kind: "Jellyfin", spec: `
  connection: {url: http://jellyfin:8096}
  adminUser:
    usernameSecretRef: {name: app, key: username}
    passwordSecretRef: {name: app, key: password}
  reconcile: {prune: true}`,
			rejected: "Jellyfin doesn't support prune"},
		{name: "deletionPolicy Delete on Jellyfin", kind: "Jellyfin", spec: `
  connection: {url: http://jellyfin:8096}
  adminUser:
    usernameSecretRef: {name: app, key: username}
    passwordSecretRef: {name: app, key: password}
  reconcile: {deletionPolicy: Delete}`,
			rejected: "Jellyfin doesn't support deletionPolicy Delete"},
		{name: "Jellyfin fetchers for the types a library holds", kind: "Jellyfin", spec: `
  connection: {url: http://jellyfin:8096}
  adminUser:
    usernameSecretRef: {name: app, key: username}
    passwordSecretRef: {name: app, key: password}
  libraries:
    - name: Shows
      collectionType: tvshows
      paths: [/tv]
      subtitleFetchers: [Open Subtitles]
      typeOptions:
        - {type: Series, metadataFetchers: [TheTVDB, TheMovieDb]}
        - {type: Episode, imageFetchers: [Screen Grabber]}
    - name: Everything
      collectionType: mixed
      paths: [/other]
      typeOptions: [{type: Movie, imageFetchers: [TheMovieDb]}]`},
		{name: "Jellyfin settings and fetchers set empty", kind: "Jellyfin", spec: `
  connection: {url: http://jellyfin:8096}
  adminUser:
    usernameSecretRef: {name: app, key: username}
    passwordSecretRef: {name: app, key: password}
  server: {serverName: ""}
  encoding: {qsvDevice: ""}
  libraries:
    - name: Music
      collectionType: music
      paths: [/music]
      preferredMetadataLanguage: ""
      metadataCountryCode: ""
      delimiterWhitelist: []
      subtitleFetchers: []
      lyricFetchers: []
      mediaSegmentProviders: []
      localMetadataReaders: []
      typeOptions: [{type: Audio, metadataFetchers: []}, {type: MusicAlbum, imageFetchers: []}]`},
		{name: "a Jellyfin library without tag delimiters", kind: "Jellyfin", spec: `
  connection: {url: http://jellyfin:8096}
  adminUser:
    usernameSecretRef: {name: app, key: username}
    passwordSecretRef: {name: app, key: password}
  libraries: [{name: Music, collectionType: music, paths: [/music], customTagDelimiters: []}]`,
			rejected: "should have at least 1 items"},
		{name: "Jellyfin movie fetchers in a TV library", kind: "Jellyfin", spec: `
  connection: {url: http://jellyfin:8096}
  adminUser:
    usernameSecretRef: {name: app, key: username}
    passwordSecretRef: {name: app, key: password}
  libraries:
    - name: Shows
      collectionType: tvshows
      paths: [/tv]
      typeOptions: [{type: Movie, metadataFetchers: [TheMovieDb]}]`,
			rejected: "typeOptions names a type the library's collectionType doesn't hold"},
		{name: "Jellyfin type options without fetchers", kind: "Jellyfin", spec: `
  connection: {url: http://jellyfin:8096}
  adminUser:
    usernameSecretRef: {name: app, key: username}
    passwordSecretRef: {name: app, key: password}
  libraries: [{name: Movies, collectionType: movies, paths: [/movies], typeOptions: [{type: Movie}]}]`,
			rejected: "set metadataFetchers, imageFetchers or both"},
		{name: "qBittorrent banned addresses", kind: "QBittorrent", spec: `
  connection:
    url: http://qbittorrent:8080
    usernameSecretRef: {name: app, key: username}
    passwordSecretRef: {name: app, key: password}
  preferences: {bannedIps: [10.0.0.2, "2001:db8::1"], proxyType: SOCKS5, proxyPort: 1080}`},
		{name: "a qBittorrent banned subnet", kind: "QBittorrent", spec: `
  connection:
    url: http://qbittorrent:8080
    usernameSecretRef: {name: app, key: username}
    passwordSecretRef: {name: app, key: password}
  preferences: {bannedIps: [10.0.0.0/8]}`,
			rejected: "bannedIps holds IP addresses"},
		{name: "qBittorrent RSS feeds and rules", kind: "QBittorrent", spec: `
  connection:
    url: http://qbittorrent:8080
    usernameSecretRef: {name: app, key: username}
    passwordSecretRef: {name: app, key: password}
  preferences: {rssProcessingEnabled: true, rssAutoDownloadingEnabled: true, rssRefreshInterval: 30}
  rssFeeds:
    - {name: 'Anime\SubsPlease', url: "https://subsplease.example/rss"}
    - {name: Shows, url: "https://shows.example/rss"}
  rssRules:
    - name: Show
      affectedFeeds: ["https://shows.example/rss"]
      mustContain: Show 1080p
      smartFilter: true
      torrentParams: {category: tv, tags: [rss], contentLayout: Subfolder}`},
		{name: "a qBittorrent RSS feed path ending in a backslash", kind: "QBittorrent", spec: `
  connection:
    url: http://qbittorrent:8080
    usernameSecretRef: {name: app, key: username}
    passwordSecretRef: {name: app, key: password}
  rssFeeds: [{name: 'Anime\', url: "https://subsplease.example/rss"}]`,
			rejected: "should match"},
		{name: "a qBittorrent RSS refresh interval of 0", kind: "QBittorrent", spec: `
  connection:
    url: http://qbittorrent:8080
    usernameSecretRef: {name: app, key: username}
    passwordSecretRef: {name: app, key: password}
  preferences: {rssRefreshInterval: 0}`,
			rejected: "should be greater than or equal to 1"},
		{name: "empty RSS rule torrent params", kind: "QBittorrent", spec: `
  connection:
    url: http://qbittorrent:8080
    usernameSecretRef: {name: app, key: username}
    passwordSecretRef: {name: app, key: password}
  rssRules: [{name: Show, torrentParams: {}}]`},
		{name: "qBittorrent lists cleared", kind: "QBittorrent", spec: `
  connection:
    url: http://qbittorrent:8080
    usernameSecretRef: {name: app, key: username}
    passwordSecretRef: {name: app, key: password}
  preferences: {webUiReverseProxiesList: [], excludedFileNames: [], rssSmartEpisodeFilters: []}`},
		{name: "an empty qBittorrent domain list", kind: "QBittorrent", spec: `
  connection:
    url: http://qbittorrent:8080
    usernameSecretRef: {name: app, key: username}
    passwordSecretRef: {name: app, key: password}
  preferences: {webUiDomainList: []}`,
			rejected: "use * to accept any"},
		{name: "qBittorrent settings cleared", kind: "QBittorrent", spec: `
  connection:
    url: http://qbittorrent:8080
    usernameSecretRef: {name: app, key: username}
    passwordSecretRef: {name: app, key: password}
  preferences: {bannedIps: [], addTrackers: [], addTrackersUrl: "", bypassAuthSubnetWhitelist: ""}
  categories: [{name: tv, savePath: ""}]`},
		{name: "a qBittorrent web UI port out of range", kind: "QBittorrent", spec: `
  connection:
    url: http://qbittorrent:8080
    usernameSecretRef: {name: app, key: username}
    passwordSecretRef: {name: app, key: password}
  preferences: {webUiPort: 70000}`,
			rejected: "should be less than or equal to 65535"},
		{name: "Bazarr search tuning and profile filters", kind: "Bazarr", spec: conn + `
  general: {adaptiveSearchingDelay: 2w, adaptiveSearchingDelta: 3d, daysToUpgradeSubs: 30, upgradeFrequency: 876000,
    seriesTagEnabled: true, removeProfileTags: [no-subs]}
  languages:
    profiles:
      - profileId: 1
        name: English
        items: [{language: en}, {language: es, audioOnlyInclude: true}]
        cutoff: "en:hi"
        mustContain: [WEB]
        tag: english`},
		{name: "Bazarr settings cleared", kind: "Bazarr", spec: conn + `
  general: {seriesDefaultProfileName: "", movieDefaultProfileName: "", subfolderCustom: "", postprocessingCmd: ""}
  sonarr: {host: sonarr, port: 8989, baseUrl: "", apiKeySecretRef: {name: app, key: api-key}}
  jellyfin: {appRef: {kind: Jellyfin, name: jellyfin}, movieLibraryNames: [], seriesLibraryNames: []}
  languages:
    profiles: [{profileId: 1, name: English, items: [{language: en}], tag: ""}]`},
		{name: "a Bazarr provider named general", kind: "Bazarr", spec: conn + `
  providers: [{name: podnapisi}, {name: general}]`,
			rejected: "auth and general are Bazarr's own settings"},
		{name: "a Bazarr provider named auth", kind: "Bazarr", spec: conn + `
  providers: [{name: auth, settings: [{name: type, value: basic}]}]`,
			rejected: "auth and general are Bazarr's own settings"},
		{name: "a Bazarr upgrade frequency Bazarr refuses", kind: "Bazarr", spec: conn + `
  general: {upgradeFrequency: 8}`,
			rejected: "Unsupported value"},
		{name: "a Bazarr profile item both excluded and included by audio", kind: "Bazarr", spec: conn + `
  languages:
    profiles: [{profileId: 1, name: English, items: [{language: en, audioExclude: true, audioOnlyInclude: true}]}]`,
			rejected: "audioExclude and audioOnlyInclude can't both be true"},
		{name: "a Bazarr profile tag with capitals", kind: "Bazarr", spec: conn + `
  languages:
    profiles: [{profileId: 1, name: English, items: [{language: en}], tag: English}]`},
		{name: "a Bazarr profile tag with an underscore", kind: "Bazarr", spec: conn + `
  languages:
    profiles: [{profileId: 1, name: English, items: [{language: en}], tag: en_subs}]`,
			rejected: "should match"},
		{name: "two Bazarr profiles with one ID", kind: "Bazarr", spec: conn + `
  languages:
    profiles:
      - {profileId: 1, name: English, items: [{language: en}]}
      - {profileId: 1, name: Spanish, items: [{language: es}]}`,
			rejected: "Duplicate value"},
		{name: "a Bazarr profile ID of 0", kind: "Bazarr", spec: conn + `
  languages:
    profiles: [{profileId: 0, name: English, items: [{language: en}]}]`,
			rejected: "should be greater than or equal to 1"},
		{name: "two Bazarr profiles with one name", kind: "Bazarr", spec: conn + `
  languages:
    profiles:
      - {profileId: 1, name: English, items: [{language: en}]}
      - {profileId: 2, name: English, items: [{language: en, hi: true}]}`},
		{name: "SABnzbd login, quota and duplicate handling", kind: "Sabnzbd", spec: conn + `
  general: {duplicateDetection: tag, smartDuplicateDetection: pause, preQueueScript: check.sh}
  servers: [{name: Primary, host: news.example.com, port: 563, timeout: 20, sslCiphers: AES128}]
  login: {usernameSecretRef: {name: app, key: username}, passwordSecretRef: {name: app, key: password}}
  quota: {size: 1.5T, period: week, resetDay: 7, resetTime: "3:00", resume: true}`},
		{name: "SABnzbd settings cleared", kind: "Sabnzbd", spec: conn + `
  general: {bandwidthMax: "", permissions: "", downloadFree: "", completeFree: ""}
  folders: {nzbBackupDir: "", scriptDir: ""}
  servers: [{name: Primary, host: news.example.com, port: 563, sslCiphers: ""}]
  categories: [{name: tv, dir: ""}]`},
		{name: "an empty SABnzbd complete folder", kind: "Sabnzbd", spec: conn + `
  folders: {completeDir: ""}`,
			rejected: "should be at least 1 chars long"},
		{name: "SABnzbd categories with different names", kind: "Sabnzbd", spec: conn + `
  categories: [{name: tv}, {name: TV-4K}, {name: movies}]`},
		{name: "SABnzbd categories that differ only in capitals", kind: "Sabnzbd", spec: conn + `
  categories: [{name: tv}, {name: movies}, {name: TV}]`,
			rejected: "SABnzbd keeps category names in lowercase"},
		{name: "a SABnzbd quota without a size", kind: "Sabnzbd", spec: conn + `
  quota: {period: month}`,
			rejected: "size is required unless enable is false"},
		{name: "a turned-off SABnzbd quota", kind: "Sabnzbd", spec: conn + `
  quota: {enable: false}`},
		{name: "a weekly SABnzbd quota on day 8", kind: "Sabnzbd", spec: conn + `
  quota: {size: 500G, period: week, resetDay: 8}`,
			rejected: "a weekly quota resets on day 1 (Monday) to 7"},
		{name: "a SABnzbd quota size SABnzbd reads as nothing", kind: "Sabnzbd", spec: conn + `
  quota: {size: 500GB}`,
			rejected: "should match"},
		{name: "a SABnzbd server timeout SABnzbd raises to 20", kind: "Sabnzbd", spec: conn + `
  servers: [{name: Primary, host: news.example.com, port: 563, timeout: 10}]`,
			rejected: "should be greater than or equal to 20"},
		{name: "Plex network lists cleared", kind: "Plex", spec: `
  connection:
    url: http://plex:32400
    tokenSecretRef: {name: app, key: token}
  network: {allowedNetworks: "", customServerAccessUrls: ""}`},
		{name: "prune on Plex", kind: "Plex", spec: `
  connection:
    url: http://plex:32400
    tokenSecretRef: {name: app, key: token}
  reconcile: {prune: true}`,
			rejected: "Plex doesn't support prune"},
		{name: "deletionPolicy Delete on Plex", kind: "Plex", spec: `
  connection:
    url: http://plex:32400
    tokenSecretRef: {name: app, key: token}
  reconcile: {deletionPolicy: Delete}`,
			rejected: "Plex doesn't support deletionPolicy Delete"},
		{name: "deletionPolicy delete on Plex, spelled as before 0.12", kind: "Plex", spec: `
  connection:
    url: http://plex:32400
    tokenSecretRef: {name: app, key: token}
  reconcile: {deletionPolicy: delete}`,
			rejected: "Plex doesn't support deletionPolicy Delete"},
		{name: "Seerr with both auths", kind: "Seerr", spec: `
  connection:
    url: http://seerr:5055
    apiKeySecretRef: {name: app, key: api-key}
  jellyfinAuth:
    host: jellyfin
    port: 8096
    usernameSecretRef: {name: app, key: username}
    passwordSecretRef: {name: app, key: password}
  plexAuth:
    host: plex
    tokenSecretRef: {name: app, key: token}`,
			rejected: "jellyfinAuth and plexAuth are mutually exclusive"},
		{name: "a Prowlarr download client by reference", kind: "Prowlarr", spec: conn + `
  downloadClients: [{name: qBittorrent, appRef: {kind: QBittorrent, name: qbittorrent}, category: prowlarr}]`},
		{name: "a Prowlarr download client by reference and host", kind: "Prowlarr", spec: conn + `
  downloadClients: [{name: qBittorrent, appRef: {kind: QBittorrent, name: qbittorrent}, host: qbittorrent}]`,
			rejected: "set appRef, or implementation, protocol, host and port, not both"},
		{name: "a Prowlarr download client with its host in fields", kind: "Prowlarr", spec: conn + `
  downloadClients:
    - {name: qBittorrent, implementation: QBittorrent, protocol: torrent, fields: [{name: host, value: qbittorrent}]}`,
			rejected: "set appRef, or implementation, protocol, host and port, not both"},
		{name: "a Prowlarr download client referring to Sonarr", kind: "Prowlarr", spec: conn + `
  downloadClients: [{name: Sonarr, appRef: {kind: Sonarr, name: sonarr}}]`,
			rejected: "a download client refers to a QBittorrent or Sabnzbd"},
		{name: "a Prowlarr proxy without its contract", kind: "Prowlarr", spec: conn + `
  proxies: [{name: FlareSolverr, implementation: FlareSolverr, host: "http://flaresolverr:8191/"}]`},
		{name: "a Prowlarr application by reference", kind: "Prowlarr", spec: conn + `
  applications: [{name: Sonarr, appRef: {kind: Sonarr, name: sonarr}}]`},
		{name: "a Prowlarr application by reference and address", kind: "Prowlarr", spec: conn + `
  applications: [{name: Sonarr, appRef: {kind: Sonarr, name: sonarr}, baseUrl: http://sonarr:8989}]`,
			rejected: "set appRef, or implementation, baseUrl and apiKeySecretRef, not both"},
		{name: "a Prowlarr application address without a scheme", kind: "Prowlarr", spec: conn + `
  applications: [{name: Sonarr, implementation: Sonarr, baseUrl: "sonarr:8989", apiKeySecretRef: {name: app, key: k}}]`,
			rejected: "should match"},
		{name: "a Prowlarr application with neither", kind: "Prowlarr", spec: conn + `
  applications: [{name: Sonarr, implementation: Sonarr}]`,
			rejected: "set appRef, or implementation, baseUrl and apiKeySecretRef, not both"},
		{name: "anime categories on a Sonarr application", kind: "Prowlarr", spec: conn + `
  applications:
    - {name: Sonarr, appRef: {kind: Sonarr, name: sonarr}, animeSyncCategories: [5070]}
    - name: Anime
      implementation: Sonarr
      baseUrl: "http://anime:8989"
      apiKeySecretRef: {name: app, key: k}
      syncAnimeStandardFormatSearch: false`},
		{name: "anime categories on a Radarr application", kind: "Prowlarr", spec: conn + `
  applications: [{name: Radarr, appRef: {kind: Radarr, name: radarr}, animeSyncCategories: [5070]}]`,
			rejected: "animeSyncCategories and syncAnimeStandardFormatSearch are for Sonarr applications"},
		{name: "notifications to Jellyfin and Plex by reference", kind: "Sonarr", spec: conn + `
  notifications:
    - name: Jellyfin
      appRef: {kind: Jellyfin, name: jellyfin}
      onDownload: true
      fields: [{name: updateLibrary, value: true}]
    - {name: Plex, appRef: {kind: Plex, name: plex}}`},
		{name: "a notification by reference and implementation", kind: "Radarr", spec: conn + `
  notifications: [{name: Jellyfin, appRef: {kind: Jellyfin, name: jellyfin}, implementation: MediaBrowser}]`,
			rejected: "set appRef, or implementation, not both"},
		{name: "a notification with neither", kind: "Lidarr", spec: conn + `
  notifications: [{name: Discord}]`,
			rejected: "set appRef, or implementation, not both"},
		{name: "a notification referring to Sonarr", kind: "Radarr", spec: conn + `
  notifications: [{name: Sonarr, appRef: {kind: Sonarr, name: sonarr}}]`,
			rejected: "a notification refers to a Jellyfin or Plex"},
		{name: "a Readarr notification to Plex by reference", kind: "Readarr", spec: conn + `
  notifications: [{name: Plex, appRef: {kind: Plex, name: plex}}]`},
		{name: "a Readarr notification to Jellyfin by reference", kind: "Readarr", spec: conn + `
  notifications: [{name: Jellyfin, appRef: {kind: Jellyfin, name: jellyfin}}]`,
			rejected: "Readarr has no Jellyfin notification"},
		{name: "a Sonarr import list", kind: "Sonarr", spec: conn + `
  importLists:
    - {name: Trakt, implementation: TraktListImport, enableAutomaticAdd: false, searchForMissingEpisodes: true,
       shouldMonitor: pilot, monitorNewItems: none, seriesType: anime, seasonFolder: true}`},
		{name: "a Sonarr import list with Radarr's name for searching", kind: "Sonarr", spec: conn + `
  importLists: [{name: Trakt, implementation: TraktListImport, searchOnAdd: true}]`,
			rejected: `unknown field "spec.importLists[0].searchOnAdd"`},
		{name: "a Radarr import list", kind: "Radarr", spec: conn + `
  importLists:
    - {name: Trakt, implementation: TraktListImport, enableAuto: false, searchOnAdd: true, monitor: movieAndCollection,
       minimumAvailability: released}`},
		{name: "a Sonarr import list with Radarr's switch", kind: "Sonarr", spec: conn + `
  importLists: [{name: Trakt, implementation: TraktListImport, enabled: true}]`,
			rejected: `unknown field "spec.importLists[0].enabled"`},
		{name: "a Sonarr import list with Radarr's availability", kind: "Sonarr", spec: conn + `
  importLists: [{name: Trakt, implementation: TraktListImport, minimumAvailability: released}]`,
			rejected: `unknown field "spec.importLists[0].minimumAvailability"`},
		{name: "a Sonarr import list monitoring only new seasons", kind: "Sonarr", spec: conn + `
  importLists: [{name: Trakt, implementation: TraktListImport, monitorNewItems: new}]`,
			rejected: `supported values: "all", "none"`},
		{name: "a Radarr import list with Sonarr's series type", kind: "Radarr", spec: conn + `
  importLists: [{name: Trakt, implementation: TraktListImport, seriesType: anime}]`,
			rejected: `unknown field "spec.importLists[0].seriesType"`},
		{name: "a Radarr import list monitored as in Sonarr", kind: "Radarr", spec: conn + `
  importLists: [{name: Trakt, implementation: TraktListImport, monitor: all}]`,
			rejected: `supported values: "movieOnly", "movieAndCollection", "none"`},
		{name: "a Lidarr import list", kind: "Lidarr", spec: conn + `
  importLists:
    - {name: Spotify, implementation: SpotifyPlaylist, shouldSearch: false, shouldMonitor: specificAlbum,
       monitorNewItems: new, shouldMonitorExisting: false, metadataProfileName: Standard}`},
		{name: "a Readarr import list monitored as in Lidarr", kind: "Readarr", spec: conn + `
  importLists: [{name: Goodreads, implementation: GoodreadsBookshelf, shouldMonitor: entireArtist}]`,
			rejected: `supported values: "entireAuthor", "specificBook", "none"`},
		{name: "an import list with an order", kind: "Radarr", spec: conn + `
  importLists: [{name: Trakt, implementation: TraktListImport, listOrder: 1}]`,
			rejected: `unknown field "spec.importLists[0].listOrder"`},
		{name: "a Sonarr notification with Radarr's event", kind: "Sonarr", spec: conn + `
  notifications: [{name: Discord, implementation: Discord, onMovieAdded: true}]`,
			rejected: `unknown field "spec.notifications[0].onMovieAdded"`},
		{name: "a Lidarr notification with Sonarr's import event", kind: "Lidarr", spec: conn + `
  notifications: [{name: Discord, implementation: Discord, onDownload: true}]`,
			rejected: `unknown field "spec.notifications[0].onDownload"`},
		{name: "a Prowlarr notification", kind: "Prowlarr", spec: conn + `
  notifications:
    - {name: Discord, implementation: Discord, onGrab: true, includeManualGrabs: true, onHealthRestored: true}`},
		{name: "a Prowlarr notification without an implementation", kind: "Prowlarr", spec: conn + `
  notifications: [{name: Discord}]`,
			rejected: "implementation is required"},
		{name: "a Prowlarr notification by reference", kind: "Prowlarr", spec: conn + `
  notifications: [{name: Plex, implementation: PlexServer, appRef: {kind: Plex, name: plex}}]`,
			rejected: `unknown field "spec.notifications[0].appRef"`},
		{name: "a Radarr import list turned off", kind: "Radarr", spec: conn + `
  importLists: [{name: Trakt, implementation: TraktListImport, enabled: false}]`},
		{name: "a Sonarr auto tag", kind: "Sonarr", spec: conn + `
  autoTags:
    - name: Anime HD
      removeTagsAutomatically: true
      tagLabels: [anime-hd]
      specifications:
        - {name: Profile, implementation: QualityProfileSpecification, required: true, qualityProfileName: HD-1080p}
        - {name: Tagged, implementation: TagSpecification, tagLabel: anime}
        - {name: Genre, implementation: GenreSpecification, fields: [{name: value, value: [Anime]}]}`},
		{name: "an auto tag condition with a value from a Secret", kind: "Lidarr", spec: conn + `
  autoTags:
    - name: x
      tagLabels: [a]
      specifications:
        - name: Genre
          implementation: GenreSpecification
          fields: [{name: value, valueFrom: {secretKeyRef: {name: s, key: k}}}]`,
			rejected: `unknown field "spec.autoTags[0].specifications[0].fields[0].valueFrom"`},
		{name: "a custom format condition with a value from a Secret", kind: "Radarr", spec: conn + `
  customFormats:
    - name: x265
      specifications:
        - name: Title
          implementation: ReleaseTitleSpecification
          fields: [{name: value, valueFrom: {secretKeyRef: {name: s, key: k}}}]`,
			rejected: `unknown field "spec.customFormats[0].specifications[0].fields[0].valueFrom"`},
		{name: "a custom format condition with a null value", kind: "Sonarr", spec: conn + `
  customFormats:
    - name: x265
      specifications: [{name: Title, implementation: ReleaseTitleSpecification, fields: [{name: value, value: null}]}]`,
			rejected: "fields[0].value: Required value"},
		{name: "an auto tag naming a profile on a tag condition", kind: "Radarr", spec: conn + `
  autoTags:
    - name: x
      tagLabels: [a]
      specifications: [{name: t, implementation: TagSpecification, qualityProfileName: HD}]`,
			rejected: "qualityProfileName is for a QualityProfileSpecification"},
		{name: "an auto tag naming a tag on a profile condition", kind: "Sonarr", spec: conn + `
  autoTags:
    - name: x
      tagLabels: [a]
      specifications: [{name: t, implementation: QualityProfileSpecification, tagLabel: anime}]`,
			rejected: "tagLabel is for a TagSpecification"},
		{name: "an auto tag naming a metadata profile on a tag condition", kind: "Lidarr", spec: conn + `
  autoTags:
    - name: x
      tagLabels: [a]
      specifications: [{name: t, implementation: TagSpecification, metadataProfileName: Standard}]`,
			rejected: "metadataProfileName is for a MetadataProfileSpecification"},
		{name: "a Lidarr auto tag naming a metadata profile", kind: "Lidarr", spec: conn + `
  autoTags:
    - name: x
      tagLabels: [a]
      specifications: [{name: m, implementation: MetadataProfileSpecification, metadataProfileName: Standard}]`},
		{name: "an auto tag without tags", kind: "Sonarr", spec: conn + `
  autoTags: [{name: x, specifications: [{name: m, implementation: MonitoredSpecification}]}]`,
			rejected: "tagLabels: Required value"},
		{name: "an auto tag without conditions", kind: "Sonarr", spec: conn + `
  autoTags: [{name: x, tagLabels: [a], specifications: []}]`,
			rejected: "should have at least 1 items"},
		{name: "Sonarr list sync tagging", kind: "Sonarr", spec: conn + `
  importListConfig: {listSyncLevel: keepAndTag, listSyncTagLabel: unlisted}`},
		{name: "a Sonarr list sync tag without keepAndTag", kind: "Sonarr", spec: conn + `
  importListConfig: {listSyncLevel: logOnly, listSyncTagLabel: unlisted}`,
			rejected: "listSyncTagLabel goes with listSyncLevel keepAndTag"},
		{name: "Sonarr keepAndTag without a tag", kind: "Sonarr", spec: conn + `
  importListConfig: {listSyncLevel: keepAndTag}`,
			rejected: "listSyncTagLabel goes with listSyncLevel keepAndTag"},
		{name: "a Sonarr list sync tag without a level", kind: "Sonarr", spec: conn + `
  importListConfig: {listSyncTagLabel: unlisted}`,
			rejected: "listSyncLevel: Required value"},
		{name: "Radarr list sync removing movies", kind: "Radarr", spec: conn + `
  importListConfig: {listSyncLevel: removeAndKeep}`},
		{name: "Radarr keepAndTag", kind: "Radarr", spec: conn + `
  importListConfig: {listSyncLevel: keepAndTag}`,
			rejected: "Unsupported value"},
		{name: "Radarr certification country", kind: "Radarr", spec: conn + `
  metadataConfig: {certificationCountry: gb}`},
		{name: "a Radarr certification country TMDb doesn't rate", kind: "Radarr", spec: conn + `
  metadataConfig: {certificationCountry: jp}`,
			rejected: "Unsupported value"},
		{name: "Sonarr metadata consumers", kind: "Sonarr", spec: conn + `
  metadataConsumers:
    - implementation: XbmcMetadata
      fields: [{name: seriesMetadata, value: true}, {name: seriesMetadataUrl, value: false}]
    - {implementation: RoksboxMetadata, enable: false}`},
		{name: "a metadata consumer field without a value", kind: "Radarr", spec: conn + `
  metadataConsumers: [{implementation: XbmcMetadata, fields: [{name: movieImages}]}]`,
			rejected: "value: Required value"},
		{name: "a metadata consumer listed twice", kind: "Lidarr", spec: conn + `
  metadataConsumers: [{implementation: XbmcMetadata}, {implementation: XbmcMetadata, enable: false}]`,
			rejected: "Duplicate value"},
		{name: "Readarr metadata settings and source", kind: "Readarr", spec: conn + `
  metadataProvider: {writeBookTags: sync, updateCovers: true, embedMetadata: false, writeAudioTags: newFiles}
  development: {metadataSource: "https://api.bookinfo.pro"}`},
		{name: "a Readarr development section without a source", kind: "Readarr", spec: conn + `
  development: {}`,
			rejected: "metadataSource: Required value"},
		{name: "a Readarr metadata source that isn't a URL", kind: "Readarr", spec: conn + `
  development: {metadataSource: api.bookinfo.pro}`,
			rejected: "should match '^$|^https?://'"},
		{name: "Readarr book tags off", kind: "Readarr", spec: conn + `
  metadataProvider: {writeBookTags: "no"}`,
			rejected: "Unsupported value"},
		{name: "Lidarr metadata settings and source", kind: "Lidarr", spec: conn + `
  metadataProvider:
    metadataSource: "https://metadata.example"
    writeAudioTags: sync
    scrubAudioTags: true
    embedCoverArt: true`},
		{name: "a Prowlarr application referring to Seerr", kind: "Prowlarr", spec: conn + `
  applications: [{name: Seerr, appRef: {kind: Seerr, name: seerr}}]`,
			rejected: "an application refers to a Sonarr, Radarr, Lidarr or Readarr"},
		{name: "a reference to an unknown kind", kind: "Prowlarr", spec: conn + `
  applications: [{name: Whisparr, appRef: {kind: Whisparr, name: whisparr}}]`,
			rejected: "Unsupported value"},
		{name: "a reference to another group", kind: "Prowlarr", spec: conn + `
  applications: [{name: Sonarr, appRef: {group: example.com, kind: Sonarr, name: sonarr}}]`,
			rejected: "Unsupported value"},
		{name: "a reference by an invalid name", kind: "Prowlarr", spec: conn + `
  applications: [{name: Sonarr, appRef: {kind: Sonarr, name: Not_A_Name}}]`,
			rejected: "should match"},
		{name: "Seerr metadata providers and job schedules", kind: "Seerr", spec: `
  connection: {url: http://seerr:5055, apiKeySecretRef: {name: seerr, key: api-key}}
  metadataProviders: {tv: tmdb, anime: tvdb}
  jobSchedules: [{id: sonarr-scan, schedule: "0 0 */6 * * *"}, {id: jellyfin-full-scan, schedule: "0 0 2 * * *"}]`},
		{name: "a Seerr metadata provider Seerr doesn't have", kind: "Seerr", spec: `
  connection: {url: http://seerr:5055}
  metadataProviders: {anime: anidb}`,
			rejected: "Unsupported value"},
		{name: "empty Seerr metadata providers", kind: "Seerr", spec: `
  connection: {url: http://seerr:5055, apiKeySecretRef: {name: seerr, key: api-key}}
  metadataProviders: {}`},
		{name: "a Seerr job that doesn't exist", kind: "Seerr", spec: `
  connection: {url: http://seerr:5055}
  jobSchedules: [{id: lidarr-scan, schedule: "0 0 4 * * *"}]`,
			rejected: "Unsupported value"},
		{name: "Seerr servers and media server by reference", kind: "Seerr", spec: `
  connection: {url: http://seerr:5055}
  jellyfinAuth: {appRef: {kind: Jellyfin, name: jellyfin}}
  sonarr: [{name: Sonarr, appRef: {kind: Sonarr, name: sonarr}}]
  radarr: [{name: Radarr, appRef: {kind: Radarr, name: radarr}}]`},
		{name: "a Seerr sonarr server referring to Radarr", kind: "Seerr", spec: `
  connection: {url: http://seerr:5055}
  sonarr: [{name: Sonarr, appRef: {kind: Radarr, name: radarr}}]`,
			rejected: "a sonarr server refers to a Sonarr"},
		{name: "a Seerr server by reference and host", kind: "Seerr", spec: `
  connection: {url: http://seerr:5055}
  sonarr: [{name: Sonarr, appRef: {kind: Sonarr, name: sonarr}, host: sonarr}]`,
			rejected: "set appRef, or host, port and apiKeySecretRef, not both"},
		{name: "a Seerr jellyfinAuth referring to Plex", kind: "Seerr", spec: `
  connection: {url: http://seerr:5055}
  jellyfinAuth: {appRef: {kind: Plex, name: plex}}`,
			rejected: "jellyfinAuth refers to a Jellyfin"},
		{name: "a Seerr jellyfinAuth by reference and host", kind: "Seerr", spec: `
  connection: {url: http://seerr:5055}
  jellyfinAuth: {appRef: {kind: Jellyfin, name: jellyfin}, host: jellyfin}`,
			rejected: "set appRef, or host, port, usernameSecretRef and passwordSecretRef, not both"},
		{name: "an empty Seerr jellyfinAuth", kind: "Seerr", spec: `
  connection: {url: http://seerr:5055}
  jellyfinAuth: {}`,
			rejected: "should have at least 1 properties"},
		{name: "Seerr without media server sign-in or an API key", kind: "Seerr", spec: `
  connection: {url: http://seerr:5055}
  jellyfinAuth: {appRef: {kind: Jellyfin, name: jellyfin}}
  main: {mediaServerLogin: false}`,
			rejected: "main.mediaServerLogin: false needs connection.apiKeySecretRef"},
		{name: "Seerr without media server sign-in", kind: "Seerr", spec: `
  connection: {url: http://seerr:5055, apiKeySecretRef: {name: seerr, key: api-key}}
  main: {mediaServerLogin: false}`},
		{name: "Seerr with media server sign-in", kind: "Seerr", spec: `
  connection: {url: http://seerr:5055}
  jellyfinAuth: {appRef: {kind: Jellyfin, name: jellyfin}}
  main: {mediaServerLogin: true}`},
		{name: "Seerr library names without a media server", kind: "Seerr", spec: `
  connection: {url: http://seerr:5055, apiKeySecretRef: {name: seerr, key: api-key}}
  libraryNames: [Movies]`,
			rejected: "libraryNames needs jellyfinAuth or plexAuth"},
		{name: "Seerr discovery, blocklist and quota settings", kind: "Seerr", spec: `
  connection: {url: http://seerr:5055, apiKeySecretRef: {name: seerr, key: api-key}}
  main:
    discoverRegion: US
    originalLanguages: [en, ja]
    blocklistedTags: [210024]
    blocklistedTagsLimit: 250
    defaultQuotas: {movie: {limit: 0, days: 7}, tv: {limit: 10}}`},
		{name: "Seerr settings cleared", kind: "Seerr", spec: `
  connection: {url: http://seerr:5055, apiKeySecretRef: {name: seerr, key: api-key}}
  main: {applicationUrl: "", discoverRegion: "", originalLanguages: [], blocklistedTags: []}
  sonarr:
    - {name: Sonarr, host: sonarr, port: 8989, apiKeySecretRef: {name: app, key: k}, baseUrl: "", externalUrl: ""}`},
		{name: "a lowercase Seerr discover region", kind: "Seerr", spec: `
  connection: {url: http://seerr:5055}
  main: {discoverRegion: us}`,
			rejected: "should match"},
		{name: "an empty Seerr movie quota", kind: "Seerr", spec: `
  connection: {url: http://seerr:5055, apiKeySecretRef: {name: seerr, key: api-key}}
  main: {defaultQuotas: {movie: {}}}`},
		{name: "a Seerr Sonarr server on port 0", kind: "Seerr", spec: `
  connection: {url: http://seerr:5055}
  sonarr: [{name: Sonarr, host: sonarr, port: 0, apiKeySecretRef: {name: app, key: k}}]`,
			rejected: "should be greater than or equal to 1"},
		{name: "Seerr with no way to sign in", kind: "Seerr", spec: `
  connection: {url: http://seerr:5055}
  main: {applicationTitle: Requests}`,
			rejected: "set jellyfinAuth or plexAuth, or connection.apiKeySecretRef"},
		{name: "a default Seerr server and a default 4K one", kind: "Seerr", spec: `
  connection: {url: http://seerr:5055, apiKeySecretRef: {name: seerr, key: api-key}}
  sonarr:
    - {name: TV, appRef: {kind: Sonarr, name: tv}, isDefault: true}
    - {name: TV 4K, appRef: {kind: Sonarr, name: tv-4k}, isDefault: true, is4k: true}
    - {name: Anime, appRef: {kind: Sonarr, name: anime}, isDefault: false}`},
		{name: "two default Seerr sonarr servers", kind: "Seerr", spec: `
  connection: {url: http://seerr:5055, apiKeySecretRef: {name: seerr, key: api-key}}
  sonarr:
    - {name: TV, appRef: {kind: Sonarr, name: tv}, isDefault: true}
    - {name: Anime, appRef: {kind: Sonarr, name: anime}, isDefault: true, is4k: false}`,
			rejected: "only one server can be the default"},
		{name: "two default 4K Seerr radarr servers", kind: "Seerr", spec: `
  connection: {url: http://seerr:5055, apiKeySecretRef: {name: seerr, key: api-key}}
  radarr:
    - {name: Films, appRef: {kind: Radarr, name: films}, isDefault: true, is4k: true}
    - {name: Kids, appRef: {kind: Radarr, name: kids}, isDefault: true, is4k: true}`,
			rejected: "only one server can be the default"},
		{name: "a Seerr plexAuth referring to Jellyfin", kind: "Seerr", spec: `
  connection: {url: http://seerr:5055}
  plexAuth: {appRef: {kind: Jellyfin, name: jellyfin}}`,
			rejected: "plexAuth refers to a Plex"},
		{name: "a Seerr plexAuth by reference and host", kind: "Seerr", spec: `
  connection: {url: http://seerr:5055}
  plexAuth: {appRef: {kind: Plex, name: plex}, host: plex}`,
			rejected: "set appRef, or host and tokenSecretRef, not both"},
		{name: "Bazarr connections by reference", kind: "Bazarr", spec: conn + `
  sonarr: {appRef: {kind: Sonarr, name: sonarr}}
  radarr: {appRef: {kind: Radarr, name: radarr}, syncInterval: 60}`},
		{name: "a Bazarr sonarr connection referring to Radarr", kind: "Bazarr", spec: conn + `
  sonarr: {appRef: {kind: Radarr, name: radarr}}`,
			rejected: "sonarr refers to a Sonarr"},
		{name: "a Bazarr radarr connection referring to Sonarr", kind: "Bazarr", spec: conn + `
  radarr: {appRef: {kind: Sonarr, name: sonarr}}`,
			rejected: "radarr refers to a Radarr"},
		{name: "a Bazarr sonarr connection by reference and host", kind: "Bazarr", spec: conn + `
  sonarr: {appRef: {kind: Sonarr, name: sonarr}, host: sonarr}`,
			rejected: "set appRef, or host, port and apiKeySecretRef, not both"},
		{name: "Bazarr Jellyfin by reference", kind: "Bazarr", spec: conn + `
  jellyfin:
    appRef: {kind: Jellyfin, name: jellyfin}
    movieLibraryNames: [Movies]
    seriesLibraryNames: [TV Shows]
    refreshMethod: async`},
		{name: "Bazarr Jellyfin by URL", kind: "Bazarr", spec: conn + `
  jellyfin: {url: "http://jellyfin:8096", apiKeySecretRef: {name: jellyfin, key: api-key}}`},
		{name: "Bazarr Jellyfin by reference and URL", kind: "Bazarr", spec: conn + `
  jellyfin: {appRef: {kind: Jellyfin, name: jellyfin}, url: "http://jellyfin:8096"}`,
			rejected: "set appRef, or url and apiKeySecretRef, not both"},
		{name: "Bazarr Jellyfin by URL without a key", kind: "Bazarr", spec: conn + `
  jellyfin: {url: "http://jellyfin:8096"}`,
			rejected: "set appRef, or url and apiKeySecretRef, not both"},
		{name: "a Bazarr jellyfin referring to Plex", kind: "Bazarr", spec: conn + `
  jellyfin: {appRef: {kind: Plex, name: plex}}`,
			rejected: "jellyfin refers to a Jellyfin"},
		{name: "a Maintainerr rule with both lastValue and customValue", kind: "Maintainerr", spec: `
  connection: {url: http://maintainerr:6246}
  ruleGroups:
    - name: g
      libraryName: L
      arrAction: doNothing
      sections:
        - rules:
            - firstValue: Plex.addDate
              action: BEFORE
              lastValue: Plex.lastViewedAt
              customValue: {type: custom_days, value: "30"}`,
			rejected: "at most one of the fields in [lastValue customValue] may be set"},
		{name: "a Maintainerr rule group cleared of its description and schedule", kind: "Maintainerr",
			spec: ruleGroup(`arrAction: doNothing, description: "", schedule: ""`)},
		{name: "Tdarr workers turned off", kind: "Tdarr", spec: conn + `
  workers: [{nodeName: InternalNode, transcodeCpu: 0, transcodeGpu: 0, healthcheckCpu: 0, healthcheckGpu: 0}]`},
		{name: "Tdarr settings cleared", kind: "Tdarr", spec: conn + `
  settings: {notificationsCustomText: ""}
  flows: [{id: flow1, name: Remux, description: "", flowPlugins: [], flowEdges: []}]
  libraries:
    - id: tv
      name: TV
      folder: /media/tv
      foldersToIgnore: ""
      filterResolutionsSkip: ""
      filterCodecsSkip: ""
      filterContainersSkip: ""`},
		{name: "a negative Tdarr worker count", kind: "Tdarr", spec: conn + `
  workers: [{nodeName: InternalNode, transcodeCpu: -1}]`,
			rejected: "should be greater than or equal to 0"},
		{name: "Maintainerr connections by reference", kind: "Maintainerr", spec: `
  connection: {url: http://maintainerr:6246}
  mediaServer: {plex: {appRef: {kind: Plex, name: plex}}}
  radarr: [{name: Radarr, appRef: {kind: Radarr, name: radarr}}]
  seerr: {appRef: {kind: Seerr, name: seerr}}`},
		{name: "Maintainerr with both media servers", kind: "Maintainerr", spec: `
  connection: {url: http://maintainerr:6246}
  mediaServer:
    plex: {appRef: {kind: Plex, name: plex}}
    jellyfin: {appRef: {kind: Jellyfin, name: jellyfin}}`,
			rejected: "set exactly one of plex or jellyfin"},
		{name: "Maintainerr's Plex referring to Jellyfin", kind: "Maintainerr", spec: `
  connection: {url: http://maintainerr:6246}
  mediaServer: {plex: {appRef: {kind: Jellyfin, name: jellyfin}}}`,
			rejected: "plex refers to a Plex"},
		{name: "Maintainerr's Plex by reference and host", kind: "Maintainerr", spec: `
  connection: {url: http://maintainerr:6246}
  mediaServer: {plex: {appRef: {kind: Plex, name: plex}, host: plex}}`,
			rejected: "set appRef, or host and tokenSecretRef, not both"},
		{name: "Maintainerr's Jellyfin by reference", kind: "Maintainerr", spec: `
  connection: {url: http://maintainerr:6246}
  mediaServer: {jellyfin: {appRef: {kind: Jellyfin, name: jellyfin}, userId: abc}}`},
		{name: "Maintainerr's Jellyfin referring to Plex", kind: "Maintainerr", spec: `
  connection: {url: http://maintainerr:6246}
  mediaServer: {jellyfin: {appRef: {kind: Plex, name: plex}}}`,
			rejected: "jellyfin refers to a Jellyfin"},
		{name: "Maintainerr's Jellyfin by reference and URL", kind: "Maintainerr", spec: `
  connection: {url: http://maintainerr:6246}
  mediaServer: {jellyfin: {appRef: {kind: Jellyfin, name: jellyfin}, url: http://jellyfin:8096}}`,
			rejected: "set appRef, or url and apiKeySecretRef, not both"},
		{name: "Maintainerr's Seerr referring to Sonarr", kind: "Maintainerr", spec: `
  connection: {url: http://maintainerr:6246}
  seerr: {appRef: {kind: Sonarr, name: sonarr}}`,
			rejected: "seerr refers to a Seerr"},
		{name: "Maintainerr's Seerr by reference and URL", kind: "Maintainerr", spec: `
  connection: {url: http://maintainerr:6246}
  seerr: {appRef: {kind: Seerr, name: seerr}, url: http://seerr:5055}`,
			rejected: "set appRef, or url and apiKeySecretRef, not both"},
		{name: "a Maintainerr radarr server by reference and URL", kind: "Maintainerr", spec: `
  connection: {url: http://maintainerr:6246}
  radarr: [{name: Radarr, appRef: {kind: Radarr, name: radarr}, url: http://radarr:7878}]`,
			rejected: "set appRef, or url and apiKeySecretRef, not both"},
		{name: "a Jellyfin with an API key", kind: "Jellyfin", spec: `
  connection:
    url: http://jellyfin:8096
    apiKeySecretRef: {name: app, key: jellyfin-api-key}
  adminUser:
    usernameSecretRef: {name: app, key: username}
    passwordSecretRef: {name: app, key: password}`},
		{name: "a Maintainerr radarr server referring to Sonarr", kind: "Maintainerr", spec: `
  connection: {url: http://maintainerr:6246}
  radarr: [{name: Radarr, appRef: {kind: Sonarr, name: sonarr}}]`,
			rejected: "a radarr server refers to a Radarr"},
		{name: "a Maintainerr rule group deleting through the media server", kind: "Maintainerr",
			spec: ruleGroup("arrAction: delete")},
		{name: "a Maintainerr rule group unmonitoring without a server", kind: "Maintainerr",
			spec:     ruleGroup("arrAction: unmonitor"),
			rejected: "without radarrServerName or sonarrServerName, arrAction must be delete or doNothing"},
		{name: "a Maintainerr movie group acting through Sonarr", kind: "Maintainerr",
			spec:     ruleGroup("dataType: movie, arrAction: delete, sonarrServerName: S"),
			rejected: "movies need radarrServerName, since Sonarr can't act on them"},
		{name: "a Maintainerr season group acting through Radarr", kind: "Maintainerr",
			spec:     ruleGroup("dataType: season, arrAction: delete, radarrServerName: R"),
			rejected: "shows, seasons and episodes need sonarrServerName, since Radarr can't act on them"},
		{name: "a Maintainerr movie group unmonitoring and deleting existing", kind: "Maintainerr",
			spec:     ruleGroup("dataType: movie, arrAction: unmonitorDeleteExisting, radarrServerName: R"),
			rejected: "through Radarr, movies take arrAction"},
		{name: "a Maintainerr show group changing quality profile", kind: "Maintainerr",
			spec: ruleGroup("dataType: show, arrAction: changeQualityProfile, sonarrServerName: S, qualityProfileName: SD")},
		{name: "a Maintainerr show group deleting the show if empty", kind: "Maintainerr",
			spec:     ruleGroup("dataType: show, arrAction: deleteShowIfEmpty, sonarrServerName: S"),
			rejected: "through Sonarr, shows take arrAction"},
		{name: "a Maintainerr season group changing quality profile", kind: "Maintainerr",
			spec: ruleGroup(
				"dataType: season, arrAction: changeQualityProfile, sonarrServerName: S, qualityProfileName: SD"),
			rejected: "through Sonarr, seasons take arrAction"},
		{name: "a Maintainerr episode group unmonitoring and deleting all", kind: "Maintainerr",
			spec:     ruleGroup("dataType: episode, arrAction: unmonitorDeleteAll, sonarrServerName: S"),
			rejected: "through Sonarr, episodes take arrAction"},
		{name: "a Maintainerr quality profile change without a profile", kind: "Maintainerr",
			spec:     ruleGroup("arrAction: changeQualityProfile, radarrServerName: R"),
			rejected: "set qualityProfileName with arrAction changeQualityProfile, and only then"},
		{name: "a Maintainerr quality profile on a deleting group", kind: "Maintainerr",
			spec:     ruleGroup("arrAction: delete, radarrServerName: R, qualityProfileName: SD"),
			rejected: "set qualityProfileName with arrAction changeQualityProfile, and only then"},
		{name: "Maintainerr leftover folder cleanup after unmonitoring and deleting all", kind: "Maintainerr",
			spec: ruleGroup("arrAction: unmonitorDeleteAll, radarrServerName: R, cleanupLeftoverFolders: true")},
		{name: "Maintainerr leftover folder cleanup after deleting a movie", kind: "Maintainerr",
			spec:     ruleGroup("arrAction: delete, radarrServerName: R, cleanupLeftoverFolders: true"),
			rejected: "Maintainerr cleans up leftover folders only for"},
		{name: "Maintainerr forceSeerr on episodes", kind: "Maintainerr",
			spec:     ruleGroup("dataType: episode, arrAction: delete, sonarrServerName: S, forceSeerr: true"),
			rejected: "Maintainerr doesn't support forceSeerr for episodes"},
		{name: "a download client by reference", kind: "SonarrDownloadClient", spec: `
  sonarrRef: {name: tv}
  name: qBittorrent
  category: tv
  appRef: {kind: QBittorrent, name: qbittorrent}`},
		{name: "a download client by reference and host", kind: "SonarrDownloadClient", spec: `
  sonarrRef: {name: tv}
  name: qBittorrent
  appRef: {kind: QBittorrent, name: qbittorrent}
  host: qbittorrent`,
			rejected: "set appRef, or implementation, protocol, host and port, not both"},
		{name: "a download client referring to Sonarr", kind: "SonarrDownloadClient", spec: `
  sonarrRef: {name: tv}
  name: Sonarr
  appRef: {kind: Sonarr, name: sonarr}`,
			rejected: "a download client refers to a QBittorrent or Sabnzbd"},
		{name: "an Autobrr download client by reference", kind: "Autobrr", spec: conn + `
  downloadClients: [{name: Radarr, appRef: {kind: Radarr, name: radarr}}]`},
		{name: "an Autobrr download client by reference and host", kind: "Autobrr", spec: conn + `
  downloadClients: [{name: Radarr, appRef: {kind: Radarr, name: radarr}, host: radarr}]`,
			rejected: "set appRef, or type and host, not both"},
		{name: "an Autobrr download client on port 0", kind: "Autobrr", spec: conn + `
  downloadClients: [{name: qBit, type: qBittorrent, host: "https://qbit:8443", port: 0}]`},
		{name: "an Autobrr download client on a negative port", kind: "Autobrr", spec: conn + `
  downloadClients: [{name: qBit, type: qBittorrent, host: qbit, port: -1}]`,
			rejected: "should be greater than or equal to 0"},
		{name: "an Autobrr download client referring to Plex", kind: "Autobrr", spec: conn + `
  downloadClients: [{name: Plex, appRef: {kind: Plex, name: plex}}]`,
			rejected: "a download client refers to a QBittorrent, Sabnzbd, Sonarr, Radarr, Lidarr or Readarr"},
		{name: "Autobrr lists", kind: "Autobrr", spec: conn + `
  lists:
    - {name: Shows, type: Sonarr, downloadClientName: Sonarr, filterNames: [TV]}
    - {name: Picks, type: Trakt, url: "https://trakt.example/list", filterNames: [TV]}`},
		{name: "Autobrr settings cleared", kind: "Autobrr", spec: conn + `
  ircNetworks: [{name: Net, server: irc.example.com, port: 6697, nick: bot, proxyName: "", bouncerAddress: ""}]
  filters:
    - {name: TV, matchReleases: "", minSize: "", actions: [{name: Send, type: Exec, execArgs: ""}]}`},
		{name: "an Autobrr webhook action with its URL from a Secret", kind: "Autobrr", spec: conn + `
  filters:
    - name: TV
      actions:
        - name: Push
          type: Webhook
          webhookUrlSecretRef: {name: app, key: push-url}`},
		{name: "an Autobrr webhook URL given both ways", kind: "Autobrr", spec: conn + `
  filters:
    - name: TV
      actions:
        - name: Push
          type: Webhook
          webhookUrl: "http://sonarr:8989"
          webhookUrlSecretRef: {name: app, key: push-url}`,
			rejected: "set webhookUrl or webhookUrlSecretRef, not both"},
		{name: "Tdarr library variables, one from a Secret", kind: "Tdarr", spec: conn + `
  libraries:
    - id: movies
      name: Movies
      folder: /media/movies
      variables:
        - {name: targetCodec, value: hevc}
        - {name: notifyUrl, valueFrom: {secretKeyRef: {name: app, key: hook}}}`},
		{name: "an Autobrr Sonarr list without a download client", kind: "Autobrr", spec: conn + `
  lists: [{name: Shows, type: Sonarr, filterNames: [TV]}]`,
			rejected: "a Sonarr, Radarr, Lidarr, Readarr or Whisparr list needs downloadClientName"},
		{name: "an Autobrr Trakt list without a URL", kind: "Autobrr", spec: conn + `
  lists: [{name: Picks, type: Trakt, filterNames: [TV]}]`,
			rejected: "an MDBList, Metacritic, Plaintext, Trakt, Steam or AniList list needs url"},
		{name: "an Autobrr list without filters", kind: "Autobrr", spec: conn + `
  lists: [{name: Picks, type: Plaintext, url: "http://list", filterNames: []}]`,
			rejected: "should have at least 1 items"},
		{name: "Autobrr proxies", kind: "Autobrr", spec: conn + `
  proxies:
    - {name: VPN, type: Socks5, addr: "socks5h://vpn:1080"}
    - {name: Web, type: HTTP, addr: "https://proxy:8443"}`},
		{name: "an Autobrr Socks5 proxy with an HTTP address", kind: "Autobrr", spec: conn + `
  proxies: [{name: VPN, type: Socks5, addr: "http://vpn:8080"}]`,
			rejected: "a Socks5 proxy's addr starts with socks5:// or socks5h://"},
		{name: "Autobrr download client rules and HTTP auth", kind: "Autobrr", spec: conn + `
  downloadClients:
    - name: qBittorrent
      appRef: {kind: QBittorrent, name: qbittorrent}
      rules: {maxActiveDownloads: 3, ignoreSlowTorrents: true, ignoreSlowTorrentsCondition: Always}
      httpAuth: {usernameSecretRef: {name: s, key: u}, passwordSecretRef: {name: s, key: p}}
    - {name: Deluge, type: Deluge, host: deluge, rules: {maxActiveDownloads: 2}}
    - name: rTorrent
      type: rTorrent
      host: "http://rtorrent/RPC2"
      httpAuth: {type: Digest, usernameSecretRef: {name: s, key: u}, passwordSecretRef: {name: s, key: p}}
    - {name: Sonarr, appRef: {kind: Sonarr, name: sonarr}, externalDownloadClient: qBittorrent}`},
		{name: "Autobrr rules on a SABnzbd client", kind: "Autobrr", spec: conn + `
  downloadClients: [{name: SABnzbd, appRef: {kind: Sabnzbd, name: sabnzbd}, rules: {maxActiveDownloads: 3}}]`,
			rejected: "only qBittorrent, Deluge and Transmission clients take rules"},
		{name: "Autobrr slow torrent rules on a Deluge client", kind: "Autobrr", spec: conn + `
  downloadClients: [{name: Deluge, type: Deluge, host: deluge, rules: {downloadSpeedThreshold: 100}}]`,
			rejected: "only qBittorrent clients take the slow torrent rules"},
		{name: "Autobrr slow torrent rules without a condition", kind: "Autobrr", spec: conn + `
  downloadClients: [{name: qBit, type: qBittorrent, host: qbit, rules: {ignoreSlowTorrents: true}}]`,
			rejected: "ignoreSlowTorrents needs ignoreSlowTorrentsCondition"},
		{name: "Autobrr HTTP auth on a Transmission client", kind: "Autobrr", spec: conn + `
  downloadClients:
    - name: Transmission
      type: Transmission
      host: transmission
      httpAuth: {usernameSecretRef: {name: s, key: u}, passwordSecretRef: {name: s, key: p}}`,
			rejected: "Deluge and Transmission clients don't take httpAuth"},
		{name: "Autobrr Digest auth on a qBittorrent client", kind: "Autobrr", spec: conn + `
  downloadClients:
    - name: qBit
      type: qBittorrent
      host: qbit
      httpAuth: {type: Digest, usernameSecretRef: {name: s, key: u}, passwordSecretRef: {name: s, key: p}}`,
			rejected: "only rTorrent clients take Digest authentication"},
		{name: "Autobrr external download client on a qBittorrent client", kind: "Autobrr", spec: conn + `
  downloadClients: [{name: qBit, type: qBittorrent, host: qbit, externalDownloadClient: qBittorrent}]`,
			rejected: "only Sonarr, Radarr, Lidarr, Readarr and Whisparr clients take externalDownloadClient"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			obj := &unstructured.Unstructured{}
			require.NoError(t, yaml.Unmarshal([]byte(fmt.Sprintf(`
apiVersion: arrchitect.dev/v1alpha1
kind: %s
metadata:
  name: rule-%d
  namespace: default
spec:%s`, tt.kind, i, tt.spec)), &obj.Object))
			err := c.Create(context.Background(), obj, client.FieldValidation("Strict"))
			if tt.rejected == "" {
				assert.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.rejected)
		})
	}
}

// An object deletes what it created along with itself unless told otherwise,
// as a Kubernetes object owning an external one does.
func TestObjectKindsDefaultToDeletingWhatTheyCreated(t *testing.T) {
	c := startAPIServerWith(t)
	obj := &unstructured.Unstructured{}
	require.NoError(t, yaml.Unmarshal([]byte(`
apiVersion: arrchitect.dev/v1alpha1
kind: SonarrIndexer
metadata:
  name: defaulted
  namespace: default
spec:
  sonarrRef: {name: tv}
  name: x
  protocol: torrent
  implementation: Torznab`), &obj.Object))
	require.NoError(t, c.Create(context.Background(), obj))
	policy, _, err := unstructured.NestedString(obj.Object, "spec", "deletionPolicy")
	require.NoError(t, err)
	assert.Equal(t, "Delete", policy)
}
