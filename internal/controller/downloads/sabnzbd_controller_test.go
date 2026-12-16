package downloads

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"maps"
	"net/http"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	downloadsv1alpha1 "github.com/kyleseneker/arrchitect/api/downloads/v1alpha1"
	"github.com/kyleseneker/arrchitect/internal/controller/internal/contract"
	"github.com/kyleseneker/arrchitect/internal/controller/reconciler"
	"github.com/kyleseneker/arrchitect/internal/engine"
	"github.com/kyleseneker/arrchitect/internal/metrics"
	"github.com/kyleseneker/arrchitect/internal/secrets"
	"github.com/kyleseneker/arrchitect/internal/testnet"
)

// fakeSabnzbd records the form parameters of every /api call. SABnzbd drives
// everything through one endpoint keyed by a "mode" parameter.
type fakeSabnzbd struct {
	mu     sync.Mutex
	calls  []url.Values
	config map[string]any
	// later, when set, replaces config once the whole config has been read, as
	// if someone changed SABnzbd in the middle of a pass.
	later map[string]any
}

func (f *fakeSabnzbd) deleted(keyword string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range f.calls {
		if c.Get("mode") == "del_config" && c.Get("keyword") == keyword {
			return true
		}
	}
	return false
}

// wrote returns the value of param in the first write to a server or category,
// or "" if there was none.
func (f *fakeSabnzbd) wrote(section, keyword, param string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range f.calls {
		if c.Get("mode") == "set_config" && c.Get("section") == section && c.Get("keyword") == keyword {
			return c.Get(param)
		}
	}
	return ""
}

func (f *fakeSabnzbd) sawMode(mode string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range f.calls {
		if c.Get("mode") == mode {
			return true
		}
	}
	return false
}

func (f *fakeSabnzbd) serve(t *testing.T) string {
	t.Helper()
	srv := testnet.Serve(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		params := url.Values{}
		maps.Copy(params, r.Form)
		f.mu.Lock()
		f.calls = append(f.calls, params)
		config := f.config
		if f.later != nil && params.Get("mode") == "get_config" && params.Get("section") == "" {
			f.config = f.later
		}
		f.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		if config == nil {
			config = map[string]any{}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"status": true, "config": config})
	}))
	return srv.URL
}

func sabnzbdSecret() *corev1.Secret {
	return &corev1.Secret{
		Name: "sabnzbd-credentials", Namespace: "media",
		Data: map[string][]byte{"api-key": []byte("test-key")},
	}
}

func sabnzbdConfig(addr string) *downloadsv1alpha1.Sabnzbd {
	return &downloadsv1alpha1.Sabnzbd{
		Name: "sabnzbd", Namespace: "media",
		Spec: downloadsv1alpha1.SabnzbdSpec{
			Connection: commonv1alpha1.AppConnection{
				URL:             addr,
				APIKeySecretRef: commonv1alpha1.SecretKeyRef{Name: "sabnzbd-credentials", Key: "api-key"},
			},
		},
	}
}

func runSabnzbd(t *testing.T, cfg *downloadsv1alpha1.Sabnzbd, withSecret bool) {
	t.Helper()
	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme), "adding client-go scheme")
	require.NoError(t, downloadsv1alpha1.AddToScheme(scheme), "adding downloads scheme")
	b := fake.NewClientBuilder().WithScheme(scheme).
		WithStatusSubresource(&downloadsv1alpha1.Sabnzbd{}).WithObjects(cfg)
	if withSecret {
		b = b.WithObjects(sabnzbdSecret())
	}
	c := b.Build()
	r := &SabnzbdReconciler{Client: c, Recorder: events.NewFakeRecorder(50)}
	_, err := r.Reconcile(context.Background(), ctrl.Request{
		Name: "sabnzbd", Namespace: "media",
	})
	require.NoError(t, err, "reconcile")
}

func TestSabnzbdMissingSecretDoesNotContactApp(t *testing.T) {
	app := &fakeSabnzbd{}
	addr := app.serve(t)

	runSabnzbd(t, sabnzbdConfig(addr), false)

	assert.False(t, app.sawMode("version"), "contacted the app despite failing to resolve its API key")
}

func sabnzbdSpec() downloadsv1alpha1.SabnzbdSpec {
	return downloadsv1alpha1.SabnzbdSpec{
		Folders:    &downloadsv1alpha1.SabnzbdFolders{CompleteDir: "/done"},
		Servers:    []downloadsv1alpha1.SabnzbdServer{{Name: "Primary", Host: "news.example.com", Port: 563, SSL: new(true)}},
		Categories: []downloadsv1alpha1.SabnzbdCategory{{Name: "tv", Dir: new("tv"), Priority: "normal"}},
	}
}

