package pvr

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	pvrv1alpha1 "github.com/kyleseneker/arrchitect/api/pvr/v1alpha1"
	"github.com/kyleseneker/arrchitect/internal/controller/appref"
	"github.com/kyleseneker/arrchitect/internal/controller/reconciler"
	"github.com/kyleseneker/arrchitect/internal/controller/secretref"
	"github.com/kyleseneker/arrchitect/internal/engine"
	"github.com/kyleseneker/arrchitect/internal/failure"
	"github.com/kyleseneker/arrchitect/internal/httpapi"
	"github.com/kyleseneker/arrchitect/internal/provider"
	"github.com/kyleseneker/arrchitect/internal/secrets"
)

// instanceRefIndex indexes object resources by the instance they name, so a
// change to an instance requeues its objects.
const instanceRefIndex = ".spec.instanceRef"

// pvrInstance is what an object takes from the instance it belongs to.
type pvrInstance struct {
	connection commonv1alpha1.AppConnection
	policy     *commonv1alpha1.ReconcileConfig
}

// objectConn is how obj reaches the instance it names. A nil client means the
// instance is missing, which leaves nothing to remove from it.
type objectConn struct {
	hc  *httpapi.HTTPClient
	obj objectResource
}

// BaseURL is the instance's address, or empty when the instance is missing.
func (c objectConn) BaseURL() string {
	if c.hc == nil {
		return ""
	}
	return c.hc.BaseURL()
}

// olderClaim names an older resource in list that configures the same item in
// the same instance as obj. That one keeps the item, so two resources never
// take turns rewriting it or delete it from under each other.
func olderClaim(ctx context.Context, c client.Client, list client.ObjectList, obj objectResource) (string, error) {
	others, err := claimants(ctx, c, list, obj, obj.ItemName())
	if err != nil || len(others) == 0 || byAge(others[0], obj) > 0 {
		return "", err
	}
	return others[0].GetName(), nil
}

// claimants returns the resources in list, other than obj, that configure item
// in the instance obj names, oldest first.
func claimants(ctx context.Context, c client.Reader, list client.ObjectList, obj objectResource, item string) ([]objectResource, error) {
	if err := c.List(ctx, list, client.InNamespace(obj.GetNamespace())); err != nil {
		return nil, err
	}
	listed, err := apimeta.ExtractList(list)
	if err != nil {
		return nil, err
	}
	var out []objectResource
	for _, l := range listed {
		other, ok := l.(objectResource)
		if ok && other.GetName() != obj.GetName() && other.InstanceName() == obj.InstanceName() && other.ItemName() == item {
			out = append(out, other)
		}
	}
	slices.SortFunc(out, byAge)
	return out, nil
}

func byAge(a, b objectResource) int {
	return cmp.Or(a.GetCreationTimestamp().Compare(b.GetCreationTimestamp().Time), cmp.Compare(a.GetName(), b.GetName()))
}

// itemID finds the ID the app gave the item with this name: 0 when the app
// lacks the name or holds it more than once.
func itemID(hc *httpapi.HTTPClient, items []map[string]any, name string) int32 {
	item, found, err := engine.One(items, engine.Field("name"), name, hc.AppLabel(), "")
	if !found || err != nil {
		return 0
	}
	id, _ := item["id"].(float64)
	return int32(id)
}

// objectsOf requeues the objects that name a changed instance.
func objectsOf(c client.Client, list client.ObjectList) handler.MapFunc {
	return func(ctx context.Context, instance client.Object) []reconcile.Request {
		objects := list.DeepCopyObject().(client.ObjectList)
		if err := c.List(ctx, objects, client.InNamespace(instance.GetNamespace()),
			client.MatchingFields{instanceRefIndex: instance.GetName()}); err != nil {
			log.FromContext(ctx).Error(err, "listing the objects that name a changed instance")
			return nil
		}
		items, err := apimeta.ExtractList(objects)
		if err != nil {
			log.FromContext(ctx).Error(err, "reading the objects that name a changed instance")
			return nil
		}
		reqs := make([]reconcile.Request, 0, len(items))
		for _, item := range items {
			if o, ok := item.(client.Object); ok {
				reqs = append(reqs, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(o)})
			}
		}
		return reqs
	}
}

