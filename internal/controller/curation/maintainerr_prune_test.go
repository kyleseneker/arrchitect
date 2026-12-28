package curation

import (
	"context"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/events"

	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	curationv1alpha1 "github.com/kyleseneker/arrchitect/api/curation/v1alpha1"
	"github.com/kyleseneker/arrchitect/internal/controller/reconciler"
	"github.com/kyleseneker/arrchitect/internal/metrics"
)

func groupNames(groups []map[string]any) []any {
	names := make([]any, 0, len(groups))
	for _, g := range groups {
		names = append(names, g["name"])
	}
	return names
}

func TestMaintainerrPrunesOnlyRuleGroupsItCreated(t *testing.T) {
	app := newFakeMaintainerr()
	spec := jellyfinSpec(app.serve(t))
	stale := spec.RuleGroups[0]
	old := stale
	old.Name = "Old movies"
	spec.RuleGroups = append(spec.RuleGroups, old)
	run := newMaintainerrRun(t, spec)

	run.reconcile(t)
	managed := run.get(t).Status.GetManagedResources()
	assert.Equal(t, []string{"Stale movies", "Old movies"}, managed[ruleGroupsKind])
	assert.Equal(t, []string{"Radarr"}, managed["radarr"])

	app.groups = append(app.groups, map[string]any{"id": 50, "name": "hand-made", "collection": map[string]any{}})
	cfg := run.get(t)
	cfg.Spec.RuleGroups = cfg.Spec.RuleGroups[:1]
	cfg.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{Prune: new(true)}
	require.NoError(t, run.c.Update(context.Background(), cfg))
	run.reconcile(t)

	ready := run.condition(t, "Ready")
	require.Equal(t, conditionTrue, string(ready.Status), ready.Message)
	assert.ElementsMatch(t, []any{"Stale movies", "hand-made"}, groupNames(app.groups))
	assert.Equal(t, []string{"Stale movies"}, run.get(t).Status.GetManagedResources()[ruleGroupsKind])
}

func TestMaintainerrDeletionPolicyRemovesRuleGroupsBeforeServers(t *testing.T) {
	app := newFakeMaintainerr()
	spec := jellyfinSpec(app.serve(t))
	policy := reconciler.DeletionPolicyDelete
	spec.Reconcile = &commonv1alpha1.ReconcileConfig{DeletionPolicy: policy}
	run := newMaintainerrRun(t, spec)
	run.reconcile(t)
	app.servers["radarr"] = append(app.servers["radarr"], map[string]any{"id": 60, "serverName": "hand-made"})

	require.NoError(t, run.c.Delete(context.Background(), run.get(t)))
	run.reconcile(t)

	assert.Empty(t, app.groups)
	require.Len(t, app.servers["radarr"], 1)
	assert.Equal(t, "hand-made", app.servers["radarr"][0]["serverName"])
}

// A rule group the user made can use a server the operator created, and
// Maintainerr then won't delete the server however often it's asked.
func TestMaintainerrDeletionKeepsAServerInUse(t *testing.T) {
	app := newFakeMaintainerr()
	spec := jellyfinSpec(app.serve(t))
	spec.Sonarr = []curationv1alpha1.MaintainerrArrServer{{
		Name: "Sonarr", URL: "http://sonarr:8989", APIKeySecretRef: new(secretRef("radarr-api-key")),
	}}
	spec.Reconcile = &commonv1alpha1.ReconcileConfig{DeletionPolicy: reconciler.DeletionPolicyDelete}
	run := newMaintainerrRun(t, spec)
	run.reconcile(t)
	require.Len(t, app.servers["sonarr"], 1)
	app.groups = append(app.groups, map[string]any{
		"id": 70, "name": "hand-made", "collection": map[string]any{"sonarrSettingsId": app.servers["sonarr"][0]["id"]},
	})
	recorder := events.NewFakeRecorder(10)
	run.r.Recorder = recorder

	require.NoError(t, run.c.Delete(context.Background(), run.get(t)))
	run.reconcile(t)

	assert.Equal(t, []any{"hand-made"}, groupNames(app.groups))
	assert.Len(t, app.servers["sonarr"], 1)
	assert.Empty(t, app.servers["radarr"], "the kind after the refused one was left behind")
	err := run.c.Get(context.Background(), types.NamespacedName{Name: "maintainerr", Namespace: "media"}, &curationv1alpha1.Maintainerr{})
	assert.True(t, apierrors.IsNotFound(err), "the resource is still there: %v", err)
	close(recorder.Events)
	var recorded []string
	for event := range recorder.Events {
		recorded = append(recorded, event)
	}
	assert.Contains(t, strings.Join(recorded, "\n"),
		"sonarr(Sonarr): Maintainerr refused to delete it: Cannot delete setting with associated collections")
}

func TestMaintainerrObserveReportsWhatPruneWouldDelete(t *testing.T) {
	app := newFakeMaintainerr()
	spec := jellyfinSpec(app.serve(t))
	run := newMaintainerrRun(t, spec)
	run.reconcile(t)
	app.groups = append(app.groups, map[string]any{"id": 51, "name": "Observed old", "collection": map[string]any{}})

	cfg := run.get(t)
	managed := cfg.Status.GetManagedResources()
	managed[ruleGroupsKind] = append(managed[ruleGroupsKind], "Observed old")
	cfg.Status.SetManagedResources(managed)
	require.NoError(t, run.c.Status().Update(context.Background(), cfg))
	observe := "Observe"
	cfg.Spec.Reconcile = &commonv1alpha1.ReconcileConfig{Prune: new(true), DriftPolicy: observe}
	require.NoError(t, run.c.Update(context.Background(), cfg))
	observed := metrics.DriftObservedTotal.WithLabelValues(maintainerrApp, ruleGroupsKind, "Observed old")
	before := testutil.ToFloat64(observed)

	run.reconcile(t)

	assert.Contains(t, groupNames(app.groups), "Observed old", "observe mode deleted a rule group")
	assert.Equal(t, before+1, testutil.ToFloat64(observed))
	assert.Equal(t, "DriftDetected", run.condition(t, "Drifted").Reason)
}
