package pvr

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	downloadsv1alpha1 "github.com/kyleseneker/arrchitect/api/downloads/v1alpha1"
	pvrv1alpha1 "github.com/kyleseneker/arrchitect/api/pvr/v1alpha1"
	"github.com/kyleseneker/arrchitect/internal/controller/appref"
	"github.com/kyleseneker/arrchitect/internal/controller/reconciler"
	"github.com/kyleseneker/arrchitect/internal/testnet"
)

func objectClient(t *testing.T, objs ...client.Object) client.Client {
	t.Helper()
	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, pvrv1alpha1.AddToScheme(scheme))
	require.NoError(t, downloadsv1alpha1.AddToScheme(scheme))
	return fake.NewClientBuilder().WithScheme(scheme).
		WithStatusSubresource(
			&pvrv1alpha1.Sonarr{}, &pvrv1alpha1.SonarrIndexer{}, &pvrv1alpha1.SonarrDownloadClient{},
			&pvrv1alpha1.Radarr{}, &pvrv1alpha1.RadarrIndexer{}, &pvrv1alpha1.RadarrDownloadClient{},
			&pvrv1alpha1.Lidarr{}, &pvrv1alpha1.LidarrIndexer{}, &pvrv1alpha1.LidarrDownloadClient{},
			&pvrv1alpha1.Readarr{}, &pvrv1alpha1.ReadarrIndexer{}, &pvrv1alpha1.ReadarrDownloadClient{},
		).
		WithIndex(&pvrv1alpha1.SonarrIndexer{}, instanceRefIndex, func(o client.Object) []string {
			return []string{o.(*pvrv1alpha1.SonarrIndexer).Spec.SonarrRef.Name}
		}).
		WithIndex(&pvrv1alpha1.SonarrDownloadClient{}, instanceRefIndex, func(o client.Object) []string {
			return []string{o.(*pvrv1alpha1.SonarrDownloadClient).Spec.SonarrRef.Name}
		}).
		WithObjects(objs...).
		Build()
}

func sonarrInstanceAt(url string, rec *commonv1alpha1.ReconcileConfig) *pvrv1alpha1.Sonarr {
	return &pvrv1alpha1.Sonarr{
		Name: "tv", Namespace: "media",
		Spec: pvrv1alpha1.SonarrSpec{
			Connection: commonv1alpha1.AppConnection{
				URL:             url,
				APIKeySecretRef: commonv1alpha1.SecretKeyRef{Name: "app-credentials", Key: "api-key"},
			},
			Reconcile: rec,
		},
	}
}

func sonarrDownloadClient() *pvrv1alpha1.SonarrDownloadClient {
	return &pvrv1alpha1.SonarrDownloadClient{
		Name: "tv-qbittorrent", Namespace: "media",
		Spec: pvrv1alpha1.SonarrDownloadClientSpec{
			SonarrRef:      commonv1alpha1.LocalObjectReference{Name: "tv"},
			DeletionPolicy: reconciler.DeletionPolicyDelete,
			DownloadClient: commonv1alpha1.DownloadClient{
				Name: "qBittorrent", Protocol: "torrent", Implementation: "QBittorrent",
				Host: "qbittorrent", Port: 8080, Category: new("tv"),
			},
		},
	}
}

// reconcileDownloadClient reconciles the download client once and returns it
// as stored afterwards, or nil once it is gone.
func reconcileDownloadClient(t *testing.T, objs ...client.Object) *pvrv1alpha1.SonarrDownloadClient {
	t.Helper()
	c := objectClient(t, objs...)
	r := NewObjectReconciler(SonarrDownloadClients, c, nil, events.NewFakeRecorder(50), nil)
	key := types.NamespacedName{Name: "tv-qbittorrent", Namespace: "media"}
	_, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: key})
	require.NoError(t, err)
	var got pvrv1alpha1.SonarrDownloadClient
	err = c.Get(context.Background(), key, &got)
	if apierrors.IsNotFound(err) {
		return nil
	}
	require.NoError(t, err)
	return &got
}

func statusCondition(t *testing.T, conditions []metav1.Condition, conditionType string) metav1.Condition {
	t.Helper()
	cond := apimeta.FindStatusCondition(conditions, conditionType)
	require.NotNil(t, cond)
	return *cond
}

func TestObjectCreatesItsItemAndOwnsIt(t *testing.T) {
	fa, url := newFakeArr(t, "v3", nil)
	got := reconcileDownloadClient(t, apiKeySecret(), sonarrInstanceAt(url, nil), sonarrDownloadClient())

	assert.True(t, fa.saw("POST", fa.path("downloadclient")))
	assert.Equal(t, []string{"qBittorrent"}, got.Status.GetManagedResources()["downloadClients"])
	assert.Equal(t, metav1.ConditionTrue, statusCondition(t, got.Status.Conditions, reconciler.ConditionReady).Status)
	assert.Contains(t, got.Finalizers, reconciler.Finalizer)
}

func TestObjectClearsItsIDWhenTheAppHoldsTheNameTwice(t *testing.T) {
	_, url := newFakeArr(t, "v3", map[string][]map[string]any{
		"downloadclient": {{"id": float64(7), "name": "qBittorrent"}, {"id": float64(8), "name": "qBittorrent"}},
	})
	dc := sonarrDownloadClient()
	dc.Status.ID = 9
	got := reconcileDownloadClient(t, apiKeySecret(), sonarrInstanceAt(url, nil), dc)

	assert.Zero(t, got.Status.ID, "an ID found before must not stand for a name the app now holds twice")
}

func TestObjectAdoptsAnExistingItemWithoutOwningIt(t *testing.T) {
	fa, url := newFakeArr(t, "v3", map[string][]map[string]any{
		"downloadclient": {{"id": float64(7), "name": "qBittorrent"}},
	})
	got := reconcileDownloadClient(t, apiKeySecret(), sonarrInstanceAt(url, nil), sonarrDownloadClient())

	assert.False(t, fa.saw("POST", fa.path("downloadclient")))
	assert.True(t, fa.sawPrefix("PUT", fa.path("downloadclient/7")))
	assert.Equal(t, int32(7), got.Status.ID)
	assert.Empty(t, got.Status.GetManagedResources()["downloadClients"], "an adopted item must never be deleted with the object")
}

func TestObjectWaitsForItsInstance(t *testing.T) {
	got := reconcileDownloadClient(t, apiKeySecret(), sonarrDownloadClient())
	cond := statusCondition(t, got.Status.Conditions, reconciler.ConditionReady)
	assert.Equal(t, metav1.ConditionFalse, cond.Status)
	assert.Equal(t, reconciler.ReasonReferenceNotFound, cond.Reason)
	assert.Equal(t, `Sonarr "tv" not found`, cond.Message)
}

func TestObjectWithAMissingSecretWritesNothing(t *testing.T) {
	fa, url := newFakeArr(t, "v3", nil)
	dc := sonarrDownloadClient()
	dc.Spec.PasswordSecretRef = commonv1alpha1.SecretKeyRef{Name: "missing", Key: "password"}
	got := reconcileDownloadClient(t, apiKeySecret(), sonarrInstanceAt(url, nil), dc)

	assert.False(t, fa.sawPrefix("POST", "/api/"))
	assert.Equal(t, reconciler.ReasonSecretNotFound, statusCondition(t, got.Status.Conditions, reconciler.ConditionReady).Reason)
}

func TestObjectFollowsItsInstancesObservePolicy(t *testing.T) {
	fa, url := newFakeArr(t, "v3", nil)
	observe := "Observe"
	got := reconcileDownloadClient(t, apiKeySecret(),
		sonarrInstanceAt(url, &commonv1alpha1.ReconcileConfig{DriftPolicy: observe}), sonarrDownloadClient())

	assert.False(t, fa.sawPrefix("POST", "/api/"))
	assert.Equal(t, "DriftDetected", statusCondition(t, got.Status.Conditions, reconciler.ConditionDrifted).Reason)
}

