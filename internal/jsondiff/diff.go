// Package jsondiff merges a declared item over the app's and tells whether
// they differ, leaving what the resource doesn't declare as it is.
package jsondiff

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strconv"

	"github.com/kyleseneker/arrchitect/internal/secrets"
)

// MergeOutcome is the result of overlaying desired state onto current state.
type MergeOutcome struct {
	// Merged is the body to send, carrying the real secret values.
	Merged map[string]any
	// Changed reports whether anything the app can actually show back differs.
	Changed bool
	// SecretDigest hashes the desired values that landed on fields the app
	// masks on read. Empty when the resource has no such fields.
	SecretDigest string
}

// MergeDesiredOverCurrent takes the current state from the API and overlays
// the desired state from the CR spec. Fields not set in desired are preserved
// from current. Returns the merged result and whether any changes were detected.
func MergeDesiredOverCurrent(current map[string]any, desired any) (map[string]any, bool, error) {
	out, err := MergeDesired(current, desired)
	return out.Merged, out.Changed, err
}

// MergeDesired is MergeDesiredOverCurrent with the masked-field digest the
// caller needs to notice a rotated secret.
func MergeDesired(current map[string]any, desired any) (MergeOutcome, error) {
	// Marshal desired to JSON, then unmarshal to map to get only non-nil fields
	desiredJSON, err := json.Marshal(desired)
	if err != nil {
		return MergeOutcome{}, fmt.Errorf("marshaling desired state: %w", err)
	}

	var desiredMap map[string]any
	if err := json.Unmarshal(desiredJSON, &desiredMap); err != nil {
		return MergeOutcome{}, fmt.Errorf("unmarshaling desired state: %w", err)
	}

	merged := deepCopyMap(current)

	for k, v := range desiredMap {
		if existing, ok := merged[k]; ok {
			merged[k] = mergeValue(existing, v)
			continue
		}
		merged[k] = v
	}

	// A field the app masks on read cannot be compared, so it is not drift.
	// Collect what was overlaid onto those fields instead: a change there is
	// only visible by remembering what was last written.
	var masked []string
	changed := differs(current, merged, &masked)

	return MergeOutcome{Merged: merged, Changed: changed, SecretDigest: secrets.Digest(masked)}, nil
}

// differs walks current against merged and reports whether they differ,
// treating a masked current value as equal to whatever replaced it. Desired
// values landing on masked fields are appended to masked.
func differs(current, merged any, masked *[]string) bool {
	if secrets.IsMasked(current) {
		if s, ok := merged.(string); ok && !secrets.IsMasked(merged) {
			*masked = append(*masked, s)
		}
		return false
	}

	curMap, curIsMap := current.(map[string]any)
	mergedMap, mergedIsMap := merged.(map[string]any)
	// Every field is walked, past the first difference, so the digest holds
	// all the secrets whatever else changed.
	if curIsMap && mergedIsMap {
		changed := false
		for k := range curMap {
			if _, ok := mergedMap[k]; !ok {
				changed = true
			}
		}
		for k, mv := range mergedMap {
			cv, ok := curMap[k]
			if !ok {
				// Sonarr, Radarr, Lidarr, Readarr and Prowlarr leave the value
				// out of a field that's unset, so an empty one matches it.
				changed = changed || k != "value" || mv != ""
				continue
			}
			if differs(cv, mv, masked) {
				changed = true
			}
		}
		return changed
	}

	curSlice, curIsSlice := current.([]any)
	mergedSlice, mergedIsSlice := merged.([]any)
	if curIsSlice && mergedIsSlice {
		// mergeNamedObjectSlice preserves the order of current and appends
		// anything new, so equal lengths mean index-wise correspondence.
		changed := len(curSlice) != len(mergedSlice)
		for i := range min(len(curSlice), len(mergedSlice)) {
			if differs(curSlice[i], mergedSlice[i], masked) {
				changed = true
			}
		}
		return changed
	}

	return !sameScalar(current, merged)
}

// Equal compares JSON values for reporting using the same scalar normalization as merging.
func Equal(a, b any) bool { return sameScalar(a, b) }

func sameScalar(a, b any) bool {
	return reflect.DeepEqual(a, b) || sameFloat(a, b) || sameScalarText(a, b)
}

// maxULPs is how far apart two doubles may sit and still be the same value.
// Tdarr stores flow node positions one unit in the last place off what was
// written, so an exact comparison never settles.
const maxULPs = 4

