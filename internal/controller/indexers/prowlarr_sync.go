package indexers

import (
	"context"
	"fmt"
	"slices"
	"strings"

	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	indexersv1alpha1 "github.com/kyleseneker/arrchitect/api/indexers/v1alpha1"
	"github.com/kyleseneker/arrchitect/internal/engine"
	"github.com/kyleseneker/arrchitect/internal/failure"
	"github.com/kyleseneker/arrchitect/internal/httpapi"
	"github.com/kyleseneker/arrchitect/internal/provider"
)

// ProwlarrDefinition returns the AppDefinition for Prowlarr.
func ProwlarrDefinition() engine.AppDefinition {
	return engine.AppDefinition{
		HealthPath: "/api/v1/system/status",
		Resources: []engine.ResourceEndpoint{
			// Tags first, since other resources reference tag IDs.
			{Name: "tags", Path: "/api/v1/tag", MatchField: "label", Policy: engine.CreateOrUpdate},
			{Name: "appProfiles", Path: "/api/v1/appprofile", MatchField: "name", Policy: engine.CreateOrUpdate},
			{
				Name: "applications", Path: "/api/v1/applications", MatchField: "name", Policy: engine.CreateOrUpdate, Prunable: true,
				CreateDefaults: map[string]any{"fields": []any{}, "tags": []any{}},
			},
			{
				Name: "indexers", Path: "/api/v1/indexer", MatchField: "name", Policy: engine.CreateOrUpdate, Prunable: true,
				CreateDefaults: map[string]any{"enable": true, "fields": []any{}, "tags": []any{}},
			},
			{
				Name: "proxies", Path: "/api/v1/indexerproxy", MatchField: "name", Policy: engine.CreateOrUpdate, Prunable: true,
				CreateDefaults: map[string]any{"tags": []any{}},
			},
			{
				Name: "downloadClients", Path: "/api/v1/downloadclient", MatchField: "name", Policy: engine.CreateOrUpdate, Prunable: true,
				CreateDefaults: map[string]any{"enable": true, "fields": []any{}, "categories": []any{}, "tags": []any{}},
			},
			{
				Name: "notifications", Path: "/api/v1/notification", MatchField: "name", Policy: engine.CreateOrUpdate, Prunable: true,
				CreateDefaults: map[string]any{"fields": []any{}, "tags": []any{}},
			},
		},
	}
}

// prowlarrApplication is an application to sync indexers to, with the Secret values
// its payload carries: apiKey, authUsername and authPassword, by field name.
type prowlarrApplication struct {
	indexersv1alpha1.ProwlarrApplication
	Secrets map[string]string
}

// prowlarrProxy is an indexer proxy with its username and password, by field name.
type prowlarrProxy struct {
	indexersv1alpha1.ProwlarrProxy
	Credentials map[string]string
}

// prowlarrDownloadClient is a download client with its appRef followed and
// its connection's credentials read.
type prowlarrDownloadClient struct {
	indexersv1alpha1.ProwlarrDownloadClient
	Connection provider.DownloadClientConnection
}

// prowlarrOptions holds all the inputs needed to reconcile Prowlarr.
type prowlarrOptions struct {
	Tags            []commonv1alpha1.Tag
	AppProfiles     []indexersv1alpha1.ProwlarrAppProfile
	Applications    []prowlarrApplication
	Indexers        []indexersv1alpha1.ProwlarrIndexer
	Proxies         []prowlarrProxy
	DownloadClients []prowlarrDownloadClient
	Notifications   []commonv1alpha1.Notification
	// schemas are Prowlarr's schema listings by provider kind.
	schemas map[string][]map[string]any
}

// prowlarrStages are the kinds in the order they're written: every kind but app
// profiles names tags, and indexers name app profiles.
var prowlarrStages = [][]string{
	{"tags", "appProfiles"},
	{"applications", "indexers", "proxies", "downloadClients", "notifications"},
}

// reconcileProwlarr writes the options to Prowlarr. A kind that names a tag or app
// profile Prowlarr lacks is left out and reported; the rest still syncs.
func reconcileProwlarr(ctx context.Context, client *httpapi.HTTPClient, opts prowlarrOptions, pass *engine.Pass) []error {
	opts = opts.withSchemas(ctx, client)
	problems := opts.checkProviders()
	var plannedTags []string
	if pass.Observe {
		for _, t := range opts.Tags {
			plannedTags = append(plannedTags, t.Label)
		}
	}
	return append(problems, engine.Stages{
		Order: prowlarrStages, Builders: opts.builders(ctx, client, pass.Observe),
		TagPath: "/api/v1/tag", PlannedTags: plannedTags,
	}.Reconcile(ctx, client, ProwlarrDefinition(), pass)...)
}