// SABnzbd lowercases a category's name when it saves it.
func TestSabnzbdFindsACategoryDeclaredWithCapitals(t *testing.T) {
	spec := downloadsv1alpha1.SabnzbdSpec{Categories: []downloadsv1alpha1.SabnzbdCategory{{Name: "Movies", Dir: new("movies")}}}

	writes := planSabnzbd(map[string]any{}, spec, nil, "")
	require.Len(t, writes, 1)
	assert.Equal(t, "movies", writes[0].name, "ownership is recorded under the name SABnzbd lists")

	stored := map[string]any{"categories": []any{map[string]any{"name": "movies", "dir": "movies"}}}
	assert.Empty(t, planSabnzbd(stored, spec, nil, ""))
}

// SABnzbd only accepts servers and categories addressed by name; the operator
// used to write "servers,0" and "categories,0", which SABnzbd rejected.
func TestSabnzbdPlanWritesServersAndCategoriesByName(t *testing.T) {
	servers := map[string]map[string]string{"Primary": sabnzbdServerValues(sabnzbdSpec().Servers[0])}
	writes := planSabnzbd(map[string]any{}, sabnzbdSpec(), servers, "plan-by-name")

	require.Len(t, writes, 3)
	byName := map[string]sabWrite{}
	for _, w := range writes {
		byName[w.section+"/"+w.name] = w
	}
	assert.Equal(t, "/done", byName["misc/complete_dir"].values["value"])
	assert.Equal(t, "news.example.com", byName["servers/Primary"].values["host"])
	assert.NotContains(t, byName["servers/Primary"].values, "name", "the name is the keyword; sending it as a value renames")
	assert.Equal(t, "tv", byName["categories/tv"].values["dir"])
}

// get_config reports numbers and 0/1 flags typed and the password masked, so a
// matching config needs no writes once the password's digest is remembered.
func TestSabnzbdPlanSkipsWhatAlreadyMatches(t *testing.T) {
	vals := sabnzbdServerValues(sabnzbdSpec().Servers[0])
	vals["password"] = "s3cret"
	servers := map[string]map[string]string{"Primary": vals}
	current := map[string]any{
		"misc": map[string]any{"complete_dir": "/done"},
		"servers": []any{map[string]any{
			"name": "Primary", "host": "news.example.com", "port": float64(563), "ssl": float64(1),
			"password": "**********", "timeout": float64(60),
		}},
		"categories": []any{map[string]any{"name": "tv", "dir": "tv", "priority": float64(0), "order": float64(2)}},
	}

	owner := freshOwner()
	first := planSabnzbd(current, sabnzbdSpec(), servers, owner)
	require.Len(t, first, 1, "only the server, whose masked password cannot be compared")
	assert.Equal(t, "servers", first[0].section)
	secrets.RecordSecrets(owner, first[0].secretKey, first[0].secretDigest)

	assert.Empty(t, planSabnzbd(current, sabnzbdSpec(), servers, owner))

	vals["password"] = "rotated"
	assert.Len(t, planSabnzbd(current, sabnzbdSpec(), servers, owner), 1, "a rotated password must be written")
}

// Observe mode has no record of a masked password it never wrote, so a server
// that otherwise matches is not drift after a restart.
func TestSabnzbdObservePlanDoesNotCountAnUnseenPassword(t *testing.T) {
	vals := sabnzbdServerValues(sabnzbdSpec().Servers[0])
	vals["password"] = "s3cret"
	current := map[string]any{
		"misc": map[string]any{"complete_dir": "/done"},
		"servers": []any{map[string]any{
			"name": "Primary", "host": "news.example.com", "port": float64(563), "ssl": float64(1),
			"password": "**********", "timeout": float64(60),
		}},
		"categories": []any{map[string]any{"name": "tv", "dir": "tv", "priority": float64(0), "order": float64(2)}},
	}
	spec := sabnzbdSpec()
	spec.Reconcile = &commonv1alpha1.ReconcileConfig{DriftPolicy: "Observe"}
	assert.Empty(t, planSabnzbd(current, spec, map[string]map[string]string{"Primary": vals}, "observe-unseen"))
}

