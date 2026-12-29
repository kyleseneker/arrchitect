package downloads

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	downloadsv1alpha1 "github.com/kyleseneker/arrchitect/api/downloads/v1alpha1"
	"github.com/kyleseneker/arrchitect/internal/controller/internal/contract"
	"github.com/kyleseneker/arrchitect/internal/controller/reconciler"
	"github.com/kyleseneker/arrchitect/internal/testnet"
)

func TestQBPreferencePayloadUsesAPIKeyNames(t *testing.T) {
	prefs := &downloadsv1alpha1.QBittorrentPreferences{
		SavePath:              "/data/torrents",
		Locale:                "en",
		TempPathEnabled:       new(true),
		DHT:                   new(false),
		PEX:                   new(false),
		LSD:                   new(false),
		Encryption:            "require",
		MaxConnec:             new(int32(200)),
		MaxConnecPerTorrent:   new(int32(50)),
		MaxUploads:            new(int32(20)),
		MaxUploadsPerTorrent:  new(int32(5)),
		MaxRatioEnabled:       new(true),
		MaxRatio:              new(commonv1alpha1.Decimal("2.0")),
		MaxRatioAction:        "stop",
		MaxSeedingTimeEnabled: new(true),
		MaxSeedingTime:        new(int32(10080)),
		PreallocateAll:        new(true),
		WebUIPort:             8080,
	}

	got, err := qbPreferencePayload(prefs, nil)
	require.NoError(t, err, "qbPreferencePayload")

	want := map[string]any{
		"save_path":                "/data/torrents",
		"locale":                   "en",
		"temp_path_enabled":        true,
		"dht":                      false,
		"pex":                      false,
		"lsd":                      false,
		"encryption":               1,
		"max_connec":               int32(200),
		"max_connec_per_torrent":   int32(50),
		"max_uploads":              int32(20),
		"max_uploads_per_torrent":  int32(5),
		"max_ratio_enabled":        true,
		"max_ratio":                2.0,
		"max_ratio_act":            0,
		"max_seeding_time_enabled": true,
		"max_seeding_time":         int32(10080),
		"preallocate_all":          true,
		"web_ui_port":              int32(8080),
	}

	assert.Equal(t, want, got, "payload mismatch")
}

func TestQBPreferencePayloadCoversEverySpecField(t *testing.T) {
	contract.AssertEveryFieldEmitted(t, &downloadsv1alpha1.QBittorrentPreferences{},
		func(p *downloadsv1alpha1.QBittorrentPreferences) map[string]any {
			out, err := qbPreferencePayload(p, func(commonv1alpha1.SecretKeyRef) (string, error) { return "secret", nil })
			require.NoError(t, err, "qbPreferencePayload")
			return out
		},
		func(p *downloadsv1alpha1.QBittorrentPreferences) {
			p.MaxRatio = new(commonv1alpha1.Decimal("1.0"))
			p.MaxRatioAction = "stop"
			p.Encryption = "require"
			p.MaxRatioEnabled = new(true)
			p.MaxSeedingTimeEnabled = new(true)
			p.MaxInactiveSeedingTimeEnabled = new(true)
			p.SchedulerDays = "weekends"
			p.ExcludedFileNames = []string{"*.lnk"}
			p.WebUIDomainList = []string{"qbittorrent.example.com"}
			p.WebUIReverseProxiesList = []string{"10.0.0.0/8"}
			p.BypassAuthSubnetWhitelist = new("10.0.0.0/8")
			p.BannedIPs = []string{"10.0.0.1"}
			p.AddTrackers = []string{"udp://tracker.example.com:1337/announce"}
			p.RSSSmartEpisodeFilters = []string{`s(\d+)e(\d+)`}
		})
}

