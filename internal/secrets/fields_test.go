package secrets

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsCredentialField(t *testing.T) {
	for _, name := range []string{"USER", "login", "pass", "proxy_password", "api-key", "rpcToken", "discord_webhook"} {
		assert.True(t, IsCredentialField(name, nil), name)
	}
	assert.True(t, IsCredentialField("providerProof", "password"))
	assert.True(t, IsCredentialField("providerProof", 1))
	assert.False(t, IsCredentialField("category", "normal"))
	assert.False(t, IsCredentialField("baseUrl", nil))
}

func TestSensitiveText(t *testing.T) {
	for _, value := range []string{
		"https://user:pass@example.com/api", "https://example.com/?token=dummy", "https://example.com/#dummy",
		"Bearer dummy-value", "Basic dummy-value", "-----BEGIN PRIVATE KEY-----", "********",
	} {
		assert.True(t, SensitiveText(value), value)
	}
	assert.False(t, SensitiveText("https://example.com/api"))
	assert.False(t, SensitiveText("music downloads"))
}
