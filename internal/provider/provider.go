// Package provider builds the payloads of the providers the PVR apps and
// Prowlarr share, such as notifications and the free-form fields of indexers
// and download clients, and reads the schema listing those apps serve for
// each provider kind.
package provider

import (
	"context"
	"sort"
	"strings"

	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	"github.com/kyleseneker/arrchitect/internal/failure"
	"github.com/kyleseneker/arrchitect/internal/httpapi"
)

// NotificationPayload builds the API payload for a notification.
func NotificationPayload(n commonv1alpha1.Notification, tags []int) map[string]any {
	configContract := n.Implementation + "Settings"
	if n.ConfigContract != "" {
		configContract = n.ConfigContract
	}

	payload := map[string]any{
		"name":           n.Name,
		"implementation": n.Implementation,
		"configContract": configContract,
	}
	if n.Fields != nil {
		payload["fields"] = FieldsPayload(n.Fields)
	}
	if tags != nil {
		payload["tags"] = TagsPayload(tags)
	}

	// Unset event switches are left out, so the merge keeps the app's defaults.
	SetOptionalBool(payload, "onGrab", n.OnGrab)
	SetOptionalBool(payload, "onDownload", n.OnDownload)
	SetOptionalBool(payload, "onUpgrade", n.OnUpgrade)
	SetOptionalBool(payload, "onRename", n.OnRename)
	SetOptionalBool(payload, "onHealthIssue", n.OnHealthIssue)
	SetOptionalBool(payload, "onHealthRestored", n.OnHealthRestored)
	SetOptionalBool(payload, "onApplicationUpdate", n.OnApplicationUpdate)
	SetOptionalBool(payload, "onManualInteractionRequired", n.OnManualInteractionRequired)
	SetOptionalBool(payload, "includeHealthWarnings", n.IncludeHealthWarnings)
	SetOptionalBool(payload, "includeManualGrabs", n.IncludeManualGrabs)
	// Sonarr-specific
	SetOptionalBool(payload, "onSeriesAdd", n.OnSeriesAdd)
	SetOptionalBool(payload, "onSeriesDelete", n.OnSeriesDelete)
	SetOptionalBool(payload, "onEpisodeFileDelete", n.OnEpisodeFileDelete)
	SetOptionalBool(payload, "onEpisodeFileDeleteForUpgrade", n.OnEpisodeFileDeleteForUpgrade)
	// Radarr-specific
	SetOptionalBool(payload, "onMovieAdded", n.OnMovieAdded)
	SetOptionalBool(payload, "onMovieDelete", n.OnMovieDelete)
	SetOptionalBool(payload, "onMovieFileDelete", n.OnMovieFileDelete)
	SetOptionalBool(payload, "onMovieFileDeleteForUpgrade", n.OnMovieFileDeleteForUpgrade)
	SetOptionalBool(payload, "onImportComplete", n.OnImportComplete)
	// Lidarr and Readarr
	SetOptionalBool(payload, "onReleaseImport", n.OnReleaseImport)
	SetOptionalBool(payload, "onDownloadFailure", n.OnDownloadFailure)
	SetOptionalBool(payload, "onImportFailure", n.OnImportFailure)
	// Lidarr-specific
	SetOptionalBool(payload, "onArtistAdd", n.OnArtistAdd)
	SetOptionalBool(payload, "onArtistDelete", n.OnArtistDelete)
	SetOptionalBool(payload, "onAlbumDelete", n.OnAlbumDelete)
	SetOptionalBool(payload, "onTrackRetag", n.OnTrackRetag)
	// Readarr-specific
	SetOptionalBool(payload, "onAuthorAdded", n.OnAuthorAdded)
	SetOptionalBool(payload, "onAuthorDelete", n.OnAuthorDelete)
	SetOptionalBool(payload, "onBookDelete", n.OnBookDelete)
	SetOptionalBool(payload, "onBookFileDelete", n.OnBookFileDelete)
	SetOptionalBool(payload, "onBookFileDeleteForUpgrade", n.OnBookFileDeleteForUpgrade)
	SetOptionalBool(payload, "onBookRetag", n.OnBookRetag)

	return payload
}

// FieldsPayload converts ConfigField slice to API fields format.
func FieldsPayload(dcFields []commonv1alpha1.ConfigField) []map[string]any {
	fields := make([]map[string]any, len(dcFields))
	for i, f := range dcFields {
		var val any
		if f.Value != nil {
			val = f.Value.ToInterface()
		}
		fields[i] = map[string]any{
			"name":  f.Name,
			"value": val,
		}
	}
	return fields
}

// DownloadClientConnection is how a download client reaches its app.
type DownloadClientConnection struct {
	Host    string
	Port    int32
	UseSSL  *bool
	URLBase string
	// ClearURLBase sends urlBase even when it's empty, for an appRef, whose
	// app may now be at the root.
	ClearURLBase bool
	// CategoryField is the field the app keeps the category in.
	CategoryField, Category    string
	Username, Password, APIKey string
}

