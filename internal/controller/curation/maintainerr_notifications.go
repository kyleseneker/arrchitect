package curation

import (
	"context"
	"fmt"
	"maps"
	"slices"

	curationv1alpha1 "github.com/kyleseneker/arrchitect/api/curation/v1alpha1"
	maintainerrclient "github.com/kyleseneker/arrchitect/internal/client/maintainerr"
	"github.com/kyleseneker/arrchitect/internal/controller/secretref"
	"github.com/kyleseneker/arrchitect/internal/engine"
	"github.com/kyleseneker/arrchitect/internal/failure"
	"github.com/kyleseneker/arrchitect/internal/jsondiff"
)

const notificationsKind = "notifications"

// defaultAboutScale is the lead time Maintainerr's UI gives a new notification.
const defaultAboutScale = 3

// notifications saves each declared notification and returns every
// notification Maintainerr has by name, for the rule groups that name them.
func (s *maintainerrSync) notifications(ctx context.Context, declared []curationv1alpha1.MaintainerrNotification) (engine.NamedIDs, []error) {
	stored, err := s.mc.ListNotifications(ctx)
	if err != nil {
		return nil, []error{fmt.Errorf("notifications: listing: %w", err)}
	}
	var errs []error
	for i := range declared {
		if err := s.notification(ctx, &declared[i], stored); err != nil {
			errs = append(errs, fmt.Errorf("%s(%s): %w", notificationsKind, declared[i].Name, err))
		}
	}
	if len(declared) > 0 && !s.Observe {
		if stored, err = s.mc.ListNotifications(ctx); err != nil {
			return nil, append(errs, fmt.Errorf("notifications: listing: %w", err))
		}
	}
	return engine.NamedIDsOf(stored, "name"), errs
}

func (s *maintainerrSync) notification(ctx context.Context, n *curationv1alpha1.MaintainerrNotification, stored []map[string]any) error {
	values, err := secretref.FieldValues(ctx, s.c, s.namespace, "options", n.Options)
	if err != nil {
		return err
	}

	current, _, err := engine.One(stored, engine.Field("name"), n.Name, "maintainerr", notificationsKind)
	if err != nil {
		return err
	}
	body, err := notificationBody(n, values, current)
	if err != nil {
		return err
	}
	if current == nil {
		change := engine.Describe(notificationsKind, n.Name, engine.Create, nil, body, false)
		return s.ApplyChange(change, s.created(notificationsKind, n.Name, func() error { return s.mc.SaveNotification(ctx, body) }))
	}
	if jsondiff.Covers(current, mustJSON(body)) {
		return nil
	}
	body["id"] = current["id"]
	return s.ApplyPatch(notificationsKind, n.Name, current, body, func() error { return s.mc.SaveNotification(ctx, body) })
}

// notificationBody is the whole notification Maintainerr saves, since a save
// replaces every field: what the spec leaves out comes from Maintainerr's copy,
// or a new notification's defaults.
func notificationBody(n *curationv1alpha1.MaintainerrNotification, values map[string]any, current map[string]any) (map[string]any, error) {
	body := map[string]any{
		"name": n.Name, "agent": n.Agent, "enabled": true, "types": []any{}, "aboutScale": defaultAboutScale,
	}
	options := map[string]any{}
	if current != nil {
		for _, key := range []string{"enabled", "types", "aboutScale"} {
			if v, ok := current[key]; ok && v != nil {
				body[key] = v
			}
		}
		if stored, ok := current["options"].(map[string]any); ok {
			maps.Copy(options, stored)
		}
	}
	if n.Enabled != nil {
		body["enabled"] = *n.Enabled
	}
	if n.AboutScale != 0 {
		body["aboutScale"] = n.AboutScale
	}
	if n.Types != nil {
		types := make([]int, 0, len(n.Types))
		for _, name := range n.Types {
			t, ok := maintainerrclient.NotificationTypes[name]
			if !ok {
				return nil, failure.InvalidConfig.Errorf("unknown notification type %q", name)
			}
			types = append(types, t)
		}
		slices.Sort(types)
		body["types"] = types
	}
	maps.Copy(options, values)
	body["options"] = options
	return body, nil
}

// notificationIDs resolves the notifications a rule group names.
func notificationIDs(names []string, ids engine.NamedIDs) ([]any, error) {
	resolved := make([]int, 0, len(names))
	for _, name := range names {
		id, err := oneNamed(ids, notificationsKind, name)
		if err != nil {
			return nil, err
		}
		resolved = append(resolved, id)
	}
	slices.Sort(resolved)
	out := make([]any, 0, len(resolved))
	for _, id := range slices.Compact(resolved) {
		out = append(out, map[string]any{"id": id})
	}
	return out, nil
}
