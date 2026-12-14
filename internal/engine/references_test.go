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

// A name the app lacks may yet be added there, so it waits as a missing
// reference. A name the app holds twice needs someone to change the app.
func TestResolveMarksWhatAReferenceLacks(t *testing.T) {
	ids := NamedIDs{"HD": {1}, "Twice": {2, 3}}
	_, err := ids.Resolve("Missing")
	assert.EqualError(t, err, `the app has no item named "Missing"`)
	assert.Equal(t, failure.ReferenceNotFound, failure.KindOf(err))
	_, err = ids.Resolve("Twice")
	assert.EqualError(t, err, `the app has more than one item named "Twice"`)
	assert.Equal(t, failure.InvalidConfig, failure.KindOf(err))
}
