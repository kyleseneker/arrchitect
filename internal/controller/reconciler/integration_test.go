package reconciler

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/go-logr/logr/funcr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/log"

	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	pvrv1alpha1 "github.com/kyleseneker/arrchitect/api/pvr/v1alpha1"
	"github.com/kyleseneker/arrchitect/internal/engine"
	"github.com/kyleseneker/arrchitect/internal/failure"
	"github.com/kyleseneker/arrchitect/internal/httpapi"
	"github.com/kyleseneker/arrchitect/internal/secrets"
)

// testConn is a connection that is only its address.
type testConn string

func (c testConn) BaseURL() string { return string(c) }

// sonarrURL is the address sonarrs connects to.
const sonarrURL = "http://sonarr.media:8989"

// sonarrs is an Integration over Sonarrs that connects to sonarrURL and syncs
// nothing, for a test to change.
func sonarrs() Integration[*pvrv1alpha1.Sonarr, testConn] {
	return Integration[*pvrv1alpha1.Sonarr, testConn]{
		App:     "sonarr",
		New:     func() *pvrv1alpha1.Sonarr { return &pvrv1alpha1.Sonarr{} },
		NewList: func() client.ObjectList { return &pvrv1alpha1.SonarrList{} },
		Connect: func(context.Context, *pvrv1alpha1.Sonarr) (testConn, error) { return sonarrURL, nil },
		Sync:    func(context.Context, testConn, *pvrv1alpha1.Sonarr, *engine.Pass) []error { return nil },
	}
}

// stored puts obj in a fake API server that serves its status.
func stored(t *testing.T, obj *pvrv1alpha1.Sonarr, funcs ...interceptor.Funcs) client.Client {
	t.Helper()
	s := runtime.NewScheme()
	require.NoError(t, pvrv1alpha1.AddToScheme(s))
	b := fake.NewClientBuilder().WithScheme(s).WithObjects(obj).WithStatusSubresource(obj)
	for _, f := range funcs {
		b = b.WithInterceptorFuncs(f)
	}
	t.Cleanup(func() { forgetOwnership(obj) })
	return b.Build()
}

func reconcileSonarr(t *testing.T, in Integration[*pvrv1alpha1.Sonarr, testConn], c client.Client) (ctrl.Result, error) {
	t.Helper()
	return in.Reconcile(context.Background(), c, nil, nil, ctrl.Request{Namespace: "media", Name: "sonarr"})
}

func readSonarr(t *testing.T, c client.Client) *pvrv1alpha1.Sonarr {
	t.Helper()
	got := &pvrv1alpha1.Sonarr{}
	require.NoError(t, c.Get(context.Background(), client.ObjectKey{Namespace: "media", Name: "sonarr"}, got))
	return got
}

// assertInterval checks the next pass waits for the resource's interval, with
// its jitter.
func assertInterval(t *testing.T, result ctrl.Result) {
	t.Helper()
	assert.GreaterOrEqual(t, result.RequeueAfter, DefaultReconcileInterval)
	assert.LessOrEqual(t, result.RequeueAfter, DefaultReconcileInterval+time.Duration(float64(DefaultReconcileInterval)*jitter))
}

func TestCleanupReportsAcceptedDeleteButNotAnAlreadyAbsentItem(t *testing.T) {
	obj := &pvrv1alpha1.Sonarr{Name: "sonarr", Namespace: "media"}
	obj.Status.SetManagedResources(map[string][]string{"indexers": {"absent", "present"}})
	in := sonarrs()
	in.Cleanup = func(ctx context.Context, _ testConn, owned *engine.Ownership) error {
		return owned.CleanupKinds(ctx, []engine.Kind{{
			Name: "indexers",
			List: func(context.Context) ([]map[string]any, error) {
				return []map[string]any{{"id": 1.0, "name": "absent"}, {"id": 2.0, "name": "present"}}, nil
			},
			Remove: func(_ context.Context, id int) error {
				if id == 1 {
					return &httpapi.APIError{StatusCode: http.StatusNotFound}
				}
				return nil
			},
		}})
	}
	recorder := events.NewFakeRecorder(5)
	require.NoError(t, in.lifecycle(recorder, obj, settings{}).remove(t.Context()))
	close(recorder.Events)
	var recorded []string
	for note := range recorder.Events {
		recorded = append(recorded, note)
	}
	assert.Equal(t, []string{
		"Normal AppConfigurationChanged App accepted configuration writes for generation 0: Delete indexers(present)",
		"Warning ResourcePruned Removed items from ownership: indexers(absent) (already absent), indexers(present)",
	}, recorded)
}