func TestObjectDropsItsFinalizerWhileItsInstanceObserves(t *testing.T) {
	_, url := newFakeArr(t, "v3", nil)
	dc := sonarrDownloadClient()
	dc.Spec.DeletionPolicy = reconciler.DeletionPolicyDelete
	dc.Finalizers = []string{reconciler.Finalizer}
	got := reconcileDownloadClient(t, apiKeySecret(),
		sonarrInstanceAt(url, &commonv1alpha1.ReconcileConfig{DriftPolicy: "Observe"}), dc)

	assert.NotContains(t, got.Finalizers, reconciler.Finalizer, "observe forbids the cleanup the finalizer waits for")
	assert.Equal(t, "DriftDetected", statusCondition(t, got.Status.Conditions, reconciler.ConditionDrifted).Reason, "the object is still observed")
}

// The object owns the one item it names, so a rename replaces the item even
// when the instance leaves prune off.
func TestObjectRenameReplacesItsOldItem(t *testing.T) {
	fa, url := newFakeArr(t, "v3", map[string][]map[string]any{
		"downloadclient": {{"id": float64(7), "name": "qBit"}},
	})
	dc := sonarrDownloadClient()
	dc.Status.SetManagedResources(map[string][]string{"downloadClients": {"qBit"}})
	got := reconcileDownloadClient(t, apiKeySecret(), sonarrInstanceAt(url, nil), dc)

	assert.True(t, fa.saw("POST", fa.path("downloadclient")))
	assert.True(t, fa.saw("DELETE", fa.path("downloadclient/7")))
	assert.Equal(t, []string{"qBittorrent"}, got.Status.GetManagedResources()["downloadClients"])
}

func TestObjectDeletion(t *testing.T) {
	for name, tc := range map[string]struct {
		policy   string
		managed  []string
		instance *commonv1alpha1.ReconcileConfig
		deletes  bool
	}{
		"deletes the item it created":             {policy: reconciler.DeletionPolicyDelete, managed: []string{"qBittorrent"}, deletes: true},
		"leaves an item it adopted":               {policy: reconciler.DeletionPolicyDelete},
		"leaves the item under the orphan policy": {policy: "Orphan", managed: []string{"qBittorrent"}},
		"leaves the item while its instance observes": {
			policy: reconciler.DeletionPolicyDelete, managed: []string{"qBittorrent"},
			instance: &commonv1alpha1.ReconcileConfig{DriftPolicy: "Observe"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			fa, url := newFakeArr(t, "v3", map[string][]map[string]any{
				"downloadclient": {{"id": float64(7), "name": "qBittorrent"}},
			})
			dc := sonarrDownloadClient()
			dc.Spec.DeletionPolicy = tc.policy
			dc.Status.SetManagedResources(map[string][]string{"downloadClients": tc.managed})
			dc.Finalizers = []string{reconciler.Finalizer}
			now := metav1.Now()
			dc.DeletionTimestamp = &now
			got := reconcileDownloadClient(t, apiKeySecret(), sonarrInstanceAt(url, tc.instance), dc)

			assert.Equal(t, tc.deletes, fa.saw("DELETE", fa.path("downloadclient/7")))
			assert.Nil(t, got, "the finalizer was not released")
		})
	}
}

// ownedDownloadClient is a download client resource that created qBittorrent,
// with ID 7, and is older than the ones other tests put beside it.
func ownedDownloadClient(url string) *pvrv1alpha1.SonarrDownloadClient {
	dc := sonarrDownloadClient()
	dc.UID = "tv-qbittorrent"
	dc.CreationTimestamp = metav1.NewTime(time.Now().Add(-time.Hour))
	dc.Finalizers = []string{reconciler.Finalizer}
	dc.Status.ID = 7
	dc.Status.ManagedIDs = managedIDs("qBittorrent", 7)
	dc.Status.AppURL = url
	dc.Status.SetManagedResources(map[string][]string{"downloadClients": {"qBittorrent"}})
	return dc
}

func managedIDs(name string, id int32) []commonv1alpha1.ManagedID {
	return []commonv1alpha1.ManagedID{{Name: name, ID: id}}
}

// siblingDownloadClient is a younger resource that configures item.
func siblingDownloadClient(name, item string) *pvrv1alpha1.SonarrDownloadClient {
	dc := sonarrDownloadClient()
	dc.Name, dc.UID, dc.Spec.Name = name, types.UID(name), item
	dc.CreationTimestamp = metav1.NewTime(time.Now())
	return dc
}

func deleting(dc *pvrv1alpha1.SonarrDownloadClient) *pvrv1alpha1.SonarrDownloadClient {
	now := metav1.Now()
	dc.DeletionTimestamp = &now
	return dc
}

func TestObjectLeavesItsItemToAnotherObjectThatConfiguresIt(t *testing.T) {
	const kept = `Kept downloadClients(qBittorrent), which "sonarr-qbittorrent" configures now`
	renamedItem := func(dc *pvrv1alpha1.SonarrDownloadClient) *pvrv1alpha1.SonarrDownloadClient {
		dc.Spec.Name = "qBit"
		return dc
	}
	otherInstance := siblingDownloadClient("anime-qbittorrent", "qBittorrent")
	otherInstance.Spec.SonarrRef.Name = "anime"
	gone := siblingDownloadClient("gone", "qBittorrent")
	gone.Finalizers = []string{reconciler.Finalizer}

	for name, tc := range map[string]struct {
		change  func(*pvrv1alpha1.SonarrDownloadClient) *pvrv1alpha1.SonarrDownloadClient
		others  []client.Object
		policy  *commonv1alpha1.ReconcileConfig
		deletes bool
		owns    bool
	}{
		"deleted, with a new resource for the item": {
			change: deleting, others: []client.Object{siblingDownloadClient("sonarr-qbittorrent", "qBittorrent")}, owns: true,
		},
		"pointed at another item, with a resource for the old one": {
			change: renamedItem, others: []client.Object{siblingDownloadClient("sonarr-qbittorrent", "qBittorrent")}, owns: true,
		},
		"pointed at another item while its instance observes": {
			change: renamedItem, others: []client.Object{siblingDownloadClient("sonarr-qbittorrent", "qBittorrent")}, owns: true,
			policy: &commonv1alpha1.ReconcileConfig{DriftPolicy: "Observe"},
		},
		"deleted, with resources for other items only": {
			change: deleting, others: []client.Object{siblingDownloadClient("sonarr-sabnzbd", "SABnzbd"), otherInstance}, deletes: true,
		},
		"deleted along with the other resource": {
			change: deleting, others: []client.Object{deleting(gone)}, deletes: true,
		},
	} {
		t.Run(name, func(t *testing.T) {
			fa, url := newFakeArr(t, "v3", map[string][]map[string]any{
				"downloadclient": {{"id": float64(7), "name": "qBittorrent"}},
			})
			c := objectClient(t, append([]client.Object{apiKeySecret(), sonarrInstanceAt(url, tc.policy), tc.change(ownedDownloadClient(url))}, tc.others...)...)
			recorder := events.NewFakeRecorder(50)
			r := NewObjectReconciler(SonarrDownloadClients, c, nil, recorder, nil)
			reconcile := func(name string) {
				_, err := r.Reconcile(context.Background(), ctrl.Request{Name: name, Namespace: "media"})
				require.NoError(t, err)
			}
			reconcile("tv-qbittorrent")

			assert.Equal(t, tc.deletes, fa.saw("DELETE", fa.path("downloadclient/7")))
			assert.Equal(t, tc.owns, strings.Contains(drained(recorder), kept))
			var old pvrv1alpha1.SonarrDownloadClient
			if err := c.Get(context.Background(), types.NamespacedName{Name: "tv-qbittorrent", Namespace: "media"}, &old); !apierrors.IsNotFound(err) {
				require.NoError(t, err)
				assert.NotContains(t, old.Status.GetManagedResources()["downloadClients"], "qBittorrent")
				if cond := apimeta.FindStatusCondition(old.Status.Conditions, reconciler.ConditionDrifted); cond != nil {
					assert.NotContains(t, cond.Message, "qBittorrent", "observe mode reported a deletion enforce mode wouldn't make")
				}
			}
			if tc.owns {
				reconcile("sonarr-qbittorrent")
				var heir pvrv1alpha1.SonarrDownloadClient
				require.NoError(t, c.Get(context.Background(), types.NamespacedName{Name: "sonarr-qbittorrent", Namespace: "media"}, &heir))
				assert.Equal(t, []string{"qBittorrent"}, heir.Status.GetManagedResources()["downloadClients"],
					"the new resource's deletionPolicy would no longer apply to an item the operator created")
				assert.Equal(t, url, heir.Status.AppURL)
			}
		})
	}
}