// qBittorrent stores banned addresses in RFC 5952 form, sorted and once each,
// so anything else would read back as a change on every pass.
func TestQBPreferencePayloadSendsBannedIPsAsQBittorrentStoresThem(t *testing.T) {
	got, err := qbPreferencePayload(&downloadsv1alpha1.QBittorrentPreferences{
		BannedIPs: []string{"2001:DB8:0:0::1", "10.0.0.2", "10.0.0.10", "2001:db8::1"},
	}, nil)
	require.NoError(t, err)
	assert.Equal(t, "10.0.0.10\n10.0.0.2\n2001:db8::1", got["banned_IPs"])

	_, err = qbPreferencePayload(&downloadsv1alpha1.QBittorrentPreferences{BannedIPs: []string{"10.0.0.0/8"}}, nil)
	assert.ErrorContains(t, err, `"10.0.0.0/8" isn't an IP address`)
}

// qBittorrent stores one subnet a line, each with its mask and without host
// bits, so anything else would read back as a change on every pass.
func TestQBPreferencePayloadSendsSubnetsAsQBittorrentStoresThem(t *testing.T) {
	for _, tt := range []struct{ name, declared, want string }{
		{"one", "10.0.0.0/8", "10.0.0.0/8"},
		{"commas", "10.0.0.0/8, 192.168.0.0/16", "10.0.0.0/8\n192.168.0.0/16"},
		{"lines", "10.0.0.0/8\n192.168.0.0/16\n", "10.0.0.0/8\n192.168.0.0/16"},
		{"addresses", "10.0.0.5,2001:DB8:0:0::1", "10.0.0.5/32\n2001:db8::1/128"},
		{"host bits", "10.1.2.3/8,2001:db8::1/32", "10.0.0.0/8\n2001:db8::/32"},
		{"masks written out", "10.1.2.3/255.0.0.0,192.168.1.0/255.255.255.0", "10.0.0.0/8\n192.168.1.0/24"},
		{"octets left off", "10,172.16/12,192.168.", "10.0.0.0/8\n172.16.0.0/12\n192.168.0.0/16"},
		{"leading zeros", "010.0.0.01,192.168.0.0/016,172.16.0.0/255.240.000.000", "10.0.0.1/32\n192.168.0.0/16\n172.16.0.0/12"},
		{"IPv6 zone", "fe80::1%eth0,fe80::1%eth0/64", "fe80::1%eth0/128\nfe80::%eth0/64"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := qbPreferencePayload(&downloadsv1alpha1.QBittorrentPreferences{BypassAuthSubnetWhitelist: new(tt.declared)}, nil)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got["bypass_auth_subnet_whitelist"])
		})
	}
	for _, entry := range []string{"10.0.0.0/33", "10.0.0.256", "10.0.0.0.0", "10..0.1", "10.0.0.0/255.0.255.0", "10.0.0.0/255.255", "2001:db8::/129", "2001:db8::/255.0.0.0", "10.0.0.0/-1", "10.0.0.0/", "example.com"} {
		t.Run(entry, func(t *testing.T) {
			_, err := qbPreferencePayload(&downloadsv1alpha1.QBittorrentPreferences{BypassAuthSubnetWhitelist: new("10.0.0.0/8," + entry)}, nil)
			assert.ErrorContains(t, err, fmt.Sprintf("bypassAuthSubnetWhitelist: %q isn't a subnet", entry))
		})
	}
}

// qBittorrent writes some addresses differently, such as ::192.0.2.1 for
// ::c000:201.
func TestKeepSameSubnetsComparesWhatTheyMean(t *testing.T) {
	const key = "bypass_auth_subnet_whitelist"
	for _, tt := range []struct{ name, stored, want string }{
		{"same subnets", "::192.0.2.1/128\n10.0.0.0/8", "::192.0.2.1/128\n10.0.0.0/8"},
		{"another subnet", "::192.0.2.2/128\n10.0.0.0/8", "::c000:201/128\n10.0.0.0/8"},
		{"none", "", "::c000:201/128\n10.0.0.0/8"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			payload, err := qbPreferencePayload(&downloadsv1alpha1.QBittorrentPreferences{BypassAuthSubnetWhitelist: new("::192.0.2.1,10.0.0.0/8")}, nil)
			require.NoError(t, err)
			keepSameSubnets(payload, map[string]any{key: tt.stored})
			assert.Equal(t, tt.want, payload[key])
		})
	}
	payload := map[string]any{}
	keepSameSubnets(payload, map[string]any{key: ""})
	assert.Empty(t, payload)
}

