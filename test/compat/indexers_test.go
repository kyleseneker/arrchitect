//go:build compat

package compat

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	indexersv1alpha1 "github.com/kyleseneker/arrchitect/api/indexers/v1alpha1"
	"github.com/kyleseneker/arrchitect/internal/controller/indexers"
	"github.com/kyleseneker/arrchitect/internal/controller/reconciler"
	"github.com/kyleseneker/arrchitect/internal/testnet"
)

func TestProwlarr(t *testing.T) {
	t.Parallel()
	prowlarr, key := startPVR(t, "prowlarr", prowlarrImage, 9696, "v1")
	sonarr, sonarrKey := startPVR(t, "sonarr", sonarrImage, 8989, "v3")
	qbit, qbitPassword := startQBittorrent(t)
	fakes := startFakes(t)
	proxy := newRecordingProxy(t, prowlarr.url())
	gone := ownedGone(testnet.Client(t, prowlarr.url(), key), indexers.ProwlarrDefinition())

	checkCompat(t, compatCase{
		fixture: "prowlarr.yaml",
		update: `[
			{"op": "replace", "path": "/spec/appProfiles/0/minimumSeeders", "value": 3},
			{"op": "replace", "path": "/spec/applications/0/syncCategories", "value": [5000, 5030, 5040]},
			{"op": "replace", "path": "/spec/indexers/0/priority", "value": 25},
			{"op": "replace", "path": "/spec/indexers/0/fields/3/value", "value": ""},
			{"op": "replace", "path": "/spec/downloadClients/0/priority", "value": 2},
			{"op": "replace", "path": "/spec/notifications/0/onGrab", "value": false},
			{"op": "replace", "path": "/spec/proxies/0/port", "value": 3129},
			{"op": "replace", "path": "/spec/downloadClients/0/category", "value": ""},
			{"op": "add", "path": "/spec/downloadClients/0/urlBase", "value": ""}
		]`,
		verifyUpdate: func(t *testing.T) {
			hc := testnet.Client(t, prowlarr.url(), key)
			assert.Contains(t, namedFields(requireNamed(t, hc, "/api/v1/downloadclient", "qBittorrent")), "category=",
				"the category wasn't cleared")
			assert.Contains(t, namedFields(requireNamed(t, hc, "/api/v1/indexer", "Compat Torznab")),
				"torrentBaseSettings.seedRatio=<nil>", "the seed ratio wasn't cleared")
		},
		export: "prowlarr",
		vars: map[string]string{
			"URL": proxy.url(), "HOST": hostIP, "FAKES": fakes, "QBITTORRENT_PORT": strconv.Itoa(qbit.port),
			"PROWLARR_URL": prowlarr.url(), "SONARR_URL": sonarr.url(),
		},
		secrets: map[string]string{
			"api-key": key, "sonarr-api-key": sonarrKey,
			"qbittorrent-username": qbittorrentUser, "qbittorrent-password": qbitPassword,
			"proxy-username": "compat", "proxy-password": randomKey(),
			"app-auth-username": "compat-user", "app-auth-password": randomKey(),
		},
		newerFields: []string{"/spec/applications/0/authUsernameSecretRef", "/spec/applications/0/authPasswordSecretRef"},
		newObj:      func() reconciler.ConfigResource { return &indexersv1alpha1.Prowlarr{} },
		reconciler: func(c client.Client) reconcile.Reconciler {
			return &indexers.ProwlarrReconciler{Client: c, Recorder: events.NewFakeRecorder(100)}
		},
		proxy:   proxy,
		observe: true,
		verify: func(t *testing.T) {
			hc := testnet.Client(t, prowlarr.url(), key)
			requireNamed(t, hc, "/api/v1/appprofile", "Compat Profile")
			application := requireNamed(t, hc, "/api/v1/applications", "Sonarr")
			if atNewest() {
				fields, _ := application["fields"].([]any)
				i := slices.IndexFunc(fields, func(f any) bool { return f.(map[string]any)["name"] == "authUsername" })
				require.GreaterOrEqual(t, i, 0, "the application has no authUsername")
				assert.Equal(t, "compat-user", fields[i].(map[string]any)["value"])
			}
			requireNamed(t, hc, "/api/v1/indexer", "Compat Torznab")
			requireNamed(t, hc, "/api/v1/downloadclient", "qBittorrent")
			requireNamed(t, hc, "/api/v1/notification", "Compat Webhook")
			// The application is only useful if Prowlarr can push the indexer into Sonarr.
			sonarrHC := testnet.Client(t, sonarr.url(), sonarrKey)
			waitFor(t, "indexer sync to Sonarr", 2*time.Minute, func() error {
				items, err := sonarrHC.GetJSONList(context.Background(), "/api/v3/indexer")
				if err != nil {
					return err
				}
				for _, item := range items {
					if item["name"] == "Compat Torznab (Prowlarr)" {
						return nil
					}
				}
				return fmt.Errorf("sonarr has %d indexers, none synced from Prowlarr", len(items))
			})
		},
		prune: `[
			{"op": "replace", "path": "/spec/notifications/0/name", "value": "Renamed Webhook"},
			{"op": "replace", "path": "/spec/proxies/0/name", "value": "Renamed Proxy"}
		]`,
		pruneKinds: []string{"notifications", "proxies"},
		pruned:     gone,
		cleanup:    gone,
	})
}

