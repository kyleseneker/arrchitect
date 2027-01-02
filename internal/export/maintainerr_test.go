package export

import (
	"context"
	"maps"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/util/intstr"

	curationv1alpha1 "github.com/kyleseneker/arrchitect/api/curation/v1alpha1"
)

var fakeMaintainerrAPI = map[string]string{
	"/api/settings":          `{"media_server_type":"jellyfin","rules_handler_job_cron":"0 3 * * *","collection_handler_job_cron":""}`,
	"/api/settings/jellyfin": `{"jellyfin_url":"http://jellyfin:8096","jellyfin_api_key":"jf-key","jellyfin_user_id":""}`,
	"/api/settings/sonarr":   `[]`,
	"/api/settings/radarr": `[{"id":1,"serverName":"Radarr","url":"http://radarr:7878","apiKey":"radarr-key",
		"tagExclusions":true,"exclusionTag":"keep"}]`,
	"/api/settings/seerr":            `{"url":"http://seerr:5055","api_key":"see...key"}`,
	"/api/settings/tautulli":         `{"url":"","api_key":""}`,
	"/api/servarr/radarr/1/profiles": `[{"id":4,"name":"HD-1080p"}]`,
	"/api/media-server/libraries":    `[{"id":"lib1","title":"Movies","type":"movie"}]`,
	"/api/notifications/configurations": `[{"id":7,"name":"Discord","agent":"discord","enabled":true,"types":[2048,16,8,4096],
		"aboutScale":3,"options":{"webhookUrl":"https://discord.example/hook","botUsername":"Maintainerr","botAvatarUrl":""}}]`,
	"/api/rules/constants": `{"applications":[{"id":0,"name":"Jellyfin","props":[{"id":1,"name":"addDate"},{"id":2,"name":"viewCount"}]},
		{"id":1,"name":"Radarr","props":[{"id":5,"name":"monitored"}]}]}`,
	"/api/rules": `[{"id":3,"name":"Stale","description":"","libraryId":"lib1","dataType":"movie","isActive":true,
		"ruleHandlerCronSchedule":"","notifications":[{"id":7,"name":"Discord"}],"collection":{"arrAction":7,"deleteAfterDays":30,"radarrSettingsId":1,
		"radarrQualityProfileId":4,"listExclusions":true,"visibleOnHome":false},
		"rules":[
			{"id":11,"ruleJson":"{\"operator\":null,\"action\":5,\"firstVal\":[0,1],\"customVal\":{\"ruleTypeId\":0,\"value\":\"15552000\"},\"section\":0}"},
			{"id":12,"ruleJson":"{\"operator\":0,\"action\":2,\"firstVal\":[0,2],\"customVal\":{\"ruleTypeId\":0,\"value\":\"0\"},\"section\":0}"},
			{"id":13,"ruleJson":"{\"operator\":1,\"action\":2,\"firstVal\":[1,5],\"customVal\":{\"ruleTypeId\":3,\"value\":\"0\"},\"section\":1}"}]}]`,
}

func runMaintainerrExport(t *testing.T, api map[string]string) (*curationv1alpha1.Maintainerr, Result) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := api[r.URL.Path]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)

	res, err := Run(context.Background(), Options{App: "maintainerr", URL: srv.URL})
	require.NoError(t, err)
	cfg, ok := res.Config.(*curationv1alpha1.Maintainerr)
	require.True(t, ok)
	return cfg, res
}

