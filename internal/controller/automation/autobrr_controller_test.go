package automation

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	automationv1alpha1 "github.com/kyleseneker/arrchitect/api/automation/v1alpha1"
	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	downloadsv1alpha1 "github.com/kyleseneker/arrchitect/api/downloads/v1alpha1"
	pvrv1alpha1 "github.com/kyleseneker/arrchitect/api/pvr/v1alpha1"
	autobrrclient "github.com/kyleseneker/arrchitect/internal/client/autobrr"
	"github.com/kyleseneker/arrchitect/internal/engine"
	"github.com/kyleseneker/arrchitect/internal/failure"
	"github.com/kyleseneker/arrchitect/internal/secrets"
	"github.com/kyleseneker/arrchitect/internal/testnet"
)

const conditionTrue = "True"

type fakeAutobrr struct {
	mu       sync.Mutex
	requests []string
	bodies   map[string]map[string]any
	existing map[string][]map[string]any
	// stores lists what is created, as Autobrr does.
	stores bool
	// forbidden are paths refused as Autobrr 1.91 refuses an API key without
	// their scope.
	forbidden []string
}

func (f *fakeAutobrr) posted(path string) map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.bodies[http.MethodPost+" "+path]
}

func (f *fakeAutobrr) saw(method, path string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Contains(f.requests, method+" "+path)
}

func (f *fakeAutobrr) serve(t *testing.T) string {
	t.Helper()
	if f.existing == nil {
		f.existing = map[string][]map[string]any{}
	}
	srv := testnet.Serve(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.mu.Lock()
		f.requests = append(f.requests, r.Method+" "+r.URL.Path)
		if body != nil {
			if f.bodies == nil {
				f.bodies = map[string]map[string]any{}
			}
			f.bodies[r.Method+" "+r.URL.Path] = body
		}
		path := strings.TrimPrefix(r.URL.Path, "/api/")
		if missing := missingFilterList(r.Method, path, body); missing != "" {
			f.mu.Unlock()
			http.Error(w, "NOT NULL constraint failed: filter."+missing, http.StatusInternalServerError)
			return
		}
		if f.stores && r.Method == http.MethodPost && body != nil {
			body["id"] = float64(len(f.existing[path]) + 1)
			f.existing[path] = append(f.existing[path], body)
		}
		if r.Method == http.MethodPatch && strings.HasPrefix(path, "filters/") {
			f.storeActions(body["actions"])
		}
		list := f.existing[path]
		filter := f.filter(path)
		f.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		switch {
		case slices.Contains(f.forbidden, path):
			http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)
		case strings.HasPrefix(r.URL.Path, "/api/healthz"):
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodGet && filter != nil:
			_ = json.NewEncoder(w).Encode(filter)
		case r.Method == http.MethodGet && isID(r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]):
			// A single resource is listed under its own path, such as indexer/2.
			if len(list) == 1 {
				_ = json.NewEncoder(w).Encode(list[0])
			} else {
				_ = json.NewEncoder(w).Encode(map[string]any{})
			}
		case r.Method == http.MethodGet:
			if list == nil {
				list = []map[string]any{}
			}
			_ = json.NewEncoder(w).Encode(list)
		case r.Method == http.MethodPost && f.stores && body != nil:
			_ = json.NewEncoder(w).Encode(body)
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 1})
		}
	}))
	return srv.URL
}

// missingFilterList names a list Autobrr needs in a whole filter and body lacks.
func missingFilterList(method, path string, body map[string]any) string {
	created := method == http.MethodPost && path == "filters"
	replaced := method == http.MethodPut && strings.HasPrefix(path, "filters/")
	if !created && !replaced {
		return ""
	}
	for _, list := range []string{"resolutions", "codecs", "sources", "containers"} {
		if body[list] == nil {
			return list
		}
	}
	return ""
}

// filter is what Autobrr returns for one filter's path: the filter with its own
// actions. /api/actions lists every filter's, whatever filter_id it is asked for.
func (f *fakeAutobrr) filter(path string) map[string]any {
	id, ok := strings.CutPrefix(path, "filters/")
	if !ok || !isID(id) {
		return nil
	}
	for _, stored := range append(slices.Clone(f.existing[path]), f.existing["filters"]...) {
		if fmt.Sprint(stored["id"]) != id {
			continue
		}
		out := maps.Clone(stored)
		var actions []any
		for _, a := range f.existing["actions"] {
			if a["filter_id"] == stored["id"] {
				action := maps.Clone(a)
				delete(action, "filter_id")
				actions = append(actions, action)
			}
		}
		if actions != nil {
			out["actions"] = actions
		}
		return out
	}
	return nil
}

// storeActions saves the actions sent with a filter over the ones with their ID.
func (f *fakeAutobrr) storeActions(sent any) {
	actions, _ := sent.([]any)
	for _, a := range actions {
		action, _ := a.(map[string]any)
		for _, stored := range f.existing["actions"] {
			if stored["id"] == action["id"] {
				maps.Copy(stored, action)
			}
		}
	}
}

func autobrrSecret() *corev1.Secret {
	return &corev1.Secret{
		Name: "autobrr-credentials", Namespace: "media",
		Data: map[string][]byte{
			"api-key": []byte("test-key"), "hook-url": []byte("http://hook/?token=abc"),
		},
	}
}

func autobrrConfig(url string) *automationv1alpha1.Autobrr {
	return &automationv1alpha1.Autobrr{
		Name: "autobrr", Namespace: "media",
		Spec: automationv1alpha1.AutobrrSpec{
			Connection: commonv1alpha1.AppConnection{
				URL:             url,
				APIKeySecretRef: commonv1alpha1.SecretKeyRef{Name: "autobrr-credentials", Key: "api-key"},
			},
		},
	}
}

func runAutobrr(t *testing.T, cfg *automationv1alpha1.Autobrr, withSecret bool, objs ...client.Object) client.Client {
	t.Helper()
	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme), "adding client-go scheme")
	require.NoError(t, automationv1alpha1.AddToScheme(scheme), "adding automation scheme")
	require.NoError(t, pvrv1alpha1.AddToScheme(scheme), "adding pvr scheme")
	require.NoError(t, downloadsv1alpha1.AddToScheme(scheme), "adding downloads scheme")
	b := fake.NewClientBuilder().WithScheme(scheme).
		WithStatusSubresource(&automationv1alpha1.Autobrr{}).WithObjects(append(objs, cfg)...)
	if withSecret {
		b = b.WithObjects(autobrrSecret())
	}
	c := b.Build()
	r := &AutobrrReconciler{Client: c, Recorder: events.NewFakeRecorder(50)}
	_, err := r.Reconcile(context.Background(), ctrl.Request{
		Name: "autobrr", Namespace: "media",
	})
	require.NoError(t, err, "reconcile")
	return c
}

func autobrrReady(t *testing.T, c client.Client) string {
	t.Helper()
	var cfg automationv1alpha1.Autobrr
	require.NoError(t, c.Get(context.Background(), types.NamespacedName{Name: "autobrr", Namespace: "media"}, &cfg), "fetching config")
	for _, cond := range cfg.Status.Conditions {
		if cond.Type == "Ready" {
			return string(cond.Status)
		}
	}
	return ""
}

func TestAutobrrCreatesDeclaredFilter(t *testing.T) {
	app := &fakeAutobrr{}
	url := app.serve(t)

	cfg := autobrrConfig(url)
	cfg.Spec.Filters = []automationv1alpha1.AutobrrFilter{{Name: "1080p web-dl"}}
	c := runAutobrr(t, cfg, true)

	assert.True(t, app.saw("POST", "/api/filters"), "declared filter was never created")
	assert.Equal(t, conditionTrue, autobrrReady(t, c), "Ready")
}

