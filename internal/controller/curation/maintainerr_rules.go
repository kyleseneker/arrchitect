package curation

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"

	curationv1alpha1 "github.com/kyleseneker/arrchitect/api/curation/v1alpha1"
	maintainerrclient "github.com/kyleseneker/arrchitect/internal/client/maintainerr"
	"github.com/kyleseneker/arrchitect/internal/engine"
	"github.com/kyleseneker/arrchitect/internal/failure"
	"github.com/kyleseneker/arrchitect/internal/httpapi"
	"github.com/kyleseneker/arrchitect/internal/jsondiff"
)

// The collection types Maintainerr stores for a rule group.
const (
	dataMovie   = "movie"
	dataShow    = "show"
	dataSeason  = "season"
	dataEpisode = "episode"
)

// maintainerrActions are the actions Maintainerr runs, by the server that acts
// and the collection type, as in its SERVARR_ACTIONS. A server of the other
// kind can't act at all.
var maintainerrActions = map[maintainerrclient.Arr]map[string][]string{
	maintainerrclient.Radarr: {
		dataMovie: {"delete", "unmonitorDeleteAll", "unmonitor", "doNothing", "changeQualityProfile"},
	},
	maintainerrclient.Sonarr: {
		dataShow:    {"delete", "unmonitorDeleteAll", "unmonitorDeleteExisting", "unmonitor", "doNothing", "changeQualityProfile"},
		dataSeason:  {"delete", "deleteShowIfEmpty", "unmonitorDeleteExisting", "unmonitor", "unmonitorShowIfEmpty", "doNothing"},
		dataEpisode: {"delete", "unmonitor", "doNothing"},
	},
}

// mediaServerActions are what Maintainerr runs when no server acts.
var mediaServerActions = []string{"delete", "doNothing"}

// The rule applications that stand for the media server. Maintainerr routes all
// of them to the configured server but keeps the property id, and the ids differ
// between servers, so a property of the wrong server reads something else.
var maintainerrMediaServerApps = []string{"plex", "jellyfin", "emby"}

// The group settings Maintainerr takes at the top level of a save but reports
// under the group's collection.
var maintainerrGroupFieldsOnCollection = []string{
	"arrAction", "listExclusions", "cleanupLeftoverFolders", "forceSeerr", "forceOmbi",
	"tautulliWatchedPercentOverride", "radarrSettingsId", "sonarrSettingsId", "sportarrSettingsId",
	"radarrQualityProfileId", "sonarrQualityProfileId", "sportarrQualityProfileId", "tagInArr",
	"keepInMaintainerrOnly", "additionalArrSettingsIds",
}

// The collection settings a save takes under "collection".
var maintainerrCollectionFields = []string{
	"visibleOnRecommended", "visibleOnHome", "deleteAfterDays", "manualCollection",
	"manualCollectionName", "keepLogsForMonths", "sortTitle", "mediaServerSort", "overlayEnabled",
	"overlayTemplateId",
}

// ruleEnv is what rule groups are resolved against.
type ruleEnv struct {
	mediaServer   string
	apps          map[string]ruleApp
	libraries     []map[string]any
	servers       map[maintainerrclient.Arr]engine.NamedIDs
	notifications engine.NamedIDs
}

type ruleApp struct {
	id    int
	props map[string][]ruleProp
}

type ruleProp struct {
	id         int
	deprecated bool
}

