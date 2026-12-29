//go:build compat

package compat

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	mediaserversv1alpha1 "github.com/kyleseneker/arrchitect/api/mediaservers/v1alpha1"
	jellyfinclient "github.com/kyleseneker/arrchitect/internal/client/jellyfin"
	plexclient "github.com/kyleseneker/arrchitect/internal/client/plex"
	"github.com/kyleseneker/arrchitect/internal/controller/mediaservers"
	"github.com/kyleseneker/arrchitect/internal/controller/reconciler"
	"github.com/kyleseneker/arrchitect/internal/httpapi"
)

const jellyfinAdmin = "compat-admin"

// startJellyfin runs a fresh Jellyfin with its library folders created. Its
// first-time setup is left to the operator, which is what a rebuild relies on.
func startJellyfin(t *testing.T) *container {
	t.Helper()
	jf := startContainer(t, containerSpec{name: "jellyfin", image: jellyfinImage, port: 8096})
	jf.exec(t, "mkdir -p /media/movies /media/tv")
	// Jellyfin 12 serves a startup placeholder, system info included, before the
	// real server takes the port over; its log says when that has happened.
	waitFor(t, "jellyfin", 3*time.Minute, func() error {
		if !strings.Contains(jf.logs(t), "Startup complete") {
			return fmt.Errorf("still starting")
		}
		return nil
	})
	return jf
}

