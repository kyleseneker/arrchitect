package consistency

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"sigs.k8s.io/yaml"
)

// mirroredCapitals are field names copied from an app's own key, which
// spells the initialism in capitals.
var mirroredCapitals = map[string]bool{
	"enableIPv6":                true, // Jellyfin
	"enableLUFSScan":            true, // Jellyfin
	"enableUPnP":                true, // Jellyfin
	"isRemoteIPFilterBlacklist": true, // Jellyfin
	"remoteIPFilter":            true, // Jellyfin
	"jobHistorySizeLimitGB":     true, // Tdarr
}

var capitalRun = regexp.MustCompile(`[A-Z]{2,}`)

func TestAPIFieldNamesWriteInitialismsAsWords(t *testing.T) {
	files, err := filepath.Glob("../../config/crd/bases/*.yaml")
	require.NoError(t, err)
	require.NotEmpty(t, files)

	seen := map[string]bool{}
	for _, f := range files {
		data, err := os.ReadFile(f)
		require.NoError(t, err)
		var crd struct {
			Spec struct {
				Versions []struct {
					Schema struct {
						OpenAPIV3Schema map[string]any `json:"openAPIV3Schema"`
					} `json:"schema"`
				} `json:"versions"`
			} `json:"spec"`
		}
		require.NoError(t, yaml.Unmarshal(data, &crd))
		for _, v := range crd.Spec.Versions {
			walkProperties(v.Schema.OpenAPIV3Schema, func(name string) {
				if !capitalRun.MatchString(name) {
					return
				}
				seen[name] = true
				assert.True(t, mirroredCapitals[name],
					"%s: %q spells an initialism in capitals. Write it as a word (Url, Ssl, Cpu), or add it to mirroredCapitals if the app's own key is spelled that way",
					filepath.Base(f), name)
			})
		}
	}
	for name := range mirroredCapitals {
		assert.True(t, seen[name], "mirroredCapitals lists %q, which no CRD has", name)
	}
}

func walkProperties(schema map[string]any, visit func(string)) {
	if props, ok := schema["properties"].(map[string]any); ok {
		for name, sub := range props {
			visit(name)
			if m, ok := sub.(map[string]any); ok {
				walkProperties(m, visit)
			}
		}
	}
	for _, key := range []string{"items", "additionalProperties"} {
		if m, ok := schema[key].(map[string]any); ok {
			walkProperties(m, visit)
		}
	}
}

const tagLabelPattern = `^[a-zA-Z0-9-]+$`

var tagLabelFields = map[string]bool{
	"tagLabel": true, "tagLabels": true, "defaultTagLabels": true, "listSyncTagLabel": true,
	"exclusionTag": true, "removeProfileTags": true, "excludedTags": true,
}

// urlPaths are fields named like URLs that hold a path.
var urlPaths = map[string]bool{
	"bazarrs .spec.sonarr.baseUrl":  true,
	"bazarrs .spec.radarr.baseUrl":  true,
	"seerrs .spec.sonarr[].baseUrl": true,
	"seerrs .spec.radarr[].baseUrl": true,
}

// urlsWithNone are URLs the app takes empty, for none.
var urlsWithNone = map[string]bool{
	"seerrs .spec.main.applicationUrl":              true,
	"seerrs .spec.main.youtubeUrl":                  true,
	"seerrs .spec.sonarr[].externalUrl":             true,
	"seerrs .spec.radarr[].externalUrl":             true,
	"qbittorrents .spec.preferences.addTrackersUrl": true,
}

// portsWithNone are ports where the app reads 0 as no port.
var portsWithNone = map[string]bool{
	"autobrrs .spec.downloadClients[].port": true,
}

// tagsWithNone are tags the app takes empty, for none.
var tagsWithNone = map[string]bool{
	"bazarrs .spec.languages.profiles[].tag": true,
}

func TestAPIValuesOfOneKindShareTheirValidation(t *testing.T) {
	for crd, schema := range crdSpecs(t) {
		walkSchema(schema, ".spec", func(path, name string, prop map[string]any) {
			at := crd + " " + path
			switch typ, _ := prop["type"].(string); {
			case typ == "integer" && (name == "port" || strings.HasSuffix(name, "Port")):
				low := 1
				if portsWithNone[at] {
					low = 0
				}
				assert.EqualValues(t, low, prop["minimum"], "%s: a port is 1 to 65535, or add it to portsWithNone if the app reads 0 as no port", at)
				assert.EqualValues(t, 65535, prop["maximum"], "%s: a port is 1 to 65535", at)
			case typ == "string" && (name == "url" || strings.HasSuffix(name, "Url")) && !urlPaths[at]:
				pattern := "^https?://"
				if urlsWithNone[at] {
					pattern = "^$|^https?://"
				}
				assert.Equal(t, pattern, prop["pattern"],
					"%s: a URL starts with http:// or https://. Add it to urlPaths if it holds a path, or to urlsWithNone if it can be empty", at)
			case tagLabelFields[name] || strings.HasSuffix(path, ".tags[].label") || strings.HasSuffix(path, ".profiles[].tag"):
				if items, ok := prop["items"].(map[string]any); ok {
					prop = items
				}
				pattern := tagLabelPattern
				if tagsWithNone[at] {
					pattern = `^[a-zA-Z0-9-]*$`
				}
				assert.Equal(t, pattern, prop["pattern"], "%s: a tag label is letters, digits and hyphens, or add it to tagsWithNone if it can be empty", at)
			}
		})
	}
}

// crdSpecs is each CRD's spec schema, keyed by its plural. Each CRD serves
// one version.
func crdSpecs(t *testing.T) map[string]map[string]any {
	t.Helper()
	files, err := filepath.Glob("../../config/crd/bases/*.yaml")
	require.NoError(t, err)
	require.NotEmpty(t, files)
	out := map[string]map[string]any{}
	for _, f := range files {
		data, err := os.ReadFile(f)
		require.NoError(t, err)
		var crd struct {
			Spec struct {
				Versions []struct {
					Schema struct {
						OpenAPIV3Schema map[string]any `json:"openAPIV3Schema"`
					} `json:"schema"`
				} `json:"versions"`
			} `json:"spec"`
		}
		require.NoError(t, yaml.Unmarshal(data, &crd))
		require.Len(t, crd.Spec.Versions, 1, f)
		props, _ := crd.Spec.Versions[0].Schema.OpenAPIV3Schema["properties"].(map[string]any)
		spec, _ := props["spec"].(map[string]any)
		out[strings.TrimSuffix(strings.TrimPrefix(filepath.Base(f), "arrchitect.dev_"), ".yaml")] = spec
	}
	return out
}

func walkSchema(schema map[string]any, path string, visit func(path, name string, prop map[string]any)) {
	if props, ok := schema["properties"].(map[string]any); ok {
		for name, sub := range props {
			m, ok := sub.(map[string]any)
			if !ok {
				continue
			}
			visit(path+"."+name, name, m)
			walkSchema(m, path+"."+name, visit)
		}
	}
	if m, ok := schema["items"].(map[string]any); ok {
		walkSchema(m, path+"[]", visit)
	}
	if m, ok := schema["additionalProperties"].(map[string]any); ok {
		walkSchema(m, path+"{}", visit)
	}
}
