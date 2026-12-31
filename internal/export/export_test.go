package export

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	pvrv1alpha1 "github.com/kyleseneker/arrchitect/api/pvr/v1alpha1"
	"github.com/kyleseneker/arrchitect/internal/provider"
)

func TestRunRejectsAnUnsupportedApp(t *testing.T) {
	_, err := Run(context.Background(), Options{App: "nope", URL: "http://x"})
	require.ErrorContains(t, err, `unsupported app "nope"; supported: autobrr, bazarr, flaresolverr, jellyfin, lidarr, maintainerr, plex, prowlarr, qbittorrent, radarr, readarr, sabnzbd, seerr, sonarr, tdarr`)
}

func TestRunRejectsAnExcludeTheSpecLacks(t *testing.T) {
	_, err := Run(context.Background(), Options{App: "sonarr", URL: "http://x", Exclude: []string{"indexer"}})
	require.ErrorContains(t, err, `cannot exclude "indexer"`)
}

func TestRunNamesAndPointsTheConfig(t *testing.T) {
	cfg, res := exportSonarr(t, Options{Name: "tv", Namespace: "media", ConnectionURL: "http://sonarr.media:8989"})
	assert.Equal(t, "tv", cfg.Name)
	assert.Equal(t, "media", cfg.Namespace)
	assert.Equal(t, "Sonarr", cfg.Kind)
	assert.Equal(t, "http://sonarr.media:8989", cfg.Spec.Connection.URL)
	assert.Equal(t, "tv-credentials", cfg.Spec.Connection.APIKeySecretRef.Name)
	assert.Equal(t, "tv-credentials", res.Secret.Name)
	assert.Equal(t, "media", res.Secret.Namespace)
}

func TestRunExcludeDropsTheSectionAndItsCredentials(t *testing.T) {
	cfg, res := exportSonarr(t, Options{Exclude: []string{"indexers", "importLists"}})
	assert.Empty(t, objectsOf[*pvrv1alpha1.SonarrIndexer](res))
	assert.Empty(t, cfg.Spec.ImportLists)
	assert.NotContains(t, res.Secret.StringData, "indexer-torznab-apikey")
	assert.Equal(t, []string{"download-client-qbit-password", "download-client-qbit-rpctoken"}, res.Unfilled)
}

// An empty value would reach the app on the first write and wipe the
// credential; a missing key is reported instead.
func TestRunLeavesTheCredentialsTheAppHidesOutOfTheSecret(t *testing.T) {
	cfg, res := exportSonarr(t, Options{})
	assert.Contains(t, res.Unfilled, "download-client-qbit-password")
	assert.NotContains(t, res.Secret.StringData, "download-client-qbit-password")
	require.NotNil(t, cfg.Spec.Reconcile)
	assert.Equal(t, "Observe", cfg.Spec.Reconcile.DriftPolicy, "a first apply must not write to the app")

	cfg, _ = exportSonarr(t, Options{Enforce: true})
	assert.Nil(t, cfg.Spec.Reconcile)
}

func TestRunSplitsObjectsWithKindsOfTheirOwn(t *testing.T) {
	cfg, res := exportSonarr(t, Options{Name: "tv", Namespace: "media"})
	indexers := objectsOf[*pvrv1alpha1.SonarrIndexer](res)
	require.Len(t, indexers, 1)
	assert.Equal(t, "tv-torznab", indexers[0].Name)
	assert.Equal(t, "media", indexers[0].Namespace)
	assert.Equal(t, "SonarrIndexer", indexers[0].Kind)
	assert.Equal(t, "tv", indexers[0].Spec.SonarrRef.Name)
	assert.Equal(t, "Torznab", indexers[0].Spec.Name)
	clients := objectsOf[*pvrv1alpha1.SonarrDownloadClient](res)
	require.Len(t, clients, 1)
	assert.Equal(t, "tv-qbit", clients[0].Name)
	assert.Equal(t, "tv", clients[0].Spec.SonarrRef.Name)
	assert.Equal(t, "tv-credentials", clients[0].Spec.PasswordSecretRef.Name)

	raw, err := json.Marshal(cfg.Spec)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), "indexers")
	assert.NotContains(t, string(raw), "downloadClients")
}

