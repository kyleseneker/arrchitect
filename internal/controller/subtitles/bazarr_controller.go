// Package subtitles holds the Bazarr controller.
package subtitles

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	subtitlesv1alpha1 "github.com/kyleseneker/arrchitect/api/subtitles/v1alpha1"
	bazarrclient "github.com/kyleseneker/arrchitect/internal/client/bazarr"
	"github.com/kyleseneker/arrchitect/internal/controller/appref"
	"github.com/kyleseneker/arrchitect/internal/controller/reconciler"
	"github.com/kyleseneker/arrchitect/internal/controller/secretref"
	"github.com/kyleseneker/arrchitect/internal/engine"
	"github.com/kyleseneker/arrchitect/internal/failure"
	"github.com/kyleseneker/arrchitect/internal/httpapi"
	"github.com/kyleseneker/arrchitect/internal/jsondiff"
	"github.com/kyleseneker/arrchitect/internal/secrets"
)

// BazarrReconciler reconciles a Bazarr object.
type BazarrReconciler struct {
	client.Client
	APIReader client.Reader
	Recorder  events.EventRecorder
	Apps      appref.Apps
}

// +kubebuilder:rbac:groups=arrchitect.dev,resources=bazarrs,verbs=get;list;watch;update;patch
// +kubebuilder:rbac:groups=arrchitect.dev,resources=bazarrs/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=arrchitect.dev,resources=bazarrs/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch
// +kubebuilder:rbac:groups=arrchitect.dev,resources=sonarrs;radarrs;jellyfins,verbs=get;list;watch

func (r *BazarrReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	return r.integration().Reconcile(ctx, r.Client, r.APIReader, r.Recorder, req)
}

// SetupWithManager sets up the controller with the Manager.
func (r *BazarrReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return r.integration().SetupWithManager(mgr, r.Apps, r)
}

func (r *BazarrReconciler) integration() reconciler.Integration[*subtitlesv1alpha1.Bazarr, *bazarrclient.Client] {
	return reconciler.Integration[*subtitlesv1alpha1.Bazarr, *bazarrclient.Client]{
		App:      "bazarr",
		New:      func() *subtitlesv1alpha1.Bazarr { return &subtitlesv1alpha1.Bazarr{} },
		NewList:  func() client.ObjectList { return &subtitlesv1alpha1.BazarrList{} },
		AppRefs:  bazarrAppRefs,
		RefKinds: []string{"Sonarr", "Radarr", "Jellyfin"},
		Connect:  r.connect,
		Check: func(ctx context.Context, bc *bazarrclient.Client, _ *subtitlesv1alpha1.Bazarr) error {
			return bc.Ping(ctx)
		},
		Sync:    r.sync,
		Cleanup: cleanupBazarr,
		Prune:   true,
	}
}

func (r *BazarrReconciler) connect(ctx context.Context, config *subtitlesv1alpha1.Bazarr) (*bazarrclient.Client, error) {
	conn := config.Spec.Connection
	hc, err := reconciler.Dial(ctx, r.Client, config.Namespace, reconciler.Endpoint{
		App: "bazarr", URL: conn.URL, TLS: conn.TLS, Auth: httpapi.AuthAPIKey, Key: &conn.APIKeySecretRef,
		Options: bazarrclient.HTTPOptions(),
	})
	if err != nil {
		return nil, err
	}
	return bazarrclient.NewClient(hc), nil
}

