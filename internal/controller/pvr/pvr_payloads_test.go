package pvr

import (
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	pvrv1alpha1 "github.com/kyleseneker/arrchitect/api/pvr/v1alpha1"
	"github.com/kyleseneker/arrchitect/internal/failure"
	"github.com/kyleseneker/arrchitect/internal/provider"
)

func TestBuildDownloadClientPayload(t *testing.T) {
	tests := []struct {
		name          string
		dc            commonv1alpha1.DownloadClient
		tags          []int
		secrets       DownloadClientResolvedSecrets
		categoryField string
		check         func(t *testing.T, p map[string]any)
	}{
		{
			name: "leaves out what the resource leaves out",
			dc: commonv1alpha1.DownloadClient{
				Name: "qBit", Protocol: "torrent", Implementation: "QBittorrent",
				Host: "qbit", Port: 8080,
			},
			categoryField: "tvCategory",
			check: func(t *testing.T, p map[string]any) {
				assert.Equal(t, "qBit", p["name"])
				assert.Equal(t, "QBittorrentSettings", p["configContract"])
				for _, key := range []string{"enable", "priority", "removeCompletedDownloads", "removeFailedDownloads", "tags"} {
					assert.NotContains(t, p, key)
				}
				assert.Equal(t, []map[string]any{
					{"name": "host", "value": "qbit"},
					{"name": "port", "value": int32(8080)},
				}, p["fields"], "useSsl and the category stay as the app has them")
			},
		},
		{
			name: "an empty tag list clears the tags",
			dc: commonv1alpha1.DownloadClient{
				Name: "qBit", Protocol: "torrent", Implementation: "QBittorrent", Host: "qbit", Port: 8080,
			},
			tags:          []int{},
			categoryField: "tvCategory",
			check: func(t *testing.T, p map[string]any) {
				assert.Equal(t, []any{}, p["tags"])
			},
		},
		{
			name: "all options set",
			dc: commonv1alpha1.DownloadClient{
				Name: "qBit", Protocol: "torrent", Implementation: "QBittorrent",
				Host: "qbit", Port: 8080, Category: new("movies"),
				Enable: new(false), Priority: int32(5),
				RemoveCompletedDownloads: new(false),
				RemoveFailedDownloads:    new(false),
				UseSSL:                   new(true),
				URLBase:                  new("/qbt"),
				ConfigContract:           "CustomContract",
			},
			tags:          []int{1, 2},
			categoryField: "movieCategory",
			check: func(t *testing.T, p map[string]any) {
				assert.Equal(t, false, p["enable"])
				assert.Equal(t, int32(5), p["priority"])
				assert.Equal(t, false, p["removeCompletedDownloads"])
				assert.Equal(t, false, p["removeFailedDownloads"])
				assert.Equal(t, "CustomContract", p["configContract"])
				assert.Len(t, p["tags"], 2)

				fields := p["fields"].([]map[string]any)
				found := false
				for _, f := range fields {
					if f["name"] == "useSsl" {
						assert.Equal(t, true, f["value"])
						found = true
					}
					if f["name"] == "urlBase" {
						assert.Equal(t, "/qbt", f["value"])
					}
				}
				assert.True(t, found, "useSsl field not found")
			},
		},
		{
			name: "with secrets",
			dc: commonv1alpha1.DownloadClient{
				Name: "qBit", Protocol: "torrent", Implementation: "QBittorrent",
				Host: "qbit", Port: 8080, Category: new("tv"),
			},
			secrets:       DownloadClientResolvedSecrets{Username: "admin", Password: "pass123", APIKey: "key123"},
			categoryField: "tvCategory",
			check: func(t *testing.T, p map[string]any) {
				fields := p["fields"].([]map[string]any)
				names := make(map[string]any)
				for _, f := range fields {
					names[f["name"].(string)] = f["value"]
				}
				assert.Equal(t, "admin", names["username"])
				assert.Equal(t, "pass123", names["password"])
				assert.Equal(t, "key123", names["apiKey"])
			},
		},
		{
			name: "extra fields skip known fields",
			dc: commonv1alpha1.DownloadClient{
				Name: "qBit", Protocol: "torrent", Implementation: "QBittorrent",
				Host: "qbit", Port: 8080, Category: new("tv"),
				Fields: []commonv1alpha1.ConfigField{
					{Name: "host", Value: rawValue(`"should-be-ignored"`)},
					{Name: "initialState", Value: rawValue(`0`)},
				},
			},
			categoryField: "tvCategory",
			check: func(t *testing.T, p map[string]any) {
				fields := p["fields"].([]map[string]any)
				hostCount := 0
				foundInitial := false
				for _, f := range fields {
					if f["name"] == "host" {
						hostCount++
						assert.Equal(t, "qbit", f["value"], "host should use first-class field, not extra field")
					}
					if f["name"] == "initialState" {
						foundInitial = true
						assert.Equal(t, float64(0), f["value"])
					}
				}
				assert.Equal(t, 1, hostCount, "host should appear exactly once")
				assert.True(t, foundInitial, "initialState field should be appended")
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := BuildDownloadClientPayload(tt.dc, tt.secrets, tt.categoryField, tt.tags)
			tt.check(t, p)
		})
	}
}