func TestSabnzbdObserveReportsDriftWithoutWriting(t *testing.T) {
	app := &fakeSabnzbd{}
	cfg := sabnzbdConfig(app.serve(t))
	cfg.Spec.Categories = []downloadsv1alpha1.SabnzbdCategory{{Name: "tv", Dir: new("tv")}}
	policy := "Observe"
	cfg.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{DriftPolicy: policy}

	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, downloadsv1alpha1.AddToScheme(scheme))
	c := fake.NewClientBuilder().WithScheme(scheme).
		WithStatusSubresource(&downloadsv1alpha1.Sabnzbd{}).WithObjects(cfg, sabnzbdSecret()).Build()
	r := &SabnzbdReconciler{Client: c}
	_, err := r.Reconcile(context.Background(), ctrl.Request{Name: "sabnzbd", Namespace: "media"})
	require.NoError(t, err)

	assert.True(t, app.sawMode("get_config"))
	assert.False(t, app.sawMode("set_config"), "observe must not write")
	var got downloadsv1alpha1.Sabnzbd
	require.NoError(t, c.Get(context.Background(), ctrl.Request{Name: "sabnzbd", Namespace: "media"}.NamespacedName, &got))
	drifted := metav1.Condition{}
	for _, cond := range got.Status.Conditions {
		if cond.Type == "Drifted" {
			drifted = cond
		}
	}
	assert.Equal(t, metav1.ConditionTrue, drifted.Status)
	assert.Equal(t, "DriftDetected", drifted.Reason)
}

// A created server reads back with its password masked; the digest remembered
// at creation keeps the next pass from rewriting it.
func TestSabnzbdPlanRemembersTheCreatedPassword(t *testing.T) {
	vals := sabnzbdServerValues(sabnzbdSpec().Servers[0])
	vals["password"] = "s3cret"
	servers := map[string]map[string]string{"Primary": vals}
	spec := sabnzbdSpec()
	spec.Folders, spec.Categories = nil, nil

	owner := freshOwner()
	created := planSabnzbd(map[string]any{}, spec, servers, owner)
	require.Len(t, created, 1)
	secrets.RecordSecrets(owner, created[0].secretKey, created[0].secretDigest)

	readBack := map[string]any{"servers": []any{map[string]any{
		"name": "Primary", "host": "news.example.com", "port": float64(563), "ssl": float64(1), "password": "**********",
	}}}
	assert.Empty(t, planSabnzbd(readBack, spec, servers, owner))
}

// freshOwner stands in for a config's UID. The remembered password digests
// live for the process, keyed by owner, so a fixed owner would let a repeated
// run (-count) find the record an earlier run left.
func freshOwner() string {
	return "test-" + rand.Text()
}

// SABnzbd reports a misc switch as 0/1 until it is written and true/false after.
func TestSabnzbdPlanTreatsWrittenSwitchesAsSet(t *testing.T) {
	spec := downloadsv1alpha1.SabnzbdSpec{General: &downloadsv1alpha1.SabnzbdGeneral{PreCheck: new(true)}}
	assert.Empty(t, planSabnzbd(map[string]any{"misc": map[string]any{"pre_check": true}}, spec, nil, "switch"))
	assert.Empty(t, planSabnzbd(map[string]any{"misc": map[string]any{"pre_check": float64(1)}}, spec, nil, "switch"))
	assert.Len(t, planSabnzbd(map[string]any{"misc": map[string]any{"pre_check": false}}, spec, nil, "switch"), 1)
}

func TestSabnzbdGeneralValuesCoversEveryField(t *testing.T) {
	contract.AssertEveryFieldEmitted(t, &downloadsv1alpha1.SabnzbdGeneral{}, buildSabnzbdGeneralValues,
		func(g *downloadsv1alpha1.SabnzbdGeneral) {
			g.UnwantedExtensions, g.CleanupList, g.HostWhitelist = []string{"exe"}, []string{"nfo"}, []string{"sabnzbd"}
			g.EncryptedRarAction, g.UnwantedExtensionsAction, g.UnwantedExtensionsMode = "fail", "pause", "allowlist"
		})
}

func TestSabnzbdValuesUseSABnzbdsForms(t *testing.T) {
	got := buildSabnzbdGeneralValues(&downloadsv1alpha1.SabnzbdGeneral{
		FailHopelessJobs:         new(true),
		EncryptedRarAction:       "fail",
		UnwantedExtensions:       []string{"exe", "lnk"},
		UnwantedExtensionsMode:   "blocklist",
		UnwantedExtensionsAction: "pause",
		HistoryRetention:         "days-delete",
		HistoryRetentionNumber:   30,
		Permissions:              new("775"),
	})
	assert.Equal(t, map[string]string{
		"fail_hopeless_jobs":            "1",
		"pause_on_pwrar":                "2",
		"unwanted_extensions":           "exe,lnk",
		"unwanted_extensions_mode":      "0",
		"action_on_unwanted_extensions": "1",
		"history_retention_option":      "days-delete",
		"history_retention_number":      "30",
		"permissions":                   "775",
	}, got)

	server := sabnzbdServerValues(downloadsv1alpha1.SabnzbdServer{
		Host: "news.example.com", Port: 563, SSLVerify: "medium", Optional: new(true), Required: new(false), Timeout: int32(30),
	})
	assert.Equal(t, map[string]string{
		"host": "news.example.com", "port": "563", "ssl_verify": "2", "optional": "1", "required": "0", "timeout": "30",
	}, server)
	assert.Equal(t, map[string]string{"pp": "2"}, sabnzbdCategoryValues(downloadsv1alpha1.SabnzbdCategory{PostProcessing: "unpack"}))
}