func TestObservePlanAndEnforceMutationEvent(t *testing.T) {
	obj := &pvrv1alpha1.Sonarr{Name: "sonarr", Namespace: "media", Generation: 2}
	obj.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{DriftPolicy: "observe"}
	c := stored(t, obj)
	in := sonarrs()
	var writes int
	in.Sync = func(_ context.Context, _ testConn, _ *pvrv1alpha1.Sonarr, pass *engine.Pass) []error {
		change := engine.Describe("downloadClients", "Transmission", engine.Update,
			map[string]any{"category": "music", "password": "prior-private"}, map[string]any{"category": "Music", "password": "next-private"}, false)
		if err := pass.ApplyChange(change, func() error { writes++; return nil }); err != nil {
			return []error{err}
		}
		if err := pass.ApplyChange(engine.Change{Kind: "tags", Name: "music", Operation: engine.Create}, func() error {
			writes++
			return nil
		}); err != nil {
			return []error{err}
		}
		return nil
	}
	recorder := events.NewFakeRecorder(20)
	var logs []string
	logger := funcr.New(func(_, line string) { logs = append(logs, line) }, funcr.Options{})
	run := func() []string {
		t.Helper()
		ctx := log.IntoContext(t.Context(), logger)
		_, err := in.Reconcile(ctx, c, nil, recorder, ctrl.Request{Namespace: "media", Name: "sonarr"})
		require.NoError(t, err)
		var recorded []string
		for len(recorder.Events) > 0 {
			recorded = append(recorded, <-recorder.Events)
		}
		return recorded
	}
	for _, recorded := range run() {
		assert.NotContains(t, recorded, "AppConfigurationChanged")
	}
	assert.Zero(t, writes)
	got := readSonarr(t, c)
	require.Len(t, got.Status.Differences, 3)
	assert.Equal(t, `"Music"`, got.Status.Differences[0].Desired)
	assert.Equal(t, new(true), got.Status.Differences[1].Sensitive)
	assert.Empty(t, got.Status.Differences[1].Desired)
	got.Spec.Reconcile.DriftPolicy = "enforce"
	require.NoError(t, c.Update(t.Context(), got))
	var mutationEvents []string
	for _, recorded := range run() {
		if strings.Contains(recorded, "AppConfigurationChanged") {
			mutationEvents = append(mutationEvents, recorded)
		}
	}
	assert.Equal(t, []string{"Normal AppConfigurationChanged App accepted configuration writes for generation 2: " +
		"Update downloadClients(Transmission); Create tags(music)"}, mutationEvents)
	logged := strings.Join(logs, "\n")
	assert.Contains(t, logged, `"type"="downloadClients" "name"="Transmission"`)
	assert.Contains(t, logged, `"type"="tags" "name"="music"`)
	assert.NotContains(t, logged, "prior-private")
	assert.NotContains(t, logged, "next-private")
	assert.Equal(t, 2, writes)
	assert.Empty(t, readSonarr(t, c).Status.Differences)
}

