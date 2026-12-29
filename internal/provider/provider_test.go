package provider

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	indexersv1alpha1 "github.com/kyleseneker/arrchitect/api/indexers/v1alpha1"
	pvrv1alpha1 "github.com/kyleseneker/arrchitect/api/pvr/v1alpha1"
	"github.com/kyleseneker/arrchitect/internal/failure"
)

func rawValue(raw string) *commonv1alpha1.FieldValue {
	fv := &commonv1alpha1.FieldValue{}
	_ = fv.UnmarshalJSON([]byte(raw))
	return fv
}

func TestNotificationPayload(t *testing.T) {
	tests := []struct {
		name  string
		n     Notification
		check func(t *testing.T, p map[string]any)
	}{
		{
			name: "minimal",
			n:    Notification{Name: "Discord", Implementation: "Discord"},
			check: func(t *testing.T, p map[string]any) {
				assert.Equal(t, "Discord", p["name"])
				assert.Equal(t, "DiscordSettings", p["configContract"])
				_, hasOnGrab := p["onGrab"]
				assert.False(t, hasOnGrab, "nil bools should not be set")
				assert.NotContains(t, p, "fields")
				assert.NotContains(t, p, "tags")
			},
		},
		{
			name: "with triggers",
			n: Notification{
				Name: "Slack", Implementation: "Slack",
				Switches: map[string]bool{"onGrab": true, "onDownload": false, "onMovieAdded": true},
			},
			check: func(t *testing.T, p map[string]any) {
				assert.Equal(t, true, p["onGrab"])
				assert.Equal(t, false, p["onDownload"])
				assert.Equal(t, true, p["onMovieAdded"])
				_, hasOnRename := p["onRename"]
				assert.False(t, hasOnRename)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NotificationPayload(tt.n, nil)
			tt.check(t, p)
		})
	}
}

func TestNewNotificationReadsTheAppsOwnSwitches(t *testing.T) {
	declared := pvrv1alpha1.SonarrNotification{
		Name: "Slack", Implementation: "Slack", OnGrab: new(true), OnSeriesAdd: new(false),
	}
	n := NewNotification(declared.Notification, declared)
	assert.Equal(t, "Slack", n.Name)
	assert.Equal(t, map[string]bool{"onGrab": true, "onSeriesAdd": false}, n.Switches)
}

func TestSwitchNamesIncludeTheSharedOnes(t *testing.T) {
	assert.ElementsMatch(t, []string{
		"onGrab", "onHealthIssue", "onHealthRestored", "onApplicationUpdate", "includeHealthWarnings", "includeManualGrabs",
	}, SwitchNames(reflect.TypeFor[indexersv1alpha1.ProwlarrNotification]()))
}

func TestFieldsPayload(t *testing.T) {
	tests := []struct {
		name   string
		fields []commonv1alpha1.ConfigField
		check  func(t *testing.T, result []map[string]any)
	}{
		{
			name:   "empty",
			fields: []commonv1alpha1.ConfigField{},
			check: func(t *testing.T, result []map[string]any) {
				assert.Empty(t, result)
			},
		},
		{
			name: "with values",
			fields: []commonv1alpha1.ConfigField{
				{Name: "baseUrl", Value: rawValue(`"http://example.com"`)},
				{Name: "apiKey", Value: rawValue(`"secret"`)},
			},
			check: func(t *testing.T, result []map[string]any) {
				require.Len(t, result, 2)
				assert.Equal(t, "baseUrl", result[0]["name"])
				assert.Equal(t, "http://example.com", result[0]["value"])
			},
		},
		{
			name: "nil value",
			fields: []commonv1alpha1.ConfigField{
				{Name: "optional"},
			},
			check: func(t *testing.T, result []map[string]any) {
				require.Len(t, result, 1)
				assert.Nil(t, result[0]["value"])
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FieldsPayload(tt.fields)
			tt.check(t, result)
		})
	}
}

func TestTagsPayload(t *testing.T) {
	tests := []struct {
		name string
		tags []int
		want []any
	}{
		{"empty", []int{}, []any{}},
		{"multiple", []int{1, 5, 10}, []any{1, 5, 10}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := TagsPayload(tt.tags)
			assert.Equal(t, tt.want, result)
		})
	}
}

func TestSetOptionalBool(t *testing.T) {
	tests := []struct {
		name    string
		val     *bool
		wantSet bool
		want    bool
	}{
		{"nil not set", nil, false, false},
		{"true", new(true), true, true},
		{"false", new(false), true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := map[string]any{}
			SetOptionalBool(p, "key", tt.val)
			if tt.wantSet {
				assert.Equal(t, tt.want, p["key"])
			} else {
				_, exists := p["key"]
				assert.False(t, exists)
			}
		})
	}
}

// The schema listing names the fields each implementation takes. An
// implementation it doesn't describe can't be checked.
func TestSchemaFieldNames(t *testing.T) {
	schema := []map[string]any{
		{"implementation": "Newznab", "fields": []any{map[string]any{"name": "baseUrl"}, map[string]any{"name": "apiKey"}}},
		{"implementation": "Torznab"},
	}

	names, ok := SchemaFieldNames(schema, "newznab")
	require.True(t, ok, "the implementation's case doesn't matter")
	assert.Equal(t, map[string]bool{"baseUrl": true, "apiKey": true}, names)

	_, ok = SchemaFieldNames(schema, "Torznab")
	assert.False(t, ok, "a definition without fields describes nothing to check")
	_, ok = SchemaFieldNames(schema, "Missing")
	assert.False(t, ok)
}