func (s *maintainerrSync) ruleGroups(
	ctx context.Context, groups []curationv1alpha1.MaintainerrRuleGroup, servers map[maintainerrclient.Arr]engine.NamedIDs,
	notifications engine.NamedIDs,
) []error {
	// Rule groups resolve against the media server, the Sonarr and Radarr
	// servers and the notifications configured before them. When observe mode
	// has found one of those differing, a group that cannot be resolved is
	// counted as differing too, not as a failure: on a fresh Maintainerr nothing
	// it refers to exists yet. Any other difference doesn't excuse it.
	unresolvable := s.Observe && slices.ContainsFunc(s.Drift(), func(d string) bool {
		kind, _, _ := strings.Cut(d, "(")
		return slices.Contains([]string{"mediaServer", string(maintainerrclient.Sonarr), string(maintainerrclient.Radarr), notificationsKind}, kind)
	})
	fail := func(err error) []error {
		if unresolvable {
			for i := range groups {
				s.RecordDrift(ruleGroupsKind, groups[i].Name)
			}
			return nil
		}
		return []error{fmt.Errorf("ruleGroups: %w", err)}
	}
	// Read after the media server and the other apps are configured: rule
	// properties exist only for configured apps.
	settings, err := s.mc.GetSettings(ctx)
	if err != nil {
		return fail(fmt.Errorf("reading settings: %w", err))
	}
	constants, err := s.mc.RuleConstants(ctx)
	if err != nil {
		return fail(fmt.Errorf("reading rule properties: %w", err))
	}
	libraries, err := s.mc.ListLibraries(ctx)
	if err != nil {
		return fail(fmt.Errorf("listing media server libraries: %w", err))
	}
	stored, err := s.mc.ListRuleGroups(ctx)
	if err != nil {
		return fail(fmt.Errorf("listing rule groups: %w", err))
	}
	mediaServer, _ := settings["media_server_type"].(string)
	env := ruleEnv{
		mediaServer: mediaServer, apps: ruleApps(constants), libraries: libraries, servers: servers,
		notifications: notifications,
	}

	var errs []error
	for i := range groups {
		err := s.ruleGroup(ctx, &groups[i], env, stored)
		switch {
		case err == nil:
		case unresolvable:
			s.RecordDrift(ruleGroupsKind, groups[i].Name)
		default:
			errs = append(errs, fmt.Errorf("%s(%s): %w", ruleGroupsKind, groups[i].Name, err))
		}
	}
	return errs
}

func (s *maintainerrSync) ruleGroup(
	ctx context.Context, g *curationv1alpha1.MaintainerrRuleGroup, env ruleEnv, stored []map[string]any,
) error {
	profile, err := s.qualityProfile(ctx, g, env)
	if err != nil {
		return err
	}
	send, compare, err := buildRuleGroup(g, env, profile)
	if err != nil {
		return err
	}

	match, _, err := engine.One(stored, engine.Field("name"), g.Name, "maintainerr", ruleGroupsKind)
	if err != nil {
		return err
	}
	if match == nil {
		body := newRuleGroupBody(send)
		create := s.created(ruleGroupsKind, g.Name, func() error { return s.mc.CreateRuleGroup(ctx, body) })
		return s.ApplyChange(engine.Describe(ruleGroupsKind, g.Name, engine.Create, nil, body, false), create)
	}

	current := storedRuleGroup(match)
	if jsondiff.Covers(current, mustJSON(compare)) {
		return nil
	}
	// An update deletes and recreates every rule and writes a collection log
	// entry, so it is sent only when something differs.
	updated := overlayRuleGroup(current, send)
	return s.ApplyPatch(ruleGroupsKind, g.Name, current, updated, func() error { return s.mc.UpdateRuleGroup(ctx, updated) })
}

// qualityProfile resolves the profile changeQualityProfile switches to, in the
// server the group acts through.
func (s *maintainerrSync) qualityProfile(
	ctx context.Context, g *curationv1alpha1.MaintainerrRuleGroup, env ruleEnv,
) (*int, error) {
	if g.ArrAction != "changeQualityProfile" {
		if g.QualityProfileName != "" {
			return nil, failure.InvalidConfig.Errorf("qualityProfileName is used only by arrAction changeQualityProfile")
		}
		return nil, nil
	}
	if g.QualityProfileName == "" {
		return nil, failure.InvalidConfig.Errorf("arrAction changeQualityProfile needs qualityProfileName")
	}
	_, dataType, err := groupDataType(g, env)
	if err != nil {
		return nil, err
	}
	if err := checkArrAction(g, dataType); err != nil {
		return nil, err
	}
	kind, name := actingServer(g, dataType)
	id, err := oneNamed(env.servers[kind], httpapi.AppName(string(kind))+" servers", name)
	if err != nil {
		return nil, err
	}
	profiles, err := s.mc.QualityProfiles(ctx, kind, id)
	if err != nil {
		return nil, fmt.Errorf("listing %s quality profiles: %w", httpapi.AppName(string(kind)), err)
	}
	profile, found, err := engine.One(profiles, engine.Field("name"), g.QualityProfileName, string(kind), "qualityProfiles")
	if err != nil {
		return nil, err
	}
	if pid, ok := profile["id"].(float64); found && ok {
		n := int(pid)
		return &n, nil
	}
	return nil, failure.ReferenceNotFound.Errorf("%s server %q has no quality profile named %q", httpapi.AppName(string(kind)), name, g.QualityProfileName)
}