// SABnzbd takes a list comma-separated and returns it as an array.
func TestSabnzbdPlanComparesListsAsWritten(t *testing.T) {
	spec := downloadsv1alpha1.SabnzbdSpec{General: &downloadsv1alpha1.SabnzbdGeneral{UnwantedExtensions: []string{"exe", "lnk"}}}
	assert.Empty(t, planSabnzbd(map[string]any{"misc": map[string]any{"unwanted_extensions": []any{"exe", "lnk"}}}, spec, nil, "list"))
	assert.Len(t, planSabnzbd(map[string]any{"misc": map[string]any{"unwanted_extensions": []any{"exe"}}}, spec, nil, "list"), 1)
}

func TestSabnzbdHostWhitelistMustKeepTheOperatorsHost(t *testing.T) {
	for _, tt := range []struct {
		url       string
		whitelist []string
		ok        bool
	}{
		{"http://sabnzbd.media:8080", []string{"sabnzbd.media", "sab.example.com"}, true},
		{"http://sabnzbd.media:8080", []string{"sab.example.com"}, false},
		{"http://sabnzbd.media.svc.cluster.local:8080", []string{"sab.example.com"}, true},
		{"http://sabnzbd.media.svc.cluster.local.:8080", []string{"sab.example.com"}, true},
		{"http://10.0.0.5:8080", []string{"sab.example.com"}, true},
		{"http://localhost:8080", []string{"sab.example.com"}, true},
		{"http://sabnzbd:8080", nil, true},
	} {
		err := sabnzbdHostAllowed(tt.url, tt.whitelist)
		if tt.ok {
			assert.NoError(t, err, tt.url)
		} else {
			assert.ErrorContains(t, err, "must include sabnzbd.media,", tt.url)
		}
	}
}

func TestSabnzbdFolderValuesCoversEveryField(t *testing.T) {
	contract.AssertEveryFieldEmitted(t, &downloadsv1alpha1.SabnzbdFolders{}, buildSabnzbdFolderValues)
}

func TestSabnzbdClearsSettingsDeclaredEmpty(t *testing.T) {
	spec := downloadsv1alpha1.SabnzbdSpec{
		Folders: &downloadsv1alpha1.SabnzbdFolders{NzbBackupDir: new(""), ScriptDir: new("")},
		General: &downloadsv1alpha1.SabnzbdGeneral{
			BandwidthMax: new(""), Permissions: new(""), DownloadFree: new(""), CompleteFree: new(""),
		},
		Servers:    []downloadsv1alpha1.SabnzbdServer{{Name: "Primary", Host: "news", Port: 563, SSLCiphers: new("")}},
		Categories: []downloadsv1alpha1.SabnzbdCategory{{Name: "tv", Dir: new("")}},
	}
	servers := map[string]map[string]string{"Primary": sabnzbdServerValues(spec.Servers[0])}
	stored := func(value string) map[string]any {
		return map[string]any{
			"misc": map[string]any{
				"nzb_backup_dir": value, "script_dir": value, "bandwidth_max": value,
				"permissions": value, "download_free": value, "complete_free": value,
			},
			"servers": []any{map[string]any{
				"name": "Primary", "host": "news", "port": float64(563), "ssl_ciphers": value,
			}},
			"categories": []any{map[string]any{"name": "tv", "dir": value}},
		}
	}

	cleared := map[string]string{}
	for _, w := range planSabnzbd(stored("old"), spec, servers, "clear") {
		for key, value := range w.values {
			if value == "" {
				cleared[w.section+"/"+w.name+"/"+key] = value
			}
		}
	}
	assert.Equal(t, map[string]string{
		"misc/nzb_backup_dir/value": "", "misc/script_dir/value": "", "misc/bandwidth_max/value": "",
		"misc/permissions/value": "", "misc/download_free/value": "", "misc/complete_free/value": "",
		"servers/Primary/ssl_ciphers": "", "categories/tv/dir": "",
	}, cleared)
	assert.Empty(t, planSabnzbd(stored(""), spec, servers, "clear"), "a cleared setting is written again")
}

func runSabnzbdConfig(t *testing.T, cfg *downloadsv1alpha1.Sabnzbd) map[string][]string {
	t.Helper()
	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, downloadsv1alpha1.AddToScheme(scheme))
	c := fake.NewClientBuilder().WithScheme(scheme).
		WithStatusSubresource(&downloadsv1alpha1.Sabnzbd{}).WithObjects(cfg, sabnzbdSecret()).Build()
	r := &SabnzbdReconciler{Client: c, Recorder: events.NewFakeRecorder(50)}
	_, err := r.Reconcile(context.Background(), ctrl.Request{Name: "sabnzbd", Namespace: "media"})
	require.NoError(t, err)
	var got downloadsv1alpha1.Sabnzbd
	if err := c.Get(context.Background(), ctrl.Request{Name: "sabnzbd", Namespace: "media"}.NamespacedName, &got); err != nil {
		return nil
	}
	return got.Status.GetManagedResources()
}

