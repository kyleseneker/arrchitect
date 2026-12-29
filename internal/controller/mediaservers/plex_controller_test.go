package mediaservers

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
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	mediaserversv1alpha1 "github.com/kyleseneker/arrchitect/api/mediaservers/v1alpha1"
	"github.com/kyleseneker/arrchitect/internal/controller/internal/contract"
	"github.com/kyleseneker/arrchitect/internal/failure"
	"github.com/kyleseneker/arrchitect/internal/testnet"
)

// fakePlex serves the two endpoints the reconciler drives: the section list and
// the preferences endpoint.
type fakePlex struct {
	mu           sync.Mutex
	requests     []string
	queries      map[string]url.Values
	existingLibs []any
}

// sawSections reports whether the section-list endpoint saw the given method.
func (f *fakePlex) sawSections(method string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Contains(f.requests, method+" /library/sections")
}

func (f *fakePlex) serve(t *testing.T) string {
	t.Helper()
	srv := testnet.Serve(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.requests = append(f.requests, r.Method+" "+r.URL.Path)
		if f.queries == nil {
			f.queries = map[string]url.Values{}
		}
		f.queries[r.Method+" "+r.URL.Path] = r.URL.Query()
		libs := f.existingLibs
		f.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		if libs == nil {
			libs = []any{}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"MediaContainer": map[string]any{"Directory": libs},
		})
	}))
	return srv.URL
}

func plexSecret() *corev1.Secret {
	return &corev1.Secret{
		Name: "plex-token", Namespace: "media",
		Data: map[string][]byte{"token": []byte("plex-token")},
	}
}

func plexConfig(addr string, libs ...mediaserversv1alpha1.PlexLibrary) *mediaserversv1alpha1.Plex {
	return &mediaserversv1alpha1.Plex{
		Name: "plex", Namespace: "media",
		Spec: mediaserversv1alpha1.PlexSpec{
			Connection: mediaserversv1alpha1.PlexConnection{
				URL:            addr,
				TokenSecretRef: commonv1alpha1.SecretKeyRef{Name: "plex-token", Key: "token"},
			},
			Libraries: libs,
		},
	}
}

func runPlex(t *testing.T, cfg *mediaserversv1alpha1.Plex, withSecret bool) {
	t.Helper()
	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme), "adding client-go scheme")
	require.NoError(t, mediaserversv1alpha1.AddToScheme(scheme), "adding mediaservers scheme")
	b := fake.NewClientBuilder().WithScheme(scheme).
		WithStatusSubresource(&mediaserversv1alpha1.Plex{}).WithObjects(cfg)
	if withSecret {
		b = b.WithObjects(plexSecret())
	}
	c := b.Build()
	r := &PlexReconciler{Client: c, Recorder: events.NewFakeRecorder(50)}
	_, err := r.Reconcile(context.Background(), ctrl.Request{
		Name: "plex", Namespace: "media",
	})
	require.NoError(t, err, "reconcile")
}

func TestPlexCreatesMissingLibrary(t *testing.T) {
	app := &fakePlex{}
	addr := app.serve(t)

	runPlex(t, plexConfig(addr, mediaserversv1alpha1.PlexLibrary{
		Name: "Movies", Type: "movie", Paths: []string{"/media/movies"},
	}), true)

	assert.True(t, app.sawSections("POST"), "declared library was never created")
}

func plexMovies(paths ...string) map[string]any {
	locations := make([]any, 0, len(paths))
	for _, p := range paths {
		locations = append(locations, map[string]any{"path": p})
	}
	return map[string]any{
		"title": "Movies", "key": "1", "type": "movie", "agent": "tv.plex.agents.movie",
		"scanner": "Plex Movie", "language": "en-US", "Location": locations,
	}
}

// An existing section by the same name is never added a second time, and is
// left alone while it matches.
func TestPlexLeavesAMatchingLibraryAlone(t *testing.T) {
	app := &fakePlex{existingLibs: []any{plexMovies("/media/movies")}}
	addr := app.serve(t)

	runPlex(t, plexConfig(addr, mediaserversv1alpha1.PlexLibrary{
		Name: "Movies", Type: "movie", Paths: []string{"/media/movies/"},
	}), true)

	require.True(t, app.sawSections("GET"), "reconcile never listed sections, so the create check is meaningless")
	assert.False(t, app.sawSections("POST"), "recreated a library that already existed")
	assert.False(t, slices.Contains(app.requests, "PUT /library/sections/1"), "edited a library that matched")
}

