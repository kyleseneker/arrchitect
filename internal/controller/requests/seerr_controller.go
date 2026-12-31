// Package requests holds the Seerr controller.
package requests

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	requestsv1alpha1 "github.com/kyleseneker/arrchitect/api/requests/v1alpha1"
	seerrclient "github.com/kyleseneker/arrchitect/internal/client/seerr"
	"github.com/kyleseneker/arrchitect/internal/controller/appref"
	"github.com/kyleseneker/arrchitect/internal/controller/reconciler"
	"github.com/kyleseneker/arrchitect/internal/controller/secretref"
	"github.com/kyleseneker/arrchitect/internal/engine"
	"github.com/kyleseneker/arrchitect/internal/failure"
	"github.com/kyleseneker/arrchitect/internal/httpapi"
	"github.com/kyleseneker/arrchitect/internal/jsondiff"
	"github.com/kyleseneker/arrchitect/internal/secrets"
)

// SeerrReconciler reconciles a Seerr object.
type SeerrReconciler struct {
	client.Client
	APIReader client.Reader
	Recorder  events.EventRecorder
	Apps      appref.Apps
}

// +kubebuilder:rbac:groups=arrchitect.dev,resources=seerrs,verbs=get;list;watch;update;patch
// +kubebuilder:rbac:groups=arrchitect.dev,resources=seerrs/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=arrchitect.dev,resources=seerrs/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch
// +kubebuilder:rbac:groups=arrchitect.dev,resources=sonarrs;radarrs;jellyfins;plexes,verbs=get;list;watch

func (r *SeerrReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	return r.integration().Reconcile(ctx, r.Client, r.APIReader, r.Recorder, req)
}

// SetupWithManager sets up the controller with the Manager.
func (r *SeerrReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return r.integration().SetupWithManager(mgr, r.Apps, r)
}

func (r *SeerrReconciler) integration() reconciler.Integration[*requestsv1alpha1.Seerr, *seerrConn] {
	return reconciler.Integration[*requestsv1alpha1.Seerr, *seerrConn]{
		App:      "seerr",
		New:      func() *requestsv1alpha1.Seerr { return &requestsv1alpha1.Seerr{} },
		NewList:  func() client.ObjectList { return &requestsv1alpha1.SeerrList{} },
		AppRefs:  seerrAppRefs,
		RefKinds: []string{"Sonarr", "Radarr", "Jellyfin", "Plex"},
		Connect:  r.connect,
		Check:    r.check,
		Sync:     r.sync,
		Cleanup:  r.cleanup,
		Prune:    true,
	}
}

// seerrConn is a Seerr client for one resource, and what check found before a
// sync: whether Seerr is set up, and its media server.
type seerrConn struct {
	sc          *seerrclient.Client
	config      *requestsv1alpha1.Seerr
	initialized bool
	media       seerrMediaServer
	mediaErr    error
}

func (c *seerrConn) BaseURL() string {
	return c.sc.BaseURL()
}

func (r *SeerrReconciler) connect(ctx context.Context, config *requestsv1alpha1.Seerr) (*seerrConn, error) {
	hc, err := reconciler.Dial(ctx, r.Client, config.Namespace, reconciler.Endpoint{
		App: "seerr", URL: config.Spec.Connection.URL, TLS: config.Spec.Connection.TLS, Auth: httpapi.AuthSession,
	})
	if err != nil {
		return nil, err
	}
	return &seerrConn{sc: seerrclient.NewClient(hc), config: config}, nil
}

// check reads whether Seerr is set up and signs in for a sync.
func (r *SeerrReconciler) check(ctx context.Context, conn *seerrConn, config *requestsv1alpha1.Seerr) error {
	var err error
	if conn.initialized, err = conn.sc.IsInitialized(ctx); err != nil {
		return err
	}
	if !conn.initialized && reconciler.ObserveOnly(config.Spec.Reconcile) {
		// Signing in to a Seerr that has not been set up configures its media
		// server, so observe mode goes no further.
		return nil
	}
	conn.media, conn.mediaErr = r.mediaServer(ctx, config)
	if conn.mediaErr != nil && (config.Spec.Connection.APIKeySecretRef == nil || !conn.initialized) {
		return conn.mediaErr
	}
	return r.establishSession(ctx, conn.sc, config, conn.media)
}

