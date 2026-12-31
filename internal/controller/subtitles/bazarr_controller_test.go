package subtitles

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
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

	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	mediaserversv1alpha1 "github.com/kyleseneker/arrchitect/api/mediaservers/v1alpha1"
	pvrv1alpha1 "github.com/kyleseneker/arrchitect/api/pvr/v1alpha1"
	subtitlesv1alpha1 "github.com/kyleseneker/arrchitect/api/subtitles/v1alpha1"
	bazarrclient "github.com/kyleseneker/arrchitect/internal/client/bazarr"
	"github.com/kyleseneker/arrchitect/internal/engine"
	"github.com/kyleseneker/arrchitect/internal/failure"
	"github.com/kyleseneker/arrchitect/internal/httpapi"
	"github.com/kyleseneker/arrchitect/internal/testnet"
)

const conditionTrue = "True"

// fakeBazarr captures posted form bodies. Bazarr takes form-encoded settings
// rather than JSON, so the assertions are about which form keys were sent.
type fakeBazarr struct {
	mu       sync.Mutex
	forms    []url.Values
	paths    []string
	profiles []map[string]any
	// settings is what Bazarr reports as its settings, by section.
	settings map[string]any
	// jellyfinLibraries is what Bazarr lists from Jellyfin, and libraryQueries
	// the queries it was asked with.
	jellyfinLibraries []map[string]any
	// jellyfinStatus, when set, is what asking for those libraries answers.
	jellyfinStatus int
	libraryQueries []url.Values
}

// formValue returns the first value posted for key across all requests.
func (f *fakeBazarr) formValue(key string) (string, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, form := range f.forms {
		if form.Has(key) {
			return form.Get(key), true
		}
	}
	return "", false
}

// anyKeyContains reports whether any posted form key contains the substring.
func (f *fakeBazarr) anyKeyContains(sub string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, form := range f.forms {
		for k := range form {
			if strings.Contains(k, sub) {
				return true
			}
		}
	}
	return false
}

func (f *fakeBazarr) sawPath(p string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Contains(f.paths, p)
}

func (f *fakeBazarr) serve(t *testing.T) string {
	t.Helper()
	srv := testnet.Serve(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		f.mu.Lock()
		f.paths = append(f.paths, r.URL.Path)
		if len(r.PostForm) > 0 {
			f.forms = append(f.forms, r.PostForm)
		}
		f.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet && r.URL.Path == "/api/system/settings" && f.settings != nil {
			_ = json.NewEncoder(w).Encode(f.settings)
			return
		}
		if r.URL.Path == "/api/system/languages/profiles" && f.profiles != nil {
			_ = json.NewEncoder(w).Encode(f.profiles)
			return
		}
		if r.URL.Path == "/api/system/languages" {
			_ = json.NewEncoder(w).Encode([]map[string]any{{"code2": "en", "enabled": false}})
			return
		}
		if r.URL.Path == "/api/jellyfin/libraries" {
			if f.jellyfinStatus != 0 {
				w.WriteHeader(f.jellyfinStatus)
				return
			}
			f.mu.Lock()
			f.libraryQueries = append(f.libraryQueries, r.URL.Query())
			libraries := f.jellyfinLibraries
			f.mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"data": libraries})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "ok"})
	}))
	return srv.URL
}

func bazarrSecrets() *corev1.Secret {
	return &corev1.Secret{
		Name: "bazarr-secrets", Namespace: "media",
		Data: map[string][]byte{
			"bazarr-api-key": []byte("bazarr-key"),
			"sonarr-api-key": []byte("sonarr-key"),
		},
	}
}

func bazarrConfig(addr string) *subtitlesv1alpha1.Bazarr {
	return &subtitlesv1alpha1.Bazarr{
		Name: "bazarr", Namespace: "media",
		Spec: subtitlesv1alpha1.BazarrSpec{
			Connection: commonv1alpha1.AppConnection{
				URL:             addr,
				APIKeySecretRef: commonv1alpha1.SecretKeyRef{Name: "bazarr-secrets", Key: "bazarr-api-key"},
			},
		},
	}
}

func runBazarr(t *testing.T, cfg *subtitlesv1alpha1.Bazarr, objs ...client.Object) client.Client {
	t.Helper()
	return runBazarrWithRecorder(t, events.NewFakeRecorder(50), cfg, objs...)
}

func runBazarrWithRecorder(t *testing.T, recorder events.EventRecorder, cfg *subtitlesv1alpha1.Bazarr, objs ...client.Object) client.Client {
	t.Helper()
	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme), "adding client-go scheme")
	require.NoError(t, subtitlesv1alpha1.AddToScheme(scheme), "adding subtitles scheme")
	require.NoError(t, pvrv1alpha1.AddToScheme(scheme), "adding pvr scheme")
	require.NoError(t, mediaserversv1alpha1.AddToScheme(scheme), "adding mediaservers scheme")
	b := fake.NewClientBuilder().WithScheme(scheme).
		WithStatusSubresource(&subtitlesv1alpha1.Bazarr{}).WithObjects(cfg)
	for _, o := range objs {
		b = b.WithObjects(o)
	}
	c := b.Build()
	r := &BazarrReconciler{Client: c, Recorder: recorder}
	_, err := r.Reconcile(context.Background(), ctrl.Request{
		Name: "bazarr", Namespace: "media",
	})
	require.NoError(t, err, "reconcile")
	return c
}