// A blank line starts a new tier in qBittorrent's list.
func TestQBPreferencePayloadPutsEachAddedTrackerInItsOwnTier(t *testing.T) {
	got, err := qbPreferencePayload(&downloadsv1alpha1.QBittorrentPreferences{
		AddTrackers: []string{"udp://a.example.com:1337/announce", "https://b.example.com/announce"},
	}, nil)
	require.NoError(t, err)
	assert.Equal(t, "udp://a.example.com:1337/announce\n\nhttps://b.example.com/announce", got["add_trackers"])
}

func TestQBPreferencePayloadReadsTheProxyCredentials(t *testing.T) {
	secrets := map[string]string{"proxy-user": "vpn", "proxy-pass": "hunter2"}
	got, err := qbPreferencePayload(&downloadsv1alpha1.QBittorrentPreferences{
		ProxyType: "SOCKS5", ProxyAuthEnabled: new(true),
		ProxyUsernameSecretRef: &commonv1alpha1.SecretKeyRef{Name: "vpn", Key: "proxy-user"},
		ProxyPasswordSecretRef: &commonv1alpha1.SecretKeyRef{Name: "vpn", Key: "proxy-pass"},
	}, func(ref commonv1alpha1.SecretKeyRef) (string, error) { return secrets[ref.Key], nil })
	require.NoError(t, err)
	assert.Equal(t, map[string]any{
		"proxy_type": "SOCKS5", "proxy_auth_enabled": true, "proxy_username": "vpn", "proxy_password": "hunter2",
	}, got)
}

func TestQBPreferencePayloadJoinsTheWebUILists(t *testing.T) {
	got, err := qbPreferencePayload(&downloadsv1alpha1.QBittorrentPreferences{
		WebUIDomainList:         []string{"qbittorrent.example.com", "qbittorrent.media.svc.cluster.local"},
		WebUIReverseProxiesList: []string{"10.0.0.0/8", "192.168.1.1"},
	}, nil)
	require.NoError(t, err)
	assert.Equal(t, "qbittorrent.example.com;qbittorrent.media.svc.cluster.local", got["web_ui_domain_list"])
	assert.Equal(t, "10.0.0.0/8;192.168.1.1", got["web_ui_reverse_proxies_list"])
}

func TestQBPreferencePayloadRejectsBadValues(t *testing.T) {
	_, err := qbPreferencePayload(&downloadsv1alpha1.QBittorrentPreferences{MaxRatio: new(commonv1alpha1.Decimal("abc"))}, nil)
	assert.Error(t, err, "expected error for unparseable maxRatio")
	_, err = qbPreferencePayload(&downloadsv1alpha1.QBittorrentPreferences{MaxRatioAction: "nope"}, nil)
	assert.Error(t, err, "expected error for unknown maxRatioAction")
	_, err = qbPreferencePayload(&downloadsv1alpha1.QBittorrentPreferences{SchedulerDays: "someday"}, nil)
	assert.Error(t, err, "expected error for unknown schedulerDays")
}

