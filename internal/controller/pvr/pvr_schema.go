package pvr

import (
	"context"
	"fmt"
	"strings"

	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	"github.com/kyleseneker/arrchitect/internal/failure"
	"github.com/kyleseneker/arrchitect/internal/httpapi"
	"github.com/kyleseneker/arrchitect/internal/provider"
)

// schemaProtocol returns the protocol the app's schema gives an implementation.
// Each implementation has exactly one, and the apps spell it differently
// (Lidarr: TorrentDownloadProtocol, the others: torrent), so the declared value
// is used only when the schema cannot be read.
func schemaProtocol(schema []map[string]any, implementation, declared string) string {
	if def := provider.SchemaDefinition(schema, implementation); def != nil {
		if protocol, _ := def["protocol"].(string); protocol != "" {
			return protocol
		}
	}
	return declared
}

// fetchSchema reads the schema listing for a kind. A schema that cannot be read
// yields no definitions, so validation is skipped rather than blocking a write.
func fetchSchema(ctx context.Context, client *httpapi.HTTPClient, apiVersion, kind string) []map[string]any {
	return provider.FetchSchema(ctx, client, fmt.Sprintf("/api/%s/%s/schema", apiVersion, kind))
}

// validateOptionFields checks each resource's free-form fields against the app's
// own schema. Failures are returned as messages rather than an error, so one bad
// field does not abandon the rest of the reconcile.
func validateOptionFields(ctx context.Context, client *httpapi.HTTPClient, apiVersion string, opts Options) []error {
	var problems []error

	check := func(kind, name, implementation string, fields []commonv1alpha1.ConfigField, schema []map[string]any) {
		if len(fields) == 0 {
			return
		}
		if err := provider.ValidateFieldNames(schema, implementation, provider.FieldNames(fields)); err != nil {
			problems = append(problems, fmt.Errorf("%s(%s): %w", kind, name, err))
		}
	}

	if len(opts.DownloadClients) > 0 {
		schema := opts.schema(ctx, client, apiVersion, "downloadclient")
		for _, dc := range opts.DownloadClients {
			check("downloadClients", dc.Name, dc.Implementation, dc.Fields, schema)
		}
	}
	if len(opts.Indexers) > 0 {
		schema := opts.schema(ctx, client, apiVersion, "indexer")
		for _, idx := range opts.Indexers {
			check("indexers", idx.Name, idx.Implementation, idx.Fields, schema)
		}
	}
	if len(opts.Notifications) > 0 {
		schema := opts.schema(ctx, client, apiVersion, "notification")
		for _, n := range opts.Notifications {
			check("notifications", n.Name, n.Implementation, n.Fields, schema)
			if events := provider.UnsupportedEvents(schema, n.Implementation, provider.NotificationPayload(n.Notification, nil)); len(events) > 0 {
				problems = append(problems, failure.InvalidConfig.Errorf("notifications(%s): %s has no %s event; it was not sent",
					n.Name, n.Implementation, strings.Join(events, ", ")))
			}
		}
	}
	if len(opts.ImportLists) > 0 {
		schema := opts.schema(ctx, client, apiVersion, "importlist")
		for _, il := range opts.ImportLists {
			check("importLists", il.Name, il.Implementation, il.Fields, schema)
		}
	}

	return problems
}

// withSchemas reads each provider kind's schema once, so validation and every
// reconcile stage share it.
func withSchemas(ctx context.Context, client *httpapi.HTTPClient, apiVersion string, opts Options) Options {
	opts.schemas = map[string][]map[string]any{}
	for kind, used := range map[string]bool{
		"downloadclient": len(opts.DownloadClients) > 0,
		"indexer":        len(opts.Indexers) > 0,
		"notification":   len(opts.Notifications) > 0,
		"importlist":     len(opts.ImportLists) > 0,
	} {
		if used {
			opts.schemas[kind] = fetchSchema(ctx, client, apiVersion, kind)
		}
	}
	return opts
}