func TestRunExplainsARefusedRequestForTheCredentialsUsed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)

	_, err := Run(context.Background(), Options{App: "qbittorrent", URL: srv.URL, Username: "u", Password: "p"})
	require.ErrorContains(t, err, "the app refused the request (status 401); check --username and --password, "+
		"and that --url's port is the app's own")
	_, err = Run(context.Background(), Options{App: "jellyfin", URL: srv.URL, APIKey: "k"})
	require.ErrorContains(t, err, "the app refused the credentials (status 401); check --api-key")
	_, err = Run(context.Background(), Options{App: "jellyfin", URL: srv.URL, Username: "u", Password: "p"})
	require.ErrorContains(t, err, "the app refused the credentials (status 401); check --username and --password")
}

func TestObjectNameIsAValidResourceName(t *testing.T) {
	assert.Equal(t, "tv-nzbgeek-prowlarr", objectName("tv", "NZBgeek (Prowlarr)", 0))
	assert.Equal(t, "tv-3", objectName("tv", "!!!", 2))
	assert.Len(t, objectName("tv", strings.Repeat("a", 300), 0), 253)
	assert.Equal(t, strings.Repeat("a", 252), objectName(strings.Repeat("a", 252)+".b", "qBit", 0), "a cut must not end on a dot")
}

// Two items with one resource name would leave only the last one applied.
func TestRunGivesEachObjectItsOwnName(t *testing.T) {
	client := func(id int, name string) string {
		return fmt.Sprintf(`{"id":%d,"name":%q,"protocol":"torrent","implementation":"QBittorrent","fields":[]}`, id, name)
	}
	named := func(clients ...string) (map[string]string, []string) {
		_, res := exportSonarr(t, Options{}, map[string]string{"/downloadclient": "[" + strings.Join(clients, ",") + "]"})
		names := map[string]string{}
		for _, dc := range objectsOf[*pvrv1alpha1.SonarrDownloadClient](res) {
			names[dc.Spec.Name] = dc.Name
		}
		return names, res.Warnings
	}
	box, dashed, second, other := client(1, "Seed Box"), client(2, "Seed-Box"), client(3, "Seed Box 2"), client(4, "Torznab")
	want := map[string]string{
		"Seed Box": "sonarr-seed-box", "Seed-Box": "sonarr-seed-box-3", "Seed Box 2": "sonarr-seed-box-2",
		"Torznab": "sonarr-torznab",
	}
	warning := `SonarrDownloadClient "Seed-Box": named sonarr-seed-box-3, because "Seed Box" is already sonarr-seed-box`

	got, warnings := named(box, dashed, second, other)
	assert.Equal(t, want, got, "an indexer and a download client can share a name, and a name in use isn't taken")
	assert.Contains(t, warnings, warning)
	got, warnings = named(other, second, dashed, box)
	assert.Equal(t, want, got, "the order the app lists them in changed the names")
	assert.Contains(t, warnings, warning)

	_, warnings = named(box, other)
	assert.NotContains(t, strings.Join(warnings, "\n"), "is already")
}

func TestObjectNamesAreUnique(t *testing.T) {
	r := &reader{}
	assert.Equal(t, []string{"tv-3", "tv-qbit", "tv-3-2"}, r.objectNames("SonarrDownloadClient", "tv", []string{"3", "qBit", "日本"}),
		"a name with nothing to keep becomes its position, which another item can be called")

	long := strings.Repeat("a", 300)
	names := r.objectNames("SonarrIndexer", "tv", []string{long + "b", long + "c", long + "d"})
	assert.Len(t, names[0], 253)
	assert.Equal(t, names[0][:251]+"-2", names[1])
	assert.Equal(t, names[0][:251]+"-3", names[2])

	dotted := "aa." + strings.Repeat("a.", 124) + "b"
	assert.Equal(t, []string{dotted, dotted[:250] + "-2"}, r.objectNames("SonarrIndexer", dotted, []string{"A", "B"}),
		"a number must not follow a dot")
}