func (r *BazarrReconciler) sync(ctx context.Context, bc *bazarrclient.Client, config *subtitlesv1alpha1.Bazarr, pass *engine.Pass) []error {
	desired, problems := r.bazarrDesired(ctx, config)
	settings, err := bc.GetSettings(ctx)
	if err != nil {
		return append(problems, fmt.Errorf("reading settings: %w", err))
	}
	var profiles *bazarrProfiles
	if desired.Has(profilesField) {
		existing, err := bc.GetLanguageProfiles(ctx)
		if err != nil {
			return append(problems, fmt.Errorf("reading language profiles: %w", err))
		}
		profiles, err = planBazarrProfiles(desired.Get(profilesField), existing, pass.PruneEnabled, pass.Owned)
		if err != nil {
			problems = append(problems, fmt.Errorf("languages: %w", err))
			desired.Del(profilesField)
		} else {
			desired.Set(profilesField, profiles.send)
		}
	}
	var enabled []string
	if desired.Has(bazarrclient.EnabledLanguagesField) {
		if enabled, err = bc.EnabledLanguages(ctx); err != nil {
			return append(problems, fmt.Errorf("reading languages: %w", err))
		}
	}
	if err := resolveBazarrDefaultProfiles(ctx, bc, config.Spec, desired); err != nil {
		problems = append(problems, fmt.Errorf("general: %w", err))
	}
	if err := resolveBazarrJellyfinLibraries(ctx, bc, desired); err != nil {
		problems = append(problems, fmt.Errorf("jellyfin: %w", err))
	}
	keepBazarrProviders(config.Spec.Providers, settings, desired)
	changes := bazarrChanges(desired, settings, profiles.stored(), enabled)
	if items, err := r.bazarrNotificationChanges(ctx, config.Namespace, config.Spec.Notifications, settings); err != nil {
		problems = append(problems, fmt.Errorf("notifications: %w", err))
	} else if len(items) > 0 {
		changes[notificationsField] = items
	}

	// One request with only what differs: every save reconnects Bazarr to
	// Sonarr and Radarr, and enabling useSonarr in a request before the one
	// carrying the connection hangs while Bazarr retries 127.0.0.1.
	err = pass.ApplyBatch(bazarrChangeList(changes, settings, enabled), func() error {
		if err := bc.PostForm(ctx, "/api/system/settings", changes); err != nil {
			return err
		}
		if changes.Has(profilesField) {
			profiles.saved(pass.Owned)
		}
		return nil
	})
	if err != nil {
		log.FromContext(ctx).Error(err, "failed to write Bazarr settings")
		problems = append(problems, fmt.Errorf("settings: %w", err))
	}
	return problems
}

// bazarrDesired renders every declared setting as the form fields Bazarr's
// settings endpoint takes. Sections whose Secrets cannot be read are left out
// and reported, so the rest still reconcile.
func (r *BazarrReconciler) bazarrDesired(ctx context.Context, config *subtitlesv1alpha1.Bazarr) (url.Values, []error) {
	spec := config.Spec
	form := url.Values{}
	var problems []error
	merge := func(v url.Values) { maps.Copy(form, v) }

	if spec.General != nil {
		general := *spec.General
		general.RemoveProfileTags = engine.TagLabels(general.RemoveProfileTags)
		merge(bazarrclient.StructToFormData(bazarrGeneral, &general))
		merge(bazarrPathMappings(spec.General))
	}
	if spec.SubSync != nil {
		merge(bazarrclient.StructToFormData("subsync", spec.SubSync))
	}
	for _, c := range []struct {
		section string
		conn    subtitlesv1alpha1.BazarrAppConnection
	}{{"sonarr", spec.Sonarr}, {"radarr", spec.Radarr}} {
		if reflect.ValueOf(c.conn).IsZero() {
			continue
		}
		conn, err := r.resolveConnection(ctx, config.Namespace, c.conn)
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", c.section, err))
			continue
		}
		key, err := secrets.ResolveSecretKeyRef(ctx, r.Client, config.Namespace, *conn.APIKeySecretRef)
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: resolving apiKeySecretRef: %w", c.section, err))
			continue
		}
		conn.ExcludedTags = engine.TagLabels(conn.ExcludedTags)
		merge(bazarrclient.StructToFormData(c.section, conn))
		form.Set(fmt.Sprintf("settings-%s-apikey", c.section), key)
	}
	if spec.Jellyfin != nil {
		jellyfin, err := r.bazarrJellyfinForm(ctx, config.Namespace, spec.Jellyfin)
		if err != nil {
			problems = append(problems, fmt.Errorf("jellyfin: %w", err))
		} else {
			merge(jellyfin)
		}
	}
	if len(spec.Providers) > 0 {
		providers, err := r.bazarrProviderForm(ctx, config.Namespace, spec.Providers)
		if err != nil {
			problems = append(problems, err)
		} else {
			merge(providers)
		}
	}
	if spec.Languages != nil {
		languages, err := bazarrclient.LanguagesForm(spec.Languages)
		if err != nil {
			problems = append(problems, fmt.Errorf("languages: %w", err))
		} else {
			merge(languages)
		}
	}
	return form, problems
}