func TestQBPreferencePayloadConvertsWhatQBittorrentStoresDifferently(t *testing.T) {
	got, err := qbPreferencePayload(&downloadsv1alpha1.QBittorrentPreferences{
		TempPath:                      "/downloads/incomplete/",
		DlLimit:                       new(int32(10240)),
		AltUpLimit:                    new(int32(0)),
		SchedulerDays:                 "monday",
		ExcludedFileNames:             []string{"*.lnk", "*.exe"},
		NetworkInterface:              new(""),
		MaxInactiveSeedingTimeEnabled: new(false),
		MaxInactiveSeedingTime:        new(int32(30)),
	}, nil)
	require.NoError(t, err)
	assert.Equal(t, map[string]any{
		"temp_path":                         "/downloads/incomplete",
		"dl_limit":                          int64(10485760),
		"alt_up_limit":                      int64(0),
		"scheduler_days":                    3,
		"excluded_file_names":               "*.lnk\n*.exe",
		"current_network_interface":         "",
		"max_inactive_seeding_time_enabled": false,
	}, got)
}

func TestQBPreferencePayloadClearsWhatIsSetEmpty(t *testing.T) {
	var prefs downloadsv1alpha1.QBittorrentPreferences
	require.NoError(t, json.Unmarshal([]byte(`{"webUiReverseProxiesList": [], "excludedFileNames": [], "rssSmartEpisodeFilters": [],
		"bannedIps": [], "addTrackers": [], "addTrackersUrl": "", "bypassAuthSubnetWhitelist": "", "proxyIp": "", "ipFilterPath": "",
		"autorunProgram": "", "autorunOnTorrentAddedProgram": ""}`), &prefs))
	got, err := qbPreferencePayload(&prefs, nil)
	require.NoError(t, err)
	assert.Equal(t, map[string]any{
		"web_ui_reverse_proxies_list": "", "excluded_file_names": "", "rss_smart_episode_filters": "",
		"banned_IPs": "", "add_trackers": "", "add_trackers_url": "", "bypass_auth_subnet_whitelist": "", "proxy_ip": "", "ip_filter_path": "",
		"autorun_program": "", "autorun_on_torrent_added_program": "",
	}, got)
}