func TestObjectNeverDeletesAnItemThatReplacedItsOwn(t *testing.T) {
	for name, change := range map[string]func(*pvrv1alpha1.SonarrDownloadClient) *pvrv1alpha1.SonarrDownloadClient{
		"deleted": deleting,
		"pointed at another item": func(dc *pvrv1alpha1.SonarrDownloadClient) *pvrv1alpha1.SonarrDownloadClient {
			dc.Spec.Name = "qBit"
			return dc
		},
	} {
		t.Run(name, func(t *testing.T) {
			fa, url := newFakeArr(t, "v3", map[string][]map[string]any{
				"downloadclient": {{"id": float64(12), "name": "qBittorrent"}},
			})
			c := objectClient(t, apiKeySecret(), sonarrInstanceAt(url, nil), change(ownedDownloadClient(url)))
			recorder := events.NewFakeRecorder(50)
			r := NewObjectReconciler(SonarrDownloadClients, c, nil, recorder, nil)
			_, err := r.Reconcile(context.Background(), ctrl.Request{Name: "tv-qbittorrent", Namespace: "media"})
			require.NoError(t, err)

			assert.False(t, fa.saw("DELETE", fa.path("downloadclient/12")))
			assert.Contains(t, drained(recorder), "no longer owns it: downloadClients(qBittorrent), which had ID 7")
		})
	}
}

func TestObjectAdoptsAnItemThatReplacedItsOwn(t *testing.T) {
	_, url := newFakeArr(t, "v3", map[string][]map[string]any{
		"downloadclient": {{"id": float64(12), "name": "qBittorrent"}},
	})
	got := reconcileDownloadClient(t, apiKeySecret(), sonarrInstanceAt(url, nil), ownedDownloadClient(url))

	assert.Equal(t, int32(12), got.Status.ID)
	assert.Empty(t, got.Status.GetManagedResources()["downloadClients"])
}

func TestObjectStillOwnsAnItemTheAppLost(t *testing.T) {
	fa, url := newFakeArr(t, "v3", nil)
	got := reconcileDownloadClient(t, apiKeySecret(), sonarrInstanceAt(url, nil), ownedDownloadClient(url))

	assert.True(t, fa.saw("POST", fa.path("downloadclient")))
	assert.Equal(t, []string{"qBittorrent"}, got.Status.GetManagedResources()["downloadClients"])
}

// A failed delete leaves the old item owned after a rename, beside the current
// one. Each keeps its own ID.
func TestObjectTracksAnOldItemItFailedToDelete(t *testing.T) {
	renamed := func(t *testing.T) (handover, *fakeClients) {
		dc := ownedDownloadClient("")
		dc.Spec.Name = "qBit"
		h, app := newStatefulHandover(t, dc)
		app.refuseDeletes = true
		got := h.reconcile("tv-qbittorrent")
		app.refuseDeletes = false
		require.Equal(t, int32(20), got.Status.ID)
		require.ElementsMatch(t, append(managedIDs("qBittorrent", 7), managedIDs("qBit", 20)...), got.Status.ManagedIDs)
		return h, app
	}
	old, current := clientsWithIDs(7)[0], map[string]any{"id": 20, "name": "qBit"}
	t.Run("and deletes it later", func(t *testing.T) {
		h, app := renamed(t)
		got := h.reconcile("tv-qbittorrent")
		assert.Equal(t, []string{"7"}, app.deleted)
		assert.Equal(t, managedIDs("qBit", 20), got.Status.ManagedIDs)
	})
	t.Run("but not an item that replaced it", func(t *testing.T) {
		h, app := renamed(t)
		app.set(clientsWithIDs(12)[0], current)
		assert.Equal(t, []string{"qBit"}, ownedClients(h.reconcile("tv-qbittorrent")))
		assert.Empty(t, app.deleted)
	})
	t.Run("and deletes it with the resource once the current one is gone", func(t *testing.T) {
		h, app := renamed(t)
		app.set(old)
		require.NoError(t, h.c.Delete(context.Background(), h.get("tv-qbittorrent")))
		h.reconcile("tv-qbittorrent")
		assert.Equal(t, []string{"7"}, app.deleted)
	})
}

// Before 0.13 a status held only the current item's ID.
func TestObjectReadsAStatusWithoutManagedIDs(t *testing.T) {
	before := func(id int32) *pvrv1alpha1.SonarrDownloadClient {
		dc := ownedDownloadClient("")
		dc.Status.ID, dc.Status.ManagedIDs = id, nil
		return dc
	}
	t.Run("and records the ID", func(t *testing.T) {
		h, _ := newStatefulHandover(t, before(7))
		assert.Equal(t, managedIDs("qBittorrent", 7), h.reconcile("tv-qbittorrent").Status.ManagedIDs)
	})
	t.Run("and gives up a replaced item", func(t *testing.T) {
		h, _ := newStatefulHandover(t, before(5))
		assert.Empty(t, ownedClients(h.reconcile("tv-qbittorrent")))
	})
	t.Run("and never hands over an item whose ID it doesn't know", func(t *testing.T) {
		h, app := newStatefulHandover(t, before(0), siblingDownloadClient("sonarr-qbittorrent", "qBittorrent"))
		got := h.reconcile("tv-qbittorrent")
		assert.Equal(t, []string{"qBittorrent"}, ownedClients(got))
		assert.Zero(t, got.Status.ID)
		require.NoError(t, h.c.Delete(context.Background(), got))
		h.reconcile("tv-qbittorrent")

		assert.Empty(t, app.deleted)
		assert.Empty(t, ownedClients(h.reconcile("sonarr-qbittorrent")))
	})
	t.Run("and takes the ID as the current item's when that one was adopted", func(t *testing.T) {
		dc := before(20)
		dc.Spec.Name = "qBit"
		h, app := newStatefulHandover(t, dc)
		app.set(clientsWithIDs(7)[0], map[string]any{"id": 20, "name": "qBit"})
		assert.Empty(t, ownedClients(h.reconcile("tv-qbittorrent")))
		assert.Equal(t, []string{"7"}, app.deleted)
	})
}

// handover is an old resource that owns qBittorrent, with ID 7, and a younger
// one that configures it too.
type handover struct {
	t   *testing.T
	app *fakeArr
	c   client.Client
	r   *ObjectReconciler[*pvrv1alpha1.SonarrDownloadClient]
}

func newHandover(t *testing.T, old, heir *pvrv1alpha1.SonarrDownloadClient) handover {
	t.Helper()
	app, url := newFakeArr(t, "v3", map[string][]map[string]any{
		"downloadclient": {{"id": float64(7), "name": "qBittorrent"}},
	})
	old.Status.AppURL = url
	c := objectClient(t, apiKeySecret(), sonarrInstanceAt(url, nil), old, heir)
	return handover{t: t, app: app, c: c, r: NewObjectReconciler(SonarrDownloadClients, c, nil, events.NewFakeRecorder(50), nil)}
}

func (h handover) reconcile(name string) *pvrv1alpha1.SonarrDownloadClient {
	h.t.Helper()
	_, err := h.r.Reconcile(context.Background(), ctrl.Request{Name: name, Namespace: "media"})
	require.NoError(h.t, err)
	return h.get(name)
}

// get returns the resource called name, empty once it is gone.
func (h handover) get(name string) *pvrv1alpha1.SonarrDownloadClient {
	h.t.Helper()
	var got pvrv1alpha1.SonarrDownloadClient
	require.NoError(h.t, client.IgnoreNotFound(h.c.Get(context.Background(), types.NamespacedName{Name: name, Namespace: "media"}, &got)))
	return &got
}

func ownedClients(dc *pvrv1alpha1.SonarrDownloadClient) []string {
	return dc.Status.GetManagedResources()["downloadClients"]
}

func TestHandoverIgnoresTheIDOfTheHeirsLastItem(t *testing.T) {
	heir := siblingDownloadClient("sonarr-qbittorrent", "qBittorrent")
	heir.Status.ID = 5
	h := newHandover(t, deleting(ownedDownloadClient("")), heir)
	h.reconcile("tv-qbittorrent")

	got := h.reconcile("sonarr-qbittorrent")
	assert.Equal(t, []string{"qBittorrent"}, ownedClients(got))
	assert.Equal(t, int32(7), got.Status.ID)
	assert.Equal(t, []string{"qBittorrent"}, ownedClients(h.reconcile("sonarr-qbittorrent")), "a later pass disowned it")
}