// resolveConnection returns conn with its appRef, if any, replaced by the
// referenced resource's address and API key Secret. A reference sets the whole
// address, with the base path of an app at the root as "", which is how Bazarr
// stores "/" once it has used it.
func (r *BazarrReconciler) resolveConnection(
	ctx context.Context, namespace string, conn subtitlesv1alpha1.BazarrAppConnection,
) (subtitlesv1alpha1.BazarrAppConnection, error) {
	if conn.AppRef != nil {
		app, addr, err := appref.ResolveAddress(ctx, r.Client, r.Apps, namespace, *conn.AppRef)
		if err != nil {
			return conn, fmt.Errorf("appRef: %w", err)
		}
		conn.Host, conn.Port, conn.SSL, conn.BaseURL, conn.APIKeySecretRef = addr.Host, addr.Port, &addr.TLS, &addr.Base, app.APIKeySecretRef
	}
	if conn.APIKeySecretRef == nil {
		return conn, failure.InvalidConfig.Errorf("no API key Secret")
	}
	return conn, nil
}

func bazarrAppRefs(o client.Object) []commonv1alpha1.AppRef {
	spec := o.(*subtitlesv1alpha1.Bazarr).Spec
	var refs []commonv1alpha1.AppRef
	candidates := []*commonv1alpha1.AppRef{spec.Sonarr.AppRef, spec.Radarr.AppRef}
	if spec.Jellyfin != nil {
		candidates = append(candidates, spec.Jellyfin.AppRef)
	}
	for _, ref := range candidates {
		if ref != nil {
			refs = append(refs, *ref)
		}
	}
	return refs
}

// bazarrJellyfinForm renders Bazarr's Jellyfin integration, turned on, with
// the declared library names; resolveBazarrJellyfinLibraries adds their ids. An
// empty list clears a kind's libraries and stops refreshing it.
func (r *BazarrReconciler) bazarrJellyfinForm(
	ctx context.Context, namespace string, jf *subtitlesv1alpha1.BazarrJellyfin,
) (url.Values, error) {
	if jf.AppRef != nil {
		app, err := appref.Resolve(ctx, r.Client, r.Apps, namespace, *jf.AppRef)
		if err != nil {
			return nil, fmt.Errorf("appRef: %w", err)
		}
		if app.APIKeySecretRef == nil {
			return nil, failure.InvalidConfig.Errorf("appRef: Jellyfin %q sets no API key Secret", jf.AppRef.Name)
		}
		resolved := *jf
		resolved.URL, resolved.APIKeySecretRef = app.URL, app.APIKeySecretRef
		jf = &resolved
	}
	if jf.APIKeySecretRef == nil {
		return nil, failure.InvalidConfig.Errorf("no API key Secret")
	}
	key, err := secrets.ResolveSecretKeyRef(ctx, r.Client, namespace, *jf.APIKeySecretRef)
	if err != nil {
		return nil, fmt.Errorf("resolving apiKeySecretRef: %w", err)
	}
	form := url.Values{
		"settings-general-use_jellyfin": {"true"},
		"settings-jellyfin-url":         {strings.TrimSuffix(jf.URL, "/")},
		"settings-jellyfin-apikey":      {key},
	}
	if jf.RefreshMethod != "" {
		form.Set("settings-jellyfin-refresh_method", jf.RefreshMethod)
	}
	for _, l := range []struct {
		kind  string
		names []string
	}{{"movie", jf.MovieLibraryNames}, {"series", jf.SeriesLibraryNames}} {
		switch {
		case l.names == nil:
		case len(l.names) == 0:
			form.Set("settings-jellyfin-"+l.kind+"_library", "")
			form.Set("settings-jellyfin-"+l.kind+"_library_ids", "")
			form.Set("settings-jellyfin-update_"+l.kind+"_library", "false")
		default:
			form["settings-jellyfin-"+l.kind+"_library"] = slices.Clone(l.names)
			form.Set("settings-jellyfin-update_"+l.kind+"_library", "true")
		}
	}
	return form, nil
}