// Admission refuses it, because qBittorrent would then refuse every host name.
func TestQBPreferencePayloadLeavesAnEmptyDomainListOut(t *testing.T) {
	got, err := qbPreferencePayload(&downloadsv1alpha1.QBittorrentPreferences{WebUIDomainList: []string{}}, nil)
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestQBPreferencePayloadOmitsUnsetFields(t *testing.T) {
	got, err := qbPreferencePayload(&downloadsv1alpha1.QBittorrentPreferences{MaxRatioAction: "removeWithContent"}, nil)
	require.NoError(t, err, "qbPreferencePayload")
	assert.Equal(t, map[string]any{"max_ratio_act": 3}, got, "expected only max_ratio_act=3")
}

func TestQBObserveReadsWithoutChangingPreferencesOrCategories(t *testing.T) {
	for _, tt := range []struct {
		name, path, failure, reason string
		drifted                     metav1.ConditionStatus
	}{
		{"matching", "/existing", "", "Observed", metav1.ConditionFalse},
		{"empty spec", "", "", "Observed", metav1.ConditionFalse},
		{"empty preferences", "", "", "Observed", metav1.ConditionFalse},
		{"invalid ratio action", "", "", "InvalidConfig", ""},
		{"drift", "/new", "", "Observed", metav1.ConditionTrue},
		{"preferences unavailable", "/existing", "/api/v2/app/preferences", "SyncFailed", ""},
		{"categories unavailable", "/existing", "/api/v2/torrents/categories", "SyncFailed", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var requests []string
			var mu sync.Mutex
			srv := testnet.Serve(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				requests = append(requests, r.Method+" "+r.URL.Path)
				mu.Unlock()
				if r.URL.Path == tt.failure {
					w.WriteHeader(500)
					return
				}
				switch r.URL.Path {
				case "/api/v2/auth/login":
					http.SetCookie(w, &http.Cookie{Name: "SID", Value: "session", Path: "/"})
					_, _ = w.Write([]byte("Ok."))
				case "/api/v2/app/version":
					_, _ = w.Write([]byte("v5"))
				case "/api/v2/app/preferences":
					_, _ = w.Write([]byte(`{"save_path":"/existing","unmanaged":true}`))
				case "/api/v2/torrents/categories":
					_, _ = w.Write([]byte(`{"tv":{"savePath":"/existing"}}`))
				default:
					assert.Failf(t, "unexpected request", "%s %s", r.Method, r.URL.Path)
					w.WriteHeader(500)
				}
			}))
			scheme := runtime.NewScheme()
			require.NoError(t, downloadsv1alpha1.AddToScheme(scheme))
			require.NoError(t, corev1.AddToScheme(scheme))
			policy := "Observe"
			cfg := &downloadsv1alpha1.QBittorrent{Name: "qbit", Namespace: "media"}
			cfg.Spec.Connection = downloadsv1alpha1.QBittorrentConnection{URL: srv.URL,
				UsernameSecretRef: commonv1alpha1.SecretKeyRef{Name: "creds", Key: "user"}, PasswordSecretRef: commonv1alpha1.SecretKeyRef{Name: "creds", Key: "password"}}
			cfg.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{DriftPolicy: policy}
			cfg.Spec.Preferences = &downloadsv1alpha1.QBittorrentPreferences{SavePath: tt.path}
			cfg.Spec.Categories = []downloadsv1alpha1.QBittorrentCategory{{Name: "tv", SavePath: new(tt.path)}}
			switch tt.name {
			case "empty spec":
				cfg.Spec.Preferences = nil
				cfg.Spec.Categories = nil
			case "empty preferences":
				cfg.Spec.Preferences = &downloadsv1alpha1.QBittorrentPreferences{}
				cfg.Spec.Categories = nil
			case "invalid ratio action":
				cfg.Spec.Preferences.MaxRatioAction = "invalid"
			}
			if tt.name == "drift" {
				cfg.Spec.Categories = append(cfg.Spec.Categories, downloadsv1alpha1.QBittorrentCategory{Name: "missing"})
			}
			secret := &corev1.Secret{Name: "creds", Namespace: "media", Data: map[string][]byte{"user": []byte("user"), "password": []byte("password")}}
			c := fake.NewClientBuilder().WithScheme(scheme).WithStatusSubresource(cfg).WithObjects(cfg, secret).Build()
			rec := &QBittorrentReconciler{Client: c}
			key := types.NamespacedName{Name: cfg.Name, Namespace: cfg.Namespace}
			_, err := rec.Reconcile(context.Background(), ctrl.Request{NamespacedName: key})
			require.NoError(t, err)
			require.NoError(t, c.Get(context.Background(), key, cfg))
			mu.Lock()
			defer mu.Unlock()
			for _, req := range requests {
				assert.False(t, strings.HasPrefix(req, "POST ") && req != "POST /api/v2/auth/login", "observe wrote: %s", req)
			}
			assertObserved(t, cfg.Status.Conditions, tt.reason, tt.drifted)
		})
	}
}