// One commit can change both resources, and two workers then run them at once.
func TestHandoverSurvivesAnOverlappingPassOverTheHeir(t *testing.T) {
	old := ownedDownloadClient("")
	old.Spec.Name = "qBit"
	h := newHandover(t, old, siblingDownloadClient("sonarr-qbittorrent", "qBittorrent"))
	base, ok := h.c.(client.WithWatch)
	require.True(t, ok)
	var overlap sync.Once
	h.r.Client = interceptor.NewClient(base, interceptor.Funcs{SubResourcePatch: func(
		ctx context.Context, c client.Client, subResource string, obj client.Object, patch client.Patch, opts ...client.SubResourcePatchOption,
	) error {
		if obj.GetName() == "sonarr-qbittorrent" {
			overlap.Do(func() { h.reconcile("tv-qbittorrent") })
		}
		return c.SubResource(subResource).Patch(ctx, obj, patch, opts...)
	}})
	h.reconcile("sonarr-qbittorrent")

	assert.Equal(t, []string{"qBittorrent"}, ownedClients(h.reconcile("sonarr-qbittorrent")))
}

func TestHandoverIsForTheSameItemOnly(t *testing.T) {
	t.Run("replaced in the app before the heir syncs", func(t *testing.T) {
		h := newHandover(t, deleting(ownedDownloadClient("")), siblingDownloadClient("sonarr-qbittorrent", "qBittorrent"))
		h.reconcile("tv-qbittorrent")
		h.app.existing["downloadclient"] = []map[string]any{{"id": float64(12), "name": "qBittorrent"}}

		got := h.reconcile("sonarr-qbittorrent")
		assert.Empty(t, ownedClients(got))
		assert.Equal(t, int32(12), got.Status.ID)
		h.app.existing["downloadclient"] = []map[string]any{{"id": float64(7), "name": "qBittorrent"}}
		assert.Empty(t, ownedClients(h.reconcile("sonarr-qbittorrent")), "an old handover was used later")
	})
	t.Run("in another app", func(t *testing.T) {
		h := newHandover(t, deleting(ownedDownloadClient("")), siblingDownloadClient("sonarr-qbittorrent", "qBittorrent"))
		h.reconcile("tv-qbittorrent")
		_, other := newFakeArr(t, "v3", map[string][]map[string]any{
			"downloadclient": {{"id": float64(7), "name": "qBittorrent"}},
		})
		var instance pvrv1alpha1.Sonarr
		require.NoError(t, h.c.Get(context.Background(), types.NamespacedName{Name: "tv", Namespace: "media"}, &instance))
		instance.Spec.Connection.URL = other
		require.NoError(t, h.c.Update(context.Background(), &instance))

		assert.Empty(t, ownedClients(h.reconcile("sonarr-qbittorrent")))
	})
}

func TestHandoverIsForTheResourceThatKeptTheItem(t *testing.T) {
	heir := siblingDownloadClient("sonarr-qbittorrent", "qBittorrent")
	h := newHandover(t, deleting(ownedDownloadClient("")), heir)
	h.reconcile("tv-qbittorrent")
	require.NoError(t, h.c.Delete(context.Background(), heir))
	again := siblingDownloadClient("sonarr-qbittorrent", "qBittorrent")
	again.UID = "created-again"
	require.NoError(t, h.c.Create(context.Background(), again))

	assert.Empty(t, ownedClients(h.reconcile("sonarr-qbittorrent")))
}

func TestHandoverComparesAddressesAsOwnershipDoes(t *testing.T) {
	h := newHandover(t, deleting(ownedDownloadClient("")), siblingDownloadClient("sonarr-qbittorrent", "qBittorrent"))
	h.reconcile("tv-qbittorrent")
	var instance pvrv1alpha1.Sonarr
	require.NoError(t, h.c.Get(context.Background(), types.NamespacedName{Name: "tv", Namespace: "media"}, &instance))
	instance.Spec.Connection.URL = strings.Replace(instance.Spec.Connection.URL, "http://", "HTTP://", 1)
	require.NoError(t, h.c.Update(context.Background(), &instance))

	assert.Equal(t, []string{"qBittorrent"}, ownedClients(h.reconcile("sonarr-qbittorrent")))
}

// fakeClients is a Sonarr that keeps its download clients. afterList runs after
// each listing it serves, with how many it has served.
type fakeClients struct {
	mu        sync.Mutex
	clients   []map[string]any
	nextID    int
	listed    int
	deleted   []string
	down      bool
	afterList func(f *fakeClients, listed int)

	refuseDeletes bool
}

// clientsWithIDs are download clients that are all called qBittorrent.
func clientsWithIDs(ids ...int) []map[string]any {
	out := make([]map[string]any, len(ids))
	for i, id := range ids {
		out[i] = map[string]any{"id": id, "name": "qBittorrent"}
	}
	return out
}

func (f *fakeClients) set(clients ...map[string]any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.clients = clients
}

func (f *fakeClients) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	_, id, one := strings.Cut(r.URL.Path, "/downloadclient/")
	switch {
	case strings.HasSuffix(r.URL.Path, "/system/status"):
		_ = json.NewEncoder(w).Encode(map[string]any{"version": "4.0.0"})
	case f.refuseDeletes && r.Method == http.MethodDelete:
		w.WriteHeader(http.StatusInternalServerError)
	case one && r.Method == http.MethodDelete:
		f.deleted = append(f.deleted, id)
		f.clients = slices.DeleteFunc(f.clients, func(c map[string]any) bool { return fmt.Sprint(c["id"]) == id })
	case strings.HasSuffix(r.URL.Path, "/downloadclient") && r.Method == http.MethodPost:
		created := map[string]any{}
		_ = json.NewDecoder(r.Body).Decode(&created)
		created["id"] = f.nextID
		f.nextID++
		f.clients = append(f.clients, created)
		_ = json.NewEncoder(w).Encode(created)
	case f.down:
		w.WriteHeader(http.StatusInternalServerError)
	case strings.HasSuffix(r.URL.Path, "/downloadclient"):
		_ = json.NewEncoder(w).Encode(f.clients)
		f.listed++
		if f.afterList != nil {
			f.afterList(f, f.listed)
		}
	default:
		_ = json.NewEncoder(w).Encode([]any{})
	}
}

// newStatefulHandover is a handover against an app that keeps its clients:
// qBittorrent, with ID 7, at first.
func newStatefulHandover(t *testing.T, old *pvrv1alpha1.SonarrDownloadClient, others ...client.Object) (handover, *fakeClients) {
	t.Helper()
	app := &fakeClients{clients: clientsWithIDs(7), nextID: 20}
	srv := testnet.Serve(t, app)
	old.Status.AppURL = srv.URL
	c := objectClient(t, append([]client.Object{apiKeySecret(), sonarrInstanceAt(srv.URL, nil), old}, others...)...)
	return handover{t: t, c: c, r: NewObjectReconciler(SonarrDownloadClients, c, nil, events.NewFakeRecorder(50), nil)}, app
}

// failStatusWrite makes the next status write of the resource called name fail.
func (h handover) failStatusWrite(name string) {
	h.t.Helper()
	base, ok := h.c.(client.WithWatch)
	require.True(h.t, ok)
	var once sync.Once
	h.r.Client = interceptor.NewClient(base, interceptor.Funcs{SubResourcePatch: func(
		ctx context.Context, c client.Client, subResource string, obj client.Object, patch client.Patch, opts ...client.SubResourcePatchOption,
	) error {
		var err error
		if obj.GetName() == name {
			once.Do(func() { err = apierrors.NewServiceUnavailable("etcd is away") })
		}
		if err != nil {
			return err
		}
		return c.SubResource(subResource).Patch(ctx, obj, patch, opts...)
	}})
	_, err := h.r.Reconcile(context.Background(), ctrl.Request{Name: name, Namespace: "media"})
	require.Error(h.t, err)
}