func bazarrCondition(t *testing.T, c client.Client, condType string) string {
	t.Helper()
	var cfg subtitlesv1alpha1.Bazarr
	require.NoError(t, c.Get(context.Background(), types.NamespacedName{Name: "bazarr", Namespace: "media"}, &cfg), "fetching config")
	for _, cond := range cfg.Status.Conditions {
		if cond.Type == condType {
			return string(cond.Status)
		}
	}
	return ""
}

// Bazarr compares these with the tags Sonarr and Radarr keep, which are lowercase.
func TestBazarrWritesTagsInLowercase(t *testing.T) {
	app := &fakeBazarr{}
	cfg := bazarrConfig(app.serve(t))
	cfg.Spec.General = &subtitlesv1alpha1.BazarrGeneral{RemoveProfileTags: []string{"Anime"}}
	cfg.Spec.Sonarr = subtitlesv1alpha1.BazarrAppConnection{
		Host: "sonarr", Port: 8989, ExcludedTags: []string{"No-Subs"},
		APIKeySecretRef: &commonv1alpha1.SecretKeyRef{Name: "bazarr-secrets", Key: "sonarr-api-key"},
	}
	runBazarr(t, cfg, bazarrSecrets())

	for key, want := range map[string]string{
		"settings-general-" + bazarrclient.SettingName("general", "removeProfileTags"): "anime",
		"settings-sonarr-" + bazarrclient.SettingName("sonarr", "excludedTags"):        "no-subs",
	} {
		got, ok := app.formValue(key)
		require.True(t, ok, "%s was never sent", key)
		assert.Equal(t, want, got, key)
	}
}

// The CR names a Secret for the Sonarr API key. Bazarr must receive the
// resolved value under its own "apikey" form field, and must never receive the
// "apiKeySecretRef" field name, which would send Bazarr a Kubernetes reference
// it cannot use in place of a credential.
func TestBazarrSubstitutesResolvedAPIKeyIntoForm(t *testing.T) {
	app := &fakeBazarr{}
	addr := app.serve(t)

	cfg := bazarrConfig(addr)
	cfg.Spec.Sonarr = subtitlesv1alpha1.BazarrAppConnection{
		Host:            "sonarr",
		Port:            8989,
		APIKeySecretRef: &commonv1alpha1.SecretKeyRef{Name: "bazarr-secrets", Key: "sonarr-api-key"},
	}
	runBazarr(t, cfg, bazarrSecrets())

	got, ok := app.formValue("settings-sonarr-apikey")
	require.True(t, ok, "sonarr api key was never sent")
	assert.Equal(t, "sonarr-key", got, "settings-sonarr-apikey is not the resolved secret value")
	assert.False(t, app.anyKeyContains("apiKeySecretRef"), "sent the Kubernetes secret reference to Bazarr instead of the resolved value")
}

// Bazarr enables languages from repeated languages-enabled values; a
// settings-general-enabled_languages key is stored but never used.
func TestBazarrSendsEnabledLanguagesAsRepeatedValues(t *testing.T) {
	app := &fakeBazarr{}
	addr := app.serve(t)

	cfg := bazarrConfig(addr)
	cfg.Spec.Languages = &subtitlesv1alpha1.BazarrLanguages{Enabled: []string{"en", "de"}}
	runBazarr(t, cfg, bazarrSecrets())

	app.mu.Lock()
	defer app.mu.Unlock()
	require.NotEmpty(t, app.forms, "nothing was written")
	assert.Equal(t, []string{"en", "de"}, app.forms[0]["languages-enabled"])
	assert.NotContains(t, app.forms[0], "settings-general-enabled_languages")
}

func TestBazarrReportsSyncedOnHealthyApp(t *testing.T) {
	app := &fakeBazarr{}
	addr := app.serve(t)

	c := runBazarr(t, bazarrConfig(addr), bazarrSecrets())

	assert.True(t, app.sawPath("/api/system/health"), "never health-checked the app")
	assert.Equal(t, conditionTrue, bazarrCondition(t, c, "Ready"), "Ready")
}

func TestBazarrMissingSecretDoesNotContactApp(t *testing.T) {
	app := &fakeBazarr{}
	addr := app.serve(t)

	c := runBazarr(t, bazarrConfig(addr)) // no Secret

	assert.False(t, app.sawPath("/api/system/health"), "contacted the app despite failing to resolve its API key")
	assert.NotEqual(t, conditionTrue, bazarrCondition(t, c, "Ready"), "Ready = True despite a missing secret")
}

func TestBazarrSingleFormValueKeepsListShape(t *testing.T) {
	live, want := bazarrReportValues("sonarr", "excluded_tags", nil, []string{"anime"})
	assert.Nil(t, live)
	assert.Equal(t, []string{"anime"}, want)
	_, want = bazarrReportValues("sonarr", "excluded_tags", []any{"anime"}, []string{""})
	assert.Equal(t, []string{}, want)
}

