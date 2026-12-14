// Package downloads holds the qBittorrent and SABnzbd controllers.
package downloads

import (
	"context"
	"fmt"
	"maps"
	"net"
	"net/netip"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	downloadsv1alpha1 "github.com/kyleseneker/arrchitect/api/downloads/v1alpha1"
	qbclient "github.com/kyleseneker/arrchitect/internal/client/qbittorrent"
	"github.com/kyleseneker/arrchitect/internal/controller/reconciler"
	"github.com/kyleseneker/arrchitect/internal/engine"
	"github.com/kyleseneker/arrchitect/internal/failure"
	"github.com/kyleseneker/arrchitect/internal/httpapi"
	"github.com/kyleseneker/arrchitect/internal/secrets"
)

// QBittorrentReconciler reconciles a QBittorrent object.
type QBittorrentReconciler struct {
	client.Client
	APIReader client.Reader
	Recorder  events.EventRecorder
}

// +kubebuilder:rbac:groups=arrchitect.dev,resources=qbittorrents,verbs=get;list;watch;update;patch
// +kubebuilder:rbac:groups=arrchitect.dev,resources=qbittorrents/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=arrchitect.dev,resources=qbittorrents/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch

func (r *QBittorrentReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	return r.integration().Reconcile(ctx, r.Client, r.APIReader, r.Recorder, req)
}

// SetupWithManager sets up the controller with the Manager.
func (r *QBittorrentReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return r.integration().SetupWithManager(mgr, nil, r)
}

func (r *QBittorrentReconciler) integration() reconciler.Integration[*downloadsv1alpha1.QBittorrent, *qbclient.Client] {
	return reconciler.Integration[*downloadsv1alpha1.QBittorrent, *qbclient.Client]{
		App:     "qbittorrent",
		New:     func() *downloadsv1alpha1.QBittorrent { return &downloadsv1alpha1.QBittorrent{} },
		NewList: func() client.ObjectList { return &downloadsv1alpha1.QBittorrentList{} },
		Connect: r.connect,
		Check: func(ctx context.Context, qb *qbclient.Client, _ *downloadsv1alpha1.QBittorrent) error {
			return qb.Ping(ctx)
		},
		Sync:    r.sync,
		Cleanup: cleanupQBittorrent,
		Prune:   true,
	}
}

func (r *QBittorrentReconciler) sync(ctx context.Context, qb *qbclient.Client, config *downloadsv1alpha1.QBittorrent, pass *engine.Pass) []error {
	secret := func(ref commonv1alpha1.SecretKeyRef) (string, error) {
		return secrets.ResolveSecretKeyRef(ctx, r.Client, config.Namespace, ref)
	}
	var problems []error
	if config.Spec.Preferences != nil {
		if err := reconcileQBPreferences(ctx, qb, &pass.Writes, config.Spec.Preferences, secret); err != nil {
			log.FromContext(ctx).Error(err, "failed to reconcile preferences")
			problems = append(problems, fmt.Errorf("preferences: %w", err))
		}
	}
	if len(config.Spec.Categories) > 0 {
		problems = append(problems, reconcileQBCategories(ctx, qb, pass, config.Spec.Categories)...)
	}
	if len(config.Spec.RSSFeeds) > 0 {
		problems = append(problems, reconcileQBRSSFeeds(ctx, qb, pass, config.Spec.RSSFeeds)...)
	}
	if len(config.Spec.RSSRules) > 0 {
		problems = append(problems, reconcileQBRSSRules(ctx, qb, pass, config.Spec.RSSRules)...)
	}
	return problems
}

// secretResolver reads a Secret key the resource refers to.
type secretResolver func(commonv1alpha1.SecretKeyRef) (string, error)