// Filters are matched by name, so an existing one must not be recreated on
// every reconcile.
func TestAutobrrDoesNotDuplicateExistingFilter(t *testing.T) {
	app := &fakeAutobrr{existing: map[string][]map[string]any{
		"filters": {{"id": float64(4), "name": "1080p web-dl"}},
	}}
	url := app.serve(t)

	cfg := autobrrConfig(url)
	cfg.Spec.Filters = []automationv1alpha1.AutobrrFilter{{Name: "1080p web-dl"}}
	runAutobrr(t, cfg, true)

	require.True(t, app.saw("GET", "/api/filters"), "reconcile never listed filters, so the duplicate check is meaningless")
	assert.False(t, app.saw("POST", "/api/filters"), "created a duplicate of a filter that already existed")
}

func TestAutobrrMissingSecretDoesNotContactApp(t *testing.T) {
	app := &fakeAutobrr{}
	url := app.serve(t)

	c := runAutobrr(t, autobrrConfig(url), false)

	assert.False(t, app.saw("GET", "/api/healthz/liveness"), "contacted the app despite failing to resolve its API key")
	assert.NotEqual(t, conditionTrue, autobrrReady(t, c), "Ready = True despite a missing secret")
}

func observedAutobrr(url string) *automationv1alpha1.Autobrr {
	cfg := autobrrConfig(url)
	cfg.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{DriftPolicy: "Observe"}
	cfg.Spec.Indexers = []automationv1alpha1.AutobrrIndexer{{Name: "torznab-a", Identifier: "torznab"}}
	return cfg
}

func autobrrWrites(f *fakeAutobrr) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for _, r := range f.requests {
		if !strings.HasPrefix(r, http.MethodGet) {
			out = append(out, r)
		}
	}
	return out
}

func TestAutobrrObserveReportsMissingResourcesWithoutWriting(t *testing.T) {
	app := &fakeAutobrr{existing: map[string][]map[string]any{"indexer/schema": autobrrDefinitions}}
	c := runAutobrr(t, observedAutobrr(app.serve(t)), true)

	assert.Empty(t, autobrrWrites(app), "observe mode wrote to Autobrr")
	var cfg automationv1alpha1.Autobrr
	require.NoError(t, c.Get(context.Background(), types.NamespacedName{Name: "autobrr", Namespace: "media"}, &cfg))
	drifted := cfg.Status.Conditions[slices.IndexFunc(cfg.Status.Conditions, func(c metav1.Condition) bool { return c.Type == "Drifted" })]
	assert.Equal(t, "DriftDetected", drifted.Reason)
}

func TestAutobrrObserveTellsADeclaredIndexerFromATypo(t *testing.T) {
	for ref, want := range map[string]string{"torznab-a": "DriftDetected", "typo": "ReferenceNotFound"} {
		app := &fakeAutobrr{existing: map[string][]map[string]any{"indexer/schema": autobrrDefinitions}}
		cfg := observedAutobrr(app.serve(t))
		cfg.Spec.Feeds = []automationv1alpha1.AutobrrFeed{{Name: "Feed", Type: "Torznab", URL: "http://feed", IndexerName: ref}}

		c := runAutobrr(t, cfg, true)

		var got automationv1alpha1.Autobrr
		require.NoError(t, c.Get(context.Background(), types.NamespacedName{Name: "autobrr", Namespace: "media"}, &got))
		conditionType := "Ready"
		if want == "DriftDetected" {
			conditionType = "Drifted"
		}
		cond := meta.FindStatusCondition(got.Status.Conditions, conditionType)
		require.NotNil(t, cond)
		assert.Equal(t, want, cond.Reason, "a feed referring to %q", ref)
		assert.Empty(t, autobrrWrites(app))
	}
}

func TestAutobrrObserveMatchesWhatExists(t *testing.T) {
	app := &fakeAutobrr{existing: map[string][]map[string]any{
		"indexer":        {{"id": float64(2), "name": "torznab-a"}},
		"indexer/2":      {{"id": float64(2), "name": "torznab-a", "enabled": true, "implementation": "torznab"}},
		"indexer/schema": autobrrDefinitions,
	}}
	c := runAutobrr(t, observedAutobrr(app.serve(t)), true)

	require.True(t, app.saw("GET", "/api/indexer"), "observe never read the indexers")
	assert.Empty(t, autobrrWrites(app))
	assert.Equal(t, conditionTrue, autobrrReady(t, c))
	var got automationv1alpha1.Autobrr
	require.NoError(t, c.Get(context.Background(), types.NamespacedName{Name: "autobrr", Namespace: "media"}, &got))
	drifted := meta.FindStatusCondition(got.Status.Conditions, "Drifted")
	require.NotNil(t, drifted)
	assert.Equal(t, metav1.ConditionFalse, drifted.Status, drifted.Message)
}

// Autobrr accepts only its own constants; "qBittorrent" is answered with
// "invalid download client type".
func TestAutobrrTypeMapsToAutobrrConstants(t *testing.T) {
	for in, want := range map[string]string{
		"qBittorrent": "QBITTORRENT", "Deluge": "DELUGE_V2", "WatchFolder": "WATCH_FOLDER", "Webhook": "WEBHOOK",
	} {
		assert.Equal(t, want, autobrrType(in), in)
	}
	assert.Equal(t, "NONE", autobrrIRCAuth("None"))
	assert.Equal(t, "NICKSERV", autobrrIRCAuth("NickServ"))
}

// Autobrr reads a password back as <redacted>, so whether it changed is known
// only from what was last written.
func TestUpsertAutobrrComparesRedactedSecretsByWhatWasWritten(t *testing.T) {
	existing := []map[string]any{{
		"id": float64(4), "name": "qBittorrent", "type": "QBITTORRENT", "password": "<redacted>", "tls": false,
	}}
	obj := map[string]any{"name": "qBittorrent", "type": "QBITTORRENT", "password": "s3cret"}
	writes := 0
	ab := &autobrrSync{Pass: &engine.Pass{Owner: forgottenOwner(t, "")}}
	upsert := func() {
		t.Helper()
		require.NoError(t, ab.upsert(context.Background(), "downloadClients", "qBittorrent", existing, obj,
			func() error { require.Fail(t, "must not create"); return nil },
			func(int, map[string]any) error { writes++; return nil }, nil))
	}

	upsert()
	assert.Equal(t, 1, writes, "with nothing recorded the secret is sent once")
	upsert()
	assert.Equal(t, 1, writes, "an unchanged download client was rewritten")
	obj["password"] = "rotated"
	upsert()
	assert.Equal(t, 2, writes, "a rotated secret must be written")
	obj["type"] = "DELUGE_V2"
	upsert()
	assert.Equal(t, 3, writes, "a real change must be written")

	observer := &autobrrSync{Pass: &engine.Pass{Observe: true, Owner: forgottenOwner(t, "-observe")}}
	require.NoError(t, observer.upsert(context.Background(), "downloadClients", "qBittorrent", existing,
		map[string]any{"name": "qBittorrent", "type": "QBITTORRENT", "password": "s3cret"}, nil, nil, nil))
	assert.Empty(t, observer.Drift(), "observe mode can't know a secret it never wrote")
}

// forgottenOwner names an owner for t whose remembered secrets are dropped
// when t ends, so a run under -count starts with none.
func forgottenOwner(t *testing.T, suffix string) string {
	t.Helper()
	owner := "Autobrr/media/" + t.Name() + suffix
	t.Cleanup(func() { secrets.ForgetSecrets(owner) })
	return owner
}

func TestUpsertAutobrrRemembersTheSecretsItCreatedWith(t *testing.T) {
	stored := []map[string]any{}
	obj := map[string]any{"name": "qBittorrent", "type": "QBITTORRENT", "password": "s3cret"}
	ab := &autobrrSync{Pass: &engine.Pass{Owner: forgottenOwner(t, ""), Owned: engine.NewOwnership("autobrr", nil)}}
	list := func(context.Context) ([]map[string]any, error) { return stored, nil }
	require.NoError(t, ab.upsert(context.Background(), "downloadClients", "qBittorrent", stored, obj,
		func() error {
			stored = append(stored, map[string]any{"id": float64(1), "name": "qBittorrent", "type": "QBITTORRENT", "password": "<redacted>"})
			return nil
		}, nil, list))

	require.NoError(t, ab.upsert(context.Background(), "downloadClients", "qBittorrent", stored, obj, nil,
		func(int, map[string]any) error {
			require.Fail(t, "a new client was rewritten on the next pass")
			return nil
		}, list))
	assert.Equal(t, map[string][]string{"downloadClients": {"qBittorrent"}}, ab.Owned.Managed())
}

