package engine

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	common "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
)

func TestPlanMarksCollectionTruncationEvenWhenRedactedFieldsDeduplicate(t *testing.T) {
	current := map[string]any{}
	patch := map[string]any{}
	for i := range maxDifferences + 1 {
		key := "token" + strconv.Itoa(i)
		current[key], patch[key] = "before", "after"
	}
	w := Writes{Observe: true}
	require.NoError(t, w.ApplyPatch("settings", "main", current, patch, func() error { return errors.New("unexpected write") }))
	plan, truncated := w.Differences()
	require.Len(t, plan, 1)
	assert.True(t, truncated)
	assert.Equal(t, new(true), plan[0].Sensitive)
}

func TestReportRedactsLiteralDottedSecretField(t *testing.T) {
	w := Writes{Observe: true, secretFields: map[string]bool{"providercustom": true}}
	change := Describe("providers", "example", Update,
		map[string]any{"provider.custom": "old-value"}, map[string]any{"provider.custom": "new-value"}, false)
	require.NoError(t, w.ApplyChange(change, func() error { return errors.New("unexpected write") }))
	plan, _ := w.Differences()
	require.Len(t, plan, 1)
	assert.Equal(t, new(true), plan[0].Sensitive)
	assert.Empty(t, plan[0].Current)
	assert.Empty(t, plan[0].Desired)
}

func TestChangePlanAndSuccessfulMutation(t *testing.T) {
	fields := func(category, password, unknown string) []any {
		return []any{
			map[string]any{"name": "category", "value": category},
			map[string]any{"name": "password", "value": password},
			map[string]any{"name": "credential-in-field-name", "value": unknown},
		}
	}
	before := map[string]any{"fields": fields("music", "********", "prior-secret")}
	after := map[string]any{"fields": fields("Music", "dummy-password", "next-secret")}
	change := Describe("downloadClients", "Transmission", Update, before, after, true)
	var mutations []Mutation
	w := Writes{App: "lidarr", Observe: true, OnMutation: func(m Mutation) { mutations = append(mutations, m) }}
	require.NoError(t, w.ApplyChange(change, func() error { return errors.New("must not write") }))
	plan, truncated := w.Differences()
	assert.False(t, truncated)
	assert.ElementsMatch(t, []common.Difference{
		{Type: "downloadClients", Name: "Transmission", Operation: Update, Path: "category", Current: `"music"`, Desired: `"Music"`},
		{Type: "downloadClients", Name: "Transmission", Operation: Update, Path: "password", Sensitive: new(true)},
		{Type: "downloadClients", Name: "Transmission", Operation: Update, Sensitive: new(true)},
	}, plan)
	assert.Empty(t, mutations)
	w.Observe = false
	require.Error(t, w.ApplyChange(change, func() error { return errors.New("write failed") }))
	assert.Empty(t, mutations)
	require.NoError(t, w.ApplyChange(change, func() error { return nil }))
	assert.Equal(t, []Mutation{{Type: "downloadClients", Name: "Transmission", Operation: Update, ChangedPaths: []string{"category"}, DetailsOmitted: true}}, mutations)
}

func TestReportsOrdinaryValuesWithoutAnAppAllowlist(t *testing.T) {
	w := Writes{App: "future-app", Observe: true}
	before := map[string]any{"ordinary": "old", "categories": []any{2000.0}, "connection": map[string]any{
		"retryCount": 1, "pass": "old-login", "url": "https://example.com/?token=dummy-url-key",
	}}
	after := map[string]any{"ordinary": "new", "categories": []any{2000.0, 5000.0}, "connection": map[string]any{
		"retryCount": 2, "pass": "new-login", "url": "https://example.com/?token=dummy-other-key",
	}}
	change := Describe("settings", "example", Update, before, after, false)
	require.NoError(t, w.ApplyChange(change, func() error { return errors.New("must not write") }))
	plan, _ := w.Differences()
	assert.ElementsMatch(t, []common.Difference{
		{Type: "settings", Name: "example", Operation: Update, Path: "ordinary", Current: `"old"`, Desired: `"new"`},
		{Type: "settings", Name: "example", Operation: Update, Path: "categories", Current: "[2000]", Desired: "[2000,5000]"},
		{Type: "settings", Name: "example", Operation: Update, Path: "connection.retryCount", Current: "1", Desired: "2"},
		{Type: "settings", Name: "example", Operation: Update, Path: "connection.url", Sensitive: new(true)},
		{Type: "settings", Name: "example", Operation: Update, Sensitive: new(true)},
	}, plan)
	w.Observe = false
	w.OnMutation = func(m Mutation) {
		assert.Equal(t, []string{"categories", "connection.retryCount", "ordinary"}, m.ChangedPaths)
		assert.True(t, m.DetailsOmitted)
	}
	require.NoError(t, w.ApplyChange(change, func() error { return nil }))
}

