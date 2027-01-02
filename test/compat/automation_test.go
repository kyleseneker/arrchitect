//go:build compat

package compat

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	automationv1alpha1 "github.com/kyleseneker/arrchitect/api/automation/v1alpha1"
	autobrrclient "github.com/kyleseneker/arrchitect/internal/client/autobrr"
	"github.com/kyleseneker/arrchitect/internal/controller/automation"
	"github.com/kyleseneker/arrchitect/internal/controller/reconciler"
	"github.com/kyleseneker/arrchitect/internal/httpapi"
)

func TestAutobrr(t *testing.T) {
	t.Parallel()
	ab := startContainer(t, containerSpec{name: "autobrr", image: autobrrImage, port: 7474})
	key := autobrrAPIKey(t, ab.url())
	qbit, qbitPassword := startQBittorrent(t)
	proxy := newRecordingProxy(t, ab.url())

	update := []string{
		`{"op": "replace", "path": "/spec/downloadClients/1/enabled", "value": false}`,
		`{"op": "replace", "path": "/spec/feeds/0/interval", "value": 45}`,
		`{"op": "replace", "path": "/spec/ircNetworks/0/nick", "value": "compat-bot2"}`,
		`{"op": "replace", "path": "/spec/ircNetworks/0/proxyName", "value": ""}`,
		`{"op": "replace", "path": "/spec/ircNetworks/0/bouncerAddress", "value": ""}`,
		`{"op": "replace", "path": "/spec/indexers/0/proxyName", "value": ""}`,
		`{"op": "replace", "path": "/spec/downloadClients/1/externalDownloadClient", "value": ""}`,
		`{"op": "replace", "path": "/spec/filters/0/priority", "value": 2}`,
		`{"op": "replace", "path": "/spec/filters/0/indexerNames", "value": []}`,
		`{"op": "replace", "path": "/spec/filters/0/tags", "value": []}`,
		`{"op": "replace", "path": "/spec/filters/0/exceptTags", "value": []}`,
		`{"op": "replace", "path": "/spec/filters/0/resolutions", "value": []}`,
		`{"op": "replace", "path": "/spec/filters/0/sources", "value": []}`,
		`{"op": "replace", "path": "/spec/filters/0/matchHdr", "value": []}`,
		`{"op": "replace", "path": "/spec/filters/0/origins", "value": []}`,
		`{"op": "replace", "path": "/spec/filters/0/freeleechPercent", "value": ""}`,
		`{"op": "replace", "path": "/spec/filters/0/seasons", "value": ""}`,
		`{"op": "replace", "path": "/spec/filters/0/actions/0/category", "value": ""}`,
		`{"op": "replace", "path": "/spec/filters/0/actions/0/tags", "value": ""}`,
		`{"op": "replace", "path": "/spec/notifications/0/events", "value": ["pushApproved"]}`,
		`{"op": "replace", "path": "/spec/proxies/0/timeout", "value": 60}`,
		`{"op": "replace", "path": "/spec/downloadClients/0/rules/maxActiveDownloads", "value": 5}`,
		`{"op": "replace", "path": "/spec/feeds/0/maxAge", "value": 3600}`,
	}
	if atNewest() {
		// Autobrr before 1.84.0 answers a change to a list that has never
		// refreshed with a 500.
		update = append(update, `{"op": "add", "path": "/spec/lists/0/includeYear", "value": true}`)
		update = append(update, `{"op": "add", "path": "/spec/notifications/-", "value": {
			"name": "Compat WxPusher", "type": "WxPusher",
			"options": [{"name": "token", "valueFrom": {
				"secretKeyRef": {"name": "compat-credentials", "key": "wxpusher-token"}
			}}]
		}}`)
	}

	checkCompat(t, compatCase{
		fixture:     "autobrr.yaml",
		newerFields: []string{"/spec/filters/0/actions/0/sequentialDownload"},
		update:      "[" + strings.Join(update, ",") + "]",
		verifyUpdate: func(t *testing.T) {
			hc := autobrrClient(t, ab.url(), key)
			filter := autobrrFilter(t, hc, "TV - 1080p")
			for _, key := range []string{
				"indexers", "tags", "except_tags", "resolutions", "sources", "match_hdr", "origins", "freeleech_percent", "seasons",
			} {
				assert.Empty(t, filter[key], "%s wasn't cleared", key)
			}
			assert.Equal(t, "BAD", filter["except_release_groups"], "the update kept the fields it didn't change")
			action := autobrrAction(t, filter, "Send to qBittorrent")
			assert.Empty(t, action["category"], "the action's category wasn't cleared")
			assert.Empty(t, action["tags"], "the action's tags weren't cleared")
			movies := autobrrFilter(t, hc, "Movies - 1080p")
			assert.Equal(t, "movies", autobrrAction(t, movies, "Send to qBittorrent")["category"],
				"the update changed another filter's action")
			networks, err := hc.GetJSONList(context.Background(), "/api/irc")
			require.NoError(t, err)
			require.Len(t, networks, 1)
			assert.Equal(t, false, networks[0]["use_proxy"], "the network still uses its proxy")
			assert.Equal(t, false, networks[0]["use_bouncer"], "the network still uses its bouncer")
		},
		export: "autobrr",
		vars: map[string]string{
			"URL": proxy.url(), "HOST": hostIP, "QBITTORRENT_PORT": strconv.Itoa(qbit.port),
		},
		secrets: map[string]string{
			"api-key": key, "qbittorrent-username": qbittorrentUser, "qbittorrent-password": qbitPassword,
			"sonarr-api-key": randomKey(), "ipt-passkey": randomKey(), "torznab-api-key": randomKey(),
			"gotify-token": randomKey(), "proxy-username": "compat", "proxy-password": randomKey(),
			"edge-username": "compat", "edge-password": randomKey(), "feed-cookie": "session=" + randomKey(),
			"wxpusher-token":      "SPT_" + randomKey(),
			"irc-server-password": randomKey(), "push-url": "http://push.example.invalid/hook?token=compat",
		},
		newObj: func() reconciler.ConfigResource { return &automationv1alpha1.Autobrr{} },
		reconciler: func(c client.Client) reconcile.Reconciler {
			return &automation.AutobrrReconciler{Client: c, Recorder: events.NewFakeRecorder(100)}
		},
		proxy:   proxy,
		observe: true,
		verify: func(t *testing.T) {
			hc := autobrrClient(t, ab.url(), key)
			ctx := context.Background()
			downloaders, err := autobrrclient.NewClient(hc).ListDownloadClients(ctx)
			require.NoError(t, err)
			require.Len(t, downloaders, 2)
			assert.Equal(t, "QBITTORRENT", named(downloaders, "qBittorrent")["type"])
			sonarr, _ := named(downloaders, "Sonarr")["settings"].(map[string]any)
			assert.Equal(t, "<redacted>", sonarr["apikey"], "the Sonarr client has no API key")
			sonarrAuth, _ := sonarr["auth"].(map[string]any)
			assert.Equal(t, "BASIC_AUTH", sonarrAuth["type"])
			assert.Equal(t, "compat", sonarrAuth["username"])
			assert.Equal(t, "qBittorrent", sonarr["external_download_client"])
			qbitSettings, _ := named(downloaders, "qBittorrent")["settings"].(map[string]any)
			qbitRules, _ := qbitSettings["rules"].(map[string]any)
			assert.Equal(t, true, qbitRules["enabled"])
			assert.Equal(t, "MAX_DOWNLOADS_REACHED", qbitRules["ignore_slow_torrents_condition"])
			assert.InDelta(t, 2048, qbitRules["download_speed_threshold"], 0)
			indexers, err := hc.GetJSONList(ctx, "/api/indexer")
			require.NoError(t, err)
			require.Len(t, indexers, 2)
			ipt, err := hc.GetJSON(ctx, fmt.Sprintf("/api/indexer/%.0f", named(indexers, "IPTorrents")["id"]))
			require.NoError(t, err)
			assert.Equal(t, "ipt", ipt["identifier"])
			assert.Equal(t, "https://iptorrents.com/", ipt["base_url"])
			iptSettings, _ := ipt["settings"].(map[string]any)
			assert.Equal(t, "<redacted>", iptSettings["passkey"], "the passkey did not reach Autobrr")
			assert.Equal(t, "torznab", named(indexers, "Compat Torznab")["implementation"])
			feeds, err := hc.GetJSONList(ctx, "/api/feeds")
			require.NoError(t, err)
			require.Len(t, feeds, 1)
			feedIndexer, _ := feeds[0]["indexer"].(map[string]any)
			assert.Equal(t, "Compat Torznab", feedIndexer["name"])
			assert.Equal(t, "<redacted>", feeds[0]["cookie"], "the feed has no cookie")
			assert.InDelta(t, 30, feeds[0]["timeout"], 0)
			feedSettings, _ := feeds[0]["settings"].(map[string]any)
			assert.Equal(t, "MAGNET", feedSettings["download_type"])
			networks, err := hc.GetJSONList(ctx, "/api/irc")
			require.NoError(t, err)
			require.Len(t, networks, 1)
			assert.Equal(t, map[string]any{"mechanism": "NONE"}, networks[0]["auth"])
			assert.Equal(t, "<redacted>", networks[0]["pass"], "the network has no server password")
			assert.Equal(t, "znc.example.invalid:6697", networks[0]["bouncer_addr"])
			assert.Equal(t, true, networks[0]["bot_mode"])
			proxies, err := hc.GetJSONList(ctx, "/api/proxy")
			require.NoError(t, err)
			require.Len(t, proxies, 1)
			assert.Equal(t, "SOCKS5", proxies[0]["type"])
			assert.Equal(t, "compat", proxies[0]["user"])
			assert.Equal(t, true, networks[0]["use_proxy"])
			assert.Equal(t, proxies[0]["id"], networks[0]["proxy_id"], "the network does not use the proxy")
			assert.Equal(t, proxies[0]["id"], ipt["proxy_id"], "the indexer does not use the proxy")
			filter := autobrrFilter(t, hc, "TV - 1080p")
			assert.Equal(t, "tv,hd", filter["tags"])
			filterIndexers, _ := filter["indexers"].([]any)
			require.Len(t, filterIndexers, 1, "the filter is not linked to its indexer")
			action := autobrrAction(t, filter, "Send to qBittorrent")
			assert.Equal(t, "tv", action["category"])
			assert.Equal(t, named(downloaders, "qBittorrent")["id"], action["client_id"])
			movies := autobrrFilter(t, hc, "Movies - 1080p")
			assert.Equal(t, "movies", autobrrAction(t, movies, "Send to qBittorrent")["category"])
			push := autobrrAction(t, autobrrFilter(t, hc, "Push to a webhook"), "Push")
			assert.Equal(t, "http://push.example.invalid/hook?token=compat", push["webhook_host"])
			assert.Equal(t, "JSON", push["webhook_type"])
			assert.Equal(t, "POST", push["webhook_method"])
			assert.JSONEq(t, `{"title": "{{ .TorrentName }}"}`, fmt.Sprint(push["webhook_data"]))
			assert.Equal(t, []any{"DV"}, filter["match_hdr"])
			assert.Equal(t, "cam,ts", filter["except_tags"])
			assert.Equal(t, "DAY", filter["max_downloads_unit"])
			assert.InDelta(t, 1.5, action["limit_ratio"], 0)
			assert.Equal(t, "SUBFOLDER_CREATE", action["content_layout"])
			if atNewest() {
				assert.Equal(t, true, action["sequential_download"])
			}
			lists, err := hc.GetJSONList(ctx, "/api/lists")
			require.NoError(t, err)
			require.Len(t, lists, 1)
			assert.Equal(t, named(downloaders, "Sonarr")["id"], lists[0]["client_id"])
			listFilters, _ := lists[0]["filters"].([]any)
			require.Len(t, listFilters, 1, "the list does not feed its filter")
			assert.Equal(t, true, lists[0]["include_alternate_titles"])
		},
		prune: `[
			{"op": "replace", "path": "/spec/notifications/0/name", "value": "Renamed Gotify"},
			{"op": "replace", "path": "/spec/lists/0/name", "value": "Renamed List"},
			{"op": "replace", "path": "/spec/filters/0/actions/0/name", "value": "Renamed Action"}
		]`,
		pruneKinds: []string{"notifications", "lists", "actions"},
		pruned: func(t *testing.T, _ map[string][]string) {
			ctx := context.Background()
			hc := autobrrClient(t, ab.url(), key)
			autobrrAction(t, autobrrFilter(t, hc, "TV - 1080p"), "Renamed Action")
			autobrrAction(t, autobrrFilter(t, hc, "Movies - 1080p"), "Send to qBittorrent")
			for path, names := range map[string][2]string{
				"/api/notification": {"Compat Gotify", "Renamed Gotify"},
				"/api/lists":        {"Compat Sonarr", "Renamed List"},
			} {
				items, err := hc.GetJSONList(ctx, path)
				require.NoError(t, err)
				assert.Nil(t, named(items, names[0]), "%s still has the old item", path)
				assert.NotNil(t, named(items, names[1]), "%s doesn't have the new item", path)
			}
		},
		cleanup: func(t *testing.T, _ map[string][]string) {
			hc := autobrrClient(t, ab.url(), key)
			downloaders, err := autobrrclient.NewClient(hc).ListDownloadClients(context.Background())
			require.NoError(t, err)
			assert.Empty(t, downloaders, "Autobrr still has the download clients the operator created")
			for _, path := range []string{"/api/indexer", "/api/feeds", "/api/irc", "/api/filters", "/api/lists", "/api/proxy"} {
				items, err := hc.GetJSONList(context.Background(), path)
				require.NoError(t, err)
				assert.Empty(t, items, "%s still has what the operator created", path)
			}
		},
	})
}