func TestExtraFieldsLeavesOutWhatTheConnectionSets(t *testing.T) {
	fields := []commonv1alpha1.ConfigField{
		{Name: "host"}, {Name: "tvCategory"}, {Name: "apiKey"}, {Name: "initialState"}, {Name: "category"},
	}
	assert.Equal(t, []commonv1alpha1.ConfigField{{Name: "initialState"}, {Name: "category"}},
		ExtraFields(fields, "tvCategory"))
}

func qbitSchema() []map[string]any {
	return []map[string]any{
		{
			"implementation": "QBittorrent",
			"fields": []any{
				map[string]any{"name": "host"},
				map[string]any{"name": "port"},
				map[string]any{"name": "tvCategory"},
				map[string]any{"name": "tvImportedCategory"},
			},
		},
		{
			"implementation": "Sabnzbd",
			"fields":         []any{map[string]any{"name": "apiKey"}},
		},
	}
}

func TestValidateFieldNamesAcceptsKnownFields(t *testing.T) {
	assert.NoError(t, ValidateFieldNames(qbitSchema(), "QBittorrent", []string{"host", "tvCategory"}), "valid fields rejected")
}

// The apps store an unknown field and answer 2xx, so a typo has to be caught here
// or it is silently inert.
func TestValidateFieldNamesRejectsTypos(t *testing.T) {
	err := ValidateFieldNames(qbitSchema(), "QBittorrent", []string{"tvCatagory"})
	require.Error(t, err, "a misspelled field was accepted")
	assert.ErrorContains(t, err, "tvCatagory", "error does not name the offending field")
	assert.ErrorContains(t, err, "tvCategory", "error does not list the accepted names, so it is not actionable")
}

func TestValidateFieldNamesIsCaseInsensitiveOnImplementation(t *testing.T) {
	assert.Error(t, ValidateFieldNames(qbitSchema(), "qbittorrent", []string{"nope"}),
		"implementation lookup should not be case sensitive")
}

// An unknown implementation or unreadable schema must not block a write, since the
// operator cannot tell a bad field from an app it does not have a schema for.
func TestValidateFieldNamesSkipsWhenSchemaUnknown(t *testing.T) {
	assert.NoError(t, ValidateFieldNames(qbitSchema(), "Deluge", []string{"anything"}), "unknown implementation should skip validation")
	assert.NoError(t, ValidateFieldNames(nil, "QBittorrent", []string{"anything"}), "absent schema should skip validation")
}

func TestValidateFieldsRejectsAnEmptyValueForAFieldThatNeedsOne(t *testing.T) {
	schema := []map[string]any{{"implementation": "Torznab", "fields": []any{
		map[string]any{"name": "apiPath", "value": "/api"},
		map[string]any{"name": "additionalParameters"},
		map[string]any{"name": "seedCriteria.seedRatio"},
		map[string]any{"name": "minimumSeeders", "value": float64(1)},
		map[string]any{"name": "rejectBlocklistedTorrentHashesWhileGrabbing", "value": false},
		map[string]any{"name": "categories", "value": []any{}},
	}}}
	validate := func(name, raw string) error {
		return ValidateFields(schema, "Torznab", []commonv1alpha1.ConfigField{{Name: name, Value: rawValue(raw)}})
	}

	for _, name := range []string{"apiPath", "additionalParameters", "seedCriteria.seedRatio"} {
		assert.NoError(t, validate(name, `""`), name)
	}
	assert.NoError(t, validate("minimumSeeders", `0`))
	assert.NoError(t, validate("categories", `[]`))
	for name, usual := range map[string]string{
		"minimumSeeders": "1", "rejectBlocklistedTorrentHashesWhileGrabbing": "false", "categories": "[]",
	} {
		err := validate(name, `""`)
		require.EqualError(t, err, "Torznab can't leave "+name+" empty; give it a value such as "+usual)
		assert.Equal(t, failure.InvalidConfig, failure.KindOf(err))
	}
	assert.ErrorContains(t, validate("minSeeders", `1`), "does not accept field(s) minSeeders")
}

func TestSchemaConfigContractComesFromTheAppSchema(t *testing.T) {
	schema := []map[string]any{
		{"implementation": "CustomImport", "configContract": "CustomSettings"},
		{"implementation": "TraktPopularImport", "configContract": "TraktPopularSettings"},
	}
	assert.Equal(t, "CustomSettings", SchemaConfigContract(schema, "customimport", ""),
		"the implementation+Settings guess is not what the app expects")
	assert.Equal(t, "Declared", SchemaConfigContract(schema, "CustomImport", "Declared"), "a declared contract must win")
	assert.Empty(t, SchemaConfigContract(nil, "CustomImport", ""), "an unreadable schema must leave the builder's fallback")
}

func TestUnsupportedEventsAreTheOnesTheImplementationLacks(t *testing.T) {
	schema := []map[string]any{{"implementation": "Webhook", "onGrab": false, "onReleaseImport": false, "includeHealthWarnings": false}}
	payload := map[string]any{"name": "hook", "onGrab": true, "onDownload": true, "onHealthRestored": true, "includeHealthWarnings": true}
	got := UnsupportedEvents(schema, "Webhook", payload)
	assert.Equal(t, []string{"onDownload", "onHealthRestored"}, got)
	assert.Nil(t, UnsupportedEvents(nil, "Webhook", payload), "an unreadable schema must not reject events")
}
