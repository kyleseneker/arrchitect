// Package autobrr is a client for the Autobrr API, and the field tables the
// controller and export share.
package autobrr

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"strings"
	"unicode"

	"github.com/kyleseneker/arrchitect/internal/httpapi"
)

// HTTPOptions are what every client for Autobrr takes. Autobrr reads only
// X-API-Token and answers any other header with 403.
func HTTPOptions() []httpapi.HTTPClientOption {
	return []httpapi.HTTPClientOption{httpapi.WithAPIKeyHeader("X-API-Token"), httpapi.WithAppLabel("autobrr")}
}

// Client wraps httpapi.HTTPClient with Autobrr-specific API methods.
// FilterFields maps the AutobrrFilter fields Autobrr stores as given to its keys.
var FilterFields = map[string]string{
	"priority":             "priority",
	"matchReleases":        "match_releases",
	"exceptReleases":       "except_releases",
	"matchCategories":      "match_categories",
	"resolutions":          "resolutions",
	"sources":              "sources",
	"codecs":               "codecs",
	"minSize":              "min_size",
	"maxSize":              "max_size",
	"delay":                "delay",
	"useRegex":             "use_regex",
	"matchReleaseGroups":   "match_release_groups",
	"exceptReleaseGroups":  "except_release_groups",
	"exceptCategories":     "except_categories",
	"matchUploaders":       "match_uploaders",
	"exceptUploaders":      "except_uploaders",
	"matchReleaseTags":     "match_release_tags",
	"exceptReleaseTags":    "except_release_tags",
	"useRegexReleaseTags":  "use_regex_release_tags",
	"matchDescription":     "match_description",
	"exceptDescription":    "except_description",
	"useRegexDescription":  "use_regex_description",
	"containers":           "containers",
	"matchHdr":             "match_hdr",
	"exceptHdr":            "except_hdr",
	"matchOther":           "match_other",
	"exceptOther":          "except_other",
	"origins":              "origins",
	"exceptOrigins":        "except_origins",
	"announceTypes":        "announce_types",
	"matchLanguage":        "match_language",
	"exceptLanguage":       "except_language",
	"shows":                "shows",
	"seasons":              "seasons",
	"episodes":             "episodes",
	"smartEpisode":         "smart_episode",
	"years":                "years",
	"months":               "months",
	"days":                 "days",
	"freeleech":            "freeleech",
	"freeleechPercent":     "freeleech_percent",
	"maxDownloads":         "max_downloads",
	"maxDownloadsUnit":     "max_downloads_unit",
	"minSeeders":           "min_seeders",
	"maxSeeders":           "max_seeders",
	"minLeechers":          "min_leechers",
	"maxLeechers":          "max_leechers",
	"tagsMatchLogic":       "tags_match_logic",
	"exceptTagsMatchLogic": "except_tags_match_logic",
	"artists":              "artists",
	"albums":               "albums",
	"matchReleaseTypes":    "match_release_types",
	"exceptReleaseTypes":   "except_release_types",
	"formats":              "formats",
	"quality":              "quality",
	"media":                "media",
	"perfectFlac":          "perfect_flac",
	"cue":                  "cue",
	"log":                  "log",
	"logScore":             "log_score",
}

// ActionFields maps the AutobrrFilterAction fields Autobrr stores as given to its keys.
var ActionFields = map[string]string{
	"category":               "category",
	"savePath":               "save_path",
	"webhookUrl":             "webhook_host",
	"execCommand":            "exec_cmd",
	"execArgs":               "exec_args",
	"watchFolder":            "watch_folder",
	"tags":                   "tags",
	"label":                  "label",
	"downloadPath":           "download_path",
	"paused":                 "paused",
	"ignoreRules":            "ignore_rules",
	"skipHashCheck":          "skip_hash_check",
	"firstLastPiecePrio":     "first_last_piece_prio",
	"sequentialDownload":     "sequential_download",
	"contentLayout":          "content_layout",
	"priority":               "priority",
	"limitUploadSpeed":       "limit_upload_speed",
	"limitDownloadSpeed":     "limit_download_speed",
	"limitRatio":             "limit_ratio",
	"limitSeedTime":          "limit_seed_time",
	"reannounceSkip":         "reannounce_skip",
	"reannounceDelete":       "reannounce_delete",
	"reannounceInterval":     "reannounce_interval",
	"reannounceMaxAttempts":  "reannounce_max_attempts",
	"webhookType":            "webhook_type",
	"webhookMethod":          "webhook_method",
	"webhookData":            "webhook_data",
	"externalDownloadClient": "external_download_client",
}

