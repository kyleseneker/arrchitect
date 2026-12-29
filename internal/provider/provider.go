// Package provider builds the payloads of the providers the PVR apps and
// Prowlarr share, such as notifications and the free-form fields of indexers
// and download clients, and reads the schema listing those apps serve for
// each provider kind.
package provider

import (
	"context"
	"reflect"
	"sort"
	"strings"

	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	"github.com/kyleseneker/arrchitect/internal/failure"
	"github.com/kyleseneker/arrchitect/internal/httpapi"
)

// Notification is an app's notification as its sync takes it: the fields every
// app has, and the switches it sets, which each app has its own set of.
type Notification struct {
	commonv1alpha1.Notification
	Switches map[string]bool
}

// NewNotification reads the switches of declared, the app's own type around
// shared.
func NewNotification(shared commonv1alpha1.Notification, declared any) Notification {
	n := Notification{Notification: shared, Switches: map[string]bool{}}
	for name, value := range SetFields(declared) {
		if on, ok := value.(bool); ok {
			n.Switches[name] = on
		}
	}
	return n
}

// NotificationPayload builds the API payload for a notification.
func NotificationPayload(n Notification, tags []int) map[string]any {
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
	// Unset switches are left out, so the merge keeps the app's defaults.
	for name, on := range n.Switches {
		payload[name] = on
	}
	return payload
}

// SetFields returns the switches and text an API type sets, by json name.
func SetFields(v any) map[string]any {
	set := map[string]any{}
	value := reflect.ValueOf(v)
	for _, f := range reflect.VisibleFields(value.Type()) {
		switch x := value.FieldByIndex(f.Index).Interface().(type) {
		case *bool:
			if x != nil {
				set[jsonName(f)] = *x
			}
		case string:
			if x != "" {
				set[jsonName(f)] = x
			}
		}
	}
	return set
}

// SwitchNames returns the json names of the switches an API type has.
func SwitchNames(t reflect.Type) []string {
	var names []string
	for _, f := range reflect.VisibleFields(t) {
		if f.Type == reflect.TypeFor[*bool]() {
			names = append(names, jsonName(f))
		}
	}
	return names
}

func jsonName(f reflect.StructField) string {
	name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
	return name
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

// PVRNeedsCategory and ProwlarrNeedsCategory list the download client
// implementations the PVR apps and Prowlarr refuse without a category.
// Admission refuses them too.
var (
	PVRNeedsCategory = map[string]bool{
		"QBittorrent": true, "Sabnzbd": true, "Nzbget": true, "NzbVortex": true, "RTorrent": true, "UTorrent": true,
	}
	ProwlarrNeedsCategory = map[string]bool{
		"Sabnzbd": true, "Nzbget": true, "NzbVortex": true, "RTorrent": true, "UTorrent": true,
	}
)

// DownloadClientConnection is how a download client reaches its app.
type DownloadClientConnection struct {
	Host    string
	Port    int32
	UseSSL  *bool
	URLBase *string
	// CategoryField is the field the app keeps the category in.
	CategoryField              string
	Category                   *string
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
	if c.Category != nil {
		fields = append(fields, map[string]any{"name": c.CategoryField, "value": *c.Category})
	}
	if c.URLBase != nil {
		fields = append(fields, map[string]any{"name": "urlBase", "value": *c.URLBase})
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

// ValidateFields reports field names the implementation does not accept, and an
// empty string for a field that can't be empty. The app reads that one back as
// 0, false or [], so it would be rewritten on every pass. The schema leaves out
// the value of a field that can be unset.
func ValidateFields(schema []map[string]any, implementation string, fields []commonv1alpha1.ConfigField) error {
	if err := ValidateFieldNames(schema, implementation, FieldNames(fields)); err != nil {
		return err
	}
	defaults := map[string]any{}
	listed, _ := SchemaDefinition(schema, implementation)["fields"].([]any)
	for _, f := range listed {
		if field, ok := f.(map[string]any); ok {
			name, _ := field["name"].(string)
			defaults[name] = field["value"]
		}
	}
	for _, f := range fields {
		if f.Value == nil || f.Value.ToInterface() != "" {
			continue
		}
		switch usual := defaults[f.Name].(type) {
		case nil, string:
		default:
			return failure.InvalidConfig.Errorf("%s can't leave %s empty; give it a value such as %v", implementation, f.Name, usual)
		}
	}
	return nil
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