func sabnzbdEntries(names ...string) []any {
	out := make([]any, 0, len(names))
	for _, n := range names {
		out = append(out, map[string]any{"name": n})
	}
	return out
}

func TestSabnzbdPrunesOnlyServersItCreated(t *testing.T) {
	app := &fakeSabnzbd{config: map[string]any{"servers": sabnzbdEntries("old", "kept", "hand-made")}}
	cfg := sabnzbdConfig(app.serve(t))
	cfg.Spec.Servers = []downloadsv1alpha1.SabnzbdServer{{Name: "kept", Host: "news", Port: 563}}
	cfg.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{Prune: new(true)}
	cfg.Status.SetManagedResources(map[string][]string{"servers": {"old", "kept"}})

	managed := runSabnzbdConfig(t, cfg)

	assert.True(t, app.deleted("old"), "an owned server left the spec and was not deleted")
	assert.False(t, app.deleted("hand-made"), "deleted a server the operator did not create")
	assert.False(t, app.deleted("kept"), "deleted a declared server")
	assert.Equal(t, []string{"kept"}, managed["servers"])
}

func TestSabnzbdAServerWithoutItsSecretHoldsBackOnlyServerPrune(t *testing.T) {
	app := &fakeSabnzbd{config: map[string]any{
		"servers": sabnzbdEntries("old"), "categories": sabnzbdEntries("*", "stale"),
	}}
	cfg := sabnzbdConfig(app.serve(t))
	cfg.Spec.Servers = []downloadsv1alpha1.SabnzbdServer{{
		Name: "new", Host: "news", Port: 563, PasswordSecretRef: &commonv1alpha1.SecretKeyRef{Name: "missing", Key: "password"},
	}}
	cfg.Spec.Categories = []downloadsv1alpha1.SabnzbdCategory{{Name: "tv"}}
	cfg.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{Prune: new(true)}
	cfg.Status.SetManagedResources(map[string][]string{"servers": {"old"}, "categories": {"stale"}})

	managed := runSabnzbdConfig(t, cfg)

	assert.False(t, app.deleted("old"), "pruned servers while a declared one couldn't be written")
	assert.True(t, app.deleted("stale"), "a server's missing Secret held back category prune")
	assert.Equal(t, []string{"old"}, managed["servers"])
}

func TestSabnzbdCategoryNameIsLowercasedAsPythonDoes(t *testing.T) {
	for name, want := range map[string]string{
		"Movies":  "movies",
		"İndir":   "i\u0307ndir",
		"ΤΑΙΝΙΕΣ": "ταινιες",
	} {
		assert.Equal(t, want, sabnzbdCategoryName(downloadsv1alpha1.SabnzbdCategory{Name: name}))
	}
}

// Admission compares only ASCII letters without regard to case.
func TestSabnzbdRefusesCategoriesItWouldSaveUnderOneName(t *testing.T) {
	app := &fakeSabnzbd{config: map[string]any{"categories": sabnzbdEntries("*", "stale")}}
	cfg := sabnzbdConfig(app.serve(t))
	cfg.Spec.Servers = []downloadsv1alpha1.SabnzbdServer{{Name: "Primary", Host: "news", Port: 563}}
	cfg.Spec.Categories = []downloadsv1alpha1.SabnzbdCategory{{Name: "Émissions", Dir: new("a")}, {Name: "émissions", Dir: new("b")}}
	cfg.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{Prune: new(true)}
	cfg.Status.SetManagedResources(map[string][]string{"categories": {"stale"}})

	managed := runSabnzbdConfig(t, cfg)

	assert.Empty(t, app.wrote("categories", "émissions", "dir"), "picked one of the two categories")
	assert.False(t, app.deleted("stale"), "pruned categories while two of them conflict")
	assert.Equal(t, map[string][]string{"servers": {"Primary"}, "categories": {"stale"}}, managed,
		"the conflict held back more than the categories")
}

func TestSabnzbdPruneKeepsACategoryDeclaredWithCapitals(t *testing.T) {
	app := &fakeSabnzbd{config: map[string]any{"categories": sabnzbdEntries("*", "movies", "stale")}}
	cfg := sabnzbdConfig(app.serve(t))
	cfg.Spec.Categories = []downloadsv1alpha1.SabnzbdCategory{{Name: "Movies"}}
	cfg.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{Prune: new(true)}
	cfg.Status.SetManagedResources(map[string][]string{"categories": {"movies", "stale"}})

	managed := runSabnzbdConfig(t, cfg)

	assert.False(t, app.deleted("movies"), "deleted a declared category")
	assert.True(t, app.deleted("stale"))
	assert.Equal(t, []string{"movies"}, managed["categories"])
}