func TestBuildIndexerPayload(t *testing.T) {
	tests := []struct {
		name  string
		idx   commonv1alpha1.Indexer
		tags  []int
		check func(t *testing.T, p map[string]any)
	}{
		{
			name: "leaves out what the resource leaves out",
			idx: commonv1alpha1.Indexer{
				Name: "NZBgeek", Protocol: "usenet", Implementation: "Newznab",
			},
			check: func(t *testing.T, p map[string]any) {
				assert.NotContains(t, p, "enable", "indexers have no enable property; sending one is permanent drift")
				for _, key := range []string{"enableRss", "enableAutomaticSearch", "enableInteractiveSearch", "priority", "fields", "tags"} {
					assert.NotContains(t, p, key)
				}
				assert.Equal(t, "NewznabSettings", p["configContract"])
			},
		},
		{
			name: "enable true turns on the uses left out",
			idx: commonv1alpha1.Indexer{
				Name: "On", Protocol: "torrent", Implementation: "Torznab", Enable: new(true), EnableRSS: new(false),
			},
			check: func(t *testing.T, p map[string]any) {
				assert.Equal(t, false, p["enableRss"])
				assert.Equal(t, true, p["enableAutomaticSearch"])
				assert.Equal(t, true, p["enableInteractiveSearch"])
			},
		},
		{
			name: "all options set",
			idx: commonv1alpha1.Indexer{
				Name: "NZBgeek", Protocol: "usenet", Implementation: "Newznab",
				Enable: new(false), EnableRSS: new(false),
				EnableAutomaticSearch: new(false), EnableInteractiveSearch: new(false),
				ConfigContract: "CustomContract", Priority: int32(10),
				Fields: []commonv1alpha1.ConfigField{
					{Name: "baseUrl", Value: rawValue(`"http://nzbgeek.info"`)},
				},
			},
			tags: []int{1},
			check: func(t *testing.T, p map[string]any) {
				assert.Equal(t, false, p["enableRss"])
				assert.Equal(t, "CustomContract", p["configContract"])
				assert.Equal(t, int32(10), p["priority"])
				tags := p["tags"].([]any)
				assert.Len(t, tags, 1)
			},
		},
		{
			name: "enable false turns off every use",
			idx: commonv1alpha1.Indexer{
				Name: "Off", Protocol: "torrent", Implementation: "Torznab",
				Enable: new(false), EnableRSS: new(true), EnableAutomaticSearch: new(true), EnableInteractiveSearch: new(true),
			},
			check: func(t *testing.T, p map[string]any) {
				assert.Equal(t, false, p["enableRss"])
				assert.Equal(t, false, p["enableAutomaticSearch"])
				assert.Equal(t, false, p["enableInteractiveSearch"])
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := BuildIndexerPayload(tt.idx, tt.tags)
			tt.check(t, p)
		})
	}
}

func sonarrLists(lists ...pvrv1alpha1.SonarrImportList) []ImportList {
	return importLists(Sonarr, lists, func(il pvrv1alpha1.SonarrImportList) commonv1alpha1.ImportList { return il.ImportList })
}

func radarrLists(lists ...pvrv1alpha1.RadarrImportList) []ImportList {
	return importLists(Radarr, lists, func(il pvrv1alpha1.RadarrImportList) commonv1alpha1.ImportList { return il.ImportList })
}

