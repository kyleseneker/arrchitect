package curation

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/util/intstr"

	curationv1alpha1 "github.com/kyleseneker/arrchitect/api/curation/v1alpha1"
	maintainerrclient "github.com/kyleseneker/arrchitect/internal/client/maintainerr"
	"github.com/kyleseneker/arrchitect/internal/engine"
	"github.com/kyleseneker/arrchitect/internal/failure"
	"github.com/kyleseneker/arrchitect/internal/jsondiff"
	"github.com/kyleseneker/arrchitect/internal/testnet"
)

func testRuleEnv(mediaServer string) ruleEnv {
	return ruleEnv{
		mediaServer: mediaServer,
		apps:        ruleApps(mustJSON(fakeRuleConstants(true)).(map[string]any)),
		libraries: []map[string]any{
			{"id": "1", "title": "Movies", "type": "movie"},
			{"id": "2", "title": "TV Shows", "type": "show"},
		},
		servers: map[maintainerrclient.Arr]engine.NamedIDs{
			maintainerrclient.Radarr: {"Radarr": {3}, "Twice": {5, 6}},
			maintainerrclient.Sonarr: {"Sonarr": {4}},
		},
	}
}

func rule(operator, first, action string) curationv1alpha1.MaintainerrRule {
	return curationv1alpha1.MaintainerrRule{
		Operator: operator, FirstValue: first, Action: action,
		CustomValue: curationv1alpha1.MaintainerrCustomValue{Type: "number", Value: new(intstr.FromInt32(0))},
	}
}

// The first rule of a later section carries the operator that joins the
// section; the first rule overall carries none.
func TestBuildRulesPlacesSectionOperators(t *testing.T) {
	send, _, err := buildRules([]curationv1alpha1.MaintainerrRuleSection{
		{Rules: []curationv1alpha1.MaintainerrRule{rule("", "Plex.addDate", "BEFORE"), rule("OR", "Plex.viewCount", "EQUALS")}},
		{Operator: "AND", Rules: []curationv1alpha1.MaintainerrRule{rule("", "Plex.viewCount", "BIGGER")}},
	}, testRuleEnv("plex"))
	require.NoError(t, err)
	require.Len(t, send, 3)
	ops := []any{send[0].(map[string]any)["operator"], send[1].(map[string]any)["operator"], send[2].(map[string]any)["operator"]}
	assert.Equal(t, []any{nil, 1, 0}, ops)
	assert.Equal(t, 1, send[2].(map[string]any)["section"])
}

// Maintainerr's YAML import defaults a missing operator to OR within a section.
// On rules that decide what gets deleted, the operator is required instead.
func TestBuildRulesRequiresExplicitOperators(t *testing.T) {
	env := testRuleEnv("plex")
	for name, sections := range map[string][]curationv1alpha1.MaintainerrRuleSection{
		"missing on a later rule": {{Rules: []curationv1alpha1.MaintainerrRule{
			rule("", "Plex.addDate", "BEFORE"), rule("", "Plex.viewCount", "EQUALS")}}},
		"on the first rule":    {{Rules: []curationv1alpha1.MaintainerrRule{rule("AND", "Plex.addDate", "BEFORE")}}},
		"on the first section": {{Operator: "OR", Rules: []curationv1alpha1.MaintainerrRule{rule("", "Plex.addDate", "BEFORE")}}},
		"missing on a later section": {
			{Rules: []curationv1alpha1.MaintainerrRule{rule("", "Plex.addDate", "BEFORE")}},
			{Rules: []curationv1alpha1.MaintainerrRule{rule("", "Plex.viewCount", "EQUALS")}},
		},
	} {
		_, _, err := buildRules(sections, env)
		assert.Error(t, err, name)
	}
}