func TestJellyfin(t *testing.T) {
	t.Parallel()
	jf := startJellyfin(t)
	password := randomKey()
	proxy := newRecordingProxy(t, jf.url())

	checkCompat(t, compatCase{
		fixture: "jellyfin.yaml",
		// Added in Jellyfin 12.0.
		newerFields: []string{"/spec/encoding/subtitleExtractionTimeoutMinutes"},
		update: `[
			{"op": "replace", "path": "/spec/server/serverName", "value": ""},
			{"op": "replace", "path": "/spec/encoding/qsvDevice", "value": ""},
			{"op": "replace", "path": "/spec/libraries/0/preferredMetadataLanguage", "value": ""},
			{"op": "replace", "path": "/spec/libraries/0/metadataCountryCode", "value": ""},
			{"op": "replace", "path": "/spec/libraries/1/localMetadataReaders", "value": []},
			{"op": "replace", "path": "/spec/libraries/1/typeOptions/0/imageFetchers", "value": []},
			{"op": "replace", "path": "/spec/libraries/0/automaticRefreshIntervalDays", "value": 60},
			{"op": "replace", "path": "/spec/libraries/0/seasonZeroDisplayName", "value": "Extras"},
			{"op": "replace", "path": "/spec/libraries/0/metadataSavers", "value": []},
			{"op": "replace", "path": "/spec/libraries/0/subtitleDownloadLanguages", "value": []},
			{"op": "replace", "path": "/spec/network/localNetworkSubnets", "value": []},
			{"op": "replace", "path": "/spec/network/knownProxies", "value": []},
			{"op": "replace", "path": "/spec/network/virtualInterfaceNames", "value": []},
			{"op": "replace", "path": "/spec/network/publishedServerUriBySubnet", "value": []},
			{"op": "replace", "path": "/spec/network/remoteIPFilter", "value": []},
			{"op": "replace", "path": "/spec/encoding/hardwareDecodingCodecs", "value": []},
			{"op": "replace", "path": "/spec/encoding/allowOnDemandMetadataBasedKeyframeExtractionForExtensions", "value": []},
			{"op": "replace", "path": "/spec/server/trickplayOptions/widthResolutions", "value": []},
			{"op": "replace", "path": "/spec/libraries/0/typeOptions/0/metadataFetchers", "value": ["TheMovieDb"]},
			{"op": "replace", "path": "/spec/scheduledTasks/0/triggers/0/intervalMinutes", "value": 480}
		]`,
		verifyUpdate: func(t *testing.T) {
			jc := jellyfinClient(t, jf.url(), password)
			movie := jellyfinTypeOption(t, jc, "Movies", "Movie")
			assert.Equal(t, []any{"TheMovieDb"}, movie["MetadataFetchers"])
			assert.Equal(t, []any{"TheMovieDb", "The Open Movie Database"}, movie["MetadataFetcherOrder"])
			assert.Equal(t, []any{map[string]any{"Type": "IntervalTrigger", "IntervalTicks": float64(480 * 600_000_000)}},
				jellyfinTaskTriggers(t, jc, "RefreshLibrary"))
			assert.Empty(t, jellyfinTypeOption(t, jc, "TV Shows", "Series")["ImageFetchers"])
			for path, cleared := range map[string][]string{
				"/System/Configuration/network": {
					"LocalNetworkSubnets", "KnownProxies", "VirtualInterfaceNames", "PublishedServerUriBySubnet", "RemoteIPFilter",
				},
				"/System/Configuration/encoding": {
					"HardwareDecodingCodecs", "AllowOnDemandMetadataBasedKeyframeExtractionForExtensions", "QsvDevice",
				},
			} {
				cfg, err := jc.GetConfig(context.Background(), path)
				require.NoError(t, err)
				for _, name := range cleared {
					assert.Empty(t, cfg[name], "%s wasn't cleared", name)
				}
			}
			cfg, err := jc.GetConfig(context.Background(), "/System/Configuration")
			require.NoError(t, err)
			trickplay, _ := cfg["TrickplayOptions"].(map[string]any)
			assert.Empty(t, trickplay["WidthResolutions"], "WidthResolutions wasn't cleared")
			assert.Empty(t, cfg["ServerName"], "ServerName wasn't cleared")
			libraries, err := jc.ListLibraries(context.Background())
			require.NoError(t, err)
			for _, l := range libraries {
				options, _ := l["LibraryOptions"].(map[string]any)
				if l["Name"] == "TV Shows" {
					assert.Contains(t, options["DisabledLocalMetadataReaders"], "Nfo")
					continue
				}
				for _, name := range []string{
					"MetadataSavers", "SubtitleDownloadLanguages", "PreferredMetadataLanguage", "MetadataCountryCode",
				} {
					assert.Empty(t, options[name], "%s wasn't cleared", name)
				}
			}
		},
		export:  "jellyfin",
		vars:    map[string]string{"URL": proxy.url()},
		secrets: map[string]string{"username": jellyfinAdmin, "password": password},
		newObj:  func() reconciler.ConfigResource { return &mediaserversv1alpha1.Jellyfin{} },
		reconciler: func(c client.Client) reconcile.Reconciler {
			return &mediaservers.JellyfinReconciler{Client: c, Recorder: events.NewFakeRecorder(100)}
		},
		proxy: proxy,
		// Signing in is a POST that changes nothing.
		read: func(r request) bool {
			return getOnly(r) || (r.Method == http.MethodPost && r.Path == "/Users/AuthenticateByName")
		},
		observe: true,
		verify: func(t *testing.T) {
			jc := jellyfinClient(t, jf.url(), password)
			cfg, err := jc.GetConfig(context.Background(), "/System/Configuration")
			require.NoError(t, err)
			assert.Equal(t, "compat-jellyfin", cfg["ServerName"])
			encoding, err := jc.GetConfig(context.Background(), "/System/Configuration/encoding")
			require.NoError(t, err)
			assert.Equal(t, float64(28), encoding["H265Crf"])
			assert.Equal(t, "hable", encoding["TonemappingAlgorithm"])
			assert.InDelta(t, 2.5, encoding["DownMixAudioBoost"], 0)
			assert.Equal(t, true, cfg["EnableMetrics"])
			trickplay, _ := cfg["TrickplayOptions"].(map[string]any)
			assert.Equal(t, "Idle", trickplay["ProcessPriority"])
			assert.Equal(t, []any{float64(320), float64(640)}, trickplay["WidthResolutions"])
			network, err := jc.GetConfig(context.Background(), "/System/Configuration/network")
			require.NoError(t, err)
			assert.Equal(t, []any{"10.0.0.1"}, network["KnownProxies"])
			assert.Equal(t, []any{"all=https://jellyfin.example.com"}, network["PublishedServerUriBySubnet"])
			libraries, err := jc.ListLibraries(context.Background())
			require.NoError(t, err)
			names := make([]any, 0, len(libraries))
			for _, l := range libraries {
				names = append(names, l["Name"])
			}
			assert.ElementsMatch(t, []any{"Movies", "TV Shows"}, names)
			movie := jellyfinTypeOption(t, jc, "Movies", "Movie")
			assert.Equal(t, []any{"The Open Movie Database", "TheMovieDb"}, movie["MetadataFetchers"])
			series := jellyfinTypeOption(t, jc, "TV Shows", "Series")
			assert.Equal(t, []any{"TheMovieDb"}, series["ImageFetchers"])
			assert.NotEmpty(t, series["MetadataFetchers"], "the undeclared metadata fetchers lost Jellyfin's defaults")
			branding, err := jc.GetConfig(context.Background(), "/System/Configuration/branding")
			require.NoError(t, err)
			assert.Equal(t, "Compat members only", branding["LoginDisclaimer"])
			assert.Equal(t, ".compat { color: red; }", branding["CustomCss"])
			assert.Equal(t, []any{map[string]any{"Type": "IntervalTrigger", "IntervalTicks": float64(360 * 600_000_000)}},
				jellyfinTaskTriggers(t, jc, "RefreshLibrary"))
			assert.Equal(t, []any{map[string]any{
				"Type": "WeeklyTrigger", "TimeOfDayTicks": float64(210 * 600_000_000), "DayOfWeek": "Sunday",
				"MaxRuntimeTicks": float64(120 * 600_000_000),
			}}, jellyfinTaskTriggers(t, jc, "RefreshChapterImages"))
			checkJellyfinAPIKey(t, jf.url(), password, proxy)
		},
	})
}