// buildRuleGroup renders a rule group as Maintainerr saves it (send) and the
// subset of what Maintainerr stores that it has to match (compare). They differ
// only in the rules: compare names every optional rule key, so a value added in
// Maintainerr's UI counts as a difference.
func buildRuleGroup(
	g *curationv1alpha1.MaintainerrRuleGroup, env ruleEnv, qualityProfile *int,
) (send, compare map[string]any, err error) {
	library, dataType, err := groupDataType(g, env)
	if err != nil {
		return nil, nil, err
	}
	action := slices.Index(maintainerrclient.ArrActions, g.ArrAction)
	if action < 0 {
		return nil, nil, failure.InvalidConfig.Errorf("unknown arrAction %q", g.ArrAction)
	}
	if err := checkArrAction(g, dataType); err != nil {
		return nil, nil, err
	}
	if isTrue(g.CleanupLeftoverFolders) && !leftoverCleanupAllowed(dataType, g.ArrAction) {
		return nil, nil, failure.InvalidConfig.Errorf("Maintainerr does not clean up leftover folders for %s on %s; "+
			"it would store cleanupLeftoverFolders as false", g.ArrAction, dataType)
	}
	if isTrue(g.ForceSeerr) && dataType == dataEpisode {
		return nil, nil, failure.InvalidConfig.Errorf("Maintainerr does not support forceSeerr for episodes; it would store it as false")
	}
	radarr, err := serverID(env, maintainerrclient.Radarr, g.RadarrServerName)
	if err != nil {
		return nil, nil, err
	}
	sonarr, err := serverID(env, maintainerrclient.Sonarr, g.SonarrServerName)
	if err != nil {
		return nil, nil, err
	}
	sendRules, compareRules, err := buildRules(g.Sections, env)
	if err != nil {
		return nil, nil, err
	}

	collection := map[string]any{}
	setDeclared(collection, "visibleOnHome", g.VisibleOnHome)
	setDeclared(collection, "visibleOnRecommended", g.VisibleOnRecommended)
	// Maintainerr keeps the stored value when a save leaves deleteAfterDays out
	// or null, so it can only be managed while it is set.
	if g.ActionAfterDays != nil {
		collection["deleteAfterDays"] = *g.ActionAfterDays
	}
	var radarrProfile, sonarrProfile any
	if qualityProfile != nil {
		if kind, _ := actingServer(g, dataType); kind == maintainerrclient.Radarr {
			radarrProfile = *qualityProfile
		} else {
			sonarrProfile = *qualityProfile
		}
	}
	send = map[string]any{
		"name": g.Name, "libraryId": library["id"], "dataType": dataType, "useRules": true, "arrAction": action,
		"radarrSettingsId": radarr, "sonarrSettingsId": sonarr,
		"radarrQualityProfileId": radarrProfile, "sonarrQualityProfileId": sonarrProfile,
		"collection": collection, "rules": sendRules,
	}
	if g.Description != nil {
		send["description"] = *g.Description
	}
	if g.Schedule != nil {
		send["ruleHandlerCronSchedule"] = nil
		if *g.Schedule != "" {
			send["ruleHandlerCronSchedule"] = *g.Schedule
		}
	}
	setDeclared(send, "isActive", g.Active)
	setDeclared(send, "listExclusions", g.ListExclusions)
	setDeclared(send, "cleanupLeftoverFolders", g.CleanupLeftoverFolders)
	setDeclared(send, "forceSeerr", g.ForceSeerr)
	setDeclared(send, "tagInArr", g.TagInArr)
	setDeclared(send, "keepInMaintainerrOnly", g.KeepInMaintainerrOnly)
	if g.NotificationNames != nil {
		if send["notifications"], err = notificationIDs(g.NotificationNames, env.notifications); err != nil {
			return nil, nil, err
		}
	}
	compare = maps.Clone(send)
	compare["rules"] = compareRules
	return send, compare, nil
}