func TestResultYAMLHasNoServerFields(t *testing.T) {
	_, res := exportSonarr(t, Options{})
	out, err := res.YAML()
	require.NoError(t, err)
	docs := strings.Split(string(out), "---\n")
	require.Len(t, docs, 4)
	assert.Contains(t, docs[0], "kind: Secret")
	assert.Contains(t, docs[1], "kind: Sonarr")
	assert.Contains(t, docs[2], "kind: SonarrDownloadClient")
	assert.Contains(t, docs[3], "kind: SonarrIndexer")
	assert.NotContains(t, string(out), "creationTimestamp")
	assert.NotContains(t, string(out), "status:")
}

func TestCredentialKeysAreValidAndUnique(t *testing.T) {
	c := &credentials{secret: "s", values: map[string]string{}}
	assert.Equal(t, "download-client-my-qbit-password", c.ref("", "download-client", "My qBit!", "password")["key"])
	assert.Equal(t, "download-client-my-qbit-password-2", c.ref("", "download-client", "my qbit", "password")["key"])
}

func fieldNamed(t *testing.T, fields []commonv1alpha1.ConfigField, name string) commonv1alpha1.ConfigField {
	t.Helper()
	for _, f := range fields {
		if f.Name == name {
			return f
		}
	}
	require.FailNow(t, "no field "+name)
	return commonv1alpha1.ConfigField{}
}

func fieldNames(fields []commonv1alpha1.ConfigField) []string {
	names := make([]string, 0, len(fields))
	for _, f := range fields {
		names = append(names, f.Name)
	}
	return names
}

func TestDecodeStrictRefusesAFieldTheResourceLacks(t *testing.T) {
	var cfg pvrv1alpha1.Sonarr
	require.NoError(t, decodeStrict([]byte(`{"metadata":{"name":"tv"},"spec":{"tags":[{"label":"anime"}]}}`), &cfg))
	assert.Equal(t, "tv", cfg.Name)

	err := decodeStrict([]byte(`{"spec":{"tagz":[{"label":"anime"}]}}`), &pvrv1alpha1.Sonarr{})
	require.ErrorContains(t, err, `unknown field "tagz"`, "a misspelled key in a mapping must fail, not vanish")
}

func TestIsCredential(t *testing.T) {
	for _, name := range []string{
		"username", "user", "authUser", "authUsername", "login", "email", "pin",
		"password", "authPass", "hashed_password", "apiKey", "api_key", "passkey", "rsskey", "pgpPrivateKey",
		"accessToken", "refreshToken", "requestTokenSecret", "cookie", "cookies", "webHookUrl", "botAPI", "authHeader",
	} {
		assert.True(t, isCredential(name), name)
	}
	for _, name := range []string{
		"baseUrl", "apiPath", "author", "botUsername", "chatId", "emailFrom", "enableMentions", "keywordId",
		"pass_video_name", "smtpHost", "useragent", "uploader",
	} {
		assert.False(t, isCredential(name), name)
	}
}