func TestCustomValueMatchesMaintainerrsYAMLImport(t *testing.T) {
	for _, tc := range []struct {
		typ   string
		value intstr.IntOrString
		want  map[string]any
	}{
		{"custom_days", intstr.FromInt32(180), map[string]any{"ruleTypeId": 0, "value": "15552000"}},
		{"number", intstr.FromString("2.5"), map[string]any{"ruleTypeId": 0, "value": "2.5"}},
		{"date", intstr.FromString("2026-01-01"), map[string]any{"ruleTypeId": 1, "value": "2026-01-01"}},
		{"text", intstr.FromString("Comedy"), map[string]any{"ruleTypeId": 2, "value": "Comedy"}},
		{"boolean", intstr.FromString("true"), map[string]any{"ruleTypeId": 3, "value": "1"}},
		{"boolean", intstr.FromString("false"), map[string]any{"ruleTypeId": 3, "value": "0"}},
		{"text_list", intstr.FromString(`["a","b"]`), map[string]any{"ruleTypeId": 4, "value": `["a","b"]`}},
	} {
		got, err := customValue(&curationv1alpha1.MaintainerrCustomValue{Type: tc.typ, Value: new(tc.value)})
		require.NoError(t, err, tc.typ)
		assert.Equal(t, tc.want, got, tc.typ)
	}
	_, err := customValue(&curationv1alpha1.MaintainerrCustomValue{Type: "boolean", Value: new(intstr.FromString("yes"))})
	assert.Error(t, err)
	_, err = customValue(&curationv1alpha1.MaintainerrCustomValue{Type: "custom_days", Value: new(intstr.FromString("soon"))})
	assert.Error(t, err)
}

// Maintainerr routes Plex and Jellyfin properties to whichever server is
// configured but keeps the property id, which means something else there.
func TestResolveRejectsTheOtherMediaServersProperties(t *testing.T) {
	env := testRuleEnv("jellyfin")
	got, err := env.resolve("jellyfin.ADDDATE")
	require.NoError(t, err)
	assert.Equal(t, []int{6, 0}, got, "names match case-insensitively, like Maintainerr's import")

	_, err = env.resolve("Plex.addDate")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "media server is Jellyfin")
}

// Maintainerr's YAML import takes the first property with a name, which for
// Radarr and Sonarr "monitored" is the deprecated one.
func TestResolvePrefersThePropertyNotMarkedDeprecated(t *testing.T) {
	got, err := testRuleEnv("plex").resolve("Radarr.monitored")
	require.NoError(t, err)
	assert.Equal(t, []int{1, 9}, got)
}

func TestResolveExplainsUnknownNames(t *testing.T) {
	env := testRuleEnv("plex")
	_, err := env.resolve("Tautulli.viewCount")
	assert.ErrorContains(t, err, "only the apps it is connected to")
	_, err = env.resolve("Plex.nope")
	assert.ErrorContains(t, err, `Maintainerr has no Plex property named "nope"`)
}

func TestRuleDataTypeFollowsTheLibrary(t *testing.T) {
	movies := map[string]any{"type": "movie"}
	shows := map[string]any{"type": "show"}
	got, err := ruleDataType(&curationv1alpha1.MaintainerrRuleGroup{}, movies)
	require.NoError(t, err)
	assert.Equal(t, "movie", got)
	got, err = ruleDataType(&curationv1alpha1.MaintainerrRuleGroup{}, shows)
	require.NoError(t, err)
	assert.Equal(t, "show", got)
	got, err = ruleDataType(&curationv1alpha1.MaintainerrRuleGroup{DataType: "season"}, shows)
	require.NoError(t, err)
	assert.Equal(t, "season", got)
	_, err = ruleDataType(&curationv1alpha1.MaintainerrRuleGroup{DataType: "episode"}, movies)
	assert.Error(t, err)
	_, err = ruleDataType(&curationv1alpha1.MaintainerrRuleGroup{DataType: "movie"}, shows)
	assert.Error(t, err)
}

// Maintainerr stores these as false where they do not apply, which would make
// the operator rewrite the group on every pass.
func TestBuildRuleGroupRejectsSettingsMaintainerrWouldDrop(t *testing.T) {
	base := func() *curationv1alpha1.MaintainerrRuleGroup {
		return &curationv1alpha1.MaintainerrRuleGroup{
			Name: "g", LibraryName: "TV Shows", ArrAction: "unmonitor", SonarrServerName: "Sonarr",
			Sections: []curationv1alpha1.MaintainerrRuleSection{{Rules: []curationv1alpha1.MaintainerrRule{rule("", "Plex.viewCount", "EQUALS")}}},
		}
	}
	env := testRuleEnv("plex")

	g := base()
	g.CleanupLeftoverFolders = new(true)
	_, _, err := buildRuleGroup(g, env, nil)
	assert.ErrorContains(t, err, "leftover folders")
	assert.Equal(t, failure.InvalidConfig, failure.KindOf(err))

	g = base()
	g.DataType, g.ForceSeerr = "episode", new(true)
	_, _, err = buildRuleGroup(g, env, nil)
	assert.ErrorContains(t, err, "forceSeerr")

	g = base()
	g.ArrAction, g.CleanupLeftoverFolders = "unmonitorDeleteExisting", new(true)
	_, _, err = buildRuleGroup(g, env, nil)
	assert.NoError(t, err)
}

