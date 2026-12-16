package engine

import (
	"errors"
	"strconv"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kyleseneker/arrchitect/internal/metrics"
)

func TestSyncReportsCreateWithoutWritingInObserve(t *testing.T) {
	var mutations []Mutation
	w := Writes{Observe: true, OnMutation: func(m Mutation) { mutations = append(mutations, m) }}
	desired := map[string]any{"name": "example"}
	require.NoError(t, w.Sync("resources", "example", nil, desired, func(map[string]any) error {
		return errors.New("observe must not write")
	}))
	plan, _ := w.Differences()
	require.Len(t, plan, 1)
	assert.Equal(t, Create, plan[0].Operation)
	assert.Empty(t, mutations)

	w.Observe = false
	require.Error(t, w.Sync("resources", "example", nil, desired, func(map[string]any) error {
		return errors.New("write failed")
	}))
	assert.Empty(t, mutations)
	require.NoError(t, w.Sync("resources", "example", nil, desired, func(map[string]any) error { return nil }))
	require.Len(t, mutations, 1)
	assert.Equal(t, Create, mutations[0].Operation)
}

func TestApplyPatchComparesOnlyDeclaredNestedFieldsAndJSONValues(t *testing.T) {
	current := map[string]any{
		"enabled": false, "types": []any{16.0}, "aboutScale": 3.0,
		"options": map[string]any{"discord": map[string]any{"botUsername": "old", "botAvatarUrl": "https://example.com/avatar"}},
	}
	patch := map[string]any{
		"enabled": true, "types": []int{16}, "aboutScale": 3,
		"options": map[string]any{"discord": map[string]any{"botUsername": "new"}},
	}
	w := Writes{Observe: true}
	require.NoError(t, w.ApplyPatch("notifications", "discord", current, patch, func() error {
		return errors.New("observe must not write")
	}))
	plan, _ := w.Differences()
	require.Len(t, plan, 2)
	assert.Equal(t, "enabled", plan[0].Path)
	assert.Equal(t, "options.discord.botUsername", plan[1].Path)
	w.Observe = false
	var got Mutation
	w.OnMutation = func(m Mutation) { got = m }
	require.NoError(t, w.ApplyPatch("notifications", "discord", current, patch, func() error { return nil }))
	assert.Equal(t, []string{"enabled", "options.discord.botUsername"}, got.ChangedPaths)
	assert.False(t, got.DetailsOmitted)
}

func TestWritesApplyEnforceWritesAndCountsTheCorrection(t *testing.T) {
	corrected := metrics.DriftCorrectedTotal.WithLabelValues("writes-enforce", "settings", "main")
	before := testutil.ToFloat64(corrected)

	w := &Writes{App: "writes-enforce"}
	wrote := false
	require.NoError(t, w.Apply("settings", "main", func() error { wrote = true; return nil }))

	assert.True(t, wrote, "enforce mode must send the write")
	assert.Equal(t, before+1, testutil.ToFloat64(corrected), "drift_corrected_total")
	assert.Empty(t, w.Drift(), "enforce mode records no drift")
}

func TestWritesApplyEnforceReturnsTheWriteError(t *testing.T) {
	w := &Writes{}
	err := w.Apply("settings", "main", func() error { return errors.New("rejected") })
	require.EqualError(t, err, "rejected")
}

func TestWritesApplyObserveRecordsInsteadOfWriting(t *testing.T) {
	observed := metrics.DriftObservedTotal.WithLabelValues("writes-observe", "settings", "main")
	corrected := metrics.DriftCorrectedTotal.WithLabelValues("writes-observe", "settings", "main")
	beforeObserved, beforeCorrected := testutil.ToFloat64(observed), testutil.ToFloat64(corrected)

	w := &Writes{App: "writes-observe", Observe: true}
	require.NoError(t, w.Apply("settings", "main", func() error {
		require.Fail(t, "observe mode must not write")
		return nil
	}))

	assert.Equal(t, []string{"settings(main)"}, w.Drift())
	assert.Equal(t, beforeObserved+1, testutil.ToFloat64(observed), "drift_observed_total")
	assert.Equal(t, beforeCorrected, testutil.ToFloat64(corrected), "drift_corrected_total moved in observe mode")
}