// buildRules flattens sections into Maintainerr's rule list, where the first
// rule of each later section carries the operator that joins the section.
func buildRules(sections []curationv1alpha1.MaintainerrRuleSection, env ruleEnv) (send, compare []any, err error) {
	for si, section := range sections {
		if (si == 0) != (section.Operator == "") {
			return nil, nil, failure.InvalidConfig.Errorf("sections[%d]: %s", si, operatorPlacement("section", si))
		}
		for ri, rule := range section.Rules {
			at := fmt.Sprintf("sections[%d].rules[%d]", si, ri)
			if (ri == 0) != (rule.Operator == "") {
				return nil, nil, failure.InvalidConfig.Errorf("%s: %s", at, operatorPlacement("rule in a section", ri))
			}
			var operator any
			switch {
			case ri > 0:
				operator = slices.Index(maintainerrclient.Operators, rule.Operator)
			case si > 0:
				operator = slices.Index(maintainerrclient.Operators, section.Operator)
			}
			s, c, err := buildRule(rule, si, operator, env)
			if err != nil {
				return nil, nil, fmt.Errorf("%s: %w", at, err)
			}
			send, compare = append(send, s), append(compare, c)
		}
	}
	return send, compare, nil
}

func operatorPlacement(what string, index int) string {
	if index == 0 {
		return "the first " + what + " takes no operator"
	}
	return "operator is required on every " + what + " after the first"
}

func buildRule(rule curationv1alpha1.MaintainerrRule, section int, operator any, env ruleEnv) (send, compare map[string]any, err error) {
	action := slices.Index(maintainerrclient.Comparisons, rule.Action)
	if action < 0 {
		return nil, nil, failure.InvalidConfig.Errorf("unknown action %q", rule.Action)
	}
	first, err := env.resolve(rule.FirstValue)
	if err != nil {
		return nil, nil, err
	}
	send = map[string]any{"operator": operator, "action": action, "firstVal": first, "section": section}
	compare = map[string]any{
		"operator": operator, "action": action, "firstVal": first, "section": section,
		"lastVal": nil, "customVal": nil, "arrDiskPath": nil, "username": nil,
	}
	needsValue := rule.Action != "EXISTS" && rule.Action != "NOT_EXISTS"
	switch {
	case rule.LastValue != "" && rule.CustomValue != (curationv1alpha1.MaintainerrCustomValue{}):
		return nil, nil, failure.InvalidConfig.Errorf("set lastValue or customValue, not both")
	case rule.LastValue != "":
		last, err := env.resolve(rule.LastValue)
		if err != nil {
			return nil, nil, err
		}
		send["lastVal"], compare["lastVal"] = last, last
	case rule.CustomValue != (curationv1alpha1.MaintainerrCustomValue{}):
		custom, err := customValue(&rule.CustomValue)
		if err != nil {
			return nil, nil, err
		}
		send["customVal"], compare["customVal"] = custom, custom
	case needsValue:
		return nil, nil, failure.InvalidConfig.Errorf("%s needs lastValue or customValue", rule.Action)
	}
	if rule.ArrDiskPath != "" {
		send["arrDiskPath"], compare["arrDiskPath"] = rule.ArrDiskPath, rule.ArrDiskPath
	}
	if rule.Username != "" {
		send["username"], compare["username"] = rule.Username, rule.Username
	}
	return send, compare, nil
}