// withSchemas reads Prowlarr's schema for download clients and notifications
// once, when the resource declares any.
func (o prowlarrOptions) withSchemas(ctx context.Context, client *httpapi.HTTPClient) prowlarrOptions {
	o.schemas = map[string][]map[string]any{}
	if len(o.DownloadClients) > 0 {
		o.schemas["downloadclient"] = provider.FetchSchema(ctx, client, "/api/v1/downloadclient/schema")
	}
	if len(o.Notifications) > 0 {
		o.schemas["notification"] = provider.FetchSchema(ctx, client, "/api/v1/notification/schema")
	}
	return o
}

// checkProviders reports a field an implementation doesn't take, and a
// notification event it doesn't have, as the PVR apps do. The item is still
// written, without those events.
func (o prowlarrOptions) checkProviders() []error {
	var problems []error
	for _, dc := range o.DownloadClients {
		if err := provider.ValidateFieldNames(o.schemas["downloadclient"], dc.Implementation, provider.FieldNames(dc.Fields)); err != nil {
			problems = append(problems, fmt.Errorf("downloadClients(%s): %w", dc.Name, err))
		}
	}
	schema := o.schemas["notification"]
	for _, n := range o.Notifications {
		if err := provider.ValidateFieldNames(schema, n.Implementation, provider.FieldNames(n.Fields)); err != nil {
			problems = append(problems, fmt.Errorf("notifications(%s): %w", n.Name, err))
		}
		if events := provider.UnsupportedEvents(schema, n.Implementation, provider.NotificationPayload(n, nil)); len(events) > 0 {
			problems = append(problems, failure.InvalidConfig.Errorf("notifications(%s): %s has no %s event; it was not sent",
				n.Name, n.Implementation, strings.Join(events, ", ")))
		}
	}
	return problems
}

func (o prowlarrOptions) builders(ctx context.Context, client *httpapi.HTTPClient, observe bool) map[string]engine.Builder {
	return map[string]engine.Builder{
		"tags": {Count: len(o.Tags), Build: func(engine.NamedIDs) ([]map[string]any, error) {
			tags := make([]map[string]any, 0, len(o.Tags))
			for _, t := range o.Tags {
				tags = append(tags, map[string]any{"label": engine.TagLabel(t.Label)})
			}
			return tags, nil
		}},
		"appProfiles": {Count: len(o.AppProfiles), Build: func(engine.NamedIDs) ([]map[string]any, error) {
			profiles := make([]map[string]any, 0, len(o.AppProfiles))
			for _, p := range o.AppProfiles {
				profiles = append(profiles, appProfilePayload(p))
			}
			return profiles, nil
		}},
		"applications": taggedKind("applications", o.Applications,
			func(a prowlarrApplication) (string, []string) { return a.Name, a.TagLabels },
			func(a prowlarrApplication, tags []int) (map[string]any, error) {
				return buildApplicationPayload(a.ProwlarrApplication, a.Secrets, tags), nil
			}),
		"indexers": taggedKind("indexers", o.Indexers,
			func(i indexersv1alpha1.ProwlarrIndexer) (string, []string) { return i.Name, i.TagLabels },
			o.indexerPayload(ctx, client, observe)),
		"proxies": taggedKind("proxies", o.Proxies,
			func(p prowlarrProxy) (string, []string) { return p.Name, p.TagLabels },
			func(p prowlarrProxy, tags []int) (map[string]any, error) {
				return buildProxyPayload(p.ProwlarrProxy, p.Credentials, tags), nil
			}),
		"downloadClients": taggedKind("downloadClients", o.DownloadClients,
			func(dc prowlarrDownloadClient) (string, []string) { return dc.Name, dc.TagLabels },
			func(dc prowlarrDownloadClient, tags []int) (map[string]any, error) {
				dc.ConfigContract = provider.SchemaConfigContract(o.schemas["downloadclient"], dc.Implementation, dc.ConfigContract)
				return buildDownloadClientPayload(dc, tags), nil
			}),
		"notifications": taggedKind("notifications", o.Notifications,
			func(n commonv1alpha1.Notification) (string, []string) { return n.Name, n.TagLabels },
			func(n commonv1alpha1.Notification, tags []int) (map[string]any, error) {
				schema := o.schemas["notification"]
				n.ConfigContract = provider.SchemaConfigContract(schema, n.Implementation, n.ConfigContract)
				payload := provider.NotificationPayload(n, tags)
				for _, event := range provider.UnsupportedEvents(schema, n.Implementation, payload) {
					delete(payload, event)
				}
				return payload, nil
			}),
	}
}

