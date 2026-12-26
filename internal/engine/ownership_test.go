package engine

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kyleseneker/arrchitect/internal/httpapi"
	"github.com/kyleseneker/arrchitect/internal/metrics"
)

func TestOwnershipPrunesOnlyOwnedUndeclaredItems(t *testing.T) {
	pruned := metrics.ResourcesPrunedTotal.WithLabelValues("ownership-test", "feeds")
	before := testutil.ToFloat64(pruned)
	o := NewOwnership("ownership-test", map[string][]string{"feeds": {"old", "kept"}})

	var removed []string
	require.NoError(t, o.Prune("feeds", []string{"kept"}, []string{"old", "kept", "hand-made"}, func(name string) error {
		removed = append(removed, name)
		return nil
	}))

	assert.Equal(t, []string{"old"}, removed, "only an owned item that left the resource is deleted")
	assert.Equal(t, map[string][]string{"feeds": {"kept"}}, o.Managed())
	assert.Equal(t, []PrunedResource{{Type: "feeds", Name: "old"}}, o.Pruned())
	assert.Equal(t, before+1, testutil.ToFloat64(pruned))
}

func TestOwnershipGivesUpReplacedItems(t *testing.T) {
	o := NewOwnership("ownership-test", map[string][]string{"feeds": {"same", "twice", "replaced", "gone", "unknown"}})
	for i, name := range []string{"same", "twice", "replaced", "gone", "hand-made"} {
		o.Identify("feeds", name, i+1)
	}
	assert.Zero(t, o.ID("feeds", "hand-made"), "an item the operator doesn't own was given an ID")

	item := func(id int, name string) map[string]any { return map[string]any{"id": float64(id), "name": name} }
	o.DisownReplaced("feeds", listItems("ownership-test", "feeds", []map[string]any{
		item(1, "same"), item(2, "twice"), item(20, "twice"), item(30, "replaced"), item(50, "unknown"),
	}, Field("name")))
	assert.Equal(t, map[string][]string{"feeds": {"same", "twice", "gone", "unknown"}}, o.Managed())
	assert.Equal(t, []ReplacedResource{{Type: "feeds", Name: "replaced", ID: 3}}, o.Replaced())

	o.Created("feeds", "gone")
	assert.Zero(t, o.ID("feeds", "gone"), "a new item kept the ID of the one before it")
}

func TestOwnershipLeavesAKindWithNothingDeclared(t *testing.T) {
	o := NewOwnership("ownership-test", map[string][]string{"feeds": {"old"}})
	assert.Empty(t, o.Candidates("feeds", nil, []string{"old"}))
	require.NoError(t, o.Prune("feeds", nil, []string{"old"}, func(string) error {
		require.Fail(t, "a kind with nothing declared was pruned")
		return nil
	}))
}

func TestOwnershipCleanupDeletesEveryOwnedItem(t *testing.T) {
	o := NewOwnership("ownership-test", map[string][]string{"feeds": {"a", "b", "gone"}})
	var removed []string
	require.NoError(t, o.Cleanup("feeds", []string{"b", "a", "hand-made"}, func(name string) error {
		removed = append(removed, name)
		return nil
	}))
	assert.Equal(t, []string{"a", "b"}, removed)
	assert.Equal(t, map[string][]string{"feeds": {"gone"}}, o.Managed(), "an owned item already gone stays recorded")
}

func TestOwnershipKeepsWhatItFailedToDelete(t *testing.T) {
	o := NewOwnership("ownership-test", map[string][]string{"feeds": {"a", "b"}})
	err := o.Prune("feeds", []string{"c"}, []string{"a", "b", "c"}, func(name string) error {
		if name == "b" {
			return errors.New("app said no")
		}
		return nil
	})
	require.EqualError(t, err, `deleting feeds "b": app said no`)
	assert.Equal(t, map[string][]string{"feeds": {"b"}}, o.Managed(), "a failed delete keeps ownership for the next pass")
}

func TestOwnershipCleanupKeepsWhatTheAppRefusesAndCarriesOn(t *testing.T) {
	o := NewOwnership("ownership-test", map[string][]string{"profiles": {"a", "b", "c"}})
	var removed []string
	err := o.Cleanup("profiles", []string{"a", "b", "c"}, func(name string) error {
		if name == "b" {
			return &httpapi.APIError{StatusCode: 409, Body: []byte(`{"message":"in use by a root folder"}`)}
		}
		removed = append(removed, name)
		return nil
	})

	var kept *KeptError
	require.ErrorAs(t, err, &kept)
	assert.Equal(t, "ownership-test", kept.App)
	assert.Equal(t, []KeptResource{{Type: "profiles", Name: "b", Reason: "ownership-test refused to delete it: in use by a root folder"}}, kept.Kept)
	assert.Equal(t, []string{"a", "c"}, removed)

	err = o.Prune("profiles", []string{"x"}, []string{"b"}, func(string) error {
		return &httpapi.APIError{StatusCode: 409, Body: []byte(`{"message":"in use"}`)}
	})
	assert.ErrorContains(t, err, `deleting profiles "b"`, "prune reports a refusal each pass instead of keeping it")
}

