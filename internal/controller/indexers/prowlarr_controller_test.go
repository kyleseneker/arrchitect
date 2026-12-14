package indexers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	downloadsv1alpha1 "github.com/kyleseneker/arrchitect/api/downloads/v1alpha1"
	indexersv1alpha1 "github.com/kyleseneker/arrchitect/api/indexers/v1alpha1"
	pvrv1alpha1 "github.com/kyleseneker/arrchitect/api/pvr/v1alpha1"
	"github.com/kyleseneker/arrchitect/internal/controller/reconciler"
	"github.com/kyleseneker/arrchitect/internal/failure"
	"github.com/kyleseneker/arrchitect/internal/testnet"
)

// fakeProwlarr records request bodies so payload shaping — notably tag label to
// ID resolution — can be asserted on, not just the fact that a call happened.
type fakeProwlarr struct {
	mu       sync.Mutex
	requests []string
	bodies   map[string][]map[string]any
	existing map[string][]map[string]any
}

func (f *fakeProwlarr) postsTo(path string) []map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.bodies["POST "+path]
}

func (f *fakeProwlarr) sawPrefix(method, prefix string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, r := range f.requests {
		if strings.HasPrefix(r, method+" "+prefix) {
			return true
		}
	}
	return false
}

func (f *fakeProwlarr) serve(t *testing.T) string {
	t.Helper()
	if f.bodies == nil {
		f.bodies = map[string][]map[string]any{}
	}
	if f.existing == nil {
		f.existing = map[string][]map[string]any{}
	}
	srv := testnet.Serve(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Method + " " + r.URL.Path
		w.Header().Set("Content-Type", "application/json")

		switch r.Method {
		case http.MethodGet:
			f.mu.Lock()
			f.requests = append(f.requests, key)
			list := f.existing[strings.TrimPrefix(r.URL.Path, "/api/v1/")]
			f.mu.Unlock()
			if r.URL.Path == "/api/v1/system/status" {
				_ = json.NewEncoder(w).Encode(map[string]any{"version": "1.0.0"})
				return
			}
			if list == nil {
				list = []map[string]any{}
			}
			_ = json.NewEncoder(w).Encode(list)
		case http.MethodPost, http.MethodPut:
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body == nil {
				body = map[string]any{}
			}
			f.mu.Lock()
			f.requests = append(f.requests, key)
			f.bodies[key] = append(f.bodies[key], body)
			// A created tag becomes visible to the follow-up ID lookup.
			switch r.URL.Path {
			case "/api/v1/tag":
				body["id"] = float64(5)
				f.existing["tag"] = append(f.existing["tag"], body)
			case "/api/v1/appprofile":
				body["id"] = float64(42)
				f.existing["appprofile"] = append(f.existing["appprofile"], body)
			default:
				body["id"] = float64(99)
			}
			f.mu.Unlock()
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(body)
		case http.MethodDelete:
			f.mu.Lock()
			f.requests = append(f.requests, key)
			f.mu.Unlock()
			w.WriteHeader(http.StatusOK)
		}
	}))
	return srv.URL
}

func prowlarrSecret() *corev1.Secret {
	return &corev1.Secret{
		Name: "prowlarr-credentials", Namespace: "media",
		Data: map[string][]byte{"api-key": []byte("test-key")},
	}
}

func runProwlarr(t *testing.T, cfg *indexersv1alpha1.Prowlarr, objs ...client.Object) client.Client {
	t.Helper()
	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme), "adding client-go scheme")
	require.NoError(t, indexersv1alpha1.AddToScheme(scheme), "adding indexers scheme")
	require.NoError(t, pvrv1alpha1.AddToScheme(scheme), "adding pvr scheme")
	require.NoError(t, downloadsv1alpha1.AddToScheme(scheme), "adding downloads scheme")
	b := fake.NewClientBuilder().WithScheme(scheme).
		WithStatusSubresource(&indexersv1alpha1.Prowlarr{}).WithObjects(cfg)
	for _, o := range objs {
		b = b.WithObjects(o)
	}
	c := b.Build()
	r := &ProwlarrReconciler{Client: c, Recorder: events.NewFakeRecorder(50)}
	_, err := r.Reconcile(context.Background(), ctrl.Request{
		Name: "prowlarr", Namespace: "media",
	})
	require.NoError(t, err, "reconcile")
	return c
}