// A failure to connect sets the reason the table gives it. One that backs off
// is returned to the rate limiter, and the rest wait for the interval or for
// a watch event.
func TestConnectFailuresFollowTheTable(t *testing.T) {
	for _, tc := range []struct {
		err     error
		reason  string
		stalled bool
		backoff bool
	}{
		{failure.Unreachable.Errorf("connection refused"), ReasonAppUnreachable, false, true},
		{failure.Transient.Errorf("reading secret: timeout"), ReasonSyncFailed, false, true},
		{failure.Unauthorized.Errorf("401"), ReasonUnauthorized, true, false},
		{failure.SecretNotFound.Errorf("secret %q not found", "keys"), ReasonSecretNotFound, false, false},
		{failure.InvalidConfig.Errorf("bad URL"), ReasonInvalidConfig, true, false},
		{errors.New("unexpected answer"), ReasonSyncFailed, false, false},
	} {
		t.Run(tc.reason+"/"+tc.err.Error(), func(t *testing.T) {
			c := stored(t, &pvrv1alpha1.Sonarr{Name: "sonarr", Namespace: "media"})
			in := sonarrs()
			in.Connect = func(context.Context, *pvrv1alpha1.Sonarr) (testConn, error) { return "", tc.err }

			result, err := reconcileSonarr(t, in, c)

			if tc.backoff {
				require.ErrorIs(t, err, tc.err)
				assert.Zero(t, result)
			} else {
				require.NoError(t, err)
				assertInterval(t, result)
			}
			got := readSonarr(t, c)
			ready := meta.FindStatusCondition(got.Status.Conditions, ConditionReady)
			require.NotNil(t, ready)
			assert.Equal(t, tc.reason, ready.Reason)
			assert.Equal(t, tc.err.Error(), ready.Message)
			assert.Equal(t, tc.stalled, meta.IsStatusConditionTrue(got.Status.Conditions, ConditionStalled))
		})
	}
}

// A Secret that a section of the spec names but that doesn't exist yet fails
// only that section, and the pass waits for the interval or for the Secret to
// appear, which the watch catches. It doesn't run the whole pass again sooner.
// The app going away mid-pass backs off.
func TestSyncFailuresKeepTheirReason(t *testing.T) {
	for _, tc := range []struct {
		name    string
		problem error
		reason  string
		backoff bool
	}{
		{"missing Secret", failure.SecretNotFound.Errorf("settings: secret %q not found", "discord"), ReasonSecretNotFound, false},
		{"refused write", errors.New("flow(a): API request failed with status 400"), ReasonSyncFailed, false},
		{"app went away", failure.Unreachable.Errorf("flow(a): connection reset"), ReasonAppUnreachable, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := stored(t, &pvrv1alpha1.Sonarr{Name: "sonarr", Namespace: "media"})
			in := sonarrs()
			in.Sync = func(context.Context, testConn, *pvrv1alpha1.Sonarr, *engine.Pass) []error { return []error{tc.problem} }

			result, err := reconcileSonarr(t, in, c)

			if tc.backoff {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assertInterval(t, result)
			}
			ready := meta.FindStatusCondition(readSonarr(t, c).Status.Conditions, ConditionReady)
			require.NotNil(t, ready)
			assert.Equal(t, tc.reason, ready.Reason)
			assert.Equal(t, tc.problem.Error(), ready.Message)
		})
	}
}

// A spec that asks for prune where the integration has none is refused before
// connecting, as a spec problem.
func TestARefusedLifecycleSettingIsReported(t *testing.T) {
	obj := &pvrv1alpha1.Sonarr{Name: "sonarr", Namespace: "media"}
	obj.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{Prune: new(true)}
	c := stored(t, obj)
	in := sonarrs()
	in.Connect = func(context.Context, *pvrv1alpha1.Sonarr) (testConn, error) {
		require.Fail(t, "a refused spec connected")
		return "", nil
	}

	result, err := reconcileSonarr(t, in, c)

	require.NoError(t, err)
	assertInterval(t, result)
	got := readSonarr(t, c)
	ready := meta.FindStatusCondition(got.Status.Conditions, ConditionReady)
	require.NotNil(t, ready)
	assert.Equal(t, ReasonInvalidConfig, ready.Reason)
	assert.Equal(t, "prune is not supported by this integration; remove spec.reconcile.prune", ready.Message)
	assert.True(t, meta.IsStatusConditionTrue(got.Status.Conditions, ConditionStalled))
}