// An edit sends every setting: the folders replace Plex's, and what the spec
// leaves out keeps Plex's value.
func TestPlexEditsALibraryThatDiffers(t *testing.T) {
	app := &fakePlex{existingLibs: []any{plexMovies("/media/old", "/media/movies")}}
	addr := app.serve(t)

	runPlex(t, plexConfig(addr, mediaserversv1alpha1.PlexLibrary{
		Name: "Movies", Type: "movie", Language: "de-DE", Paths: []string{"/media/movies", "/media/new"},
	}), true)

	app.mu.Lock()
	defer app.mu.Unlock()
	assert.Equal(t, url.Values{
		"agent": {"tv.plex.agents.movie"}, "scanner": {"Plex Movie"}, "language": {"de-DE"},
		"location": {"/media/movies", "/media/new"},
	}, app.queries["PUT /library/sections/1"])
}

func TestPlexRefusesToChangeALibrarysType(t *testing.T) {
	app := &fakePlex{existingLibs: []any{plexMovies("/media/movies")}}
	cfg := plexConfig(app.serve(t), mediaserversv1alpha1.PlexLibrary{Name: "Movies", Type: "show", Paths: []string{"/media/movies"}})
	ready := observePlex(t, cfg, "Ready")
	assert.Contains(t, ready.Message, "the library is a movie library in Plex; changing its type means recreating it")
	assert.Empty(t, app.writes())
}

func TestPlexRefusesALibraryNameTwoLibrariesShare(t *testing.T) {
	app := &fakePlex{existingLibs: []any{plexMovies("/media/movies"), plexMovies("/media/other")}}
	cfg := plexConfig(app.serve(t), mediaserversv1alpha1.PlexLibrary{Name: "Movies", Type: "movie", Paths: []string{"/media/movies"}})
	ready := observePlex(t, cfg, "Ready")
	assert.Contains(t, ready.Message, `Plex has 2 libraries named "Movies"`)
	assert.Empty(t, app.writes())
}

func TestPlexMissingTokenDoesNotContactApp(t *testing.T) {
	app := &fakePlex{}
	addr := app.serve(t)

	runPlex(t, plexConfig(addr), false)

	assert.False(t, app.sawSections("GET"), "contacted the app despite failing to resolve its token")
}

func observePlex(t *testing.T, cfg *mediaserversv1alpha1.Plex, conditionType string) metav1.Condition {
	t.Helper()
	cfg.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{DriftPolicy: "Observe"}
	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, mediaserversv1alpha1.AddToScheme(scheme))
	c := fake.NewClientBuilder().WithScheme(scheme).
		WithStatusSubresource(&mediaserversv1alpha1.Plex{}).WithObjects(cfg, plexSecret()).Build()
	r := &PlexReconciler{Client: c, Recorder: events.NewFakeRecorder(50)}
	key := types.NamespacedName{Namespace: cfg.Namespace, Name: cfg.Name}
	_, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: key})
	require.NoError(t, err)
	require.NoError(t, c.Get(context.Background(), key, cfg))
	i := slices.IndexFunc(cfg.Status.Conditions, func(c metav1.Condition) bool { return c.Type == conditionType })
	require.GreaterOrEqual(t, i, 0, "no %s condition", conditionType)
	return cfg.Status.Conditions[i]
}