func TestHoldsURLCredential(t *testing.T) {
	for _, value := range []string{
		"http://me:hunter2@hook.example.com", "https://token@hook.example.com", "https://example.com/rss?passkey=abc", "https://example.com/api?t=search&apikey=abc",
		"&apikey=abc", "https://example.com/rss?torrent_pass=abc#top",
		"https://example.com/rss?apikey=abc;cat=5", "https://example.com/rss?cat=5;apikey=abc", "https://example.com/rss?apikey=a%zz",
		"https://example.com/rss?%74oken=abc", "https://example.com/rss?%zztoken=abc",
		"https://example.com/rss?token==abc", "https://example.com/rss?token=?abc", "https://example.com/rss?q=?token=abc",
		`Anime #1\https://example.com/rss?passkey=abc`, "https://example.com/#top https://example.com/rss?passkey=abc",
		"https://proxy.example/?url=https%3A%2F%2Fexample.com%2Frss%3Fpasskey%3Dabc", "https://example.com/rss?token=://abc",
		"https://proxy.example/?url=https%3A%2F%2Fexample.com%2Frss%3Fpasskey%3Dabc&label=%zz",
		`Anime\https://me:hunter2@example.com/rss`, "curl https://example.com https://me:hunter2@example.com",
	} {
		assert.True(t, holdsURLCredential(value), value)
	}
	for _, value := range []string{
		"", "http://hook.example.com", "https://example.com/rss?cat=5000", "https://example.com/rss?apikey=", "&cat=5000", "password=hunter2",
		"https://example.com/rss?apikey=&cat=5", "https://example.com/rss?apikey=#top",
		"https://example.com/@me", "https://example.com/rss?to=me@example.com",
		"https://example.com/rss#help?token=public",
	} {
		assert.False(t, holdsURLCredential(value), value)
	}
}

func TestExportWarnsAboutCredentialsLeftInURLs(t *testing.T) {
	const feed = "https://shows.example/rss?passkey=abc123"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v2/auth/login":
			http.SetCookie(w, &http.Cookie{Name: "SID", Value: "session", Path: "/"})
			_, _ = w.Write([]byte("Ok."))
		case "/api/v2/rss/items":
			_, _ = w.Write([]byte(`{"Moved":{"url":"https://me:hunter2@moved.example/rss"},"Open":{"url":"https://open.example/rss?cat=5"},` +
				`"` + feed + `":{"url":"https://shows.example/rss"}}`))
		case "/api/v2/rss/rules":
			_, _ = w.Write([]byte(`{"Show":{"affectedFeeds":["https://open.example/rss","` + feed + `"]}}`))
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	t.Cleanup(srv.Close)
	warned := func(exclude ...string) string {
		res, err := Run(context.Background(), Options{App: "qbittorrent", URL: srv.URL, Username: "u", Password: "p", Exclude: exclude})
		require.NoError(t, err)
		i := slices.IndexFunc(res.Warnings, func(w string) bool { return strings.Contains(w, "keep the config out of Git") })
		if i < 0 {
			return ""
		}
		return res.Warnings[i]
	}

	const warning = "QBittorrent: these have a credential in a URL, which the config can't read from a Secret; keep the config out of Git: "
	assert.Equal(t, warning+"spec.rssFeeds[0], spec.rssFeeds[2], spec.rssRules[0]", warned())
	assert.Equal(t, warning+"spec.rssRules[0]", warned("rssFeeds"))
	assert.Empty(t, warned("rssFeeds", "rssRules"))
}

func TestHoldsPlainCredentialReadsKeysAndNestedValues(t *testing.T) {
	const secret, public = "https://example.com/rss?token=abc", "https://example.com/rss"
	for _, value := range []any{secret, []any{public, secret}, map[string]any{"a": []any{map[string]any{"b": secret}}}, map[string]any{secret: 1.0}} {
		assert.True(t, holdsPlainCredential(value), "%v", value)
	}
	for _, value := range []any{nil, 1.0, public, "&token=abc", []any{public}, map[string]any{public: public}} {
		assert.False(t, holdsPlainCredential(value), "%v", value)
	}
}