// instanceChanged passes an instance's spec changes and changes to its Ready
// status. An object can name tags and profiles the instance creates, so it is
// retried once the instance syncs rather than at its next interval.
func instanceChanged() predicate.Predicate {
	return predicate.Or(predicate.GenerationChangedPredicate{}, predicate.Funcs{
		UpdateFunc: func(e event.UpdateEvent) bool {
			return readyStatus(e.ObjectOld) != readyStatus(e.ObjectNew)
		},
		CreateFunc:  func(event.CreateEvent) bool { return false },
		DeleteFunc:  func(event.DeleteEvent) bool { return false },
		GenericFunc: func(event.GenericEvent) bool { return false },
	})
}

func readyStatus(obj client.Object) metav1.ConditionStatus {
	cr, ok := obj.(reconciler.ConfigResource)
	if !ok {
		return ""
	}
	if cond := apimeta.FindStatusCondition(cr.GetConfigStatus().Conditions, reconciler.ConditionReady); cond != nil {
		return cond.Status
	}
	return ""
}

// +kubebuilder:rbac:groups=arrchitect.dev,resources=sonarrindexers;radarrindexers;lidarrindexers;readarrindexers,verbs=get;list;watch;update;patch
// +kubebuilder:rbac:groups=arrchitect.dev,resources=sonarrindexers/status;radarrindexers/status;lidarrindexers/status;readarrindexers/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=arrchitect.dev,resources=sonarrindexers/finalizers;radarrindexers/finalizers;lidarrindexers/finalizers;readarrindexers/finalizers,verbs=update
// +kubebuilder:rbac:groups=arrchitect.dev,resources=sonarrdownloadclients;radarrdownloadclients;lidarrdownloadclients;readarrdownloadclients,verbs=get;list;watch;update;patch
// +kubebuilder:rbac:groups=arrchitect.dev,resources=sonarrdownloadclients/status;radarrdownloadclients/status;lidarrdownloadclients/status;readarrdownloadclients/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=arrchitect.dev,resources=sonarrdownloadclients/finalizers;radarrdownloadclients/finalizers;lidarrdownloadclients/finalizers;readarrdownloadclients/finalizers,verbs=update
// +kubebuilder:rbac:groups=arrchitect.dev,resources=qbittorrents;sabnzbds,verbs=get;list;watch

// objectResource is a resource that configures one item, an indexer or a
// download client, in one PVR app.
type objectResource interface {
	reconciler.ConfigResource
	InstanceName() string
	ItemName() string
	ItemID() int32
	SetItemID(int32)
}

type indexerResource interface {
	objectResource
	Item() commonv1alpha1.Indexer
}

type downloadClientResource interface {
	objectResource
	Item() commonv1alpha1.DownloadClient
}

type instanceLookup func(ctx context.Context, c client.Client, namespace string, ref commonv1alpha1.LocalObjectReference) (pvrInstance, error)

// ObjectKind is one kind of object resource, such as SonarrIndexer.
type ObjectKind[O objectResource] struct {
	app  App
	path string
	// resource is the item's kind in status.managedResources.
	resource string
	newObj   func() O
	newList  func() client.ObjectList
	instance client.Object
	lookup   instanceLookup
	options  func(ctx context.Context, c client.Client, apps appref.Apps, obj O) (Options, error)
	// appRefKinds are the kinds an object's appRef may name.
	appRefKinds []string
}

// The object kinds of each PVR app.
var (
	SonarrIndexers         = indexerKind[pvrv1alpha1.SonarrIndexer, pvrv1alpha1.SonarrIndexerList](Sonarr, &pvrv1alpha1.Sonarr{}, sonarrInstance)
	RadarrIndexers         = indexerKind[pvrv1alpha1.RadarrIndexer, pvrv1alpha1.RadarrIndexerList](Radarr, &pvrv1alpha1.Radarr{}, radarrInstance)
	LidarrIndexers         = indexerKind[pvrv1alpha1.LidarrIndexer, pvrv1alpha1.LidarrIndexerList](Lidarr, &pvrv1alpha1.Lidarr{}, lidarrInstance)
	ReadarrIndexers        = indexerKind[pvrv1alpha1.ReadarrIndexer, pvrv1alpha1.ReadarrIndexerList](Readarr, &pvrv1alpha1.Readarr{}, readarrInstance)
	SonarrDownloadClients  = downloadClientKind[pvrv1alpha1.SonarrDownloadClient, pvrv1alpha1.SonarrDownloadClientList](Sonarr, &pvrv1alpha1.Sonarr{}, sonarrInstance)
	RadarrDownloadClients  = downloadClientKind[pvrv1alpha1.RadarrDownloadClient, pvrv1alpha1.RadarrDownloadClientList](Radarr, &pvrv1alpha1.Radarr{}, radarrInstance)
	LidarrDownloadClients  = downloadClientKind[pvrv1alpha1.LidarrDownloadClient, pvrv1alpha1.LidarrDownloadClientList](Lidarr, &pvrv1alpha1.Lidarr{}, lidarrInstance)
	ReadarrDownloadClients = downloadClientKind[pvrv1alpha1.ReadarrDownloadClient, pvrv1alpha1.ReadarrDownloadClientList](Readarr, &pvrv1alpha1.Readarr{}, readarrInstance)
)