func TestBazarrObserveReportsDriftWithoutWriting(t *testing.T) {
	app := &fakeBazarr{}
	cfg := bazarrConfig(app.serve(t))
	cfg.Spec.General = &subtitlesv1alpha1.BazarrGeneral{UseSonarr: new(true)}
	policy := "Observe"
	cfg.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{DriftPolicy: policy}
	recorder := events.NewFakeRecorder(50)
	c := runBazarrWithRecorder(t, recorder, cfg, bazarrSecrets())

	assert.True(t, app.sawPath("/api/system/settings"), "observe must read the settings")
	assert.Empty(t, app.forms, "observe must not write")
	assert.Equal(t, string(metav1.ConditionTrue), bazarrCondition(t, c, "Drifted"))
	got := &subtitlesv1alpha1.Bazarr{}
	require.NoError(t, c.Get(t.Context(), client.ObjectKeyFromObject(cfg), got))
	assert.Equal(t, []commonv1alpha1.Difference{
		{Type: "general", Operation: engine.Update, Name: "use_sonarr", Desired: "true"},
	}, got.Status.Differences)
	assert.False(t, bazarrSawMutationEvent(recorder))
}

func TestBazarrRecordsSuccessfulMutation(t *testing.T) {
	app := &fakeBazarr{}
	cfg := bazarrConfig(app.serve(t))
	cfg.Spec.General = &subtitlesv1alpha1.BazarrGeneral{UseSonarr: new(true)}
	recorder := events.NewFakeRecorder(50)
	_ = runBazarrWithRecorder(t, recorder, cfg, bazarrSecrets())

	assert.Len(t, app.forms, 1)
	assert.True(t, bazarrSawMutationEvent(recorder))
}

func bazarrSawMutationEvent(recorder *events.FakeRecorder) bool {
	for len(recorder.Events) != 0 {
		if strings.Contains(<-recorder.Events, "AppConfigurationChanged") {
			return true
		}
	}
	return false
}

func TestBazarrReportsNumericScoreChangesWithoutReportingOtherValues(t *testing.T) {
	settings := map[string]any{"general": map[string]any{
		"minimum_score_movie": 80.0, "minimum_score": "not a numeric score", "api_key": "dummy-old-secret",
		"embedded_subtitles_parser": "ffprobe", "multithreading": false,
	}}
	desired := url.Values{
		"settings-general-minimum_score_movie":       {"85"},
		"settings-general-minimum_score":             {"0"},
		"settings-general-api_key":                   {"dummy-new-secret"},
		"settings-general-embedded_subtitles_parser": {"mediainfo"},
		"settings-general-multithreading":            {"true"},
	}
	changes := bazarrChangeList(bazarrChanges(desired, settings, nil, nil), settings, nil)
	pass := engine.NewPass("bazarr", t.Name(), engine.SyncPolicy{Observe: true}, nil)
	require.NoError(t, pass.ApplyBatch(changes, func() error {
		assert.Fail(t, "observe mode must not write")
		return nil
	}))
	plan, _ := pass.Differences()
	assert.ElementsMatch(t, []commonv1alpha1.Difference{
		{Type: "general", Operation: engine.Update, Name: "minimum_score_movie", Current: "80", Desired: "85"},
		{Type: "general", Operation: engine.Update, Name: "minimum_score", Desired: "0"},
		{Type: "general", Operation: engine.Update, Name: "api_key", Sensitive: new(true)},
		{Type: "general", Operation: engine.Update, Name: "multithreading", Current: "false", Desired: "true"},
		{
			Type: "general", Operation: engine.Update, Name: "embedded_subtitles_parser",
			Current: `"ffprobe"`, Desired: `"mediainfo"`,
		},
	}, plan)
	assert.Contains(t, pass.Drift(), "general(minimum_score_movie)")
}

// Writing every section on every pass reconnected Bazarr to Sonarr and Radarr
// each time. Only settings that read back differently may be sent.
func TestBazarrChangesOnlyWhatDiffers(t *testing.T) {
	desired := url.Values{
		"settings-general-use_sonarr":        {"true"},
		"settings-general-minimum_score":     {"90"},
		"settings-general-enabled_providers": {"podnapisi", "tvsubtitles"},
		"languages-enabled":                  {"es", "en"},
		"settings-sonarr-ip":                 {"10.0.0.5"},
		"languages-profiles": {`[{"profileId":1,"name":"English","cutoff":null,"originalFormat":false,` +
			`"items":[{"id":1,"language":"en","hi":"False","forced":"False","audio_exclude":"False"}]}]`},
	}
	settings := map[string]any{
		"general": map[string]any{
			"use_sonarr": true, "minimum_score": float64(90),
			"enabled_providers": []any{"tvsubtitles", "podnapisi"},
		},
		"sonarr": map[string]any{"ip": "127.0.0.1"},
	}
	profiles := []map[string]any{{
		"profileId": float64(1), "name": "English", "cutoff": nil, "originalFormat": float64(0), "tag": nil,
		"items": []any{map[string]any{"id": float64(1), "language": "en", "hi": "False", "forced": "False", "audio_exclude": "False"}},
	}}

	changes := bazarrChanges(desired, settings, profiles, []string{"en", "es"})

	assert.Equal(t, url.Values{"settings-sonarr-ip": {"10.0.0.5"}}, changes,
		"typed values, provider and language order, originalFormat 0 and Bazarr's own tag key are not changes")

	changes = bazarrChanges(url.Values{"languages-enabled": {"en", "es"}}, settings, nil, []string{"en"})
	assert.Equal(t, url.Values{"languages-enabled": {"en", "es"}}, changes, "a language Bazarr hasn't enabled is a change")
}