func (r *SeerrReconciler) sync(ctx context.Context, conn *seerrConn, config *requestsv1alpha1.Seerr, pass *engine.Pass) []error {
	logger := log.FromContext(ctx)
	sc := conn.sc
	if !conn.initialized {
		config.Status.Initialized = &conn.initialized
		err := pass.Apply("settings", "initialization", func() error {
			return r.setup(ctx, sc, &pass.Writes, pass.Owned, config, conn.media)
		})
		if err != nil {
			return []error{err}
		}
		if pass.Observe {
			return nil
		}
	}
	initialized := true
	config.Status.Initialized = &initialized

	problems := reconcileSeerrMediaServer(ctx, sc, &pass.Writes, conn.media, conn.mediaErr, config.Spec.LibraryNames)
	for _, k := range seerrServers(config.Spec) {
		kind, declared := k.kind, k.servers
		failed := r.reconcileServiceConnections(ctx, sc, &pass.Writes, pass.Owned, config, kind, declared)
		if len(failed) == 0 {
			names := make([]string, 0, len(declared))
			for _, d := range declared {
				names = append(names, d.Name)
			}
			failed = pass.PruneKinds(ctx, []engine.Kind{seerrServiceKind(sc, kind)}, map[string][]string{kind: names}, nil)
		}
		for _, problem := range failed {
			logger.Error(problem, "failed to reconcile connection", "service", kind)
		}
		problems = append(problems, failed...)
	}
	if config.Spec.Main != nil {
		if err := reconcileSeerrMainSettings(ctx, sc, &pass.Writes, config.Spec.Main); err != nil {
			logger.Error(err, "failed to reconcile main settings")
			problems = append(problems, fmt.Errorf("main: %w", err))
		}
	}
	if config.Spec.Network != nil {
		if err := reconcileSeerrNetwork(ctx, sc, &pass.Writes, config.Spec.Network); err != nil {
			problems = append(problems, fmt.Errorf("network: %w", err))
		}
	}
	if config.Spec.MetadataProviders != nil {
		if err := reconcileSeerrMetadataProviders(ctx, sc, &pass.Writes, config.Spec.MetadataProviders); err != nil {
			problems = append(problems, fmt.Errorf("metadataProviders: %w", err))
		}
	}
	problems = append(problems, reconcileSeerrJobSchedules(ctx, sc, &pass.Writes, config.Spec.JobSchedules)...)
	for _, agent := range config.Spec.Notifications {
		options, err := secretref.FieldValues(ctx, r.Client, config.Namespace, "options", agent.Options)
		if err == nil {
			err = reconcileSeerrNotificationAgent(ctx, sc, &pass.Writes, agent, options)
		}
		if err != nil {
			logger.Error(err, "failed to reconcile notification agent", "agent", agent.Agent)
			problems = append(problems, fmt.Errorf("notifications(%s): %w", agent.Agent, err))
		}
	}
	return problems
}

type seerrServerKind struct {
	kind    string
	servers []requestsv1alpha1.SeerrServiceConnection
}

// seerrServers lists the declared servers of each kind that has any.
func seerrServers(spec requestsv1alpha1.SeerrSpec) []seerrServerKind {
	var kinds []seerrServerKind
	if len(spec.Sonarr) > 0 {
		kinds = append(kinds, seerrServerKind{"sonarr", spec.Sonarr})
	}
	if len(spec.Radarr) > 0 {
		kinds = append(kinds, seerrServerKind{"radarr", spec.Radarr})
	}
	return kinds
}

// seerrServiceKind is Seerr's list of connections to Sonarr or Radarr.
func seerrServiceKind(sc *seerrclient.Client, kind string) engine.Kind {
	return engine.Kind{
		Name: kind,
		List: func(ctx context.Context) ([]map[string]any, error) { return sc.Services(ctx, kind) },
		Remove: func(ctx context.Context, id int) error {
			return sc.DeleteService(ctx, kind, id)
		},
	}
}

// cleanup signs in with only what deletion needs and deletes the Sonarr and
// Radarr connections the operator created, for deletionPolicy Delete. An API
// key is enough: the media server need not be reachable.
func (r *SeerrReconciler) cleanup(ctx context.Context, conn *seerrConn, owned *engine.Ownership) error {
	config := conn.config
	media, err := r.mediaServer(ctx, config)
	if err != nil && config.Spec.Connection.APIKeySecretRef == nil {
		return err
	}
	if err := r.establishSession(ctx, conn.sc, config, media); err != nil {
		return err
	}
	return owned.CleanupKinds(ctx, []engine.Kind{seerrServiceKind(conn.sc, "sonarr"), seerrServiceKind(conn.sc, "radarr")})
}

// setup runs Seerr's first-time setup: the media server's libraries, the Sonarr
// and Radarr connections and the main settings, then marks Seerr initialized.
func (r *SeerrReconciler) setup(
	ctx context.Context, sc *seerrclient.Client, writes *engine.Writes, owned *engine.Ownership, config *requestsv1alpha1.Seerr,
	media seerrMediaServer,
) error {
	logger := log.FromContext(ctx)
	var initErrors []error

	if media.jellyfin != nil {
		if err := syncJellyfinLibraries(ctx, sc, writes, media.jellyfin, config.Spec.LibraryNames); err != nil {
			logger.Error(err, "failed to configure Jellyfin libraries")
			initErrors = append(initErrors, err)
		}
	}
	if media.plex != nil {
		if err := syncPlexLibraries(ctx, sc, writes, media.plex, config.Spec.LibraryNames); err != nil {
			logger.Error(err, "failed to configure Plex libraries")
			initErrors = append(initErrors, err)
		}
	}

	for _, k := range seerrServers(config.Spec) {
		for _, problem := range r.reconcileServiceConnections(ctx, sc, writes, owned, config, k.kind, k.servers) {
			logger.Error(problem, "failed to configure connection during initialization", "service", k.kind)
			initErrors = append(initErrors, fmt.Errorf("init: %w", problem))
		}
	}
	if config.Spec.Main != nil {
		if err := reconcileSeerrMainSettings(ctx, sc, writes, config.Spec.Main); err != nil {
			logger.Error(err, "failed to configure main settings during initialization")
			initErrors = append(initErrors, fmt.Errorf("main settings init: %w", err))
		}
	}
	if len(initErrors) > 0 {
		return fmt.Errorf("initialization failed: %w", failure.Join(initErrors...))
	}

	if err := sc.Initialize(ctx); err != nil {
		logger.Error(err, "failed to initialize Seerr")
		return fmt.Errorf("initialization: %w", err)
	}
	logger.Info("Seerr initialization completed")
	return nil
}