// Enforcement used to call setPreferences and editCategory on every pass. It
// must write only what differs, comparing paths the way qBittorrent stores them.
func TestQBEnforceWritesOnlyWhatDiffers(t *testing.T) {
	for _, tt := range []struct {
		name, path string
		writes     []string
	}{
		{"matching, trailing slash declared", "/existing/", nil},
		{"drift", "/new", []string{"POST /api/v2/app/setPreferences", "POST /api/v2/torrents/editCategory"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var writes []string
			var mu sync.Mutex
			srv := testnet.Serve(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/api/v2/auth/login":
					http.SetCookie(w, &http.Cookie{Name: "SID", Value: "session", Path: "/"})
					_, _ = w.Write([]byte("Ok."))
				case "/api/v2/app/version":
					_, _ = w.Write([]byte("v5"))
				case "/api/v2/app/preferences":
					_, _ = w.Write([]byte(`{"save_path":"/existing","unmanaged":true}`))
				case "/api/v2/torrents/categories":
					_, _ = w.Write([]byte(`{"tv":{"name":"tv","savePath":"/existing"}}`))
				default:
					mu.Lock()
					writes = append(writes, r.Method+" "+r.URL.Path)
					mu.Unlock()
				}
			}))

			scheme := runtime.NewScheme()
			require.NoError(t, downloadsv1alpha1.AddToScheme(scheme))
			require.NoError(t, corev1.AddToScheme(scheme))
			cfg := &downloadsv1alpha1.QBittorrent{Name: "qbit", Namespace: "media"}
			cfg.Spec.Connection = downloadsv1alpha1.QBittorrentConnection{URL: srv.URL,
				UsernameSecretRef: commonv1alpha1.SecretKeyRef{Name: "creds", Key: "user"},
				PasswordSecretRef: commonv1alpha1.SecretKeyRef{Name: "creds", Key: "password"}}
			cfg.Spec.Preferences = &downloadsv1alpha1.QBittorrentPreferences{SavePath: tt.path}
			cfg.Spec.Categories = []downloadsv1alpha1.QBittorrentCategory{{Name: "tv", SavePath: new(tt.path)}}
			secret := &corev1.Secret{Name: "creds", Namespace: "media",
				Data: map[string][]byte{"user": []byte("admin"), "password": []byte("pw")}}
			c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(cfg, secret).
				WithStatusSubresource(&downloadsv1alpha1.QBittorrent{}).Build()
			r := &QBittorrentReconciler{Client: c}
			req := ctrl.Request{Name: "qbit", Namespace: "media"}
			_, err := r.Reconcile(context.Background(), req)
			require.NoError(t, err)
			assert.Equal(t, tt.writes, writes)
		})
	}
}

type fakeQB struct {
	mu         sync.Mutex
	categories map[string]any
	removed    []string
	writes     []string
}

func (f *fakeQB) serve(t *testing.T) string {
	t.Helper()
	srv := testnet.Serve(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		switch r.URL.Path {
		case "/api/v2/auth/login":
			http.SetCookie(w, &http.Cookie{Name: "SID", Value: "session", Path: "/"})
			_, _ = w.Write([]byte("Ok."))
		case "/api/v2/app/version":
			_, _ = w.Write([]byte("v5"))
		case "/api/v2/torrents/categories":
			_ = json.NewEncoder(w).Encode(f.categories)
		case "/api/v2/torrents/removeCategories":
			require.NoError(t, r.ParseForm())
			f.removed = append(f.removed, r.Form.Get("categories"))
			delete(f.categories, r.Form.Get("categories"))
		default:
			f.writes = append(f.writes, r.Method+" "+r.URL.Path)
		}
	}))
	return srv.URL
}

func qbConfig(url string, categories ...string) *downloadsv1alpha1.QBittorrent {
	cfg := &downloadsv1alpha1.QBittorrent{Name: "qbit", Namespace: "media"}
	cfg.Spec.Connection = downloadsv1alpha1.QBittorrentConnection{URL: url,
		UsernameSecretRef: commonv1alpha1.SecretKeyRef{Name: "creds", Key: "user"},
		PasswordSecretRef: commonv1alpha1.SecretKeyRef{Name: "creds", Key: "password"}}
	for _, name := range categories {
		cfg.Spec.Categories = append(cfg.Spec.Categories, downloadsv1alpha1.QBittorrentCategory{Name: name, SavePath: new("/downloads/" + name)})
	}
	return cfg
}