// A status write that fails is returned to back off, and what the pass created
// stays owned, so the next pass can still prune or clean it up.
func TestAFailedStatusWriteKeepsWhatThePassCreated(t *testing.T) {
	failWrite := true
	c := stored(t, &pvrv1alpha1.Sonarr{Name: "sonarr", Namespace: "media", UID: "uid-1"}, interceptor.Funcs{
		SubResourcePatch: func(ctx context.Context, c client.Client, sub string, obj client.Object, patch client.Patch, opts ...client.SubResourcePatchOption) error {
			if failWrite {
				failWrite = false
				return apierrors.NewServiceUnavailable("etcd is down")
			}
			return c.SubResource(sub).Patch(ctx, obj, patch, opts...)
		},
	})
	in := sonarrs()
	in.Sync = func(_ context.Context, _ testConn, _ *pvrv1alpha1.Sonarr, pass *engine.Pass) []error {
		pass.Owned.Created("tags", "created")
		return nil
	}

	_, err := reconcileSonarr(t, in, c)
	require.Error(t, err, "a failed status write backs off")
	assert.Empty(t, readSonarr(t, c).Status.GetManagedResources())

	var ownedBefore map[string][]string
	in.Sync = func(_ context.Context, _ testConn, _ *pvrv1alpha1.Sonarr, pass *engine.Pass) []error {
		ownedBefore = cloneManaged(pass.Owned.Managed())
		return nil
	}
	_, err = reconcileSonarr(t, in, c)
	require.NoError(t, err)
	assert.Equal(t, map[string][]string{"tags": {"created"}}, ownedBefore, "the next pass didn't own what the last one created")
	assert.Equal(t, map[string][]string{"tags": {"created"}}, readSonarr(t, c).Status.GetManagedResources(), "the ownership was never recorded")
}

// An object governed by another resource takes that resource's drift policy
// and interval, always prunes, and keeps no finalizer while it observes.
func TestAGovernorDecidesThePolicyAndInterval(t *testing.T) {
	obj := &pvrv1alpha1.Sonarr{Name: "sonarr", Namespace: "media", Finalizers: []string{Finalizer}}
	obj.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{DeletionPolicy: DeletionPolicyDelete}
	c := stored(t, obj)
	in := sonarrs()
	in.Governor = func(context.Context, *pvrv1alpha1.Sonarr) (*commonv1alpha1.ReconcileConfig, error) {
		return &commonv1alpha1.ReconcileConfig{DriftPolicy: driftPolicyObserve, IntervalSeconds: 60}, nil
	}
	in.Cleanup = func(context.Context, testConn, *engine.Ownership) error { return nil }
	var observe, prune bool
	in.Sync = func(_ context.Context, _ testConn, _ *pvrv1alpha1.Sonarr, pass *engine.Pass) []error {
		observe, prune = pass.Observe, pass.PruneEnabled
		return nil
	}

	result, err := reconcileSonarr(t, in, c)

	require.NoError(t, err)
	assert.True(t, observe, "the governor's drift policy didn't apply")
	assert.True(t, prune, "a governed pass always prunes")
	assert.GreaterOrEqual(t, result.RequeueAfter, time.Minute)
	assert.LessOrEqual(t, result.RequeueAfter, time.Minute+6*time.Second)
	assert.False(t, controllerutil.ContainsFinalizer(readSonarr(t, c), Finalizer), "the governor's observe mode left the finalizer in place")
}

func TestCleanupSkipsCheck(t *testing.T) {
	obj, c := deletingSonarr(t)
	cleaned := false
	in := sonarrs()
	in.Check = func(context.Context, testConn, *pvrv1alpha1.Sonarr) error {
		return failure.InvalidConfig.Wrap(errors.New("the spec's whitelist would lock the operator out"))
	}
	in.Cleanup = func(_ context.Context, conn testConn, owned *engine.Ownership) error {
		cleaned = conn == sonarrURL && owned.Owns("indexers")
		return nil
	}

	_, err := in.Reconcile(context.Background(), c, nil, nil, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(obj)})

	require.NoError(t, err)
	assert.True(t, cleaned, "a spec problem Check finds must not block deleting what the operator created")
}

// A cleanup that fails backs off, and the finalizer holds the resource.
func TestAFailedCleanupBacksOff(t *testing.T) {
	obj, c := deletingSonarr(t)
	in := sonarrs()
	in.Cleanup = func(context.Context, testConn, *engine.Ownership) error {
		return failure.Unreachable.Errorf("connection refused")
	}

	_, err := in.Reconcile(context.Background(), c, nil, nil, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(obj)})

	require.Error(t, err)
	assert.True(t, controllerutil.ContainsFinalizer(readSonarr(t, c), Finalizer))
}

