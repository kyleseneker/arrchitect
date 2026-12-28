package engine

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/kyleseneker/arrchitect/internal/failure"
	"github.com/kyleseneker/arrchitect/internal/httpapi"
)

// NamedIDs maps a name to every ID an app assigned it. Duplicates are retained
// so a reference can never silently choose one of multiple resources.
// Unreferenced duplicates do not block partial management.
type NamedIDs map[string][]int

// FetchNamedIDs lists path and indexes each item's ID by the given name field.
func FetchNamedIDs(ctx context.Context, client *httpapi.HTTPClient, path, field string) (NamedIDs, error) {
	items, err := client.GetJSONList(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("reading references from %s: %w", path, err)
	}
	return NamedIDsOf(items, field), nil
}

// NamedIDsOf indexes each item's ID by the given name field. An ID that isn't
// a positive whole number is recorded as 0.
func NamedIDsOf(items []map[string]any, field string) NamedIDs {
	ids := NamedIDs{}
	for _, item := range items {
		name, _ := item[field].(string)
		id, _ := item["id"].(float64)
		if id <= 0 || id != math.Trunc(id) || id > math.MaxInt32 {
			id = 0
		}
		ids[name] = append(ids[name], int(id))
	}
	return ids
}

// Find returns the ID of the single item with the given name; found is false
// when none has it. More than one is an error, so a reference never picks one
// of several items silently.
func (ids NamedIDs) Find(name string) (id int, found bool, err error) {
	switch values := ids[name]; len(values) {
	case 0:
		return 0, false, nil
	case 1:
		return values[0], true, nil
	default:
		return 0, true, Duplicated("", "items", name, len(values))
	}
}

// One returns the item of items whose name is name; found is false when none
// has it. More than one is InvalidConfig, so the operator never picks one of
// several items a resource could mean. app is the app's label and kind the
// kind of item, for that error.
func One[T any](items []T, nameOf func(T) string, name, app, kind string) (item T, found bool, err error) {
	n := 0
	for _, it := range items {
		if nameOf(it) != name {
			continue
		}
		if n == 0 {
			item = it
		}
		n++
	}
	if n > 1 {
		var zero T
		return zero, true, Duplicated(app, kind, name, n)
	}
	return item, n == 1, nil
}

// Field reads an item's string field, such as its name, for One.
func Field(key string) func(map[string]any) string {
	return func(item map[string]any) string {
		v, _ := item[key].(string)
		return v
	}
}

// Duplicated is the error for an app holding n items of kind named name, one
// of which a resource refers to. app is the app's label.
func Duplicated(app, kind, name string, n int) error {
	return failure.InvalidConfig.Wrap(errors.New(duplicatedMessage(app, kind, name, n)))
}

func duplicatedMessage(app, kind, name string, n int) string {
	who := "the app"
	if app != "" && app != "unknown" {
		who = httpapi.AppName(app)
	}
	return fmt.Sprintf("%s has %d %s named %q", who, n, kind, name)
}

// Plan adds the names among declared that ids lacks, each under a negative ID
// of its own. It stands for an item observe mode found the resource declares
// and the app lacks. A payload naming one differs from what the app has, so the
// item that refers to it is reported as a difference. Only observe mode plans,
// and it writes nothing, so the ID never reaches the app. Enforcing creates the
// items before they are referenced.
func (ids NamedIDs) Plan(declared ...string) {
	lowest := 0
	for _, values := range ids {
		for _, id := range values {
			lowest = min(lowest, id)
		}
	}
	for _, name := range declared {
		if _, ok := ids[name]; !ok {
			lowest--
			ids[name] = []int{lowest}
		}
	}
}

// Resolve returns the ID of the single resource with the given name.
func (ids NamedIDs) Resolve(name string) (int, error) {
	id, found, err := ids.Find(name)
	switch {
	case err != nil:
		return 0, err
	case !found:
		return 0, failure.ReferenceNotFound.Errorf("the app has no item named %q", name)
	case id == 0:
		return 0, fmt.Errorf("reference %q has an invalid ID", name)
	}
	return id, nil
}

// ResolveTags resolves tag labels to IDs. Nil means no tags were declared, and
// an empty list declares none.
func (ids NamedIDs) ResolveTags(labels []string) ([]int, error) {
	if labels == nil {
		return nil, nil
	}
	out := make([]int, 0, len(labels))
	for _, label := range labels {
		id, err := ids.Resolve(TagLabel(label))
		if err != nil {
			return nil, fmt.Errorf("tag: %w", err)
		}
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out, nil
}

// TagLabel is a tag label as the apps store it. Sonarr, Radarr, Lidarr, Readarr
// and Prowlarr lowercase a label when they save it.
func TagLabel(label string) string {
	return strings.ToLower(label)
}

// TagLabels is labels as the apps store them. A nil list stays nil.
func TagLabels(labels []string) []string {
	if labels == nil {
		return nil
	}
	out := make([]string, len(labels))
	for i, label := range labels {
		out[i] = TagLabel(label)
	}
	return out
}
