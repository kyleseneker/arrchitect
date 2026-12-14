package v1alpha1

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAutobrrWebhookHeadersReadTheStringsTheyUsedToBe(t *testing.T) {
	var a AutobrrFilterAction
	require.NoError(t, json.Unmarshal([]byte(`{"webhookHeaders":["X-Api-Key=a=b","X-Source=autobrr"]}`), &a))
	require.Len(t, a.WebhookHeaders, 2)
	assert.Equal(t, "X-Api-Key", a.WebhookHeaders[0].Name)
	assert.Equal(t, "a=b", a.WebhookHeaders[0].Value.ToInterface())

	require.NoError(t, json.Unmarshal([]byte(`{"webhookHeaders":[{"name":"X-Source","value":"autobrr"}]}`), &a))
	require.Len(t, a.WebhookHeaders, 1)
	assert.Equal(t, "autobrr", a.WebhookHeaders[0].Value.ToInterface())

	a = AutobrrFilterAction{}
	require.NoError(t, json.Unmarshal([]byte(`{"webhookHeaders":[]}`), &a))
	assert.NotNil(t, a.WebhookHeaders, "an empty list is declared")
	a = AutobrrFilterAction{}
	require.NoError(t, json.Unmarshal([]byte(`{"webhookHeaders":null}`), &a))
	assert.Nil(t, a.WebhookHeaders)
}