func TestBazarrPathMappingsUseBazarrsFromToForm(t *testing.T) {
	form := bazarrPathMappings(&subtitlesv1alpha1.BazarrGeneral{
		PathMappings:      []subtitlesv1alpha1.BazarrPathMapping{{RemotePath: "/tv", LocalPath: "/media/tv"}, {RemotePath: "/anime", LocalPath: "/media/anime"}},
		PathMappingsMovie: []subtitlesv1alpha1.BazarrPathMapping{},
	})
	assert.Equal(t, url.Values{
		"settings-general-path_mappings":       {"/tv,/media/tv", "/anime,/media/anime"},
		"settings-general-path_mappings_movie": {""},
	}, form)

	settings := map[string]any{"general": map[string]any{
		"path_mappings":       []any{[]any{"/anime", "/media/anime"}, []any{"/tv", "/media/tv"}},
		"path_mappings_movie": []any{},
	}}
	assert.Empty(t, bazarrChanges(form, settings, nil, nil), "Bazarr stores mappings as pairs, and an empty list as empty")
}

func TestBazarrDefaultProfilesResolveByName(t *testing.T) {
	spec := subtitlesv1alpha1.BazarrSpec{
		General: &subtitlesv1alpha1.BazarrGeneral{SeriesDefaultProfileName: new("English"), MovieDefaultProfileName: new("Spanish")},
		Languages: &subtitlesv1alpha1.BazarrLanguages{Profiles: []subtitlesv1alpha1.BazarrLanguageProfile{
			{ProfileID: 3, Name: "English"},
		}},
	}
	form := bazarrclient.StructToFormData("general", spec.General)
	app := &fakeBazarr{profiles: []map[string]any{{"profileId": float64(7), "name": "Spanish"}}}
	bc := newTestBazarrClient(t, app.serve(t))

	require.NoError(t, resolveBazarrDefaultProfiles(context.Background(), bc, spec, form))
	assert.Equal(t, "3", form.Get("settings-general-serie_default_profile"), "a declared profile resolves without asking Bazarr")
	assert.Equal(t, "7", form.Get("settings-general-movie_default_profile"))
	assert.Equal(t, "true", form.Get("settings-general-serie_default_enabled"))
	assert.Equal(t, "true", form.Get("settings-general-movie_default_enabled"))

	spec.General.MovieDefaultProfileName = new("French")
	form = bazarrclient.StructToFormData("general", spec.General)
	err := resolveBazarrDefaultProfiles(context.Background(), bc, spec, form)
	require.ErrorContains(t, err, `movieDefaultProfileName: Bazarr has no language profile named "French"`)
	assert.False(t, form.Has("settings-general-movie_default_profile"), "an unknown name is never sent")
	assert.Equal(t, "3", form.Get("settings-general-serie_default_profile"))

	app.profiles = append(app.profiles, map[string]any{"profileId": float64(8), "name": "Spanish"})
	spec.General.MovieDefaultProfileName = new("Spanish")
	form = bazarrclient.StructToFormData("general", spec.General)
	err = resolveBazarrDefaultProfiles(context.Background(), bc, spec, form)
	require.ErrorContains(t, err, `movieDefaultProfileName: Bazarr has 2 languageProfiles named "Spanish"`)
	assert.False(t, form.Has("settings-general-movie_default_profile"), "an ambiguous name never picks one of the profiles")
}

func TestBazarrClearsWhatIsSetEmpty(t *testing.T) {
	stored := storedProfile(1, "English")
	stored["tag"] = "english"
	app := &fakeBazarr{profiles: []map[string]any{stored}, settings: map[string]any{
		"general": map[string]any{
			"serie_default_enabled": true, "serie_default_profile": float64(1),
			"movie_default_enabled": true, "movie_default_profile": float64(1),
			"subfolder_custom": "Subs", "postprocessing_cmd": "echo done",
		},
		"sonarr":   map[string]any{"base_url": "/sonarr"},
		"jellyfin": map[string]any{"movie_library": []any{"Movies"}, "movie_library_ids": []any{"m1"}, "update_movie_library": true},
	}}
	cfg := bazarrConfig(app.serve(t))
	key := &commonv1alpha1.SecretKeyRef{Name: "bazarr-secrets", Key: "sonarr-api-key"}
	cfg.Spec.General = &subtitlesv1alpha1.BazarrGeneral{
		SeriesDefaultProfileName: new(""), SubfolderCustom: new(""), PostprocessingCmd: new(""),
	}
	cfg.Spec.Sonarr = subtitlesv1alpha1.BazarrAppConnection{Host: "sonarr", Port: 8989, BaseURL: new(""), APIKeySecretRef: key}
	cfg.Spec.Jellyfin = &subtitlesv1alpha1.BazarrJellyfin{
		URL: "http://jellyfin:8096", APIKeySecretRef: key, MovieLibraryNames: []string{},
	}
	cfg.Spec.Languages = &subtitlesv1alpha1.BazarrLanguages{Profiles: []subtitlesv1alpha1.BazarrLanguageProfile{
		{ProfileID: 1, Name: "English", Tag: new(""), Items: []subtitlesv1alpha1.BazarrLanguageItem{{Language: "en"}}},
	}}

	runBazarr(t, cfg, bazarrSecrets())

	for key, want := range map[string]string{
		"settings-general-serie_default_profile": "",
		"settings-general-serie_default_enabled": "false",
		"settings-general-subfolder_custom":      "",
		"settings-general-postprocessing_cmd":    "",
		"settings-sonarr-base_url":               "",
		"settings-jellyfin-movie_library":        "",
		"settings-jellyfin-movie_library_ids":    "",
		"settings-jellyfin-update_movie_library": "false",
	} {
		got, ok := app.formValue(key)
		assert.True(t, ok, "%s was never sent", key)
		assert.Equal(t, want, got, key)
	}
	assert.False(t, app.anyKeyContains("movie_default"), "a setting that was left out was sent")
	assert.False(t, app.anyKeyContains("series_library"), "libraries that were left out were sent")
	assert.Empty(t, app.libraryQueries, "an empty list has no libraries to look up")

	raw, ok := app.formValue(profilesField)
	require.True(t, ok, "the profile was not saved")
	var sent []map[string]any
	require.NoError(t, json.Unmarshal([]byte(raw), &sent))
	require.Len(t, sent, 1)
	assert.Contains(t, sent[0], "tag")
	assert.Nil(t, sent[0]["tag"])
}