// reconcileServiceConnections updates each declared Sonarr or Radarr connection
// of the same name, or creates it. Setup uses it too: a setup that failed
// partway runs again from the start, and Seerr appends a connection on every POST.
func (r *SeerrReconciler) reconcileServiceConnections(
	ctx context.Context, sc *seerrclient.Client, w *engine.Writes, owned *engine.Ownership,
	config *requestsv1alpha1.Seerr, kind string, declared []requestsv1alpha1.SeerrServiceConnection,
) []error {
	existing, err := sc.Services(ctx, kind)
	if err != nil {
		return []error{fmt.Errorf("%s: listing connections: %w", kind, err)}
	}
	if err := seerrDefaultClash(declared, existing); err != nil {
		return []error{fmt.Errorf("%s: %w", kind, err)}
	}
	var problems []error
	for i := range declared {
		svc := &declared[i]
		if err := r.reconcileServiceConnection(ctx, sc, w, owned, config.Namespace, kind, svc, existing); err != nil {
			problems = append(problems, fmt.Errorf("%s(%s): %w", kind, svc.Name, err))
		}
	}
	return problems
}

// seerrDefaultClash refuses two default servers that are both 4K or both not.
// Seerr keeps one of each, so every pass would move the default between them.
// Admission can't see the is4k a server keeps from Seerr when it's left out.
func seerrDefaultClash(declared []requestsv1alpha1.SeerrServiceConnection, existing []map[string]any) error {
	defaults := map[bool]string{}
	for _, svc := range declared {
		if svc.IsDefault == nil || !*svc.IsDefault {
			continue
		}
		var is4k bool
		if svc.Is4k != nil {
			is4k = *svc.Is4k
		} else if i := slices.IndexFunc(existing, func(e map[string]any) bool { return e["name"] == svc.Name }); i >= 0 {
			is4k, _ = existing[i]["is4k"].(bool)
		}
		if other, ok := defaults[is4k]; ok {
			kind := "default server"
			if is4k {
				kind = "default 4K server"
			}
			return failure.InvalidConfig.Errorf("%q and %q can't both be the %s; set is4k on each, or isDefault on only one", other, svc.Name, kind)
		}
		defaults[is4k] = svc.Name
	}
	return nil
}

// seerrServiceCreateDefaults are values Seerr needs for a new server that a
// declared one may leave out. Seerr replaces a server whole on update, so an
// existing one is sent back with the declared values over it instead.
var seerrServiceCreateDefaults = map[string]map[string]any{
	"sonarr": {
		"useSsl": false, "activeProfileId": 0, "activeProfileName": "", "activeDirectory": "",
		"is4k": false, "isDefault": false, "enableSeasonFolders": false,
	},
	"radarr": {
		"useSsl": false, "activeProfileId": 0, "activeProfileName": "", "activeDirectory": "",
		"is4k": false, "isDefault": false, "minimumAvailability": "released",
	},
}

func (r *SeerrReconciler) reconcileServiceConnection(
	ctx context.Context, sc *seerrclient.Client, w *engine.Writes, owned *engine.Ownership,
	namespace, kind string, svc *requestsv1alpha1.SeerrServiceConnection, existing []map[string]any,
) error {
	resolved, tlsSpec, err := r.resolveService(ctx, namespace, *svc)
	if err != nil {
		return err
	}
	svc = &resolved
	apiKey, err := secrets.ResolveSecretKeyRef(ctx, r.Client, namespace, *svc.APIKeySecretRef)
	if err != nil {
		return fmt.Errorf("resolving API key: %w", err)
	}
	payload, err := r.resolvedServicePayload(ctx, namespace, kind, svc, tlsSpec, apiKey)
	if err != nil {
		return fmt.Errorf("resolving profile: %w", err)
	}

	e, found, err := engine.One(existing, engine.Field("name"), svc.Name, "seerr", httpapi.AppName(kind)+" servers")
	if err != nil {
		return err
	}
	if id, ok := e["id"].(float64); found && ok {
		if !seerrDiffers(e, payload) {
			return nil
		}
		body, _, err := jsondiff.MergeDesiredOverCurrent(e, payload)
		if err != nil {
			return err
		}
		// Seerr's API refuses a body that carries the read-only id.
		delete(body, "id")
		return w.ApplyPatch(kind, svc.Name, e, payload, func() error {
			return sc.UpdateService(ctx, kind, int(id), body)
		})
	}

	body, _, err := jsondiff.MergeDesiredOverCurrent(seerrServiceCreateDefaults[kind], payload)
	if err != nil {
		return err
	}
	return w.ApplyChange(engine.Describe(kind, svc.Name, engine.Create, nil, body, false), func() error {
		if err := sc.CreateService(ctx, kind, body); err != nil {
			return err
		}
		owned.Created(kind, svc.Name)
		return nil
	})
}