// jellyfinTaskTriggers is the triggers of the scheduled task with key.
func jellyfinTaskTriggers(t *testing.T, jc *jellyfinclient.Client, key string) any {
	t.Helper()
	tasks, err := jc.ScheduledTasks(context.Background())
	require.NoError(t, err)
	for _, task := range tasks {
		if task["Key"] == key {
			return task["Triggers"]
		}
	}
	require.Failf(t, "no scheduled task", "Jellyfin has no task %s", key)
	return nil
}

// jellyfinTypeOption is a library's options for one type of item.
func jellyfinTypeOption(t *testing.T, jc *jellyfinclient.Client, library, itemType string) map[string]any {
	t.Helper()
	libraries, err := jc.ListLibraries(context.Background())
	require.NoError(t, err)
	for _, l := range libraries {
		if l["Name"] != library {
			continue
		}
		options, _ := l["LibraryOptions"].(map[string]any)
		typeOptions, _ := options["TypeOptions"].([]any)
		for _, o := range typeOptions {
			if m, _ := o.(map[string]any); m["Type"] == itemType {
				return m
			}
		}
	}
	require.Failf(t, "no type options", "library %q has no options for %s", library, itemType)
	return nil
}

// checkJellyfinAPIKey switches the resource to an API key and checks that a
// reconcile with it syncs without signing in. The rest of the case then runs
// with the key.
func checkJellyfinAPIKey(t *testing.T, base, password string, proxy *recordingProxy) {
	t.Helper()
	ctx := context.Background()
	hc, err := httpapi.NewHTTPClient(base, httpapi.AuthMediaBrowser, httpapi.WithAppLabel("compat"))
	require.NoError(t, err)
	require.NoError(t, jellyfinclient.NewClient(hc).Authenticate(ctx, jellyfinAdmin, password))
	key := createJellyfinAPIKey(t, hc, "arrchitect")

	var list mediaserversv1alpha1.JellyfinList
	require.NoError(t, k8s.List(ctx, &list))
	i := slices.IndexFunc(list.Items, func(j mediaserversv1alpha1.Jellyfin) bool {
		return j.Spec.Connection.URL == proxy.url()
	})
	require.GreaterOrEqual(t, i, 0, "no Jellyfin resource for this case")
	cfg := &list.Items[i]
	secret := &corev1.Secret{Name: "compat-credentials", Namespace: cfg.Namespace}
	require.NoError(t, k8s.Patch(ctx, secret, client.RawPatch(types.MergePatchType,
		fmt.Appendf(nil, `{"stringData":{"jellyfin-api-key":%q}}`, key))))
	require.NoError(t, k8s.Patch(ctx, cfg, client.RawPatch(types.MergePatchType,
		[]byte(`{"spec":{"connection":{"apiKeySecretRef":{"name":"compat-credentials","key":"jellyfin-api-key"}}}}`))))

	proxy.reset()
	r := &mediaservers.JellyfinReconciler{Client: k8s, Recorder: events.NewFakeRecorder(100)}
	obj := reconcileUntilCurrent(t, r, client.ObjectKeyFromObject(cfg), func() reconciler.ConfigResource {
		return &mediaserversv1alpha1.Jellyfin{}
	})
	assertMatches(t, obj, "reconcile with an API key", false)
	for _, req := range proxy.all() {
		assert.NotEqual(t, "/Users/AuthenticateByName", req.Path, "signed in despite having an API key")
	}
}