func (f *fakePlex) writes() []string {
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

func TestPlexObserveReportsAMissingLibraryWithoutCreatingIt(t *testing.T) {
	app := &fakePlex{}
	drifted := observePlex(t, plexConfig(app.serve(t), mediaserversv1alpha1.PlexLibrary{
		Name: "Movies", Type: "movie", Paths: []string{"/media/movies"},
	}), "Drifted")
	require.True(t, app.sawSections("GET"), "observe never listed the libraries")
	assert.Empty(t, app.writes())
	assert.Equal(t, "DriftDetected", drifted.Reason)
}

// Plex accepts some preferences without ever listing them. Observe mode can't
// read those back, so one the operator never wrote isn't reported as drift.
func TestPlexObserveDoesNotCountPreferencesPlexDoesNotList(t *testing.T) {
	app := &fakePlex{existingLibs: []any{plexMovies()}}
	cfg := plexConfig(app.serve(t), mediaserversv1alpha1.PlexLibrary{Name: "Movies", Type: "movie"})
	cfg.Spec.Network = &mediaserversv1alpha1.PlexNetwork{SecureConnections: "preferred"}
	ready := observePlex(t, cfg, "Ready")
	assert.Empty(t, app.writes())
	assert.Equal(t, metav1.ConditionTrue, ready.Status, ready.Message)
	i := slices.IndexFunc(cfg.Status.Conditions, func(c metav1.Condition) bool { return c.Type == "Drifted" })
	require.GreaterOrEqual(t, i, 0, "no Drifted condition")
	assert.Equal(t, metav1.ConditionFalse, cfg.Status.Conditions[i].Status, cfg.Status.Conditions[i].Message)
}

// Settings Plex lists are compared; settings it accepts without listing them
// (secureConnections, hardware switches) cannot be, and are returned apart.
func TestPlexPreferenceChangesSkipsMatchesAndSeparatesUnlisted(t *testing.T) {
	desired := map[string]string{"FriendlyName": "plex", "FSEventLibraryUpdatesEnabled": "1", "secureConnections": "1"}
	current := map[string]string{"FriendlyName": "plex", "FSEventLibraryUpdatesEnabled": "0"}

	changes, unlisted := plexPreferenceChanges(desired, current)

	assert.Equal(t, map[string]string{"FSEventLibraryUpdatesEnabled": "1"}, changes)
	assert.Equal(t, []string{"secureConnections"}, unlisted)
}

func TestPlexPreferencesUseCurrentPlexNames(t *testing.T) {
	prefs := buildPlexPreferences(mediaserversv1alpha1.PlexSpec{
		Server:     &mediaserversv1alpha1.PlexServer{ScanMyLibraryAutomatically: new(true), ScanMyLibraryPeriodically: new(true)},
		Transcoder: &mediaserversv1alpha1.PlexTranscoder{MaxSimultaneousVideoTranscodes: new(int32(2))},
	})
	assert.Equal(t, map[string]string{
		"FSEventLibraryUpdatesEnabled": "1", "ScheduledLibraryUpdatesEnabled": "1", "TranscodeCountLimit": "2",
	}, prefs)
}

func TestPlexSendsASettingDeclaredEmpty(t *testing.T) {
	var spec mediaserversv1alpha1.PlexSpec
	require.NoError(t, json.Unmarshal([]byte(`{
		"server": {"friendlyName": ""},
		"transcoder": {"transcoderTempDirectory": "", "downloadsTempDirectory": ""},
		"network": {"customServerAccessUrls": "", "allowedNetworks": "", "preferredNetworkInterface": ""}
	}`), &spec))
	assert.Equal(t, map[string]string{
		"FriendlyName": "", "TranscoderTempDirectory": "", "DownloadsTempDirectory": "",
		"customConnections": "", "allowedNetworks": "", "PreferredNetworkInterface": "",
	}, buildPlexPreferences(spec))
}

// Plex accepts a preferences PUT for keys it does not recognise and answers 200,
// so a spec field the builder never maps is silently inert.
func TestPlexServerFieldsAllMapToPreferences(t *testing.T) {
	contract.AssertEveryFieldEmitted(t, &mediaserversv1alpha1.PlexServer{},
		func(s *mediaserversv1alpha1.PlexServer) map[string]string {
			return buildPlexPreferences(mediaserversv1alpha1.PlexSpec{Server: s})
		})
}

func TestPlexTranscoderFieldsAllMapToPreferences(t *testing.T) {
	contract.AssertEveryFieldEmitted(t, &mediaserversv1alpha1.PlexTranscoder{},
		func(s *mediaserversv1alpha1.PlexTranscoder) map[string]string {
			return buildPlexPreferences(mediaserversv1alpha1.PlexSpec{Transcoder: s})
		})
}

func TestPlexNetworkFieldsAllMapToPreferences(t *testing.T) {
	contract.AssertEveryFieldEmitted(t, &mediaserversv1alpha1.PlexNetwork{},
		func(s *mediaserversv1alpha1.PlexNetwork) map[string]string {
			return buildPlexPreferences(mediaserversv1alpha1.PlexSpec{Network: s})
		})
}

// An empty spec must not send preferences at all, so an unset section never
// overwrites settings the CR does not manage.
func TestPlexEmptySpecSendsNoPreferences(t *testing.T) {
	assert.Empty(t, buildPlexPreferences(mediaserversv1alpha1.PlexSpec{}), "empty spec produced preferences")
}

func TestPlexClientSaysWhyItCantConnect(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	for _, tc := range []struct {
		name, url string
		secret    bool
		kind      failure.Kind
	}{
		{"missing token Secret", "http://plex:32400", false, failure.SecretNotFound},
		{"unusable URL", "ftp://plex", true, failure.InvalidConfig},
		{"connects", "http://plex:32400", true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := fake.NewClientBuilder().WithScheme(scheme)
			if tc.secret {
				b = b.WithObjects(plexSecret())
			}
			r := &PlexReconciler{Client: b.Build()}
			_, err := r.connect(context.Background(), plexConfig(tc.url))
			if tc.kind == 0 {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Equal(t, tc.kind, failure.KindOf(err))
		})
	}
}
