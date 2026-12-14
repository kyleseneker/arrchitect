package export

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	indexersv1alpha1 "github.com/kyleseneker/arrchitect/api/indexers/v1alpha1"
)

var fakeProwlarrAPI = map[string]string{
	"/tag":        `[{"id":1,"label":"private"}]`,
	"/appprofile": `[{"id":1,"name":"Standard","enableRss":true,"enableAutomaticSearch":true,"enableInteractiveSearch":true,"minimumSeeders":1}]`,
	"/applications": `[{"id":1,"name":"Sonarr","syncLevel":"fullSync","implementation":"Sonarr","configContract":"SonarrSettings","tags":[],
		"fields":[{"name":"prowlarrUrl","value":"http://prowlarr:9696"},{"name":"baseUrl","value":"http://sonarr:8989"},
		{"name":"apiKey","value":"********"},{"name":"syncCategories","value":[5000,5040]},{"name":"animeSyncCategories","value":[5070]},
		{"name":"syncRejectBlocklistedTorrentHashesWhileGrabbing","value":true},{"name":"authUsername","value":"me"},
		{"name":"authPassword","value":"********"},{"name":"newerSetting","value":"x"}]}]`,
	"/applications/schema": `[{"implementation":"Sonarr","fields":[{"name":"animeSyncCategories","value":[]}]}]`,
	"/indexer": `[{"id":1,"name":"Tracker","implementation":"Cardigann","configContract":"CardigannSettings","enable":true,
		"priority":25,"appProfileId":1,"tags":[1],"fields":[{"name":"definitionFile","value":"tracker"},
		{"name":"baseSettings.queryLimit","value":null},{"name":"torrentBaseSettings.seedRatio","value":1.5},
		{"name":"freeleech","value":true},{"name":"username","value":"tracker-login"},
		{"name":"password","value":"dummy-tracker-pass","type":"password"},{"name":"cookie","value":"uid=1; pass=dummy"},
		{"name":"apikey","value":"dummy-tracker-key"},{"name":"sort","value":[1,2]},{"name":"empty","value":""}]}]`,
	"/indexerproxy": `[{"id":1,"name":"FlareSolverr","implementation":"FlareSolverr","configContract":"FlareSolverrSettings","tags":[1],
		"fields":[{"name":"host","value":"http://flaresolverr:8191/"},{"name":"requestTimeout","value":60}]},
		{"id":2,"name":"Socks","implementation":"Socks5","configContract":"Socks5Settings","tags":[],
		"fields":[{"name":"host","value":"socks"},{"name":"port","value":1080},{"name":"username","value":"me"},
		{"name":"password","value":"********"}]}]`,
	"/downloadclient": `[{"id":1,"name":"qBit","enable":true,"protocol":"torrent","implementation":"QBittorrent",
		"configContract":"QBittorrentSettings","priority":1,"categories":[{"clientCategory":"tv","categories":[5000]}],"tags":[],
		"fields":[{"name":"host","value":"qbit"},{"name":"port","value":8080},{"name":"initialState","value":0}]}]`,
	"/downloadclient/schema": `[{"implementation":"QBittorrent","fields":[{"name":"initialState","value":0}]}]`,
	"/notification":          `[]`,
	"/notification/schema":   `[]`,
}

func exportProwlarrFrom(t *testing.T) (*indexersv1alpha1.Prowlarr, Result) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := fakeProwlarrAPI[r.URL.Path[len("/api/v1"):]]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	res, err := Run(context.Background(), Options{App: "prowlarr", URL: srv.URL, APIKey: "k"})
	require.NoError(t, err)
	cfg, ok := res.Config.(*indexersv1alpha1.Prowlarr)
	require.True(t, ok)
	return cfg, res
}