func indexerKind[T, L any, O interface {
	*T
	indexerResource
}, PL interface {
	*L
	client.ObjectList
}](app App, instance client.Object, lookup instanceLookup) ObjectKind[O] {
	return ObjectKind[O]{
		app: app, path: "/indexer", resource: "indexers", instance: instance, lookup: lookup,
		newObj:  func() O { return O(new(T)) },
		newList: func() client.ObjectList { return PL(new(L)) },
		options: func(ctx context.Context, c client.Client, _ appref.Apps, obj O) (Options, error) {
			indexers, err := secretref.ResolveItemFields(ctx, c, obj.GetNamespace(), "indexers", []commonv1alpha1.Indexer{obj.Item()},
				func(i *commonv1alpha1.Indexer) (string, *[]commonv1alpha1.ConfigField) { return i.Name, &i.Fields })
			return Options{Indexers: indexers}, err
		},
	}
}

func downloadClientKind[T, L any, O interface {
	*T
	downloadClientResource
}, PL interface {
	*L
	client.ObjectList
}](app App, instance client.Object, lookup instanceLookup) ObjectKind[O] {
	return ObjectKind[O]{
		app: app, path: "/downloadclient", resource: "downloadClients", instance: instance, lookup: lookup,
		newObj:      func() O { return O(new(T)) },
		newList:     func() client.ObjectList { return PL(new(L)) },
		appRefKinds: []string{"QBittorrent", "Sabnzbd"},
		options: func(ctx context.Context, c client.Client, apps appref.Apps, obj O) (Options, error) {
			dc, err := resolveDownloadClient(ctx, c, apps, obj.GetNamespace(), obj.Item())
			if err != nil {
				return Options{}, err
			}
			dc.Fields, err = secretref.ResolveConfigFields(ctx, c, obj.GetNamespace(), "fields",
				provider.ExtraFields(dc.Fields, app.CategoryField))
			if err != nil {
				return Options{}, fmt.Errorf("downloadClients(%s): %w", dc.Name, err)
			}
			dcs := []commonv1alpha1.DownloadClient{dc}
			secrets, err := resolveDownloadClientSecrets(ctx, c, obj.GetNamespace(), dcs)
			return Options{DownloadClients: dcs, DCSecrets: secrets}, err
		},
	}
}

// ObjectReconciler reconciles one object kind.
type ObjectReconciler[O objectResource] struct {
	client.Client
	APIReader client.Reader
	Recorder  events.EventRecorder
	Apps      appref.Apps
	kind      ObjectKind[O]
	// released maps each heldItem that a resource gave up, and that the operator
	// created, to its takeover, until the next pass over the item. An item whose
	// record a restart loses is adopted, so it is never deleted.
	released sync.Map
}

// heldItem is an item in the app an instance reaches at address.
type heldItem struct{ namespace, instance, address, name string }

func (c objectConn) item(name string) heldItem {
	return heldItem{
		namespace: c.obj.GetNamespace(), instance: c.obj.InstanceName(), address: reconciler.AppAddress(c.BaseURL()), name: name,
	}
}

// takeover is the ID of a released item and the resource it was kept for.
type takeover struct {
	id int32
	by types.UID
}

// NewObjectReconciler returns the reconciler for an object kind.
func NewObjectReconciler[O objectResource](
	kind ObjectKind[O], c client.Client, reader client.Reader, recorder events.EventRecorder, apps appref.Apps,
) *ObjectReconciler[O] {
	return &ObjectReconciler[O]{Client: c, APIReader: reader, Recorder: recorder, Apps: apps, kind: kind}
}

func (r *ObjectReconciler[O]) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	return r.integration().Reconcile(ctx, r.Client, r.APIReader, r.Recorder, req)
}