// bazarrJellyfinLibraryKinds pairs each kind of library Bazarr refreshes with
// the Jellyfin collection type it must be.
var bazarrJellyfinLibraryKinds = []struct{ kind, collection, label string }{
	{"movie", "movies", "movie"}, {"series", "tvshows", "TV"},
}

// resolveBazarrJellyfinLibraries adds the ids of the declared Jellyfin
// libraries, which Bazarr finds items by. It asks Bazarr, so the lookup takes
// the path Bazarr's own refreshes will. A kind whose libraries aren't all
// found keeps its stored settings, and one with none to find needs no lookup.
func resolveBazarrJellyfinLibraries(ctx context.Context, bc *bazarrclient.Client, form url.Values) error {
	var libraries []bazarrclient.JellyfinLibrary
	listed := false
	var errs []error
	for _, k := range bazarrJellyfinLibraryKinds {
		key := "settings-jellyfin-" + k.kind + "_library"
		if !refreshesBazarrJellyfin(form, k.kind) {
			continue
		}
		if !listed {
			var err error
			libraries, err = bc.JellyfinLibraries(ctx, form.Get("settings-jellyfin-url"), form.Get("settings-jellyfin-apikey"))
			if err != nil {
				for _, other := range bazarrJellyfinLibraryKinds {
					if refreshesBazarrJellyfin(form, other.kind) {
						dropBazarrJellyfinLibraries(form, other.kind)
					}
				}
				return fmt.Errorf("listing Jellyfin's libraries, which needs Bazarr 1.6.0 or later: %w", err)
			}
			listed = true
		}
		ids, err := jellyfinLibraryIDs(libraries, form[key], k.collection, k.label)
		if err != nil {
			dropBazarrJellyfinLibraries(form, k.kind)
			errs = append(errs, fmt.Errorf("%sLibraryNames: %w", k.kind, err))
			continue
		}
		form[key+"_ids"] = ids
	}
	return failure.Join(errs...)
}

// refreshesBazarrJellyfin reports whether form names libraries of a kind.
func refreshesBazarrJellyfin(form url.Values, kind string) bool {
	return form.Get("settings-jellyfin-update_"+kind+"_library") == "true"
}

func dropBazarrJellyfinLibraries(form url.Values, kind string) {
	key := "settings-jellyfin-" + kind + "_library"
	form.Del(key)
	form.Del(key + "_ids")
	form.Del("settings-jellyfin-update_" + kind + "_library")
}

// jellyfinLibraryIDs looks each name up among the libraries of one collection
// type.
func jellyfinLibraryIDs(libraries []bazarrclient.JellyfinLibrary, names []string, collection, label string) ([]string, error) {
	if len(libraries) == 0 {
		return nil, errors.New("no Jellyfin libraries came back from Bazarr; check that it reaches Jellyfin with this URL and API key")
	}
	var ofType []bazarrclient.JellyfinLibrary
	var have []string
	for _, l := range libraries {
		if l.Type == collection {
			ofType = append(ofType, l)
			have = append(have, strconv.Quote(l.Name))
		}
	}
	ids := make([]string, 0, len(names))
	for _, name := range names {
		library, found, err := engine.One(ofType, func(l bazarrclient.JellyfinLibrary) string { return l.Name }, name,
			"jellyfin", label+" libraries")
		switch {
		case err != nil:
			return nil, err
		case !found:
			return nil, failure.ReferenceNotFound.Errorf("no Jellyfin %s library named %q; Bazarr finds [%s]", label, name, strings.Join(have, ", "))
		}
		ids = append(ids, library.ID)
	}
	return ids, nil
}

// bazarrPathMappings sends each mapping as Bazarr's form does, "from,to".
func bazarrPathMappings(g *subtitlesv1alpha1.BazarrGeneral) url.Values {
	form := url.Values{}
	for name, mappings := range map[string][]subtitlesv1alpha1.BazarrPathMapping{
		"pathMappings": g.PathMappings, "pathMappingsMovie": g.PathMappingsMovie,
	} {
		if mappings == nil {
			continue
		}
		values := []string{""}
		if len(mappings) > 0 {
			values = values[:0]
		}
		for _, m := range mappings {
			values = append(values, m.RemotePath+","+m.LocalPath)
		}
		form["settings-general-"+bazarrclient.SettingName(bazarrGeneral, name)] = values
	}
	return form
}

