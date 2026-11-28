package reconciler

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAppAddressComparesTheSameAppTheSameWay(t *testing.T) {
	for raw, want := range map[string]string{
		"HTTP://Sonarr.Media:8989/":    "http://sonarr.media:8989",
		"http://sonarr:80":             "http://sonarr",
		"https://sonarr:443/base/":     "https://sonarr/base",
		"https://sonarr:8443":          "https://sonarr:8443",
		"http://sonarr/Base":           "http://sonarr/Base",
		"http://gateway/team%2Fblue/":  "http://gateway/team%2Fblue",
		"http://gateway/team/blue":     "http://gateway/team/blue",
		"http://[FD00::1]:8989":        "http://[fd00::1]:8989",
		"http://[fd00::1]:80/":         "http://[fd00::1]",
		"http://sonarr.media.svc:8989": "http://sonarr.media.svc:8989",
	} {
		assert.Equal(t, want, appAddress(raw), raw)
	}
}

func TestMovedTakesOwnershipWithNoAddressAsTheApps(t *testing.T) {
	assert.False(t, moved("", "http://sonarr:8989"), "ownership recorded before 0.11 belongs to the app the resource reaches")
	assert.False(t, moved("http://sonarr:8989", ""))
	assert.False(t, moved("http://sonarr:8989", "http://sonarr:8989"))
	assert.True(t, moved("http://sonarr:8989", "http://sonarr-4k:8989"))
}