func TestObjectDisownsAnItemReplacedDuringItsPass(t *testing.T) {
	for name, takesOver := range map[string]bool{"that it created": false, "that it takes over": true} {
		t.Run(name, func(t *testing.T) {
			old, pass := ownedDownloadClient(""), "tv-qbittorrent"
			if takesOver {
				old, pass = deleting(old), "sonarr-qbittorrent"
			}
			h, app := newStatefulHandover(t, old, siblingDownloadClient("sonarr-qbittorrent", "qBittorrent"))
			if takesOver {
				h.reconcile("tv-qbittorrent")
			}
			app.afterList = func(f *fakeClients, _ int) { f.clients = clientsWithIDs(12) }

			got := h.reconcile(pass)
			assert.Equal(t, int32(12), got.Status.ID)
			assert.Empty(t, ownedClients(got))
		})
	}
}

func TestObjectOwnsAnItemItCreatesAgainDuringItsPass(t *testing.T) {
	h, app := newStatefulHandover(t, ownedDownloadClient(""))
	app.afterList = func(f *fakeClients, listed int) {
		if listed == 1 {
			f.clients = nil
		}
	}

	got := h.reconcile("tv-qbittorrent")
	assert.Equal(t, int32(20), got.Status.ID)
	assert.Equal(t, []string{"qBittorrent"}, ownedClients(got), "the operator gave up an item it had just created")
}

func TestObjectKnowsTheIDOfWhatItCreatesWithoutReadingItBack(t *testing.T) {
	h, app := newStatefulHandover(t, ownedDownloadClient(""))
	app.set()
	app.afterList = func(f *fakeClients, listed int) { f.down = listed == 3 }
	got := h.reconcile("tv-qbittorrent")
	assert.Equal(t, int32(20), got.Status.ID)
	assert.Equal(t, []string{"qBittorrent"}, ownedClients(got))

	app.down = false
	app.set(clientsWithIDs(12)...)
	assert.Empty(t, ownedClients(h.reconcile("tv-qbittorrent")), "the operator took a replacement for the item it created")
}

func TestObjectNeverDeletesAnItemReplacedDuringTheDeletion(t *testing.T) {
	renamed := ownedDownloadClient("")
	renamed.Spec.Name = "qBit"
	for name, dc := range map[string]*pvrv1alpha1.SonarrDownloadClient{
		"deleted": deleting(ownedDownloadClient("")), "pointed at another item": renamed,
	} {
		t.Run(name, func(t *testing.T) {
			h, app := newStatefulHandover(t, dc)
			app.afterList = func(f *fakeClients, listed int) {
				if listed == 1 {
					f.clients = clientsWithIDs(12)
				}
			}
			h.reconcile("tv-qbittorrent")

			assert.Empty(t, app.deleted)
		})
	}
}

func TestObjectKeepsItsIDWhileTheAppHoldsTheNameTwice(t *testing.T) {
	h, app := newStatefulHandover(t, ownedDownloadClient(""))
	app.set(clientsWithIDs(7, 8)...)
	assert.Equal(t, int32(7), h.reconcile("tv-qbittorrent").Status.ID)

	app.set(clientsWithIDs(8)...)
	assert.Empty(t, ownedClients(h.reconcile("tv-qbittorrent")), "the operator took the other item for the one it created")
}

func TestHandoverSurvivesAFailedStatusWrite(t *testing.T) {
	heir := siblingDownloadClient("sonarr-qbittorrent", "qBittorrent")
	heir.Status.ID = 5
	t.Run("of the same item", func(t *testing.T) {
		h, _ := newStatefulHandover(t, deleting(ownedDownloadClient("")), heir.DeepCopy())
		h.reconcile("tv-qbittorrent")
		h.failStatusWrite("sonarr-qbittorrent")

		got := h.reconcile("sonarr-qbittorrent")
		assert.Equal(t, []string{"qBittorrent"}, ownedClients(got))
		assert.Equal(t, int32(7), got.Status.ID)
	})
	t.Run("but not when the item was replaced since", func(t *testing.T) {
		fresh := heir.DeepCopy()
		fresh.Status.ID = 0
		h, app := newStatefulHandover(t, deleting(ownedDownloadClient("")), fresh)
		h.reconcile("tv-qbittorrent")
		h.failStatusWrite("sonarr-qbittorrent")
		app.set(clientsWithIDs(12)...)

		assert.Empty(t, ownedClients(h.reconcile("sonarr-qbittorrent")))
	})
}

func TestHandoverLeavesNothingBehindWhenTheHeirIsDeletedToo(t *testing.T) {
	heir := func() *pvrv1alpha1.SonarrDownloadClient {
		dc := siblingDownloadClient("sonarr-qbittorrent", "qBittorrent")
		dc.Finalizers = []string{reconciler.Finalizer}
		return dc
	}
	t.Run("before it took the item over", func(t *testing.T) {
		h, app := newStatefulHandover(t, deleting(ownedDownloadClient("")), heir())
		h.reconcile("tv-qbittorrent")
		assert.Empty(t, app.deleted)
		require.NoError(t, h.c.Delete(context.Background(), heir()))
		h.reconcile("sonarr-qbittorrent")

		assert.Equal(t, []string{"7"}, app.deleted)
	})
	t.Run("before it took the item over, after a failed cleanup", func(t *testing.T) {
		h, app := newStatefulHandover(t, deleting(ownedDownloadClient("")), heir())
		h.reconcile("tv-qbittorrent")
		require.NoError(t, h.c.Delete(context.Background(), heir()))
		app.down = true
		_, err := h.r.Reconcile(context.Background(), ctrl.Request{Name: "sonarr-qbittorrent", Namespace: "media"})
		require.Error(t, err)
		app.down = false
		h.reconcile("sonarr-qbittorrent")

		assert.Equal(t, []string{"7"}, app.deleted)
	})
	t.Run("before it took the item over, with a third resource for it", func(t *testing.T) {
		third := siblingDownloadClient("third", "qBittorrent")
		third.CreationTimestamp = metav1.NewTime(time.Now().Add(time.Hour))
		h, app := newStatefulHandover(t, deleting(ownedDownloadClient("")), heir(), third)
		h.reconcile("tv-qbittorrent")
		require.NoError(t, h.c.Delete(context.Background(), heir()))
		h.reconcile("sonarr-qbittorrent")

		assert.Empty(t, app.deleted)
		assert.Equal(t, []string{"qBittorrent"}, ownedClients(h.reconcile("third")))
	})
	t.Run("before it took the item over, after it was pointed at another app", func(t *testing.T) {
		moved := heir()
		moved.Status.AppURL = "http://sonarr-old:8989"
		moved.Status.SetManagedResources(map[string][]string{"downloadClients": {"qBittorrent"}})
		moved.Status.ID, moved.Status.ManagedIDs = 5, managedIDs("qBittorrent", 5)
		h, app := newStatefulHandover(t, deleting(ownedDownloadClient("")), moved)
		h.reconcile("tv-qbittorrent")
		require.NoError(t, h.c.Delete(context.Background(), heir()))
		h.reconcile("sonarr-qbittorrent")

		assert.Equal(t, []string{"7"}, app.deleted)
	})
	t.Run("after an older resource was pointed at the item", func(t *testing.T) {
		older := siblingDownloadClient("older", "qBit")
		older.CreationTimestamp = metav1.NewTime(time.Now().Add(-time.Minute))
		h, app := newStatefulHandover(t, deleting(ownedDownloadClient("")), heir(), older)
		h.reconcile("tv-qbittorrent")
		older = h.get("older")
		older.Spec.Name = "qBittorrent"
		require.NoError(t, h.c.Update(context.Background(), older))
		h.reconcile("older")
		require.NoError(t, h.c.Delete(context.Background(), heir()))
		h.reconcile("sonarr-qbittorrent")

		assert.Empty(t, app.deleted)
		assert.Equal(t, []string{"qBittorrent"}, ownedClients(h.reconcile("older")))
	})
	t.Run("while the old resource was choosing it", func(t *testing.T) {
		h, app := newStatefulHandover(t, deleting(ownedDownloadClient("")), heir())
		base, ok := h.c.(client.WithWatch)
		require.True(t, ok)
		var once sync.Once
		h.r.APIReader = interceptor.NewClient(base, interceptor.Funcs{List: func(
			ctx context.Context, c client.WithWatch, list client.ObjectList, opts ...client.ListOption,
		) error {
			err := c.List(ctx, list, opts...)
			once.Do(func() {
				require.NoError(t, h.c.Delete(ctx, heir()))
				h.reconcile("sonarr-qbittorrent")
			})
			return err
		}})
		h.reconcile("tv-qbittorrent")

		assert.Equal(t, []string{"7"}, app.deleted)
	})
}