func TestUpsertAutobrrRefusesANameAutobrrHoldsTwice(t *testing.T) {
	existing := []map[string]any{
		{"id": float64(1), "name": "qBittorrent", "type": "QBITTORRENT"},
		{"id": float64(2), "name": "qBittorrent", "type": "QBITTORRENT"},
	}
	ab := &autobrrSync{Pass: &engine.Pass{Owner: forgottenOwner(t, "")}}
	err := ab.upsert(context.Background(), "downloadClients", "qBittorrent", existing,
		map[string]any{"name": "qBittorrent", "type": "DELUGE_V2"},
		func() error { require.Fail(t, "must not create"); return nil },
		func(int, map[string]any) error { require.Fail(t, "must not update either one"); return nil }, nil)
	require.EqualError(t, err, `Autobrr has 2 downloadClients named "qBittorrent"`)
	assert.Equal(t, failure.InvalidConfig, failure.KindOf(err))
}

func TestCreateThenUpdateOwnsWhatItCreatedWhenTheUpdateCantFollow(t *testing.T) {
	s := &autobrrSync{Pass: &engine.Pass{Owned: engine.NewOwnership("autobrr", nil)}}
	twice := []map[string]any{{"id": float64(1), "name": "Feed"}, {"id": float64(2), "name": "Feed"}}

	err := s.createThenUpdate(context.Background(), "feeds", map[string]any{"name": "Feed"},
		func(context.Context, map[string]any) error { return nil },
		func(context.Context) ([]map[string]any, error) { return twice, nil },
		func(int, map[string]any) error { require.Fail(t, "must not update either one"); return nil })

	require.Error(t, err)
	assert.Equal(t, []string{"Feed"}, s.Owned.Managed()["feeds"], "prune and cleanup must still know the operator made it")
}

func TestAddRequiredFilterListsKeepsDeclaredValues(t *testing.T) {
	filter := map[string]any{"codecs": []string{"x265"}}
	addRequiredFilterLists(filter)
	assert.Equal(t, []string{"x265"}, filter["codecs"])
	for _, list := range []string{"resolutions", "sources", "containers"} {
		assert.Equal(t, []string{}, filter[list], "Autobrr rejects a null %s column", list)
	}
}

var autobrrDefinitions = []map[string]any{
	{"identifier": "ipt", "implementation": "irc", "urls": []any{"https://iptorrents.com/", "https://iptorrents.me/"}},
	{"identifier": "torznab", "implementation": "torznab"},
}

func TestAutobrrIndexerUsesItsDefinition(t *testing.T) {
	app := &fakeAutobrr{existing: map[string][]map[string]any{"indexer/schema": autobrrDefinitions}}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.Indexers = []automationv1alpha1.AutobrrIndexer{{
		Name: "IPT", Identifier: "ipt",
		Settings: []commonv1alpha1.ConfigField{{
			Name: "passkey", ValueFrom: commonv1alpha1.ValueSource{SecretKeyRef: commonv1alpha1.SecretKeyRef{Name: "autobrr-credentials", Key: "api-key"}},
		}},
	}}

	runAutobrr(t, cfg, true)

	body := app.posted("/api/indexer")
	require.NotNil(t, body, "the indexer was never created")
	assert.Equal(t, "ipt", body["identifier"])
	assert.Equal(t, "irc", body["implementation"])
	assert.Equal(t, "https://iptorrents.com/", body["base_url"], "an IRC indexer takes its definition's first URL")
	assert.Equal(t, map[string]any{"passkey": "test-key"}, body["settings"])
}

func TestAutobrrRejectsAnUnknownIndexerDefinition(t *testing.T) {
	app := &fakeAutobrr{existing: map[string][]map[string]any{"indexer/schema": autobrrDefinitions}}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.Indexers = []automationv1alpha1.AutobrrIndexer{{Name: "X", Identifier: "nope"}}

	c := runAutobrr(t, cfg, true)

	assert.False(t, app.saw(http.MethodPost, "/api/indexer"))
	assert.NotEqual(t, conditionTrue, autobrrReady(t, c))
}

func TestAutobrrFeedLinksItsIndexerByID(t *testing.T) {
	app := &fakeAutobrr{existing: map[string][]map[string]any{
		"indexer": {{"id": float64(5), "name": "Generic", "implementation": "torznab"}},
	}}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.Feeds = []automationv1alpha1.AutobrrFeed{{Name: "Generic", Type: "Torznab", URL: "http://feed", IndexerName: "Generic"}}

	runAutobrr(t, cfg, true)

	body := app.posted("/api/feeds")
	require.NotNil(t, body, "the feed was never created")
	assert.Equal(t, float64(5), body["indexer_id"])
	assert.Equal(t, "TORZNAB", body["type"])
	assert.Equal(t, float64(defaultFeedTimeout), body["timeout"])
	assert.NotContains(t, body, "indexer")
}

func TestAutobrrFeedGetsWhatAutobrrLeavesOutOfACreate(t *testing.T) {
	app := &fakeAutobrr{existing: map[string][]map[string]any{
		"indexer": {{"id": float64(5), "name": "Generic", "implementation": "torznab"}},
	}, stores: true}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.Feeds = []automationv1alpha1.AutobrrFeed{{
		Name: "Generic", Type: "Torznab", URL: "http://feed", IndexerName: "Generic",
		Timeout: 30, MaxAge: new(int32(86400)), DownloadType: "Magnet",
		CookieSecretRef: &commonv1alpha1.SecretKeyRef{Name: "autobrr-credentials", Key: "api-key"},
	}}

	runAutobrr(t, cfg, true)

	created := app.posted("/api/feeds")
	require.NotNil(t, created, "the feed was never created")
	assert.Equal(t, float64(30), created["timeout"])
	assert.Equal(t, map[string]any{"download_type": "MAGNET"}, created["settings"])
	app.mu.Lock()
	updated := app.bodies[http.MethodPut+" /api/feeds/1"]
	app.mu.Unlock()
	require.NotNil(t, updated, "the new feed was never given its max age and cookie")
	assert.Equal(t, float64(86400), updated["max_age"])
	assert.Equal(t, "test-key", updated["cookie"])
	assert.Equal(t, float64(5), updated["indexer_id"])
}

func TestAutobrrFeedWithoutMaxAgeOrCookieIsOnlyCreated(t *testing.T) {
	app := &fakeAutobrr{existing: map[string][]map[string]any{
		"indexer": {{"id": float64(5), "name": "Generic", "implementation": "torznab"}},
	}, stores: true}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.Feeds = []automationv1alpha1.AutobrrFeed{{Name: "Generic", Type: "Torznab", URL: "http://feed", IndexerName: "Generic"}}

	runAutobrr(t, cfg, true)

	require.NotNil(t, app.posted("/api/feeds"))
	assert.False(t, app.saw(http.MethodPut, "/api/feeds/1"))
}

func TestAutobrrRefusesAnIndexerNameTwoIndexersShare(t *testing.T) {
	app := &fakeAutobrr{existing: map[string][]map[string]any{
		"indexer": {
			{"id": float64(5), "name": "Generic", "implementation": "torznab"},
			{"id": float64(6), "name": "Generic", "implementation": "torznab"},
		},
	}}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.Feeds = []automationv1alpha1.AutobrrFeed{{Name: "Generic", Type: "Torznab", URL: "http://feed", IndexerName: "Generic"}}

	c := runAutobrr(t, cfg, true)

	assert.Nil(t, app.posted("/api/feeds"), "a feed was linked to one of two indexers")
	var got automationv1alpha1.Autobrr
	require.NoError(t, c.Get(context.Background(), types.NamespacedName{Name: "autobrr", Namespace: "media"}, &got))
	ready := meta.FindStatusCondition(got.Status.Conditions, "Ready")
	require.NotNil(t, ready)
	assert.Contains(t, ready.Message, `indexer: the app has 2 items named "Generic"`)
}