// qbPreferencePayload maps spec fields to the keys qBittorrent's API expects.
func qbPreferencePayload(prefs *downloadsv1alpha1.QBittorrentPreferences, secret secretResolver) (map[string]any, error) {
	out := map[string]any{}
	v := reflect.ValueOf(prefs).Elem()
	for i := range v.NumField() {
		name, _, _ := strings.Cut(v.Type().Field(i).Tag.Get("json"), ",")
		field := v.Field(i)
		key, plain := qbclient.Preferences[name]
		bytes, speed := qbclient.SpeedLimits[name]
		switch {
		case field.IsZero():
		case plain:
			out[key] = reflect.Indirect(field).Interface()
		case speed:
			out[bytes] = field.Elem().Int() * 1024
		}
	}

	if prefs.SavePath != "" {
		out["save_path"] = qbPath(prefs.SavePath)
	}
	if prefs.TempPath != "" {
		out["temp_path"] = qbPath(prefs.TempPath)
	}
	if prefs.BypassAuthSubnetWhitelist != nil {
		subnets, err := qbSubnets(*prefs.BypassAuthSubnetWhitelist)
		if err != nil {
			return nil, err
		}
		out["bypass_auth_subnet_whitelist"] = subnets
	}
	if prefs.ExcludedFileNames != nil {
		out["excluded_file_names"] = strings.Join(prefs.ExcludedFileNames, "\n")
	}
	if len(prefs.WebUIDomainList) > 0 {
		out["web_ui_domain_list"] = strings.Join(prefs.WebUIDomainList, ";")
	}
	if prefs.WebUIReverseProxiesList != nil {
		out["web_ui_reverse_proxies_list"] = strings.Join(prefs.WebUIReverseProxiesList, ";")
	}
	if prefs.BannedIPs != nil {
		ips, err := qbBannedIPs(prefs.BannedIPs)
		if err != nil {
			return nil, err
		}
		out["banned_IPs"] = ips
	}
	if prefs.AddTrackers != nil {
		out["add_trackers"] = strings.Join(prefs.AddTrackers, "\n\n")
	}
	if prefs.RSSSmartEpisodeFilters != nil {
		out["rss_smart_episode_filters"] = strings.Join(prefs.RSSSmartEpisodeFilters, "\n")
	}
	for key, ref := range map[string]*commonv1alpha1.SecretKeyRef{
		"proxy_username": prefs.ProxyUsernameSecretRef, "proxy_password": prefs.ProxyPasswordSecretRef,
	} {
		if ref == nil {
			continue
		}
		if secret == nil {
			return nil, failure.InvalidConfig.Errorf("%s refers to a Secret, which can't be read here", key)
		}
		value, err := secret(*ref)
		if err != nil {
			return nil, fmt.Errorf("resolving %s: %w", key, err)
		}
		out[key] = value
	}
	if prefs.SchedulerDays != "" {
		days, ok := qbclient.SchedulerDays[prefs.SchedulerDays]
		if !ok {
			return nil, failure.InvalidConfig.Errorf("unknown schedulerDays %q", prefs.SchedulerDays)
		}
		out["scheduler_days"] = days
	}
	if prefs.MaxRatio != nil {
		ratio, err := strconv.ParseFloat(string(*prefs.MaxRatio), 64)
		if err != nil {
			return nil, failure.InvalidConfig.Errorf("parsing maxRatio %q: %w", *prefs.MaxRatio, err)
		}
		out["max_ratio"] = ratio
	}
	if prefs.Encryption != "" {
		mode, ok := qbclient.Encryptions[prefs.Encryption]
		if !ok {
			return nil, failure.InvalidConfig.Errorf("unknown encryption %q", prefs.Encryption)
		}
		out["encryption"] = mode
	}
	if prefs.MaxRatioAction != "" {
		act, ok := qbclient.MaxRatioActions[prefs.MaxRatioAction]
		if !ok {
			return nil, failure.InvalidConfig.Errorf("unknown maxRatioAction %q", prefs.MaxRatioAction)
		}
		out["max_ratio_act"] = act
	}
	// A disabled limit is stored as -1, and qBittorrent ignores a limit sent with
	// it, so comparing the declared limit would differ on every pass.
	for _, pair := range qbLimitPairs {
		if out[pair.enabled] == false {
			delete(out, pair.limit)
		}
	}

	return out, nil
}

// qbSubnets is the subnets in list, separated by commas or newlines, as
// qBittorrent stores them: a line apiece, each with its prefix length and
// without host bits. qBittorrent drops an entry it can't read without an error.
func qbSubnets(list string) (string, error) {
	var out []string
	for entry := range strings.FieldsFuncSeq(list, func(r rune) bool { return r == ',' || r == '\n' }) {
		if entry = strings.TrimSpace(entry); entry == "" {
			continue
		}
		subnet, ok := qbSubnet(entry)
		if !ok {
			return "", failure.InvalidConfig.Errorf("bypassAuthSubnetWhitelist: %q isn't a subnet", entry)
		}
		out = append(out, subnet)
	}
	return strings.Join(out, "\n"), nil
}