type Client struct {
	hc *httpapi.HTTPClient
	// downloaders is where this Autobrr serves download clients:
	// /api/downloaders since 1.86.0, /api/download_clients before it.
	downloaders string
}

// BaseURL is the app's address the client was built for.
func (c *Client) BaseURL() string {
	return c.hc.BaseURL()
}

// Types maps Autobrr's download client and action types to Autobrr's
// constants, which are all Autobrr accepts.
var Types = map[string]string{
	"qBittorrent": "QBITTORRENT", "Deluge": "DELUGE_V2", "Transmission": "TRANSMISSION",
	"rTorrent": "RTORRENT", "SABnzbd": "SABNZBD", "Sonarr": "SONARR", "Radarr": "RADARR",
	"Lidarr": "LIDARR", "Readarr": "READARR", "Whisparr": "WHISPARR",
	"Webhook": "WEBHOOK", "Exec": "EXEC", "WatchFolder": "WATCH_FOLDER",
}

// IRCAuthMechanisms maps Autobrr's IRC auth mechanisms to Autobrr's constants.
var IRCAuthMechanisms = map[string]string{"None": "NONE", "NickServ": "NICKSERV", "SASL_PLAIN": "SASL_PLAIN"}

// ListFields maps the AutobrrTitleList fields Autobrr stores as given to its keys.
var ListFields = map[string]string{
	"url": "url", "matchRelease": "match_release", "tagsIncluded": "tags_included", "tagsExcluded": "tags_excluded",
	"includeUnmonitored": "include_unmonitored", "includeAlternateTitles": "include_alternate_titles",
	"includeYear": "include_year", "skipCleanSanitize": "skip_clean_sanitize",
}

// RuleFields maps the AutobrrDownloadClientRules fields Autobrr stores as given to its keys.
var RuleFields = map[string]string{
	"maxActiveDownloads": "max_active_downloads", "ignoreSlowTorrents": "ignore_slow_torrents",
	"downloadSpeedThreshold": "download_speed_threshold", "uploadSpeedThreshold": "upload_speed_threshold",
}

// SlowTorrentConditions maps ignoreSlowTorrentsCondition values to Autobrr's.
var SlowTorrentConditions = map[string]string{"Always": "ALWAYS", "MaxDownloadsReached": "MAX_DOWNLOADS_REACHED"}

// FeedDownloadTypes maps downloadType values to Autobrr's.
var FeedDownloadTypes = map[string]string{"Torrent": "TORRENT", "Magnet": "MAGNET"}

// NewClient creates a new Autobrr API client.
func NewClient(hc *httpapi.HTTPClient) *Client {
	return &Client{hc: hc, downloaders: "/api/downloaders"}
}

// Ping checks if Autobrr is reachable.
// Ping reads Autobrr's config, which needs the API key, so a wrong key fails
// here rather than on the first write.
func (c *Client) Ping(ctx context.Context) error {
	return c.hc.Ping(ctx, "/api/config")
}

// --- Download Clients ---
// Autobrr updates download clients without an ID in the path; the ID travels
// in the body.

// ListDownloadClients lists the download clients, and finds which path this
// Autobrr serves them at for the calls after it.
func (c *Client) ListDownloadClients(ctx context.Context) ([]map[string]any, error) {
	list, err := c.hc.GetJSONList(ctx, c.downloaders)
	var apiErr *httpapi.APIError
	if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound && c.downloaders == "/api/downloaders" {
		c.downloaders = "/api/download_clients"
		return c.hc.GetJSONList(ctx, c.downloaders)
	}
	return list, err
}

func (c *Client) CreateDownloadClient(ctx context.Context, dc map[string]any) error {
	return c.hc.PostJSON(ctx, c.downloaders, dc)
}

func (c *Client) UpdateDownloadClient(ctx context.Context, id int, dc map[string]any) error {
	body := maps.Clone(dc)
	body["id"] = id
	return c.hc.PutJSON(ctx, c.downloaders, body)
}

// --- Indexers ---

// ImplementationIRC is the implementation of an indexer that announces over IRC.
const ImplementationIRC = "irc"

// IndexerDefinitions returns the indexer definitions Autobrr knows, each with
// its identifier, implementation and urls.
func (c *Client) IndexerDefinitions(ctx context.Context) ([]map[string]any, error) {
	return c.hc.GetJSONList(ctx, "/api/indexer/schema")
}