func TestAutobrrFilterSendsTagsAsTextAndIndexersByID(t *testing.T) {
	app := &fakeAutobrr{existing: map[string][]map[string]any{
		"indexer": {{"id": float64(7), "name": "B"}, {"id": float64(3), "name": "A"}},
	}}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.Filters = []automationv1alpha1.AutobrrFilter{{Name: "TV", Tags: []string{"tv", "hd"}, IndexerNames: []string{"B", "A"}}}

	runAutobrr(t, cfg, true)

	body := app.posted("/api/filters")
	require.NotNil(t, body, "the filter was never created")
	assert.Equal(t, "tv,hd", body["tags"])
	assert.Equal(t, []any{map[string]any{"id": float64(3)}, map[string]any{"id": float64(7)}}, body["indexers"])
}

func TestAutobrrDownloadClientKeepsItsAPIKeyInSettings(t *testing.T) {
	app := &fakeAutobrr{}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.DownloadClients = []automationv1alpha1.AutobrrDownloadClient{{
		Name: "Sonarr", Type: "Sonarr", Host: "http://sonarr:8989",
		APIKeySecretRef: &commonv1alpha1.SecretKeyRef{Name: "autobrr-credentials", Key: "api-key"},
	}}

	runAutobrr(t, cfg, true)

	body := app.posted("/api/downloaders")
	require.NotNil(t, body)
	assert.Equal(t, map[string]any{"apikey": "test-key"}, body["settings"])
	assert.NotContains(t, body, "api_key")
	assert.Equal(t, true, body["enabled"], "a new download client is enabled")
}

func TestAutobrrUpdatesKeepWhatTheResourceLeavesOut(t *testing.T) {
	app := &fakeAutobrr{existing: map[string][]map[string]any{
		"downloaders": {{"id": float64(5), "name": "qBit", "type": "QBITTORRENT", "host": "old", "enabled": false}},
		"irc": {{
			"id": float64(3), "name": "Libera", "enabled": false, "server": "irc.libera.chat", "port": float64(6697),
			"nick": "old", "tls": true, "invite_command": "/msg bot invite",
			"auth":     map[string]any{"mechanism": "SASL_PLAIN", "account": "me", "password": "<redacted>"},
			"channels": []any{map[string]any{"id": float64(1), "name": "#keep"}, map[string]any{"id": float64(2), "name": "#drop"}},
		}},
	}}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.DownloadClients = []automationv1alpha1.AutobrrDownloadClient{{Name: "qBit", Type: "qBittorrent", Host: "new"}}
	cfg.Spec.IRCNetworks = []automationv1alpha1.AutobrrIRCNetwork{{
		Name: "Libera", Server: "irc.libera.chat", Port: 6697, Nick: "new",
		Channels: []automationv1alpha1.AutobrrIRCChannel{{Name: "#keep"}},
	}}

	runAutobrr(t, cfg, true)

	app.mu.Lock()
	defer app.mu.Unlock()
	downloader := app.bodies["PUT /api/downloaders"]
	require.NotNil(t, downloader)
	assert.Equal(t, "new", downloader["host"])
	assert.Equal(t, false, downloader["enabled"])

	network := app.bodies["PUT /api/irc/network/3"]
	require.NotNil(t, network)
	assert.Equal(t, "new", network["nick"])
	assert.Equal(t, false, network["enabled"])
	assert.Equal(t, true, network["tls"])
	assert.Equal(t, "/msg bot invite", network["invite_command"])
	assert.Equal(t, map[string]any{"mechanism": "SASL_PLAIN", "account": "me", "password": "<redacted>"}, network["auth"])
	assert.Equal(t, []any{map[string]any{"id": float64(1), "name": "#keep"}}, network["channels"],
		"Autobrr replaces the channels with the ones sent")
}

func isID(segment string) bool {
	_, err := strconv.Atoi(segment)
	return err == nil
}

func TestAutobrrFilterAndActionSendTheirCriteriaUnderAutobrrKeys(t *testing.T) {
	app := &fakeAutobrr{}
	cfg := autobrrConfig(app.serve(t))
	ratio := commonv1alpha1.Decimal("1.5")
	cfg.Spec.Filters = []automationv1alpha1.AutobrrFilter{{
		Name: "UHD", MatchHdr: []string{"DV", "HDR10+"}, ExceptReleaseGroups: new("BAD"), MaxDownloads: new(int32(5)),
		MaxDownloadsUnit: "DAY", Freeleech: new(true), ExceptTags: []string{"cam", "ts"}, TagsMatchLogic: "ALL",
		Actions: []automationv1alpha1.AutobrrFilterAction{{
			Name: "Hook", Type: "Webhook", WebhookURL: "http://hook", WebhookMethod: "POST",
			LimitRatio: &ratio, ContentLayout: "SUBFOLDER_CREATE", SequentialDownload: new(true),
		}},
	}}

	runAutobrr(t, cfg, true)

	filter := app.posted("/api/filters")
	require.NotNil(t, filter, "the filter was never created")
	for key, want := range map[string]any{
		"match_hdr": []any{"DV", "HDR10+"}, "except_release_groups": "BAD", "max_downloads": float64(5),
		"max_downloads_unit": "DAY", "freeleech": true, "except_tags": "cam,ts", "tags_match_logic": "ALL",
	} {
		assert.Equal(t, want, filter[key], key)
	}
	action := app.posted("/api/actions")
	require.NotNil(t, action, "the action was never created")
	for key, want := range map[string]any{
		"webhook_host": "http://hook", "webhook_method": "POST",
		"limit_ratio": 1.5, "content_layout": "SUBFOLDER_CREATE", "sequential_download": true,
	} {
		assert.Equal(t, want, action[key], key)
	}
}

func TestAutobrrKeepsFiltersActionsWithOneNameApart(t *testing.T) {
	app := &fakeAutobrr{stores: true}
	cfg := autobrrConfig(app.serve(t))
	send := func(category string) []automationv1alpha1.AutobrrFilterAction {
		return []automationv1alpha1.AutobrrFilterAction{{Name: "Send", Type: "Exec", Category: &category}}
	}
	cfg.Spec.Filters = []automationv1alpha1.AutobrrFilter{
		{Name: "TV", Actions: send("media")}, {Name: "Movies", Actions: send("media")},
	}

	c := runAutobrr(t, cfg, true)

	require.Equal(t, conditionTrue, autobrrReady(t, c))
	require.Len(t, app.existing["actions"], 2, "a filter was left without its action")
	assert.InDelta(t, 1, app.existing["actions"][0]["filter_id"], 0)
	assert.InDelta(t, 2, app.existing["actions"][1]["filter_id"], 0)

	cfg.ResourceVersion = ""
	cfg.Spec.Filters[1].Actions = send("movies")
	app.requests = nil
	c = runAutobrr(t, cfg, true)

	require.Equal(t, conditionTrue, autobrrReady(t, c))
	assert.Equal(t, []string{"PATCH /api/filters/2"}, autobrrWrites(app))
	require.Len(t, app.existing["actions"], 2, "the update added another action")
	assert.Equal(t, "media", app.existing["actions"][0]["category"], "the other filter's action was changed")
	assert.Equal(t, "movies", app.existing["actions"][1]["category"])
}

// emptyListsFilter declares every list a filter has as [], other than actions.
func emptyListsFilter(name string) automationv1alpha1.AutobrrFilter {
	filter := automationv1alpha1.AutobrrFilter{Name: name}
	for field, value := range reflect.ValueOf(&filter).Elem().Fields() {
		if value.Kind() == reflect.Slice && field.Name != "Actions" {
			value.Set(reflect.MakeSlice(field.Type, 0, 0))
		}
	}
	return filter
}