// taggedKind is the Builder for a kind whose items name tags. ident returns an
// item's name and tag labels, and build its payload given the tags' IDs.
func taggedKind[T any](
	kind string, items []T, ident func(T) (string, []string), build func(T, []int) (map[string]any, error),
) engine.Builder {
	return engine.Builder{
		Count: len(items),
		Tagged: slices.ContainsFunc(items, func(item T) bool {
			_, labels := ident(item)
			return len(labels) > 0
		}),
		Build: func(tags engine.NamedIDs) ([]map[string]any, error) {
			payloads := make([]map[string]any, 0, len(items))
			for _, item := range items {
				name, labels := ident(item)
				ids, err := tags.ResolveTags(labels)
				if err != nil {
					return nil, fmt.Errorf("%s(%s): %w", kind, name, err)
				}
				payload, err := build(item, ids)
				if err != nil {
					return nil, fmt.Errorf("%s(%s): %w", kind, name, err)
				}
				payloads = append(payloads, payload)
			}
			return payloads, nil
		},
	}
}

// indexerPayload builds an indexer's payload with the ID of the app profile it
// names, reading Prowlarr's profiles the first time one does. In observe mode,
// profiles the resource declares resolve even when Prowlarr lacks them; see
// engine.PlannedID.
func (o prowlarrOptions) indexerPayload(
	ctx context.Context, client *httpapi.HTTPClient, observe bool,
) func(indexersv1alpha1.ProwlarrIndexer, []int) (map[string]any, error) {
	var profiles engine.NamedIDs
	return func(idx indexersv1alpha1.ProwlarrIndexer, tags []int) (map[string]any, error) {
		payload := buildIndexerPayload(idx, tags)
		if idx.AppProfileName != "" {
			if profiles == nil {
				var err error
				if profiles, err = engine.FetchNamedIDs(ctx, client, "/api/v1/appprofile", "name"); err != nil {
					return nil, err
				}
				if observe {
					for _, p := range o.AppProfiles {
						profiles.Plan(p.Name)
					}
				}
			}
			id, err := profiles.Resolve(idx.AppProfileName)
			if err != nil {
				return nil, fmt.Errorf("appProfileName: %w", err)
			}
			payload["appProfileId"] = int32(id)
		}
		return payload, nil
	}
}

func appProfilePayload(profile indexersv1alpha1.ProwlarrAppProfile) map[string]any {
	payload := map[string]any{"name": profile.Name}
	if profile.EnableRSS != nil {
		payload["enableRss"] = *profile.EnableRSS
	}
	if profile.EnableAutomaticSearch != nil {
		payload["enableAutomaticSearch"] = *profile.EnableAutomaticSearch
	}
	if profile.EnableInteractiveSearch != nil {
		payload["enableInteractiveSearch"] = *profile.EnableInteractiveSearch
	}
	if profile.MinimumSeeders != nil {
		payload["minimumSeeders"] = *profile.MinimumSeeders
	}
	return payload
}

// buildApplicationPayload builds the API payload for a Prowlarr application.
// secrets holds the resolved apiKey, authUsername and authPassword, by field name.
func buildApplicationPayload(app indexersv1alpha1.ProwlarrApplication, secrets map[string]string, tags []int) map[string]any {
	fields := []map[string]any{
		{"name": "baseUrl", "value": app.BaseURL},
		{"name": "apiKey", "value": secrets["apiKey"]},
	}
	for _, name := range []string{"authUsername", "authPassword"} {
		if value, ok := secrets[name]; ok {
			fields = append(fields, map[string]any{"name": name, "value": value})
		}
	}
	if app.ProwlarrURL != "" {
		fields = append(fields, map[string]any{"name": "prowlarrUrl", "value": app.ProwlarrURL})
	}
	if app.SyncCategories != nil {
		fields = append(fields, map[string]any{"name": "syncCategories", "value": intSliceToInterface(app.SyncCategories)})
	}
	if app.AnimeSyncCategories != nil {
		fields = append(fields, map[string]any{"name": "animeSyncCategories", "value": intSliceToInterface(app.AnimeSyncCategories)})
	}
	for name, value := range map[string]*bool{
		"syncAnimeStandardFormatSearch":                   app.SyncAnimeStandardFormatSearch,
		"syncRejectBlocklistedTorrentHashesWhileGrabbing": app.SyncRejectBlocklistedTorrentHashesWhileGrabbing,
	} {
		if value != nil {
			fields = append(fields, map[string]any{"name": name, "value": *value})
		}
	}
	configContract := app.ConfigContract
	if configContract == "" {
		configContract = app.Implementation + "Settings"
	}
	payload := map[string]any{
		"name": app.Name, "implementation": app.Implementation, "configContract": configContract,
		"fields": fields,
	}
	if app.SyncLevel != "" {
		payload["syncLevel"] = app.SyncLevel
	}
	setTags(payload, tags)
	return payload
}

