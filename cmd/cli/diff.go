package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	common "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
)

const maxDiffInput = 32 << 20

type diffResource struct {
	Kind     string `json:"kind"`
	Metadata struct {
		Name       string `json:"name"`
		Namespace  string `json:"namespace"`
		Generation int64  `json:"generation"`
	} `json:"metadata"`
	Status common.ConfigStatus `json:"status"`
	Items  []diffResource      `json:"items"`
}

func diffCommand(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	const usage = "Usage: kubectl get RESOURCE NAME -o json | arrchitect diff"
	if len(args) == 1 && (args[0] == "-h" || args[0] == helpFlag) {
		_, err := fmt.Fprintln(stdout, usage)
		return err
	}
	if len(args) != 0 || stdin == nil {
		return errors.New("diff reads kubectl JSON from stdin and takes no arguments")
	}
	data, err := io.ReadAll(io.LimitReader(stdin, maxDiffInput+1))
	if err != nil {
		return fmt.Errorf("reading observe plan: %w", err)
	}
	if len(data) > maxDiffInput {
		return errors.New("input exceeds 32 MiB")
	}
	var input diffResource
	if json.Unmarshal(data, &input) != nil {
		return errors.New("expected a Kubernetes resource or list as JSON; use kubectl get -o json")
	}
	resources := input.Items
	if resources == nil {
		resources = []diffResource{input}
	}
	for _, resource := range resources {
		if resource.Kind == "" || resource.Metadata.Name == "" {
			return errors.New("expected a Kubernetes resource with kind and metadata.name")
		}
		if err := renderResourceDiff(stdout, stderr, resource); err != nil {
			return err
		}
	}
	return nil
}

func renderResourceDiff(stdout, stderr io.Writer, resource diffResource) error {
	label := diffLabel(resource.Kind) + "/"
	if ns := resource.Metadata.Namespace; ns != "" {
		label += diffLabel(ns) + "/"
	}
	label += diffLabel(resource.Metadata.Name)
	status := resource.Status
	if resource.Metadata.Generation > 0 && status.ObservedGeneration != resource.Metadata.Generation {
		_, err := fmt.Fprintf(stderr, "%s: status has not observed this generation\n", label)
		return err
	}
	if len(status.Differences) == 0 {
		message := "no observe plan available"
		ready := conditionIs(status.Conditions, "Ready", metav1.ConditionTrue)
		if ready && conditionIs(status.Conditions, "Drifted", metav1.ConditionFalse) {
			message = "no observable differences"
		}
		_, err := fmt.Fprintf(stderr, "%s: %s\n", label, message)
		return err
	}
	if !conditionIs(status.Conditions, "Ready", metav1.ConditionTrue) {
		if _, err := fmt.Fprintf(stderr, "%s: observe plan may be incomplete\n", label); err != nil {
			return err
		}
	}
	if status.DifferencesTruncated != nil && *status.DifferencesTruncated {
		if _, err := fmt.Fprintf(stderr, "%s: observe plan was truncated\n", label); err != nil {
			return err
		}
	}
	var before, after []string
	for _, d := range status.Differences {
		old, next := diffLines(d)
		if old != "" {
			before = append(before, old)
		}
		if next != "" {
			after = append(after, next)
		}
	}
	return writeHunk(stdout, label, before, after)
}

func conditionIs(conditions []metav1.Condition, kind string, want metav1.ConditionStatus) bool {
	for _, c := range conditions {
		if c.Type == kind {
			return c.Status == want
		}
	}
	return false
}

var plainLabel = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

func diffLabel(s string) string {
	if plainLabel.MatchString(s) {
		return s
	}
	return strconv.QuoteToASCII(s)
}

func diffLines(d common.Difference) (before, after string) {
	parts := []string{diffLabel(d.Section)}
	for _, component := range []string{d.Item, d.Path} {
		if component != "" {
			parts = append(parts, diffLabel(component))
		}
	}
	path := strings.Join(parts, "/")
	old, next := "[current value not reported]", "[desired value not reported]"
	if d.Sensitive != nil && *d.Sensitive {
		old, next = "[current value redacted]", "[desired value redacted]"
	} else {
		old, next = diffValue(d.Current, old), diffValue(d.Desired, next)
	}
	switch d.Operation {
	case "create":
		return "", path + ": " + next
	case "delete":
		return path + ": " + old, ""
	case "update":
		return path + ": " + old, path + ": " + next
	default:
		return "", ""
	}
}

func diffValue(raw, fallback string) string {
	var value any
	if json.Unmarshal([]byte(raw), &value) != nil {
		return fallback
	}
	switch v := value.(type) {
	case string:
		return strconv.QuoteToASCII(v)
	case nil, bool, float64:
		return strings.TrimSpace(raw)
	case []any:
		var values []string
		for _, entry := range v {
			switch item := entry.(type) {
			case string:
				values = append(values, strconv.QuoteToASCII(item))
			case float64:
				values = append(values, strconv.FormatFloat(item, 'g', -1, 64))
			case bool:
				values = append(values, strconv.FormatBool(item))
			default:
				return fallback
			}
		}
		return "[" + strings.Join(values, ", ") + "]"
	default:
		return fallback
	}
}

func writeHunk(w io.Writer, label string, before, after []string) error {
	if len(before)+len(after) == 0 {
		return nil
	}
	start := func(lines []string) int {
		if len(lines) == 0 {
			return 0
		}
		return 1
	}
	format := "--- current/%s\n+++ desired/%s\n@@ -%d,%d +%d,%d @@ observe plan\n"
	if _, err := fmt.Fprintf(w, format, label, label, start(before), len(before), start(after), len(after)); err != nil {
		return err
	}
	for _, pair := range []struct {
		prefix string
		lines  []string
	}{{"-", before}, {"+", after}} {
		for _, line := range pair.lines {
			if _, err := fmt.Fprintln(w, pair.prefix+line); err != nil {
				return err
			}
		}
	}
	return nil
}