func TestAutobrrFilterClearsAnEmptyList(t *testing.T) {
	stored := map[string]any{
		"id": float64(4), "name": "TV", "enabled": true, "tags": "tv,hd", "except_tags": "cam",
		"indexers": []any{map[string]any{"id": float64(3), "name": "A"}}, "shows": "Compat Show",
	}
	lists := []string{
		"resolutions", "sources", "codecs", "containers", "match_hdr", "except_hdr", "match_other", "except_other", "origins",
		"except_origins", "announce_types", "match_language", "except_language", "match_release_types", "formats", "quality", "media",
	}
	for _, key := range lists {
		stored[key] = []any{"old"}
	}
	app := &fakeAutobrr{existing: map[string][]map[string]any{"filters": {stored}, "filters/4": {stored}}}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.Filters = []automationv1alpha1.AutobrrFilter{emptyListsFilter("TV")}

	runAutobrr(t, cfg, true)

	app.mu.Lock()
	defer app.mu.Unlock()
	sent := app.bodies["PUT /api/filters/4"]
	require.NotNil(t, sent, "the filter was not updated")
	for _, key := range append(lists, "indexers") {
		assert.Equal(t, []any{}, sent[key], key)
	}
	assert.Equal(t, "", sent["tags"])
	assert.Equal(t, "", sent["except_tags"])
	assert.Equal(t, "Compat Show", sent["shows"], "what the resource leaves out is kept")
}

// autobrrText are the spec fields of a type that Autobrr stores as text and
// takes empty, by the key each is stored under.
func autobrrText(spec any, table map[string]string) map[string]string {
	out := map[string]string{}
	for field := range reflect.TypeOf(spec).Fields() {
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if key, ok := table[name]; ok && field.Type == reflect.TypeFor[*string]() {
			out[key] = name
		}
	}
	return out
}

func TestAutobrrClearsTextSetEmpty(t *testing.T) {
	filterText := autobrrText(automationv1alpha1.AutobrrFilter{}, autobrrclient.FilterFields)
	actionText := autobrrText(automationv1alpha1.AutobrrFilterAction{}, autobrrclient.ActionFields)
	require.Len(t, filterText, 24)
	require.Len(t, actionText, 8)
	stored := map[string]any{"id": float64(4), "name": "TV", "enabled": true, "resolutions": []any{"1080p"}}
	action := map[string]any{
		"id": float64(9), "filter_id": float64(4), "name": "Send", "type": "EXEC", "enabled": true, "exec_cmd": "/run.sh",
	}
	filterSpec, actionSpec := map[string]any{"name": "TV"}, map[string]any{"name": "Send", "type": "Exec"}
	for key, name := range filterText {
		stored[key], filterSpec[name] = "old", ""
	}
	for key, name := range actionText {
		action[key], actionSpec[name] = "old", ""
	}
	filterSpec["actions"] = []any{actionSpec}
	raw, err := json.Marshal(filterSpec)
	require.NoError(t, err)

	app := &fakeAutobrr{existing: map[string][]map[string]any{"filters": {stored}, "filters/4": {stored}, "actions": {action}}}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.Filters = make([]automationv1alpha1.AutobrrFilter, 1)
	require.NoError(t, json.Unmarshal(raw, &cfg.Spec.Filters[0]))
	runAutobrr(t, cfg, true)

	app.mu.Lock()
	defer app.mu.Unlock()
	sentFilter, sentActions := app.bodies["PUT /api/filters/4"], app.bodies["PATCH /api/filters/4"]
	require.NotNil(t, sentFilter, "the filter was not updated")
	require.NotNil(t, sentActions, "the action was not updated")
	require.Len(t, sentActions["actions"], 1)
	sentAction, _ := sentActions["actions"].([]any)[0].(map[string]any)
	for key := range filterText {
		assert.Equal(t, "", sentFilter[key], key)
	}
	for key := range actionText {
		assert.Equal(t, "", sentAction[key], key)
	}
	assert.Equal(t, []any{"1080p"}, sentFilter["resolutions"], "what the resource leaves out is kept")
	assert.Equal(t, "/run.sh", sentAction["exec_cmd"], "what the resource leaves out is kept")
}

// Autobrr leaves empty lists out of a filter and reads no indexers as null. A
// scoped API key may not be allowed to list the indexers.
func TestAutobrrFilterWithItsListsAlreadyEmptyIsLeftAlone(t *testing.T) {
	stored := map[string]any{"id": float64(4), "name": "TV", "enabled": true, "indexers": nil}
	app := &fakeAutobrr{
		existing:  map[string][]map[string]any{"filters": {stored}, "filters/4": {stored}},
		forbidden: []string{"indexer"},
	}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.Filters = []automationv1alpha1.AutobrrFilter{emptyListsFilter("TV")}

	c := runAutobrr(t, cfg, true)

	assert.False(t, app.saw(http.MethodPut, "/api/filters/4"), "rewrote a filter that already matches")
	assert.Equal(t, conditionTrue, autobrrReady(t, c))
}

// A scoped API key may not be allowed to list the download clients.
func TestAutobrrFilterListsDownloadClientsOnlyForAnActionNamingOne(t *testing.T) {
	app := &fakeAutobrr{forbidden: []string{"downloaders"}}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.Filters = []automationv1alpha1.AutobrrFilter{{
		Name: "TV", Actions: []automationv1alpha1.AutobrrFilterAction{{Name: "Run", Type: "Exec"}},
	}}

	c := runAutobrr(t, cfg, true)

	assert.True(t, app.saw(http.MethodPost, "/api/actions"))
	assert.False(t, app.saw(http.MethodGet, "/api/downloaders"))
	assert.Equal(t, conditionTrue, autobrrReady(t, c))
}

func TestAutobrrActionReadsItsWebhookURLFromASecret(t *testing.T) {
	app := &fakeAutobrr{}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.Filters = []automationv1alpha1.AutobrrFilter{{
		Name: "UHD",
		Actions: []automationv1alpha1.AutobrrFilterAction{{
			Name: "Hook", Type: "Webhook",
			WebhookURLSecretRef: &commonv1alpha1.SecretKeyRef{Name: "autobrr-credentials", Key: "hook-url"},
		}},
	}}

	runAutobrr(t, cfg, true)

	action := app.posted("/api/actions")
	require.NotNil(t, action, "the action was never created")
	assert.Equal(t, "http://hook/?token=abc", action["webhook_host"])
}

func TestAutobrrMissingWebhookSecretHoldsBackEveryActionOfTheFilter(t *testing.T) {
	app := &fakeAutobrr{}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.Filters = []automationv1alpha1.AutobrrFilter{{
		Name: "UHD",
		Actions: []automationv1alpha1.AutobrrFilterAction{
			{Name: "First", Type: "Webhook", WebhookURL: "http://hook/first"},
			{Name: "Second", Type: "Webhook", WebhookURLSecretRef: &commonv1alpha1.SecretKeyRef{Name: "autobrr-credentials", Key: "absent"}},
		},
	}}

	c := runAutobrr(t, cfg, true)

	assert.Nil(t, app.posted("/api/actions"), "an action before the one missing its Secret was written")
	assert.NotEqual(t, conditionTrue, autobrrReady(t, c))
}

// Autobrr leaves false, 0 and empty values out of what it returns, so a
// declared zero value must not read back as a difference.
func TestAutobrrCoversAZeroValueAutobrrLeftOut(t *testing.T) {
	current := map[string]any{"name": "Send", "category": "tv"}
	assert.True(t, autobrrCovers(current, map[string]any{"name": "Send", "category": "tv", "paused": false, "limit_seed_time": float64(0)}))
	assert.False(t, autobrrCovers(current, map[string]any{"paused": true}))
	assert.False(t, autobrrCovers(map[string]any{"paused": true}, map[string]any{"paused": false}), "a stored true still differs")
}

