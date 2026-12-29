package v1alpha1

import (
	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// LidarrMetadataProfile defines a Lidarr metadata profile. Each list names
// what to allow, and Lidarr disallows the rest; a list left out keeps what the
// profile has, or Lidarr's defaults for a new profile.
type LidarrMetadataProfile struct {
	// name identifies the profile.
	// +required
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name,omitempty"`

	// primaryAlbumTypes are the primary album types to allow, such as Album,
	// EP or Single.
	// +optional
	// +listType=set
	// +kubebuilder:validation:items:MinLength=1
	PrimaryAlbumTypes []string `json:"primaryAlbumTypes,omitempty"`

	// secondaryAlbumTypes are the secondary album types to allow, such as
	// Studio, Live or Compilation.
	// +optional
	// +listType=set
	// +kubebuilder:validation:items:MinLength=1
	SecondaryAlbumTypes []string `json:"secondaryAlbumTypes,omitempty"`

	// releaseStatuses are the release statuses to allow, such as Official.
	// +optional
	// +listType=set
	// +kubebuilder:validation:items:MinLength=1
	ReleaseStatuses []string `json:"releaseStatuses,omitempty"`
}

// LidarrSpec is a Lidarr instance's connection and app-wide settings. Indexers
// and download clients are resources of their own that refer to it.
type LidarrSpec struct {
	// connection defines how to connect to the Lidarr instance.
	// +required
	Connection commonv1alpha1.AppConnection `json:"connection,omitempty"`

	// reconcile configures reconciliation behavior (e.g., sync interval).
	// +optional
	Reconcile *commonv1alpha1.ReconcileConfig `json:"reconcile,omitempty"`

	// mediaManagement configures media management settings.
	// +optional
	MediaManagement *LidarrMediaManagement `json:"mediaManagement,omitempty"`

	// naming configures artist and track naming formats.
	// +optional
	Naming *LidarrNaming `json:"naming,omitempty"`

	// indexerConfig configures global indexer settings.
	// +optional
	IndexerConfig *LidarrIndexerConfig `json:"indexerConfig,omitempty"`

	// downloadClientConfig configures global download client behavior.
	// +optional
	DownloadClientConfig *LidarrDownloadClientConfig `json:"downloadClientConfig,omitempty"`

	// ui configures UI display settings.
	// +optional
	UI *LidarrUI `json:"ui,omitempty"`

	// metadataProvider configures the tags Lidarr writes into audio files and
	// the metadata server it uses.
	// +optional
	MetadataProvider *LidarrMetadataProvider `json:"metadataProvider,omitempty"`

	// rootFolders defines music library root folder paths.
	// +optional
	// +listType=map
	// +listMapKey=path
	RootFolders []LidarrRootFolder `json:"rootFolders,omitempty"`

	// remotePathMappings translates paths reported by remote download clients.
	// Entries are matched by host and remotePath. Only operator-created entries can be pruned.
	// +optional
	// +listType=map
	// +listMapKey=host
	// +listMapKey=remotePath
	RemotePathMappings []commonv1alpha1.RemotePathMapping `json:"remotePathMappings,omitempty"`

	// qualityProfiles defines quality profiles for controlling download quality preferences.
	// +optional
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:XValidation:rule="self.all(p, !has(p.language))",message="only Radarr quality profiles take a language"
	// +kubebuilder:validation:MaxItems=50
	QualityProfiles []commonv1alpha1.QualityProfile `json:"qualityProfiles,omitempty"`

	// customFormats defines custom format scoring rules for release selection.
	// +optional
	// +listType=map
	// +listMapKey=name
	CustomFormats []commonv1alpha1.CustomFormat `json:"customFormats,omitempty"`

	// qualityDefinitions sets the size limits of the app's qualities. The app
	// has a fixed set of qualities, so none is created or pruned, and qualities
	// left out keep their limits.
	// +optional
	// +listType=map
	// +listMapKey=quality
	QualityDefinitions []commonv1alpha1.QualityDefinition `json:"qualityDefinitions,omitempty"`

	// metadataConsumers configures the app's metadata writers, which it keeps
	// one of per type: none is created or pruned, and consumers left out keep
	// their settings.
	// +optional
	// +listType=map
	// +listMapKey=implementation
	MetadataConsumers []commonv1alpha1.MetadataConsumer `json:"metadataConsumers,omitempty"`

	// autoTags tags the app's items that match each auto tag's conditions.
	// +optional
	// +listType=map
	// +listMapKey=name
	AutoTags []commonv1alpha1.AutoTag `json:"autoTags,omitempty"`

	// delayProfiles defines delay profiles. The app checks tagged profiles in
	// the order listed, and the default profile, the one without tags, last.
	// Only operator-created profiles can be pruned, so the default never is.
	// +optional
	// +kubebuilder:validation:MaxItems=50
	// +kubebuilder:validation:XValidation:rule="self.filter(p, !has(p.tagLabels) || size(p.tagLabels) == 0).size() <= 1",message="only one delay profile can be without tags"
	// +listType=atomic
	DelayProfiles []commonv1alpha1.DelayProfile `json:"delayProfiles,omitempty"`

	// metadataProfiles defines metadata profiles, matched by name: which album
	// types and release statuses Lidarr considers for an artist. Root folders
	// and import lists can name a profile declared here.
	// +optional
	// +listType=map
	// +listMapKey=name
	MetadataProfiles []LidarrMetadataProfile `json:"metadataProfiles,omitempty"`

	// releaseProfiles defines release profiles: terms a release must or must
	// not contain. The app gives them no name, so each is matched by its terms,
	// indexer and tags. Changing any of those makes a new profile, and prune
	// deletes the old one if the operator created it.
	// +optional
	// +listType=atomic
	// +kubebuilder:validation:MaxItems=50
	// +kubebuilder:validation:XValidation:rule="self.all(a, self.exists_one(b, (has(a.required) ? a.required : []) == (has(b.required) ? b.required : []) && (has(a.ignored) ? a.ignored : []) == (has(b.ignored) ? b.ignored : []) && (has(a.indexerName) ? a.indexerName : '') == (has(b.indexerName) ? b.indexerName : '') && (has(a.tagLabels) ? a.tagLabels : []) == (has(b.tagLabels) ? b.tagLabels : [])))",message="two release profiles have the same terms, indexer and tags"
	ReleaseProfiles []commonv1alpha1.UnnamedReleaseProfile `json:"releaseProfiles,omitempty"`

	// tags defines tags for linking resources together.
	// +optional
	// +listType=map
	// +listMapKey=label
	Tags []commonv1alpha1.Tag `json:"tags,omitempty"`

	// notifications defines notification/connection configurations.
	// +optional
	// +listType=map
	// +listMapKey=name
	Notifications []LidarrNotification `json:"notifications,omitempty"`

	// importLists defines import list configurations for automatic content addition.
	// +optional
	// +listType=map
	// +listMapKey=name
	ImportLists []LidarrImportList `json:"importLists,omitempty"`
}

// LidarrRootFolder is a root folder in Lidarr, with the settings for what is added to
// it.
type LidarrRootFolder struct {
	commonv1alpha1.RootFolder `json:",inline"`

	// name labels the root folder. A new folder is named after the last element
	// of path unless this is set.
	// +optional
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name,omitempty"`

	// defaultQualityProfileName is the quality profile for artists added to this
	// folder, resolved against the app on each reconciliation after declared
	// quality profiles are applied.
	// +required
	// +kubebuilder:validation:MinLength=1
	DefaultQualityProfileName string `json:"defaultQualityProfileName,omitempty"`

	// defaultMetadataProfileName is the metadata profile for artists added to
	// this folder, resolved against the app on each reconciliation.
	// +required
	// +kubebuilder:validation:MinLength=1
	DefaultMetadataProfileName string `json:"defaultMetadataProfileName,omitempty"`

	// defaultMonitorOption is what to monitor of an artist added to this folder.
	// +optional
	// +kubebuilder:validation:Enum=all;future;missing;existing;latest;first;none
	DefaultMonitorOption string `json:"defaultMonitorOption,omitempty"`

	// defaultNewItemMonitorOption is whether albums released later are monitored:
	// all, none or new.
	// +optional
	// +kubebuilder:validation:Enum=all;none;new
	DefaultNewItemMonitorOption string `json:"defaultNewItemMonitorOption,omitempty"`

	// defaultTagLabels tags artists added to this folder, by label. An empty list
	// clears the tags.
	// +optional
	// +listType=set
	// +kubebuilder:validation:items:MinLength=1
	// +kubebuilder:validation:items:Pattern=`^[a-zA-Z0-9-]+$`
	DefaultTagLabels []string `json:"defaultTagLabels,omitempty"`
}

// LidarrNotification is a notification (a "Connect" entry) in Lidarr.
// +kubebuilder:validation:XValidation:rule="has(self.appRef) ? !has(self.implementation) && !has(self.configContract) : has(self.implementation)",message="set appRef, or implementation, not both"
type LidarrNotification struct {
	commonv1alpha1.Notification `json:",inline"`

	// appRef names the media server's resource, a Jellyfin or Plex, whose
	// connection is used in place of implementation, configContract and the
	// host, port, useSsl, urlBase and apiKey or authToken fields. That Jellyfin
	// must set its connection's apiKeySecretRef.
	// +optional
	// +kubebuilder:validation:XValidation:rule="self.kind in ['Jellyfin', 'Plex']",message="a notification refers to a Jellyfin or Plex"
	AppRef *commonv1alpha1.AppRef `json:"appRef,omitempty"`

	// onReleaseImport fires when a release is imported.
	// +optional
	OnReleaseImport *bool `json:"onReleaseImport,omitempty"`

	// onUpgrade fires when an existing file is upgraded.
	// +optional
	OnUpgrade *bool `json:"onUpgrade,omitempty"`

	// onRename fires when files are renamed.
	// +optional
	OnRename *bool `json:"onRename,omitempty"`

	// onArtistAdd fires when an artist is added.
	// +optional
	OnArtistAdd *bool `json:"onArtistAdd,omitempty"`

	// onArtistDelete fires when an artist is deleted.
	// +optional
	OnArtistDelete *bool `json:"onArtistDelete,omitempty"`

	// onAlbumDelete fires when an album is deleted.
	// +optional
	OnAlbumDelete *bool `json:"onAlbumDelete,omitempty"`

	// onTrackRetag fires when track tags are rewritten.
	// +optional
	OnTrackRetag *bool `json:"onTrackRetag,omitempty"`

	// onDownloadFailure fires when a download fails.
	// +optional
	OnDownloadFailure *bool `json:"onDownloadFailure,omitempty"`

	// onImportFailure fires when an import fails.
	// +optional
	OnImportFailure *bool `json:"onImportFailure,omitempty"`

	// onHealthRestored fires when a health check recovers.
	// +optional
	OnHealthRestored *bool `json:"onHealthRestored,omitempty"`
}

// LidarrImportList is an import list that adds artists and albums to Lidarr.
type LidarrImportList struct {
	commonv1alpha1.ImportList `json:",inline"`

	// enableAutomaticAdd adds artists and albums from this list automatically. Lidarr can't
	// turn a list off, so set this to false to keep one from adding anything.
	// +optional
	EnableAutomaticAdd *bool `json:"enableAutomaticAdd,omitempty"`

	// shouldSearch searches for what this list adds.
	// +optional
	ShouldSearch *bool `json:"shouldSearch,omitempty"`

	// shouldMonitor controls how imported artists are monitored.
	// +optional
	// +kubebuilder:validation:Enum=entireArtist;specificAlbum;none
	ShouldMonitor string `json:"shouldMonitor,omitempty"`

	// monitorNewItems monitors albums added later to imported artists: all, none or
	// new.
	// +optional
	// +kubebuilder:validation:Enum=all;none;new
	MonitorNewItems string `json:"monitorNewItems,omitempty"`

	// shouldMonitorExisting also applies shouldMonitor to artists already in the
	// library.
	// +optional
	ShouldMonitorExisting *bool `json:"shouldMonitorExisting,omitempty"`

	// metadataProfileName is the metadata profile for imported artists, resolved
	// against the app on each reconciliation.
	// +optional
	// +kubebuilder:validation:MinLength=1
	MetadataProfileName string `json:"metadataProfileName,omitempty"`
}

// LidarrMediaManagement configures how Lidarr handles media files.
// +kubebuilder:validation:XValidation:rule="!has(self.useScriptImport) || !self.useScriptImport || !has(self.scriptImportPath) || size(self.scriptImportPath) > 0",message="useScriptImport needs a scriptImportPath"
type LidarrMediaManagement struct {
	// copyUsingHardlinks uses hardlinks instead of copies when importing.
	// +optional
	CopyUsingHardlinks *bool `json:"copyUsingHardlinks,omitempty"`

	// deleteEmptyFolders removes empty artist folders after cleanup.
	// +optional
	DeleteEmptyFolders *bool `json:"deleteEmptyFolders,omitempty"`

	// importExtraFiles imports additional files alongside media.
	// +optional
	ImportExtraFiles *bool `json:"importExtraFiles,omitempty"`

	// extraFileExtensions is a comma-separated list of extra file extensions to import.
	// +optional
	// +kubebuilder:validation:MinLength=1
	ExtraFileExtensions string `json:"extraFileExtensions,omitempty"`

	// downloadPropersAndRepacks controls how proper/repack releases are handled.
	// +optional
	// +kubebuilder:validation:Enum=preferAndUpgrade;doNotPrefer;doNotUpgrade
	DownloadPropersAndRepacks string `json:"downloadPropersAndRepacks,omitempty"`

	// recycleBin is the path to the recycling bin folder. An empty string
	// turns the recycling bin off.
	// +optional
	RecycleBin *string `json:"recycleBin,omitempty"`

	// recycleBinCleanupDays is how many days files stay in the recycling bin.
	// +optional
	RecycleBinCleanupDays *int32 `json:"recycleBinCleanupDays,omitempty"`

	// minimumFreeSpaceWhenImporting is the minimum free space in MB required to import.
	// +optional
	MinimumFreeSpaceWhenImporting *int32 `json:"minimumFreeSpaceWhenImporting,omitempty"`

	// rescanAfterRefresh controls when to rescan artist folders.
	// +optional
	// +kubebuilder:validation:Enum=always;afterManual;never
	RescanAfterRefresh string `json:"rescanAfterRefresh,omitempty"`

	// setPermissionsLinux enables setting file permissions on import.
	// +optional
	SetPermissionsLinux *bool `json:"setPermissionsLinux,omitempty"`

	// createEmptyArtistFolders creates folders for artists with no files.
	// +optional
	CreateEmptyArtistFolders *bool `json:"createEmptyArtistFolders,omitempty"`

	// fileDate sets an imported file's modified date: none keeps it,
	// albumReleaseDate uses the album's release date.
	// +optional
	// +kubebuilder:validation:Enum=none;albumReleaseDate
	FileDate string `json:"fileDate,omitempty"`

	// chmodFolder is the octal mode, such as 755, given to media folders
	// when setPermissionsLinux is on. Files get it without the execute bits.
	// +optional
	// +kubebuilder:validation:MinLength=3
	// +kubebuilder:validation:Pattern=`^[0-7]{3,4}$`
	ChmodFolder string `json:"chmodFolder,omitempty"`

	// chownGroup is the group name or gid given to imported files when
	// setPermissionsLinux is on. An empty string leaves the group alone.
	// +optional
	ChownGroup *string `json:"chownGroup,omitempty"`

	// autoUnmonitorPreviouslyDownloadedTracks unmonitors tracks deleted from
	// disk.
	// +optional
	AutoUnmonitorPreviouslyDownloadedTracks *bool `json:"autoUnmonitorPreviouslyDownloadedTracks,omitempty"`

	// watchLibraryForChanges rescans when files in a root folder change.
	// +optional
	WatchLibraryForChanges *bool `json:"watchLibraryForChanges,omitempty"`

	// allowFingerprinting matches tracks by audio fingerprint: never, for new
	// files, or for all files.
	// +optional
	// +kubebuilder:validation:Enum=never;newFiles;allFiles
	AllowFingerprinting string `json:"allowFingerprinting,omitempty"`

	// skipFreeSpaceCheckWhenImporting skips free space check during import.
	// +optional
	SkipFreeSpaceCheckWhenImporting *bool `json:"skipFreeSpaceCheckWhenImporting,omitempty"`

	// enableMediaInfo enables media info scanning.
	// +optional
	EnableMediaInfo *bool `json:"enableMediaInfo,omitempty"`

	// useScriptImport imports with the script at scriptImportPath instead of
	// copying or hardlinking.
	// +optional
	UseScriptImport *bool `json:"useScriptImport,omitempty"`

	// scriptImportPath is the script run for each import when useScriptImport
	// is on. An empty string means none.
	// +optional
	ScriptImportPath *string `json:"scriptImportPath,omitempty"`
}

// LidarrNaming configures artist and track naming conventions.
type LidarrNaming struct {
	// renameTracks enables automatic track file renaming.
	// +optional
	RenameTracks *bool `json:"renameTracks,omitempty"`

	// replaceIllegalCharacters replaces illegal characters in filenames.
	// +optional
	ReplaceIllegalCharacters *bool `json:"replaceIllegalCharacters,omitempty"`

	// standardTrackFormat is the naming format for standard tracks.
	// +optional
	// +kubebuilder:validation:MinLength=1
	StandardTrackFormat string `json:"standardTrackFormat,omitempty"`

	// multiDiscTrackFormat is the naming format for multi-disc tracks.
	// +optional
	// +kubebuilder:validation:MinLength=1
	MultiDiscTrackFormat string `json:"multiDiscTrackFormat,omitempty"`

	// artistFolderFormat is the naming format for artist folders.
	// +optional
	// +kubebuilder:validation:MinLength=1
	ArtistFolderFormat string `json:"artistFolderFormat,omitempty"`

	// colonReplacementFormat defines how colons are replaced in filenames.
	// +optional
	// +kubebuilder:validation:Enum=delete;dash;spaceDash;spaceDashSpace;smart
	ColonReplacementFormat string `json:"colonReplacementFormat,omitempty"`
}

// LidarrIndexerConfig configures global indexer settings.
type LidarrIndexerConfig struct {
	// minimumAge is the minimum age in minutes before downloading.
	// +optional
	MinimumAge *int32 `json:"minimumAge,omitempty"`

	// retention is the usenet retention in days. 0 means unlimited.
	// +optional
	Retention *int32 `json:"retention,omitempty"`

	// maximumSize is the maximum release size in MB. 0 means unlimited.
	// +optional
	MaximumSize *int32 `json:"maximumSize,omitempty"`

	// rssSyncInterval is the RSS sync interval in minutes. 0 disables RSS.
	// +optional
	RSSSyncInterval *int32 `json:"rssSyncInterval,omitempty"`
}

// LidarrDownloadClientConfig configures global download client behavior.
type LidarrDownloadClientConfig struct {
	// enableCompletedDownloadHandling auto-imports completed downloads.
	// +optional
	EnableCompletedDownloadHandling *bool `json:"enableCompletedDownloadHandling,omitempty"`

	// autoRedownloadFailed automatically searches when a download fails.
	// +optional
	AutoRedownloadFailed *bool `json:"autoRedownloadFailed,omitempty"`

	// autoRedownloadFailedFromInteractiveSearch auto-searches failed interactive searches.
	// +optional
	AutoRedownloadFailedFromInteractiveSearch *bool `json:"autoRedownloadFailedFromInteractiveSearch,omitempty"`

	// downloadClientWorkingFolders lists, separated by |, the folders download
	// clients unpack and fail into, which imports skip. The app's default is
	// _UNPACK_|_FAILED_.
	// +optional
	// +kubebuilder:validation:MinLength=1
	DownloadClientWorkingFolders string `json:"downloadClientWorkingFolders,omitempty"`
}

// LidarrUI configures UI display settings.
type LidarrUI struct {
	// firstDayOfWeek is the first day of the week. 0=Sunday, 1=Monday.
	// +optional
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=1
	FirstDayOfWeek *int32 `json:"firstDayOfWeek,omitempty"`

	// shortDateFormat is the short date display format.
	// +optional
	// +kubebuilder:validation:MinLength=1
	ShortDateFormat string `json:"shortDateFormat,omitempty"`

	// longDateFormat is the long date display format.
	// +optional
	// +kubebuilder:validation:MinLength=1
	LongDateFormat string `json:"longDateFormat,omitempty"`

	// timeFormat is the time display format.
	// +optional
	// +kubebuilder:validation:MinLength=1
	TimeFormat string `json:"timeFormat,omitempty"`

	// showRelativeDates shows relative dates (today, yesterday).
	// +optional
	ShowRelativeDates *bool `json:"showRelativeDates,omitempty"`

	// theme is the UI theme.
	// +optional
	// +kubebuilder:validation:Enum=auto;dark;light
	Theme string `json:"theme,omitempty"`

	// enableColorImpairedMode enables color-impaired accessibility mode.
	// +optional
	EnableColorImpairedMode *bool `json:"enableColorImpairedMode,omitempty"`

	// uiLanguage is the UI language ID. 1=English.
	// +optional
	UILanguage *int32 `json:"uiLanguage,omitempty"`
}

// LidarrMetadataProvider configures Lidarr's metadata settings.
type LidarrMetadataProvider struct {
	// metadataSource is the URL of a metadata server Lidarr uses in place of
	// its own. An empty string means its own. Lidarr's UI doesn't show this
	// setting.
	// +optional
	// +kubebuilder:validation:Pattern=`^$|^https?://`
	MetadataSource *string `json:"metadataSource,omitempty"`

	// writeAudioTags is when Lidarr tags audio files with metadata: no, newFiles
	// for new downloads only, allFiles when files are first imported (altering
	// existing files), or sync to keep every file in sync with MusicBrainz.
	// +optional
	// +kubebuilder:validation:Enum=no;newFiles;allFiles;sync
	WriteAudioTags string `json:"writeAudioTags,omitempty"`

	// scrubAudioTags removes existing tags from files, leaving only those
	// Lidarr adds.
	// +optional
	ScrubAudioTags *bool `json:"scrubAudioTags,omitempty"`

	// embedCoverArt embeds album art into audio files when Lidarr writes tags.
	// +optional
	EmbedCoverArt *bool `json:"embedCoverArt,omitempty"`
}

// LidarrStatus defines the observed state of Lidarr.
// +kubebuilder:validation:MinProperties=1
type LidarrStatus struct {
	commonv1alpha1.ConfigStatus `json:",inline"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:categories=arrchitect
// +kubebuilder:printcolumn:name="Ready",type="string",JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Reason",type="string",JSONPath=`.status.conditions[?(@.type=="Ready")].reason`
// +kubebuilder:printcolumn:name="Last Sync",type="date",JSONPath=`.status.lastSyncTime`
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=`.metadata.creationTimestamp`

// Lidarr configures a Lidarr instance the operator connects to.
type Lidarr struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is the standard object metadata.
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec is the desired state of the Lidarr.
	// +required
	Spec LidarrSpec `json:"spec,omitzero"`

	// status is the observed state of the Lidarr.
	// +optional
	Status LidarrStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// LidarrList contains a list of Lidarr.
type LidarrList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []Lidarr `json:"items"`
}

func (c *Lidarr) GetConfigStatus() *commonv1alpha1.ConfigStatus       { return &c.Status.ConfigStatus }
func (c *Lidarr) GetReconcileConfig() *commonv1alpha1.ReconcileConfig { return c.Spec.Reconcile }