// customValue converts a literal as Maintainerr's rule YAML import does:
// custom_days becomes seconds, and booleans become "1" and "0".
func customValue(cv *curationv1alpha1.MaintainerrCustomValue) (map[string]any, error) {
	value := cv.Value.String()
	number := func() (float64, error) {
		n, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return 0, failure.InvalidConfig.Errorf("customValue %q is not a number", value)
		}
		return n, nil
	}
	var typeID int
	switch cv.Type {
	case "number":
		if _, err := number(); err != nil {
			return nil, err
		}
	case "custom_days":
		days, err := number()
		if err != nil {
			return nil, err
		}
		value = strconv.FormatFloat(days*86400, 'f', -1, 64)
	case "date":
		typeID = 1
	case "text":
		typeID = 2
	case "boolean":
		typeID = 3
		switch value {
		case "true":
			value = "1"
		case "false":
			value = "0"
		default:
			return nil, failure.InvalidConfig.Errorf("boolean customValue must be \"true\" or \"false\", not %q", value)
		}
	case "text_list":
		typeID = 4
	default:
		return nil, failure.InvalidConfig.Errorf("unknown customValue type %q", cv.Type)
	}
	return map[string]any{"ruleTypeId": typeID, "value": value}, nil
}

// resolve turns Application.property into Maintainerr's [application, property] ids.
func (env ruleEnv) resolve(identifier string) ([]int, error) {
	appName, propName, ok := strings.Cut(identifier, ".")
	if !ok {
		return nil, failure.InvalidConfig.Errorf("%q is not Application.property", identifier)
	}
	appKey := strings.ToLower(appName)
	if slices.Contains(maintainerrMediaServerApps, appKey) && appKey != env.mediaServer {
		server := httpapi.AppName(env.mediaServer)
		if server == "" {
			server = "not set"
		}
		return nil, failure.InvalidConfig.Errorf("%s reads %s, but Maintainerr's media server is %s", identifier, appName, server)
	}
	app, ok := env.apps[appKey]
	if !ok {
		return nil, failure.ReferenceNotFound.Errorf("Maintainerr lists no application %q; it lists only the apps it is connected to", appName)
	}
	candidates := app.props[strings.ToLower(propName)]
	if len(candidates) == 0 {
		return nil, failure.InvalidConfig.Errorf("Maintainerr has no %s property named %q", appName, propName)
	}
	chosen := candidates[0]
	for _, p := range candidates {
		if !p.deprecated {
			chosen = p
			break
		}
	}
	return []int{app.id, chosen.id}, nil
}

// ruleApps indexes /api/rules/constants by lowercase application and property name.
func ruleApps(constants map[string]any) map[string]ruleApp {
	apps := map[string]ruleApp{}
	list, _ := constants["applications"].([]any)
	for _, raw := range list {
		a, _ := raw.(map[string]any)
		name, _ := a["name"].(string)
		id, ok := a["id"].(float64)
		if name == "" || !ok {
			continue
		}
		app := ruleApp{id: int(id), props: map[string][]ruleProp{}}
		props, _ := a["props"].([]any)
		for _, rawProp := range props {
			p, _ := rawProp.(map[string]any)
			propName, _ := p["name"].(string)
			propID, ok := p["id"].(float64)
			if propName == "" || !ok {
				continue
			}
			human, _ := p["humanName"].(string)
			key := strings.ToLower(propName)
			app.props[key] = append(app.props[key], ruleProp{
				id: int(propID), deprecated: strings.Contains(strings.ToLower(human), "(deprecated)"),
			})
		}
		apps[strings.ToLower(name)] = app
	}
	return apps
}

func findLibrary(libraries []map[string]any, title string) (map[string]any, error) {
	match, found, err := engine.One(libraries, engine.Field("title"), title, "the media server", "libraries")
	if err != nil {
		return nil, err
	}
	if !found {
		titles := make([]string, 0, len(libraries))
		for _, lib := range libraries {
			t, _ := lib["title"].(string)
			titles = append(titles, t)
		}
		return nil, failure.ReferenceNotFound.Errorf("the media server has no library named %q (it has %s)", title, strings.Join(titles, ", "))
	}
	return match, nil
}