func TestAutobrrCoversNestedZeroValuesAutobrrLeftOut(t *testing.T) {
	current := map[string]any{"settings": map[string]any{"basic": map[string]any{}, "rules": map[string]any{"enabled": true}}}
	assert.True(t, autobrrCovers(current, map[string]any{"settings": map[string]any{
		"basic": map[string]any{"auth": false, "username": ""}, "rules": map[string]any{"enabled": true, "max_active_downloads": float64(0)},
	}}))
	assert.True(t, autobrrCovers(map[string]any{}, map[string]any{"settings": map[string]any{"basic": map[string]any{"auth": false}}}),
		"a nested block Autobrr left out holds only zero values")
	assert.False(t, autobrrCovers(current, map[string]any{"settings": map[string]any{"rules": map[string]any{"max_active_downloads": float64(3)}}}))
}

func autobrrHTTPAuthSecret() *corev1.Secret {
	return &corev1.Secret{
		Name: "edge", Namespace: "media",
		Data: map[string][]byte{"username": []byte("user"), "password": []byte("pass")},
	}
}

func TestAutobrrDownloadClientSendsHTTPAuthWhereAutobrrAndItsWebUIReadIt(t *testing.T) {
	for authType, want := range map[string]map[string]any{
		"": {
			"basic": map[string]any{"auth": true, "username": "user", "password": "pass"},
			"auth":  map[string]any{"enabled": true, "type": "BASIC_AUTH", "username": "user", "password": "pass"},
		},
		"Digest": {
			"basic": map[string]any{"auth": false, "username": "", "password": ""},
			"auth":  map[string]any{"enabled": true, "type": "DIGEST_AUTH", "username": "user", "password": "pass"},
		},
	} {
		app := &fakeAutobrr{}
		cfg := autobrrConfig(app.serve(t))
		cfg.Spec.DownloadClients = []automationv1alpha1.AutobrrDownloadClient{{
			Name: "rTorrent", Type: "rTorrent", Host: "http://rtorrent/RPC2",
			HTTPAuth: automationv1alpha1.AutobrrHTTPAuth{
				Type:              authType,
				UsernameSecretRef: commonv1alpha1.SecretKeyRef{Name: "edge", Key: "username"},
				PasswordSecretRef: commonv1alpha1.SecretKeyRef{Name: "edge", Key: "password"},
			},
		}}

		runAutobrr(t, cfg, true, autobrrHTTPAuthSecret())

		body := app.posted("/api/downloaders")
		require.NotNil(t, body)
		assert.Equal(t, want, body["settings"], "auth type %q", authType)
	}
}

func TestAutobrrDownloadClientRulesApplyUnlessDisabled(t *testing.T) {
	app := &fakeAutobrr{}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.DownloadClients = []automationv1alpha1.AutobrrDownloadClient{{
		Name: "qBit", Type: "qBittorrent", Host: "http://qbit:8080",
		Rules: &automationv1alpha1.AutobrrDownloadClientRules{
			MaxActiveDownloads: new(int32(3)), IgnoreSlowTorrents: new(true),
			IgnoreSlowTorrentsCondition: "MaxDownloadsReached", DownloadSpeedThreshold: new(int32(0)),
		},
	}}

	runAutobrr(t, cfg, true)

	body := app.posted("/api/downloaders")
	require.NotNil(t, body)
	assert.Equal(t, map[string]any{"rules": map[string]any{
		"enabled": true, "max_active_downloads": float64(3), "ignore_slow_torrents": true,
		"ignore_slow_torrents_condition": "MAX_DOWNLOADS_REACHED", "download_speed_threshold": float64(0),
	}}, body["settings"])
}

func TestAutobrrDownloadClientPortZeroIsWrittenAndUnsetIsLeftOut(t *testing.T) {
	for _, tc := range []struct {
		port *int32
		want any
	}{{new(int32(0)), float64(0)}, {nil, nil}} {
		app := &fakeAutobrr{}
		cfg := autobrrConfig(app.serve(t))
		cfg.Spec.DownloadClients = []automationv1alpha1.AutobrrDownloadClient{{
			Name: "qBit", Type: "qBittorrent", Host: "https://qbit.example.com:8443", Port: tc.port,
		}}

		runAutobrr(t, cfg, true)

		body := app.posted("/api/downloaders")
		require.NotNil(t, body)
		assert.Equal(t, tc.want, body["port"])
	}
}

func TestAutobrrDownloadClientNamesTheArrsDownloadClient(t *testing.T) {
	app := &fakeAutobrr{}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.DownloadClients = []automationv1alpha1.AutobrrDownloadClient{{
		Name: "Sonarr", Type: "Sonarr", Host: "http://sonarr:8989", ExternalDownloadClient: new("qBittorrent"),
	}}

	runAutobrr(t, cfg, true)

	body := app.posted("/api/downloaders")
	require.NotNil(t, body)
	assert.Equal(t, map[string]any{"external_download_client": "qBittorrent"}, body["settings"])
}

func TestAutobrrDownloadClientAppRefsUseTheReferencedConnections(t *testing.T) {
	app := &fakeAutobrr{}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.DownloadClients = []automationv1alpha1.AutobrrDownloadClient{
		{Name: "qBittorrent", AppRef: &commonv1alpha1.AppRef{Kind: "QBittorrent", Name: "qbittorrent"}},
	}
	secret := autobrrSecret()
	secret.Data["username"], secret.Data["password"] = []byte("admin"), []byte("hunter2")
	creds := func(key string) commonv1alpha1.SecretKeyRef {
		return commonv1alpha1.SecretKeyRef{Name: "autobrr-credentials", Key: key}
	}

	runAutobrr(t, cfg, false, secret, &downloadsv1alpha1.QBittorrent{Name: "qbittorrent", Namespace: "media", Spec: downloadsv1alpha1.QBittorrentSpec{
		Connection: downloadsv1alpha1.QBittorrentConnection{URL: "https://qbittorrent.media.svc:8443/qbt/",
			UsernameSecretRef: creds("username"), PasswordSecretRef: creds("password")},
	}})

	body := app.posted("/api/downloaders")
	require.NotNil(t, body)
	assert.Equal(t, "QBITTORRENT", body["type"])
	assert.Equal(t, "https://qbittorrent.media.svc:8443/qbt", body["host"])
	assert.EqualValues(t, 0, body["port"], "a stored port would be appended to the URL")
	assert.Equal(t, true, body["tls"])
	assert.Equal(t, "admin", body["username"])
	assert.Equal(t, "hunter2", body["password"])
}

func TestAutobrrDownloadClientAppRefTakesAnArrsAPIKey(t *testing.T) {
	app := &fakeAutobrr{}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.DownloadClients = []automationv1alpha1.AutobrrDownloadClient{
		{Name: "Radarr", AppRef: &commonv1alpha1.AppRef{Kind: "Radarr", Name: "radarr"}},
	}

	runAutobrr(t, cfg, true, &pvrv1alpha1.Radarr{Name: "radarr", Namespace: "media", Spec: pvrv1alpha1.RadarrSpec{
		Connection: commonv1alpha1.AppConnection{URL: "http://radarr.media.svc:7878",
			APIKeySecretRef: commonv1alpha1.SecretKeyRef{Name: "autobrr-credentials", Key: "api-key"}},
	}})

	body := app.posted("/api/downloaders")
	require.NotNil(t, body)
	assert.Equal(t, "RADARR", body["type"])
	assert.Equal(t, "http://radarr.media.svc:7878", body["host"])
	assert.Equal(t, false, body["tls"])
	assert.Equal(t, map[string]any{"apikey": "test-key"}, body["settings"])
	assert.NotContains(t, body, "username")
}

func TestAutobrrMissingDownloadClientAppRefIsReported(t *testing.T) {
	app := &fakeAutobrr{}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.DownloadClients = []automationv1alpha1.AutobrrDownloadClient{
		{Name: "qBittorrent", AppRef: &commonv1alpha1.AppRef{Kind: "QBittorrent", Name: "qbittorrent"}},
	}

	c := runAutobrr(t, cfg, true)

	assert.Nil(t, app.posted("/api/downloaders"))
	var got automationv1alpha1.Autobrr
	require.NoError(t, c.Get(context.Background(), types.NamespacedName{Name: "autobrr", Namespace: "media"}, &got))
	ready := meta.FindStatusCondition(got.Status.Conditions, "Ready")
	require.NotNil(t, ready)
	assert.Contains(t, ready.Message, `downloadClients(qBittorrent): appRef: QBittorrent "qbittorrent" not found`)
}