func (r *ObjectReconciler[O]) SetupWithManager(mgr ctrl.Manager) error {
	return r.integration().SetupWithManager(mgr, r.Apps, r)
}

// integration reconciles an object through the instance it names, whose drift
// policy and interval govern it. It serves one pass, and reads the instance
// once, so the policy and the connection come from the same version of it.
func (r *ObjectReconciler[O]) integration() reconciler.Integration[O, objectConn] {
	k := r.kind
	def := Definition(k.app)
	var read struct {
		sync.Once
		instance pvrInstance
		err      error
	}
	lookup := func(ctx context.Context, obj O) (pvrInstance, error) {
		read.Do(func() { read.instance, read.err = r.instance(ctx, obj) })
		return read.instance, read.err
	}
	in := reconciler.Integration[O, objectConn]{
		App:     k.app.Name,
		Name:    strings.ToLower(k.app.Kind) + strings.TrimPrefix(k.path, "/"),
		New:     k.newObj,
		NewList: k.newList,
		Watches: func(mgr ctrl.Manager, b *builder.Builder) (*builder.Builder, error) {
			err := mgr.GetFieldIndexer().IndexField(context.Background(), k.newObj(), instanceRefIndex,
				func(o client.Object) []string { return []string{o.(O).InstanceName()} })
			if err != nil {
				return nil, err
			}
			return b.
				Watches(k.instance, handler.EnqueueRequestsFromMapFunc(objectsOf(r.Client, k.newList())),
					builder.WithPredicates(instanceChanged())).
				Watches(k.newObj(), handler.EnqueueRequestsFromMapFunc(r.waitingFor), builder.WithPredicates(deleted())), nil
		},
		Governor: func(ctx context.Context, obj O) (*commonv1alpha1.ReconcileConfig, error) {
			instance, err := lookup(ctx, obj)
			if apierrors.IsNotFound(err) {
				return nil, nil
			}
			return instance.policy, err
		},
		Connect: func(ctx context.Context, obj O) (objectConn, error) {
			instance, err := lookup(ctx, obj)
			if apierrors.IsNotFound(err) {
				return objectConn{obj: obj}, nil
			}
			if err != nil {
				return objectConn{}, err
			}
			hc, err := connectPVR(ctx, r.Client, obj.GetNamespace(), instance.connection, k.app)
			return objectConn{hc: hc, obj: obj}, err
		},
		Check: func(ctx context.Context, conn objectConn, obj O) error {
			if conn.hc == nil {
				return failure.ReferenceNotFound.Errorf("%s %q not found", k.app.Kind, obj.InstanceName())
			}
			claimant, err := olderClaim(ctx, r.Client, k.newList(), obj)
			if err != nil {
				return failure.Transient.Errorf("listing %s resources: %w", k.app.Kind, err)
			}
			if claimant != "" {
				return failure.NameConflict.Errorf("%q already configures %q in %s %q", claimant, obj.ItemName(), k.app.Kind, obj.InstanceName())
			}
			return pingPVR(ctx, conn.hc, k.app)
		},
		Sync: func(ctx context.Context, conn objectConn, obj O, pass *engine.Pass) []error {
			opts, err := k.options(ctx, r.Client, r.Apps, obj)
			if err != nil {
				return []error{err}
			}
			opts.App = k.app
			items, err := r.items(ctx, conn)
			if err != nil {
				return []error{err}
			}
			if err := r.release(ctx, conn, items, pass.Owned, "Reconcile"); err != nil {
				return []error{err}
			}
			id := itemID(conn.hc, items, obj.ItemName())
			if released, ok := r.released.LoadAndDelete(conn.item(obj.ItemName())); ok && released == (takeover{id: id, by: obj.GetUID()}) {
				pass.Owned.Created(k.resource, obj.ItemName())
			}
			// Set before the writes too, so an item created now is never held
			// against the ID of the one before it.
			obj.SetItemID(id)
			problems := Reconcile(ctx, conn.hc, nil, opts, pass)
			// A failed read leaves the ID set above.
			if items, err := r.items(ctx, conn); err == nil {
				r.disownReplaced(conn, items, pass.Owned, "Reconcile")
				obj.SetItemID(itemID(conn.hc, items, obj.ItemName()))
			}
			return problems
		},
		Cleanup: func(ctx context.Context, conn objectConn, owned *engine.Ownership) error {
			if conn.hc == nil {
				r.emit(conn.obj, corev1.EventTypeWarning, reconciler.ReasonInstanceMissing, "Delete",
					"%s %q is gone, so nothing was removed from it", k.app.Kind, conn.obj.InstanceName())
				return nil
			}
			items, err := r.items(ctx, conn)
			if err != nil {
				return err
			}
			if err := r.release(ctx, conn, items, owned, "Delete"); err != nil {
				return err
			}
			return engine.DeleteManagedResources(ctx, conn.hc, def, owned)
		},
		Deletable: def.Deletable,
	}
	if len(k.appRefKinds) > 0 {
		in.AppRefs, in.RefKinds = downloadClientAppRefs, k.appRefKinds
	}
	return in
}