// qbSubnet reads the forms qBittorrent does. An address may have no mask, and
// an IPv4 one may leave octets off its end, pad them with zeros or have its
// mask written out.
func qbSubnet(entry string) (string, bool) {
	host, mask, masked := strings.Cut(entry, "/")
	addr, bits, ok := qbAddress(host)
	if !ok {
		return "", false
	}
	var err error
	switch {
	case strings.Contains(mask, ".") && addr.Is4():
		dotted, given, _ := qbAddress(mask)
		ones, size := net.IPMask(dotted.AsSlice()).Size()
		if given != 32 || size == 0 {
			return "", false
		}
		bits = ones
	case masked:
		if bits, err = strconv.Atoi(mask); err != nil {
			return "", false
		}
	}
	subnet, err := addr.Prefix(bits)
	if err != nil {
		return "", false
	}
	return fmt.Sprintf("%s/%d", subnet.Addr().WithZone(addr.Zone()), bits), true
}

// qbAddress is the address host names, and how many of its bits host gives.
func qbAddress(host string) (addr netip.Addr, bits int, ok bool) {
	if strings.Contains(host, ":") {
		addr, err := netip.ParseAddr(host)
		return addr, addr.BitLen(), err == nil
	}
	octets := strings.Split(strings.TrimSuffix(host, "."), ".")
	var ip [4]byte
	if len(octets) > len(ip) {
		return addr, 0, false
	}
	for i, octet := range octets {
		n, err := strconv.ParseUint(octet, 10, 8)
		if err != nil {
			return addr, 0, false
		}
		ip[i] = byte(n)
	}
	return netip.AddrFrom4(ip), 8 * len(octets), true
}

// keepSameSubnets sends the whitelist as qBittorrent has it when it holds the
// declared subnets, since it can write an address differently.
func keepSameSubnets(payload, current map[string]any) {
	const key = "bypass_auth_subnet_whitelist"
	stored, _ := current[key].(string)
	if subnets, err := qbSubnets(stored); err == nil && payload[key] == subnets {
		payload[key] = stored
	}
}

// qbBannedIPs is the banned addresses as qBittorrent stores them: in RFC 5952
// form, sorted, once each, a line apiece.
func qbBannedIPs(ips []string) (string, error) {
	out := make([]string, 0, len(ips))
	for _, ip := range ips {
		addr, err := netip.ParseAddr(ip)
		if err != nil {
			return "", failure.InvalidConfig.Errorf("bannedIps: %q isn't an IP address", ip)
		}
		out = append(out, addr.String())
	}
	slices.Sort(out)
	return strings.Join(slices.Compact(out), "\n"), nil
}

// qbLimitPairs are the share limits qBittorrent reads as a pair: it applies a
// limit only when its switch comes with it, and a switch turned on without its
// limit sets the limit to 0, which finishes every torrent at once.
var qbLimitPairs = []struct{ enabled, limit, field string }{
	{"max_ratio_enabled", "max_ratio", "maxRatioEnabled"},
	{"max_seeding_time_enabled", "max_seeding_time", "maxSeedingTimeEnabled"},
	{"max_inactive_seeding_time_enabled", "max_inactive_seeding_time", "maxInactiveSeedingTimeEnabled"},
}

// completeLimitPairs sends the half of a limit pair the spec leaves out as
// qBittorrent has it. A limit whose switch is off in qBittorrent isn't applied.
func completeLimitPairs(payload, current map[string]any) error {
	for _, pair := range qbLimitPairs {
		on, declaredOn := payload[pair.enabled].(bool)
		_, declaredLimit := payload[pair.limit]
		switch {
		case declaredOn && on && !declaredLimit:
			stored, ok := current[pair.limit].(float64)
			if !ok || stored < 0 {
				return failure.InvalidConfig.Errorf("%s is true, but the limit isn't set here or in qBittorrent", pair.field)
			}
			payload[pair.limit] = stored
		case declaredLimit && !declaredOn:
			if storedOn, _ := current[pair.enabled].(bool); storedOn {
				payload[pair.enabled] = true
			} else {
				delete(payload, pair.limit)
			}
		}
	}
	return nil
}