// groupDataType finds a group's library and the collection type Maintainerr
// stores for it.
func groupDataType(g *curationv1alpha1.MaintainerrRuleGroup, env ruleEnv) (map[string]any, string, error) {
	library, err := findLibrary(env.libraries, g.LibraryName)
	if err != nil {
		return nil, "", err
	}
	dataType, err := ruleDataType(g, library)
	return library, dataType, err
}

// ruleDataType is the collection type Maintainerr stores: always movie for a
// movie library, and the group's dataType (show by default) otherwise.
func ruleDataType(g *curationv1alpha1.MaintainerrRuleGroup, library map[string]any) (string, error) {
	if library["type"] == dataMovie {
		if g.DataType != "" && g.DataType != dataMovie {
			return "", failure.InvalidConfig.Errorf("library %q holds movies, so dataType must be movie", g.LibraryName)
		}
		return dataMovie, nil
	}
	switch g.DataType {
	case "":
		return dataShow, nil
	case dataMovie:
		return "", failure.InvalidConfig.Errorf("library %q holds shows, so dataType cannot be movie", g.LibraryName)
	}
	return g.DataType, nil
}

// actingServer is the server a group's action runs through, picked in
// Maintainerr's order: Radarr first for movies, Sonarr first for the rest.
// It is empty when the media server acts.
func actingServer(g *curationv1alpha1.MaintainerrRuleGroup, dataType string) (maintainerrclient.Arr, string) {
	servers := []struct {
		kind maintainerrclient.Arr
		name string
	}{{maintainerrclient.Sonarr, g.SonarrServerName}, {maintainerrclient.Radarr, g.RadarrServerName}}
	if dataType == dataMovie {
		slices.Reverse(servers)
	}
	for _, s := range servers {
		if s.name != "" {
			return s.kind, s.name
		}
	}
	return "", ""
}

// checkArrAction refuses an action Maintainerr can't run on the group's
// collection type through the server that acts. Maintainerr 3.34 refuses such a
// group on save, and older releases store it but never run its action.
func checkArrAction(g *curationv1alpha1.MaintainerrRuleGroup, dataType string) error {
	kind, _ := actingServer(g, dataType)
	allowed, through := mediaServerActions, "the media server"
	if kind != "" {
		allowed, through = maintainerrActions[kind][dataType], httpapi.AppName(string(kind))
	}
	switch {
	case slices.Contains(allowed, g.ArrAction):
		return nil
	case len(allowed) == 0:
		return failure.InvalidConfig.Errorf("Maintainerr acts on %ss through %s, which can't act on them", dataType, through)
	}
	return failure.InvalidConfig.Errorf("Maintainerr can't run arrAction %s on %ss through %s; it runs %s",
		g.ArrAction, dataType, through, strings.Join(allowed, ", "))
}

// leftoverCleanupAllowed mirrors Maintainerr's leftoverCleanupScope: the action
// and media type combinations that can leave a folder behind.
func leftoverCleanupAllowed(dataType, action string) bool {
	switch action {
	case "unmonitorDeleteAll":
		return dataType == dataMovie || dataType == dataShow
	case "unmonitorDeleteExisting":
		return dataType == dataShow || dataType == dataSeason
	case "delete", "deleteShowIfEmpty":
		return dataType == dataSeason
	}
	return false
}

func serverID(env ruleEnv, kind maintainerrclient.Arr, name string) (any, error) {
	if name == "" {
		return nil, nil
	}
	return oneNamed(env.servers[kind], httpapi.AppName(string(kind))+" servers", name)
}

// oneNamed returns the ID of the single item named name, refusing a name that
// matches none or several.
func oneNamed(ids engine.NamedIDs, what, name string) (int, error) {
	id, found, err := ids.Find(name)
	switch {
	case err != nil:
		return 0, engine.Duplicated("maintainerr", what, name, len(ids[name]))
	case !found:
		return 0, failure.ReferenceNotFound.Errorf("Maintainerr has no %s named %q", what, name)
	}
	return id, nil
}