func runQB(t *testing.T, cfg *downloadsv1alpha1.QBittorrent) *downloadsv1alpha1.QBittorrent {
	t.Helper()
	scheme := runtime.NewScheme()
	require.NoError(t, downloadsv1alpha1.AddToScheme(scheme))
	require.NoError(t, corev1.AddToScheme(scheme))
	secret := &corev1.Secret{Name: "creds", Namespace: "media",
		Data: map[string][]byte{"user": []byte("admin"), "password": []byte("pw")}}
	c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(cfg, secret).
		WithStatusSubresource(&downloadsv1alpha1.QBittorrent{}).Build()
	r := &QBittorrentReconciler{Client: c, Recorder: events.NewFakeRecorder(20)}
	key := types.NamespacedName{Name: "qbit", Namespace: "media"}
	_, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: key})
	require.NoError(t, err)
	var got downloadsv1alpha1.QBittorrent
	if err := c.Get(context.Background(), key, &got); err != nil {
		return nil
	}
	return &got
}

func qbCategories(names ...string) map[string]any {
	out := map[string]any{}
	for _, n := range names {
		out[n] = map[string]any{"name": n, "savePath": "/downloads/" + n}
	}
	return out
}

func TestQBPrunesOnlyCategoriesItCreated(t *testing.T) {
	app := &fakeQB{categories: qbCategories("tv", "old", "hand-made")}
	cfg := qbConfig(app.serve(t), "tv")
	cfg.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{Prune: new(true)}
	cfg.Status.SetManagedResources(map[string][]string{"categories": {"tv", "old"}})

	got := runQB(t, cfg)

	assert.Equal(t, []string{"old"}, app.removed)
	assert.Equal(t, []string{"tv"}, got.Status.GetManagedResources()["categories"])
}

func TestQBRecordsTheCategoriesItCreates(t *testing.T) {
	app := &fakeQB{categories: qbCategories("adopted")}

	got := runQB(t, qbConfig(app.serve(t), "adopted", "created"))

	assert.Equal(t, []string{"POST /api/v2/torrents/createCategory"}, app.writes)
	assert.Equal(t, []string{"created"}, got.Status.GetManagedResources()["categories"])
}

func TestQBLeavesAnUndeclaredCategorySavePathAlone(t *testing.T) {
	app := &fakeQB{categories: qbCategories("tv")}
	cfg := qbConfig(app.serve(t))
	cfg.Spec.Categories = []downloadsv1alpha1.QBittorrentCategory{{Name: "tv"}}

	runQB(t, cfg)
	assert.Empty(t, app.writes)

	cfg.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{DriftPolicy: "Observe"}
	got := runQB(t, cfg)
	assertObserved(t, got.Status.Conditions, "Observed", metav1.ConditionFalse)
}

func TestQBClearsACategorySavePathSetEmpty(t *testing.T) {
	app := &fakeQB{categories: qbCategories("tv")}
	cfg := qbConfig(app.serve(t))
	require.NoError(t, json.Unmarshal([]byte(`[{"name": "tv", "savePath": ""}]`), &cfg.Spec.Categories))

	runQB(t, cfg)
	assert.Equal(t, []string{"POST /api/v2/torrents/editCategory"}, app.writes)
}

// assertObserved checks Ready's reason and, unless drifted is empty, the
// Drifted condition an observe pass sets.
func assertObserved(t *testing.T, conditions []metav1.Condition, reason string, drifted metav1.ConditionStatus) {
	t.Helper()
	ready := meta.FindStatusCondition(conditions, "Ready")
	require.NotNil(t, ready)
	assert.Equal(t, reason, ready.Reason, ready.Message)
	if drifted == "" {
		return
	}
	got := meta.FindStatusCondition(conditions, "Drifted")
	require.NotNil(t, got, "no Drifted condition")
	assert.Equal(t, drifted, got.Status, got.Message)
}