func TestHandoverCoversAnHeirPointedAtAnotherItem(t *testing.T) {
	h, app := newStatefulHandover(t, deleting(ownedDownloadClient("")), siblingDownloadClient("sonarr-qbittorrent", "qBittorrent"))
	h.reconcile("tv-qbittorrent")
	heir := h.get("sonarr-qbittorrent")
	heir.Spec.Name = "qBit"
	require.NoError(t, h.c.Update(context.Background(), heir))
	got := h.reconcile("sonarr-qbittorrent")

	assert.Equal(t, []string{"7"}, app.deleted, "the item it no longer configures was left behind")
	assert.Equal(t, []string{"qBit"}, ownedClients(got))
	assert.Equal(t, int32(20), got.Status.ID)
}

// drained joins the events recorded so far.
func drained(recorder *events.FakeRecorder) string {
	var out []string
	for {
		select {
		case e := <-recorder.Events:
			out = append(out, e)
		default:
			return strings.Join(out, "\n")
		}
	}
}

func TestObjectDeletionWithoutItsInstanceReleasesTheFinalizer(t *testing.T) {
	dc := sonarrDownloadClient()
	dc.Status.SetManagedResources(map[string][]string{"downloadClients": {"qBittorrent"}})
	dc.Finalizers = []string{reconciler.Finalizer}
	now := metav1.Now()
	dc.DeletionTimestamp = &now
	got := reconcileDownloadClient(t, apiKeySecret(), dc)
	assert.Nil(t, got)
}

func TestIndexerObjectReadsItsFieldsFromSecrets(t *testing.T) {
	fa, url := newFakeArr(t, "v3", nil)
	secret := &corev1.Secret{
		Name: "indexer", Namespace: "media",
		Data: map[string][]byte{"api-key": []byte("k")},
	}
	idx := &pvrv1alpha1.SonarrIndexer{
		Name: "tv-nzbgeek", Namespace: "media",
		Spec: pvrv1alpha1.SonarrIndexerSpec{
			SonarrRef:      commonv1alpha1.LocalObjectReference{Name: "tv"},
			DeletionPolicy: reconciler.DeletionPolicyDelete,
			Indexer: commonv1alpha1.Indexer{
				Name: "NZBgeek", Protocol: "usenet", Implementation: "Newznab",
				Fields: []commonv1alpha1.ConfigField{{Name: "apiKey", ValueFrom: commonv1alpha1.ValueSource{
					SecretKeyRef: commonv1alpha1.SecretKeyRef{Name: "indexer", Key: "api-key"},
				}}},
			},
		},
	}
	c := objectClient(t, apiKeySecret(), secret, sonarrInstanceAt(url, nil), idx)
	r := NewObjectReconciler(SonarrIndexers, c, nil, events.NewFakeRecorder(50), nil)
	_, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(idx)})
	require.NoError(t, err)

	assert.True(t, fa.saw("POST", fa.path("indexer")))
	require.NoError(t, c.Get(context.Background(), client.ObjectKeyFromObject(idx), idx))
	assert.Equal(t, []string{"NZBgeek"}, idx.Status.GetManagedResources()["indexers"])
}

func reconcileIndexerWithClient(t *testing.T, clientName string) (*fakeArr, *pvrv1alpha1.SonarrIndexer) {
	t.Helper()
	fa, url := newFakeArr(t, "v3", map[string][]map[string]any{
		"downloadclient": {{"id": float64(4), "name": "qBittorrent"}, {"id": float64(7), "name": "SABnzbd"}},
	})
	idx := &pvrv1alpha1.SonarrIndexer{
		Name: "tv-nzbgeek", Namespace: "media",
		Spec: pvrv1alpha1.SonarrIndexerSpec{
			SonarrRef: commonv1alpha1.LocalObjectReference{Name: "tv"},
			Indexer: commonv1alpha1.Indexer{
				Name: "NZBgeek", Protocol: "usenet", Implementation: "Newznab", DownloadClientName: new(clientName),
			},
		},
	}
	c := objectClient(t, apiKeySecret(), sonarrInstanceAt(url, nil), idx)
	r := NewObjectReconciler(SonarrIndexers, c, nil, events.NewFakeRecorder(50), nil)
	_, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(idx)})
	require.NoError(t, err)
	require.NoError(t, c.Get(context.Background(), client.ObjectKeyFromObject(idx), idx))
	return fa, idx
}

func TestIndexerObjectPinsItsDownloadClientByName(t *testing.T) {
	fa, _ := reconcileIndexerWithClient(t, "SABnzbd")

	sent := fa.sent(fa.path("indexer"))
	require.Len(t, sent, 1)
	assert.Equal(t, float64(7), sent[0]["downloadClientId"])
}

func TestIndexerObjectReportsADownloadClientTheAppLacks(t *testing.T) {
	fa, idx := reconcileIndexerWithClient(t, "NZBGet")

	assert.Empty(t, fa.sent(fa.path("indexer")), "wrote the indexer without its download client")
	ready := apimeta.FindStatusCondition(idx.Status.Conditions, "Ready")
	require.NotNil(t, ready)
	assert.Equal(t, metav1.ConditionFalse, ready.Status)
	assert.Contains(t, ready.Message, "download client")
	assert.Contains(t, ready.Message, "NZBGet")
}

func TestInstanceChangeRequeuesOnlyItsObjects(t *testing.T) {
	named := func(namespace, name, instance string) *pvrv1alpha1.SonarrDownloadClient {
		dc := sonarrDownloadClient()
		dc.Namespace, dc.Name, dc.Spec.SonarrRef.Name = namespace, name, instance
		return dc
	}
	c := objectClient(t,
		named("media", "tv-qbittorrent", "tv"),
		named("media", "anime-qbittorrent", "anime"),
		named("other", "tv-qbittorrent", "tv"),
	)
	reqs := objectsOf(c, &pvrv1alpha1.SonarrDownloadClientList{})(context.Background(), sonarrInstanceAt("", nil))
	assert.Equal(t, []reconcile.Request{{Namespace: "media", Name: "tv-qbittorrent"}}, reqs)
}

func TestObjectLeavesAnItemAnOlderObjectConfigures(t *testing.T) {
	fa, url := newFakeArr(t, "v3", nil)
	older := sonarrDownloadClient()
	older.Name = "tv-qbit"
	older.CreationTimestamp = metav1.NewTime(time.Now().Add(-time.Hour))
	younger := sonarrDownloadClient()
	younger.CreationTimestamp = metav1.Now()
	got := reconcileDownloadClient(t, apiKeySecret(), sonarrInstanceAt(url, nil), older, younger)

	assert.False(t, fa.sawPrefix("POST", "/api/"))
	cond := statusCondition(t, got.Status.Conditions, reconciler.ConditionReady)
	assert.Equal(t, reconciler.ReasonNameConflict, cond.Reason)
	assert.Equal(t, `"tv-qbit" already configures "qBittorrent" in Sonarr "tv"`, cond.Message)
}

func TestInstanceChangedPassesSpecChangesAndSyncing(t *testing.T) {
	at := func(generation int64, ready metav1.ConditionStatus) *pvrv1alpha1.Sonarr {
		s := sonarrInstanceAt("", nil)
		s.Generation = generation
		if ready != "" {
			s.Status.Conditions = []metav1.Condition{{Type: reconciler.ConditionReady, Status: ready}}
		}
		return s
	}
	p := instanceChanged()
	assert.True(t, p.Update(event.UpdateEvent{ObjectOld: at(1, ""), ObjectNew: at(2, "")}), "a spec change")
	assert.True(t, p.Update(event.UpdateEvent{ObjectOld: at(1, ""), ObjectNew: at(1, metav1.ConditionTrue)}), "a first sync")
	assert.True(t, p.Update(event.UpdateEvent{ObjectOld: at(1, metav1.ConditionFalse), ObjectNew: at(1, metav1.ConditionTrue)}))
	assert.False(t, p.Update(event.UpdateEvent{ObjectOld: at(1, metav1.ConditionTrue), ObjectNew: at(1, metav1.ConditionTrue)}),
		"a routine status write")
}