func TestSabnzbdRecordsTheServersItCreates(t *testing.T) {
	app := &fakeSabnzbd{}
	cfg := sabnzbdConfig(app.serve(t))
	cfg.Spec.Servers = []downloadsv1alpha1.SabnzbdServer{{Name: "Primary", Host: "news", Port: 563}}

	managed := runSabnzbdConfig(t, cfg)

	assert.Equal(t, []string{"Primary"}, managed["servers"])
}

func TestSabnzbdDoesNotOwnWhatSomeoneAddsDuringThePass(t *testing.T) {
	app := &fakeSabnzbd{
		config: map[string]any{"servers": []any{}, "categories": sabnzbdEntries("*")},
		later:  map[string]any{"servers": sabnzbdEntries("Primary"), "categories": sabnzbdEntries("*", "tv")},
	}
	cfg := sabnzbdConfig(app.serve(t))
	cfg.Spec.Servers = []downloadsv1alpha1.SabnzbdServer{{Name: "Primary", Host: "news", Port: 563}}
	cfg.Spec.Categories = []downloadsv1alpha1.SabnzbdCategory{{Name: "tv", Dir: new("tv")}, {Name: "movies", Dir: new("movies")}}

	managed := runSabnzbdConfig(t, cfg)

	assert.Equal(t, "news", app.wrote("servers", "Primary", "host"), "the added server didn't get its declared settings")
	assert.Equal(t, "tv", app.wrote("categories", "tv", "dir"), "the added category didn't get its declared settings")
	assert.Equal(t, map[string][]string{"categories": {"movies"}}, managed)
}

func TestSabnzbdDeletionPolicyRemovesWhatItCreated(t *testing.T) {
	app := &fakeSabnzbd{config: map[string]any{
		"servers": sabnzbdEntries("old", "hand-made"), "categories": sabnzbdEntries("*", "tv", "movies"),
	}}
	cfg := sabnzbdConfig(app.serve(t))
	policy := reconciler.DeletionPolicyDelete
	cfg.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{DeletionPolicy: policy}
	cfg.Status.SetManagedResources(map[string][]string{"servers": {"old"}, "categories": {"tv"}})
	now := metav1.NewTime(time.Now())
	cfg.DeletionTimestamp = &now
	cfg.Finalizers = []string{reconciler.Finalizer}

	runSabnzbdConfig(t, cfg)

	assert.True(t, app.deleted("old"))
	assert.True(t, app.deleted("tv"))
	assert.False(t, app.deleted("hand-made"), "deleted a server the operator did not create")
	assert.False(t, app.deleted("movies"), "deleted a category the operator did not create")
}

func TestSabnzbdObserveReportsWhatPruneWouldDelete(t *testing.T) {
	app := &fakeSabnzbd{config: map[string]any{"servers": sabnzbdEntries("observe-old")}}
	cfg := sabnzbdConfig(app.serve(t))
	cfg.Spec.Servers = []downloadsv1alpha1.SabnzbdServer{{Name: "kept", Host: "news", Port: 563}}
	observe := "Observe"
	cfg.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{Prune: new(true), DriftPolicy: observe}
	cfg.Status.SetManagedResources(map[string][]string{"servers": {"observe-old"}})
	observed := metrics.DriftObservedTotal.WithLabelValues("sabnzbd", "servers", "observe-old")
	before := testutil.ToFloat64(observed)

	managed := runSabnzbdConfig(t, cfg)

	assert.False(t, app.deleted("observe-old"), "observe mode deleted a server")
	assert.Equal(t, before+1, testutil.ToFloat64(observed))
	assert.Equal(t, []string{"observe-old"}, managed["servers"])
}

// Since SABnzbd 4, auto_sort holds a field and direction; the old "1" sorted nothing.
func TestSabnzbdAutoSortWritesASortOrder(t *testing.T) {
	assert.Equal(t, sabnzbdAgeSort, buildSabnzbdGeneralValues(&downloadsv1alpha1.SabnzbdGeneral{AutoSort: new(true)})["auto_sort"])
	assert.Empty(t, buildSabnzbdGeneralValues(&downloadsv1alpha1.SabnzbdGeneral{AutoSort: new(false)})["auto_sort"])

	spec := downloadsv1alpha1.SabnzbdSpec{General: &downloadsv1alpha1.SabnzbdGeneral{AutoSort: new(true)}}
	assert.Empty(t, planSabnzbd(map[string]any{"misc": map[string]any{"auto_sort": "avg_age asc"}}, spec, nil, "sort"))
	assert.Len(t, planSabnzbd(map[string]any{"misc": map[string]any{"auto_sort": "1"}}, spec, nil, "sort"), 1,
		"the value earlier versions wrote must be corrected")
}