// resolveBazarrDefaultProfiles turns the declared default profile names into
// the ids Bazarr stores, looking in the declared profiles before Bazarr's, and
// turns each default on. An empty name turns it off, and an unknown one drops
// the setting.
func resolveBazarrDefaultProfiles(ctx context.Context, bc *bazarrclient.Client, spec subtitlesv1alpha1.BazarrSpec, form url.Values) error {
	if spec.General == nil {
		return nil
	}
	declared := engine.NamedIDs{}
	if spec.Languages != nil {
		for _, p := range spec.Languages.Profiles {
			declared[p.Name] = append(declared[p.Name], int(p.ProfileID))
		}
	}
	var stored engine.NamedIDs
	var errs []error
	for _, d := range []struct {
		field   string
		profile *string
		enabled string
	}{
		{"seriesDefaultProfileName", spec.General.SeriesDefaultProfileName, "settings-general-serie_default_enabled"},
		{"movieDefaultProfileName", spec.General.MovieDefaultProfileName, "settings-general-movie_default_enabled"},
	} {
		if d.profile == nil {
			continue
		}
		name := *d.profile
		if name == "" {
			form.Set(d.enabled, "false")
			continue
		}
		key := "settings-general-" + bazarrclient.SettingName(bazarrGeneral, d.field)
		id, found, err := declared.Find(name)
		if err == nil && !found {
			if stored == nil {
				existing, err := bc.GetLanguageProfiles(ctx)
				if err != nil {
					form.Del(key)
					errs = append(errs, fmt.Errorf("%s: reading language profiles: %w", d.field, err))
					continue
				}
				stored = engine.NamedIDs{}
				for _, p := range existing {
					if profileID, ok := p["profileId"].(float64); ok {
						storedName, _ := p["name"].(string)
						stored[storedName] = append(stored[storedName], int(profileID))
					}
				}
			}
			id, found, err = stored.Find(name)
		}
		switch {
		case err != nil:
			form.Del(key)
			errs = append(errs, fmt.Errorf("%s: %w", d.field, engine.Duplicated("bazarr", "languageProfiles", name,
				max(len(declared[name]), len(stored[name])))))
			continue
		case !found:
			form.Del(key)
			errs = append(errs, failure.ReferenceNotFound.Errorf("%s: Bazarr has no language profile named %q", d.field, name))
			continue
		}
		form.Set(key, strconv.Itoa(id))
		form.Set(d.enabled, "true")
	}
	return failure.Join(errs...)
}

// enabledProvidersField is Bazarr's list of the providers that are on.
const enabledProvidersField = "settings-general-enabled_providers"

// bazarrProviderForm renders the declared providers' settings and lists the
// ones to turn on; keepBazarrProviders adds the rest of Bazarr's list.
func (r *BazarrReconciler) bazarrProviderForm(ctx context.Context, namespace string, providers []subtitlesv1alpha1.BazarrProvider) (url.Values, error) {
	form := url.Values{enabledProvidersField: {}}
	for _, p := range providers {
		if p.Enabled == nil || *p.Enabled {
			form.Add(enabledProvidersField, p.Name)
		}
		values, err := secretref.FieldValues(ctx, r.Client, namespace, "settings", p.Settings)
		if err != nil {
			return nil, fmt.Errorf("providers(%s): %w", p.Name, err)
		}
		for k, v := range values {
			text, ok := v.(string)
			if !ok {
				text = fmt.Sprint(v)
			}
			form.Set(fmt.Sprintf("settings-%s-%s", p.Name, k), text)
		}
	}
	return form, nil
}

// keepBazarrProviders adds the providers Bazarr has on that aren't declared.
// Bazarr replaces the whole list, so one missing from it would be turned off.
// Its form sends an empty list as one empty value.
func keepBazarrProviders(declared []subtitlesv1alpha1.BazarrProvider, settings map[string]any, form url.Values) {
	if !form.Has(enabledProvidersField) {
		return
	}
	general, _ := settings[bazarrGeneral].(map[string]any)
	stored, _ := general["enabled_providers"].([]any)
	var enabled []string
	for _, v := range stored {
		name := fmt.Sprint(v)
		if !slices.ContainsFunc(declared, func(p subtitlesv1alpha1.BazarrProvider) bool { return p.Name == name }) {
			enabled = append(enabled, name)
		}
	}
	enabled = append(enabled, form[enabledProvidersField]...)
	if len(enabled) == 0 {
		enabled = []string{""}
	}
	form[enabledProvidersField] = enabled
}