func reconcileSeerrMediaServer(
	ctx context.Context, sc *seerrclient.Client, w *engine.Writes, media seerrMediaServer, mediaErr error, libraries []string,
) []error {
	if mediaErr != nil {
		return []error{mediaErr}
	}
	logger := log.FromContext(ctx)
	var syncErrors []error
	if media.jellyfin != nil {
		if err := reconcileSeerrJellyfin(ctx, sc, w, media.jellyfin); err != nil {
			logger.Error(err, "failed to reconcile Jellyfin server")
			syncErrors = append(syncErrors, fmt.Errorf("jellyfin: %w", err))
		} else if err := reconcileSeerrLibraries(ctx, sc, w, "jellyfin", libraries); err != nil {
			syncErrors = append(syncErrors, fmt.Errorf("jellyfin libraries: %w", err))
		}
	}
	if media.plex != nil {
		if err := reconcileSeerrPlex(ctx, sc, w, media.plex); err != nil {
			logger.Error(err, "failed to reconcile Plex server")
			syncErrors = append(syncErrors, fmt.Errorf("plex: %w", err))
		} else if err := reconcileSeerrLibraries(ctx, sc, w, "plex", libraries); err != nil {
			syncErrors = append(syncErrors, fmt.Errorf("plex libraries: %w", err))
		}
	}
	return syncErrors
}

// reconcileSeerrLibraries enables the declared libraries of Seerr's media
// server and disables the rest. A declared library Seerr doesn't list yet
// makes it sync the list from the server first.
func reconcileSeerrLibraries(ctx context.Context, sc *seerrclient.Client, w *engine.Writes, server string, declared []string) error {
	if len(declared) == 0 {
		return nil
	}
	libraries, err := sc.Libraries(ctx, server)
	if err != nil {
		return fmt.Errorf("listing libraries: %w", err)
	}
	if len(missingLibraries(libraries, declared)) > 0 {
		// Seerr's list is a cache, so a missing library may only need a sync.
		err := w.Apply("libraryNames", server+" sync", func() error {
			libraries, err = sc.SyncLibraries(ctx, server)
			return err
		})
		if err != nil {
			return fmt.Errorf("syncing libraries: %w", err)
		}
		if w.Observe {
			return nil
		}
	}
	if missing := missingLibraries(libraries, declared); len(missing) > 0 {
		return failure.ReferenceNotFound.Errorf("the media server has no library named %s", strings.Join(missing, ", "))
	}
	for _, name := range declared {
		if _, _, err := engine.One(libraries, engine.Field("name"), name, server, "libraries"); err != nil {
			return err
		}
	}
	for _, lib := range libraries {
		name, _ := lib["name"].(string)
		id, _ := lib["id"].(string)
		enabled, _ := lib["enabled"].(bool)
		want := slices.Contains(declared, name)
		if id == "" || enabled == want {
			continue
		}
		if err := w.Apply("libraryNames", name, func() error {
			return sc.EnableLibrary(ctx, server, id, want)
		}); err != nil {
			return fmt.Errorf("libraryNames(%s): %w", name, err)
		}
	}
	return nil
}

// missingLibraries lists, quoted, the declared names libraries doesn't have.
func missingLibraries(libraries []map[string]any, declared []string) []string {
	var missing []string
	for _, name := range declared {
		if !slices.ContainsFunc(libraries, func(lib map[string]any) bool { return lib["name"] == name }) {
			missing = append(missing, strconv.Quote(name))
		}
	}
	return missing
}

// resolveService returns svc with its appRef, if any, replaced by the
// referenced resource's address and API key Secret, and that resource's TLS
// settings.
func (r *SeerrReconciler) resolveService(
	ctx context.Context, namespace string, svc requestsv1alpha1.SeerrServiceConnection,
) (requestsv1alpha1.SeerrServiceConnection, *commonv1alpha1.TLSConfig, error) {
	var tlsSpec *commonv1alpha1.TLSConfig
	if svc.AppRef != nil {
		app, addr, err := appref.ResolveAddress(ctx, r.Client, r.Apps, namespace, *svc.AppRef)
		if err != nil {
			return svc, nil, fmt.Errorf("appRef: %w", err)
		}
		svc.Host, svc.Port, svc.UseSSL, svc.BaseURL, svc.APIKeySecretRef = addr.Host, addr.Port, &addr.TLS, &addr.Base, app.APIKeySecretRef
		tlsSpec = app.TLS
	}
	if svc.Host == "" {
		return svc, nil, failure.InvalidConfig.Errorf("set appRef or host")
	}
	if svc.APIKeySecretRef == nil {
		return svc, nil, failure.InvalidConfig.Errorf("no API key Secret")
	}
	return svc, tlsSpec, nil
}