func sameFloat(a, b any) bool {
	x, ok := a.(float64)
	if !ok {
		return false
	}
	y, ok := b.(float64)
	if !ok || math.IsNaN(x) || math.IsNaN(y) || math.Signbit(x) != math.Signbit(y) {
		return false
	}
	d := int64(math.Float64bits(x)) - int64(math.Float64bits(y))
	return d >= -maxULPs && d <= maxULPs
}

// sameScalarText treats a string as equal to the number or boolean the app
// stores for it. Several CRD fields take strings (Prowlarr field values, quoted
// ports), the apps accept them and read back typed values, and comparing types
// would rewrite the setting on every pass.
func sameScalarText(current, merged any) bool {
	text := func(v any) (string, bool) {
		switch x := v.(type) {
		case float64:
			return strconv.FormatFloat(x, 'f', -1, 64), true
		case int:
			return strconv.Itoa(x), true
		case bool:
			return strconv.FormatBool(x), true
		}
		return "", false
	}
	if s, ok := merged.(string); ok {
		t, ok := text(current)
		return ok && s == t
	}
	if s, ok := current.(string); ok {
		t, ok := text(merged)
		return ok && s == t
	}
	return false
}

// mergeValue recurses into nested objects and into arrays of named objects,
// so a partial "fields" array does not discard entries the CR omitted.
func mergeValue(current, desired any) any {
	curMap, curIsMap := current.(map[string]any)
	desMap, desIsMap := desired.(map[string]any)
	if curIsMap && desIsMap {
		out := deepCopyMap(curMap)
		for k, v := range desMap {
			if existing, ok := out[k]; ok {
				out[k] = mergeValue(existing, v)
				continue
			}
			out[k] = v
		}
		return out
	}

	curSlice, curIsSlice := current.([]any)
	desSlice, desIsSlice := desired.([]any)
	if curIsSlice && desIsSlice && isNamedObjectSlice(curSlice) && isNamedObjectSlice(desSlice) {
		return mergeNamedObjectSlice(curSlice, desSlice)
	}

	return desired
}

func isNamedObjectSlice(s []any) bool {
	if len(s) == 0 {
		return false
	}
	for _, e := range s {
		m, ok := e.(map[string]any)
		if !ok {
			return false
		}
		if _, ok := m["name"].(string); !ok {
			return false
		}
	}
	return true
}

func mergeNamedObjectSlice(current, desired []any) []any {
	out := deepCopySlice(current)
	index := make(map[string]int, len(out))
	for i, e := range out {
		if m, ok := e.(map[string]any); ok {
			if name, ok := m["name"].(string); ok {
				index[name] = i
			}
		}
	}

	for _, e := range desired {
		m, ok := e.(map[string]any)
		if !ok {
			continue
		}
		name, _ := m["name"].(string)
		if i, found := index[name]; found {
			out[i] = mergeValue(out[i], m)
			continue
		}
		out = append(out, e)
	}

	return out
}

func deepCopyMap(m map[string]any) map[string]any {
	result := make(map[string]any, len(m))
	for k, v := range m {
		switch val := v.(type) {
		case map[string]any:
			result[k] = deepCopyMap(val)
		case []any:
			result[k] = deepCopySlice(val)
		default:
			result[k] = v
		}
	}
	return result
}

func deepCopySlice(s []any) []any {
	result := make([]any, len(s))
	for i, v := range s {
		switch val := v.(type) {
		case map[string]any:
			result[i] = deepCopyMap(val)
		case []any:
			result[i] = deepCopySlice(val)
		default:
			result[i] = v
		}
	}
	return result
}

// Covers reports whether current already holds everything desired declares.
// Keys desired leaves out are ignored, arrays compare in order element by
// element, and scalars match across the representations apps read back: a
// number or bool as text, a bool as 0/1, and a double a few units in the last
// place off. It suits documents an app stores whole (Tdarr libraries and flows,
// Bazarr profiles), where merging arrays by name could pair up elements that
// merely share a display name.
func Covers(current, desired any) bool {
	switch d := desired.(type) {
	case map[string]any:
		c, ok := current.(map[string]any)
		if !ok {
			return false
		}
		for k, dv := range d {
			if !Covers(c[k], dv) {
				return false
			}
		}
		return true
	case []any:
		c, ok := current.([]any)
		if !ok || len(c) != len(d) {
			return false
		}
		for i := range d {
			if !Covers(c[i], d[i]) {
				return false
			}
		}
		return true
	case bool:
		if c, ok := current.(float64); ok {
			return (c != 0) == d
		}
	case string:
		// A masked secret cannot be read back, so it cannot be shown to differ.
		if secrets.IsMasked(current) {
			return true
		}
	}
	return sameScalar(current, desired)
}