func lidarrLists(lists ...pvrv1alpha1.LidarrImportList) []ImportList {
	return importLists(Lidarr, lists, func(il pvrv1alpha1.LidarrImportList) commonv1alpha1.ImportList { return il.ImportList })
}

func readarrLists(lists ...pvrv1alpha1.ReadarrImportList) []ImportList {
	return importLists(Readarr, lists, func(il pvrv1alpha1.ReadarrImportList) commonv1alpha1.ImportList { return il.ImportList })
}

// A property the app drops never reads back as sent, so the list would be saved
// on every pass.
func TestImportListsUseTheAppsPropertyNames(t *testing.T) {
	shared := commonv1alpha1.ImportList{
		Name: "List", Implementation: "CustomImport", RootFolderPath: "/data",
	}
	for _, tt := range []struct {
		name  string
		lists []ImportList
		want  map[string]any
	}{
		{"sonarr", sonarrLists(pvrv1alpha1.SonarrImportList{
			ImportList: shared, EnableAutomaticAdd: new(false), SearchForMissingEpisodes: new(true),
			ShouldMonitor: "all", MonitorNewItems: "none", SeriesType: "anime", SeasonFolder: new(false),
		}), map[string]any{
			"enableAutomaticAdd": false, "searchForMissingEpisodes": true, "rootFolderPath": "/data",
			"shouldMonitor": "all", "monitorNewItems": "none", "seriesType": "anime", "seasonFolder": false,
		}},
		{"radarr", radarrLists(pvrv1alpha1.RadarrImportList{
			ImportList: shared, Enabled: new(false), EnableAuto: new(false), SearchOnAdd: new(true),
			Monitor: "movieAndCollection", MinimumAvailability: "released",
		}), map[string]any{
			"enableAuto": false, "searchOnAdd": true, "rootFolderPath": "/data",
			"enabled": false, "monitor": "movieAndCollection", "minimumAvailability": "released",
		}},
		{"lidarr", lidarrLists(pvrv1alpha1.LidarrImportList{
			ImportList: shared, EnableAutomaticAdd: new(false), ShouldSearch: new(true),
			ShouldMonitor: "entireArtist", MonitorNewItems: "new", ShouldMonitorExisting: new(true),
		}), map[string]any{
			"enableAutomaticAdd": false, "shouldSearch": true, "rootFolderPath": "/data",
			"shouldMonitor": "entireArtist", "monitorNewItems": "new", "shouldMonitorExisting": true,
		}},
		{"readarr", readarrLists(pvrv1alpha1.ReadarrImportList{
			ImportList: shared, EnableAutomaticAdd: new(false), ShouldSearch: new(true),
			ShouldMonitor: "entireAuthor", MonitorNewItems: "new", ShouldMonitorExisting: new(true),
		}), map[string]any{
			"enableAutomaticAdd": false, "shouldSearch": true, "rootFolderPath": "/data",
			"shouldMonitor": "entireAuthor", "monitorNewItems": "new", "shouldMonitorExisting": true,
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			maps.Copy(tt.want, map[string]any{
				"name": "List", "implementation": "CustomImport", "configContract": "CustomImportSettings",
			})
			assert.Equal(t, tt.want, buildImportListPayload(tt.lists[0], nil))
		})
	}
}

func TestImportListLeavesOutWhatIsntSet(t *testing.T) {
	lists := radarrLists(pvrv1alpha1.RadarrImportList{
		Name: "List", Implementation: "RadarrListImport",
	})
	assert.Equal(t, map[string]any{
		"name": "List", "implementation": "RadarrListImport", "configContract": "RadarrListImportSettings",
	}, buildImportListPayload(lists[0], nil))
}

