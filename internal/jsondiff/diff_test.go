package jsondiff

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testModified = "modified"

func TestMergeDesiredOverCurrent(t *testing.T) {
	tests := []struct {
		name        string
		current     map[string]any
		desired     any
		wantChanged bool
		wantKeys    map[string]any
	}{
		{
			name:        "no changes",
			current:     map[string]any{"a": "1", "b": "2"},
			desired:     map[string]any{"a": "1", "b": "2"},
			wantChanged: false,
			wantKeys:    map[string]any{"a": "1", "b": "2"},
		},
		{
			name:        "override existing field",
			current:     map[string]any{"a": "1", "b": "2"},
			desired:     map[string]any{"b": "changed"},
			wantChanged: true,
			wantKeys:    map[string]any{"a": "1", "b": "changed"},
		},
		{
			name:        "add new field",
			current:     map[string]any{"a": "1"},
			desired:     map[string]any{"b": "new"},
			wantChanged: true,
			wantKeys:    map[string]any{"a": "1", "b": "new"},
		},
		{
			name:        "preserve unset fields",
			current:     map[string]any{"a": "1", "b": "2", "c": "3"},
			desired:     map[string]any{"a": "updated"},
			wantChanged: true,
			wantKeys:    map[string]any{"a": "updated", "b": "2", "c": "3"},
		},
		{
			name:        "desired as struct",
			current:     map[string]any{"name": "old"},
			desired:     struct{ Name string }{Name: "new"},
			wantChanged: true,
			wantKeys:    map[string]any{"Name": "new", "name": "old"},
		},
		{
			name:        "empty desired no change",
			current:     map[string]any{"a": "1"},
			desired:     map[string]any{},
			wantChanged: false,
			wantKeys:    map[string]any{"a": "1"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			merged, changed, err := MergeDesiredOverCurrent(tt.current, tt.desired)
			require.NoError(t, err)
			assert.Equal(t, tt.wantChanged, changed)
			for k, v := range tt.wantKeys {
				assert.Equal(t, v, merged[k], "key %q", k)
			}
		})
	}
}

func TestMergeDesiredOverCurrent_Error(t *testing.T) {
	// Channels can't be marshaled to JSON
	_, _, err := MergeDesiredOverCurrent(map[string]any{}, make(chan int))
	assert.Error(t, err)
}

func TestDeepCopyMap(t *testing.T) {
	original := map[string]any{
		"nested": map[string]any{"key": "value"},
		"slice":  []any{"a", "b"},
		"scalar": 42,
	}
	copied := deepCopyMap(original)

	// Modify the copy
	copied["nested"].(map[string]any)["key"] = testModified
	copied["slice"].([]any)[0] = testModified
	copied["scalar"] = 99

	// Original should be unchanged
	assert.Equal(t, "value", original["nested"].(map[string]any)["key"])
	assert.Equal(t, "a", original["slice"].([]any)[0])
	assert.Equal(t, 42, original["scalar"])
}

func TestDeepCopySlice(t *testing.T) {
	original := []any{
		map[string]any{"key": "value"},
		[]any{1, 2},
		"scalar",
	}
	copied := deepCopySlice(original)

	// Modify the copy
	copied[0].(map[string]any)["key"] = testModified
	copied[1].([]any)[0] = 99

	// Original should be unchanged
	assert.Equal(t, "value", original[0].(map[string]any)["key"])
	assert.Equal(t, 1, original[1].([]any)[0])
}

func TestMergePreservesUnmanagedFieldEntries(t *testing.T) {
	currentJSON := `{
	  "id": 3, "name": "TorrentLeech", "implementation": "TorrentleechAPI",
	  "fields": [
	    {"name":"baseUrl","value":"https://x.org","order":0,"type":"textbox"},
	    {"name":"minimumSeeders","value":5,"order":1,"type":"number"},
	    {"name":"seedCriteria.seedRatio","value":2.0,"order":2,"type":"number"},
	    {"name":"additionalParameters","value":"&freeleech=1","order":3,"type":"textbox"}
	  ]}`
	var current map[string]any
	require.NoError(t, json.Unmarshal([]byte(currentJSON), &current))

	desired := map[string]any{
		"name": "TorrentLeech",
		"fields": []any{
			map[string]any{"name": "baseUrl", "value": "https://x.org"},
		},
	}

	merged, changed, err := MergeDesiredOverCurrent(current, desired)
	require.NoError(t, err)

	fields, ok := merged["fields"].([]any)
	require.True(t, ok, "fields missing from merged output")
	require.Len(t, fields, 4, "expected 4 field entries preserved")
	for _, f := range fields {
		m := f.(map[string]any)
		if m["name"] == "minimumSeeders" {
			assert.Equal(t, float64(5), m["value"], "minimumSeeders was clobbered")
		}
		if m["name"] == "baseUrl" {
			assert.Equal(t, float64(0), m["order"], "baseUrl lost its API metadata: %v", m)
		}
	}
	assert.False(t, changed, "declaring an already-matching value reported changed=true; this re-PUTs forever")
}

