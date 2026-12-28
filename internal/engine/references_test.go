package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kyleseneker/arrchitect/internal/failure"
)

func TestResolveTags(t *testing.T) {
	ids := NamedIDs{"4k": {3}, "anime": {5}}
	tests := []struct {
		name   string
		labels []string
		want   []int
	}{
		{name: "none declared", want: nil},
		{name: "an empty list is no tags", labels: []string{}, want: []int{}},
		{name: "labels resolve once each", labels: []string{"anime", "4k", "anime"}, want: []int{5, 3}},
		{name: "labels match as the apps store them, in lowercase", labels: []string{"4K", "Anime"}, want: []int{3, 5}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ids.ResolveTags(tt.labels)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}

	_, err := ids.ResolveTags([]string{"missing"})
	assert.ErrorContains(t, err, "missing")
}

// A planned name is told apart from every other, so two of them never look like
// one item.
func TestPlanGivesEachMissingNameItsOwnID(t *testing.T) {
	ids := NamedIDs{"4k": {3}}
	ids.Plan("4k", "anime")
	ids.Plan("kids", "anime")
	resolved, err := ids.ResolveTags([]string{"4k", "anime", "kids"})
	require.NoError(t, err)
	require.Len(t, resolved, 3)
	assert.Equal(t, 3, resolved[0])
	assert.Negative(t, resolved[1])
	assert.Negative(t, resolved[2])
}

// A name the app lacks may yet be added there, so it waits as a missing
// reference. A name the app holds twice needs someone to change the app.
func TestResolveMarksWhatAReferenceLacks(t *testing.T) {
	ids := NamedIDs{"HD": {1}, "Twice": {2, 3}}
	_, err := ids.Resolve("Missing")
	assert.EqualError(t, err, `the app has no item named "Missing"`)
	assert.Equal(t, failure.ReferenceNotFound, failure.KindOf(err))
	_, err = ids.Resolve("Twice")
	assert.EqualError(t, err, `the app has 2 items named "Twice"`)
	assert.Equal(t, failure.InvalidConfig, failure.KindOf(err))
}

func TestOneRefusesANameTheItemsHoldTwice(t *testing.T) {
	items := []map[string]any{{"id": 1, "name": "HD"}, {"id": 2, "name": "Twice"}, {"id": 3, "name": "Twice"}}

	item, found, err := One(items, Field("name"), "HD", "sonarr", "qualityProfiles")
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, 1, item["id"])

	_, found, err = One(items, Field("name"), "Missing", "sonarr", "qualityProfiles")
	require.NoError(t, err)
	assert.False(t, found)

	_, _, err = One(items, Field("name"), "Twice", "sonarr", "qualityProfiles")
	assert.EqualError(t, err, `Sonarr has 2 qualityProfiles named "Twice"`)
	assert.Equal(t, failure.InvalidConfig, failure.KindOf(err))

	_, _, err = One(items, Field("name"), "Twice", "", "items")
	assert.EqualError(t, err, `the app has 2 items named "Twice"`, "an app the caller can't name")
}