func prowlarrConfig(url string) *indexersv1alpha1.Prowlarr {
	return &indexersv1alpha1.Prowlarr{
		Name: "prowlarr", Namespace: "media",
		Spec: indexersv1alpha1.ProwlarrSpec{
			Connection: commonv1alpha1.AppConnection{
				URL:             url,
				APIKeySecretRef: commonv1alpha1.SecretKeyRef{Name: "prowlarr-credentials", Key: "api-key"},
			},
		},
	}
}

// Prowlarr takes tags as labels in the CR but its API wants IDs. The operator
// writes tags first, then resolves the labels it just created. Getting this
// wrong silently drops the association rather than erroring.
func TestProwlarrResolvesTagLabelsToIDs(t *testing.T) {
	app := &fakeProwlarr{}
	url := app.serve(t)

	cfg := prowlarrConfig(url)
	cfg.Spec.Tags = []commonv1alpha1.Tag{{Label: "flare"}}
	cfg.Spec.Indexers = []indexersv1alpha1.ProwlarrIndexer{{
		Name: "nzbgeek", Implementation: "Newznab", ConfigContract: "NewznabSettings",
		TagLabels: []string{"flare"},
	}}
	runProwlarr(t, cfg, prowlarrSecret())

	posts := app.postsTo("/api/v1/indexer")
	require.NotEmpty(t, posts, "indexer was never created")
	tags, _ := posts[0]["tags"].([]any)
	assert.Equal(t, []any{float64(5)}, tags, "indexer tags should be [5] resolved from label %q", "flare")
}

func TestProwlarrCreatesDeclaredIndexer(t *testing.T) {
	app := &fakeProwlarr{}
	url := app.serve(t)

	cfg := prowlarrConfig(url)
	cfg.Spec.Indexers = []indexersv1alpha1.ProwlarrIndexer{{
		Name: "nzbgeek", Implementation: "Newznab", ConfigContract: "NewznabSettings",
	}}
	c := runProwlarr(t, cfg, prowlarrSecret())

	assert.NotEmpty(t, app.postsTo("/api/v1/indexer"), "indexer was never created")
	var got indexersv1alpha1.Prowlarr
	require.NoError(t, c.Get(context.Background(), types.NamespacedName{Name: "prowlarr", Namespace: "media"}, &got),
		"fetching config")
	assert.NotEmpty(t, got.Status.GetManagedResources()["indexers"],
		"indexer not recorded as managed: %+v", got.Status.GetManagedResources())
}

func TestProwlarrPruneLeavesUnmanagedIndexerAlone(t *testing.T) {
	app := &fakeProwlarr{existing: map[string][]map[string]any{
		"indexer": {{"id": float64(7), "name": "hand-made"}},
	}}
	url := app.serve(t)

	yes := true
	cfg := prowlarrConfig(url)
	cfg.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{Prune: &yes}
	cfg.Spec.Indexers = []indexersv1alpha1.ProwlarrIndexer{{
		Name: "nzbgeek", Implementation: "Newznab", ConfigContract: "NewznabSettings",
	}}
	runProwlarr(t, cfg, prowlarrSecret())

	require.NotEmpty(t, app.postsTo("/api/v1/indexer"), "reconcile never reached the app, so the DELETE check is meaningless")
	assert.False(t, app.sawPrefix("DELETE", "/api/v1/indexer"), "prune deleted an indexer the operator never created")
}