func (c *Client) ListIndexers(ctx context.Context) ([]map[string]any, error) {
	return c.hc.GetJSONList(ctx, "/api/indexer")
}

// GetIndexer returns one indexer as stored, with its settings. The indexer
// list returns each indexer's definition instead.
func (c *Client) GetIndexer(ctx context.Context, id int) (map[string]any, error) {
	return c.hc.GetJSON(ctx, fmt.Sprintf("/api/indexer/%d", id))
}

func (c *Client) CreateIndexer(ctx context.Context, idx map[string]any) error {
	return c.hc.PostJSON(ctx, "/api/indexer", idx)
}

func (c *Client) UpdateIndexer(ctx context.Context, id int, idx map[string]any) error {
	return c.hc.PutJSON(ctx, fmt.Sprintf("/api/indexer/%d", id), idx)
}

// --- IRC Networks ---

func (c *Client) ListIRCNetworks(ctx context.Context) ([]map[string]any, error) {
	return c.hc.GetJSONList(ctx, "/api/irc")
}

func (c *Client) CreateIRCNetwork(ctx context.Context, net map[string]any) error {
	return c.hc.PostJSON(ctx, "/api/irc", net)
}

func (c *Client) UpdateIRCNetwork(ctx context.Context, id int, net map[string]any) error {
	body := maps.Clone(net)
	body["id"] = id
	return c.hc.PutJSON(ctx, fmt.Sprintf("/api/irc/network/%d", id), body)
}

// --- Feeds ---

func (c *Client) ListFeeds(ctx context.Context) ([]map[string]any, error) {
	return c.hc.GetJSONList(ctx, "/api/feeds")
}

func (c *Client) CreateFeed(ctx context.Context, feed map[string]any) error {
	return c.hc.PostJSON(ctx, "/api/feeds", feed)
}

func (c *Client) UpdateFeed(ctx context.Context, id int, feed map[string]any) error {
	return c.hc.PutJSON(ctx, fmt.Sprintf("/api/feeds/%d", id), feed)
}

// --- Filters ---

func (c *Client) ListFilters(ctx context.Context) ([]map[string]any, error) {
	return c.hc.GetJSONList(ctx, "/api/filters")
}

func (c *Client) CreateFilter(ctx context.Context, filter map[string]any) (map[string]any, error) {
	data, err := c.hc.Do(ctx, http.MethodPost, "/api/filters", filter)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("unmarshaling created filter: %w", err)
	}
	return result, nil
}

func (c *Client) UpdateFilter(ctx context.Context, id int, filter map[string]any) error {
	return c.hc.PutJSON(ctx, fmt.Sprintf("/api/filters/%d", id), filter)
}

// GetFilter returns one filter.
func (c *Client) GetFilter(ctx context.Context, id int) (map[string]any, error) {
	return c.hc.GetJSON(ctx, fmt.Sprintf("/api/filters/%d", id))
}

// --- Actions ---
// Autobrr ignores actions sent with a new filter, so each is created on its own.

// ListActions returns a filter's actions. They come with the filter, because
// /api/actions lists every filter's and doesn't say whose each one is.
func (c *Client) ListActions(ctx context.Context, filterID int) ([]map[string]any, error) {
	filter, err := c.GetFilter(ctx, filterID)
	if err != nil {
		return nil, err
	}
	items, _ := filter["actions"].([]any)
	actions := make([]map[string]any, 0, len(items))
	for _, item := range items {
		if action, ok := item.(map[string]any); ok {
			actions = append(actions, action)
		}
	}
	return actions, nil
}

func (c *Client) CreateAction(ctx context.Context, action map[string]any) error {
	return c.hc.PostJSON(ctx, "/api/actions", action)
}

// UpdateAction changes the filter's action that has the ID in action. It goes
// through the filter, because Autobrr before 1.84 takes an update to the action
// itself as a new action. A partial update has to change the filter too, so the
// filter's name is sent with it.
func (c *Client) UpdateAction(ctx context.Context, filterID int, filterName string, action map[string]any) error {
	_, err := c.hc.Do(ctx, http.MethodPatch, fmt.Sprintf("/api/filters/%d", filterID),
		map[string]any{"name": filterName, "actions": []any{action}})
	return err
}

// DeleteDownloadClient removes a download client.
func (c *Client) DeleteDownloadClient(ctx context.Context, id int) error {
	return c.hc.Delete(ctx, fmt.Sprintf("%s/%d", c.downloaders, id))
}