// jellyfinClient signs in as the admin the operator created.
func jellyfinClient(t *testing.T, base, password string) *jellyfinclient.Client {
	t.Helper()
	hc, err := httpapi.NewHTTPClient(base, httpapi.AuthMediaBrowser, httpapi.WithAppLabel("compat"))
	require.NoError(t, err)
	jc := jellyfinclient.NewClient(hc)
	require.NoError(t, jc.Authenticate(context.Background(), jellyfinAdmin, password))
	return jc
}

// plexAllowedNetworks lets an unclaimed Plex answer the suite without a
// plex.tv account: Plex accepts any token from these networks.
const plexAllowedNetworks = "10.0.0.0/255.0.0.0,172.16.0.0/255.240.0.0,192.168.0.0/255.255.0.0"

func TestPlex(t *testing.T) {
	t.Parallel()
	prefs := `<?xml version="1.0" encoding="utf-8"?>
<Preferences allowedNetworks="` + plexAllowedNetworks + `" FriendlyName="compat" AcceptedEULA="1" />
`
	plex := startContainer(t, containerSpec{
		name: "plex", image: plexImage, port: 32400,
		files: map[string]string{"/config/Library/Application Support/Plex Media Server/Preferences.xml": prefs},
	})
	plex.exec(t, "mkdir -p /media/movies /media/tv /media/extra /transcode/backups /transcode/downloads")
	// Plex answers long before it will create a library ("the server is still
	// starting up"), so creating one shows when it is ready. It is the declared
	// Movies library with a folder the fixture leaves out, for the operator to
	// edit.
	hc := &http.Client{Timeout: time.Minute}
	waitFor(t, "plex", 3*time.Minute, func() error {
		resp, err := hc.Post(plex.url()+"/library/sections?name=Movies&type=movie&agent=tv.plex.agents.movie"+
			"&scanner=Plex%20Movie&language=en-US&location=%2Fmedia%2Fmovies&location=%2Fmedia%2Fextra", "", nil)
		if err != nil {
			return err
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			return fmt.Errorf("library create: %d %s", resp.StatusCode, body)
		}
		return nil
	})
	proxy := newRecordingProxy(t, plex.url())

	checkCompat(t, compatCase{
		fixture: "plex.yaml",
		update: `[
			{"op": "replace", "path": "/spec/libraries/0/language", "value": "en-GB"},
			{"op": "replace", "path": "/spec/server/friendlyName", "value": ""},
			{"op": "replace", "path": "/spec/transcoder/transcoderTempDirectory", "value": ""},
			{"op": "replace", "path": "/spec/transcoder/downloadsTempDirectory", "value": ""},
			{"op": "replace", "path": "/spec/network/customServerAccessUrls", "value": ""}
		]`,
		verifyUpdate: func(t *testing.T) {
			req, err := http.NewRequest(http.MethodGet, plex.url()+"/:/prefs", nil)
			require.NoError(t, err)
			req.Header.Set("Accept", "application/json")
			resp, err := http.DefaultClient.Do(req)
			require.NoError(t, err)
			defer func() { _ = resp.Body.Close() }()
			var prefs struct {
				MediaContainer struct {
					Setting []struct {
						ID             string
						Value, Default any
					}
				}
			}
			require.NoError(t, jsonDecode(resp, &prefs))
			cleared := map[string]any{}
			for _, s := range prefs.MediaContainer.Setting {
				switch s.ID {
				case "FriendlyName", "TranscoderTempDirectory", "DownloadsTempDirectory", "customConnections":
					cleared[s.ID] = s.Value
					assert.Equal(t, s.Default, s.Value, "an empty %s isn't Plex's default", s.ID)
				}
			}
			assert.Equal(t, map[string]any{
				"FriendlyName": "", "TranscoderTempDirectory": "", "DownloadsTempDirectory": "", "customConnections": "",
			}, cleared)
		},
		export:  "plex",
		vars:    map[string]string{"URL": proxy.url(), "ALLOWED_NETWORKS": plexAllowedNetworks},
		secrets: map[string]string{"token": "unclaimed"},
		newObj:  func() reconciler.ConfigResource { return &mediaserversv1alpha1.Plex{} },
		reconciler: func(c client.Client) reconcile.Reconciler {
			return &mediaservers.PlexReconciler{Client: c, Recorder: events.NewFakeRecorder(100)}
		},
		proxy:   proxy,
		observe: true,
		verify: func(t *testing.T) {
			req, err := http.NewRequest(http.MethodGet, plex.url()+"/library/sections", nil)
			require.NoError(t, err)
			req.Header.Set("Accept", "application/json")
			resp, err := http.DefaultClient.Do(req)
			require.NoError(t, err)
			defer func() { _ = resp.Body.Close() }()
			var sections struct {
				MediaContainer struct {
					Directory []struct {
						Title    string
						Location []struct{ Path string } `json:"Location"`
					} `json:"Directory"`
				} `json:"MediaContainer"`
			}
			require.NoError(t, jsonDecode(resp, &sections))
			titles := make([]string, 0, len(sections.MediaContainer.Directory))
			for _, d := range sections.MediaContainer.Directory {
				titles = append(titles, d.Title)
				if d.Title == "Movies" {
					require.Len(t, d.Location, 1, "the folder the resource leaves out was not removed")
					assert.Equal(t, "/media/movies", d.Location[0].Path)
				}
			}
			assert.ElementsMatch(t, []string{"Movies", "TV Shows"}, titles)

			prefsHC, err := httpapi.NewHTTPClient(plex.url(), httpapi.AuthPlexToken, httpapi.WithPlexToken("unclaimed"),
				httpapi.WithAppLabel("compat"))
			require.NoError(t, err)
			settings, err := plexclient.NewClient(prefsHC).GetSettings(context.Background())
			require.NoError(t, err)
			for id, want := range map[string]string{
				"ScheduledLibraryUpdateInterval": "21600", "GenerateBIFBehavior": "scheduled", "ButlerStartHour": "3",
				"TranscoderQuality": "2", "TranscoderHEVCEncoding": "1", "ManualPortMappingPort": "32499", "RelayEnabled": "0",
			} {
				assert.Equal(t, want, settings[id], id)
			}
		},
	})
}