func TestProwlarrMissingSecretDoesNotContactApp(t *testing.T) {
	app := &fakeProwlarr{}
	url := app.serve(t)

	runProwlarr(t, prowlarrConfig(url)) // no Secret

	assert.False(t, app.sawPrefix("GET", "/api/v1/"), "contacted the app despite failing to resolve its API key")
}

func TestProwlarrDeletePolicyCleansTrackedResources(t *testing.T) {
	app := &fakeProwlarr{existing: map[string][]map[string]any{"indexer": {{"id": float64(7), "name": "owned"}, {"id": float64(8), "name": "manual"}}}}
	cfg := prowlarrConfig(app.serve(t))
	policy := "Delete"
	cfg.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{DeletionPolicy: policy}
	cfg.Status.SetManagedResources(map[string][]string{"indexers": {"owned"}})
	cfg.Finalizers = []string{reconciler.Finalizer}
	now := metav1.Now()
	cfg.DeletionTimestamp = &now
	c := runProwlarr(t, cfg, prowlarrSecret())
	assert.True(t, app.sawPrefix("DELETE", "/api/v1/indexer/7"), "owned indexer was not deleted")
	assert.False(t, app.sawPrefix("DELETE", "/api/v1/indexer/8"), "manual indexer was deleted")
	err := c.Get(context.Background(), client.ObjectKeyFromObject(cfg), &indexersv1alpha1.Prowlarr{})
	assert.True(t, apierrors.IsNotFound(err), "finalizer not released: %v", err)
}

func TestProwlarrProfileCreatedBeforeIndexer(t *testing.T) {
	app := &fakeProwlarr{}
	cfg := prowlarrConfig(app.serve(t))
	enabled := true
	cfg.Spec.AppProfiles = []indexersv1alpha1.ProwlarrAppProfile{{Name: "Search", EnableRSS: &enabled}}
	cfg.Spec.Indexers = []indexersv1alpha1.ProwlarrIndexer{{Name: "indexer", AppProfileName: "Search"}}
	c := runProwlarr(t, cfg, prowlarrSecret())
	posts := app.postsTo("/api/v1/indexer")
	require.Len(t, app.postsTo("/api/v1/appprofile"), 1)
	require.Len(t, posts, 1)
	require.Equal(t, float64(42), posts[0]["appProfileId"])
	var got indexersv1alpha1.Prowlarr
	require.NoError(t, c.Get(context.Background(), types.NamespacedName{Name: "prowlarr", Namespace: "media"}, &got))
	require.Equal(t, []string{"Search"}, got.Status.GetManagedResources()["appProfiles"])
}

func TestProwlarrProfileReferenceFailuresPreserveOwnership(t *testing.T) {
	for _, tc := range []struct {
		name     string
		profiles []map[string]any
	}{
		{name: "missing"},
		{name: "ambiguous", profiles: []map[string]any{{"name": "Search", "id": 10}, {"name": "Search", "id": 11}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := &fakeProwlarr{existing: map[string][]map[string]any{"appprofile": tc.profiles}}
			cfg := prowlarrConfig(app.serve(t))
			cfg.Spec.Tags = []commonv1alpha1.Tag{{Label: "new"}}
			cfg.Spec.Indexers = []indexersv1alpha1.ProwlarrIndexer{{Name: "indexer", AppProfileName: "Search"}}
			c := runProwlarr(t, cfg, prowlarrSecret())
			require.Empty(t, app.postsTo("/api/v1/indexer"))
			var got indexersv1alpha1.Prowlarr
			require.NoError(t, c.Get(context.Background(), types.NamespacedName{Name: "prowlarr", Namespace: "media"}, &got))
			require.Equal(t, []string{"new"}, got.Status.GetManagedResources()["tags"])
			for _, condition := range got.Status.Conditions {
				if condition.Type == "Ready" {
					require.Equal(t, metav1.ConditionFalse, condition.Status)
				}
			}
		})
	}
}