// buildIndexerPayload builds the API payload for a Prowlarr indexer.
func buildIndexerPayload(idx indexersv1alpha1.ProwlarrIndexer, tags []int) map[string]any {
	// Prowlarr's indexer schema lists every tracker definition, too large to read
	// each pass; Torznab, Newznab and Cardigann all follow this naming.
	configContract := idx.Implementation + "Settings"
	if idx.ConfigContract != "" {
		configContract = idx.ConfigContract
	}
	desired := map[string]any{
		"name": idx.Name, "implementation": idx.Implementation, "configContract": configContract,
	}
	provider.SetOptionalBool(desired, "enable", idx.Enable)
	if idx.Fields != nil {
		desired["fields"] = provider.FieldsPayload(idx.Fields)
	}
	setTags(desired, tags)
	if idx.Priority != nil {
		desired["priority"] = *idx.Priority
	}
	return desired
}

// buildProxyPayload builds the API payload for a Prowlarr proxy.
// credentials holds the resolved username and password, by field name.
func buildProxyPayload(proxy indexersv1alpha1.ProwlarrProxy, credentials map[string]string, tags []int) map[string]any {
	fields := []map[string]any{{"name": "host", "value": proxy.Host}}
	if proxy.Port != 0 {
		fields = append(fields, map[string]any{"name": "port", "value": proxy.Port})
	}
	for _, name := range []string{"username", "password"} {
		if value, ok := credentials[name]; ok {
			fields = append(fields, map[string]any{"name": name, "value": value})
		}
	}
	if proxy.RequestTimeout != nil {
		fields = append(fields, map[string]any{"name": "requestTimeout", "value": *proxy.RequestTimeout})
	}
	configContract := proxy.ConfigContract
	if configContract == "" {
		configContract = proxy.Implementation + "Settings"
	}
	payload := map[string]any{
		"name": proxy.Name, "implementation": proxy.Implementation,
		"configContract": configContract, "fields": fields,
	}
	setTags(payload, tags)
	return payload
}

// buildDownloadClientPayload builds the API payload for a Prowlarr download client.
func buildDownloadClientPayload(dc prowlarrDownloadClient, tags []int) map[string]any {
	configContract := dc.Implementation + "Settings"
	if dc.ConfigContract != "" {
		configContract = dc.ConfigContract
	}

	desired := map[string]any{
		"name":           dc.Name,
		"protocol":       dc.Protocol,
		"implementation": dc.Implementation,
		"configContract": configContract,
	}
	provider.SetOptionalBool(desired, "enable", dc.Enable)
	desired["fields"] = dc.Connection.Fields(dc.Fields)
	if dc.Categories != nil {
		categories := make([]map[string]any, 0, len(dc.Categories))
		for _, cat := range dc.Categories {
			categories = append(categories, map[string]any{
				"clientCategory": cat.ClientCategory,
				"categories":     intSliceToInterface(cat.Categories),
			})
		}
		desired["categories"] = categories
	}
	setTags(desired, tags)

	if dc.Priority != 0 {
		desired["priority"] = dc.Priority
	}

	return desired
}

// intSliceToInterface converts an int slice to an interface slice for JSON serialization.
func intSliceToInterface(s []int32) []any {
	r := make([]any, len(s))
	for i, v := range s {
		r[i] = int(v)
	}
	return r
}

// setTags sets the payload's tags when the resource declares them; an empty
// list clears them.
func setTags(payload map[string]any, ids []int) {
	if ids == nil {
		return
	}
	tags := make([]any, len(ids))
	for i, id := range ids {
		tags[i] = id
	}
	payload["tags"] = tags
}
