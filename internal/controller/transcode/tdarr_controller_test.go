package transcode

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	transcodev1alpha1 "github.com/kyleseneker/arrchitect/api/transcode/v1alpha1"
	"github.com/kyleseneker/arrchitect/internal/controller/reconciler"
	"github.com/kyleseneker/arrchitect/internal/metrics"
	"github.com/kyleseneker/arrchitect/internal/testnet"
)

const (
	conditionTrue = "True"
	modeGetAll    = "getAll"
)

// fakeTdarr serves the cruddb endpoint Tdarr uses for every collection, plus
// status and node listing. Requests are recorded with their cruddb operation so
// insert-vs-update can be told apart.
type fakeTdarr struct {
	mu       sync.Mutex
	ops      []string
	docFound bool
	// stored, when set, is what getById returns for a found document.
	stored map[string]any

	// vars is what VariablesJSONDB returns for getAll, and writes records every
	// call made against that collection so the variable sync can be asserted.
	vars   []map[string]any
	writes []varWrite
	// libWrites records every insert and update of a library document.
	libWrites []varWrite
	// settingsWrites records every write to the global settings document.
	settingsWrites []varWrite
}

type varWrite struct {
	mode  string
	docID string
	obj   map[string]any
}

func (f *fakeTdarr) ranOp(op string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Contains(f.ops, op)
}

func (f *fakeTdarr) varWrites() []varWrite {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]varWrite(nil), f.writes...)
}