// The object controllers share one implementation, so each app's case only
// checks that its controllers reach that app, at its API version, through the
// instance kind they name.
func TestEveryPVRAppsObjectsReachItsApp(t *testing.T) {
	conn := func(url string) commonv1alpha1.AppConnection {
		return commonv1alpha1.AppConnection{URL: url, APIKeySecretRef: commonv1alpha1.SecretKeyRef{Name: "app-credentials", Key: "api-key"}}
	}
	ref := commonv1alpha1.LocalObjectReference{Name: "app"}
	dc := commonv1alpha1.DownloadClient{Name: "qBittorrent", Protocol: "torrent", Implementation: "QBittorrent", Host: "qbittorrent", Port: 8080}
	idx := commonv1alpha1.Indexer{Name: "Torznab", Protocol: "torrent", Implementation: "Torznab"}
	meta := func(name string) metav1.ObjectMeta { return metav1.ObjectMeta{Name: name, Namespace: "media"} }
	for _, app := range []struct {
		name, apiVer, kind string
		instance           func(url string) client.Object
		objects            []client.Object
		reconcilers        func(client.Client) []reconcile.Reconciler
	}{
		{
			name: "sonarr", apiVer: "v3", kind: "Sonarr",
			instance: func(url string) client.Object {
				return &pvrv1alpha1.Sonarr{ObjectMeta: meta("app"), Spec: pvrv1alpha1.SonarrSpec{Connection: conn(url)}}
			},
			objects: []client.Object{
				&pvrv1alpha1.SonarrDownloadClient{ObjectMeta: meta("dc"), Spec: pvrv1alpha1.SonarrDownloadClientSpec{SonarrRef: ref, DownloadClient: dc}},
				&pvrv1alpha1.SonarrIndexer{ObjectMeta: meta("idx"), Spec: pvrv1alpha1.SonarrIndexerSpec{SonarrRef: ref, Indexer: idx}},
			},
			reconcilers: func(c client.Client) []reconcile.Reconciler {
				return []reconcile.Reconciler{
					NewObjectReconciler(SonarrDownloadClients, c, nil, events.NewFakeRecorder(50), nil),
					NewObjectReconciler(SonarrIndexers, c, nil, events.NewFakeRecorder(50), nil),
				}
			},
		},
		{
			name: "radarr", apiVer: "v3", kind: "Radarr",
			instance: func(url string) client.Object {
				return &pvrv1alpha1.Radarr{ObjectMeta: meta("app"), Spec: pvrv1alpha1.RadarrSpec{Connection: conn(url)}}
			},
			objects: []client.Object{
				&pvrv1alpha1.RadarrDownloadClient{ObjectMeta: meta("dc"), Spec: pvrv1alpha1.RadarrDownloadClientSpec{RadarrRef: ref, DownloadClient: dc}},
				&pvrv1alpha1.RadarrIndexer{ObjectMeta: meta("idx"), Spec: pvrv1alpha1.RadarrIndexerSpec{RadarrRef: ref, Indexer: idx}},
			},
			reconcilers: func(c client.Client) []reconcile.Reconciler {
				return []reconcile.Reconciler{
					NewObjectReconciler(RadarrDownloadClients, c, nil, events.NewFakeRecorder(50), nil),
					NewObjectReconciler(RadarrIndexers, c, nil, events.NewFakeRecorder(50), nil),
				}
			},
		},
		{
			name: "lidarr", apiVer: "v1", kind: "Lidarr",
			instance: func(url string) client.Object {
				return &pvrv1alpha1.Lidarr{ObjectMeta: meta("app"), Spec: pvrv1alpha1.LidarrSpec{Connection: conn(url)}}
			},
			objects: []client.Object{
				&pvrv1alpha1.LidarrDownloadClient{ObjectMeta: meta("dc"), Spec: pvrv1alpha1.LidarrDownloadClientSpec{LidarrRef: ref, DownloadClient: dc}},
				&pvrv1alpha1.LidarrIndexer{ObjectMeta: meta("idx"), Spec: pvrv1alpha1.LidarrIndexerSpec{LidarrRef: ref, Indexer: idx}},
			},
			reconcilers: func(c client.Client) []reconcile.Reconciler {
				return []reconcile.Reconciler{
					NewObjectReconciler(LidarrDownloadClients, c, nil, events.NewFakeRecorder(50), nil),
					NewObjectReconciler(LidarrIndexers, c, nil, events.NewFakeRecorder(50), nil),
				}
			},
		},
		{
			name: "readarr", apiVer: "v1", kind: "Readarr",
			instance: func(url string) client.Object {
				return &pvrv1alpha1.Readarr{ObjectMeta: meta("app"), Spec: pvrv1alpha1.ReadarrSpec{Connection: conn(url)}}
			},
			objects: []client.Object{
				&pvrv1alpha1.ReadarrDownloadClient{ObjectMeta: meta("dc"), Spec: pvrv1alpha1.ReadarrDownloadClientSpec{ReadarrRef: ref, DownloadClient: dc}},
				&pvrv1alpha1.ReadarrIndexer{ObjectMeta: meta("idx"), Spec: pvrv1alpha1.ReadarrIndexerSpec{ReadarrRef: ref, Indexer: idx}},
			},
			reconcilers: func(c client.Client) []reconcile.Reconciler {
				return []reconcile.Reconciler{
					NewObjectReconciler(ReadarrDownloadClients, c, nil, events.NewFakeRecorder(50), nil),
					NewObjectReconciler(ReadarrIndexers, c, nil, events.NewFakeRecorder(50), nil),
				}
			},
		},
	} {
		t.Run(app.name, func(t *testing.T) {
			ctx := context.Background()
			missing := objectClient(t, append([]client.Object{apiKeySecret()}, app.objects...)...)
			for i, r := range app.reconcilers(missing) {
				_, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(app.objects[i])})
				require.NoError(t, err)
				obj := app.objects[i].DeepCopyObject().(reconciler.ConfigResource)
				require.NoError(t, missing.Get(ctx, client.ObjectKeyFromObject(obj), obj))
				assert.Equal(t, app.kind+` "app" not found`, statusCondition(t, obj.GetConfigStatus().Conditions, reconciler.ConditionReady).Message)
			}

			fa, url := newFakeArr(t, app.apiVer, nil)
			c := objectClient(t, append([]client.Object{apiKeySecret(), app.instance(url)}, app.objects...)...)
			for i, r := range app.reconcilers(c) {
				_, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(app.objects[i])})
				require.NoError(t, err)
			}
			assert.True(t, fa.saw("POST", fa.path("downloadclient")), "the download client never reached %s", app.name)
			assert.True(t, fa.saw("POST", fa.path("indexer")), "the indexer never reached %s", app.name)
		})
	}
}

// Fields read their values from Secrets, and a connection setting left in
// fields is ignored without reading its Secret.
func TestObjectDownloadClientReadsItsFieldsFromSecrets(t *testing.T) {
	fa, url := newFakeArr(t, "v3", nil)
	secret := apiKeySecret()
	secret.Data["state"] = []byte("1")
	dc := sonarrDownloadClient()
	dc.Spec.Fields = []commonv1alpha1.ConfigField{
		{Name: "initialState", ValueFrom: commonv1alpha1.ValueSource{
			SecretKeyRef: commonv1alpha1.SecretKeyRef{Name: "app-credentials", Key: "state"},
		}},
		{Name: "host", ValueFrom: commonv1alpha1.ValueSource{
			SecretKeyRef: commonv1alpha1.SecretKeyRef{Name: "missing", Key: "host"},
		}},
	}

	got := reconcileDownloadClient(t, secret, sonarrInstanceAt(url, nil), dc)

	ready := statusCondition(t, got.Status.Conditions, reconciler.ConditionReady)
	require.Equal(t, metav1.ConditionTrue, ready.Status, ready.Message)
	sent := fa.sent(fa.path("downloadclient"))
	require.Len(t, sent, 1)
	fields := map[string]any{}
	for _, f := range sent[0]["fields"].([]any) {
		m := f.(map[string]any)
		fields[m["name"].(string)] = m["value"]
	}
	assert.Equal(t, "1", fields["initialState"])
	assert.Equal(t, "qbittorrent", fields["host"])
}