func TestImportListSettingsCoverEveryFieldOfTheType(t *testing.T) {
	resolved := []string{"name", "implementation", "configContract", "qualityProfileName", "metadataProfileName"}
	for _, tt := range []struct {
		app App
		typ reflect.Type
	}{
		{Sonarr, reflect.TypeFor[pvrv1alpha1.SonarrImportList]()},
		{Radarr, reflect.TypeFor[pvrv1alpha1.RadarrImportList]()},
		{Lidarr, reflect.TypeFor[pvrv1alpha1.LidarrImportList]()},
		{Readarr, reflect.TypeFor[pvrv1alpha1.ReadarrImportList]()},
	} {
		t.Run(tt.app.Name, func(t *testing.T) {
			var fields []string
			for _, f := range reflect.VisibleFields(tt.typ) {
				name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
				if kind := f.Type.Kind(); (kind == reflect.String || kind == reflect.Pointer) && !slices.Contains(resolved, name) {
					fields = append(fields, name)
				}
			}
			assert.ElementsMatch(t, fields, tt.app.ImportListSettings)
		})
	}
}

func TestBuildCustomFormatPayload(t *testing.T) {
	tests := []struct {
		name  string
		cf    commonv1alpha1.CustomFormat
		check func(t *testing.T, p map[string]any)
	}{
		{
			name: "minimal",
			cf:   commonv1alpha1.CustomFormat{Name: "BR-DISK"},
			check: func(t *testing.T, p map[string]any) {
				assert.Equal(t, map[string]any{"name": "BR-DISK"}, p)
			},
		},
		{
			name: "with specifications",
			cf: commonv1alpha1.CustomFormat{
				Name:                            "x265",
				IncludeCustomFormatWhenRenaming: new(true),
				Specifications: []commonv1alpha1.CustomFormatSpecification{
					{
						Name: "x265", Implementation: "ReleaseTitleSpecification",
						Negate: new(false), Required: new(true),
						Fields: []commonv1alpha1.SpecificationField{
							{Name: "value", Value: rawValue(`"x265"`)},
						},
					},
				},
			},
			check: func(t *testing.T, p map[string]any) {
				assert.Equal(t, true, p["includeCustomFormatWhenRenaming"])
				specs := p["specifications"].([]map[string]any)
				require.Len(t, specs, 1)
				assert.Equal(t, "x265", specs[0]["name"])
				assert.Equal(t, false, specs[0]["negate"])
				assert.Equal(t, true, specs[0]["required"])
				assert.Equal(t, []map[string]any{{"name": "value", "value": "x265"}}, specs[0]["fields"])
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := buildCustomFormatPayload(tt.cf)
			require.NoError(t, err)
			tt.check(t, p)
		})
	}
}

func TestConditionFieldsNeedAValue(t *testing.T) {
	fields := []commonv1alpha1.SpecificationField{{Name: "value"}}

	_, err := buildCustomFormatPayload(commonv1alpha1.CustomFormat{
		Name:           "x265",
		Specifications: []commonv1alpha1.CustomFormatSpecification{{Name: "Title", Implementation: "ReleaseTitleSpecification", Fields: fields}},
	})
	require.EqualError(t, err, `customFormats(x265): Title: field "value": set value`)
	assert.Equal(t, failure.InvalidConfig, failure.KindOf(err))

	_, err = autoTagSpecificationPayload(
		commonv1alpha1.AutoTagSpecification{Name: "Genre", Implementation: "GenreSpecification", Fields: fields}, nil, nil, nil)
	require.EqualError(t, err, `field "value": set value`)
	assert.Equal(t, failure.InvalidConfig, failure.KindOf(err))
}

// TestPayloadsAreJSONSerializable verifies all payload builders produce JSON-safe maps.
func TestPayloadsAreJSONSerializable(t *testing.T) {
	dc := BuildDownloadClientPayload(
		commonv1alpha1.DownloadClient{Name: "test", Protocol: "torrent", Implementation: "QBittorrent", Host: "h", Port: 80},
		DownloadClientResolvedSecrets{}, "tvCategory", nil,
	)
	idx := BuildIndexerPayload(commonv1alpha1.Indexer{Name: "test", Protocol: "usenet", Implementation: "Newznab"}, nil)
	notif := provider.NotificationPayload(provider.Notification{Name: "test", Implementation: "Discord"}, nil)
	cf, err := buildCustomFormatPayload(commonv1alpha1.CustomFormat{Name: "test"})
	require.NoError(t, err)

	for name, payload := range map[string]any{
		"downloadClient": dc, "indexer": idx, "notification": notif, "customFormat": cf,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := json.Marshal(payload)
			assert.NoError(t, err)
		})
	}
}