func TestObserveOmitsPrivateOrSecretBackedFields(t *testing.T) {
	before := map[string]any{"fields": []any{
		map[string]any{"name": "category", "value": "old"},
		map[string]any{"name": "musicCategory", "value": "prev", "privacy": "password"},
	}}
	after := map[string]any{"fields": []any{
		map[string]any{"name": "category", "value": "abc"},
		map[string]any{"name": "musicCategory", "value": "xyz"},
	}}
	w := Writes{App: "lidarr", Observe: true}
	w.OmitSecretFields(map[string]any{"spec": map[string]any{"fields": []any{
		map[string]any{"name": "category", "valueFrom": map[string]any{"secretKeyRef": map[string]any{"name": "s"}}},
	}}})
	change := Describe("downloadClients", "example", Update, before, after, false)
	require.NoError(t, w.ApplyChange(change, func() error { return errors.New("must not write") }))
	plan, _ := w.Differences()
	assert.ElementsMatch(t, []common.Difference{
		{Type: "downloadClients", Name: "example", Operation: Update, Path: "category", Sensitive: new(true)},
		{Type: "downloadClients", Name: "example", Operation: Update, Sensitive: new(true)},
	}, plan)
	w.Observe = false
	w.OnMutation = func(m Mutation) {
		assert.Empty(t, m.ChangedPaths)
		assert.True(t, m.DetailsOmitted)
	}
	require.NoError(t, w.ApplyChange(change, func() error { return nil }))
}

func TestReportsFullNestedPathsForIdenticalLeafNames(t *testing.T) {
	settings := func(retries int) map[string]any {
		branch := func() map[string]any {
			return map[string]any{"connection": map[string]any{"retryCount": retries}}
		}
		return map[string]any{"primary": branch(), "secondary": branch()}
	}
	change := Describe("settings", "example", Update, settings(1), settings(2), false)
	w := Writes{Observe: true}
	require.NoError(t, w.ApplyChange(change, func() error { return errors.New("must not write") }))
	plan, _ := w.Differences()
	assert.Equal(t, []common.Difference{
		{Type: "settings", Name: "example", Operation: Update, Path: "primary.connection.retryCount", Current: "1", Desired: "2"},
		{Type: "settings", Name: "example", Operation: Update, Path: "secondary.connection.retryCount", Current: "1", Desired: "2"},
	}, plan)

	var mutations []Mutation
	w.Observe = false
	w.OnMutation = func(m Mutation) { mutations = append(mutations, m) }
	require.NoError(t, w.ApplyChange(change, func() error { return nil }))
	assert.Equal(t, []Mutation{{Type: "settings", Name: "example", Operation: Update, ChangedPaths: []string{
		"primary.connection.retryCount", "secondary.connection.retryCount",
	}}}, mutations)
}

func TestOpaqueValuesAreOmittedWithoutMarkingThemSensitive(t *testing.T) {
	before := map[string]any{"items": []any{map[string]any{"id": 1}}, "description": "short"}
	after := map[string]any{"items": []any{map[string]any{"id": 2}}, "description": strings.Repeat("a", 300)}
	w := Writes{Observe: true}
	change := Describe("qualityProfiles", "HD", Update, before, after, false)
	require.NoError(t, w.ApplyChange(change, func() error { return errors.New("must not write") }))
	plan, _ := w.Differences()
	assert.Equal(t, []common.Difference{
		{Type: "qualityProfiles", Name: "HD", Operation: Update, Path: "description"},
		{Type: "qualityProfiles", Name: "HD", Operation: Update, Path: "items"},
	}, plan)
	assert.Equal(t, []string{"description", "items"}, change.Mutation().ChangedPaths)
}

func TestObservePlanIsBounded(t *testing.T) {
	w := Writes{Observe: true}
	for i := range 110 {
		w.RecordDrift("settings", string(rune('A'+i)))
	}
	plan, truncated := w.Differences()
	assert.Len(t, plan, 100)
	assert.True(t, truncated)
}