func TestFieldsMoveCredentialsNamedByNeitherKeyNorMaskToTheSecret(t *testing.T) {
	item := map[string]any{"name": "Hook", "implementation": "Webhook", "fields": []any{
		map[string]any{"name": "url", "value": "https://hook.example.com/?token=abc", "privacy": "normal"},
		map[string]any{"name": "senderId", "value": "me", "privacy": "userName"},
		map[string]any{"name": "statelessUrls", "value": "discord://id/token"},
		map[string]any{"name": "method", "value": "post", "privacy": "normal"},
	}}
	r := &reader{creds: &credentials{secret: "sonarr-credentials", values: map[string]string{}}}

	fields := r.fields(item, nil, nil, "notification", true)

	ref := func(key string) map[string]any {
		return map[string]any{"secretKeyRef": map[string]any{"name": "sonarr-credentials", "key": key}}
	}
	assert.ElementsMatch(t, []any{
		map[string]any{"name": "url", "valueFrom": ref("notification-hook-url")},
		map[string]any{"name": "senderId", "valueFrom": ref("notification-hook-senderid")},
		map[string]any{"name": "statelessUrls", "valueFrom": ref("notification-hook-statelessurls")},
		map[string]any{"name": "method", "value": "post"},
	}, fields)

	assert.Equal(t, []any{map[string]any{"name": "method", "value": "post"}}, r.fields(item, nil, nil, "notification", false))
	assert.Len(t, r.warnings, 3)
}

func TestFieldsKeepNumericFreeleechTokenSetting(t *testing.T) {
	item := map[string]any{"fields": []any{
		map[string]any{"name": "useFreeleechToken", "value": 1.0},
	}}
	r := &reader{}
	assert.Equal(t, []any{map[string]any{"name": "useFreeleechToken", "value": 1.0}},
		r.fields(item, nil, nil, "indexer", true))
	assert.Empty(t, r.warnings)
}

func TestDownloadClientConnectionKeepsReadableCredentialsInTheSecret(t *testing.T) {
	r := &reader{creds: &credentials{secret: "prowlarr-credentials", values: map[string]string{}}}
	dc := map[string]any{}
	r.downloadClientConnection(dc, map[string]any{"name": "SAB", "fields": []any{
		map[string]any{"name": "apiKey", "value": "abc123"},
		map[string]any{"name": "password", "value": "********"},
	}}, nil, "category", provider.ProwlarrNeedsCategory)

	assert.Equal(t, map[string]any{"name": "prowlarr-credentials", "key": "download-client-sab-api-key"}, dc["apiKeySecretRef"])
	assert.Equal(t, map[string]any{"name": "prowlarr-credentials", "key": "download-client-sab-password"}, dc["passwordSecretRef"])
	assert.NotContains(t, dc, "usernameSecretRef")
	assert.Equal(t, map[string]string{"download-client-sab-api-key": "abc123", "download-client-sab-password": ""}, r.creds.values)
}

func TestDownloadClientConnectionKeepsAnEmptyValueANewClientWouldNotGet(t *testing.T) {
	r := &reader{creds: &credentials{secret: "sonarr-credentials", values: map[string]string{}}}
	defaults := map[string]map[string]any{
		"QBittorrent":  {"urlBase": nil, "tvCategory": "tv-sonarr"},
		"Deluge":       {"urlBase": nil, "tvCategory": "tv-sonarr"},
		"Transmission": {"urlBase": "/transmission/", "tvCategory": nil},
		"Sabnzbd":      {"tvCategory": "tv"},
	}
	for impl, want := range map[string]map[string]any{
		"QBittorrent":  {},
		"Deluge":       {"category": ""},
		"Transmission": {"urlBase": ""},
		"Sabnzbd":      {},
	} {
		dc := map[string]any{}
		r.downloadClientConnection(dc, map[string]any{"name": "Client", "implementation": impl, "fields": []any{
			map[string]any{"name": "urlBase", "value": ""},
			map[string]any{"name": "tvCategory", "value": ""},
		}}, defaults, "tvCategory", provider.PVRNeedsCategory)
		assert.Equal(t, want, dc, impl)
	}

	dc := map[string]any{}
	r.downloadClientConnection(dc, map[string]any{"name": "Client", "implementation": "QBittorrent", "fields": []any{
		map[string]any{"name": "category", "value": ""},
	}}, map[string]map[string]any{"QBittorrent": {"category": "prowlarr"}}, "category", provider.ProwlarrNeedsCategory)
	assert.Equal(t, map[string]any{"category": ""}, dc, "Prowlarr takes a qBittorrent without a category")
}