func TestWritesRecordDrift(t *testing.T) {
	observed := metrics.DriftObservedTotal.WithLabelValues("writes-record", "action", "a")
	before := testutil.ToFloat64(observed)

	w := &Writes{App: "writes-record", Observe: true}
	w.RecordDrift("action", "a")
	w.RecordDrift("action", "b")

	assert.Equal(t, []string{"action(a)", "action(b)"}, w.Drift())
	assert.Equal(t, before+1, testutil.ToFloat64(observed), "drift_observed_total for action/a")
}

func TestWritesPruneObserveRecordsWhatItWouldDelete(t *testing.T) {
	owned := NewOwnership("writes-prune", map[string][]string{"feeds": {"old", "kept"}})
	w := &Writes{App: "writes-prune", Observe: true}

	require.NoError(t, w.Prune(owned, "feeds", []string{"kept"}, []string{"old", "kept", "hand-made"}, func(string) error {
		require.Fail(t, "observe mode must not delete")
		return nil
	}))

	assert.Equal(t, []string{"feeds(old)"}, w.Drift())
	assert.Equal(t, map[string][]string{"feeds": {"old", "kept"}}, owned.Managed(), "observe mode changed ownership")
}

func TestWritesPruneEnforceDeletes(t *testing.T) {
	owned := NewOwnership("writes-prune", map[string][]string{"feeds": {"old"}})
	var removed []string
	require.NoError(t, (&Writes{}).Prune(owned, "feeds", []string{"kept"}, []string{"old", "kept"}, func(name string) error {
		removed = append(removed, name)
		return nil
	}))
	assert.Equal(t, []string{"old"}, removed)
}

func TestWritesPruneOwnedObserveRecordsWhatItWouldDelete(t *testing.T) {
	owned := NewOwnership("writes-cleanup", map[string][]string{"profiles": {"3", "4"}})
	w := &Writes{App: "writes-cleanup", Observe: true}
	labels := map[string]string{"3": "anime", "4": "kids", "5": "hand-made"}

	require.NoError(t, w.PruneOwned(owned, "profiles", []string{"3", "5"}, func(id string) string { return labels[id] }, func(string) error {
		require.Fail(t, "observe mode must not delete")
		return nil
	}))
	assert.Equal(t, []string{"profiles(anime)"}, w.Drift())
	assert.Equal(t, map[string][]string{"profiles": {"3", "4"}}, owned.Managed(), "observe mode changed ownership")
}

func TestWritesPruneOwnedObserveReportsEveryCandidate(t *testing.T) {
	ids := make([]string, 0, 30)
	for i := range 30 {
		ids = append(ids, strconv.Itoa(i))
	}
	owned := NewOwnership("writes-cleanup", map[string][]string{"profiles": ids})
	w := &Writes{App: "writes-cleanup", Observe: true}

	require.NoError(t, w.PruneOwned(owned, "profiles", ids, func(id string) string { return id }, func(string) error {
		require.Fail(t, "observe mode must not delete")
		return nil
	}))
	assert.Len(t, w.Drift(), 30)
}

func TestWritesSyncWritesOnlyWhatDiffers(t *testing.T) {
	w := &Writes{App: "writes-sync"}
	var wrote []string
	write := func(name string) func(map[string]any) error {
		return func(map[string]any) error { wrote = append(wrote, name); return nil }
	}

	require.NoError(t, w.Sync("settings", "same", map[string]any{"a": 1.0, "b": "x"}, map[string]any{"a": 1}, write("same")))
	require.NoError(t, w.Sync("settings", "changed", map[string]any{"a": 1.0}, map[string]any{"a": 2}, write("changed")))
	require.NoError(t, w.Sync("settings", "missing", nil, map[string]any{}, write("missing")))

	assert.Equal(t, []string{"changed", "missing"}, wrote)
}

func TestWritesSyncObserveRecordsTheDifference(t *testing.T) {
	w := &Writes{App: "writes-sync-observe", Observe: true}
	require.NoError(t, w.Sync("settings", "main", map[string]any{"a": 1.0}, map[string]any{"a": 2}, func(map[string]any) error {
		require.Fail(t, "observe mode must not write")
		return nil
	}))
	assert.Equal(t, []string{"settings(main)"}, w.Drift())
}
