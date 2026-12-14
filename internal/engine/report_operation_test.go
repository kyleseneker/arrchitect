package engine

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