// seerrMediaServer is the declared media server, with its appRef followed.
type seerrMediaServer struct {
	jellyfin *requestsv1alpha1.SeerrJellyfinAuth
	plex     *requestsv1alpha1.SeerrPlexAuth
}

func (r *SeerrReconciler) mediaServer(ctx context.Context, config *requestsv1alpha1.Seerr) (seerrMediaServer, error) {
	var m seerrMediaServer
	if auth := config.Spec.JellyfinAuth; auth != (requestsv1alpha1.SeerrJellyfinAuth{}) {
		if auth.AppRef != nil {
			app, addr, err := appref.ResolveAddress(ctx, r.Client, r.Apps, config.Namespace, *auth.AppRef)
			if err != nil {
				return m, fmt.Errorf("jellyfinAuth appRef: %w", err)
			}
			auth = requestsv1alpha1.SeerrJellyfinAuth{
				Host: addr.Host, Port: addr.Port, UseSSL: &addr.TLS, URLBase: addr.Base,
				UsernameSecretRef: app.UsernameSecretRef, PasswordSecretRef: app.PasswordSecretRef,
			}
		}
		if auth.Host == "" {
			return m, failure.InvalidConfig.Errorf("jellyfinAuth: set appRef or host")
		}
		m.jellyfin = &auth
	}
	if auth := config.Spec.PlexAuth; auth != (requestsv1alpha1.SeerrPlexAuth{}) {
		if auth.AppRef != nil {
			app, addr, err := appref.ResolveAddress(ctx, r.Client, r.Apps, config.Namespace, *auth.AppRef)
			if err != nil {
				return m, fmt.Errorf("plexAuth appRef: %w", err)
			}
			auth = requestsv1alpha1.SeerrPlexAuth{Host: addr.Host, Port: addr.Port, UseSSL: &addr.TLS, TokenSecretRef: app.TokenSecretRef}
		}
		if auth.Host == "" {
			return m, failure.InvalidConfig.Errorf("plexAuth: set appRef or host")
		}
		m.plex = &auth
	}
	return m, nil
}

func seerrAppRefs(o client.Object) []commonv1alpha1.AppRef {
	spec := o.(*requestsv1alpha1.Seerr).Spec
	var refs []commonv1alpha1.AppRef
	for _, svc := range append(append([]requestsv1alpha1.SeerrServiceConnection{}, spec.Sonarr...), spec.Radarr...) {
		if svc.AppRef != nil {
			refs = append(refs, *svc.AppRef)
		}
	}
	for _, ref := range []*commonv1alpha1.AppRef{spec.JellyfinAuth.AppRef, spec.PlexAuth.AppRef} {
		if ref != nil {
			refs = append(refs, *ref)
		}
	}
	return refs
}

func buildServicePayload(svc *requestsv1alpha1.SeerrServiceConnection, apiKey string) map[string]any {
	payload := map[string]any{
		"name":     svc.Name,
		"hostname": svc.Host,
		"apiKey":   apiKey,
	}
	if svc.Port != 0 {
		payload["port"] = svc.Port
	}
	if svc.UseSSL != nil {
		payload["useSsl"] = *svc.UseSSL
	}
	if svc.ActiveProfileName != "" {
		payload["activeProfileName"] = svc.ActiveProfileName
	}
	if svc.ActiveDirectory != "" {
		payload["activeDirectory"] = svc.ActiveDirectory
	}
	if svc.Is4k != nil {
		payload["is4k"] = *svc.Is4k
	}
	if svc.IsDefault != nil {
		payload["isDefault"] = *svc.IsDefault
	}
	if svc.SeriesType != "" {
		payload["seriesType"] = svc.SeriesType
	}
	if svc.MinimumAvailability != "" {
		payload["minimumAvailability"] = svc.MinimumAvailability
	}
	if svc.EnableSeasonFolders != nil {
		payload["enableSeasonFolders"] = *svc.EnableSeasonFolders
	}
	for key, value := range map[string]string{"animeSeriesType": svc.AnimeSeriesType, "monitorNewItems": svc.MonitorNewItems} {
		if value != "" {
			payload[key] = value
		}
	}
	for key, value := range map[string]*string{
		"baseUrl": svc.BaseURL, "externalUrl": svc.ExternalURL, "activeAnimeProfileName": svc.ActiveAnimeProfileName,
		"activeAnimeDirectory": svc.ActiveAnimeDirectory,
	} {
		if value != nil {
			payload[key] = *value
		}
	}
	for key, value := range map[string]*bool{"syncEnabled": svc.SyncEnabled, "preventSearch": svc.PreventSearch, "tagRequests": svc.TagRequests} {
		if value != nil {
			payload[key] = *value
		}
	}
	return payload
}