// DeleteIndexer removes an indexer.
func (c *Client) DeleteIndexer(ctx context.Context, id int) error {
	return c.hc.Delete(ctx, fmt.Sprintf("/api/indexer/%d", id))
}

// DeleteIRCNetwork removes an IRC network.
func (c *Client) DeleteIRCNetwork(ctx context.Context, id int) error {
	return c.hc.Delete(ctx, fmt.Sprintf("/api/irc/network/%d", id))
}

// DeleteFeed removes a feed.
func (c *Client) DeleteFeed(ctx context.Context, id int) error {
	return c.hc.Delete(ctx, fmt.Sprintf("/api/feeds/%d", id))
}

// --- Lists and proxies ---

func (c *Client) ListLists(ctx context.Context) ([]map[string]any, error) {
	return c.hc.GetJSONList(ctx, "/api/lists")
}

func (c *Client) CreateList(ctx context.Context, list map[string]any) error {
	return c.hc.PostJSON(ctx, "/api/lists", list)
}

func (c *Client) UpdateList(ctx context.Context, id int, list map[string]any) error {
	return c.hc.PutJSON(ctx, fmt.Sprintf("/api/lists/%d", id), list)
}

func (c *Client) DeleteList(ctx context.Context, id int) error {
	return c.hc.Delete(ctx, fmt.Sprintf("/api/lists/%d", id))
}

func (c *Client) ListProxies(ctx context.Context) ([]map[string]any, error) {
	return c.hc.GetJSONList(ctx, "/api/proxy")
}

func (c *Client) CreateProxy(ctx context.Context, proxy map[string]any) error {
	return c.hc.PostJSON(ctx, "/api/proxy", proxy)
}

func (c *Client) UpdateProxy(ctx context.Context, id int, proxy map[string]any) error {
	return c.hc.PutJSON(ctx, fmt.Sprintf("/api/proxy/%d", id), proxy)
}

func (c *Client) DeleteProxy(ctx context.Context, id int) error {
	return c.hc.Delete(ctx, fmt.Sprintf("/api/proxy/%d", id))
}

// --- Notifications ---

// NotificationOptions are the notification settings Autobrr stores besides
// its name, type, enabled flag and events.
var NotificationOptions = []string{
	"webhook", "token", "api_key", "channel", "host", "username", "password", "title", "icon",
	"rooms", "targets", "devices", "priority", "topic", "sound", "method", "headers",
}

// NotificationSecrets are the notification settings that hold credentials.
var NotificationSecrets = []string{"webhook", "token", "api_key", "password"}

// NotificationEvent is Autobrr's name for an event: pushApproved is
// PUSH_APPROVED.
func NotificationEvent(name string) string {
	var b strings.Builder
	for i, r := range name {
		if unicode.IsUpper(r) && i > 0 {
			b.WriteByte('_')
		}
		b.WriteRune(unicode.ToUpper(r))
	}
	return b.String()
}

// NotificationEventName is the resource's name for an Autobrr event.
func NotificationEventName(event string) string {
	words := strings.Split(strings.ToLower(event), "_")
	for i := 1; i < len(words); i++ {
		if words[i] != "" {
			words[i] = strings.ToUpper(words[i][:1]) + words[i][1:]
		}
	}
	return strings.Join(words, "")
}

func (c *Client) ListNotifications(ctx context.Context) ([]map[string]any, error) {
	return c.hc.GetJSONList(ctx, "/api/notification")
}

func (c *Client) CreateNotification(ctx context.Context, notification map[string]any) error {
	return c.hc.PostJSON(ctx, "/api/notification", notification)
}

// UpdateNotification replaces a notification whole.
func (c *Client) UpdateNotification(ctx context.Context, id int, notification map[string]any) error {
	return c.hc.PutJSON(ctx, fmt.Sprintf("/api/notification/%d", id), notification)
}

func (c *Client) DeleteNotification(ctx context.Context, id int) error {
	return c.hc.Delete(ctx, fmt.Sprintf("/api/notification/%d", id))
}

// DeleteFilter removes a filter and its actions.
func (c *Client) DeleteFilter(ctx context.Context, id int) error {
	return c.hc.Delete(ctx, fmt.Sprintf("/api/filters/%d", id))
}

// DeleteAction removes a filter action.
func (c *Client) DeleteAction(ctx context.Context, id int) error {
	return c.hc.Delete(ctx, fmt.Sprintf("/api/actions/%d", id))
}