func TestDeletionWithNothingDeletableNeedsNoConnection(t *testing.T) {
	obj, c := deletingSonarr(t)
	in := sonarrs()
	in.Connect = func(context.Context, *pvrv1alpha1.Sonarr) (testConn, error) {
		return "", errors.New("the API key Secret is already gone")
	}
	in.Cleanup = func(context.Context, testConn, *engine.Ownership) error { return nil }
	in.Deletable = func(*engine.Ownership) bool { return false }

	_, err := in.Reconcile(context.Background(), c, nil, nil, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(obj)})

	require.NoError(t, err)
	err = c.Get(context.Background(), client.ObjectKeyFromObject(obj), &pvrv1alpha1.Sonarr{})
	assert.True(t, apierrors.IsNotFound(err), "the finalizer is released without reading credentials, so the resource is gone")
}

// deletingSonarr is a Sonarr with deletionPolicy Delete, deleted a minute ago
// and still holding the operator's finalizer, in a fake API server.
// A pass records the address it reached beside what it created there.
func TestAPassRecordsTheAddressItReached(t *testing.T) {
	c := stored(t, &pvrv1alpha1.Sonarr{Name: "sonarr", Namespace: "media"})

	_, err := reconcileSonarr(t, sonarrs(), c)

	require.NoError(t, err)
	assert.Equal(t, sonarrURL, readSonarr(t, c).Status.AppURL)
}

// Ownership recorded before 0.11 has no address, and belongs to the app the
// resource reaches.
func TestOwnershipWithNoAddressIsTheApps(t *testing.T) {
	obj := &pvrv1alpha1.Sonarr{Name: "sonarr", Namespace: "media"}
	obj.Status.SetManagedResources(map[string][]string{"indexers": {"created"}})
	c := stored(t, obj)
	in := sonarrs()
	in.Sync = func(_ context.Context, _ testConn, _ *pvrv1alpha1.Sonarr, pass *engine.Pass) []error {
		assert.True(t, pass.Owned.Owns("indexers"), "the upgrade dropped what the resource created")
		return nil
	}

	_, err := reconcileSonarr(t, in, c)

	require.NoError(t, err)
	got := readSonarr(t, c)
	assert.Equal(t, map[string][]string{"indexers": {"created"}}, got.Status.GetManagedResources())
	assert.Equal(t, sonarrURL, got.Status.AppURL)
}

// A resource pointed at another app starts there with nothing owned, so prune
// never deletes that app's items of the same names, and deletes nothing in
// the app it left. The secrets it wrote went to the old app, so an item of the
// same name in the new one gets its credentials written.
func TestAPassAtANewAddressStartsWithNothingOwned(t *testing.T) {
	obj := &pvrv1alpha1.Sonarr{Name: "sonarr", Namespace: "media", UID: "moved"}
	obj.Status.SetManagedResources(map[string][]string{"indexers": {"created"}})
	obj.Status.AppURL = "http://sonarr-old.media:8989"
	c := stored(t, obj)
	secrets.RecordSecrets(ownerKey(obj), "downloadClients/qbit", "digest")
	recorder := events.NewFakeRecorder(5)
	in := sonarrs()
	in.Sync = func(_ context.Context, _ testConn, _ *pvrv1alpha1.Sonarr, pass *engine.Pass) []error {
		assert.False(t, pass.Owned.Owns("indexers"), "the pass took ownership recorded at another app")
		assert.True(t, secrets.SecretsDiffer(pass.Owner, "downloadClients/qbit", "digest", false),
			"the pass took the digest of a secret written to another app")
		return nil
	}

	_, err := in.Reconcile(context.Background(), c, nil, recorder, ctrl.Request{Namespace: "media", Name: "sonarr"})

	require.NoError(t, err)
	got := readSonarr(t, c)
	assert.Empty(t, got.Status.GetManagedResources())
	assert.Equal(t, sonarrURL, got.Status.AppURL)
	assert.Equal(t, "Warning OwnershipReset The resource reaches a different address than http://sonarr-old.media:8989, "+
		"so it no longer owns what it created there (1 item). Nothing was deleted.", <-recorder.Events)
}