// bazarrChanges returns the desired form fields whose value differs from what
// Bazarr reports, so a reconcile writes nothing when nothing changed.
// notificationsField carries each notification provider to change, as JSON.
const notificationsField = "notifications-providers"

// bazarrNotificationChanges is each declared notification provider whose
// enabled flag or URL differs, as the JSON Bazarr's settings form takes. Bazarr
// sets both from the item, so an unset one keeps its stored value.
func (r *BazarrReconciler) bazarrNotificationChanges(
	ctx context.Context, namespace string, declared []subtitlesv1alpha1.BazarrNotification, settings map[string]any,
) ([]string, error) {
	notifications, _ := settings["notifications"].(map[string]any)
	providers, _ := notifications["providers"].([]any)
	current := map[string]map[string]any{}
	for _, p := range providers {
		if provider, ok := p.(map[string]any); ok {
			name, _ := provider["name"].(string)
			current[name] = provider
		}
	}
	var items []string
	for _, n := range declared {
		have, ok := current[n.Name]
		if !ok {
			return nil, failure.InvalidConfig.Errorf("Bazarr has no notification provider named %q", n.Name)
		}
		want := map[string]any{"name": n.Name, "enabled": have["enabled"], "url": have["url"]}
		if n.Enabled != nil {
			want["enabled"] = *n.Enabled
		}
		if n.URLSecretRef != nil {
			u, err := secrets.ResolveSecretKeyRef(ctx, r.Client, namespace, *n.URLSecretRef)
			if err != nil {
				return nil, fmt.Errorf("%s url: %w", n.Name, err)
			}
			want["url"] = u
		}
		if want["enabled"] == have["enabled"] && want["url"] == have["url"] {
			continue
		}
		raw, err := json.Marshal(want)
		if err != nil {
			return nil, err
		}
		items = append(items, string(raw))
	}
	return items, nil
}

func bazarrChanges(desired url.Values, settings map[string]any, profiles []map[string]any, enabled []string) url.Values {
	changes := url.Values{}
	for key, values := range desired {
		switch key {
		case profilesField:
			if !sameBazarrProfiles(profiles, values[0]) {
				changes[key] = values
			}
			continue
		case bazarrclient.EnabledLanguagesField:
			if !slices.Equal(slices.Sorted(slices.Values(values)), slices.Sorted(slices.Values(enabled))) {
				changes[key] = values
			}
			continue
		}
		section, name, _ := strings.Cut(strings.TrimPrefix(key, "settings-"), "-")
		current, _ := settings[section].(map[string]any)
		if (section == "sonarr" || section == "radarr") && name == "base_url" && sameBazarrBaseURL(current[name], values[0]) {
			continue
		}
		if !bazarrSettingMatches(current[name], values) {
			changes[key] = values
		}
	}
	return changes
}

// sameBazarrBaseURL compares base paths without their outer slashes, which
// Bazarr adds and trims in its own settings each time it builds an app's URL.
func sameBazarrBaseURL(current any, want string) bool {
	return strings.Trim(bazarrScalarText(current), "/") == strings.Trim(want, "/")
}

// bazarrChangeList names each change by the spec field it comes from and the
// setting Bazarr keeps it in.
func bazarrChangeList(changes url.Values, settings map[string]any, enabled []string) []engine.Change {
	out := make([]engine.Change, 0, len(changes))
	for key, values := range changes {
		section, field, _ := strings.Cut(strings.TrimPrefix(key, "settings-"), "-")
		kind, name := bazarrSpecField(section, field), field
		if kind == bazarrProviders && section != bazarrGeneral {
			name = section + "." + field
		}
		switch key {
		case bazarrclient.EnabledLanguagesField:
			out = append(out, engine.DescribeSetting(kind, name, enabled, values))
		case profilesField, notificationsField:
			out = append(out, engine.Change{Kind: kind, Name: name})
		default:
			live, _ := settings[section].(map[string]any)
			before, after := bazarrReportValues(section, field, live[field], values)
			out = append(out, engine.DescribeSetting(kind, name, before, after))
		}
	}
	slices.SortFunc(out, func(a, b engine.Change) int {
		return strings.Compare(a.Kind+"("+a.Name+")", b.Kind+"("+b.Name+")")
	})
	return out
}