func (f *fakeTdarr) serve(t *testing.T) string {
	t.Helper()
	srv := testnet.Serve(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch r.URL.Path {
		case "/api/v2/status":
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "ok"})
		case "/api/v2/get-nodes":
			_ = json.NewEncoder(w).Encode(map[string]any{})
		case "/api/v2/cruddb":
			var body struct {
				Data struct {
					Collection string         `json:"collection"`
					Mode       string         `json:"mode"`
					DocID      string         `json:"docID"`
					Obj        map[string]any `json:"obj"`
				} `json:"data"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			f.mu.Lock()
			f.ops = append(f.ops, body.Data.Mode)
			found := f.docFound
			if body.Data.Collection == "LibrarySettingsJSONDB" && (body.Data.Mode == "insert" || body.Data.Mode == "update") {
				f.libWrites = append(f.libWrites, varWrite{mode: body.Data.Mode, docID: body.Data.DocID, obj: body.Data.Obj})
			}
			if body.Data.Collection == "SettingsGlobalJSONDB" && (body.Data.Mode == "insert" || body.Data.Mode == "update") {
				f.settingsWrites = append(f.settingsWrites, varWrite{mode: body.Data.Mode, docID: body.Data.DocID, obj: body.Data.Obj})
			}
			if body.Data.Collection == variablesCollection {
				if body.Data.Mode != modeGetAll {
					f.writes = append(f.writes, varWrite{mode: body.Data.Mode, docID: body.Data.DocID, obj: body.Data.Obj})
				}
				if body.Data.Mode == modeGetAll {
					vars := append([]map[string]any(nil), f.vars...)
					f.mu.Unlock()
					_ = json.NewEncoder(w).Encode(vars)
					return
				}
			}
			f.mu.Unlock()

			if body.Data.Mode == modeGetAll {
				_ = json.NewEncoder(w).Encode([]map[string]any{})
				return
			}

			if body.Data.Mode == "getById" {
				if !found {
					_ = json.NewEncoder(w).Encode(map[string]any{})
					return
				}
				doc := map[string]any{"_id": "lib1", "name": "Movies"}
				if f.stored != nil {
					doc = f.stored
				}
				_ = json.NewEncoder(w).Encode(doc)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
		default:
			f.mu.Lock()
			f.ops = append(f.ops, r.URL.Path)
			f.mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{})
		}
	}))
	return srv.URL
}

// variables is a library's variables from name and value pairs.
func variables(pairs ...string) []commonv1alpha1.ConfigField {
	var out []commonv1alpha1.ConfigField
	for i := 0; i+1 < len(pairs); i += 2 {
		raw, _ := json.Marshal(pairs[i+1])
		out = append(out, commonv1alpha1.ConfigField{Name: pairs[i], Value: &commonv1alpha1.FieldValue{Raw: raw}})
	}
	return out
}

func tdarrSecret() *corev1.Secret {
	return &corev1.Secret{
		Name: "tdarr-credentials", Namespace: "media",
		Data: map[string][]byte{"api-key": []byte("test-key"), "discord": []byte("https://discord.example/hook")},
	}
}

func tdarrConfig(url string) *transcodev1alpha1.Tdarr {
	return &transcodev1alpha1.Tdarr{
		Name: "tdarr", Namespace: "media",
		Spec: transcodev1alpha1.TdarrSpec{
			Connection: commonv1alpha1.AppConnection{
				URL:             url,
				APIKeySecretRef: commonv1alpha1.SecretKeyRef{Name: "tdarr-credentials", Key: "api-key"},
			},
		},
	}
}

func runTdarr(t *testing.T, cfg *transcodev1alpha1.Tdarr, withSecret bool) client.Client {
	t.Helper()
	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme), "adding client-go scheme")
	require.NoError(t, transcodev1alpha1.AddToScheme(scheme), "adding transcode scheme")
	b := fake.NewClientBuilder().WithScheme(scheme).
		WithStatusSubresource(&transcodev1alpha1.Tdarr{}).WithObjects(cfg)
	if withSecret {
		b = b.WithObjects(tdarrSecret())
	}
	c := b.Build()
	r := &TdarrReconciler{Client: c, Recorder: events.NewFakeRecorder(50)}
	_, err := r.Reconcile(context.Background(), ctrl.Request{
		Name: "tdarr", Namespace: "media",
	})
	require.NoError(t, err, "reconcile")
	return c
}

func tdarrReadyStatus(t *testing.T, c client.Client) string {
	t.Helper()
	var cfg transcodev1alpha1.Tdarr
	require.NoError(t, c.Get(context.Background(), types.NamespacedName{Name: "tdarr", Namespace: "media"}, &cfg), "fetching config")
	for _, cond := range cfg.Status.Conditions {
		if cond.Type == "Ready" {
			return string(cond.Status)
		}
	}
	return ""
}

// Libraries are upserted by ID: absent means insert.
func TestTdarrInsertsMissingLibrary(t *testing.T) {
	app := &fakeTdarr{docFound: false}
	url := app.serve(t)

	cfg := tdarrConfig(url)
	cfg.Spec.Libraries = []transcodev1alpha1.TdarrLibrary{{ID: "lib1", Name: "Movies", Folder: "/media/movies"}}
	c := runTdarr(t, cfg, true)

	assert.True(t, app.ranOp("insert"), "missing library was never inserted")
	assert.Equal(t, conditionTrue, tdarrReadyStatus(t, c), "Ready")
}

// Present means update, not a second insert that would duplicate the library.
func TestTdarrUpdatesExistingLibrary(t *testing.T) {
	app := &fakeTdarr{docFound: true}
	url := app.serve(t)

	cfg := tdarrConfig(url)
	cfg.Spec.Libraries = []transcodev1alpha1.TdarrLibrary{{ID: "lib1", Name: "Movies", Folder: "/media/movies"}}
	runTdarr(t, cfg, true)

	require.True(t, app.ranOp("getById"), "reconcile never looked the library up, so the insert check is meaningless")
	assert.False(t, app.ranOp("insert"), "inserted a library that already existed")
}

// Updating on every pass rewrote each library every few minutes. A stored
// document that already holds every declared value, plus Tdarr's own keys,
// must be left alone.
func TestTdarrLeavesAMatchingLibraryAlone(t *testing.T) {
	lib := transcodev1alpha1.TdarrLibrary{ID: "lib1", Name: "Movies", Folder: "/media/movies"}
	raw, err := json.Marshal(buildTdarrLibraryDoc(lib))
	require.NoError(t, err)
	var stored map[string]any
	require.NoError(t, json.Unmarshal(raw, &stored))
	stored["totalTranscodeCount"] = float64(12)
	app := &fakeTdarr{docFound: true, stored: stored}

	cfg := tdarrConfig(app.serve(t))
	cfg.Spec.Libraries = []transcodev1alpha1.TdarrLibrary{lib}
	runTdarr(t, cfg, true)

	require.True(t, app.ranOp("getById"))
	assert.False(t, app.ranOp("update"), "an unchanged library was rewritten")
	assert.False(t, app.ranOp("insert"))
}

// Tdarr stores flow node positions one unit in the last place off what it was
// sent, so a flow exported from its UI never compared equal and was rewritten
// on every pass.
func TestTdarrLeavesAFlowItStoredAlone(t *testing.T) {
	flow := transcodev1alpha1.TdarrFlow{
		ID: "flow1", Name: "Prep",
		FlowPlugins: []runtime.RawExtension{{Raw: []byte(`{"id":"n1","pluginName":"inputFile","position":{"x":941.5713266286093,"y":-1336.7017814032133}}`)}},
		FlowEdges:   []runtime.RawExtension{},
	}
	app := &fakeTdarr{docFound: true, stored: map[string]any{
		"_id": "flow1", "name": "Prep", "flowEdges": []any{},
		"flowPlugins": []any{map[string]any{
			"id": "n1", "pluginName": "inputFile",
			"position": map[string]any{"x": 941.5713266286092, "y": -1336.701781403213},
		}},
	}}

	cfg := tdarrConfig(app.serve(t))
	cfg.Spec.Flows = []transcodev1alpha1.TdarrFlow{flow}
	runTdarr(t, cfg, true)

	require.True(t, app.ranOp("getById"))
	assert.False(t, app.ranOp("update"), "a flow Tdarr already stores was rewritten")
}

func TestTdarrMissingSecretDoesNotContactApp(t *testing.T) {
	app := &fakeTdarr{}
	url := app.serve(t)

	c := runTdarr(t, tdarrConfig(url), false)

	assert.False(t, app.ranOp("/api/v2/status"), "contacted the app despite failing to resolve its API key")
	assert.NotEqual(t, conditionTrue, tdarrReadyStatus(t, c), "Ready = True despite a missing secret")
}

// A library with no flow attached scans and then does nothing, so flowId must
// reach Tdarr's library document.
func TestLibraryDocCarriesFlowAttachment(t *testing.T) {
	lib := transcodev1alpha1.TdarrLibrary{
		ID: "movies", Name: "Movies", Folder: "/data/media/movies",
		FlowID: "strip-tracks", PluginStack: []string{"Tdarr_Plugin_MC93_Migz4CleanSubs"},
	}
	got := buildTdarrLibraryDoc(lib)
	assert.Equal(t, "strip-tracks", got["flowId"], "flowId missing from library doc")
	assert.Contains(t, got, "pluginIDs", "the plugin stack is missing from the library doc")
}

// Community flows read library variables as {{{args.variables.user.<name>}}},
// so they must land under the user namespace, not at the top level.
func TestLibraryVariablesNestUnderUser(t *testing.T) {
	lib := transcodev1alpha1.TdarrLibrary{
		ID: "movies", Name: "Movies",
		Variables: variables("audio_language", "eng", "do_audio_clean", "true"),
	}
	got := buildTdarrLibraryDoc(lib)

	vars, ok := got["variables"].(map[string]any)
	require.True(t, ok, "variables missing from library doc: %v", got)
	user, ok := vars["user"].(map[string]any)
	require.True(t, ok, "variables must nest under \"user\"; flows read args.variables.user.*, got %v", vars)
	assert.Equal(t, "eng", user["audio_language"], "unexpected user variables")
	assert.Equal(t, "true", user["do_audio_clean"], "unexpected user variables")
}

func TestAlwaysOnScheduleNamesEachHourAsTdarrDoes(t *testing.T) {
	schedule := alwaysOnSchedule()
	require.Len(t, schedule, 7*24)
	assert.Equal(t, map[string]any{"_id": "Sun:00-01", "checked": true}, schedule[0])
	assert.Equal(t, map[string]any{"_id": "Sun:23-00", "checked": true}, schedule[23])
	assert.Equal(t, map[string]any{"_id": "Sat:23-00", "checked": true}, schedule[len(schedule)-1])
}

// A new library processes every hour; an existing library keeps the schedule
// set in Tdarr, since an update only carries the declared fields.
func TestOnlyANewLibraryGetsTheAlwaysOnScheduleAndNoIgnoredFolders(t *testing.T) {
	for _, found := range []bool{false, true} {
		app := &fakeTdarr{docFound: found, stored: map[string]any{"_id": "movies", "name": "Old name"}}
		cfg := tdarrConfig(app.serve(t))
		cfg.Spec.Libraries = []transcodev1alpha1.TdarrLibrary{{ID: "movies", Name: "Movies", Folder: "/media/movies"}}
		runTdarr(t, cfg, true)

		app.mu.Lock()
		writes := append([]varWrite(nil), app.libWrites...)
		app.mu.Unlock()
		require.Len(t, writes, 1)
		if found {
			assert.Equal(t, "update", writes[0].mode)
			assert.NotContains(t, writes[0].obj, "schedule", "an update reset the schedule set in Tdarr")
			assert.NotContains(t, writes[0].obj, "foldersToIgnore", "an update reset the folders ignored in Tdarr")
		} else {
			assert.Equal(t, "insert", writes[0].mode)
			assert.Len(t, writes[0].obj["schedule"], 7*24)
			assert.Equal(t, "", writes[0].obj["foldersToIgnore"], "Tdarr's scanner splits foldersToIgnore")
		}
	}
}

// Tdarr runs a library's classic plugins from pluginIDs; a pluginStack key is
// stored but never read.
func TestPluginStackIsWrittenAsPluginIDs(t *testing.T) {
	got := buildTdarrLibraryDoc(transcodev1alpha1.TdarrLibrary{
		ID: "movies", Name: "Movies", PluginStack: []string{"Tdarr_Plugin_MC93_MigzImageRemoval", "Tdarr_Plugin_lmg1_Reorder_Streams"},
	})
	assert.NotContains(t, got, "pluginStack")
	assert.Equal(t, []any{
		map[string]any{"_id": "plugin1", "id": "Tdarr_Plugin_MC93_MigzImageRemoval", "checked": true, "source": "Community",
			"priority": 0, "InputsDB": map[string]any{}},
		map[string]any{"_id": "plugin2", "id": "Tdarr_Plugin_lmg1_Reorder_Streams", "checked": true, "source": "Community",
			"priority": 1, "InputsDB": map[string]any{}},
	}, got["pluginIDs"])

	got = buildTdarrLibraryDoc(transcodev1alpha1.TdarrLibrary{ID: "movies", Name: "Movies", PluginStack: []string{}})
	assert.Equal(t, []any{}, got["pluginIDs"], "an empty list removes the plugins")
	got = buildTdarrLibraryDoc(transcodev1alpha1.TdarrLibrary{ID: "movies", Name: "Movies"})
	assert.NotContains(t, got, "pluginIDs", "a stack left out keeps what Tdarr has")
}

func TestLibraryDocCarriesFoldersToIgnore(t *testing.T) {
	got := buildTdarrLibraryDoc(transcodev1alpha1.TdarrLibrary{
		ID: "movies", Name: "Movies", FoldersToIgnore: new("extras,featurettes"),
	})
	assert.Equal(t, "extras,featurettes", got["foldersToIgnore"], "foldersToIgnore not carried through")
}

func TestTdarrClearsWhatIsSetEmpty(t *testing.T) {
	app := &fakeTdarr{docFound: true, stored: map[string]any{
		"_id": "movies", "name": "Movies", "folder": "/media/movies", "foldersToIgnore": "extras", "filterResolutionsSkip": "480p",
		"filterCodecsSkip": "hevc", "filterContainersSkip": "iso", "notificationsCustomText": "home",
	}}
	cfg := tdarrConfig(app.serve(t))
	cfg.Spec.Libraries = []transcodev1alpha1.TdarrLibrary{{
		ID: "movies", Name: "Movies", Folder: "/media/movies", FoldersToIgnore: new(""), FilterResolutionsSkip: new(""),
		FilterCodecsSkip: new(""),
	}}
	cfg.Spec.Settings = &transcodev1alpha1.TdarrSettings{NotificationsCustomText: new("")}

	c := runTdarr(t, cfg, true)

	require.Equal(t, conditionTrue, tdarrReadyStatus(t, c))
	app.mu.Lock()
	defer app.mu.Unlock()
	require.Len(t, app.libWrites, 1)
	sent := app.libWrites[0].obj
	for _, key := range []string{"foldersToIgnore", "filterResolutionsSkip", "filterCodecsSkip"} {
		assert.Equal(t, "", sent[key], key)
	}
	assert.NotContains(t, sent, "filterContainersSkip", "a filter that was left out was sent")
	require.Len(t, app.settingsWrites, 1)
	assert.Equal(t, map[string]any{"notificationsCustomText": ""}, app.settingsWrites[0].obj)
}

func TestTdarrClearsAFlowDescriptionSetEmpty(t *testing.T) {
	app := &fakeTdarr{docFound: true, stored: map[string]any{
		"_id": "flow1", "name": "Prep", "description": "old", "flowPlugins": []any{}, "flowEdges": []any{},
	}}
	cfg := tdarrConfig(app.serve(t))
	cfg.Spec.Flows = []transcodev1alpha1.TdarrFlow{{
		ID: "flow1", Name: "Prep", FlowPlugins: []runtime.RawExtension{}, FlowEdges: []runtime.RawExtension{},
	}}
	runTdarr(t, cfg, true)
	assert.False(t, app.ranOp("update"), "a description that was left out was changed")

	cfg = tdarrConfig(cfg.Spec.Connection.URL)
	cfg.Spec.Flows = []transcodev1alpha1.TdarrFlow{{
		ID: "flow1", Name: "Prep", Description: new(""), FlowPlugins: []runtime.RawExtension{}, FlowEdges: []runtime.RawExtension{},
	}}
	runTdarr(t, cfg, true)
	assert.True(t, app.ranOp("update"), "the description wasn't cleared")
}

// Flows read library variables as args.userVariables.library.<key>, which Tdarr
// serves from VariablesJSONDB. A variable written only onto the library document
// reaches the flow as undefined, which fails the flow at the first plugin to
// parse it.
func TestLibraryVariablesSyncToVariablesCollection(t *testing.T) {
	app := &fakeTdarr{docFound: true}
	url := app.serve(t)

	cfg := tdarrConfig(url)
	cfg.Spec.Libraries = []transcodev1alpha1.TdarrLibrary{{
		ID: "movies", Name: "Movies", Folder: "/data/media/movies",
		Variables: variables("bitrate_1080p", "2500"),
	}}
	runTdarr(t, cfg, true)

	writes := app.varWrites()
	require.Len(t, writes, 1, "expected one variable write")
	w := writes[0]
	assert.Equal(t, "insert", w.mode, "missing variable must be inserted")
	assert.Equal(t, "bitrate_1080p", w.obj["key"], "unexpected variable document: %v", w.obj)
	assert.Equal(t, "2500", w.obj["value"], "unexpected variable document: %v", w.obj)
	assert.Equal(t, "library:movies", w.obj["type"], "variable must be scoped to the library")
}

func TestLibraryVariableFromASecretIsWrittenAsItsValue(t *testing.T) {
	app := &fakeTdarr{docFound: true}
	cfg := tdarrConfig(app.serve(t))
	cfg.Spec.Libraries = []transcodev1alpha1.TdarrLibrary{{
		ID: "movies", Name: "Movies", Folder: "/data/media/movies",
		Variables: []commonv1alpha1.ConfigField{{Name: "notify_url", ValueFrom: commonv1alpha1.ValueSource{
			SecretKeyRef: commonv1alpha1.SecretKeyRef{Name: "tdarr-credentials", Key: "discord"},
		}}},
	}}
	runTdarr(t, cfg, true)

	writes := app.varWrites()
	require.Len(t, writes, 1)
	assert.Equal(t, "notify_url", writes[0].obj["key"])
	assert.Equal(t, "https://discord.example/hook", writes[0].obj["value"])
}

// A variable whose Secret is missing holds back only that library's variables,
// so none of them is written or pruned.
func TestLibraryVariableWithoutItsSecretLeavesTheVariablesAlone(t *testing.T) {
	app := &fakeTdarr{docFound: true}
	cfg := tdarrConfig(app.serve(t))
	cfg.Spec.Libraries = []transcodev1alpha1.TdarrLibrary{{
		ID: "movies", Name: "Movies", Folder: "/data/media/movies",
		Variables: append(variables("bitrate_1080p", "2500"), commonv1alpha1.ConfigField{
			Name: "notify_url", ValueFrom: commonv1alpha1.ValueSource{
				SecretKeyRef: commonv1alpha1.SecretKeyRef{Name: "tdarr-credentials", Key: "missing"},
			},
		}),
	}}
	c := runTdarr(t, cfg, true)

	assert.Empty(t, app.varWrites())
	ready := tdarrConditionOf(t, c, "Ready")
	assert.Equal(t, metav1.ConditionFalse, ready.Status)
	assert.Contains(t, ready.Message, `notify_url`)
}

func TestLibraryVariablesUpdateChangedValueOnly(t *testing.T) {
	app := &fakeTdarr{docFound: true, vars: []map[string]any{
		{"_id": "v1", "key": "bitrate_1080p", "value": "2500", "type": "library:movies"},
		{"_id": "v2", "key": "v_cq", "value": "20", "type": "library:movies"},
	}}
	url := app.serve(t)

	cfg := tdarrConfig(url)
	cfg.Spec.Libraries = []transcodev1alpha1.TdarrLibrary{{
		ID: "movies", Name: "Movies", Folder: "/data/media/movies",
		Variables: variables("bitrate_1080p", "2500", "v_cq", "22"),
	}}
	runTdarr(t, cfg, true)

	writes := app.varWrites()
	require.Len(t, writes, 1, "only the changed variable should be written")
	assert.Equal(t, "update", writes[0].mode, "expected update of v2")
	assert.Equal(t, "v2", writes[0].docID, "expected update of v2")
	assert.Equal(t, "22", writes[0].obj["value"], "new value not written: %v", writes[0].obj)
}

// A variable the operator created that leaves the spec is deleted under prune,
// so a flow stops reading a value that is no longer in git. One added by hand
// in Tdarr is never the operator's to delete.
func TestLibraryVariablesPruneOnlyWhatTheOperatorCreated(t *testing.T) {
	app := &fakeTdarr{docFound: true, vars: []map[string]any{
		{"_id": "v1", "key": "bitrate_1080p", "value": "2500", "type": "library:movies"},
		{"_id": "v9", "key": "stale_key", "value": "x", "type": "library:movies"},
		{"_id": "v8", "key": "hand_made", "value": "x", "type": "library:movies"},
		{"_id": "v7", "key": "other_lib", "value": "x", "type": "library:tv"},
	}}
	url := app.serve(t)

	cfg := tdarrConfig(url)
	cfg.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{Prune: new(true)}
	cfg.Spec.Libraries = []transcodev1alpha1.TdarrLibrary{{
		ID: "movies", Name: "Movies", Folder: "/data/media/movies",
		Variables: variables("bitrate_1080p", "2500"),
	}}
	cfg.Status.SetManagedResources(map[string][]string{variablesResource: {"movies/bitrate_1080p", "movies/stale_key"}})
	c := runTdarr(t, cfg, true)

	writes := app.varWrites()
	require.Len(t, writes, 1, "expected a single removal")
	assert.Equal(t, "removeOne", writes[0].mode, "expected stale_key (v9) removed")
	assert.Equal(t, "v9", writes[0].docID, "expected stale_key (v9) removed")
	assert.Equal(t, []string{"movies/bitrate_1080p"}, tdarrManaged(t, c)[variablesResource], "a pruned variable is still recorded as owned")
}

func TestLibraryVariablesNeverPruneAListedVariableWithoutAValue(t *testing.T) {
	app := &fakeTdarr{docFound: true, vars: []map[string]any{
		{"_id": "v1", "key": "bitrate_1080p", "value": "2500", "type": "library:movies"},
	}}
	cfg := tdarrConfig(app.serve(t))
	cfg.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{Prune: new(true)}
	cfg.Spec.Libraries = []transcodev1alpha1.TdarrLibrary{{
		ID: "movies", Name: "Movies", Folder: "/data/media/movies",
		Variables: append(variables("crf", "20"), commonv1alpha1.ConfigField{Name: "bitrate_1080p"}),
	}}
	cfg.Status.SetManagedResources(map[string][]string{variablesResource: {"movies/bitrate_1080p"}})

	runTdarr(t, cfg, true)

	for _, w := range app.varWrites() {
		assert.NotEqual(t, "removeOne", w.mode, "a variable the library still lists was deleted")
	}
}

// Without prune nothing is deleted, as for every other resource: prune
// defaults to false.
func TestLibraryVariablesKeptWithoutPrune(t *testing.T) {
	app := &fakeTdarr{docFound: true, vars: []map[string]any{
		{"_id": "v1", "key": "bitrate_1080p", "value": "2500", "type": "library:movies"},
		{"_id": "v9", "key": "stale_key", "value": "x", "type": "library:movies"},
	}}
	url := app.serve(t)

	cfg := tdarrConfig(url)
	cfg.Spec.Libraries = []transcodev1alpha1.TdarrLibrary{{
		ID: "movies", Name: "Movies", Folder: "/data/media/movies",
		Variables: variables("bitrate_1080p", "2500"),
	}}
	cfg.Status.SetManagedResources(map[string][]string{variablesResource: {"movies/stale_key"}})
	runTdarr(t, cfg, true)

	assert.Empty(t, app.varWrites(), "deleted a variable with prune off")
}

// Only a variable the operator inserts becomes its own to prune later.
func TestLibraryVariablesRecordWhatTheyCreate(t *testing.T) {
	app := &fakeTdarr{docFound: true, vars: []map[string]any{
		{"_id": "v1", "key": "adopted", "value": "1", "type": "library:movies"},
	}}
	url := app.serve(t)

	cfg := tdarrConfig(url)
	cfg.Spec.Libraries = []transcodev1alpha1.TdarrLibrary{{
		ID: "movies", Name: "Movies", Folder: "/data/media/movies",
		Variables: variables("adopted", "1", "created", "2"),
	}}
	c := runTdarr(t, cfg, true)

	assert.Equal(t, []string{"movies/created"}, tdarrManaged(t, c)[variablesResource])
}

func TestTdarrDeletionPolicyRemovesTheVariablesItCreated(t *testing.T) {
	app := &fakeTdarr{docFound: true, vars: []map[string]any{
		{"_id": "v1", "key": "created", "value": "1", "type": "library:movies"},
		{"_id": "v2", "key": "hand_made", "value": "x", "type": "library:movies"},
		{"_id": "v3", "key": "created", "value": "1", "type": "library:tv"},
	}}
	cfg := tdarrConfig(app.serve(t))
	policy := reconciler.DeletionPolicyDelete
	cfg.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{DeletionPolicy: policy}
	cfg.Status.SetManagedResources(map[string][]string{variablesResource: {"movies/created", "tv/created"}})
	now := metav1.NewTime(time.Now())
	cfg.DeletionTimestamp = &now
	cfg.Finalizers = []string{reconciler.Finalizer}

	runTdarr(t, cfg, true)

	removed := make([]string, 0, 2)
	for _, w := range app.varWrites() {
		if w.mode == "removeOne" {
			removed = append(removed, w.docID)
		}
	}
	assert.ElementsMatch(t, []string{"v1", "v3"}, removed)
}

func tdarrManaged(t *testing.T, c client.Client) map[string][]string {
	t.Helper()
	var cfg transcodev1alpha1.Tdarr
	require.NoError(t, c.Get(context.Background(), types.NamespacedName{Name: "tdarr", Namespace: "media"}, &cfg), "fetching config")
	return cfg.Status.GetManagedResources()
}

func TestLibraryDocDecisionMode(t *testing.T) {
	got := buildTdarrLibraryDoc(transcodev1alpha1.TdarrLibrary{
		ID: "movies", Name: "Movies", DecisionMode: "flows",
	})
	dm, ok := got["decisionMaker"].(map[string]any)
	require.True(t, ok, "decisionMaker missing: %v", got)
	assert.Equal(t, true, dm["settingsFlows"], "flows mode not selected")
	assert.Equal(t, false, dm["settingsPlugin"], "flows mode not selected")

	got = buildTdarrLibraryDoc(transcodev1alpha1.TdarrLibrary{ID: "movies", Name: "Movies"})
	assert.NotContains(t, got, "decisionMaker", "decisionMaker must be omitted when unset")
}

func TestLibraryDocHealthCheckMode(t *testing.T) {
	got := buildTdarrLibraryDoc(transcodev1alpha1.TdarrLibrary{
		ID: "movies", Name: "Movies", HealthCheckMode: "thorough",
	})
	assert.Equal(t, true, got["ffmpegscan"], "thorough must select ffmpegscan")
	assert.Equal(t, false, got["handbrakescan"], "thorough must select ffmpegscan")

	got = buildTdarrLibraryDoc(transcodev1alpha1.TdarrLibrary{
		ID: "movies", Name: "Movies", HealthCheckMode: "quick",
	})
	assert.Equal(t, true, got["handbrakescan"], "quick must select handbrakescan")
	assert.Equal(t, false, got["ffmpegscan"], "quick must select handbrakescan")
}

func observedTdarr(url string, lib transcodev1alpha1.TdarrLibrary) *transcodev1alpha1.Tdarr {
	cfg := tdarrConfig(url)
	cfg.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{DriftPolicy: "Observe"}
	cfg.Spec.Libraries = []transcodev1alpha1.TdarrLibrary{lib}
	return cfg
}

func tdarrConditionOf(t *testing.T, c client.Client, conditionType string) metav1.Condition {
	t.Helper()
	var cfg transcodev1alpha1.Tdarr
	require.NoError(t, c.Get(context.Background(), types.NamespacedName{Name: "tdarr", Namespace: "media"}, &cfg))
	i := slices.IndexFunc(cfg.Status.Conditions, func(c metav1.Condition) bool { return c.Type == conditionType })
	require.GreaterOrEqual(t, i, 0, "no %s condition", conditionType)
	return cfg.Status.Conditions[i]
}

// A missing library and its variable are drift; observe mode reads them
// through cruddb but never inserts.
func TestTdarrObserveReportsMissingLibraryWithoutWriting(t *testing.T) {
	app := &fakeTdarr{docFound: false}
	lib := transcodev1alpha1.TdarrLibrary{
		ID: "lib1", Name: "Movies", Folder: "/media/movies", Variables: variables("codec", "hevc"),
	}
	c := runTdarr(t, observedTdarr(app.serve(t), lib), true)

	require.True(t, app.ranOp("getById"), "observe never read the library")
	for _, op := range []string{"insert", "update", "removeOne"} {
		assert.False(t, app.ranOp(op), "observe mode ran %s", op)
	}
	assert.Equal(t, "DriftDetected", tdarrConditionOf(t, c, "Drifted").Reason)
}

func TestTdarrObserveMatchesAStoredLibrary(t *testing.T) {
	lib := transcodev1alpha1.TdarrLibrary{ID: "lib1", Name: "Movies", Folder: "/media/movies"}
	app := &fakeTdarr{docFound: true, stored: mustJSONObject(t, buildTdarrLibraryDoc(lib))}
	c := runTdarr(t, observedTdarr(app.serve(t), lib), true)

	assert.False(t, app.ranOp("update"))
	ready := tdarrConditionOf(t, c, "Ready")
	assert.Equal(t, metav1.ConditionTrue, ready.Status, ready.Message)
	assert.Equal(t, "Observed", ready.Reason)
	drifted := tdarrConditionOf(t, c, "Drifted")
	assert.Equal(t, metav1.ConditionFalse, drifted.Status, drifted.Message)
}

func mustJSONObject(t *testing.T, v any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(v)
	require.NoError(t, err)
	var out map[string]any
	require.NoError(t, json.Unmarshal(raw, &out))
	return out
}

// specFieldToDocKeys maps each TdarrLibrary field to the key(s) it must produce in
// Tdarr's library document. Tdarr accepts unknown keys and ignores missing ones
// while still answering 200, so an unmapped field is silently inert.
var specFieldToDocKeys = map[string][]string{
	"ID":                   {"_id"},
	"Name":                 {"name"},
	"Folder":               {"folder"},
	"Cache":                {"cache"},
	"Container":            {"container"},
	"ContainerFilter":      {"containerFilter"},
	"FoldersToIgnore":      {"foldersToIgnore"},
	"FolderWatching":       {"folderWatching"},
	"ProcessLibrary":       {"processLibrary"},
	"ProcessTranscodes":    {"processTranscodes"},
	"ProcessHealthChecks":  {"processHealthChecks"},
	"HealthCheckMode":      {"handbrakescan", "ffmpegscan"},
	"DecisionMode":         {"decisionMaker"},
	"ScanOnStart":          {"scanOnStart"},
	"ScheduledScanFindNew": {"scheduledScanFindNew"},
	"ScannerThreadCount":   {"scannerThreadCount"},
	"FFmpeg":               {"ffmpeg"},
	"Priority":             {"priority"},
	"FlowID":               {"flowId"},
	"PluginStack":          {"pluginIDs"},
	"Variables":            {"variables"},

	"FoldersToIgnoreCaseInsensitive": {"foldersToIgnoreCaseInsensitive"},
	"FilterResolutionsSkip":          {"filterResolutionsSkip"},
	"FilterCodecsSkip":               {"filterCodecsSkip"},
	"FilterContainersSkip":           {"filterContainersSkip"},
	"FilterHardlinked":               {"filterHardlinked"},
	"UseFsEvents":                    {"useFsEvents"},
	"FolderWatchScanInterval":        {"folderWatchScanInterval"},
}

func fullyPopulatedLibrary() transcodev1alpha1.TdarrLibrary {
	return transcodev1alpha1.TdarrLibrary{
		ID: "movies", Name: "Movies", Folder: "/data/media/movies",
		Cache: "/temp", Container: "mkv", ContainerFilter: "mkv,mp4",
		FoldersToIgnore: new("extras"), FolderWatching: new(false),
		ProcessLibrary: new(true), ProcessTranscodes: new(true), ProcessHealthChecks: new(true),
		HealthCheckMode: "thorough", DecisionMode: "flows",
		ScanOnStart: new(true), ScheduledScanFindNew: new(true), ScannerThreadCount: new(int32(1)),
		FFmpeg: new(true), Priority: new(int32(1)), FlowID: "hevc-qsv",
		PluginStack: []string{"Tdarr_Plugin_x"},
		Variables:   variables("k", "v"),

		FoldersToIgnoreCaseInsensitive: new(true), FilterResolutionsSkip: new("480p"), FilterCodecsSkip: new("hevc"),
		FilterContainersSkip: new("mkv"), FilterHardlinked: new(true), UseFsEvents: new(false), FolderWatchScanInterval: int32(30),
	}
}

func TestEveryLibraryFieldReachesTdarr(t *testing.T) {
	lib := fullyPopulatedLibrary()
	doc := buildTdarrLibraryDoc(lib)

	declared := reflect.TypeOf(lib)
	for field := range declared.Fields() {
		name := field.Name
		keys, mapped := specFieldToDocKeys[name]
		if !assert.True(t, mapped, "spec field %s has no documented Tdarr key; Tdarr will accept the payload and ignore it", name) {
			continue
		}
		for _, k := range keys {
			assert.Contains(t, doc, k, "spec field %s should emit key %q, but the document has no such key", name, k)
		}
	}
}

// A field left unset must not emit its key, so an unset field never overwrites a
// value the CR does not manage.
func TestUnsetLibraryFieldsAreOmitted(t *testing.T) {
	doc := buildTdarrLibraryDoc(transcodev1alpha1.TdarrLibrary{ID: "movies", Name: "Movies"})

	alwaysEmitted := map[string]bool{"_id": true, "name": true, "schedule": true, "foldersToIgnore": true}
	for field, keys := range specFieldToDocKeys {
		for _, k := range keys {
			if alwaysEmitted[k] {
				continue
			}
			assert.NotContains(t, doc, k, "field %s emitted key %q despite being unset", field, k)
		}
	}
}

func TestWorkerNodeFindsTheNamedNode(t *testing.T) {
	node := func(name string) map[string]any { return map[string]any{"nodeName": name} }
	one := map[string]any{"id-a": node("InternalNode")}
	two := map[string]any{"id-a": node("InternalNode"), "id-b": node("GpuNode")}

	for _, tc := range []struct {
		name    string
		nodes   map[string]any
		want    string
		wantErr string
	}{
		{name: "InternalNode", nodes: one, want: "id-a"},
		{name: "GpuNode", nodes: two, want: "id-b"},
		{name: "Missing", nodes: two, wantErr: `Tdarr has no node named "Missing" (nodes: GpuNode, InternalNode)`},
		{name: "Twin", nodes: map[string]any{"id-a": node("Twin"), "id-b": node("Twin")}, wantErr: `Tdarr has 2 nodes named "Twin"`},
		{name: "InternalNode", nodes: map[string]any{}, wantErr: `Tdarr has no node named "InternalNode"`},
	} {
		t.Run(tc.name+"/"+tc.want+tc.wantErr, func(t *testing.T) {
			got, err := workerNode(tc.nodes, tc.name)
			if tc.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestLibraryVariablesObserveReportsWhatPruneWouldDelete(t *testing.T) {
	app := &fakeTdarr{docFound: true, vars: []map[string]any{
		{"_id": "v1", "key": "bitrate_1080p", "value": "2500", "type": "library:movies"},
		{"_id": "v9", "key": "observe_stale", "value": "x", "type": "library:movies"},
	}}
	cfg := tdarrConfig(app.serve(t))
	observe := "Observe"
	cfg.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{Prune: new(true), DriftPolicy: observe}
	cfg.Spec.Libraries = []transcodev1alpha1.TdarrLibrary{{
		ID: "movies", Name: "Movies", Folder: "/data/media/movies",
		Variables: variables("bitrate_1080p", "2500"),
	}}
	cfg.Status.SetManagedResources(map[string][]string{variablesResource: {"movies/observe_stale"}})
	observed := metrics.DriftObservedTotal.WithLabelValues("tdarr", variablesResource, "movies/observe_stale")
	before := testutil.ToFloat64(observed)

	runTdarr(t, cfg, true)

	assert.Empty(t, app.varWrites(), "observe mode wrote to Tdarr")
	assert.Equal(t, before+1, testutil.ToFloat64(observed))
}

func TestTdarrWritesGlobalSettingsWithTheWebhookFromItsSecret(t *testing.T) {
	app := &fakeTdarr{docFound: true}
	cfg := tdarrConfig(app.serve(t))
	cfg.Spec.Settings = &transcodev1alpha1.TdarrSettings{
		AutoPauseIfCacheFull: new(true), AutoPauseIfCacheFullThreshold: new(int32(50)), NotificationsTranscodeError: new(true),
		NotificationsDiscordWebhookSecretRef: &commonv1alpha1.SecretKeyRef{Name: "tdarr-credentials", Key: "discord"},
	}

	c := runTdarr(t, cfg, true)

	app.mu.Lock()
	defer app.mu.Unlock()
	require.Len(t, app.settingsWrites, 1)
	assert.Equal(t, varWrite{mode: "update", docID: "globalsettings", obj: map[string]any{
		"autoPauseIfCacheFull": true, "autoPauseIfCacheFullThreshold": float64(50), "notificationsTranscodeError": true,
		"notificationsDiscordWebhook": "https://discord.example/hook",
	}}, app.settingsWrites[0], "the Secret reference itself must never reach Tdarr")
	assert.Equal(t, conditionTrue, tdarrReadyStatus(t, c))
}

// A missing webhook Secret holds back the settings, not the libraries.
func TestTdarrMissingWebhookSecretSkipsOnlyTheSettings(t *testing.T) {
	app := &fakeTdarr{docFound: false}
	cfg := tdarrConfig(app.serve(t))
	cfg.Spec.Libraries = []transcodev1alpha1.TdarrLibrary{{ID: "lib1", Name: "Movies", Folder: "/media/movies"}}
	cfg.Spec.Settings = &transcodev1alpha1.TdarrSettings{
		NotificationsTranscodeError:          new(true),
		NotificationsDiscordWebhookSecretRef: &commonv1alpha1.SecretKeyRef{Name: "tdarr-credentials", Key: "missing"},
	}

	c := runTdarr(t, cfg, true)

	assert.True(t, app.ranOp("insert"), "the library was held back too")
	app.mu.Lock()
	assert.Empty(t, app.settingsWrites, "settings were written without their webhook")
	app.mu.Unlock()
	assert.NotEqual(t, conditionTrue, tdarrReadyStatus(t, c))
	assert.NotEqual(t, conditionTrue, tdarrReadyStatus(t, c))
}