// The server that acts is picked as Maintainerr picks it, and only the
// actions Maintainerr offers for it and the collection type get through.
func TestBuildRuleGroupRunsOnlyActionsMaintainerrOffers(t *testing.T) {
	env := testRuleEnv("plex")
	for _, tc := range []struct {
		library, dataType, action, radarr, sonarr string
		refused                                   string
	}{
		{library: "Movies", action: "delete"},
		{library: "TV Shows", action: "doNothing"},
		{library: "Movies", action: "unmonitor", refused: "can't run arrAction unmonitor on movies through the media server; it runs delete, doNothing"},
		{library: "Movies", action: "changeQualityProfile", radarr: "Radarr"},
		{library: "Movies", action: "unmonitorDeleteExisting", radarr: "Radarr", refused: "can't run arrAction unmonitorDeleteExisting on movies through Radarr"},
		{library: "Movies", action: "delete", sonarr: "Sonarr", refused: "Maintainerr acts on movies through Sonarr, which can't act on them"},
		{library: "Movies", action: "unmonitor", radarr: "Radarr", sonarr: "Sonarr"},
		{library: "TV Shows", action: "unmonitorDeleteExisting", sonarr: "Sonarr"},
		{library: "TV Shows", action: "delete", radarr: "Radarr", refused: "Maintainerr acts on shows through Radarr, which can't act on them"},
		{library: "TV Shows", action: "changeQualityProfile", radarr: "Radarr", sonarr: "Sonarr"},
		{library: "TV Shows", dataType: "season", action: "unmonitorShowIfEmpty", sonarr: "Sonarr"},
		{library: "TV Shows", dataType: "season", action: "changeQualityProfile", sonarr: "Sonarr", refused: "can't run arrAction changeQualityProfile on seasons through Sonarr"},
		{library: "TV Shows", dataType: "episode", action: "unmonitorDeleteAll", sonarr: "Sonarr", refused: "it runs delete, unmonitor, doNothing"},
	} {
		g := &curationv1alpha1.MaintainerrRuleGroup{
			Name: "g", LibraryName: tc.library, DataType: tc.dataType, ArrAction: tc.action,
			RadarrServerName: tc.radarr, SonarrServerName: tc.sonarr,
			Sections: []curationv1alpha1.MaintainerrRuleSection{{Rules: []curationv1alpha1.MaintainerrRule{rule("", "Plex.viewCount", "EQUALS")}}},
		}
		_, _, err := buildRuleGroup(g, env, nil)
		if tc.refused == "" {
			assert.NoError(t, err, "%+v", tc)
			continue
		}
		assert.ErrorContains(t, err, tc.refused, "%+v", tc)
		assert.Equal(t, failure.InvalidConfig, failure.KindOf(err), "%+v", tc)
	}
}

// A quality profile goes to the server that acts, which for a show is Sonarr
// even when the group names a Radarr server too.
func TestBuildRuleGroupSendsTheQualityProfileToTheActingServer(t *testing.T) {
	g := &curationv1alpha1.MaintainerrRuleGroup{
		Name: "g", LibraryName: "TV Shows", ArrAction: "changeQualityProfile", QualityProfileName: "SD",
		RadarrServerName: "Radarr", SonarrServerName: "Sonarr",
		Sections: []curationv1alpha1.MaintainerrRuleSection{{Rules: []curationv1alpha1.MaintainerrRule{rule("", "Plex.viewCount", "EQUALS")}}},
	}
	send, _, err := buildRuleGroup(g, testRuleEnv("plex"), new(7))
	require.NoError(t, err)
	assert.Equal(t, 7, send["sonarrQualityProfileId"])
	assert.Nil(t, send["radarrQualityProfileId"])

	g.LibraryName = "Movies"
	send, _, err = buildRuleGroup(g, testRuleEnv("plex"), new(7))
	require.NoError(t, err)
	assert.Equal(t, 7, send["radarrQualityProfileId"])
	assert.Nil(t, send["sonarrQualityProfileId"])
}