func TestAutobrrNotificationTakesItsEventsAndOptions(t *testing.T) {
	app := &fakeAutobrr{}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.Notifications = []automationv1alpha1.AutobrrNotification{{
		Name: "Discord", Type: "Discord", Events: []string{"pushApproved", "ircDisconnected"},
		Options: []commonv1alpha1.ConfigField{
			{Name: "webhook", ValueFrom: commonv1alpha1.ValueSource{SecretKeyRef: commonv1alpha1.SecretKeyRef{Name: "hooks", Key: "discord"}}},
			{Name: "title", Value: &commonv1alpha1.FieldValue{Raw: []byte(`"autobrr"`)}},
		},
	}}
	hooks := &corev1.Secret{Name: "hooks", Namespace: "media", Data: map[string][]byte{"discord": []byte("https://discord.example/hook")}}
	runAutobrr(t, cfg, true, hooks)

	body := app.posted("/api/notification")
	require.NotNil(t, body, "the notification was never created")
	assert.Equal(t, "DISCORD", body["type"])
	assert.Equal(t, []any{"PUSH_APPROVED", "IRC_DISCONNECTED"}, body["events"])
	assert.Equal(t, "https://discord.example/hook", body["webhook"])
	assert.Equal(t, "autobrr", body["title"])
	assert.Equal(t, true, body["enabled"], "a new notification is enabled")
}

func TestAutobrrSendsAWxPusherNotificationWithItsToken(t *testing.T) {
	app := &fakeAutobrr{}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.Notifications = []automationv1alpha1.AutobrrNotification{{
		Name: "Phone", Type: "WxPusher", Options: []commonv1alpha1.ConfigField{
			{Name: "token", ValueFrom: commonv1alpha1.ValueSource{SecretKeyRef: commonv1alpha1.SecretKeyRef{Name: "hooks", Key: "wxpusher"}}},
		},
	}}
	hooks := &corev1.Secret{Name: "hooks", Namespace: "media", Data: map[string][]byte{"wxpusher": []byte("SPT_compat")}}
	runAutobrr(t, cfg, true, hooks)

	body := app.posted("/api/notification")
	require.NotNil(t, body, "the notification was never created")
	assert.Equal(t, "WXPUSHER", body["type"])
	assert.Equal(t, "SPT_compat", body["token"])
}

func TestAutobrrNotificationRefusesAnUnknownOption(t *testing.T) {
	app := &fakeAutobrr{}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.Notifications = []automationv1alpha1.AutobrrNotification{{
		Name: "Discord", Type: "Discord",
		Options: []commonv1alpha1.ConfigField{{Name: "webhookUrl", Value: &commonv1alpha1.FieldValue{Raw: []byte(`"x"`)}}},
	}}
	runAutobrr(t, cfg, true)

	assert.False(t, app.saw(http.MethodPost, "/api/notification"), "wrote a notification with a setting Autobrr would drop")
}

func TestAutobrrEventNames(t *testing.T) {
	for name, want := range map[string]string{
		"pushApproved": "PUSH_APPROVED", "ircDisconnected": "IRC_DISCONNECTED",
		"appUpdateAvailable": "APP_UPDATE_AVAILABLE", "releaseNew": "RELEASE_NEW",
	} {
		assert.Equal(t, want, autobrrclient.NotificationEvent(name))
		assert.Equal(t, name, autobrrclient.NotificationEventName(want))
	}
}

func TestAutobrrListNamesItsDownloadClientAndFiltersByID(t *testing.T) {
	app := &fakeAutobrr{existing: map[string][]map[string]any{
		"downloaders": {{"id": float64(4), "name": "Sonarr", "type": "SONARR"}},
		"filters":     {{"id": float64(7), "name": "TV"}},
	}}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.Lists = []automationv1alpha1.AutobrrTitleList{{
		Name: "Shows", Type: "Sonarr", DownloadClientName: "Sonarr", FilterNames: []string{"TV"},
		IncludeAlternateTitles: new(true), TagsExcluded: []string{"anime"},
	}}
	runAutobrr(t, cfg, true)

	body := app.posted("/api/lists")
	require.NotNil(t, body, "the list was never created")
	assert.Equal(t, "SONARR", body["type"])
	assert.Equal(t, float64(4), body["client_id"])
	assert.Equal(t, []any{map[string]any{"id": float64(7), "name": "TV"}}, body["filters"])
	assert.Equal(t, true, body["include_alternate_titles"])
	assert.Equal(t, []any{"anime"}, body["tags_excluded"])
	assert.Equal(t, []any{}, body["tags_included"], "Autobrr refuses a new list without its lists")
	assert.Equal(t, true, body["enabled"], "a new list is enabled")
}

func TestAutobrrListWithoutFilterNamesKeepsItsFilters(t *testing.T) {
	app := &fakeAutobrr{existing: map[string][]map[string]any{
		"filters": {{"id": float64(7), "name": "TV"}},
		"lists": {{
			"id": float64(3), "name": "Shows", "type": "PLAINTEXT", "enabled": true, "url": "http://old",
			"filters": []any{map[string]any{"id": float64(7), "name": "TV"}},
		}},
	}}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.Lists = []automationv1alpha1.AutobrrTitleList{{Name: "Shows", Type: "Plaintext", URL: "http://new"}}
	runAutobrr(t, cfg, true)

	app.mu.Lock()
	defer app.mu.Unlock()
	body := app.bodies[http.MethodPut+" /api/lists/3"]
	require.NotNil(t, body, "the list was not updated; requests: %v", app.requests)
	assert.Equal(t, "http://new", body["url"])
	assert.Equal(t, []any{map[string]any{"id": float64(7), "name": "TV"}}, body["filters"],
		"a list stored before filterNames keeps the filters Autobrr has")
}

// Autobrr returns a list's filters by name, and a network's channels by name
// or as they were stored, whatever order they were sent in.
func TestAutobrrIgnoresTheOrderAutobrrReturns(t *testing.T) {
	app := &fakeAutobrr{existing: map[string][]map[string]any{
		"filters": {{"id": float64(7), "name": "TV"}, {"id": float64(9), "name": "Movies"}},
		"lists": {{
			"id": float64(3), "name": "Shows", "type": "PLAINTEXT", "enabled": true, "url": "http://list",
			"filters": []any{map[string]any{"id": float64(9), "name": "Movies"}, map[string]any{"id": float64(7), "name": "TV"}},
		}},
		"irc": {{
			"id": float64(1), "name": "Net", "server": "irc.example", "port": float64(6697), "nick": "bot", "enabled": true,
			"channels": []any{map[string]any{"name": "#c"}, map[string]any{"name": "#a"}, map[string]any{"name": "#b"}},
		}},
	}}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.Lists = []automationv1alpha1.AutobrrTitleList{{
		Name: "Shows", Type: "Plaintext", URL: "http://list", FilterNames: []string{"TV", "Movies"},
	}}
	cfg.Spec.IRCNetworks = []automationv1alpha1.AutobrrIRCNetwork{{
		Name: "Net", Server: "irc.example", Port: 6697, Nick: "bot",
		Channels: []automationv1alpha1.AutobrrIRCChannel{{Name: "#b"}, {Name: "#c"}, {Name: "#a"}},
	}}

	c := runAutobrr(t, cfg, true)

	assert.Equal(t, conditionTrue, autobrrReady(t, c))
	assert.Empty(t, autobrrWrites(app))
}