// A resource deleted after it was pointed at another app removes nothing:
// what it created is in the app it left.
func TestDeletionAtANewAddressRemovesNothing(t *testing.T) {
	obj, _ := deletingSonarr(t)
	obj.Status.AppURL = "http://sonarr-old.media:8989"
	c := stored(t, obj)
	recorder := events.NewFakeRecorder(5)
	in := sonarrs()
	in.Cleanup = func(context.Context, testConn, *engine.Ownership) error {
		require.Fail(t, "cleanup ran against an app the resource didn't create its items in")
		return nil
	}

	_, err := in.Reconcile(context.Background(), c, nil, recorder, ctrl.Request{Namespace: "media", Name: "sonarr"})

	require.NoError(t, err)
	err = c.Get(context.Background(), client.ObjectKeyFromObject(obj), &pvrv1alpha1.Sonarr{})
	assert.True(t, apierrors.IsNotFound(err), "the finalizer held the resource")
	assert.Equal(t, "Warning OwnershipReset Removed nothing, because what the resource created (1 item) is at "+
		"http://sonarr-old.media:8989, not at the address it reaches now.", <-recorder.Events)
}

// A cache that hasn't seen the last status write still holds the ownership
// before it. A pass reads past the cache, so what the last pass created stays
// owned.
func TestAPassReadsTheResourcePastTheCache(t *testing.T) {
	cached := stored(t, &pvrv1alpha1.Sonarr{Name: "sonarr", Namespace: "media", UID: "uid"})
	current := &pvrv1alpha1.Sonarr{Name: "sonarr", Namespace: "media", UID: "uid"}
	current.Status.SetManagedResources(map[string][]string{"indexers": {"created"}})
	current.Status.AppURL = sonarrURL
	reader := stored(t, current)
	in := sonarrs()
	in.Sync = func(_ context.Context, _ testConn, _ *pvrv1alpha1.Sonarr, pass *engine.Pass) []error {
		assert.True(t, pass.Owned.Owns("indexers"), "the pass started from the cache's older ownership")
		return nil
	}

	_, err := in.Reconcile(context.Background(), cached, reader, nil, ctrl.Request{Namespace: "media", Name: "sonarr"})

	require.NoError(t, err)
	assert.Equal(t, map[string][]string{"indexers": {"created"}}, readSonarr(t, cached).Status.GetManagedResources())
}

func deletingSonarr(t *testing.T) (*pvrv1alpha1.Sonarr, client.Client) {
	t.Helper()
	deleted := metav1.NewTime(time.Now().Add(-time.Minute))
	obj := &pvrv1alpha1.Sonarr{Name: "sonarr", Namespace: "media", Finalizers: []string{Finalizer}, DeletionTimestamp: &deleted}
	obj.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{DeletionPolicy: DeletionPolicyDelete}
	obj.Status.SetManagedResources(map[string][]string{"indexers": {"created"}})
	return obj, stored(t, obj)
}

func TestConfigChanged(t *testing.T) {
	old := &pvrv1alpha1.Sonarr{Name: "sonarr", Namespace: "media", Generation: 1, Finalizers: []string{Finalizer}}
	cases := []struct {
		name   string
		change func(*pvrv1alpha1.Sonarr)
		want   bool
	}{
		{"status", func(c *pvrv1alpha1.Sonarr) { now := metav1.Now(); c.Status.LastSyncTime = &now }, false},
		{"resource version", func(c *pvrv1alpha1.Sonarr) { c.ResourceVersion = "2" }, false},
		{"spec", func(c *pvrv1alpha1.Sonarr) { c.Generation++ }, true},
		{"deletion", func(c *pvrv1alpha1.Sonarr) { now := metav1.Now(); c.DeletionTimestamp = &now }, true},
		{"finalizers", func(c *pvrv1alpha1.Sonarr) { c.Finalizers = nil }, true},
		{"annotation", func(c *pvrv1alpha1.Sonarr) { c.Annotations = map[string]string{"reconcile": "now"} }, true},
	}
	p := configChanged()
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			next := old.DeepCopy()
			tt.change(next)
			assert.Equal(t, tt.want, p.Update(event.UpdateEvent{ObjectOld: old, ObjectNew: next}))
		})
	}
	assert.False(t, p.Update(event.UpdateEvent{ObjectOld: old}))
	assert.False(t, p.Update(event.UpdateEvent{ObjectNew: old}))
	assert.True(t, p.Create(event.CreateEvent{Object: old}))
	assert.True(t, p.Delete(event.DeleteEvent{Object: old}))
	assert.True(t, p.Generic(event.GenericEvent{Object: old}))
}
