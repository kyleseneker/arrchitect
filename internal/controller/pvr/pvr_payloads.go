package pvr

import (
	"maps"

	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	"github.com/kyleseneker/arrchitect/internal/provider"
)

// BuildDownloadClientPayload builds the API payload for a download client.
func BuildDownloadClientPayload(
	dc commonv1alpha1.DownloadClient, secrets DownloadClientResolvedSecrets, categoryField string, tags []int,
) map[string]any {
	configContract := dc.Implementation + "Settings"
	if dc.ConfigContract != "" {
		configContract = dc.ConfigContract
	}

	conn := provider.DownloadClientConnection{
		Host: dc.Host, Port: dc.Port, UseSSL: dc.UseSSL, URLBase: dc.URLBase, ClearURLBase: dc.AppRef != (commonv1alpha1.AppRef{}),
		CategoryField: categoryField, Category: dc.Category,
		Username: secrets.Username, Password: secrets.Password, APIKey: secrets.APIKey,
	}
	payload := map[string]any{
		"name":           dc.Name,
		"protocol":       dc.Protocol,
		"implementation": dc.Implementation,
		"configContract": configContract,
		"fields":         conn.Fields(dc.Fields),
	}
	provider.SetOptionalBool(payload, "enable", dc.Enable)
	provider.SetOptionalBool(payload, "removeCompletedDownloads", dc.RemoveCompletedDownloads)
	provider.SetOptionalBool(payload, "removeFailedDownloads", dc.RemoveFailedDownloads)
	if dc.Priority != 0 {
		payload["priority"] = dc.Priority
	}
	if tags != nil {
		payload["tags"] = provider.TagsPayload(tags)
	}
	return payload
}

// BuildIndexerPayload builds the API payload for an indexer.
func BuildIndexerPayload(idx commonv1alpha1.Indexer, tags []int) map[string]any {
	configContract := idx.Implementation + "Settings"
	if idx.ConfigContract != "" {
		configContract = idx.ConfigContract
	}

	payload := map[string]any{
		"name":           idx.Name,
		"protocol":       idx.Protocol,
		"implementation": idx.Implementation,
		"configContract": configContract,
	}

	// The apps have no on/off switch for an indexer, only the three uses of it,
	// so enable gates those instead of being sent and dropped as drift.
	uses := map[string]*bool{
		"enableRss":               idx.EnableRSS,
		"enableAutomaticSearch":   idx.EnableAutomaticSearch,
		"enableInteractiveSearch": idx.EnableInteractiveSearch,
	}
	for key, use := range uses {
		switch {
		case idx.Enable != nil && !*idx.Enable:
			payload[key] = false
		case use != nil:
			payload[key] = *use
		case idx.Enable != nil:
			payload[key] = true
		}
	}

	if idx.Fields != nil {
		payload["fields"] = provider.FieldsPayload(idx.Fields)
	}
	if tags != nil {
		payload["tags"] = provider.TagsPayload(tags)
	}
	if idx.Priority != 0 {
		payload["priority"] = idx.Priority
	}

	return payload
}

// ImportList is an app's import list as the sync takes it: the fields all four
// apps have, and Settings, its other settings by the app's own names.
type ImportList struct {
	commonv1alpha1.ImportList
	MetadataProfileName string
	Settings            map[string]any
}

// importLists reads the import lists an app's resource declares. shared returns
// the part of one that all four apps have.
func importLists[T any](app App, declared []T, shared func(T) commonv1alpha1.ImportList) []ImportList {
	out := make([]ImportList, 0, len(declared))
	for _, d := range declared {
		il := ImportList{ImportList: shared(d), Settings: map[string]any{}}
		set := provider.SetFields(d)
		il.MetadataProfileName, _ = set["metadataProfileName"].(string)
		for field, property := range app.ImportListSettings {
			if value, ok := set[field]; ok {
				il.Settings[property] = value
			}
		}
		out = append(out, il)
	}
	return out
}

// buildImportListPayload builds the API payload for an import list, apart from
// the profiles it names.
func buildImportListPayload(il ImportList, tags []int) map[string]any {
	configContract := il.Implementation + "Settings"
	if il.ConfigContract != "" {
		configContract = il.ConfigContract
	}

	payload := map[string]any{
		"name":           il.Name,
		"implementation": il.Implementation,
		"configContract": configContract,
	}
	if il.Fields != nil {
		payload["fields"] = provider.FieldsPayload(il.Fields)
	}
	if tags != nil {
		payload["tags"] = provider.TagsPayload(tags)
	}
	maps.Copy(payload, il.Settings)
	return payload
}

// buildCustomFormatPayload builds the API payload for a custom format.
func buildCustomFormatPayload(cf commonv1alpha1.CustomFormat) map[string]any {
	payload := map[string]any{"name": cf.Name}
	provider.SetOptionalBool(payload, "includeCustomFormatWhenRenaming", cf.IncludeCustomFormatWhenRenaming)
	if cf.Specifications == nil {
		return payload
	}

	specs := make([]map[string]any, len(cf.Specifications))
	for i, s := range cf.Specifications {
		fields := make([]map[string]any, len(s.Fields))
		for j, f := range s.Fields {
			var val any
			if f.Value != nil {
				val = f.Value.ToInterface()
			}
			fields[j] = map[string]any{
				"name":  f.Name,
				"value": val,
			}
		}

		specs[i] = map[string]any{
			"name":           s.Name,
			"implementation": s.Implementation,
			"fields":         fields,
		}
		provider.SetOptionalBool(specs[i], "negate", s.Negate)
		provider.SetOptionalBool(specs[i], "required", s.Required)
	}
	payload["specifications"] = specs
	return payload
}