func TestBazarrClearsAKindOfJellyfinLibraryWhenTheOtherCantBeListed(t *testing.T) {
	for name, tt := range map[string]struct {
		status int
		want   string
	}{
		"an older Bazarr": {http.StatusNotFound, "needs Bazarr 1.6.0 or later"},
		"no libraries":    {0, "seriesLibraryNames: no Jellyfin libraries came back"},
	} {
		t.Run(name, func(t *testing.T) {
			app := &fakeBazarr{jellyfinStatus: tt.status}
			bc := newTestBazarrClient(t, app.serve(t))
			form := url.Values{
				"settings-jellyfin-movie_library": {""}, "settings-jellyfin-movie_library_ids": {""},
				"settings-jellyfin-update_movie_library": {"false"},
				"settings-jellyfin-series_library":       {"Shows"}, "settings-jellyfin-update_series_library": {"true"},
			}

			require.ErrorContains(t, resolveBazarrJellyfinLibraries(context.Background(), bc, form), tt.want)
			assert.Equal(t, url.Values{
				"settings-jellyfin-movie_library": {""}, "settings-jellyfin-movie_library_ids": {""},
				"settings-jellyfin-update_movie_library": {"false"},
			}, form)
		})
	}
}

func newTestBazarrClient(t *testing.T, addr string) *bazarrclient.Client {
	t.Helper()
	hc, err := httpapi.NewHTTPClient(addr, httpapi.AuthAPIKey, httpapi.WithAPIKey("key"), httpapi.WithAPIKeyHeader("X-API-KEY"))
	require.NoError(t, err)
	return bazarrclient.NewClient(hc)
}

func TestBazarrProviderSecretSettingsReadFromASecret(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	r := &BazarrReconciler{Client: fake.NewClientBuilder().WithScheme(scheme).WithObjects(bazarrSecrets()).Build()}
	ref := commonv1alpha1.SecretKeyRef{Name: "bazarr-secrets", Key: "sonarr-api-key"}

	form, err := r.bazarrProviderForm(context.Background(), "media", []subtitlesv1alpha1.BazarrProvider{{
		Name: "opensubtitlescom", Settings: []commonv1alpha1.ConfigField{
			{Name: "username", Value: &commonv1alpha1.FieldValue{Raw: []byte(`"me"`)}},
			{Name: "password", ValueFrom: commonv1alpha1.ValueSource{SecretKeyRef: ref}},
		},
	}})
	require.NoError(t, err)
	assert.Equal(t, "me", form.Get("settings-opensubtitlescom-username"))
	assert.Equal(t, "sonarr-key", form.Get("settings-opensubtitlescom-password"))
}

func TestBazarrLeavesProvidersItDoesntDeclareAsTheyAre(t *testing.T) {
	const field = "settings-general-enabled_providers"
	on, off := new(true), new(false)
	for _, tc := range []struct {
		name     string
		declared []subtitlesv1alpha1.BazarrProvider
		stored   []any
		// want is the list sent, nil when nothing should be.
		want []string
	}{
		{
			name:     "one turned on in Bazarr stays on",
			declared: []subtitlesv1alpha1.BazarrProvider{{Name: "podnapisi", Enabled: on}},
			stored:   []any{"addic7ed"},
			want:     []string{"addic7ed", "podnapisi"},
		},
		{
			name:     "and isn't a change once the declared ones are on",
			declared: []subtitlesv1alpha1.BazarrProvider{{Name: "podnapisi"}},
			stored:   []any{"podnapisi", "addic7ed"},
		},
		{
			name:     "a declared one is turned off by itself",
			declared: []subtitlesv1alpha1.BazarrProvider{{Name: "podnapisi", Enabled: off}},
			stored:   []any{"podnapisi", "addic7ed"},
			want:     []string{"addic7ed"},
		},
		{
			name:     "turning off the last one sends an empty list",
			declared: []subtitlesv1alpha1.BazarrProvider{{Name: "podnapisi", Enabled: off}},
			stored:   []any{"podnapisi"},
			want:     []string{""},
		},
		{
			name:     "one that's off already isn't a change",
			declared: []subtitlesv1alpha1.BazarrProvider{{Name: "podnapisi", Enabled: off}},
			stored:   []any{},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := &fakeBazarr{settings: map[string]any{"general": map[string]any{"enabled_providers": tc.stored}}}
			cfg := bazarrConfig(app.serve(t))
			cfg.Spec.Providers = tc.declared

			runBazarr(t, cfg, bazarrSecrets())

			app.mu.Lock()
			defer app.mu.Unlock()
			var sent []string
			for _, form := range app.forms {
				sent = append(sent, form[field]...)
			}
			assert.Equal(t, tc.want, sent)
		})
	}
}