func (k ObjectKind[O]) endpoint() string {
	return "/api/" + k.app.APIVersion + k.path
}

// items lists what the app holds of the object's kind.
func (r *ObjectReconciler[O]) items(ctx context.Context, conn objectConn) ([]map[string]any, error) {
	items, err := conn.hc.GetJSONList(ctx, r.kind.endpoint())
	if err != nil {
		return nil, fmt.Errorf("%s: listing: %w", r.kind.resource, err)
	}
	return items, nil
}

// release gives up the items in owned that the object must not delete: those
// replaced in the app, and those another resource configures now, which takes
// over the ownership of the item the object's ID confirms. It reads the other
// resources past the cache, because a delete can't be undone.
func (r *ObjectReconciler[O]) release(
	ctx context.Context, conn objectConn, items []map[string]any, owned *engine.Ownership, action string,
) error {
	k, obj := r.kind, conn.obj
	r.disownReplaced(conn, items, owned, action)
	var reader client.Reader = r.Client
	if r.APIReader != nil {
		reader = r.APIReader
	}
	for _, name := range owned.Names(k.resource) {
		if name == obj.ItemName() && obj.GetDeletionTimestamp().IsZero() {
			continue
		}
		others, err := claimants(ctx, reader, k.newList(), obj, name)
		if err != nil {
			return failure.Transient.Errorf("listing %s resources: %w", k.app.Kind, err)
		}
		i := slices.IndexFunc(others, func(o objectResource) bool { return o.GetDeletionTimestamp().IsZero() })
		if i < 0 {
			continue
		}
		if id := itemID(conn.hc, items, name); id != 0 && id == obj.ItemID() {
			r.released.Store(conn.item(name), takeover{id: id, by: others[i].GetUID()})
		}
		owned.Disown(k.resource, name)
		r.emit(obj, corev1.EventTypeNormal, reconciler.ReasonResourceKept, action,
			"Kept %s(%s), which %q configures now", k.resource, name, others[i].GetName())
	}
	return nil
}

// disownReplaced gives up the items in owned that took a recorded name in the
// app, told apart by the object's ID.
func (r *ObjectReconciler[O]) disownReplaced(conn objectConn, items []map[string]any, owned *engine.Ownership, action string) {
	id := conn.obj.ItemID()
	if id == 0 {
		return
	}
	for _, name := range replaced(items, owned.Names(r.kind.resource), conn.obj.ItemName(), id) {
		owned.Disown(r.kind.resource, name)
		r.emit(conn.obj, corev1.EventTypeWarning, reconciler.ReasonOwnershipReset, action,
			"%s(%s) isn't the item the operator created, which had ID %d, so the resource no longer owns it", r.kind.resource, name, id)
	}
}