func TestProwlarrMissingTagNeverBecomesEmptyAssociation(t *testing.T) {
	app := &fakeProwlarr{}
	cfg := prowlarrConfig(app.serve(t))
	cfg.Spec.Indexers = []indexersv1alpha1.ProwlarrIndexer{{Name: "indexer", TagLabels: []string{"missing"}}}
	runProwlarr(t, cfg, prowlarrSecret())
	require.Empty(t, app.postsTo("/api/v1/indexer"))
}

// A credential from a Secret must reach the app on download clients and
// notifications too, not only on indexers: these used to be sent empty.
func TestProwlarrResolvesDownloadClientAndNotificationSecrets(t *testing.T) {
	app := &fakeProwlarr{}
	url := app.serve(t)

	ref := &commonv1alpha1.ValueSource{SecretKeyRef: commonv1alpha1.SecretKeyRef{Name: "prowlarr-credentials", Key: "qbit-password"}}
	cfg := prowlarrConfig(url)
	cfg.Spec.DownloadClients = []indexersv1alpha1.ProwlarrDownloadClient{{
		Name: "qBittorrent", Implementation: "QBittorrent", Protocol: "torrent", Host: "qbittorrent", Port: 8080,
		PasswordSecretRef: &ref.SecretKeyRef,
	}}
	cfg.Spec.Notifications = []commonv1alpha1.Notification{{
		Name: "hook", Implementation: "Webhook",
		Fields: []commonv1alpha1.ConfigField{{Name: "password", ValueFrom: *ref}},
	}}
	secret := prowlarrSecret()
	secret.Data["qbit-password"] = []byte("s3cret")
	runProwlarr(t, cfg, secret)

	for _, path := range []string{"/api/v1/downloadclient", "/api/v1/notification"} {
		posts := app.postsTo(path)
		require.Len(t, posts, 1, path)
		raw, _ := json.Marshal(posts[0]["fields"])
		require.Contains(t, string(raw), `"s3cret"`, "%s was sent without its Secret value", path)
	}
}

// A connection setting left in fields is ignored, so a Secret it names that's
// gone doesn't hold back the download clients.
func TestProwlarrIgnoresAConnectionSettingLeftInFields(t *testing.T) {
	app := &fakeProwlarr{}
	cfg := prowlarrConfig(app.serve(t))
	cfg.Spec.DownloadClients = []indexersv1alpha1.ProwlarrDownloadClient{{
		Name: "qBittorrent", Implementation: "QBittorrent", Protocol: "torrent", Host: "qbittorrent", Port: 8080,
		Fields: []commonv1alpha1.ConfigField{{Name: "host", ValueFrom: commonv1alpha1.ValueSource{
			SecretKeyRef: commonv1alpha1.SecretKeyRef{Name: "missing", Key: "host"},
		}}},
	}}
	runProwlarr(t, cfg, prowlarrSecret())

	posts := app.postsTo("/api/v1/downloadclient")
	require.Len(t, posts, 1)
	raw, _ := json.Marshal(posts[0]["fields"])
	assert.Contains(t, string(raw), `{"name":"host","value":"qbittorrent"}`)
}