func TestFlareSolverr(t *testing.T) {
	t.Parallel()
	fs := startContainer(t, containerSpec{
		name: "flaresolverr", image: flaresolverrImage, port: 8191, env: map[string]string{"LOG_LEVEL": "info"},
	})
	waitFor(t, "flaresolverr", 3*time.Minute, func() error {
		_, err := flaresolverrSessions(fs.url())
		return err
	})
	proxy := newRecordingProxy(t, fs.url())
	gone := func(t *testing.T, owned map[string][]string) {
		sessions, err := flaresolverrSessions(fs.url())
		require.NoError(t, err)
		for _, name := range owned["sessions"] {
			assert.NotContains(t, sessions, name, "a session the operator created is still there")
		}
	}

	checkCompat(t, compatCase{
		fixture: "flaresolverr.yaml",
		export:  "flaresolverr",
		vars:    map[string]string{"URL": proxy.url()},
		newObj:  func() reconciler.ConfigResource { return &indexersv1alpha1.FlareSolverr{} },
		reconciler: func(c client.Client) reconcile.Reconciler {
			return &indexers.FlareSolverrReconciler{Client: c, Recorder: events.NewFakeRecorder(100)}
		},
		proxy: proxy,
		// Every command is a POST to /v1; listing sessions changes nothing.
		read: func(r request) bool {
			return getOnly(r) || strings.Contains(r.Body, `"sessions.list"`)
		},
		observe: true,
		verify: func(t *testing.T) {
			sessions, err := flaresolverrSessions(fs.url())
			require.NoError(t, err)
			assert.Subset(t, sessions, []string{"prowlarr", "compat"})
		},
		prune:      `[{"op": "remove", "path": "/spec/sessions/1"}]`,
		pruneKinds: []string{"sessions"},
		pruned:     gone,
		cleanup:    gone,
	})
}

// flaresolverrSessions lists sessions directly, outside the operator.
func flaresolverrSessions(base string) ([]string, error) {
	resp, err := http.Post(base+"/v1", "application/json", strings.NewReader(`{"cmd":"sessions.list"}`))
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	var reply struct {
		Status   string   `json:"status"`
		Sessions []string `json:"sessions"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&reply); err != nil {
		return nil, err
	}
	if reply.Status != "ok" {
		return nil, fmt.Errorf("sessions.list: %s", reply.Status)
	}
	return reply.Sessions, nil
}