func TestSabnzbdApprisePlanNeverReportsTheOldURL(t *testing.T) {
	current := map[string]any{"apprise": map[string]any{"apprise_urls": "https://example.com/old-credential"}}
	writes := planKeywords(current, "apprise", map[string]string{"apprise_urls": ""})
	require.Len(t, writes, 1)
	w := engine.Writes{Observe: true}
	require.NoError(t, w.ApplyChange(writes[0].report, func() error { t.Fatal("unexpected write"); return nil }))
	plan, _ := w.Differences()
	require.Len(t, plan, 1)
	assert.Equal(t, new(true), plan[0].Sensitive)
	assert.Empty(t, plan[0].Current)
	assert.Empty(t, plan[0].Desired)
	var report engine.Mutation
	w.Observe = false
	w.OnMutation = func(m engine.Mutation) { report = m }
	require.NoError(t, w.ApplyChange(writes[0].report, func() error { return nil }))
	assert.Empty(t, report.ChangedPaths)
	assert.True(t, report.DetailsOmitted)
}

func TestSabnzbdAppriseTurnsOnOnlyTheListedEvents(t *testing.T) {
	values, err := (&SabnzbdReconciler{}).sabnzbdAppriseValues(context.Background(), &downloadsv1alpha1.Sabnzbd{
		Spec: downloadsv1alpha1.SabnzbdSpec{Apprise: &downloadsv1alpha1.SabnzbdApprise{
			Enable: new(true), Events: []string{"complete", "failed", "diskFull"},
		}},
	})
	require.NoError(t, err)
	assert.Equal(t, "1", values["apprise_enable"])
	assert.Equal(t, "1", values["apprise_target_disk_full_enable"])
	assert.Equal(t, "0", values["apprise_target_startup_enable"])
	assert.Equal(t, "0", values["apprise_target_queue_done_enable"])

	current := map[string]any{"apprise": map[string]any{
		"apprise_enable": 0, "apprise_target_complete_enable": 1, "apprise_target_failed_enable": true,
	}}
	writes := planKeywords(current, "apprise", values)
	written := make([]string, 0, len(writes))
	for _, w := range writes {
		written = append(written, w.name)
	}
	assert.Contains(t, written, "apprise_enable")
	assert.NotContains(t, written, "apprise_target_complete_enable", "a switch already on, stored as 1, was rewritten")
	assert.NotContains(t, written, "apprise_target_failed_enable", "a switch already on, read back as true, was rewritten")
}

func TestSabnzbdQuotaValuesUseSABnzbdsForms(t *testing.T) {
	for _, tt := range []struct {
		quota downloadsv1alpha1.SabnzbdQuota
		want  map[string]string
	}{
		{
			downloadsv1alpha1.SabnzbdQuota{Size: "500G", Period: "week", ResetDay: 1, ResetTime: "03:00", Resume: new(true)},
			map[string]string{"quota_size": "500G", "quota_period": "w", "quota_day": "1 03:00", "quota_resume": "1"},
		},
		{downloadsv1alpha1.SabnzbdQuota{Enable: new(false), Size: "500G"}, map[string]string{"quota_size": ""}},
		{downloadsv1alpha1.SabnzbdQuota{Size: "1T", ResetTime: "5:30"}, map[string]string{"quota_size": "1T", "quota_day": "1 5:30"}},
		{downloadsv1alpha1.SabnzbdQuota{Size: "1T", ResetDay: 15}, map[string]string{"quota_size": "1T", "quota_day": "15"}},
		{downloadsv1alpha1.SabnzbdQuota{}, map[string]string{}},
	} {
		assert.Equal(t, tt.want, sabnzbdQuotaValues(tt.quota), "%+v", tt.quota)
	}
}

func TestSabnzbdPlanWritesFoldersBeforeScripts(t *testing.T) {
	spec := downloadsv1alpha1.SabnzbdSpec{
		Folders: &downloadsv1alpha1.SabnzbdFolders{ScriptDir: new("/scripts")},
		General: &downloadsv1alpha1.SabnzbdGeneral{PreQueueScript: "check.sh", EndQueueScript: "done.sh"},
	}
	writes := planSabnzbd(map[string]any{}, spec, nil, "scripts")
	names := make([]string, 0, len(writes))
	for _, w := range writes {
		names = append(names, w.name)
	}
	assert.Equal(t, []string{"script_dir", "end_queue_script", "pre_script"}, names)
}