func TestQualityProfileRefusesANameTheServerHoldsTwice(t *testing.T) {
	var asked string
	hc := testnet.ServeApp(t, func(w http.ResponseWriter, r *http.Request) {
		asked = r.URL.Path
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{"id": float64(1), "name": "SD"}, {"id": float64(2), "name": "SD"}, {"id": float64(3), "name": "HD"},
		})
	})
	s := &maintainerrSync{mc: maintainerrclient.NewClient(hc)}
	g := &curationv1alpha1.MaintainerrRuleGroup{
		Name: "g", LibraryName: "Movies", ArrAction: "changeQualityProfile", QualityProfileName: "HD", RadarrServerName: "Radarr",
		Sections: []curationv1alpha1.MaintainerrRuleSection{{Rules: []curationv1alpha1.MaintainerrRule{rule("", "Plex.viewCount", "EQUALS")}}},
	}

	id, err := s.qualityProfile(context.Background(), g, testRuleEnv("plex"))
	require.NoError(t, err)
	assert.Equal(t, 3, *id)
	assert.Equal(t, "/api/servarr/radarr/3/profiles", asked)

	g.QualityProfileName = "SD"
	_, err = s.qualityProfile(context.Background(), g, testRuleEnv("plex"))
	require.EqualError(t, err, `Radarr has 2 qualityProfiles named "SD"`)
	assert.Equal(t, failure.InvalidConfig, failure.KindOf(err))
}

func TestBuildRuleGroupRefusesAServerNameSeveralServersShare(t *testing.T) {
	g := &curationv1alpha1.MaintainerrRuleGroup{
		Name: "g", LibraryName: "Movies", ArrAction: "delete", RadarrServerName: "Twice",
		Sections: []curationv1alpha1.MaintainerrRuleSection{{Rules: []curationv1alpha1.MaintainerrRule{rule("", "Plex.viewCount", "EQUALS")}}},
	}
	_, _, err := buildRuleGroup(g, testRuleEnv("plex"), nil)
	assert.EqualError(t, err, `Maintainerr has 2 Radarr servers named "Twice"`)

	g.RadarrServerName = "Missing"
	_, _, err = buildRuleGroup(g, testRuleEnv("plex"), nil)
	assert.EqualError(t, err, `Maintainerr has no Radarr servers named "Missing"`)
}

func TestBuildRuleGroupNeedsAValueUnlessTheActionTestsExistence(t *testing.T) {
	g := &curationv1alpha1.MaintainerrRuleGroup{
		Name: "g", LibraryName: "Movies", ArrAction: "delete",
		Sections: []curationv1alpha1.MaintainerrRuleSection{{Rules: []curationv1alpha1.MaintainerrRule{
			{FirstValue: "Plex.viewCount", Action: "EQUALS"},
		}}},
	}
	_, _, err := buildRuleGroup(g, testRuleEnv("plex"), nil)
	assert.ErrorContains(t, err, "needs lastValue or customValue")

	g.Sections[0].Rules[0].Action = "EXISTS"
	_, _, err = buildRuleGroup(g, testRuleEnv("plex"), nil)
	assert.NoError(t, err)
}

// What Maintainerr lists after a save must compare equal to what was saved, or
// every pass rewrites the group. Maintainerr reports the group settings under the
// collection, keeps each rule as sent, and returns a UI-saved operator as text.
func TestStoredRuleGroupCoversWhatWasSaved(t *testing.T) {
	g := &curationv1alpha1.MaintainerrRuleGroup{
		Name: "g", LibraryName: "Movies", ArrAction: "delete", RadarrServerName: "Radarr", ActionAfterDays: new(int32(30)),
		Sections: []curationv1alpha1.MaintainerrRuleSection{{Rules: []curationv1alpha1.MaintainerrRule{
			rule("", "Plex.addDate", "BEFORE"), rule("AND", "Plex.viewCount", "EQUALS"),
		}}},
	}
	send, compare, err := buildRuleGroup(g, testRuleEnv("plex"), nil)
	require.NoError(t, err)

	saved := mustJSON(newRuleGroupBody(send)).(map[string]any)
	saved["id"] = 4.0
	listed := mustJSON(storeRuleGroup(saved, nil)).(map[string]any)
	listed["description"] = nil
	rows := listed["rules"].([]any)
	rows[1].(map[string]any)["ruleJson"] = `{"operator":"0","action":2,"firstVal":[0,5],"section":0,"customVal":{"ruleTypeId":0,"value":"0"}}`

	assert.True(t, jsondiff.Covers(storedRuleGroup(listed), mustJSON(compare)))

	rows[0].(map[string]any)["ruleJson"] = `{"operator":null,"action":5,"firstVal":[0,0],"section":0,"customVal":{"ruleTypeId":0,"value":"0"},"lastVal":[0,7]}`
	assert.False(t, jsondiff.Covers(storedRuleGroup(listed), mustJSON(compare)),
		"a value added to a rule in Maintainerr's UI must count as a difference")
}