// replaced lists the owned names that now belong to an item other than the one
// with id. It lists none while current or an owned name still has id, since the
// others are then items from before a rename.
func replaced(items []map[string]any, owned []string, current string, id int32) []string {
	var out []string
	for _, item := range items {
		name, _ := item["name"].(string)
		mine := slices.Contains(owned, name)
		if got, _ := item["id"].(float64); int32(got) == id && (mine || name == current) {
			return nil
		}
		if mine && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

// waitingFor requeues the resources that configure a deleted resource's item,
// which it held until now.
func (r *ObjectReconciler[O]) waitingFor(ctx context.Context, o client.Object) []reconcile.Request {
	obj, ok := o.(O)
	if !ok {
		return nil
	}
	others, err := claimants(ctx, r.Client, r.kind.newList(), obj, obj.ItemName())
	if err != nil {
		log.FromContext(ctx).Error(err, "listing the resources that configure a deleted resource's item")
		return nil
	}
	reqs := make([]reconcile.Request, 0, len(others))
	for _, other := range others {
		reqs = append(reqs, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(other)})
	}
	return reqs
}

func deleted() predicate.Predicate {
	return predicate.Funcs{
		CreateFunc:  func(event.CreateEvent) bool { return false },
		UpdateFunc:  func(event.UpdateEvent) bool { return false },
		GenericFunc: func(event.GenericEvent) bool { return false },
	}
}

func (r *ObjectReconciler[O]) emit(obj client.Object, eventType, reason, action, note string, args ...any) {
	if r.Recorder != nil {
		r.Recorder.Eventf(obj, nil, eventType, reason, action, note, args...)
	}
}

// instance reads the instance obj names. A failure other than its absence is
// Transient.
func (r *ObjectReconciler[O]) instance(ctx context.Context, obj O) (pvrInstance, error) {
	instance, err := r.kind.lookup(ctx, r.Client, obj.GetNamespace(), commonv1alpha1.LocalObjectReference{Name: obj.InstanceName()})
	if err != nil && !apierrors.IsNotFound(err) {
		return pvrInstance{}, failure.Transient.Errorf("reading %s %q: %w", r.kind.app.Kind, obj.InstanceName(), err)
	}
	return instance, err
}

// downloadClientAppRefs returns the app a download client's appRef names.
func downloadClientAppRefs(o client.Object) []commonv1alpha1.AppRef {
	dc, ok := o.(downloadClientResource)
	if !ok || dc.Item().AppRef == (commonv1alpha1.AppRef{}) {
		return nil
	}
	return []commonv1alpha1.AppRef{dc.Item().AppRef}
}

// resolveDownloadClient returns dc with its appRef, if any, replaced by the
// referenced download client's kind, address and credentials.
func resolveDownloadClient(
	ctx context.Context, c client.Reader, apps appref.Apps, namespace string, dc commonv1alpha1.DownloadClient,
) (commonv1alpha1.DownloadClient, error) {
	if dc.AppRef == (commonv1alpha1.AppRef{}) {
		return dc, nil
	}
	target, err := appref.ResolveDownloadClient(ctx, c, apps, namespace, dc.AppRef)
	if err != nil {
		return dc, fmt.Errorf("downloadClients(%s): appRef: %w", dc.Name, err)
	}
	dc.Implementation, dc.Protocol = target.Implementation, target.Protocol
	dc.Host, dc.Port, dc.UseSSL, dc.URLBase = target.Host, target.Port, &target.TLS, target.Base
	dc.UsernameSecretRef, dc.PasswordSecretRef, dc.APIKeySecretRef = target.UsernameSecretRef, target.PasswordSecretRef, target.APIKeySecretRef
	return dc, nil
}

// resolveDownloadClientSecrets resolves all secret references for a list of download clients.
// Returns a map keyed by download client name.
func resolveDownloadClientSecrets(ctx context.Context, c client.Reader, namespace string, downloadClients []commonv1alpha1.DownloadClient) (map[string]DownloadClientResolvedSecrets, error) {
	resolved := make(map[string]DownloadClientResolvedSecrets, len(downloadClients))
	for _, dc := range downloadClients {
		var s DownloadClientResolvedSecrets
		if dc.UsernameSecretRef != (commonv1alpha1.SecretKeyRef{}) {
			val, err := secrets.ResolveSecretKeyRef(ctx, c, namespace, dc.UsernameSecretRef)
			if err != nil {
				return nil, fmt.Errorf("downloadClients(%s): usernameSecretRef: %w", dc.Name, err)
			}
			s.Username = val
		}
		if dc.PasswordSecretRef != (commonv1alpha1.SecretKeyRef{}) {
			val, err := secrets.ResolveSecretKeyRef(ctx, c, namespace, dc.PasswordSecretRef)
			if err != nil {
				return nil, fmt.Errorf("downloadClients(%s): passwordSecretRef: %w", dc.Name, err)
			}
			s.Password = val
		}
		if dc.APIKeySecretRef != (commonv1alpha1.SecretKeyRef{}) {
			val, err := secrets.ResolveSecretKeyRef(ctx, c, namespace, dc.APIKeySecretRef)
			if err != nil {
				return nil, fmt.Errorf("downloadClients(%s): apiKeySecretRef: %w", dc.Name, err)
			}
			s.APIKey = val
		}
		resolved[dc.Name] = s
	}
	return resolved, nil
}