// autobrrFilter is the one filter with this name, with its actions.
func autobrrFilter(t *testing.T, hc *httpapi.HTTPClient, name string) map[string]any {
	t.Helper()
	filters, err := hc.GetJSONList(context.Background(), "/api/filters")
	require.NoError(t, err)
	require.Len(t, filters, 3)
	filter, err := hc.GetJSON(context.Background(), fmt.Sprintf("/api/filters/%.0f", named(filters, name)["id"]))
	require.NoError(t, err)
	return filter
}

// autobrrAction is the filter's one action, which has this name.
func autobrrAction(t *testing.T, filter map[string]any, name string) map[string]any {
	t.Helper()
	actions, _ := filter["actions"].([]any)
	require.Len(t, actions, 1, "%s has the wrong number of actions", filter["name"])
	action, _ := actions[0].(map[string]any)
	require.Equal(t, name, action["name"], "%s has the wrong action", filter["name"])
	return action
}

func autobrrClient(t *testing.T, url, key string) *httpapi.HTTPClient {
	t.Helper()
	hc, err := httpapi.NewHTTPClient(url, httpapi.AuthAPIKey, httpapi.WithAPIKey(key),
		httpapi.WithAPIKeyHeader("X-API-Token"), httpapi.WithAppLabel("compat"))
	require.NoError(t, err)
	return hc
}