func TestMergeAppliesFieldValueChange(t *testing.T) {
	current := map[string]any{
		"name": "TL",
		"fields": []any{
			map[string]any{"name": "minimumSeeders", "value": float64(5), "order": float64(1)},
		},
	}
	desired := map[string]any{
		"fields": []any{
			map[string]any{"name": "minimumSeeders", "value": float64(9)},
		},
	}
	merged, changed, err := MergeDesiredOverCurrent(current, desired)
	require.NoError(t, err)
	require.True(t, changed, "a real value change must report changed=true")
	f := merged["fields"].([]any)[0].(map[string]any)
	assert.Equal(t, float64(9), f["value"], "value not applied")
	assert.Equal(t, float64(1), f["order"], "metadata lost while applying a change: %v", f)
}

func TestMergeSettlesAFieldClearedWithAnEmptyValue(t *testing.T) {
	desired := map[string]any{"fields": []any{map[string]any{"name": "seedCriteria.seedRatio", "value": ""}}}
	field := func(extra map[string]any) map[string]any {
		f := map[string]any{"name": "seedCriteria.seedRatio", "type": "number"}
		maps.Copy(f, extra)
		return map[string]any{"fields": []any{f}}
	}

	merged, changed, err := MergeDesiredOverCurrent(field(map[string]any{"value": 1.5}), desired)
	require.NoError(t, err)
	assert.True(t, changed, "the ratio has to be cleared")
	assert.Empty(t, merged["fields"].([]any)[0].(map[string]any)["value"])

	_, changed, err = MergeDesiredOverCurrent(field(map[string]any{"value": float64(0)}), desired)
	require.NoError(t, err)
	assert.True(t, changed, "a ratio of 0 isn't an unset one")

	_, changed, err = MergeDesiredOverCurrent(field(nil), desired)
	require.NoError(t, err)
	assert.False(t, changed, "the app leaves out the value of an unset field, so clearing it again rewrites it on every pass")

	_, changed, err = MergeDesiredOverCurrent(map[string]any{"name": "x"}, map[string]any{"serverName": ""})
	require.NoError(t, err)
	assert.True(t, changed, "a setting the app doesn't return isn't known to be empty")
}

func TestMergeAppendsNewFieldEntry(t *testing.T) {
	current := map[string]any{
		"fields": []any{
			map[string]any{"name": "baseUrl", "value": "https://x"},
		},
	}
	desired := map[string]any{
		"fields": []any{
			map[string]any{"name": "apiKey", "value": "abc"},
		},
	}
	merged, _, err := MergeDesiredOverCurrent(current, desired)
	require.NoError(t, err)
	assert.Len(t, merged["fields"].([]any), 2, "expected existing + appended = 2 entries")
}

// Prowlarr field values are strings in the CRD; the app reads them back typed.
func TestStringMatchingTheAppsTypedValueIsNotDrift(t *testing.T) {
	current := map[string]any{"fields": []any{
		map[string]any{"name": "port", "value": float64(8080)},
		map[string]any{"name": "useSsl", "value": false},
	}}
	desired := map[string]any{"fields": []any{
		map[string]any{"name": "port", "value": "8080"},
		map[string]any{"name": "useSsl", "value": "false"},
	}}
	_, changed, err := MergeDesiredOverCurrent(current, desired)
	require.NoError(t, err)
	assert.False(t, changed, "a quoted 8080 is the app's 8080; comparing types rewrites it on every pass")

	desired["fields"].([]any)[0].(map[string]any)["value"] = "9090"
	_, changed, _ = MergeDesiredOverCurrent(current, desired)
	assert.True(t, changed, "a different value must still be drift")
}

func TestCoversComparesOnlyWhatIsDeclared(t *testing.T) {
	current := map[string]any{
		"name": "English", "tag": nil, "originalFormat": float64(0), "port": float64(8080),
		"items": []any{map[string]any{"id": float64(1), "language": "en", "extra": "kept"}},
	}
	assert.True(t, Covers(current, map[string]any{
		"name": "English", "originalFormat": false, "port": "8080",
		"items": []any{map[string]any{"id": float64(1), "language": "en"}},
	}), "undeclared keys, 0 for false and quoted numbers are not differences")

	assert.False(t, Covers(current, map[string]any{"name": "Spanish"}))
	assert.False(t, Covers(current, map[string]any{"items": []any{}}), "a different length is a change")
	assert.False(t, Covers(current, map[string]any{"missing": "x"}))
	assert.False(t, Covers([]any{"a", "b"}, []any{"b", "a"}), "arrays are ordered")
}