func TestQBObserveReportsACategoryPruneWouldDelete(t *testing.T) {
	app := &fakeQB{categories: qbCategories("tv", "old")}
	cfg := qbConfig(app.serve(t), "tv")
	observe := "Observe"
	cfg.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{Prune: new(true), DriftPolicy: observe}
	cfg.Status.SetManagedResources(map[string][]string{"categories": {"old"}})

	got := runQB(t, cfg)

	assert.Empty(t, app.removed)
	drifted := meta.FindStatusCondition(got.Status.Conditions, "Drifted")
	require.NotNil(t, drifted)
	assert.Equal(t, "DriftDetected", drifted.Reason)
	assert.Equal(t, "differs: categories(old)", drifted.Message)
}

func TestQBDeletionPolicyRemovesWhatItCreated(t *testing.T) {
	app := &fakeQB{categories: qbCategories("tv", "hand-made")}
	cfg := qbConfig(app.serve(t), "tv")
	policy := reconciler.DeletionPolicyDelete
	cfg.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{DeletionPolicy: policy}
	cfg.Status.SetManagedResources(map[string][]string{"categories": {"tv"}})
	now := metav1.NewTime(time.Now())
	cfg.DeletionTimestamp = &now
	cfg.Finalizers = []string{reconciler.Finalizer}

	runQB(t, cfg)

	assert.Equal(t, []string{"tv"}, app.removed)
}

// qBittorrent stores a disabled limit as -1 and ignores a limit sent with it.
func TestQBDisabledLimitIsNotCompared(t *testing.T) {
	payload, err := qbPreferencePayload(&downloadsv1alpha1.QBittorrentPreferences{
		MaxRatioEnabled: new(false), MaxRatio: new(commonv1alpha1.Decimal("2.0")),
		MaxSeedingTimeEnabled: new(false), MaxSeedingTime: new(int32(1440)),
	}, nil)
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"max_ratio_enabled": false, "max_seeding_time_enabled": false}, payload)

	enabled, err := qbPreferencePayload(&downloadsv1alpha1.QBittorrentPreferences{MaxRatioEnabled: new(true), MaxRatio: new(commonv1alpha1.Decimal("2.0"))}, nil)
	require.NoError(t, err)
	assert.Equal(t, 2.0, enabled["max_ratio"])
}

func TestCompleteLimitPairsSendsBothHalves(t *testing.T) {
	tests := []struct {
		name    string
		payload map[string]any
		current map[string]any
		want    map[string]any
		err     string
	}{
		{
			name:    "a switch turned on carries the stored limit",
			payload: map[string]any{"max_ratio_enabled": true},
			current: map[string]any{"max_ratio_enabled": false, "max_ratio": 2.5},
			want:    map[string]any{"max_ratio_enabled": true, "max_ratio": 2.5},
		},
		{
			name:    "a switch turned on with no limit anywhere is refused rather than sent as 0",
			payload: map[string]any{"max_seeding_time_enabled": true},
			current: map[string]any{"max_seeding_time_enabled": false, "max_seeding_time": -1.0},
			err:     "maxSeedingTimeEnabled is true, but the limit isn't set",
		},
		{
			name:    "a limit carries the switch qBittorrent has on",
			payload: map[string]any{"max_ratio": 1.5},
			current: map[string]any{"max_ratio_enabled": true, "max_ratio": 2.0},
			want:    map[string]any{"max_ratio_enabled": true, "max_ratio": 1.5},
		},
		{
			name:    "a limit whose switch is off in qBittorrent isn't applied",
			payload: map[string]any{"max_inactive_seeding_time": 60},
			current: map[string]any{"max_inactive_seeding_time_enabled": false, "max_inactive_seeding_time": -1.0},
			want:    map[string]any{},
		},
		{
			name:    "both halves declared are left alone",
			payload: map[string]any{"max_ratio_enabled": true, "max_ratio": 1.0},
			current: map[string]any{"max_ratio_enabled": false, "max_ratio": -1.0},
			want:    map[string]any{"max_ratio_enabled": true, "max_ratio": 1.0},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := completeLimitPairs(tt.payload, tt.current)
			if tt.err != "" {
				assert.ErrorContains(t, err, tt.err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, tt.payload)
		})
	}
}