func TestProwlarrIndexerFieldsKeepTheirTypes(t *testing.T) {
	cfg, _ := exportProwlarrFrom(t)
	require.Len(t, cfg.Spec.Indexers, 1)
	idx := cfg.Spec.Indexers[0]
	assert.Equal(t, "Standard", idx.AppProfileName)
	assert.Equal(t, []string{"private"}, idx.TagLabels)
	values := map[string]any{}
	for _, f := range idx.Fields {
		if f.Value != nil {
			values[f.Name] = f.Value.ToInterface()
		}
	}
	assert.Equal(t, map[string]any{
		"definitionFile": "tracker", "torrentBaseSettings.seedRatio": 1.5, "freeleech": true, "sort": []any{float64(1), float64(2)},
	}, values)
}

func TestProwlarrTrackerCredentialsGoToTheSecret(t *testing.T) {
	cfg, res := exportProwlarrFrom(t)
	require.Len(t, cfg.Spec.Indexers, 1)
	fields := cfg.Spec.Indexers[0].Fields
	for key, value := range map[string]string{
		"username": "tracker-login", "password": "dummy-tracker-pass", "cookie": "uid=1; pass=dummy", "apikey": "dummy-tracker-key",
	} {
		field := fieldNamed(t, fields, key)
		assert.Nil(t, field.Value, key)
		assert.Equal(t, "indexer-tracker-"+key, field.ValueFrom.SecretKeyRef.Key)
		assert.Equal(t, value, res.Secret.StringData[field.ValueFrom.SecretKeyRef.Key], key)
	}
}

func TestProwlarrApplicationReferencesItsKeyAndWarnsAboutUnmodelledFields(t *testing.T) {
	cfg, res := exportProwlarrFrom(t)
	require.Len(t, cfg.Spec.Applications, 1)
	a := cfg.Spec.Applications[0]
	assert.Equal(t, "http://sonarr:8989", a.BaseURL)
	assert.Equal(t, []int32{5000, 5040}, a.SyncCategories)
	assert.Equal(t, "application-sonarr-api-key", a.APIKeySecretRef.Key)
	assert.Contains(t, res.Unfilled, "application-sonarr-api-key")
	assert.Equal(t, []int32{5070}, a.AnimeSyncCategories)
	assert.True(t, *a.SyncRejectBlocklistedTorrentHashesWhileGrabbing)
	assert.Equal(t, "me", res.Secret.StringData[a.AuthUsernameSecretRef.Key])
	assert.Contains(t, res.Unfilled, a.AuthPasswordSecretRef.Key, "a masked password is left for the user to fill in")
	assert.Contains(t, res.Warnings, `application "Sonarr": the config has no newerSetting, so it stays as set in Prowlarr`)
}

func TestProwlarrProxyExportsPortAndCredentials(t *testing.T) {
	cfg, res := exportProwlarrFrom(t)
	require.Len(t, cfg.Spec.Proxies, 2)
	assert.Equal(t, "http://flaresolverr:8191/", cfg.Spec.Proxies[0].Host)
	assert.Equal(t, int32(60), *cfg.Spec.Proxies[0].RequestTimeout)
	socks := cfg.Spec.Proxies[1]
	assert.Equal(t, int32(1080), socks.Port)
	assert.Equal(t, "me", res.Secret.StringData[socks.UsernameSecretRef.Key])
	assert.Contains(t, res.Unfilled, socks.PasswordSecretRef.Key, "a masked password is left for the user to fill in")
	for _, w := range res.Warnings {
		assert.NotContains(t, w, "proxy", "a proxy field was left unexported")
	}
}

func TestProwlarrDownloadClientExportsItsConnectionAndOmitsDefaultFields(t *testing.T) {
	cfg, _ := exportProwlarrFrom(t)
	require.Len(t, cfg.Spec.DownloadClients, 1)
	dc := cfg.Spec.DownloadClients[0]
	assert.Equal(t, []indexersv1alpha1.ProwlarrDownloadClientCategory{{ClientCategory: "tv", Categories: []int32{5000}}}, dc.Categories)
	assert.Equal(t, "qbit", dc.Host)
	assert.Equal(t, int32(8080), dc.Port)
	assert.Empty(t, dc.ConfigContract, "the implementation's own contract is left out")
	assert.Empty(t, dc.Fields)
}