func TestSplitKeptSeparatesRefusalsFromRetryableFailures(t *testing.T) {
	sonarr := &KeptError{App: "seerr", Kept: []KeptResource{{Name: "a"}}}
	radarr := &KeptError{App: "seerr", Kept: []KeptResource{{Name: "b"}}}

	kept, rest := SplitKept(errors.Join(sonarr, nil, fmt.Errorf("cleaning up: %w", radarr)))
	assert.Equal(t, []*KeptError{sonarr, radarr}, kept)
	require.NoError(t, rest)

	kept, rest = SplitKept(errors.Join(sonarr, errors.New("timeout")))
	assert.Equal(t, []*KeptError{sonarr}, kept)
	assert.EqualError(t, rest, "timeout")

	kept, rest = SplitKept(nil)
	assert.Empty(t, kept)
	assert.NoError(t, rest)
}

// manyFeeds returns n feed names.
func manyFeeds(n int) []string {
	names := make([]string, 0, n)
	for i := range n {
		names = append(names, fmt.Sprintf("f%d", i))
	}
	return names
}

// Prune deletes every owned item the resource no longer declares, however many.
func TestOwnershipPrunesEveryCandidate(t *testing.T) {
	existing := manyFeeds(30)
	o := NewOwnership("ownership-test", map[string][]string{"feeds": slices.Clone(existing)})
	deleted := 0
	require.NoError(t, o.Prune("feeds", []string{"declared"}, existing, func(string) error {
		deleted++
		return nil
	}))
	assert.Equal(t, 30, deleted)
	assert.False(t, o.Owns("feeds"))

	o = NewOwnership("ownership-test", map[string][]string{"feeds": slices.Clone(existing)})
	deleted = 0
	require.NoError(t, o.PruneOwned("feeds", existing, func(string) error {
		deleted++
		return nil
	}))
	assert.Equal(t, 30, deleted)
}

func TestOwnershipCleanupDeletesEverythingOwned(t *testing.T) {
	existing := manyFeeds(30)
	o := NewOwnership("ownership-test", map[string][]string{"feeds": slices.Clone(existing)})
	deleted := 0
	require.NoError(t, o.Cleanup("feeds", existing, func(string) error {
		deleted++
		return nil
	}))
	assert.Equal(t, 30, deleted)
	assert.False(t, o.Owns("feeds"))
}

func TestOwnershipRecordsWhatItCreatesOnce(t *testing.T) {
	o := NewOwnership("ownership-test", nil)
	o.Created("feeds", "a")
	o.Created("feeds", "a")
	assert.Equal(t, map[string][]string{"feeds": {"a"}}, o.Managed())
}

func TestDisownedItemsAreNeverDeleted(t *testing.T) {
	o := NewOwnership("ownership-test", map[string][]string{"feeds": {"a", "b"}})
	o.Disown("feeds", "a")
	assert.Equal(t, []string{"b"}, o.Names("feeds"))

	o.Disown("feeds", "b")
	assert.False(t, o.Owns("feeds"))
	require.NoError(t, o.Cleanup("feeds", []string{"a", "b"}, func(name string) error {
		assert.Fail(t, "deleted "+name)
		return nil
	}))
}

func TestOwnershipOwnsOnlyKindsWithCreatedItems(t *testing.T) {
	o := NewOwnership("ownership-test", map[string][]string{"feeds": {"a"}, "lists": {}})
	assert.True(t, o.Owns("feeds"))
	assert.False(t, o.Owns("lists"))
	assert.False(t, o.Owns("proxies"))

	o.Created("proxies", "vpn")
	assert.True(t, o.Owns("proxies"))
	require.NoError(t, o.Cleanup("proxies", []string{"vpn"}, func(string) error { return nil }))
	assert.False(t, o.Owns("proxies"))
}

func TestCleanupKeepsARefusalWhenALaterDeleteFails(t *testing.T) {
	owned := NewOwnership("ownership-kept", map[string][]string{"profiles": {"a-in-use", "b-flaky"}})
	err := owned.Cleanup("profiles", []string{"a-in-use", "b-flaky"}, func(name string) error {
		if name == "a-in-use" {
			return &httpapi.APIError{StatusCode: 400, Body: []byte(`{"message":"Profile is in use"}`)}
		}
		return errors.New("connection reset")
	})

	kept, failure := SplitKept(err)
	require.Len(t, kept, 1, "the refusal must reach the ResourceKept event")
	assert.Equal(t, "a-in-use", kept[0].Kept[0].Name)
	require.ErrorContains(t, failure, "connection reset", "the failure must still be retried")
}
