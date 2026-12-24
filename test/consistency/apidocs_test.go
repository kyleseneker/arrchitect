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

// crd-ref-docs leaves out, without a word, any package with a marker its
// controller-tools can't parse, so docs/api.md can lose a whole app while
// verify-api-docs passes. Every kind with a CRD must be a resource type there.
func TestAPIDocsListEveryKind(t *testing.T) {
	docs, err := os.ReadFile("../../docs/api.md")
	require.NoError(t, err)
	block := regexp.MustCompile(`(?s)### Resource Types\n(.*?)\n\n`).FindSubmatch(docs)
	require.NotNil(t, block, "docs/api.md has no Resource Types list")
	entries := regexp.MustCompile(`(?m)^- \[(\w+)\]`).FindAllSubmatch(block[1], -1)
	listed := make([]string, 0, len(entries))
	for _, m := range entries {
		listed = append(listed, string(m[1]))
	}

	crds, err := filepath.Glob("../../config/crd/bases/*.yaml")
	require.NoError(t, err)
	require.NotEmpty(t, crds)
	specs := crdSpecs(t)
	reference := string(docs)
	for _, path := range crds {
		raw, err := os.ReadFile(path)
		require.NoError(t, err)
		var crd struct {
			Spec struct {
				Names struct {
					Kind     string `json:"kind"`
					ListKind string `json:"listKind"`
					Plural   string `json:"plural"`
				} `json:"names"`
			} `json:"spec"`
		}
		require.NoError(t, yaml.Unmarshal(raw, &crd), "reading %s", path)
		names := crd.Spec.Names
		require.NotEmpty(t, names.Kind, "%s names no kind", path)
		assert.Contains(t, listed, names.Kind,
			"docs/api.md doesn't list it: check its package's markers parse with crd-ref-docs' controller-tools")

		// Filtering Kubernetes list wrappers by suffix also hid importLists and Autobrr's lists.
		assert.NotContains(t, listed, names.ListKind, "exclude the list wrapper in hack/api-docs.yaml")
		_, rest, found := strings.Cut(reference, "#### "+names.Kind+"Spec\n")
		require.True(t, found, "missing %sSpec in docs/api.md", names.Kind)
		table, _, _ := strings.Cut(rest, "\n#### ")
		fields, _ := specs[names.Plural]["properties"].(map[string]any)
		require.NotEmpty(t, fields, "%s has no spec fields", names.Kind)
		for field := range fields {
			assert.Contains(t, table, "| `"+field+"` ", "missing %s.spec.%s in docs/api.md", names.Kind, field)
		}
	}
}
