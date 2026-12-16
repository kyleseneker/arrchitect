package engine

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kyleseneker/arrchitect/internal/httpapi"
)

// fakeKind lists items and records what is listed and deleted.
type fakeKind struct {
	items   []map[string]any
	listed  int
	removed []int
}

func (f *fakeKind) kind(name string) Kind {
	return Kind{
		Name: name,
		List: func(context.Context) ([]map[string]any, error) { f.listed++; return f.items, nil },
		Remove: func(_ context.Context, id int) error {
			f.removed = append(f.removed, id)
			return nil
		},
	}
}

func TestPruneKindsDeletesOnlyOwnedUndeclaredItems(t *testing.T) {
	feeds := &fakeKind{items: []map[string]any{
		{"id": float64(1), "name": "old"}, {"id": float64(2), "name": "kept"}, {"id": float64(3), "name": "hand-made"},
	}}
	pass := NewPass("kinds", "", SyncPolicy{Prune: true}, map[string][]string{"feeds": {"old", "kept"}})

	problems := pass.PruneKinds(context.Background(), []Kind{feeds.kind("feeds")}, map[string][]string{"feeds": {"kept"}}, nil)

	assert.Empty(t, problems)
	assert.Equal(t, []int{1}, feeds.removed)
}

func TestPruneKindsNeverListsWhatItCantPrune(t *testing.T) {
	unowned, failed, undeclared := &fakeKind{}, &fakeKind{}, &fakeKind{}
	pass := NewPass("kinds", "", SyncPolicy{Prune: true}, map[string][]string{"failed": {"a"}, "undeclared": {"a"}})

	problems := pass.PruneKinds(context.Background(),
		[]Kind{unowned.kind("unowned"), failed.kind("failed"), undeclared.kind("undeclared")},
		map[string][]string{"unowned": {"x"}, "failed": {"x"}}, map[string]bool{"failed": true})

	assert.Empty(t, problems)
	assert.Zero(t, unowned.listed, "a kind the operator owns nothing of may be out of a scoped key's reach")
	assert.Zero(t, failed.listed, "a kind a write failed for waits for a later pass")
	assert.Zero(t, undeclared.listed, "leaving a list out of a resource never empties it")
}

func TestCleanupKindsDeletesOwnedItemsInOrder(t *testing.T) {
	var log []string
	record := func(f *fakeKind, name string) Kind {
		k := f.kind(name)
		k.Remove = func(_ context.Context, id int) error {
			log = append(log, fmt.Sprintf("%s/%d", name, id))
			return nil
		}
		return k
	}
	lists := &fakeKind{items: []map[string]any{{"id": float64(5), "title": "mine"}, {"id": float64(6), "title": "theirs"}}}
	filters := &fakeKind{items: []map[string]any{{"id": float64(8), "name": "tv"}}}
	clients := &fakeKind{items: []map[string]any{{"id": float64(7), "name": "qbit"}}}
	owned := NewOwnership("kinds", map[string][]string{"lists": {"mine"}, "filters": {"tv"}})
	listKind := record(lists, "lists")
	listKind.NameField = "title"

	require.NoError(t, owned.CleanupKinds(context.Background(),
		[]Kind{listKind, record(filters, "filters"), record(clients, "downloadClients")}))

	assert.Equal(t, []string{"lists/5", "filters/8"}, log, "each kind goes before the kinds after it, which it may refer to")
	assert.Zero(t, clients.listed)
}

func TestCleanupKindsStopsAtAFailureARetryMayFix(t *testing.T) {
	filters := &fakeKind{items: []map[string]any{{"id": float64(8), "name": "tv"}}}
	clients := &fakeKind{items: []map[string]any{{"id": float64(7), "name": "qbit"}}}
	filterKind := filters.kind("filters")
	filterKind.Remove = func(context.Context, int) error { return &httpapi.APIError{StatusCode: http.StatusBadGateway} }
	owned := NewOwnership("kinds", map[string][]string{"filters": {"tv"}, "downloadClients": {"qbit"}})

	refused, err := SplitKept(owned.CleanupKinds(context.Background(), []Kind{filterKind, clients.kind("downloadClients")}))

	require.Error(t, err)
	assert.Empty(t, refused)
	assert.Zero(t, clients.listed, "a filter left behind may still use the download client")
	assert.Equal(t, map[string][]string{"filters": {"tv"}, "downloadClients": {"qbit"}}, owned.Managed())
}

func TestCleanupKindsReleasesOwnershipOfAnAlreadyAbsentItem(t *testing.T) {
	feeds := &fakeKind{items: []map[string]any{{"id": float64(5), "name": "old"}}}
	feedKind := feeds.kind("feeds")
	feedKind.Remove = func(context.Context, int) error { return &httpapi.APIError{StatusCode: http.StatusNotFound} }
	owned := NewOwnership("kinds", map[string][]string{"feeds": {"old"}})

	require.NoError(t, owned.CleanupKinds(context.Background(), []Kind{feedKind}))
	assert.Empty(t, owned.Managed())
	assert.Equal(t, []PrunedResource{{Type: "feeds", Name: "old", AlreadyAbsent: true}}, owned.Pruned())
}

func TestPruneItemsSetsAnAmbiguousNameAsideInBothModes(t *testing.T) {
	items := listItems("sonarr", "indexers", []map[string]any{
		{"id": float64(1), "name": "kept"}, {"id": float64(2), "name": "stale"},
		{"id": float64(3), "name": "dup"}, {"id": float64(4), "name": "dup"},
	}, func(item map[string]any) string { name, _ := item["name"].(string); return name })
	managed := map[string][]string{"indexers": {"kept", "stale", "dup"}}

	for _, observe := range []bool{false, true} {
		t.Run(fmt.Sprintf("observe=%t", observe), func(t *testing.T) {
			pass := NewPass("sonarr", "", SyncPolicy{Prune: true, Observe: observe}, managed)
			var removed []int
			err := pass.PruneItems("indexers", []string{"kept"}, items, func(id int) error {
				removed = append(removed, id)
				return nil
			})

			require.ErrorContains(t, err, `Sonarr has 2 indexers named "dup"`)
			if observe {
				assert.Empty(t, removed)
				assert.Equal(t, []string{"indexers(stale)"}, pass.Drift(), "observe reports only what enforce deletes")
			} else {
				assert.Equal(t, []int{2}, removed, "the stale item is still pruned")
			}
		})
	}
}
