package v1alpha1

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTdarrVariablesReadTheMapTheyUsedToBe(t *testing.T) {
	var lib TdarrLibrary
	require.NoError(t, json.Unmarshal([]byte(`{"variables":{"v_cq":"22","targetCodec":"hevc"}}`), &lib))
	require.Len(t, lib.Variables, 2)
	assert.Equal(t, "targetCodec", lib.Variables[0].Name)
	assert.Equal(t, "hevc", lib.Variables[0].Value.ToInterface())
	assert.Equal(t, "v_cq", lib.Variables[1].Name)

	require.NoError(t, json.Unmarshal([]byte(`{"variables":[{"name":"k","valueFrom":{"secretKeyRef":{"name":"s","key":"k"}}}]}`), &lib))
	require.Len(t, lib.Variables, 1)
	assert.Equal(t, "s", lib.Variables[0].ValueFrom.SecretKeyRef.Name)

	lib = TdarrLibrary{}
	require.NoError(t, json.Unmarshal([]byte(`{"variables":[]}`), &lib))
	assert.NotNil(t, lib.Variables, "an empty list is declared")
}