func TestSabnzbdPlanKeepsTheServersQuota(t *testing.T) {
	spec := sabnzbdSpec()
	spec.Folders, spec.Categories = nil, nil
	servers := map[string]map[string]string{"Primary": sabnzbdServerValues(spec.Servers[0])}
	current := func(quota string) map[string]any {
		return map[string]any{"servers": []any{map[string]any{
			"name": "Primary", "host": "old.example.com", "port": float64(563), "ssl": true, "quota": quota,
		}}}
	}

	writes := planSabnzbd(current("500G"), spec, servers, "quota")
	require.Len(t, writes, 1)
	assert.Equal(t, "500G", writes[0].values["quota"])
	assert.NotContains(t, servers["Primary"], "quota", "the resolved server values were changed")

	writes = planSabnzbd(current(""), spec, servers, "quota")
	require.Len(t, writes, 1)
	assert.NotContains(t, writes[0].values, "quota")
}

func TestSabnzbdServerValuesSendTheCiphers(t *testing.T) {
	vals := sabnzbdServerValues(downloadsv1alpha1.SabnzbdServer{Host: "news", Port: 563, SSLCiphers: new("AES128")})
	assert.Equal(t, "AES128", vals["ssl_ciphers"])
}

func TestSabnzbdPlanLoginRemembersTheMaskedPassword(t *testing.T) {
	owner := freshOwner()
	login := map[string]string{"username": "admin", "password": "s3cret"}

	writes := planLogin(map[string]any{"misc": map[string]any{"username": "", "password": ""}}, login, owner, false)
	require.Len(t, writes, 2)
	assert.Equal(t, "username", writes[0].name)
	assert.Equal(t, "password", writes[1].name)
	assert.Equal(t, "s3cret", writes[1].values["value"])
	secrets.RecordSecrets(owner, writes[1].secretKey, writes[1].secretDigest)

	set := map[string]any{"misc": map[string]any{"username": "admin", "password": "**********"}}
	assert.Empty(t, planLogin(set, login, owner, false))

	login["password"] = "rotated"
	writes = planLogin(set, login, owner, false)
	require.Len(t, writes, 1)
	assert.Equal(t, "rotated", writes[0].values["value"])

	assert.Empty(t, planLogin(set, map[string]string{"username": "admin", "password": "s3cret"}, freshOwner(), true),
		"observe mode counted a password it never saw written")

	writes = planLogin(set, map[string]string{"username": "", "password": ""}, owner, false)
	require.Len(t, writes, 2, "empty values must turn the login off")
	assert.Empty(t, writes[1].values["value"])

	assert.Nil(t, planLogin(set, nil, owner, false))
}

func TestSabnzbdReportsSettingsSABnzbdDidNotKeep(t *testing.T) {
	app := &fakeSabnzbd{config: map[string]any{
		"misc":       map[string]any{"pre_script": "None"},
		"categories": []any{map[string]any{"name": "tv", "dir": "old"}},
	}}
	cfg := sabnzbdConfig(app.serve(t))
	cfg.Spec.General = &downloadsv1alpha1.SabnzbdGeneral{PreQueueScript: "missing.sh"}
	cfg.Spec.Categories = []downloadsv1alpha1.SabnzbdCategory{{Name: "tv", Dir: new("tv")}}

	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, downloadsv1alpha1.AddToScheme(scheme))
	c := fake.NewClientBuilder().WithScheme(scheme).
		WithStatusSubresource(&downloadsv1alpha1.Sabnzbd{}).WithObjects(cfg, sabnzbdSecret()).Build()
	r := &SabnzbdReconciler{Client: c, Recorder: events.NewFakeRecorder(50)}
	_, err := r.Reconcile(context.Background(), ctrl.Request{Name: "sabnzbd", Namespace: "media"})
	require.NoError(t, err)

	writes := map[string]int{}
	app.mu.Lock()
	for _, call := range app.calls {
		if call.Get("mode") == "set_config" {
			writes[call.Get("keyword")]++
		}
	}
	app.mu.Unlock()
	assert.Equal(t, 1, writes["pre_script"], "a setting SABnzbd refused was written again")
	assert.Equal(t, 2, writes["tv"], "a category must be written again, as a fresh SABnzbd drops the first write")

	var got downloadsv1alpha1.Sabnzbd
	require.NoError(t, c.Get(context.Background(), ctrl.Request{Name: "sabnzbd", Namespace: "media"}.NamespacedName, &got))
	var ready metav1.Condition
	for _, cond := range got.Status.Conditions {
		if cond.Type == "Ready" {
			ready = cond
		}
	}
	assert.Equal(t, metav1.ConditionFalse, ready.Status)
	assert.Contains(t, ready.Message, "settings(misc.pre_script): SABnzbd didn't keep the value written")
}

func TestBoolTo01(t *testing.T) {
	tests := []struct {
		name string
		b    bool
		want string
	}{
		{"true", true, "1"},
		{"false", false, "0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, boolTo01(tt.b))
		})
	}
}
