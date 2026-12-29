package export

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	transcodev1alpha1 "github.com/kyleseneker/arrchitect/api/transcode/v1alpha1"
)

var fakeTdarrCollections = map[string]string{
	"LibrarySettingsJSONDB": `[{"_id":"movies","name":"Movies","folder":"/media/movies","handbrakescan":false,"ffmpegscan":true,
		"filterCodecsSkip":"hevc","filterContainersSkip":"","foldersToIgnore":"","cache":"","filterHardlinked":true,"folderWatchScanInterval":30,"foldersToIgnoreCaseInsensitive":true,
		"decisionMaker":{"settingsFlows":true,"settingsPlugin":false},"priority":1,"flowId":"flow1",
		"schedule":[{"checked":true},{"checked":false}],
		"pluginIDs":[{"_id":"plugin2","id":"Second","checked":true,"source":"Community","priority":1,"InputsDB":{}},
			{"_id":"plugin1","id":"First","checked":true,"source":"Community","priority":0,"InputsDB":{}},
			{"_id":"plugin3","id":"Off","checked":false,"source":"Community","priority":2,"InputsDB":{}}],"variables":{"user":{"fromDoc":"a","shared":"doc"}}},
		{"_id":"tv","name":"TV","folder":"/media/tv","foldersToIgnoreCaseInsensitive":"","decisionMaker":{"settingsFlows":false,"settingsPlugin":false,"settingsVideo":true}}]`,
	"VariablesJSONDB": `[{"key":"shared","value":"db","type":"library:movies"},{"key":"other","value":"x","type":"library:tv"},{"key":"api_key","value":"","type":"library:tv"},
		{"key":"notify_token","value":"t0ken","type":"library:movies"},
		{"key":"global","value":"g","type":"global"}]`,
	"FlowsJSONDB": `[{"_id":"flow1","name":"Remux","description":"","flowPlugins":[{"id":"n1"}],"flowEdges":[]}]`,
	"SettingsGlobalJSONDB": `{"_id":"globalsettings","autoAcceptTranscodes":true,"stagedFileLimit":50,"pauseAllNodes":true,
		"notificationsDiscordWebhook":"https://discord.example/hook","notificationsCustomText":""}`,
}

func TestTdarrExportsLibrariesFlowsAndWorkers(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v2/cruddb":
			var req struct {
				Data struct {
					Collection string `json:"collection"`
				} `json:"data"`
			}
			require.NoError(t, json.NewDecoder(r.Body).Decode(&req))
			_, _ = w.Write([]byte(fakeTdarrCollections[req.Data.Collection]))
		case "/api/v2/get-nodes":
			_, _ = w.Write([]byte(`{"b":{"nodeName":"Zeta","workerLimits":{}},
				"a":{"nodeName":"InternalNode","workerLimits":{"transcodecpu":2,"healthcheckGPU":1}}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)

	res, err := Run(context.Background(), Options{App: "tdarr", URL: srv.URL, APIKey: "k"})
	require.NoError(t, err)
	cfg, ok := res.Config.(*transcodev1alpha1.Tdarr)
	require.True(t, ok)

	require.Len(t, cfg.Spec.Libraries, 2)
	movies := cfg.Spec.Libraries[0]
	assert.Equal(t, "movies", movies.ID)
	assert.Equal(t, "thorough", movies.HealthCheckMode)
	assert.Equal(t, "flows", movies.DecisionMode)
	require.Len(t, movies.Variables, 3)
	values := map[string]any{}
	for _, v := range movies.Variables {
		if v.Value != nil {
			values[v.Name] = v.Value.ToInterface()
		}
	}
	assert.Equal(t, map[string]any{"fromDoc": "a", "shared": "db"}, values, "variable documents win over the library copy")
	token := movies.Variables[1]
	assert.Equal(t, "notify_token", token.Name)
	assert.Equal(t, "t0ken", res.Secret.StringData[token.ValueFrom.SecretKeyRef.Key], "a variable named like a credential goes to the Secret")
	assert.Equal(t, new("hevc"), movies.FilterCodecsSkip)
	assert.Equal(t, new(""), movies.FilterContainersSkip, "a setting empty in Tdarr is exported as empty")
	assert.Equal(t, new(""), movies.FoldersToIgnore)
	assert.Nil(t, movies.FilterResolutionsSkip, "a setting Tdarr doesn't have is left out")
	assert.True(t, *movies.FilterHardlinked)
	assert.Equal(t, int32(30), movies.FolderWatchScanInterval)
	assert.True(t, *movies.FoldersToIgnoreCaseInsensitive)
	assert.Nil(t, cfg.Spec.Libraries[1].FoldersToIgnoreCaseInsensitive, "a library made in Tdarr's UI holds an empty string")
	for _, v := range cfg.Spec.Libraries[1].Variables {
		if v.Name == "api_key" {
			require.NotNil(t, v.Value, "an empty value Tdarr shows is no hidden credential")
			assert.Empty(t, v.Value.ToInterface())
		}
	}
	assert.NotContains(t, res.Unfilled, "library-tv-api-key")

	settings := cfg.Spec.Settings
	require.NotNil(t, settings)
	assert.True(t, *settings.AutoAcceptTranscodes)
	assert.Equal(t, int32(50), *settings.StagedFileLimit)
	assert.Equal(t, new(""), settings.NotificationsCustomText)
	require.NotNil(t, settings.NotificationsDiscordWebhookSecretRef)
	assert.Equal(t, "https://discord.example/hook", res.Secret.StringData[settings.NotificationsDiscordWebhookSecretRef.Key])
	assert.Contains(t, res.Warnings,
		`library "Movies": plugin Off is disabled, local or has options, which pluginStack can't express`)
	assert.Empty(t, cfg.Spec.Libraries[1].DecisionMode)
	assert.Contains(t, res.Warnings,
		`library "TV" decides by video and audio settings, which the config can't express, so they stay as set in Tdarr`)

	require.Len(t, cfg.Spec.Flows, 1)
	assert.Equal(t, "flow1", cfg.Spec.Flows[0].ID)
	assert.Equal(t, new(""), cfg.Spec.Flows[0].Description)
	assert.JSONEq(t, `{"id":"n1"}`, string(cfg.Spec.Flows[0].FlowPlugins[0].Raw))

	require.Len(t, cfg.Spec.Workers, 2, "every node's workers are exported")
	internal := cfg.Spec.Workers[0]
	assert.Equal(t, "InternalNode", internal.NodeName)
	assert.Equal(t, int32(2), *internal.TranscodeCPU)
	assert.Equal(t, int32(1), *internal.HealthcheckGPU)
	assert.Nil(t, internal.TranscodeGPU)
	assert.Equal(t, "Zeta", cfg.Spec.Workers[1].NodeName)
}