// A reference sets the whole address, so one at the root clears a base path
// Bazarr has from before.
func TestBazarrAppRefUsesTheReferencedConnection(t *testing.T) {
	app := &fakeBazarr{settings: map[string]any{"radarr": map[string]any{"base_url": "/radarr"}}}
	cfg := bazarrConfig(app.serve(t))
	cfg.Spec.Sonarr = subtitlesv1alpha1.BazarrAppConnection{AppRef: &commonv1alpha1.AppRef{Kind: "Sonarr", Name: "sonarr"}}
	cfg.Spec.Radarr = subtitlesv1alpha1.BazarrAppConnection{AppRef: &commonv1alpha1.AppRef{Kind: "Radarr", Name: "radarr"}}
	key := commonv1alpha1.SecretKeyRef{Name: "bazarr-secrets", Key: "sonarr-api-key"}
	sonarr := &pvrv1alpha1.Sonarr{Name: "sonarr", Namespace: "media", Spec: pvrv1alpha1.SonarrSpec{
		Connection: commonv1alpha1.AppConnection{URL: "https://sonarr.media.svc/sonarr", APIKeySecretRef: key},
	}}
	radarr := &pvrv1alpha1.Radarr{Name: "radarr", Namespace: "media", Spec: pvrv1alpha1.RadarrSpec{
		Connection: commonv1alpha1.AppConnection{URL: "http://radarr.media.svc:7878", APIKeySecretRef: key},
	}}

	runBazarr(t, cfg, bazarrSecrets(), sonarr, radarr)

	for key, want := range map[string]string{
		"settings-sonarr-ip": "sonarr.media.svc", "settings-sonarr-port": "443", "settings-sonarr-ssl": "true",
		"settings-sonarr-base_url": "/sonarr", "settings-sonarr-apikey": "sonarr-key",
		"settings-radarr-ip": "radarr.media.svc", "settings-radarr-port": "7878", "settings-radarr-ssl": "false",
		"settings-radarr-base_url": "",
	} {
		got, ok := app.formValue(key)
		require.True(t, ok, "%s was never sent", key)
		assert.Equal(t, want, got, key)
	}
}

func TestBazarrMissingAppRefSkipsOnlyThatConnection(t *testing.T) {
	app := &fakeBazarr{}
	cfg := bazarrConfig(app.serve(t))
	cfg.Spec.Sonarr = subtitlesv1alpha1.BazarrAppConnection{AppRef: &commonv1alpha1.AppRef{Kind: "Sonarr", Name: "sonarr"}}
	cfg.Spec.Languages = &subtitlesv1alpha1.BazarrLanguages{Enabled: []string{"en"}}

	c := runBazarr(t, cfg, bazarrSecrets())

	_, sent := app.formValue("languages-enabled")
	assert.True(t, sent, "the rest of Bazarr was held back too")
	assert.False(t, app.anyKeyContains("settings-sonarr-"), "a connection was sent without its reference")
	var got subtitlesv1alpha1.Bazarr
	require.NoError(t, c.Get(context.Background(), types.NamespacedName{Name: "bazarr", Namespace: "media"}, &got))
	ready := meta.FindStatusCondition(got.Status.Conditions, "Ready")
	require.NotNil(t, ready)
	assert.Contains(t, ready.Message, `sonarr: appRef: Sonarr "sonarr" not found`)
}

func jellyfinForBazarr(apiKey *commonv1alpha1.SecretKeyRef) *mediaserversv1alpha1.Jellyfin {
	return &mediaserversv1alpha1.Jellyfin{Name: "jellyfin", Namespace: "media", Spec: mediaserversv1alpha1.JellyfinSpec{
		Connection: mediaserversv1alpha1.JellyfinConnection{URL: "http://jellyfin.media.svc:8096/", APIKeySecretRef: apiKey},
	}}
}

func bazarrJellyfinLibraries() []map[string]any {
	return []map[string]any{
		{"id": "m1", "name": "Movies", "type": "movies"},
		{"id": "t1", "name": "TV Shows", "type": "tvshows"},
		{"id": "t2", "name": "Anime", "type": "tvshows"},
	}
}

func bazarrSynced(t *testing.T, c client.Client) string {
	t.Helper()
	var got subtitlesv1alpha1.Bazarr
	require.NoError(t, c.Get(context.Background(), types.NamespacedName{Name: "bazarr", Namespace: "media"}, &got))
	ready := meta.FindStatusCondition(got.Status.Conditions, "Ready")
	require.NotNil(t, ready)
	return ready.Message
}