func reconcileSeerrMainSettings(ctx context.Context, sc *seerrclient.Client, w *engine.Writes, main *requestsv1alpha1.SeerrMain) error {
	payload := seerrMainPayload(main)
	if len(payload) == 0 {
		return nil
	}

	current, err := sc.Settings(ctx, "main")
	if err != nil {
		return fmt.Errorf("reading main settings: %w", err)
	}
	if !seerrDiffers(current, payload) {
		return nil
	}
	return w.ApplyPatch("settings", "main", current, payload, func() error {
		return sc.SaveSettings(ctx, "main", payload)
	})
}

func seerrMainPayload(main *requestsv1alpha1.SeerrMain) map[string]any {
	payload := map[string]any{}
	for key, value := range map[string]string{"applicationTitle": main.ApplicationTitle, "locale": main.Locale} {
		if value != "" {
			payload[key] = value
		}
	}
	for key, value := range map[string]*string{
		"applicationUrl": main.ApplicationURL, "youtubeUrl": main.YoutubeURL, "discoverRegion": main.DiscoverRegion,
		"streamingRegion": main.StreamingRegion, "blocklistRegion": main.BlocklistRegion,
	} {
		if value != nil {
			payload[key] = *value
		}
	}
	for key, languages := range map[string][]string{
		"originalLanguage": main.OriginalLanguages, "blocklistLanguage": main.BlocklistLanguages,
	} {
		if languages != nil {
			payload[key] = strings.Join(languages, "|")
		}
	}
	for key, value := range map[string]*bool{
		"hideAvailable": main.HideAvailable, "hideRequested": main.HideRequested, "hideBlocklisted": main.HideBlocklisted,
		"localLogin": main.LocalLogin, "mediaServerLogin": main.MediaServerLogin, "newPlexLogin": main.NewMediaServerLogin,
		"partialRequestsEnabled": main.PartialRequestsEnabled, "enableSpecialEpisodes": main.EnableSpecialEpisodes,
		"cacheImages": main.CacheImages, "versionCheck": main.VersionCheck,
	} {
		if value != nil {
			payload[key] = *value
		}
	}
	if main.DefaultPermissions != nil {
		payload["defaultPermissions"] = *main.DefaultPermissions
	}
	if main.BlocklistedTags != nil {
		ids := make([]string, 0, len(main.BlocklistedTags))
		for _, id := range main.BlocklistedTags {
			ids = append(ids, strconv.Itoa(int(id)))
		}
		payload["blocklistedTags"] = strings.Join(ids, ",")
	}
	if main.BlocklistedTagsLimit != 0 {
		payload["blocklistedTagsLimit"] = main.BlocklistedTagsLimit
	}
	quotas := map[string]any{}
	var defaults requestsv1alpha1.SeerrDefaultQuotas
	if main.DefaultQuotas != nil {
		defaults = *main.DefaultQuotas
	}
	for kind, q := range map[string]*requestsv1alpha1.SeerrQuota{"movie": defaults.Movie, "tv": defaults.TV} {
		if q == nil {
			continue
		}
		quota := map[string]any{}
		if q.Limit != nil {
			quota["quotaLimit"] = *q.Limit
		}
		if q.Days != nil {
			quota["quotaDays"] = *q.Days
		}
		if len(quota) > 0 {
			quotas[kind] = quota
		}
	}
	if len(quotas) > 0 {
		payload["defaultQuotas"] = quotas
	}
	return payload
}

func reconcileSeerrNetwork(ctx context.Context, sc *seerrclient.Client, w *engine.Writes, network *requestsv1alpha1.SeerrNetwork) error {
	if network.TrustProxy == nil {
		return nil
	}
	payload := map[string]any{"trustProxy": *network.TrustProxy}
	current, err := sc.Settings(ctx, "network")
	if err != nil {
		return fmt.Errorf("reading network settings: %w", err)
	}
	if !seerrDiffers(current, payload) {
		return nil
	}
	return w.ApplyPatch("settings", "network", current, payload, func() error {
		return sc.SaveSettings(ctx, "network", payload)
	})
}

// reconcileSeerrMetadataProviders sends both providers, as Seerr saves the pair
// from what it is sent.
func reconcileSeerrMetadataProviders(
	ctx context.Context, sc *seerrclient.Client, w *engine.Writes, providers *requestsv1alpha1.SeerrMetadataProviders,
) error {
	payload := map[string]any{}
	for key, value := range map[string]string{"tv": providers.TV, "anime": providers.Anime} {
		if value != "" {
			payload[key] = value
		}
	}
	if len(payload) == 0 {
		return nil
	}
	current, err := sc.MetadataSettings(ctx)
	if err != nil {
		return fmt.Errorf("reading metadata settings: %w", err)
	}
	if !seerrDiffers(current, payload) {
		return nil
	}
	body, _, err := jsondiff.MergeDesiredOverCurrent(current, payload)
	if err != nil {
		return err
	}
	return w.ApplyPatch("settings", "metadataProviders", current, payload, func() error {
		if err := sc.SaveMetadataSettings(ctx, body); err != nil {
			return fmt.Errorf("the providers chosen weren't reachable from Seerr, which kept its own: %w", err)
		}
		return nil
	})
}

