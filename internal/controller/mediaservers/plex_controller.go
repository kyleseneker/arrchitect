package mediaservers

import (
	"context"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	mediaserversv1alpha1 "github.com/kyleseneker/arrchitect/api/mediaservers/v1alpha1"
	plexclient "github.com/kyleseneker/arrchitect/internal/client/plex"
	"github.com/kyleseneker/arrchitect/internal/controller/reconciler"
	"github.com/kyleseneker/arrchitect/internal/engine"
	"github.com/kyleseneker/arrchitect/internal/failure"
	"github.com/kyleseneker/arrchitect/internal/httpapi"
)

type PlexReconciler struct {
	client.Client
	APIReader client.Reader
	Recorder  events.EventRecorder
}

// +kubebuilder:rbac:groups=arrchitect.dev,resources=plexes,verbs=get;list;watch;update;patch
// +kubebuilder:rbac:groups=arrchitect.dev,resources=plexes/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=arrchitect.dev,resources=plexes/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch

func (r *PlexReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	return r.integration().Reconcile(ctx, r.Client, r.APIReader, r.Recorder, req)
}

// SetupWithManager sets up the controller with the Manager.
func (r *PlexReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return r.integration().SetupWithManager(mgr, nil, r)
}

func (r *PlexReconciler) integration() reconciler.Integration[*mediaserversv1alpha1.Plex, *plexclient.Client] {
	return reconciler.Integration[*mediaserversv1alpha1.Plex, *plexclient.Client]{
		App:     "plex",
		New:     func() *mediaserversv1alpha1.Plex { return &mediaserversv1alpha1.Plex{} },
		NewList: func() client.ObjectList { return &mediaserversv1alpha1.PlexList{} },
		Connect: r.connect,
		Check: func(ctx context.Context, pc *plexclient.Client, _ *mediaserversv1alpha1.Plex) error {
			return pc.Ping(ctx)
		},
		Sync: func(ctx context.Context, pc *plexclient.Client, config *mediaserversv1alpha1.Plex, pass *engine.Pass) []error {
			problems := reconcilePlexPreferences(ctx, pc, pass, buildPlexPreferences(config.Spec))
			return append(problems, reconcilePlexLibraries(ctx, pc, &pass.Writes, config.Spec.Libraries)...)
		},
	}
}

// plexClient builds the client for a config, or returns the status reason it
// can't.
func (r *PlexReconciler) connect(ctx context.Context, config *mediaserversv1alpha1.Plex) (*plexclient.Client, error) {
	conn := config.Spec.Connection
	hc, err := reconciler.Dial(ctx, r.Client, config.Namespace, reconciler.Endpoint{
		App: "plex", URL: conn.URL, TLS: conn.TLS, Auth: httpapi.AuthPlexToken, Key: &conn.TokenSecretRef,
	})
	if err != nil {
		return nil, err
	}
	return plexclient.NewClient(hc), nil
}

// reconcilePlexLibraries creates the declared libraries Plex does not have.
// Libraries are create-only: an existing one is never changed.
// reconcilePlexLibraries creates each declared library, or keeps an existing
// one's agent, scanner, language and folders as declared.
func reconcilePlexLibraries(
	ctx context.Context, pc *plexclient.Client, w *engine.Writes, libraries []mediaserversv1alpha1.PlexLibrary,
) []error {
	if len(libraries) == 0 {
		return nil
	}
	existing, err := pc.ListLibraries(ctx)
	if err != nil {
		return []error{fmt.Errorf("listLibraries: %w", err)}
	}
	var syncErrors []error
	for _, lib := range libraries {
		current, err := singleLibrary(existing, "plex", "title", lib.Name)
		switch {
		case err != nil:
		case current == nil:
			agent, scanner, lang := plexLibraryDefaults(lib)
			err = w.ApplyChange(engine.Change{Kind: "libraries", Name: lib.Name, Operation: engine.Create}, func() error {
				return pc.CreateLibrary(ctx, lib.Name, lib.Type, agent, scanner, lang, lib.Paths)
			})
		default:
			err = updatePlexLibrary(ctx, pc, w, lib, current)
		}
		if err != nil {
			syncErrors = append(syncErrors, fmt.Errorf("libraries(%s): %w", lib.Name, err))
		}
	}
	return syncErrors
}

// updatePlexLibrary edits a library that differs from its declaration. What
// the spec leaves out keeps Plex's value, since an edit sends every setting.
func updatePlexLibrary(
	ctx context.Context, pc *plexclient.Client, w *engine.Writes, lib mediaserversv1alpha1.PlexLibrary, current map[string]any,
) error {
	if have, _ := current["type"].(string); have != lib.Type {
		return failure.InvalidConfig.Errorf("the library is a %s library in Plex; changing its type means recreating it", have)
	}
	setting := func(declared, key string) string {
		if declared != "" {
			return declared
		}
		have, _ := current[key].(string)
		return have
	}
	agent, scanner, lang := setting(lib.Agent, "agent"), setting(lib.Scanner, "scanner"), setting(lib.Language, "language")
	have, want := cleanPaths(plexLocations(current)), cleanPaths(lib.Paths)
	if agent == current["agent"] && scanner == current["scanner"] && lang == current["language"] &&
		slices.Equal(slices.Sorted(slices.Values(have)), slices.Sorted(slices.Values(want))) {
		return nil
	}
	key, _ := current["key"].(string)
	return w.Apply("libraries", lib.Name, func() error { return pc.UpdateLibrary(ctx, key, agent, scanner, lang, want) })
}