func TestCoversTreatsAMaskedSecretAsUnverifiable(t *testing.T) {
	assert.True(t, Covers(map[string]any{"password": "<redacted>"}, map[string]any{"password": "s3cret"}))
	assert.True(t, Covers(map[string]any{"apiKey": "********"}, map[string]any{"apiKey": "k"}))
}

// Tdarr stores a flow node at -1336.701781403213 when sent -1336.7017814032133.
func TestAdjacentDoublesAreTheSameValue(t *testing.T) {
	stored := map[string]any{"position": map[string]any{"x": 941.5713266286092, "y": -1336.701781403213}}
	sent := map[string]any{"position": map[string]any{"x": 941.5713266286093, "y": -1336.7017814032133}}
	assert.True(t, Covers(stored, sent))
	_, changed, err := MergeDesiredOverCurrent(stored, sent)
	require.NoError(t, err)
	assert.False(t, changed)

	moved := map[string]any{"position": map[string]any{"x": 941.58, "y": -1336.7017814032133}}
	assert.False(t, Covers(stored, moved), "a moved node is still a change")
	_, changed, _ = MergeDesiredOverCurrent(stored, moved)
	assert.True(t, changed, "a moved node is still a change")

	assert.False(t, Covers(0.5, -0.5))
	assert.False(t, Covers(math.NaN(), math.NaN()))
	assert.True(t, Covers(0.0, math.Copysign(0, -1)))
}

// The apps return "********" for secret fields on read, so comparing the real
// value against what comes back always reports drift and the write never
// settles. A masked field is unverifiable, not drifted.
func TestMergeDesiredMaskedFieldIsNotDrift(t *testing.T) {
	current := map[string]any{
		"name": "Jellyfin",
		"fields": []any{
			map[string]any{"name": "host", "value": "jellyfin.svc"},
			map[string]any{"name": "apiKey", "value": "********"},
		},
	}
	desired := map[string]any{
		"name": "Jellyfin",
		"fields": []any{
			map[string]any{"name": "host", "value": "jellyfin.svc"},
			map[string]any{"name": "apiKey", "value": "real-api-key"},
		},
	}

	out, err := MergeDesired(current, desired)
	require.NoError(t, err)
	assert.False(t, out.Changed, "a masked field must not read as drift")
	assert.NotEmpty(t, out.SecretDigest, "the desired secret must be digested")

	// The body still has to carry the real secret, so a write for any other
	// reason sets the right value rather than storing the mask.
	fields := out.Merged["fields"].([]any)
	apiKey := fields[1].(map[string]any)
	assert.Equal(t, "real-api-key", apiKey["value"])
}

func TestMergeDesiredRealDriftStillDetectedAlongsideMask(t *testing.T) {
	current := map[string]any{
		"name": "qBittorrent",
		"fields": []any{
			map[string]any{"name": "password", "value": "********"},
			map[string]any{"name": "tvCategory", "value": "wrong"},
		},
	}
	desired := map[string]any{
		"name": "qBittorrent",
		"fields": []any{
			map[string]any{"name": "password", "value": "pw"},
			map[string]any{"name": "tvCategory", "value": "tv"},
		},
	}

	out, err := MergeDesired(current, desired)
	require.NoError(t, err)
	assert.True(t, out.Changed, "a real field change must still be drift")
}

// The digest recorded after a write for another field must match the one the
// next, unchanged pass computes, or that pass writes the secrets again.
func TestMergeDesiredDigestsEverySecretAlongsideDrift(t *testing.T) {
	current := map[string]any{"api_key": "<redacted>", "cookie": "<redacted>", "list": []any{"a"}}
	desired := map[string]any{"api_key": "key", "cookie": "session", "list": []any{"a", "b"}}
	settled := map[string]any{"api_key": "<redacted>", "cookie": "<redacted>", "list": []any{"a", "b"}}
	for i := range 20 {
		current[fmt.Sprint("field", i)] = float64(0)
		desired[fmt.Sprint("field", i)] = 1
		settled[fmt.Sprint("field", i)] = float64(1)
	}
	after, err := MergeDesired(settled, desired)
	require.NoError(t, err)
	require.False(t, after.Changed)
	for range 10 {
		out, err := MergeDesired(current, desired)
		require.NoError(t, err)
		require.True(t, out.Changed)
		require.Equal(t, after.SecretDigest, out.SecretDigest)
	}
}

func TestMergeDesiredNoMaskedFieldsHasNoDigest(t *testing.T) {
	out, err := MergeDesired(
		map[string]any{"a": "1"},
		map[string]any{"a": "1"},
	)
	require.NoError(t, err)
	assert.False(t, out.Changed)
	assert.Empty(t, out.SecretDigest)
}