// reconcileSeerrJobSchedules reschedules the declared jobs whose schedules
// differ. Seerr has only the jobs it registered when it started: the Plex or
// the Jellyfin ones, for its media server.
func reconcileSeerrJobSchedules(
	ctx context.Context, sc *seerrclient.Client, w *engine.Writes, schedules []requestsv1alpha1.SeerrJobSchedule,
) []error {
	if len(schedules) == 0 {
		return nil
	}
	jobs, err := sc.Jobs(ctx)
	if err != nil {
		return []error{fmt.Errorf("jobSchedules: reading jobs: %w", err)}
	}
	current := map[string]any{}
	for _, job := range jobs {
		if id, ok := job["id"].(string); ok {
			current[id] = job["cronSchedule"]
		}
	}
	var errs []error
	for _, js := range schedules {
		schedule, ok := current[js.ID]
		switch {
		case !ok:
			errs = append(errs, failure.InvalidConfig.Errorf("jobSchedules(%s): Seerr runs no such job; it runs %s",
				js.ID, strings.Join(slices.Sorted(maps.Keys(current)), ", ")))
		case schedule != js.Schedule:
			err := w.Apply("jobSchedules", js.ID, func() error {
				return sc.ScheduleJob(ctx, js.ID, js.Schedule)
			})
			if err != nil {
				errs = append(errs, fmt.Errorf("jobSchedules(%s): %w", js.ID, err))
			}
		}
	}
	return errs
}

func reconcileSeerrNotificationAgent(
	ctx context.Context, sc *seerrclient.Client, w *engine.Writes, agent requestsv1alpha1.SeerrNotificationAgent, options map[string]any,
) error {
	payload := map[string]any{}
	if agent.Enabled != nil {
		payload["enabled"] = *agent.Enabled
	}
	if agent.Types != nil {
		types := 0
		for _, name := range agent.Types {
			bit, ok := seerrclient.NotificationTypes[name]
			if !ok {
				return failure.InvalidConfig.Errorf("unknown notification type %q", name)
			}
			types |= bit
		}
		payload["types"] = types
	}
	if len(options) > 0 {
		payload["options"] = options
	}

	current, err := sc.NotificationSettings(ctx, agent.Agent)
	if err != nil {
		return fmt.Errorf("reading %s notifications: %w", agent.Agent, err)
	}
	if !seerrDiffers(current, payload) {
		return nil
	}
	body, _, err := jsondiff.MergeDesiredOverCurrent(current, payload)
	if err != nil {
		return err
	}
	return w.ApplyPatch("notifications", agent.Agent, current, payload, func() error {
		return sc.SaveNotificationSettings(ctx, agent.Agent, body)
	})
}

// seerrDiffers reports whether Seerr's stored settings lack any declared value.
// Writing every section on every pass made each reconcile a burst of saves.
func seerrDiffers(current, payload map[string]any) bool {
	raw, err := json.Marshal(payload)
	if err != nil {
		return true
	}
	var desired any
	if err := json.Unmarshal(raw, &desired); err != nil {
		return true
	}
	return !jsondiff.Covers(current, desired)
}

func syncJellyfinLibraries(
	ctx context.Context, sc *seerrclient.Client, w *engine.Writes, auth *requestsv1alpha1.SeerrJellyfinAuth, libraries []string,
) error {
	if err := reconcileSeerrJellyfin(ctx, sc, w, auth); err != nil {
		return err
	}
	return setUpLibraries(ctx, sc, w, "jellyfin", libraries)
}

// reconcileSeerrJellyfin keeps Seerr's Jellyfin server at the declared address.
// Seerr stores the host as "ip". A "hostname" key is kept verbatim and, on the
// next start, Seerr's settings migration parses it as a URL and replaces the
// port with 80 or 443.
func reconcileSeerrJellyfin(ctx context.Context, sc *seerrclient.Client, w *engine.Writes, auth *requestsv1alpha1.SeerrJellyfinAuth) error {
	port := int(auth.Port)
	payload := map[string]any{
		"ip":      auth.Host,
		"port":    port,
		"useSsl":  auth.UseSSL != nil && *auth.UseSSL,
		"urlBase": auth.URLBase,
	}
	current, err := sc.Settings(ctx, "jellyfin")
	if err != nil {
		return fmt.Errorf("reading Jellyfin settings: %w", err)
	}
	if !seerrDiffers(current, payload) {
		return nil
	}
	return w.ApplyPatch("settings", "jellyfin", current, payload, func() error {
		return sc.SaveSettings(ctx, "jellyfin", payload)
	})
}

func syncPlexLibraries(
	ctx context.Context, sc *seerrclient.Client, w *engine.Writes, auth *requestsv1alpha1.SeerrPlexAuth, libraries []string,
) error {
	if err := reconcileSeerrPlex(ctx, sc, w, auth); err != nil {
		return err
	}
	return setUpLibraries(ctx, sc, w, "plex", libraries)
}