const (
	// bazarrGeneral is Bazarr's section for its general settings.
	bazarrGeneral = "general"
	// bazarrProviders is the spec field of subtitle providers.
	bazarrProviders = "providers"
)

// bazarrSpecField is the spec field a Bazarr setting comes from. Two general
// settings come from other fields, and any section Bazarr doesn't have for
// itself is a provider's.
func bazarrSpecField(section, name string) string {
	switch {
	case section == bazarrGeneral && name == "enabled_providers":
		return bazarrProviders
	case section == bazarrGeneral && name == "use_jellyfin":
		return "jellyfin"
	}
	switch section {
	case "subsync":
		return "subSync"
	case bazarrGeneral, "sonarr", "radarr", "jellyfin", "languages", "notifications":
		return section
	}
	return bazarrProviders
}

func bazarrReportValues(section, field string, live any, values []string) (any, any) {
	// These settings use repeated form parameters, even when the list has one element.
	switch field {
	case "enabled_providers", "remove_profile_tags", "excluded_tags", "excluded_series_types",
		"movie_library", "series_library", "movie_library_ids", "series_library_ids":
		if len(values) == 1 && values[0] == "" {
			return live, []string{}
		}
		return live, values
	}
	if len(values) != 1 {
		return live, values
	}
	if section == bazarrGeneral && (field == "minimum_score" || field == "minimum_score_movie") {
		return bazarrReportScore(bazarrScalarText(live)), bazarrReportScore(values[0])
	}
	return live, engine.ReportFormValue(field, values[0])
}

// Only valid numeric scores can enter a report, even if the app returns unexpected data.
func bazarrReportScore(value string) any {
	score, err := strconv.Atoi(value)
	if err != nil || score < 0 || score > 100 {
		return nil
	}
	return score
}

// bazarrSettingMatches compares a stored setting with its form value(s). Lists
// (enabled providers and languages) compare as sets.
func bazarrSettingMatches(current any, values []string) bool {
	if list, ok := current.([]any); ok {
		want := values
		if len(values) == 1 && strings.HasPrefix(values[0], "[") {
			if err := json.Unmarshal([]byte(values[0]), &want); err != nil {
				return false
			}
		}
		want = slices.DeleteFunc(slices.Clone(want), func(v string) bool { return v == "" })
		have := make([]string, 0, len(list))
		for _, v := range list {
			if pair, ok := v.([]any); ok {
				parts := make([]string, 0, len(pair))
				for _, part := range pair {
					parts = append(parts, fmt.Sprint(part))
				}
				have = append(have, strings.Join(parts, ","))
				continue
			}
			have = append(have, fmt.Sprint(v))
		}
		return slices.Equal(slices.Sorted(slices.Values(have)), slices.Sorted(slices.Values(want)))
	}
	return len(values) == 1 && bazarrScalarText(current) == values[0]
}

func bazarrScalarText(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	default:
		return fmt.Sprint(x)
	}
}

// sameBazarrProfiles compares only the keys the operator sends. Bazarr reports
// originalFormat as 0/1, which Covers allows.
func sameBazarrProfiles(current []map[string]any, desiredJSON string) bool {
	var want []any
	if err := json.Unmarshal([]byte(desiredJSON), &want); err != nil {
		return false
	}
	have := make([]any, len(current))
	for i, p := range current {
		have[i] = p
	}
	byID := func(list []any) {
		slices.SortStableFunc(list, func(a, b any) int {
			ai, _ := a.(map[string]any)["profileId"].(float64)
			bi, _ := b.(map[string]any)["profileId"].(float64)
			return int(ai - bi)
		})
	}
	if len(have) != len(want) {
		return false
	}
	byID(have)
	byID(want)
	return jsondiff.Covers(any(have), any(want))
}