// A Secret only one kind uses holds back that kind, not the rest of Prowlarr.
func TestProwlarrMissingItemSecretSkipsOnlyItsKind(t *testing.T) {
	app := &fakeProwlarr{}
	url := app.serve(t)

	cfg := prowlarrConfig(url)
	cfg.Spec.Indexers = []indexersv1alpha1.ProwlarrIndexer{{
		Name: "nzbgeek", Implementation: "Newznab", ConfigContract: "NewznabSettings",
	}}
	cfg.Spec.DownloadClients = []indexersv1alpha1.ProwlarrDownloadClient{{
		Name: "qBittorrent", Implementation: "QBittorrent", Protocol: "torrent", Host: "qbittorrent", Port: 8080,
		Fields: []commonv1alpha1.ConfigField{{Name: "initialState", ValueFrom: commonv1alpha1.ValueSource{SecretKeyRef: commonv1alpha1.SecretKeyRef{Name: "missing", Key: "state"}}}},
	}}
	c := runProwlarr(t, cfg, prowlarrSecret())

	assert.NotEmpty(t, app.postsTo("/api/v1/indexer"), "the indexer was held back too")
	assert.Empty(t, app.postsTo("/api/v1/downloadclient"), "a download client was written without its password")
	var got indexersv1alpha1.Prowlarr
	require.NoError(t, c.Get(context.Background(), types.NamespacedName{Name: "prowlarr", Namespace: "media"}, &got))
	ready := meta.FindStatusCondition(got.Status.Conditions, "Ready")
	require.NotNil(t, ready)
	assert.Equal(t, metav1.ConditionFalse, ready.Status)
	assert.Equal(t, "SecretNotFound", ready.Reason, "the one failure was a missing Secret")
	assert.Contains(t, ready.Message, `downloadClients: download client qBittorrent field "initialState": secret "missing" not found`)
}

func TestProwlarrDownloadClientAppRefUsesTheReferencedConnection(t *testing.T) {
	app := &fakeProwlarr{}
	url := app.serve(t)

	cfg := prowlarrConfig(url)
	cfg.Spec.DownloadClients = []indexersv1alpha1.ProwlarrDownloadClient{{
		Name: "qBittorrent", AppRef: &commonv1alpha1.AppRef{Kind: "QBittorrent", Name: "qbittorrent"}, Category: "prowlarr",
	}}
	qbit := &downloadsv1alpha1.QBittorrent{Name: "qbittorrent", Namespace: "media", Spec: downloadsv1alpha1.QBittorrentSpec{
		Connection: downloadsv1alpha1.QBittorrentConnection{
			URL:               "http://qbittorrent.media.svc:8080",
			UsernameSecretRef: commonv1alpha1.SecretKeyRef{Name: "prowlarr-credentials", Key: "qbit-username"},
			PasswordSecretRef: commonv1alpha1.SecretKeyRef{Name: "prowlarr-credentials", Key: "qbit-password"},
		},
	}}
	secret := prowlarrSecret()
	secret.Data["qbit-username"] = []byte("admin")
	secret.Data["qbit-password"] = []byte("s3cret")
	runProwlarr(t, cfg, secret, qbit)

	posts := app.postsTo("/api/v1/downloadclient")
	require.Len(t, posts, 1)
	assert.Equal(t, "QBittorrent", posts[0]["implementation"])
	assert.Equal(t, "torrent", posts[0]["protocol"])
	fields := map[string]any{}
	for _, f := range posts[0]["fields"].([]any) {
		m := f.(map[string]any)
		fields[m["name"].(string)] = m["value"]
	}
	assert.Equal(t, map[string]any{
		"host": "qbittorrent.media.svc", "port": float64(8080), "useSsl": false, "urlBase": "",
		"category": "prowlarr", "username": "admin", "password": "s3cret",
	}, fields)
}

// Admission requires a host without appRef, but a resource stored when the host
// went in fields comes back without one.
func TestProwlarrLeavesADownloadClientWithoutAHostAlone(t *testing.T) {
	app := &fakeProwlarr{}
	url := app.serve(t)

	cfg := prowlarrConfig(url)
	cfg.Spec.Indexers = []indexersv1alpha1.ProwlarrIndexer{{Name: "nzbgeek", Implementation: "Newznab"}}
	cfg.Spec.DownloadClients = []indexersv1alpha1.ProwlarrDownloadClient{{
		Name: "qBittorrent", Implementation: "QBittorrent", Protocol: "torrent",
		Fields: []commonv1alpha1.ConfigField{{Name: "host", Value: &commonv1alpha1.FieldValue{Raw: []byte(`"qbittorrent"`)}}},
	}}
	c := runProwlarr(t, cfg, prowlarrSecret())

	assert.NotEmpty(t, app.postsTo("/api/v1/indexer"))
	assert.Empty(t, app.postsTo("/api/v1/downloadclient"))
	var got indexersv1alpha1.Prowlarr
	require.NoError(t, c.Get(context.Background(), types.NamespacedName{Name: "prowlarr", Namespace: "media"}, &got))
	ready := meta.FindStatusCondition(got.Status.Conditions, "Ready")
	require.NotNil(t, ready)
	assert.Equal(t, "InvalidConfig", ready.Reason)
	assert.Contains(t, ready.Message, `download client "qBittorrent": set appRef or host`)
}