func TestBazarrJellyfinByReferenceSendsItsAddressKeyAndLibraryIDs(t *testing.T) {
	app := &fakeBazarr{jellyfinLibraries: bazarrJellyfinLibraries()}
	cfg := bazarrConfig(app.serve(t))
	cfg.Spec.Jellyfin = &subtitlesv1alpha1.BazarrJellyfin{
		AppRef:             &commonv1alpha1.AppRef{Kind: "Jellyfin", Name: "jellyfin"},
		MovieLibraryNames:  []string{"Movies"},
		SeriesLibraryNames: []string{"TV Shows", "Anime"},
		RefreshMethod:      "async",
	}
	secrets := bazarrSecrets()
	secrets.Data["jellyfin-api-key"] = []byte("jf-key")

	runBazarr(t, cfg, secrets, jellyfinForBazarr(&commonv1alpha1.SecretKeyRef{Name: "bazarr-secrets", Key: "jellyfin-api-key"}))

	for key, want := range map[string]string{
		"settings-general-use_jellyfin":           "true",
		"settings-jellyfin-url":                   "http://jellyfin.media.svc:8096",
		"settings-jellyfin-apikey":                "jf-key",
		"settings-jellyfin-refresh_method":        "async",
		"settings-jellyfin-movie_library":         "Movies",
		"settings-jellyfin-movie_library_ids":     "m1",
		"settings-jellyfin-update_movie_library":  "true",
		"settings-jellyfin-update_series_library": "true",
	} {
		got, ok := app.formValue(key)
		require.True(t, ok, "%s was never sent", key)
		assert.Equal(t, want, got, key)
	}
	app.mu.Lock()
	defer app.mu.Unlock()
	require.Len(t, app.forms, 1)
	assert.Equal(t, []string{"TV Shows", "Anime"}, app.forms[0]["settings-jellyfin-series_library"])
	assert.Equal(t, []string{"t1", "t2"}, app.forms[0]["settings-jellyfin-series_library_ids"])
	require.Len(t, app.libraryQueries, 1, "Bazarr was asked for Jellyfin's libraries more than once")
	assert.Equal(t, "http://jellyfin.media.svc:8096", app.libraryQueries[0].Get("url"))
	assert.Equal(t, "jf-key", app.libraryQueries[0].Get("apikey"))
}

func TestBazarrJellyfinLibraryItCantFindKeepsOnlyThatKindsSettings(t *testing.T) {
	app := &fakeBazarr{jellyfinLibraries: bazarrJellyfinLibraries()}
	cfg := bazarrConfig(app.serve(t))
	cfg.Spec.Jellyfin = &subtitlesv1alpha1.BazarrJellyfin{
		URL:                "http://jellyfin:8096",
		APIKeySecretRef:    &commonv1alpha1.SecretKeyRef{Name: "bazarr-secrets", Key: "sonarr-api-key"},
		MovieLibraryNames:  []string{"TV Shows"},
		SeriesLibraryNames: []string{"Anime"},
	}

	c := runBazarr(t, cfg, bazarrSecrets())

	assert.False(t, app.anyKeyContains("movie_library"), "a movie library Bazarr can't find was sent")
	ids, ok := app.formValue("settings-jellyfin-series_library_ids")
	require.True(t, ok, "the series libraries were held back too")
	assert.Equal(t, "t2", ids)
	addr, ok := app.formValue("settings-jellyfin-url")
	require.True(t, ok, "the connection was held back too")
	assert.Equal(t, "http://jellyfin:8096", addr)
	assert.Contains(t, bazarrSynced(t, c),
		`jellyfin: movieLibraryNames: no Jellyfin movie library named "TV Shows"; Bazarr finds ["Movies"]`)
}

func TestBazarrJellyfinWithoutLibrariesFromBazarrSendsOnlyTheConnection(t *testing.T) {
	app := &fakeBazarr{}
	cfg := bazarrConfig(app.serve(t))
	cfg.Spec.Jellyfin = &subtitlesv1alpha1.BazarrJellyfin{
		URL:               "http://jellyfin:8096",
		APIKeySecretRef:   &commonv1alpha1.SecretKeyRef{Name: "bazarr-secrets", Key: "sonarr-api-key"},
		MovieLibraryNames: []string{"Movies"},
	}

	c := runBazarr(t, cfg, bazarrSecrets())

	assert.False(t, app.anyKeyContains("_library"), "libraries were sent without their ids")
	_, ok := app.formValue("settings-general-use_jellyfin")
	assert.True(t, ok, "the integration was never turned on")
	assert.Contains(t, bazarrSynced(t, c), "jellyfin: movieLibraryNames: no Jellyfin libraries came back from Bazarr")
}

func TestBazarrJellyfinWithoutAnAPIKeyIsReportedAndNotSent(t *testing.T) {
	app := &fakeBazarr{jellyfinLibraries: bazarrJellyfinLibraries()}
	cfg := bazarrConfig(app.serve(t))
	cfg.Spec.Jellyfin = &subtitlesv1alpha1.BazarrJellyfin{
		AppRef:            &commonv1alpha1.AppRef{Kind: "Jellyfin", Name: "jellyfin"},
		MovieLibraryNames: []string{"Movies"},
	}
	cfg.Spec.Languages = &subtitlesv1alpha1.BazarrLanguages{Enabled: []string{"en"}}

	c := runBazarr(t, cfg, bazarrSecrets(), jellyfinForBazarr(nil))

	assert.False(t, app.anyKeyContains("jellyfin"), "Jellyfin settings were sent without a key")
	_, sent := app.formValue("languages-enabled")
	assert.True(t, sent, "the rest of Bazarr was held back too")
	assert.Contains(t, bazarrSynced(t, c), `jellyfin: appRef: Jellyfin "jellyfin" sets no API key Secret`)
}