func plexLocations(library map[string]any) []string {
	raw, _ := library["Location"].([]any)
	paths := make([]string, 0, len(raw))
	for _, l := range raw {
		if location, ok := l.(map[string]any); ok {
			if path, _ := location["path"].(string); path != "" {
				paths = append(paths, path)
			}
		}
	}
	return paths
}

// plexLibraryDefaults fills in the agent, scanner and language Plex needs for a
// library type when the spec leaves them out.
func plexLibraryDefaults(lib mediaserversv1alpha1.PlexLibrary) (agent, scanner, lang string) {
	agent, scanner, lang = lib.Agent, lib.Scanner, lib.Language
	if agent == "" {
		switch lib.Type {
		case "movie":
			agent = "tv.plex.agents.movie"
		case "show":
			agent = "tv.plex.agents.series"
		case "artist":
			agent = "tv.plex.agents.music"
		}
	}
	if scanner == "" {
		switch lib.Type {
		case "movie":
			scanner = "Plex Movie"
		case "show":
			scanner = "Plex TV Series"
		case "artist":
			scanner = "Plex Music"
		}
	}
	if lang == "" {
		// Plex takes a locale; a bare "en" is rejected.
		lang = "en-US"
	}
	return agent, scanner, lang
}

func buildPlexPreferences(spec mediaserversv1alpha1.PlexSpec) map[string]string {
	prefs := map[string]string{}
	for section, value := range map[string]any{"server": spec.Server, "transcoder": spec.Transcoder, "network": spec.Network} {
		v := reflect.ValueOf(value)
		if v.IsNil() {
			continue
		}
		v = v.Elem()
		for field := range v.Type().Fields() {
			name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
			id := plexclient.Preferences[section][name]
			fv := v.FieldByIndex(field.Index)
			switch {
			case fv.Kind() == reflect.String && plexclient.Choices[name] != nil && fv.String() != "":
				prefs[id] = plexclient.Choices[name][fv.String()]
			case fv.Kind() == reflect.String && fv.String() != "":
				prefs[id] = fv.String()
			case fv.Kind() == reflect.Pointer && !fv.IsNil() && fv.Elem().Kind() == reflect.String:
				prefs[id] = fv.Elem().String()
			case fv.Kind() == reflect.Pointer && !fv.IsNil() && fv.Elem().Kind() == reflect.Bool:
				prefs[id] = boolTo01(fv.Elem().Bool())
			case fv.Kind() == reflect.Pointer && !fv.IsNil() && fv.Elem().CanInt():
				prefs[id] = strconv.Itoa(int(fv.Elem().Int()))
			case fv.CanInt() && fv.Int() != 0:
				prefs[id] = strconv.Itoa(int(fv.Int()))
			}
		}
	}
	return prefs
}

// plexPreferenceChanges returns the declared preferences whose value differs
// from Plex's, and those Plex does not list and so cannot be compared.
func plexPreferenceChanges(desired, current map[string]string) (map[string]string, []string) {
	changes := map[string]string{}
	var unknown []string
	for key, value := range desired {
		have, ok := current[key]
		switch {
		case !ok:
			unknown = append(unknown, key)
		case have != value:
			changes[key] = value
		}
	}
	slices.Sort(unknown)
	return changes, unknown
}

// reconcilePlexPreferences writes the declared preferences that differ, one
// per request, and returns what could not be read or written. A preference
// Plex doesn't list is compared with what the operator last wrote, so observe
// mode reports one only after it has been written once.
func reconcilePlexPreferences(
	ctx context.Context, pc *plexclient.Client, pass *engine.Pass, desiredPrefs map[string]string,
) []error {
	logger := log.FromContext(ctx)
	var syncErrors []error
	if len(desiredPrefs) > 0 {
		current, err := pc.GetSettings(ctx)
		if err != nil {
			syncErrors = append(syncErrors, fmt.Errorf("reading preferences: %w", err))
		} else {
			changes, unlisted := plexPreferenceChanges(desiredPrefs, current)
			// Some settings (secureConnections, the hardware switches) are accepted
			// but never listed, so what was last written is remembered instead.
			remember := func(key string) string { return "pref/" + key }
			for _, key := range unlisted {
				if pass.SecretsDiffer(remember(key), desiredPrefs[key]) {
					changes[key] = desiredPrefs[key]
				}
			}
			// One key per request: Plex rejects a whole update over one setting it
			// does not have, which would block every other setting.
			for _, key := range slices.Sorted(maps.Keys(changes)) {
				var live any
				if value, ok := current[key]; ok {
					live = engine.ReportFormValue(key, value)
				}
				change := engine.DescribeSetting("settings", key, live, engine.ReportFormValue(key, changes[key]))
				err := pass.ApplyChange(change, func() error {
					if err := pc.SetPreferences(ctx, map[string]string{key: changes[key]}); err != nil {
						return err
					}
					if slices.Contains(unlisted, key) {
						pass.RecordSecrets(remember(key), changes[key])
					}
					return nil
				})
				if err != nil {
					logger.Error(err, "Plex rejected a preference", "setting", key)
					syncErrors = append(syncErrors, fmt.Errorf("preference %s: Plex rejected it (%w); it may need Plex Pass or not exist in this version", key, err))
				}
			}
		}
	}

	return syncErrors
}

// boolTo01 writes b the way Plex's API takes a boolean, as "1" or "0".
func boolTo01(b bool) string {
	if b {
		return "1"
	}
	return "0"
}