func TestProwlarrApplicationAppRefUsesTheReferencedConnection(t *testing.T) {
	app := &fakeProwlarr{}
	url := app.serve(t)

	cfg := prowlarrConfig(url)
	cfg.Spec.Applications = []indexersv1alpha1.ProwlarrApplication{{
		Name: "Sonarr", AppRef: &commonv1alpha1.AppRef{Kind: "Sonarr", Name: "sonarr"},
	}}
	sonarr := &pvrv1alpha1.Sonarr{Name: "sonarr", Namespace: "media", Spec: pvrv1alpha1.SonarrSpec{
		Connection: commonv1alpha1.AppConnection{
			URL:             "http://sonarr.media.svc:8989",
			APIKeySecretRef: commonv1alpha1.SecretKeyRef{Name: "prowlarr-credentials", Key: "sonarr-key"},
		},
	}}
	secret := prowlarrSecret()
	secret.Data["sonarr-key"] = []byte("sonarr-api-key")
	runProwlarr(t, cfg, secret, sonarr)

	posts := app.postsTo("/api/v1/applications")
	require.Len(t, posts, 1)
	assert.Equal(t, "Sonarr", posts[0]["implementation"])
	assert.Equal(t, "SonarrSettings", posts[0]["configContract"])
	fields := map[string]any{}
	for _, f := range posts[0]["fields"].([]any) {
		m := f.(map[string]any)
		fields[m["name"].(string)] = m["value"]
	}
	assert.Equal(t, map[string]any{
		"baseUrl": "http://sonarr.media.svc:8989", "apiKey": "sonarr-api-key", "prowlarrUrl": url,
	}, fields)
}

// A missing reference holds back applications, not the rest of Prowlarr, and
// the status names the reference.
func TestProwlarrMissingAppRefSkipsOnlyApplications(t *testing.T) {
	app := &fakeProwlarr{}
	url := app.serve(t)

	cfg := prowlarrConfig(url)
	cfg.Spec.Indexers = []indexersv1alpha1.ProwlarrIndexer{{Name: "nzbgeek", Implementation: "Newznab"}}
	cfg.Spec.Applications = []indexersv1alpha1.ProwlarrApplication{
		{Name: "Sonarr", Implementation: "Sonarr", BaseURL: "http://sonarr:8989",
			APIKeySecretRef: &commonv1alpha1.SecretKeyRef{Name: "prowlarr-credentials", Key: "api-key"}},
		{Name: "Radarr", AppRef: &commonv1alpha1.AppRef{Kind: "Radarr", Name: "radarr"}},
	}
	cfg.Status.ManagedResources = []commonv1alpha1.ManagedResource{{Type: "applications", Names: []string{"Radarr"}}}
	app.existing = map[string][]map[string]any{"applications": {{"id": float64(7), "name": "Radarr"}}}
	cfg.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{Prune: new(true)}
	c := runProwlarr(t, cfg, prowlarrSecret())

	assert.NotEmpty(t, app.postsTo("/api/v1/indexer"), "the indexer was held back too")
	assert.Empty(t, app.postsTo("/api/v1/applications"), "applications were written without the one whose reference is missing")
	assert.False(t, app.sawPrefix("DELETE", "/api/v1/applications"), "an application was pruned while its reference was missing")
	var got indexersv1alpha1.Prowlarr
	require.NoError(t, c.Get(context.Background(), types.NamespacedName{Name: "prowlarr", Namespace: "media"}, &got))
	ready := meta.FindStatusCondition(got.Status.Conditions, "Ready")
	require.NotNil(t, ready)
	assert.Equal(t, "ReferenceNotFound", ready.Reason)
	assert.Contains(t, ready.Message, `applications: application "Radarr" appRef: Radarr "radarr" not found`)
}