// qbPath is a path as qBittorrent stores it: without a trailing separator.
// Declaring one would otherwise read back as a change on every pass.
func qbPath(p string) string {
	trimmed := strings.TrimRight(p, `/\`)
	if trimmed == "" {
		return p
	}
	return trimmed
}

// reconcileQBPreferences writes only when qBittorrent's preferences differ;
// setPreferences on every pass would re-apply listen and WebUI settings.
func reconcileQBPreferences(
	ctx context.Context, qb *qbclient.Client, w *engine.Writes, prefs *downloadsv1alpha1.QBittorrentPreferences, secret secretResolver,
) error {
	payload, err := qbPreferencePayload(prefs, secret)
	if err != nil {
		return err
	}
	if len(payload) == 0 {
		return nil
	}
	current, err := qb.GetPreferences(ctx)
	if err != nil {
		return fmt.Errorf("reading preferences: %w", err)
	}
	if err := completeLimitPairs(payload, current); err != nil {
		return err
	}
	keepSameSubnets(payload, current)
	return w.Sync("settings", "preferences", current, payload, func(map[string]any) error {
		return qb.SetPreferences(ctx, payload)
	})
}

func (r *QBittorrentReconciler) connect(ctx context.Context, config *downloadsv1alpha1.QBittorrent) (*qbclient.Client, error) {
	conn := config.Spec.Connection
	username, err := secrets.ResolveSecretKeyRef(ctx, r.Client, config.Namespace, conn.UsernameSecretRef)
	if err != nil {
		return nil, err
	}
	password, err := secrets.ResolveSecretKeyRef(ctx, r.Client, config.Namespace, conn.PasswordSecretRef)
	if err != nil {
		return nil, err
	}
	hc, err := reconciler.Dial(ctx, r.Client, config.Namespace, reconciler.Endpoint{
		App: "qbittorrent", URL: conn.URL, TLS: conn.TLS, Auth: httpapi.AuthCookie, Options: qbclient.HTTPOptions(),
	})
	if err != nil {
		return nil, err
	}
	qb := qbclient.NewClient(hc, username, password)
	return qb, qb.Login(ctx)
}

func reconcileQBCategories(ctx context.Context, qb *qbclient.Client, pass *engine.Pass, categories []downloadsv1alpha1.QBittorrentCategory) []error {
	existing, err := qb.ListCategories(ctx)
	if err != nil {
		return []error{fmt.Errorf("listing categories: %w", err)}
	}
	var errs []error
	for _, cat := range categories {
		if err := reconcileQBCategory(ctx, qb, pass, existing, cat); err != nil {
			log.FromContext(ctx).Error(err, "failed to reconcile category", "name", cat.Name)
			errs = append(errs, fmt.Errorf("categories(%s): %w", cat.Name, err))
		}
	}
	if !pass.PruneEnabled || len(errs) > 0 {
		return errs
	}
	err = pass.Prune(pass.Owned, "categories", qbCategoryNames(categories), slices.Collect(maps.Keys(existing)), func(name string) error {
		return qb.RemoveCategory(ctx, name)
	})
	if err != nil {
		return []error{fmt.Errorf("categories(prune): %w", err)}
	}
	return nil
}

func qbCategoryNames(categories []downloadsv1alpha1.QBittorrentCategory) []string {
	names := make([]string, 0, len(categories))
	for _, c := range categories {
		names = append(names, c.Name)
	}
	return names
}

// cleanupQBittorrent deletes the RSS rules and feeds and the categories the
// operator created, for deletionPolicy Delete.
func cleanupQBittorrent(ctx context.Context, qb *qbclient.Client, owned *engine.Ownership) error {
	if err := cleanupQBRSS(ctx, qb, owned); err != nil {
		return err
	}
	existing, err := qb.ListCategories(ctx)
	if err != nil {
		return err
	}
	return owned.Cleanup("categories", slices.Collect(maps.Keys(existing)), func(name string) error {
		return qb.RemoveCategory(ctx, name)
	})
}

func reconcileQBCategory(
	ctx context.Context, qb *qbclient.Client, pass *engine.Pass, existing map[string]any, cat downloadsv1alpha1.QBittorrentCategory,
) error {
	current, exists := existing[cat.Name].(map[string]any)
	var savePath string
	if cat.SavePath != nil {
		savePath = qbPath(*cat.SavePath)
	}
	if !exists {
		return pass.ApplyChange(engine.Change{Kind: "categories", Name: cat.Name, Operation: engine.Create}, func() error {
			if err := qb.CreateCategory(ctx, cat.Name, savePath); err != nil {
				return err
			}
			pass.Owned.Created("categories", cat.Name)
			return nil
		})
	}
	if cat.SavePath == nil {
		return nil
	}
	return pass.Sync("categories", cat.Name, current, map[string]any{"savePath": savePath}, func(map[string]any) error {
		return qb.EditCategory(ctx, cat.Name, savePath, current)
	})
}
