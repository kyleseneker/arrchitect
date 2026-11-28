// Package plex is a client for the Plex Media Server API.
package plex

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/kyleseneker/arrchitect/internal/httpapi"
)

type Client struct {
	hc *httpapi.HTTPClient
}

// BaseURL is the app's address the client was built for.
func (c *Client) BaseURL() string {
	return c.hc.BaseURL()
}

// Choices maps the names Plex uses for a preference to the values Plex
// stores, by field.
var Choices = map[string]map[string]string{
	"secureConnections": {"required": "0", "preferred": "1", "disabled": "2"},
	"transcoderQuality": {"automatic": "0", "preferSpeed": "1", "preferQuality": "2", "maximumQuality": "3"},
}

// Preferences maps each Plex settings section and field to the Plex
// preference it sets.
var Preferences = map[string]map[string]string{
	"server": {
		"friendlyName": "FriendlyName", "autoEmptyTrash": "autoEmptyTrash",
		"scanMyLibraryAutomatically": "FSEventLibraryUpdatesEnabled", "scanMyLibraryPeriodically": "ScheduledLibraryUpdatesEnabled",
		"logDebug": "logDebug", "enableRemoteAccess": "PublishServerOnPlexOnlineKey",
		"scanMyLibraryPartially": "FSEventLibraryPartialScanEnabled", "libraryScanInterval": "ScheduledLibraryUpdateInterval",
		"scannerLowPriority": "ScannerLowPriority", "allowMediaDeletion": "allowMediaDeletion",
		"videoPlayedThreshold": "LibraryVideoPlayedThreshold", "generateVideoPreviewThumbnails": "GenerateBIFBehavior",
		"generateChapterThumbnails": "GenerateChapterThumbBehavior", "loudnessAnalysis": "LoudnessAnalysisBehavior",
		"butlerStartHour": "ButlerStartHour", "butlerEndHour": "ButlerEndHour",
		"butlerTaskBackupDatabase": "ButlerTaskBackupDatabase", "butlerDatabaseBackupPath": "ButlerDatabaseBackupPath",
		"butlerTaskOptimizeDatabase": "ButlerTaskOptimizeDatabase", "butlerTaskCleanOldBundles": "ButlerTaskCleanOldBundles",
		"butlerTaskCleanOldCacheFiles": "ButlerTaskCleanOldCacheFiles", "butlerTaskRefreshLocalMedia": "ButlerTaskRefreshLocalMedia",
		"butlerTaskRefreshLibraries": "ButlerTaskRefreshLibraries", "butlerTaskUpgradeMediaAnalysis": "ButlerTaskUpgradeMediaAnalysis",
		"butlerTaskRefreshPeriodicMetadata": "ButlerTaskRefreshPeriodicMetadata",
		"butlerTaskDeepMediaAnalysis":       "ButlerTaskDeepMediaAnalysis",
		"dlnaEnabled":                       "DlnaEnabled", "sendCrashReports": "sendCrashReports", "logVerbose": "LogVerbose",
	},
	"transcoder": {
		"transcodeHwRequested": "HardwareAcceleratedCodecs", "hardwareAccelerationType": "HardwareAccelerationType",
		"maxSimultaneousVideoTranscodes": "TranscodeCountLimit",
		"transcodeHwEncodingEnabled":     "HardwareAcceleratedEncoders", "transcoderTempDirectory": "TranscoderTempDirectory",
		"transcoderQuality": "TranscoderQuality", "transcoderThrottleBuffer": "TranscoderThrottleBuffer",
		"transcoderH264BackgroundPreset": "TranscoderH264BackgroundPreset", "transcoderHevcEncoding": "TranscoderHEVCEncoding",
		"downloadsTempDirectory": "DownloadsTempDirectory",
	},
	"network": {
		"secureConnections": "secureConnections", "customServerAccessUrls": "customConnections",
		"allowedNetworks": "allowedNetworks", "enableIPv6": "EnableIPv6",
		"manualPortMappingMode": "ManualPortMappingMode", "manualPortMappingPort": "ManualPortMappingPort",
		"relayEnabled": "RelayEnabled", "gdmEnabled": "GdmEnabled", "webhooksEnabled": "WebHooksEnabled",
		"preferredNetworkInterface": "PreferredNetworkInterface",
	},
}

func NewClient(hc *httpapi.HTTPClient) *Client {
	return &Client{hc: hc}
}

func (c *Client) Ping(ctx context.Context) error {
	return c.hc.Ping(ctx, "/")
}

func (c *Client) GetPreferences(ctx context.Context) (map[string]any, error) {
	return c.hc.GetJSON(ctx, "/:/prefs")
}

// GetSettings returns every preference Plex lists, by ID, as the text Plex
// accepts when setting it (booleans as 0/1).
func (c *Client) GetSettings(ctx context.Context) (map[string]string, error) {
	result, err := c.GetPreferences(ctx)
	if err != nil {
		return nil, err
	}
	mc, _ := result["MediaContainer"].(map[string]any)
	list, _ := mc["Setting"].([]any)
	settings := make(map[string]string, len(list))
	for _, item := range list {
		setting, _ := item.(map[string]any)
		id, _ := setting["id"].(string)
		if id == "" {
			continue
		}
		switch v := setting["value"].(type) {
		case bool:
			settings[id] = map[bool]string{true: "1", false: "0"}[v]
		case float64:
			settings[id] = strconv.FormatFloat(v, 'f', -1, 64)
		case nil:
			settings[id] = ""
		default:
			settings[id] = fmt.Sprint(v)
		}
	}
	return settings, nil
}

func (c *Client) SetPreferences(ctx context.Context, prefs map[string]string) error {
	params := url.Values{}
	for k, v := range prefs {
		params.Set(k, v)
	}
	_, err := c.hc.DoRaw(ctx, http.MethodPut, "/:/prefs?"+params.Encode(), nil, "")
	return err
}

func (c *Client) ListLibraries(ctx context.Context) ([]map[string]any, error) {
	result, err := c.hc.GetJSON(ctx, "/library/sections")
	if err != nil {
		return nil, err
	}
	mc, ok := result["MediaContainer"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("unexpected response: missing MediaContainer")
	}
	// Plex leaves Directory out when there are no libraries yet.
	dirs, _ := mc["Directory"].([]any)
	var libs []map[string]any
	for _, d := range dirs {
		if m, ok := d.(map[string]any); ok {
			libs = append(libs, m)
		}
	}
	return libs, nil
}

func (c *Client) CreateLibrary(ctx context.Context, name, libType, agent, scanner, language string, paths []string) error {
	params := url.Values{}
	params.Set("name", name)
	params.Set("type", libType)
	params.Set("agent", agent)
	params.Set("scanner", scanner)
	params.Set("language", language)
	// One location parameter per folder; Plex rejects location[0][path].
	for _, p := range paths {
		params.Add("location", p)
	}
	_, err := c.hc.DoRaw(ctx, http.MethodPost, "/library/sections?"+params.Encode(), nil, "")
	return err
}

// UpdateLibrary sets a library's agent, scanner, language and folders. Plex
// rejects an edit without the agent, and the folders replace the ones it has.
func (c *Client) UpdateLibrary(ctx context.Context, key, agent, scanner, language string, paths []string) error {
	params := url.Values{}
	params.Set("agent", agent)
	params.Set("scanner", scanner)
	params.Set("language", language)
	for _, p := range paths {
		params.Add("location", p)
	}
	_, err := c.hc.DoRaw(ctx, http.MethodPut, "/library/sections/"+url.PathEscape(key)+"?"+params.Encode(), nil, "")
	return err
}