func TestObjectDownloadClientAppRefUsesTheReferencedClient(t *testing.T) {
	creds := func(key string) commonv1alpha1.SecretKeyRef {
		return commonv1alpha1.SecretKeyRef{Name: "app-credentials", Key: key}
	}
	secret := apiKeySecret()
	secret.Data["username"], secret.Data["password"], secret.Data["sab-key"] = []byte("admin"), []byte("hunter2"), []byte("sab-api-key")
	tests := []struct {
		kind   string
		target client.Object
		want   map[string]any
		fields map[string]any
	}{
		{
			kind: "QBittorrent",
			target: &downloadsv1alpha1.QBittorrent{Name: "qbittorrent", Namespace: "media", Spec: downloadsv1alpha1.QBittorrentSpec{
				Connection: downloadsv1alpha1.QBittorrentConnection{URL: "http://qbittorrent.media.svc:8080/qbt",
					UsernameSecretRef: creds("username"), PasswordSecretRef: creds("password")},
			}},
			want: map[string]any{"implementation": "QBittorrent", "configContract": "QBittorrentSettings", "protocol": "torrent"},
			fields: map[string]any{"host": "qbittorrent.media.svc", "port": float64(8080), "useSsl": false, "urlBase": "/qbt",
				"username": "admin", "password": "hunter2"},
		},
		{
			kind: "Sabnzbd",
			target: &downloadsv1alpha1.Sabnzbd{Name: "sabnzbd", Namespace: "media", Spec: downloadsv1alpha1.SabnzbdSpec{
				Connection: commonv1alpha1.AppConnection{URL: "https://sabnzbd.example.com", APIKeySecretRef: creds("sab-key")},
			}},
			want: map[string]any{"implementation": "Sabnzbd", "configContract": "SabnzbdSettings", "protocol": "usenet"},
			fields: map[string]any{"host": "sabnzbd.example.com", "port": float64(443), "useSsl": true, "urlBase": "",
				"apiKey": "sab-api-key"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.kind, func(t *testing.T) {
			fa, url := newFakeArr(t, "v3", nil)
			dc := sonarrDownloadClient()
			dc.Spec.DownloadClient = commonv1alpha1.DownloadClient{Name: "client", Category: new("tv"),
				AppRef: commonv1alpha1.AppRef{Kind: tt.kind, Name: tt.target.GetName()}}

			got := reconcileDownloadClient(t, secret.DeepCopy(), sonarrInstanceAt(url, nil), dc, tt.target)

			require.Equal(t, metav1.ConditionTrue, statusCondition(t, got.Status.Conditions, reconciler.ConditionReady).Status, statusCondition(t, got.Status.Conditions, reconciler.ConditionReady).Message)
			sent := fa.sent(fa.path("downloadclient"))
			require.Len(t, sent, 1)
			for k, v := range tt.want {
				assert.Equal(t, v, sent[0][k], k)
			}
			fields := map[string]any{}
			for _, f := range sent[0]["fields"].([]any) {
				m := f.(map[string]any)
				if _, ok := tt.fields[m["name"].(string)]; ok {
					fields[m["name"].(string)] = m["value"]
				}
			}
			assert.Equal(t, tt.fields, fields)
		})
	}
}

func TestObjectDownloadClientWithAMissingAppRefWritesNothing(t *testing.T) {
	fa, url := newFakeArr(t, "v3", nil)
	dc := sonarrDownloadClient()
	dc.Spec.DownloadClient = commonv1alpha1.DownloadClient{Name: "qBittorrent",
		AppRef: commonv1alpha1.AppRef{Kind: "QBittorrent", Name: "qbittorrent"}}

	got := reconcileDownloadClient(t, apiKeySecret(), sonarrInstanceAt(url, nil), dc)

	assert.False(t, fa.sawPrefix("POST", "/api/"))
	cond := statusCondition(t, got.Status.Conditions, reconciler.ConditionReady)
	assert.Equal(t, reconciler.ReasonReferenceNotFound, cond.Reason)
	assert.Equal(t, `downloadClients(qBittorrent): appRef: QBittorrent "qbittorrent" not found`, cond.Message)
}

func TestObjectDownloadClientNamingAnAppTheOperatorDoesntRunWaitsForASpecChange(t *testing.T) {
	fa, url := newFakeArr(t, "v3", nil)
	dc := sonarrDownloadClient()
	dc.Spec.DownloadClient = commonv1alpha1.DownloadClient{Name: "qBittorrent",
		AppRef: commonv1alpha1.AppRef{Kind: "QBittorrent", Name: "qbittorrent"}}
	c := objectClient(t, apiKeySecret(), sonarrInstanceAt(url, nil), dc)
	r := NewObjectReconciler(SonarrDownloadClients, c, nil, events.NewFakeRecorder(50), appref.Apps{"sonarr": true, "sonarrdownloadclient": true})
	key := types.NamespacedName{Name: "tv-qbittorrent", Namespace: "media"}

	result, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: key})
	require.NoError(t, err)

	assert.GreaterOrEqual(t, result.RequeueAfter, reconciler.DefaultReconcileInterval,
		"only a spec change can fix the reference, so the pass waits for one or the interval")
	assert.False(t, fa.sawPrefix("POST", "/api/"))
	var got pvrv1alpha1.SonarrDownloadClient
	require.NoError(t, c.Get(context.Background(), key, &got))
	cond := statusCondition(t, got.Status.Conditions, reconciler.ConditionReady)
	assert.Equal(t, reconciler.ReasonInvalidConfig, cond.Reason)
	assert.Equal(t, `downloadClients(qBittorrent): appRef: QBittorrent "qbittorrent": the operator doesn't run the qbittorrent controller`, cond.Message)
}

func TestResolveDownloadClientSecrets(t *testing.T) {
	secret := &corev1.Secret{
		Name: "qbit-creds", Namespace: "default",
		Data: map[string][]byte{
			"username": []byte("admin"),
			"password": []byte("pass123"),
		},
	}
	fc := objectClient(t, secret)

	dcs := []commonv1alpha1.DownloadClient{
		{
			Name:              "qbit",
			UsernameSecretRef: commonv1alpha1.SecretKeyRef{Name: "qbit-creds", Key: "username"},
			PasswordSecretRef: commonv1alpha1.SecretKeyRef{Name: "qbit-creds", Key: "password"},
		},
		{
			Name: "no-secrets",
		},
	}

	resolved, err := resolveDownloadClientSecrets(context.Background(), fc, "default", dcs)
	require.NoError(t, err)
	assert.Equal(t, "admin", resolved["qbit"].Username)
	assert.Equal(t, "pass123", resolved["qbit"].Password)
	assert.Empty(t, resolved["no-secrets"].Username)
}

func TestResolveDownloadClientSecrets_MissingSecret(t *testing.T) {
	fc := objectClient(t)

	dcs := []commonv1alpha1.DownloadClient{
		{
			Name:              "qbit",
			UsernameSecretRef: commonv1alpha1.SecretKeyRef{Name: "nonexistent", Key: "username"},
		},
	}

	_, err := resolveDownloadClientSecrets(context.Background(), fc, "default", dcs)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "username")
}

// A pass reads the instance once, so its drift policy and its connection come
// from the same version of it.
func TestObjectReadsItsInstanceOncePerPass(t *testing.T) {
	_, url := newFakeArr(t, "v3", nil)
	base, ok := objectClient(t, apiKeySecret(), sonarrInstanceAt(url, nil), sonarrDownloadClient()).(client.WithWatch)
	require.True(t, ok)
	reads := 0
	c := interceptor.NewClient(base, interceptor.Funcs{
		Get: func(ctx context.Context, cl client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
			if _, ok := obj.(*pvrv1alpha1.Sonarr); ok {
				reads++
			}
			return cl.Get(ctx, key, obj, opts...)
		},
	})
	r := NewObjectReconciler(SonarrDownloadClients, c, nil, events.NewFakeRecorder(50), nil)

	_, err := r.Reconcile(context.Background(), ctrl.Request{Name: "tv-qbittorrent", Namespace: "media"})

	require.NoError(t, err)
	assert.Equal(t, 1, reads)
}
