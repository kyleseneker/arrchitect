package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDiffCommandRendersUnifiedObservePlan(t *testing.T) {
	input := `{"kind":"List","items":[
		{"kind":"LidarrDownloadClient","metadata":{"name":"lidarr-transmission","namespace":"tortuga","generation":2},
		"spec":{"secret":"ignored-spec-data"},
		"status":{"observedGeneration":2,"conditions":[{"type":"Ready","status":"True"}],"differences":[
			{"type":"downloadClients","name":"Transmission","path":"category","operation":"Update",
			 "current":"\"music\"","desired":"\"Music\""},
			{"type":"downloadClients","name":"Transmission","path":"password","sensitive":true,"operation":"Update",
			 "current":"\"ignored-old-secret\"","desired":"\"ignored-new-secret\""},
			{"type":"qualityProfiles","name":"HD","path":"items","operation":"Update"},
			{"type":"tags","name":"new","operation":"Create"},
			{"type":"tags","name":"old","operation":"Delete"}
		]}},
		{"kind":"Sonarr","metadata":{"name":"tv","generation":1},"status":{"observedGeneration":1,
		 "conditions":[{"type":"Ready","status":"True"},{"type":"Drifted","status":"False"}]}}
	]}`
	var stdout, stderr bytes.Buffer
	require.NoError(t, run(t.Context(), []string{"diff"}, strings.NewReader(input), &stdout, &stderr))
	assert.Equal(t, `--- current/LidarrDownloadClient/tortuga/lidarr-transmission
+++ desired/LidarrDownloadClient/tortuga/lidarr-transmission
@@ -1,4 +1,4 @@ observe plan
-downloadClients/Transmission/category: "music"
-downloadClients/Transmission/password: [current value redacted]
-qualityProfiles/HD/items: [current value not reported]
-tags/old: [current value not reported]
+downloadClients/Transmission/category: "Music"
+downloadClients/Transmission/password: [desired value redacted]
+qualityProfiles/HD/items: [desired value not reported]
+tags/new: [desired value not reported]
`, stdout.String())
	assert.Equal(t, "Sonarr/tv: no observable differences\n", stderr.String())
}

func TestDiffCommandReportsPartialAndStalePlans(t *testing.T) {
	const template = `{"kind":"Sonarr","metadata":{"name":"tv","generation":2},
		"status":{"observedGeneration":GEN,"differencesTruncated":true,
		"differences":[{"type":"tags","name":"new","operation":"Create"}]}}`
	for _, tc := range []struct{ observed, output, diagnostic string }{
		{"2", "@@ -0,0 +1,1 @@", "Sonarr/tv: observe plan may be incomplete\nSonarr/tv: observe plan was truncated\n"},
		{"1", "", "Sonarr/tv: status has not observed this generation\n"},
	} {
		var stdout, stderr bytes.Buffer
		input := strings.NewReader(strings.ReplaceAll(template, "GEN", tc.observed))
		require.NoError(t, diffCommand(nil, input, &stdout, &stderr))
		if tc.output == "" {
			assert.Empty(t, stdout.String())
		} else {
			assert.Contains(t, stdout.String(), tc.output)
		}
		assert.Equal(t, tc.diagnostic, stderr.String())
	}
}

func TestDiffValueDoesNotPrintCompositeValuesOrControlCharacters(t *testing.T) {
	assert.Equal(t, "omitted", diffValue(`{"secret":"not printed"}`, "omitted"))
	assert.Equal(t, `"\x1b[H\nhello"`, diffValue(`"\u001b[H\nhello"`, "omitted"))
	assert.Equal(t, "42", diffValue("\n42\n", "omitted"))
	assert.Equal(t, `[2000, 5000]`, diffValue(`[2000,5000]`, "omitted"))
	assert.Equal(t, "omitted", diffValue(`[{"secret":"hidden"}]`, "omitted"))
}