func TestAutobrrListRefusesAFilterAutobrrDoesNotHave(t *testing.T) {
	app := &fakeAutobrr{}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.Lists = []automationv1alpha1.AutobrrTitleList{{Name: "Shows", Type: "Plaintext", URL: "http://list", FilterNames: []string{"TV"}}}
	c := runAutobrr(t, cfg, true)

	assert.False(t, app.saw(http.MethodPost, "/api/lists"))
	assert.Equal(t, "False", autobrrReady(t, c))
}

func TestAutobrrProxyTakesItsTypeAndCredentials(t *testing.T) {
	app := &fakeAutobrr{}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.Proxies = []automationv1alpha1.AutobrrProxy{{
		Name: "VPN", Type: "Socks5", Addr: "socks5://vpn:1080", Timeout: 30,
		UsernameSecretRef: &commonv1alpha1.SecretKeyRef{Name: "proxy", Key: "user"},
		PasswordSecretRef: &commonv1alpha1.SecretKeyRef{Name: "proxy", Key: "pass"},
	}}
	proxy := &corev1.Secret{Name: "proxy", Namespace: "media", Data: map[string][]byte{"user": []byte("u"), "pass": []byte("p")}}
	runAutobrr(t, cfg, true, proxy)

	body := app.posted("/api/proxy")
	require.NotNil(t, body, "the proxy was never created")
	assert.Equal(t, "SOCKS5", body["type"])
	assert.Equal(t, "u", body["user"])
	assert.Equal(t, "p", body["pass"])
	assert.Equal(t, float64(30), body["timeout"])
	assert.Equal(t, true, body["enabled"], "a new proxy is enabled")
}

func TestAutobrrIRCNetworkConnectsThroughItsProxyByID(t *testing.T) {
	app := &fakeAutobrr{existing: map[string][]map[string]any{"proxy": {{"id": float64(3), "name": "VPN"}}}, stores: true}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.IRCNetworks = []automationv1alpha1.AutobrrIRCNetwork{{Name: "Net", Server: "irc.example", Port: 6697, Nick: "bot", ProxyName: new("VPN")}}
	runAutobrr(t, cfg, true)

	created := app.posted("/api/irc")
	require.NotNil(t, created, "the network was never created")
	assert.Equal(t, false, created["enabled"], "a network was created on before it had its proxy")
	app.mu.Lock()
	updated := app.bodies[http.MethodPut+" /api/irc/network/1"]
	app.mu.Unlock()
	require.NotNil(t, updated, "the new network was never given its proxy")
	assert.Equal(t, true, updated["use_proxy"])
	assert.Equal(t, float64(3), updated["proxy_id"])
	assert.Equal(t, true, updated["enabled"], "a new network is enabled")
}

func TestAutobrrIRCNetworkTakesItsBouncerAndServerPassword(t *testing.T) {
	app := &fakeAutobrr{}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.IRCNetworks = []automationv1alpha1.AutobrrIRCNetwork{{
		Name: "Net", Server: "irc.example", Port: 6697, Nick: "bot",
		BouncerAddress: new("znc:6697"), BotMode: new(true),
		ServerPasswordSecretRef: &commonv1alpha1.SecretKeyRef{Name: "autobrr-credentials", Key: "api-key"},
	}}

	runAutobrr(t, cfg, true)

	body := app.posted("/api/irc")
	require.NotNil(t, body)
	assert.Equal(t, true, body["use_bouncer"])
	assert.Equal(t, "znc:6697", body["bouncer_addr"])
	assert.Equal(t, true, body["bot_mode"])
	assert.Equal(t, "test-key", body["pass"])
}

func TestAutobrrTurnsOffAProxyAndBouncerSetEmpty(t *testing.T) {
	network := map[string]any{
		"id": float64(2), "name": "Net", "server": "irc.example", "port": float64(6697), "nick": "bot", "enabled": true,
		"use_proxy": true, "proxy_id": float64(3), "use_bouncer": true, "bouncer_addr": "znc:6697", "invite_command": "/msg bot invite",
	}
	indexer := map[string]any{
		"id": float64(5), "name": "torznab-a", "enabled": true, "implementation": "torznab", "use_proxy": true, "proxy_id": float64(3),
	}
	sonarr := map[string]any{
		"id": float64(6), "name": "Sonarr", "type": "SONARR", "host": "http://sonarr:8989", "enabled": true,
		"settings": map[string]any{"external_download_client": "qBittorrent"},
	}
	app := &fakeAutobrr{
		existing: map[string][]map[string]any{
			"irc": {network}, "indexer": {indexer}, "indexer/5": {indexer}, "indexer/schema": autobrrDefinitions, "downloaders": {sonarr},
		},
		forbidden: []string{"proxy"},
	}
	cfg := autobrrConfig(app.serve(t))
	require.NoError(t, json.Unmarshal([]byte(`{
		"downloadClients": [{"name": "Sonarr", "type": "Sonarr", "host": "http://sonarr:8989", "externalDownloadClient": ""}],
		"indexers": [{"name": "torznab-a", "identifier": "torznab", "proxyName": ""}],
		"ircNetworks": [{"name": "Net", "server": "irc.example", "port": 6697, "nick": "bot",
			"proxyName": "", "bouncerAddress": "", "inviteCommand": ""}]
	}`), &cfg.Spec))

	c := runAutobrr(t, cfg, true)

	assert.Equal(t, conditionTrue, autobrrReady(t, c), "no proxy needs no lookup, which a scoped API key may not be allowed")
	app.mu.Lock()
	defer app.mu.Unlock()
	sent := app.bodies["PUT /api/irc/network/2"]
	require.NotNil(t, sent, "the network was not updated")
	for key, want := range map[string]any{"use_proxy": false, "use_bouncer": false, "bouncer_addr": "", "invite_command": ""} {
		assert.Equal(t, want, sent[key], key)
	}
	sent = app.bodies["PUT /api/indexer/5"]
	require.NotNil(t, sent, "the indexer was not updated")
	assert.Equal(t, false, sent["use_proxy"])
	assert.Contains(t, app.requests, "PUT /api/downloaders")
	assert.Equal(t, map[string]any{"external_download_client": ""}, app.bodies["PUT /api/downloaders"]["settings"])
}

func TestAutobrrNewIRCNetworkWithoutAProxyIsCreatedOnce(t *testing.T) {
	app := &fakeAutobrr{}
	cfg := autobrrConfig(app.serve(t))
	cfg.Spec.IRCNetworks = []automationv1alpha1.AutobrrIRCNetwork{{
		Name: "Net", Server: "irc.example", Port: 6697, Nick: "bot", ProxyName: new(""),
	}}
	runAutobrr(t, cfg, true)

	assert.Equal(t, []string{"POST /api/irc"}, autobrrWrites(app))
	assert.Equal(t, true, app.posted("/api/irc")["enabled"])
}

func TestAutobrrObserveTellsADeclaredProxyFromATypo(t *testing.T) {
	for ref, want := range map[string]string{"VPN": "DriftDetected", "typo": "ReferenceNotFound"} {
		app := &fakeAutobrr{existing: map[string][]map[string]any{"indexer/schema": autobrrDefinitions}}
		cfg := observedAutobrr(app.serve(t))
		cfg.Spec.Proxies = []automationv1alpha1.AutobrrProxy{{Name: "VPN", Type: "HTTP", Addr: "http://vpn:8080"}}
		cfg.Spec.IRCNetworks = []automationv1alpha1.AutobrrIRCNetwork{{Name: "Net", Server: "irc.example", Port: 6697, Nick: "bot", ProxyName: new(ref)}}

		c := runAutobrr(t, cfg, true)

		var got automationv1alpha1.Autobrr
		require.NoError(t, c.Get(context.Background(), types.NamespacedName{Name: "autobrr", Namespace: "media"}, &got))
		conditionType := "Ready"
		if want == "DriftDetected" {
			conditionType = "Drifted"
		}
		cond := meta.FindStatusCondition(got.Status.Conditions, conditionType)
		require.NotNil(t, cond)
		assert.Equal(t, want, cond.Reason, "a network using proxy %q", ref)
		assert.Empty(t, autobrrWrites(app))
	}
}