// autobrrAPIKey onboards a fresh Autobrr, signs in and creates an API key, the
// steps its web UI takes on first start.
func autobrrAPIKey(t *testing.T, base string) string {
	t.Helper()
	waitFor(t, "autobrr", 2*time.Minute, func() error {
		resp, err := http.Get(base + "/api/healthz/liveness")
		if err != nil {
			return err
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("liveness %d", resp.StatusCode)
		}
		return nil
	})
	creds := []byte(`{"username":"compat","password":"compat-password-123"}`)
	post := func(c *http.Client, path string, body []byte) *http.Response {
		resp, err := c.Post(base+path, "application/json", bytes.NewReader(body))
		require.NoError(t, err)
		require.Less(t, resp.StatusCode, 300, "%s answered %d", path, resp.StatusCode)
		return resp
	}
	jar, err := cookiejar.New(nil)
	require.NoError(t, err)
	c := &http.Client{Jar: jar}
	_ = post(c, "/api/auth/onboard", creds).Body.Close()
	_ = post(c, "/api/auth/login", creds).Body.Close()
	// The scopes docs/example-stack.md gives; Autobrr before 1.91 ignores them.
	scopes := `"config:read","downloaders:write","indexers:write","irc:write","feeds:write","filters:write",` +
		`"notifications:write","lists:write","proxies:write"`
	key := []byte(`{"name":"compat","scopes":[` + scopes + `]}`)
	resp := post(c, "/api/keys", key)
	defer func() { _ = resp.Body.Close() }()
	var created struct{ Key string }
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&created))
	require.NotEmpty(t, created.Key)
	return created.Key
}