func bazarrNotificationSettings() map[string]any {
	return map[string]any{"notifications": map[string]any{"providers": []any{
		map[string]any{"name": "Discord", "enabled": false, "url": nil},
		map[string]any{"name": "Telegram", "enabled": true, "url": "tgram://token/chat"},
	}}}
}

func TestBazarrSetsANotificationProvidersURLFromItsSecret(t *testing.T) {
	app := &fakeBazarr{settings: bazarrNotificationSettings()}
	cfg := bazarrConfig(app.serve(t))
	cfg.Spec.Notifications = []subtitlesv1alpha1.BazarrNotification{
		{Name: "Discord", Enabled: new(true), URLSecretRef: &commonv1alpha1.SecretKeyRef{Name: "hooks", Key: "discord"}},
		{Name: "Telegram", Enabled: new(true)},
	}
	hooks := &corev1.Secret{Name: "hooks", Namespace: "media", Data: map[string][]byte{"discord": []byte("discord://id/token")}}
	runBazarr(t, cfg, bazarrSecrets(), hooks)

	app.mu.Lock()
	defer app.mu.Unlock()
	var items []string
	for _, form := range app.forms {
		items = append(items, form["notifications-providers"]...)
	}
	assert.Equal(t, []string{`{"enabled":true,"name":"Discord","url":"discord://id/token"}`}, items,
		"only the provider that differs is sent, with its URL from the Secret")
}

func TestBazarrReportsANotificationProviderItLacks(t *testing.T) {
	app := &fakeBazarr{settings: bazarrNotificationSettings()}
	cfg := bazarrConfig(app.serve(t))
	cfg.Spec.Notifications = []subtitlesv1alpha1.BazarrNotification{{Name: "Carrier Pigeon", Enabled: new(true)}}
	c := runBazarr(t, cfg, bazarrSecrets())

	assert.Equal(t, string(metav1.ConditionFalse), bazarrCondition(t, c, "Ready"))
	_, sent := app.formValue("notifications-providers")
	assert.False(t, sent)
}

func TestJellyfinLibraryIDsRefusesANameJellyfinHoldsTwice(t *testing.T) {
	libraries := []bazarrclient.JellyfinLibrary{
		{ID: "t1", Name: "Anime", Type: "tvshows"}, {ID: "t2", Name: "Anime", Type: "tvshows"},
		{ID: "m1", Name: "Anime", Type: "movies"},
	}

	ids, err := jellyfinLibraryIDs(libraries, []string{"Anime"}, "movies", "movie")
	require.NoError(t, err)
	assert.Equal(t, []string{"m1"}, ids, "a library of another type may share the name")

	_, err = jellyfinLibraryIDs(libraries, []string{"Anime"}, "tvshows", "TV")
	require.EqualError(t, err, `Jellyfin has 2 TV libraries named "Anime"`)
	assert.Equal(t, failure.InvalidConfig, failure.KindOf(err))
}

func TestBazarrBaseURLIgnoresTheSlashesBazarrRewrites(t *testing.T) {
	for _, tc := range []struct {
		name, declared, stored string
		changed                bool
	}{
		{name: "root while Bazarr builds a URL", declared: "", stored: "/"},
		{name: "declared as a slash", declared: "/", stored: ""},
		{name: "no leading slash", declared: "sonarr", stored: "/sonarr"},
		{name: "trailing slash", declared: "/sonarr/", stored: "/sonarr"},
		{name: "root replaces a path", declared: "", stored: "/sonarr", changed: true},
		{name: "another path", declared: "/tv", stored: "/sonarr", changed: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			desired := url.Values{"settings-sonarr-base_url": {tc.declared}}
			settings := map[string]any{"sonarr": map[string]any{"base_url": tc.stored}}

			changes := bazarrChanges(desired, settings, nil, nil)

			if tc.changed {
				assert.Equal(t, desired, changes)
			} else {
				assert.Empty(t, changes)
			}
		})
	}

	provider := url.Values{"settings-whisperai-base_url": {"http://whisper/"}}
	assert.Equal(t, provider, bazarrChanges(provider, map[string]any{
		"whisperai": map[string]any{"base_url": "http://whisper"},
	}, nil, nil), "Bazarr leaves a provider's setting as it is, so its slashes count")
}

func TestBazarrChangesAreNamedByTheSpecFieldTheyComeFrom(t *testing.T) {
	changes := url.Values{
		"settings-general-adaptive_searching": {"True"}, "settings-subsync-use_subsync": {"True"},
		"settings-opensubtitlescom-username": {"me"}, "languages-profiles": {"[]"}, "settings-sonarr-ip": {"sonarr"},
		"settings-general-enabled_providers": {"opensubtitlescom"}, "settings-general-use_jellyfin": {"true"},
	}
	pass := engine.NewPass("bazarr", t.Name(), engine.SyncPolicy{Observe: true}, nil)
	require.NoError(t, pass.ApplyBatch(bazarrChangeList(changes, nil, nil), func() error {
		assert.Fail(t, "observe mode must not write")
		return nil
	}))
	assert.Equal(t, []string{
		"general(adaptive_searching)", "jellyfin(use_jellyfin)", "languages(profiles)",
		"providers(enabled_providers)", "providers(opensubtitlescom.username)", "sonarr(ip)", "subSync(use_subsync)",
	}, pass.Drift())
}
