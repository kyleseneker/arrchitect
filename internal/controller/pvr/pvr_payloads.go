package pvr

import (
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

// ImportListFields names an app's import list properties, which the PVR apps
// spell differently. An empty name means the app has no such property, so it is
// not sent: a property the app drops reads back missing and is rewritten forever.
type ImportListFields struct {
	// Enable switches the list on (Radarr: enabled).
	Enable string
	// AutomaticAdd adds found items without review (Radarr: enableAuto).
	AutomaticAdd string
	// Monitor takes the app's monitor enum (Radarr: monitor; others: shouldMonitor).
	Monitor string
	// Search searches for what a list adds (Sonarr: searchForMissingEpisodes;
	// Radarr: searchOnAdd; Lidarr, Readarr: shouldSearch).
	Search string
	// MonitorNewItems monitors what is added to a series or artist later.
	MonitorNewItems string
	// MonitorExisting also applies monitor to items already in the library.
	MonitorExisting string
	// SeriesType and SeasonFolder are Sonarr's.
	SeriesType   string
	SeasonFolder string
	// MinimumAvailability is Radarr's.
	MinimumAvailability string
}

// buildImportListPayload builds the API payload for an import list.
// qpIDs maps quality profile names to their IDs.
func buildImportListPayload(il commonv1alpha1.ImportList, qpIDs map[string]int, names ImportListFields, tags []int) map[string]any {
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

	if names.Enable != "" {
		provider.SetOptionalBool(payload, names.Enable, il.Enabled)
	}
	if names.AutomaticAdd != "" {
		provider.SetOptionalBool(payload, names.AutomaticAdd, il.EnableAutomaticAdd)
	}
	if names.Search != "" {
		provider.SetOptionalBool(payload, names.Search, il.SearchOnAdd)
	}
	if names.MonitorExisting != "" {
		provider.SetOptionalBool(payload, names.MonitorExisting, il.MonitorExisting)
	}
	if il.MonitorNewItems != "" && names.MonitorNewItems != "" {
		payload[names.MonitorNewItems] = il.MonitorNewItems
	}
	if names.SeasonFolder != "" {
		provider.SetOptionalBool(payload, names.SeasonFolder, il.SeasonFolder)
	}

	if value := il.Monitor; value != "" && names.Monitor != "" {
		payload[names.Monitor] = value
	}
	if il.RootFolderPath != "" {
		payload["rootFolderPath"] = il.RootFolderPath
	}
	if il.SeriesType != "" && names.SeriesType != "" {
		payload[names.SeriesType] = il.SeriesType
	}
	if il.MinimumAvailability != "" && names.MinimumAvailability != "" {
		payload[names.MinimumAvailability] = il.MinimumAvailability
	}

	if il.QualityProfileName != "" {
		if id, ok := qpIDs[il.QualityProfileName]; ok {
			payload["qualityProfileId"] = id
		}
	}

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