func TestRuleGroupUpdateKeepsWhatTheResourceLeavesOut(t *testing.T) {
	g := &curationv1alpha1.MaintainerrRuleGroup{
		Name: "g", LibraryName: "Movies", ArrAction: "delete", RadarrServerName: "Radarr", ActionAfterDays: new(int32(30)),
		Sections: []curationv1alpha1.MaintainerrRuleSection{{Rules: []curationv1alpha1.MaintainerrRule{
			rule("", "Plex.addDate", "BEFORE"),
		}}},
	}
	send, _, err := buildRuleGroup(g, testRuleEnv("plex"), nil)
	require.NoError(t, err)
	current := map[string]any{
		"id": 4.0, "name": "g", "description": "made in the UI", "isActive": false, "ruleHandlerCronSchedule": "0 3 * * *",
		"listExclusions": true, "tagInArr": true,
		"collection": map[string]any{"visibleOnHome": true, "deleteAfterDays": 10.0},
	}

	body := overlayRuleGroup(current, send)

	assert.Equal(t, "made in the UI", body["description"])
	assert.Equal(t, false, body["isActive"])
	assert.Equal(t, "0 3 * * *", body["ruleHandlerCronSchedule"])
	assert.Equal(t, true, body["listExclusions"])
	assert.Equal(t, true, body["tagInArr"])
	assert.Equal(t, map[string]any{"visibleOnHome": true, "deleteAfterDays": int32(30)}, body["collection"])

	created := newRuleGroupBody(send)
	assert.Equal(t, true, created["isActive"], "a new group is active")
	assert.Equal(t, false, created["listExclusions"])
}

func TestRuleGroupClearsTheDescriptionAndScheduleSetEmpty(t *testing.T) {
	g := &curationv1alpha1.MaintainerrRuleGroup{
		Name: "g", LibraryName: "Movies", ArrAction: "delete", RadarrServerName: "Radarr",
		Description: new(""), Schedule: new(""),
		Sections: []curationv1alpha1.MaintainerrRuleSection{{Rules: []curationv1alpha1.MaintainerrRule{
			rule("", "Plex.addDate", "BEFORE"),
		}}},
	}
	send, compare, err := buildRuleGroup(g, testRuleEnv("plex"), nil)
	require.NoError(t, err)
	saved := mustJSON(newRuleGroupBody(send)).(map[string]any)
	saved["id"], saved["description"], saved["ruleHandlerCronSchedule"] = 4.0, "made in the UI", "0 3 * * *"
	current := storedRuleGroup(mustJSON(storeRuleGroup(saved, nil)).(map[string]any))
	require.False(t, jsondiff.Covers(current, mustJSON(compare)))

	body := mustJSON(overlayRuleGroup(current, send)).(map[string]any)

	assert.Empty(t, body["description"])
	assert.Contains(t, body, "ruleHandlerCronSchedule")
	assert.Nil(t, body["ruleHandlerCronSchedule"])
	stored := storedRuleGroup(mustJSON(storeRuleGroup(body, nil)).(map[string]any))
	assert.True(t, jsondiff.Covers(stored, mustJSON(compare)), "the next pass must not write the group again")
}

// Maintainerr 3.34 reads a save without additionalArrSettingsIds as none, so an
// update carries over the servers chosen in its UI. Older releases list no
// such setting, and the update leaves it out.
func TestRuleGroupUpdateKeepsAdditionalServers(t *testing.T) {
	g := &curationv1alpha1.MaintainerrRuleGroup{
		Name: "g", LibraryName: "Movies", ArrAction: "delete", RadarrServerName: "Radarr",
		Sections: []curationv1alpha1.MaintainerrRuleSection{{Rules: []curationv1alpha1.MaintainerrRule{
			rule("", "Plex.addDate", "BEFORE"),
		}}},
	}
	send, _, err := buildRuleGroup(g, testRuleEnv("plex"), nil)
	require.NoError(t, err)
	listed := map[string]any{
		"id": 4.0, "name": "g", "collection": map[string]any{"radarrSettingsId": 3.0, "additionalArrSettingsIds": []any{7.0}},
	}

	body := overlayRuleGroup(storedRuleGroup(listed), send)
	assert.Equal(t, []any{7.0}, body["additionalArrSettingsIds"])

	delete(listed["collection"].(map[string]any), "additionalArrSettingsIds")
	body = overlayRuleGroup(storedRuleGroup(listed), send)
	assert.NotContains(t, body, "additionalArrSettingsIds")
}
