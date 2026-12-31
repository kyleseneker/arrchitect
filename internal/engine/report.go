package engine

import (
	"bytes"
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	common "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	"github.com/kyleseneker/arrchitect/internal/jsondiff"
	"github.com/kyleseneker/arrchitect/internal/secrets"
)

const (
	Create         = "Create"
	Update         = "Update"
	Delete         = "Delete"
	maxDifferences = 100
)

// Change describes one application mutation. Only the reporting layer decides
// which fields and values are safe to expose.
type Change struct {
	Kind, Name string
	Operation  string
	fields     []fieldChange
	setting    bool
	truncated  bool
}

type fieldChange struct {
	path             string
	current, desired any
	sensitive        bool
}

// Describe compares the actual write payload with the state that it replaces.
// includeMasked reports a known or necessary masked-credential write.
func Describe(kind, name, operation string, current, next map[string]any, includeMasked bool) Change {
	change := Change{Kind: kind, Name: name, Operation: operation}
	collectFields(&change, current, next, includeMasked, "")
	return change
}

// DescribeSetting uses the setting key as the name in the report.
func DescribeSetting(section, name string, current, desired any) Change {
	change := Describe(section, name, Update, map[string]any{name: current}, map[string]any{name: desired}, true)
	change.setting = true
	return change
}

// DescribeSensitiveSetting reports a write without inspecting either value.
func DescribeSensitiveSetting(section, name string) Change {
	return Change{Kind: section, Name: name, Operation: Update, setting: true,
		fields: []fieldChange{{path: name, sensitive: true}}}
}

func (c *Change) addField(field fieldChange) {
	if len(c.fields) == maxDifferences {
		c.truncated = true
		return
	}
	c.fields = append(c.fields, field)
}

func collectFields(change *Change, current, next map[string]any, includeMasked bool, prefix string) {
	keys := make(map[string]struct{}, len(current)+len(next))
	for k := range current {
		keys[k] = struct{}{}
	}
	for k := range next {
		keys[k] = struct{}{}
	}
	for _, k := range slices.Sorted(maps.Keys(keys)) {
		if change.truncated {
			return
		}
		old, before := current[k]
		want, after := next[k]
		if prefix == "" && k == "fields" {
			collectFields(change, providerFields(old), providerFields(want), includeMasked, prefix)
			continue
		}
		if !secrets.IsCredentialField(k, nil) && len(prefix) < 128 && reportablePath(prefix+k) {
			oldMap, oldOK := old.(map[string]any)
			newMap, newOK := want.(map[string]any)
			if oldOK || newOK {
				collectFields(change, oldMap, newMap, includeMasked, prefix+k+".")
				continue
			}
		}
		oldField, _ := old.(providerValue)
		newField, _ := want.(providerValue)
		if value, ok := old.(providerValue); ok {
			old = value.value
		}
		if value, ok := want.(providerValue); ok {
			want = value.value
		}
		masked := secrets.IsMasked(old)
		if before == after && equalReportValues(old, want) || masked && !includeMasked {
			continue
		}
		if masked || secrets.IsCredentialField(k, nil) || oldField.private || newField.private {
			field := fieldChange{sensitive: true}
			if prefix == "" && reportableCredentialLabel(k) {
				field.path = k
			}
			change.addField(field)
			continue
		}
		path := prefix + k
		field := fieldChange{sensitive: sensitiveValue(old) || sensitiveValue(want) || secrets.SensitiveText(path)}
		if reportablePath(path) {
			field.path = path
			if !field.sensitive && reportableValue(old) && reportableValue(want) {
				field.current, field.desired = old, want
			}
		}
		change.addField(field)
	}
}

// JSON-equivalent values can have different Go types in the app's response and the write payload.
func equalReportValues(current, desired any) bool {
	if jsondiff.Equal(current, desired) {
		return true
	}
	before, err := json.Marshal(current)
	if err != nil {
		return false
	}
	after, err := json.Marshal(desired)
	return err == nil && bytes.Equal(before, after)
}

type providerValue struct {
	value   any
	private bool
}

func providerFields(v any) map[string]any {
	entries, _ := v.([]any)
	if entries == nil {
		return nil
	}
	out := make(map[string]any, len(entries))
	for _, entry := range entries {
		m, _ := entry.(map[string]any)
		if name, ok := m["name"].(string); ok && name != "fields" {
			out[name] = providerValue{value: m["value"], private: secrets.IsCredentialField(name, m["privacy"])}
		}
	}
	return out
}