func TestMaintainerrExportsConnectionsAndRuleGroups(t *testing.T) {
	cfg, res := runMaintainerrExport(t, fakeMaintainerrAPI)

	require.NotZero(t, cfg.Spec.MediaServer.Jellyfin)
	assert.Equal(t, "jf-key", res.Secret.StringData[cfg.Spec.MediaServer.Jellyfin.APIKeySecretRef.Key])
	require.Len(t, cfg.Spec.Radarr, 1)
	assert.Equal(t, "keep", cfg.Spec.Radarr[0].ExclusionTag)
	assert.Equal(t, "radarr-key", res.Secret.StringData[cfg.Spec.Radarr[0].APIKeySecretRef.Key])
	require.NotZero(t, cfg.Spec.Seerr)
	assert.Contains(t, res.Unfilled, cfg.Spec.Seerr.APIKeySecretRef.Key, "a masked key is left to fill in")
	assert.Zero(t, cfg.Spec.Tautulli)
	assert.Equal(t, "0 3 * * *", cfg.Spec.Jobs.Rules)

	require.Len(t, cfg.Spec.RuleGroups, 1)
	g := cfg.Spec.RuleGroups[0]
	assert.Equal(t, "Movies", g.LibraryName)
	assert.Equal(t, "changeQualityProfile", g.ArrAction)
	assert.Equal(t, int32(30), *g.ActionAfterDays)
	assert.Equal(t, "Radarr", g.RadarrServerName)
	assert.Equal(t, "HD-1080p", g.QualityProfileName)
	require.Len(t, g.Sections, 2)
	assert.Empty(t, g.Sections[0].Operator)
	assert.Equal(t, "OR", g.Sections[1].Operator)
	first := g.Sections[0].Rules[0]
	assert.Equal(t, "Jellyfin.addDate", first.FirstValue)
	assert.Equal(t, "BEFORE", first.Action)
	assert.Equal(t, curationv1alpha1.MaintainerrCustomValue{Type: "custom_days", Value: new(intstr.FromInt32(180))}, first.CustomValue)
	assert.Equal(t, "AND", g.Sections[0].Rules[1].Operator)
	assert.Equal(t, new(intstr.FromInt32(0)), g.Sections[0].Rules[1].CustomValue.Value)
	last := g.Sections[1].Rules[0]
	assert.Empty(t, last.Operator, "the section carries the operator joining it")
	assert.Equal(t, "Radarr.monitored", last.FirstValue)
	assert.Equal(t, curationv1alpha1.MaintainerrCustomValue{Type: "boolean", Value: new(intstr.FromString("false"))}, last.CustomValue)
	assert.Equal(t, []string{"Discord"}, g.NotificationNames)

	require.Len(t, cfg.Spec.Notifications, 1)
	n := cfg.Spec.Notifications[0]
	assert.Equal(t, "discord", n.Agent)
	assert.Equal(t, []string{"mediaAboutToBeHandled", "mediaHandled", "ruleRunFinished"}, n.Types)
	assert.Contains(t, res.Warnings, `notification "Discord": the config can't express notification type 4096, so it isn't exported`)
	assert.Equal(t, int32(3), n.AboutScale)
	assert.Equal(t, "Maintainerr", fieldNamed(t, n.Options, "botUsername").Value.ToInterface())
	assert.NotContains(t, fieldNames(n.Options), "botAvatarUrl", "an empty option isn't exported")
	webhook := fieldNamed(t, n.Options, "webhookUrl")
	require.NotZero(t, webhook.ValueFrom)
	assert.Equal(t, "https://discord.example/hook", res.Secret.StringData[webhook.ValueFrom.SecretKeyRef.Key])
}

func TestMaintainerrLeavesOutARuleGroupWithAPropertyTheAppNoLongerLists(t *testing.T) {
	api := maps.Clone(fakeMaintainerrAPI)
	api["/api/rules"] = `[{"id":3,"name":"Gone","libraryId":"lib1","dataType":"movie","isActive":true,"collection":{},
		"rules":[
			{"id":11,"ruleJson":"{\"operator\":null,\"action\":5,\"firstVal\":[0,1],\"customVal\":{\"ruleTypeId\":0,\"value\":\"86400\"},\"section\":0}"},
			{"id":12,"ruleJson":"{\"operator\":0,\"action\":2,\"firstVal\":[0,9],\"customVal\":{\"ruleTypeId\":0,\"value\":\"0\"},\"section\":0}"}]},
		{"id":4,"name":"Kept","libraryId":"lib1","dataType":"movie","isActive":true,"collection":{},
		"rules":[{"id":21,"ruleJson":"{\"operator\":null,\"action\":5,\"firstVal\":[0,1],\"customVal\":{\"ruleTypeId\":0,\"value\":\"86400\"},\"section\":0}"}]}]`

	cfg, res := runMaintainerrExport(t, api)
	require.Len(t, cfg.Spec.RuleGroups, 1)
	assert.Equal(t, "Kept", cfg.Spec.RuleGroups[0].Name)
	assert.Contains(t, res.Warnings, `rule group "Gone": Maintainerr no longer lists property [0 9], so the group isn't exported`)
}