// Fields renders the connection as provider fields, followed by each of extra
// the connection doesn't already set.
func (c DownloadClientConnection) Fields(extra []commonv1alpha1.ConfigField) []map[string]any {
	fields := []map[string]any{
		{"name": "host", "value": c.Host},
		{"name": "port", "value": c.Port},
	}
	if c.UseSSL != nil {
		fields = append(fields, map[string]any{"name": "useSsl", "value": *c.UseSSL})
	}
	if c.Category != "" {
		fields = append(fields, map[string]any{"name": c.CategoryField, "value": c.Category})
	}
	if c.URLBase != "" || c.ClearURLBase {
		fields = append(fields, map[string]any{"name": "urlBase", "value": c.URLBase})
	}
	for _, f := range []struct{ name, value string }{{"username", c.Username}, {"password", c.Password}, {"apiKey", c.APIKey}} {
		if f.value != "" {
			fields = append(fields, map[string]any{"name": f.name, "value": f.value})
		}
	}
	return append(fields, FieldsPayload(ExtraFields(extra, c.CategoryField))...)
}

// ExtraFields is a download client's fields without the ones its connection
// sets, which it ignores. categoryField is the field the app keeps the
// category in.
func ExtraFields(fields []commonv1alpha1.ConfigField, categoryField string) []commonv1alpha1.ConfigField {
	known := map[string]bool{
		"host": true, "port": true, "useSsl": true, "urlBase": true,
		"username": true, "password": true, "apiKey": true, categoryField: true,
	}
	var out []commonv1alpha1.ConfigField
	for _, f := range fields {
		if !known[f.Name] {
			out = append(out, f)
		}
	}
	return out
}

// TagsPayload converts an int slice to an interface slice for JSON.
func TagsPayload(tagIDs []int) []any {
	tags := make([]any, len(tagIDs))
	for i, t := range tagIDs {
		tags[i] = t
	}
	return tags
}

// SetOptionalBool sets a key in the payload only if the pointer is non-nil.
func SetOptionalBool(payload map[string]any, key string, val *bool) {
	if val != nil {
		payload[key] = *val
	}
}

// SchemaFieldNames returns the field names an implementation accepts, taken from
// the app's own /schema listing. The second return is false when the schema does
// not describe the implementation, in which case callers must not validate.
func SchemaFieldNames(schema []map[string]any, implementation string) (map[string]bool, bool) {
	for _, def := range schema {
		impl, _ := def["implementation"].(string)
		if !strings.EqualFold(impl, implementation) {
			continue
		}
		raw, ok := def["fields"].([]any)
		if !ok {
			return nil, false
		}
		names := make(map[string]bool, len(raw))
		for _, f := range raw {
			fm, ok := f.(map[string]any)
			if !ok {
				continue
			}
			if n, ok := fm["name"].(string); ok {
				names[n] = true
			}
		}
		return names, len(names) > 0
	}
	return nil, false
}

// FetchSchema reads the schema listing at path. A schema that cannot be read
// yields no definitions, so validation is skipped rather than blocking a write.
func FetchSchema(ctx context.Context, client *httpapi.HTTPClient, path string) []map[string]any {
	schema, err := client.GetJSONList(ctx, path)
	if err != nil {
		return nil
	}
	return schema
}

// SchemaDefinition returns the schema's entry for an implementation, or nil.
func SchemaDefinition(schema []map[string]any, implementation string) map[string]any {
	for _, def := range schema {
		if impl, _ := def["implementation"].(string); strings.EqualFold(impl, implementation) {
			return def
		}
	}
	return nil
}

// SchemaConfigContract keeps a declared contract, otherwise takes the one the
// app's schema lists for the implementation. Contracts follow no single naming
// rule (Sonarr's CustomImport takes CustomSettings), so a guessed name fails the
// write. An empty result leaves the payload builders' guess in place.
func SchemaConfigContract(schema []map[string]any, implementation, declared string) string {
	if declared != "" {
		return declared
	}
	contract, _ := SchemaDefinition(schema, implementation)["configContract"].(string)
	return contract
}

// UnsupportedEvents lists the event switches in a notification payload that the
// implementation's schema lacks. The app drops them, so they would read back
// missing and be rewritten on every pass.
func UnsupportedEvents(schema []map[string]any, implementation string, payload map[string]any) []string {
	def := SchemaDefinition(schema, implementation)
	if def == nil {
		return nil
	}
	var unsupported []string
	for key := range payload {
		if !strings.HasPrefix(key, "on") && !strings.HasPrefix(key, "include") {
			continue
		}
		if _, ok := def[key]; !ok {
			unsupported = append(unsupported, key)
		}
	}
	sort.Strings(unsupported)
	return unsupported
}

// FieldNames returns the names of fields, in order.
func FieldNames(fields []commonv1alpha1.ConfigField) []string {
	names := make([]string, 0, len(fields))
	for _, f := range fields {
		names = append(names, f.Name)
	}
	return names
}

// ValidateFieldNames reports field names the implementation does not accept.
// These apps store an unknown field and answer 2xx, so an unvalidated typo is
// inert rather than an error.
func ValidateFieldNames(schema []map[string]any, implementation string, fieldNames []string) error {
	valid, ok := SchemaFieldNames(schema, implementation)
	if !ok {
		return nil
	}
	var unknown []string
	for _, n := range fieldNames {
		if !valid[n] {
			unknown = append(unknown, n)
		}
	}
	if len(unknown) == 0 {
		return nil
	}
	accepted := make([]string, 0, len(valid))
	for n := range valid {
		accepted = append(accepted, n)
	}
	sort.Strings(accepted)
	sort.Strings(unknown)
	return failure.InvalidConfig.Errorf("%s does not accept field(s) %s; it accepts: %s",
		implementation, strings.Join(unknown, ", "), strings.Join(accepted, ", "))
}