var fieldPath = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]*$`)

func reportablePath(path string) bool {
	return len(path) <= 128 && fieldPath.MatchString(path) && !secrets.SensitiveText(path)
}

// Built-in labels explain credential changes in status without their values.
func reportableCredentialLabel(name string) bool {
	switch name {
	case "password", "username", "apiKey", "token", "secret":
		return true
	}
	return false
}

// OmitSecretFields keeps provider fields backed by a Secret out of both value
// reporting and event paths, independent of the value or app's masking.
func (w *Writes) OmitSecretFields(resource any) {
	raw, err := json.Marshal(resource)
	if err != nil {
		return
	}
	var obj struct {
		Spec map[string]any `json:"spec"`
	}
	if json.Unmarshal(raw, &obj) != nil {
		return
	}
	w.secretFields = map[string]bool{}
	collectSecretFields(w.secretFields, obj.Spec)
}

func collectSecretFields(names map[string]bool, v any) {
	switch x := v.(type) {
	case map[string]any:
		if from, ok := x["valueFrom"].(map[string]any); ok && from["secretKeyRef"] != nil {
			if name, ok := x["name"].(string); ok {
				names[secrets.FieldKey(name)] = true
			}
		}
		for key, value := range x {
			if name, ok := strings.CutSuffix(key, "SecretRef"); ok && value != nil {
				names[secrets.FieldKey(name)] = true
			}
			collectSecretFields(names, value)
		}
	case []any:
		for _, item := range x {
			collectSecretFields(names, item)
		}
	}
}

func (w *Writes) protect(c Change) Change {
	if len(w.secretFields) == 0 {
		return c
	}
	c.fields = slices.Clone(c.fields)
	for i, field := range c.fields {
		backed := w.secretFields[secrets.FieldKey(c.Name)] || w.secretFields[secrets.FieldKey(field.path)]
		if !backed {
			backed = slices.ContainsFunc(strings.Split(field.path, "."), func(part string) bool {
				return w.secretFields[secrets.FieldKey(part)]
			})
		}
		if backed {
			c.fields[i] = fieldChange{path: field.path, sensitive: true}
		}
	}
	return c
}

func sensitiveValue(v any) bool {
	switch value := v.(type) {
	case string:
		return secrets.SensitiveText(value)
	case []any:
		return slices.ContainsFunc(value, func(item any) bool {
			text, ok := item.(string)
			return ok && secrets.SensitiveText(text)
		})
	case []string:
		return slices.ContainsFunc(value, secrets.SensitiveText)
	}
	return false
}

func reportableValue(v any) bool {
	switch value := v.(type) {
	case []any:
		return reportableList(value)
	case []string:
		return reportableList(value)
	case []int:
		return reportableList(value)
	case []bool:
		return reportableList(value)
	default:
		return reportableScalar(v)
	}
}

func reportableScalar(v any) bool {
	switch value := v.(type) {
	case nil, bool, float64, int, int32, int64:
		return true
	case string:
		text := strings.TrimSpace(value)
		if (strings.HasPrefix(text, "{") || strings.HasPrefix(text, "[")) && json.Valid([]byte(text)) {
			return false
		}
		return len(value) <= 256
	default:
		return false
	}
}

func reportableList[T any](items []T) bool {
	if len(items) > 32 {
		return false
	}
	for _, item := range items {
		if !reportableScalar(item) {
			return false
		}
	}
	return true
}

// ReportFormValue decodes a textual boolean or number for reporting without
// changing the payload. Other strings are kept as strings.
func ReportFormValue(path, value string) any {
	switch path {
	case "use_sonarr", "use_radarr", "adaptive_searching", "multithreading", "upgrade_subs", "utf8_encode",
		"general", "upgrade_frequency", "days_to_upgrade_subs", "download_free", "speedlimit", "refresh_interval",
		"ScheduledLibraryUpdatesEnabled", "LogVerbose", "enableIPv6", "connections", "ssl", "priority", "enable":
	default:
		return value
	}
	switch value {
	case "true":
		return true
	case "false":
		return false
	}
	if n, err := strconv.ParseInt(value, 10, 64); err == nil {
		return n
	}
	return value
}

func reportScalar(v any) string {
	if v == nil {
		return ""
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(raw)
}

func (c Change) operation() string {
	if c.Operation == "" {
		return Update
	}
	return c.Operation
}

func (w *Writes) plan(c Change) {
	w.truncated = w.truncated || c.truncated
	base := common.Difference{Type: summaryName(c.Kind), Name: summaryName(c.Name), Operation: c.operation()}
	if len(c.fields) == 0 {
		w.addDifference(base)
	}
	for _, f := range c.fields {
		d := base
		if !c.setting || f.path != c.Name {
			d.Path = f.path
		}
		if f.sensitive {
			d.Sensitive = new(true)
		} else {
			d.Current, d.Desired = reportScalar(f.current), reportScalar(f.desired)
		}
		w.addDifference(d)
	}
}

func summaryName(s string) string {
	runes := []rune(secrets.Redact(s))
	return string(runes[:min(120, len(runes))])
}

func (w *Writes) addDifference(d common.Difference) {
	if slices.ContainsFunc(w.differences, func(existing common.Difference) bool {
		return existing.Type == d.Type && existing.Name == d.Name && existing.Operation == d.Operation &&
			existing.Path == d.Path && existing.Current == d.Current && existing.Desired == d.Desired &&
			(existing.Sensitive != nil) == (d.Sensitive != nil)
	}) {
		return
	}
	if len(w.differences) == maxDifferences {
		w.truncated = true
		return
	}
	w.differences = append(w.differences, d)
}

// Differences returns a bounded, redacted observe plan.
func (w *Writes) Differences() ([]common.Difference, bool) {
	return slices.Clone(w.differences), w.truncated
}

// Mutation contains no setting values. Sensitive or unsafe paths are omitted.
type Mutation struct {
	Type           string
	Name           string
	Operation      string
	ChangedPaths   []string
	DetailsOmitted bool
}

// Mutation returns the value-free report for an accepted write.
func (c Change) Mutation() Mutation {
	m := Mutation{Type: summaryName(c.Kind), Name: summaryName(c.Name), Operation: c.operation(),
		DetailsOmitted: c.truncated || len(c.fields) == 0 && c.operation() == Update}
	for _, f := range c.fields {
		if f.sensitive || f.path == "" {
			m.DetailsOmitted = true
		}
		if !f.sensitive && f.path != "" && !slices.Contains(m.ChangedPaths, f.path) {
			m.ChangedPaths = append(m.ChangedPaths, f.path)
		}
	}
	return m
}