// setUpLibraries enables the declared libraries during first-time setup, or
// every library when none are declared.
func setUpLibraries(ctx context.Context, sc *seerrclient.Client, w *engine.Writes, server string, libraries []string) error {
	if len(libraries) == 0 {
		return enableLibraries(ctx, sc, server)
	}
	if _, err := sc.SyncLibraries(ctx, server); err != nil {
		return fmt.Errorf("%s library sync: %w", httpapi.AppName(server), err)
	}
	return reconcileSeerrLibraries(ctx, sc, w, server, libraries)
}

// reconcileSeerrPlex keeps Seerr's Plex server at the declared address. Seerr
// connects to it to check the address before saving.
func reconcileSeerrPlex(ctx context.Context, sc *seerrclient.Client, w *engine.Writes, auth *requestsv1alpha1.SeerrPlexAuth) error {
	port := 32400
	if auth.Port != 0 {
		port = int(auth.Port)
	}
	payload := map[string]any{
		"ip":     auth.Host,
		"port":   port,
		"useSsl": auth.UseSSL != nil && *auth.UseSSL,
	}
	current, err := sc.Settings(ctx, "plex")
	if err != nil {
		return fmt.Errorf("reading Plex settings: %w", err)
	}
	if !seerrDiffers(current, payload) {
		return nil
	}
	return w.ApplyPatch("settings", "plex", current, payload, func() error {
		return sc.SaveSettings(ctx, "plex", payload)
	})
}

// enableLibraries refreshes Seerr's library list from its media server and
// enables each library. Seerr 3.5.0 replaced the old sync/enable query
// parameters on GET .../library with these endpoints, and its request validator
// rejects the old form. The sync answers 404 while the server has no libraries;
// setup then retries rather than finishing with none enabled.
func enableLibraries(ctx context.Context, sc *seerrclient.Client, server string) error {
	libraries, err := sc.SyncLibraries(ctx, server)
	if err != nil {
		return fmt.Errorf("%s library sync: %w", httpapi.AppName(server), err)
	}
	for _, lib := range libraries {
		id, ok := lib["id"].(string)
		if !ok || id == "" {
			continue
		}
		if err := sc.EnableLibrary(ctx, server, id, true); err != nil {
			return fmt.Errorf("enabling %s library %s: %w", httpapi.AppName(server), id, err)
		}
	}
	return nil
}

func (r *SeerrReconciler) establishSession(ctx context.Context, sc *seerrclient.Client, config *requestsv1alpha1.Seerr, media seerrMediaServer) error {
	if ref := config.Spec.Connection.APIKeySecretRef; ref != nil {
		apiKey, err := secrets.ResolveSecretKeyRef(ctx, r.Client, config.Namespace, *ref)
		if err != nil {
			return err
		}
		sc.SetAPIKey(apiKey)
		if _, err := sc.GetAPIKey(ctx); err != nil {
			return fmt.Errorf("checking the API key: %w", err)
		}
		return nil
	}
	if err := r.authenticate(ctx, sc, config.Namespace, media); err != nil {
		return err
	}
	apiKey, err := sc.GetAPIKey(ctx)
	if err != nil {
		return fmt.Errorf("get api key: %w", err)
	}
	secrets.RememberSecretAs("seerr:"+config.Namespace+"/"+config.Name, apiKey)
	sc.SetAPIKey(apiKey)
	return nil
}

func (r *SeerrReconciler) authenticate(ctx context.Context, sc *seerrclient.Client, namespace string, media seerrMediaServer) error {
	if plex := media.plex; plex != nil {
		if plex.TokenSecretRef == nil {
			return failure.InvalidConfig.Errorf("plexAuth has no token Secret")
		}
		plexToken, err := secrets.ResolveSecretKeyRef(ctx, r.Client, namespace, *plex.TokenSecretRef)
		if err != nil {
			return fmt.Errorf("resolving Plex token: %w", err)
		}
		return sc.AuthenticatePlex(ctx, plexToken)
	}
	if jf := media.jellyfin; jf != nil {
		if jf.UsernameSecretRef == nil || jf.PasswordSecretRef == nil {
			return failure.InvalidConfig.Errorf("jellyfinAuth has no username or password Secret")
		}
		jfUsername, err := secrets.ResolveSecretKeyRef(ctx, r.Client, namespace, *jf.UsernameSecretRef)
		if err != nil {
			return fmt.Errorf("resolving Jellyfin username: %w", err)
		}
		jfPassword, err := secrets.ResolveSecretKeyRef(ctx, r.Client, namespace, *jf.PasswordSecretRef)
		if err != nil {
			return fmt.Errorf("resolving Jellyfin password: %w", err)
		}
		jfPort := int(jf.Port)
		useSsl := jf.UseSSL != nil && *jf.UseSSL
		configured, err := sc.MediaServerConfigured(ctx)
		if err != nil {
			return fmt.Errorf("reading media server state: %w", err)
		}
		return sc.AuthenticateJellyfin(ctx, jfUsername, jfPassword, jf.Host, jfPort, jf.URLBase, useSsl, configured)
	}
	return failure.InvalidConfig.Errorf("either jellyfinAuth or plexAuth must be configured")
}