func TestProwlarrApplicationBasicAuthNeedsProwlarr24(t *testing.T) {
	application := indexersv1alpha1.ProwlarrApplication{
		Name: "Radarr", Implementation: "Radarr", BaseURL: "https://radarr.example",
		APIKeySecretRef:       &commonv1alpha1.SecretKeyRef{Name: "prowlarr-credentials", Key: "api-key"},
		AuthUsernameSecretRef: &commonv1alpha1.SecretKeyRef{Name: "prowlarr-credentials", Key: "auth-username"},
		AuthPasswordSecretRef: &commonv1alpha1.SecretKeyRef{Name: "prowlarr-credentials", Key: "auth-password"},
	}
	secret := func() *corev1.Secret {
		s := prowlarrSecret()
		s.Data["auth-username"] = []byte("proxy")
		s.Data["auth-password"] = []byte("hunter2")
		return s
	}
	schema := func(fields ...string) []map[string]any {
		list := make([]any, 0, len(fields))
		for _, f := range fields {
			list = append(list, map[string]any{"name": f})
		}
		return []map[string]any{{"implementation": "Radarr", "fields": list}}
	}

	current := &fakeProwlarr{existing: map[string][]map[string]any{
		"applications/schema": schema("baseUrl", "apiKey", "authUsername", "authPassword"),
	}}
	cfg := prowlarrConfig(current.serve(t))
	cfg.Spec.Applications = []indexersv1alpha1.ProwlarrApplication{application}
	runProwlarr(t, cfg, secret())
	posts := current.postsTo("/api/v1/applications")
	require.Len(t, posts, 1)
	fields := map[string]any{}
	for _, f := range posts[0]["fields"].([]any) {
		m := f.(map[string]any)
		fields[m["name"].(string)] = m["value"]
	}
	assert.Equal(t, "proxy", fields["authUsername"])
	assert.Equal(t, "hunter2", fields["authPassword"])

	older := &fakeProwlarr{existing: map[string][]map[string]any{"applications/schema": schema("baseUrl", "apiKey")}}
	cfg = prowlarrConfig(older.serve(t))
	cfg.Spec.Applications = []indexersv1alpha1.ProwlarrApplication{application}
	c := runProwlarr(t, cfg, secret())
	assert.Empty(t, older.postsTo("/api/v1/applications"))
	var got indexersv1alpha1.Prowlarr
	require.NoError(t, c.Get(context.Background(), types.NamespacedName{Name: "prowlarr", Namespace: "media"}, &got))
	ready := meta.FindStatusCondition(got.Status.Conditions, "Ready")
	require.NotNil(t, ready)
	assert.Contains(t, ready.Message,
		`application "Radarr" authUsernameSecretRef: Radarr applications have no authUsername in this Prowlarr; it needs Prowlarr 2.4.0 or later`)
}

func TestProwlarrClientSaysWhyItCantConnect(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	for _, tc := range []struct {
		name, url string
		secret    bool
		kind      failure.Kind
	}{
		{"missing API key Secret", "http://prowlarr:9696", false, failure.SecretNotFound},
		{"unusable URL", "ftp://prowlarr", true, failure.InvalidConfig},
		{"connects", "http://prowlarr:9696", true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := fake.NewClientBuilder().WithScheme(scheme)
			if tc.secret {
				b = b.WithObjects(prowlarrSecret())
			}
			r := &ProwlarrReconciler{Client: b.Build()}
			_, err := r.connect(context.Background(), prowlarrConfig(tc.url))
			if tc.kind == 0 {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Equal(t, tc.kind, failure.KindOf(err))
		})
	}
}