// storedRuleGroup reshapes a rule group as Maintainerr lists it into the shape a
// save takes, keeping the settings the CR does not manage so an update carries
// them over.
func storedRuleGroup(g map[string]any) map[string]any {
	col, _ := g["collection"].(map[string]any)
	description, _ := g["description"].(string)
	schedule := g["ruleHandlerCronSchedule"]
	if schedule == "" {
		schedule = nil
	}
	body := map[string]any{
		"id": g["id"], "name": g["name"], "description": description, "libraryId": g["libraryId"],
		"dataType": g["dataType"], "isActive": g["isActive"], "useRules": g["useRules"],
		"ruleHandlerCronSchedule": schedule,
	}
	// A setting newer than the running Maintainerr is left out, not sent as null.
	for _, k := range maintainerrGroupFieldsOnCollection {
		if v, ok := col[k]; ok {
			body[k] = v
		}
	}
	collection := map[string]any{}
	for _, k := range maintainerrCollectionFields {
		if v, ok := col[k]; ok {
			collection[k] = v
		}
	}
	body["collection"] = collection

	notifications := []any{}
	agents, _ := g["notifications"].([]any)
	for _, raw := range agents {
		if agent, ok := raw.(map[string]any); ok && agent["id"] != nil {
			notifications = append(notifications, map[string]any{"id": agent["id"]})
		}
	}
	slices.SortFunc(notifications, func(a, b any) int {
		ai, _ := a.(map[string]any)["id"].(float64)
		bi, _ := b.(map[string]any)["id"].(float64)
		return cmp.Compare(ai, bi)
	})
	body["notifications"] = notifications
	body["rules"] = storedRules(g["rules"])
	return body
}

// storedRules returns the rules as they were saved. Maintainerr keeps each one
// as the JSON it was sent, in rows that are recreated in order on every save.
func storedRules(raw any) []any {
	rows, _ := raw.([]any)
	type row struct {
		id   float64
		rule any
	}
	parsed := make([]row, 0, len(rows))
	for _, r := range rows {
		m, _ := r.(map[string]any)
		text, _ := m["ruleJson"].(string)
		var rule any
		if json.Unmarshal([]byte(text), &rule) != nil {
			rule = text
		}
		id, _ := m["id"].(float64)
		parsed = append(parsed, row{id: id, rule: rule})
	}
	sort.SliceStable(parsed, func(i, j int) bool { return parsed[i].id < parsed[j].id })
	rules := make([]any, 0, len(parsed))
	for _, r := range parsed {
		rules = append(rules, r.rule)
	}
	return rules
}

// overlayRuleGroup is the update for a stored group: the stored settings with
// the managed ones over them.
func overlayRuleGroup(current, send map[string]any) map[string]any {
	body := maps.Clone(current)
	for k, v := range send {
		if k == "collection" {
			continue
		}
		body[k] = v
	}
	collection := map[string]any{}
	if c, ok := current["collection"].(map[string]any); ok {
		maps.Copy(collection, c)
	}
	maps.Copy(collection, send["collection"].(map[string]any))
	body["collection"] = collection
	return body
}

// newRuleGroupBody is the save for a new group, with Maintainerr's defaults for
// what the CR does not manage.
func newRuleGroupBody(send map[string]any) map[string]any {
	body := map[string]any{
		"description": "", "isActive": true, "ruleHandlerCronSchedule": nil, "listExclusions": false,
		"cleanupLeftoverFolders": false, "forceSeerr": false, "tagInArr": false, "keepInMaintainerrOnly": false,
		"notifications": []any{},
	}
	maps.Copy(body, send)
	collection := map[string]any{
		"manualCollection": false, "manualCollectionName": "", "keepLogsForMonths": 6,
		"visibleOnHome": false, "visibleOnRecommended": false,
	}
	maps.Copy(collection, send["collection"].(map[string]any))
	body["collection"] = collection
	return body
}

func isTrue(b *bool) bool { return b != nil && *b }

func setDeclared(m map[string]any, key string, value *bool) {
	if value != nil {
		m[key] = *value
	}
}

// mustJSON round-trips a value through JSON so it compares like a decoded
// response: numbers as float64, slices as []any.
func mustJSON(v any) any {
	raw, err := json.Marshal(v)
	if err != nil {
		return v
	}
	var out any
	if json.Unmarshal(raw, &out) != nil {
		return v
	}
	return out
}
