//go:build compat

package compat

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	transcodev1alpha1 "github.com/kyleseneker/arrchitect/api/transcode/v1alpha1"
	tdarrclient "github.com/kyleseneker/arrchitect/internal/client/tdarr"
	"github.com/kyleseneker/arrchitect/internal/controller/reconciler"
	"github.com/kyleseneker/arrchitect/internal/controller/transcode"
	"github.com/kyleseneker/arrchitect/internal/httpapi"
)

func TestTdarr(t *testing.T) {
	t.Parallel()
	const key = "tapi_compat_seeded_key"
	tdarr := startContainer(t, containerSpec{
		name: "tdarr", image: tdarrImage, port: 8265,
		env: withEnv(linuxserverEnv, map[string]string{
			"serverIP": "0.0.0.0", "serverPort": "8266", "webUIPort": "8265",
			"internalNode": "true", "inContainer": "true", "nodeName": "InternalNode",
			// Before 3.01.00 the internal node has no key of its own.
			"auth": "true", "seededApiKey": key, "apiKey": key,
		}),
	})
	tdarr.exec(t, "mkdir -p /media/movies /temp")
	hc, err := httpapi.NewHTTPClient(tdarr.url(), httpapi.AuthAPIKey,
		append(tdarrclient.HTTPOptions(), httpapi.WithAPIKey(key), httpapi.WithAppLabel("compat"))...)
	require.NoError(t, err)
	tc := tdarrclient.NewClient(hc)
	// Worker limits belong to a node, so wait for the internal node to register.
	waitFor(t, "tdarr internal node", 4*time.Minute, func() error {
		nodes, err := tc.GetNodes(context.Background())
		if err != nil {
			return err
		}
		if len(nodes) == 0 {
			return fmt.Errorf("no nodes registered yet")
		}
		return nil
	})
	keyless, err := httpapi.NewHTTPClient(tdarr.url(), httpapi.AuthNone, httpapi.WithAppLabel("compat"))
	require.NoError(t, err)
	_, err = tdarrclient.NewClient(keyless).GetNodes(context.Background())
	require.Error(t, err, "Tdarr answered without an API key, so authentication is off")
	proxy := newRecordingProxy(t, tdarr.url())

	checkCompat(t, compatCase{
		fixture: "tdarr.yaml",
		update: `[
			{"op": "replace", "path": "/spec/workers/0/transcodeCpu", "value": 2},
			{"op": "replace", "path": "/spec/settings/notificationsCustomText", "value": ""},
			{"op": "replace", "path": "/spec/flows/0/description", "value": ""},
			{"op": "replace", "path": "/spec/libraries/0/foldersToIgnore", "value": ""},
			{"op": "replace", "path": "/spec/libraries/0/filterResolutionsSkip", "value": ""},
			{"op": "replace", "path": "/spec/libraries/0/filterCodecsSkip", "value": ""},
			{"op": "replace", "path": "/spec/libraries/0/filterContainersSkip", "value": ""},
			{"op": "replace", "path": "/spec/libraries/0/folderWatchScanInterval", "value": 90},
			{"op": "replace", "path": "/spec/libraries/0/pluginStack", "value": []},
			{"op": "replace", "path": "/spec/libraries/0/variables/1/valueFrom/secretKeyRef/key", "value": "new-variable"}
		]`,
		verifyUpdate: func(t *testing.T) {
			assert.Equal(t, map[string]any{"targetCodec": "hevc", "api_key": "compat-new-variable"},
				compatMoviesVariables(t, tc))
			lib, err := tc.GetByID(context.Background(), "LibrarySettingsJSONDB", "compatMovies")
			require.NoError(t, err)
			for _, key := range []string{
				"pluginIDs", "foldersToIgnore", "filterResolutionsSkip", "filterCodecsSkip", "filterContainersSkip",
			} {
				assert.Empty(t, lib[key], "%s wasn't cleared", key)
			}
			flow, err := tc.GetByID(context.Background(), "FlowsJSONDB", "compatFlow1")
			require.NoError(t, err)
			assert.Empty(t, flow["description"], "the flow's description wasn't cleared")
			globals, err := tc.GetByID(context.Background(), "SettingsGlobalJSONDB", "globalsettings")
			require.NoError(t, err)
			assert.Empty(t, globals["notificationsCustomText"], "the notification text wasn't cleared")
		},
		export: "tdarr",
		vars:   map[string]string{"URL": proxy.url()},
		secrets: map[string]string{
			"api-key": key, "discord-webhook": "http://discord.invalid/hook",
			"variable": "compat-variable", "new-variable": "compat-new-variable",
		},
		newObj: func() reconciler.ConfigResource { return &transcodev1alpha1.Tdarr{} },
		reconciler: func(c client.Client) reconcile.Reconciler {
			return &transcode.TdarrReconciler{Client: c, Recorder: events.NewFakeRecorder(100)}
		},
		proxy:   proxy,
		observe: true,
		// Tdarr reads and writes through POST /api/v2/cruddb; the mode decides.
		read: func(r request) bool {
			if getOnly(r) {
				return true
			}
			return r.Method == http.MethodPost && r.Path == "/api/v2/cruddb" &&
				(strings.Contains(r.Body, `"mode":"getAll"`) || strings.Contains(r.Body, `"mode":"getById"`))
		},
		verify: func(t *testing.T) {
			lib, err := tc.GetByID(context.Background(), "LibrarySettingsJSONDB", "compatMovies")
			require.NoError(t, err)
			assert.Equal(t, "/media/movies", lib["folder"])
			assert.Equal(t, "compatFlow1", lib["flowId"])
			plugins, _ := lib["pluginIDs"].([]any)
			require.Len(t, plugins, 1, "the plugin stack is not in pluginIDs")
			assert.Equal(t, "Tdarr_Plugin_MC93_MigzImageRemoval", plugins[0].(map[string]any)["id"])
			schedule, _ := lib["schedule"].([]any)
			require.Len(t, schedule, 7*24)
			assert.Equal(t, "Sun:00-01", schedule[0].(map[string]any)["_id"])
			flow, err := tc.GetByID(context.Background(), "FlowsJSONDB", "compatFlow1")
			require.NoError(t, err)
			assert.Equal(t, "Compat - remux check", flow["name"])
			assert.Equal(t, map[string]any{"targetCodec": "hevc", "api_key": "compat-variable"},
				compatMoviesVariables(t, tc))
			assert.Equal(t, "hevc,av1", lib["filterCodecsSkip"])
			assert.Equal(t, true, lib["filterHardlinked"])
			globals, err := tc.GetByID(context.Background(), "SettingsGlobalJSONDB", "globalsettings")
			require.NoError(t, err)
			assert.Equal(t, true, globals["autoAcceptTranscodes"])
			assert.InDelta(t, 30, globals["autoPauseIfCacheFullThreshold"], 0)
			assert.Equal(t, "http://discord.invalid/hook", globals["notificationsDiscordWebhook"])
			assert.Equal(t, "compat", globals["notificationsCustomText"])
		},
		prune:      `[{"op": "remove", "path": "/spec/libraries/0/variables/0"}]`,
		pruneKinds: []string{"libraryVariables"},
		pruned: func(t *testing.T, _ map[string][]string) {
			assert.Equal(t, map[string]any{"api_key": "compat-new-variable"}, compatMoviesVariables(t, tc))
		},
		cleanup: func(t *testing.T, _ map[string][]string) {
			assert.Empty(t, compatMoviesVariables(t, tc), "the library variables the operator created are still there")
		},
	})
}

func compatMoviesVariables(t *testing.T, tc *tdarrclient.Client) map[string]any {
	t.Helper()
	docs, err := tc.GetAll(context.Background(), "VariablesJSONDB")
	require.NoError(t, err)
	vars := map[string]any{}
	for _, doc := range docs {
		if doc["type"] == "library:compatMovies" {
			vars[fmt.Sprint(doc["key"])] = doc["value"]
		}
	}
	return vars
}
