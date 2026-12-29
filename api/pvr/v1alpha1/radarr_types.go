package v1alpha1

import (
	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// RadarrSpec is a Radarr instance's connection and app-wide settings. Indexers
// and download clients are resources of their own that refer to it.
type RadarrSpec struct {
	// connection defines how to connect to the Radarr instance.
	// +required
	Connection commonv1alpha1.AppConnection `json:"connection,omitempty"`

	// reconcile configures reconciliation behavior (e.g., sync interval).
	// +optional
	Reconcile *commonv1alpha1.ReconcileConfig `json:"reconcile,omitempty"`

	// mediaManagement configures media management settings.
	// +optional
	MediaManagement *RadarrMediaManagement `json:"mediaManagement,omitempty"`

	// naming configures movie and folder naming formats.
	// +optional
	Naming *RadarrNaming `json:"naming,omitempty"`

	// indexerConfig configures global indexer settings.
	// +optional
	IndexerConfig *RadarrIndexerConfig `json:"indexerConfig,omitempty"`

	// downloadClientConfig configures global download client behavior.
	// +optional
	DownloadClientConfig *RadarrDownloadClientConfig `json:"downloadClientConfig,omitempty"`

	// ui configures UI display settings.
	// +optional
	UI *RadarrUI `json:"ui,omitempty"`

	// metadataConfig configures Radarr's metadata options.
	// +optional
	MetadataConfig RadarrMetadataConfig `json:"metadataConfig,omitzero"`

	// importListConfig configures what Radarr does with a movie its import
	// lists no longer have.
	// +optional
	ImportListConfig RadarrImportListConfig `json:"importListConfig,omitzero"`

	// rootFolders defines media library root folder paths.
	// +optional
	// +listType=map
	// +listMapKey=path
	RootFolders []commonv1alpha1.RootFolder `json:"rootFolders,omitempty"`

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

	// releaseProfiles defines release profiles: terms a release must or must not
	// contain, matched by name.
	// +optional
	// +listType=map
	// +listMapKey=name
	ReleaseProfiles []commonv1alpha1.ReleaseProfile `json:"releaseProfiles,omitempty"`

	// tags defines tags for linking resources together.
	// +optional
	// +listType=map
	// +listMapKey=label
	Tags []commonv1alpha1.Tag `json:"tags,omitempty"`

	// notifications defines notification/connection configurations.
	// +optional
	// +listType=map
	// +listMapKey=name
	Notifications []RadarrNotification `json:"notifications,omitempty"`

	// importLists defines import list configurations for automatic content addition.
	// +optional
	// +listType=map
	// +listMapKey=name
	ImportLists []RadarrImportList `json:"importLists,omitempty"`
}

// RadarrNotification is a notification (a "Connect" entry) in Radarr.
// +kubebuilder:validation:XValidation:rule="has(self.appRef) ? !has(self.implementation) && !has(self.configContract) : has(self.implementation)",message="set appRef, or implementation, not both"
type RadarrNotification struct {
	commonv1alpha1.Notification `json:",inline"`

	// appRef names the media server's resource, a Jellyfin or Plex, whose
	// connection is used in place of implementation, configContract and the
	// host, port, useSsl, urlBase and apiKey or authToken fields. That Jellyfin
	// must set its connection's apiKeySecretRef.
	// +optional
	// +kubebuilder:validation:XValidation:rule="self.kind in ['Jellyfin', 'Plex']",message="a notification refers to a Jellyfin or Plex"
	AppRef *commonv1alpha1.AppRef `json:"appRef,omitempty"`

	// onDownload fires when a download is imported.
	// +optional
	OnDownload *bool `json:"onDownload,omitempty"`

	// onUpgrade fires when an existing file is upgraded.
	// +optional
	OnUpgrade *bool `json:"onUpgrade,omitempty"`

	// onRename fires when files are renamed.
	// +optional
	OnRename *bool `json:"onRename,omitempty"`

	// onMovieAdded fires when a new movie is added.
	// +optional
	OnMovieAdded *bool `json:"onMovieAdded,omitempty"`

	// onMovieDelete fires when a movie is deleted.
	// +optional
	OnMovieDelete *bool `json:"onMovieDelete,omitempty"`

	// onMovieFileDelete fires when a movie file is deleted.
	// +optional
	OnMovieFileDelete *bool `json:"onMovieFileDelete,omitempty"`

	// onMovieFileDeleteForUpgrade fires when a movie file is deleted for upgrade.
	// +optional
	OnMovieFileDeleteForUpgrade *bool `json:"onMovieFileDeleteForUpgrade,omitempty"`

	// onHealthRestored fires when a health check recovers.
	// +optional
	OnHealthRestored *bool `json:"onHealthRestored,omitempty"`

	// onManualInteractionRequired fires when manual interaction is needed.
	// +optional
	OnManualInteractionRequired *bool `json:"onManualInteractionRequired,omitempty"`
}

// RadarrImportList is an import list that adds movies to Radarr.
type RadarrImportList struct {
	commonv1alpha1.ImportList `json:",inline"`

	// enabled controls whether this import list is active. A new import list is
	// enabled unless this is false.
	// +optional
	Enabled *bool `json:"enabled,omitempty"`

	// enableAuto adds movies from this list automatically.
	// +optional
	EnableAuto *bool `json:"enableAuto,omitempty"`

	// searchOnAdd searches for the movies this list adds.
	// +optional
	SearchOnAdd *bool `json:"searchOnAdd,omitempty"`

	// monitor controls how imported movies are monitored.
	// +optional
	// +kubebuilder:validation:Enum=movieOnly;movieAndCollection;none
	Monitor string `json:"monitor,omitempty"`

	// minimumAvailability controls when imported movies are considered available.
	// +optional
	// +kubebuilder:validation:Enum=announced;inCinemas;released
	MinimumAvailability string `json:"minimumAvailability,omitempty"`
}

// RadarrMediaManagement configures how Radarr handles media files.
// +kubebuilder:validation:XValidation:rule="!has(self.useScriptImport) || !self.useScriptImport || !has(self.scriptImportPath) || size(self.scriptImportPath) > 0",message="useScriptImport needs a scriptImportPath"
type RadarrMediaManagement struct {
	// autoUnmonitorPreviouslyDownloadedMovies unmonitors movies deleted from
	// disk.
	// +optional
	AutoUnmonitorPreviouslyDownloadedMovies *bool `json:"autoUnmonitorPreviouslyDownloadedMovies,omitempty"`

	// createEmptyMovieFolders creates folders for movies with no files.
	// +optional
	CreateEmptyMovieFolders *bool `json:"createEmptyMovieFolders,omitempty"`

	// autoRenameFolders automatically renames movie folders when the movie title changes.
	// +optional
	AutoRenameFolders *bool `json:"autoRenameFolders,omitempty"`

	// pathsDefaultStatic prevents Radarr from updating paths when the root folder changes.
	// +optional
	PathsDefaultStatic *bool `json:"pathsDefaultStatic,omitempty"`

	// copyUsingHardlinks uses hardlinks instead of copies when importing.
	// +optional
	CopyUsingHardlinks *bool `json:"copyUsingHardlinks,omitempty"`

	// deleteEmptyFolders removes empty movie folders after cleanup.
	// +optional
	DeleteEmptyFolders *bool `json:"deleteEmptyFolders,omitempty"`

	// importExtraFiles imports additional files (subtitles, etc.) alongside media.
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

	// enableMediaInfo enables media info scanning.
	// +optional
	EnableMediaInfo *bool `json:"enableMediaInfo,omitempty"`

	// rescanAfterRefresh controls when to rescan movie folders.
	// +optional
	// +kubebuilder:validation:Enum=always;afterManual;never
	RescanAfterRefresh string `json:"rescanAfterRefresh,omitempty"`

	// setPermissionsLinux enables setting file permissions on import.
	// +optional
	SetPermissionsLinux *bool `json:"setPermissionsLinux,omitempty"`

	// skipFreeSpaceCheckWhenImporting skips free space check during import.
	// +optional
	SkipFreeSpaceCheckWhenImporting *bool `json:"skipFreeSpaceCheckWhenImporting,omitempty"`

	// fileDate sets an imported file's modified date: none keeps it, cinemas and
	// release use the movie's cinema or physical release date.
	// +optional
	// +kubebuilder:validation:Enum=none;cinemas;release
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

	// useScriptImport imports with the script at scriptImportPath instead of
	// copying or hardlinking.
	// +optional
	UseScriptImport *bool `json:"useScriptImport,omitempty"`

	// scriptImportPath is the script run for each import when useScriptImport
	// is on. An empty string means none.
	// +optional
	ScriptImportPath *string `json:"scriptImportPath,omitempty"`
}

// RadarrNaming configures movie and folder naming conventions.
type RadarrNaming struct {
	// renameMovies enables automatic movie file renaming.
	// +optional
	RenameMovies *bool `json:"renameMovies,omitempty"`

	// replaceIllegalCharacters replaces illegal characters in filenames.
	// +optional
	ReplaceIllegalCharacters *bool `json:"replaceIllegalCharacters,omitempty"`

	// colonReplacementFormat defines how colons are replaced in filenames.
	// +optional
	// +kubebuilder:validation:Enum=delete;dash;spaceDash;spaceDashSpace;smart
	ColonReplacementFormat string `json:"colonReplacementFormat,omitempty"`

	// standardMovieFormat is the naming format for movies.
	// +optional
	// +kubebuilder:validation:MinLength=1
	StandardMovieFormat string `json:"standardMovieFormat,omitempty"`

	// movieFolderFormat is the naming format for movie folders.
	// +optional
	// +kubebuilder:validation:MinLength=1
	MovieFolderFormat string `json:"movieFolderFormat,omitempty"`
}

// RadarrIndexerConfig configures global indexer settings.
type RadarrIndexerConfig struct {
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

	// preferIndexerFlags prefers releases with indexer flags.
	// +optional
	PreferIndexerFlags *bool `json:"preferIndexerFlags,omitempty"`

	// availabilityDelay is the number of days to wait after a movie is available before searching.
	// +optional
	AvailabilityDelay *int32 `json:"availabilityDelay,omitempty"`

	// allowHardcodedSubs allows importing releases with hardcoded subtitles.
	// +optional
	AllowHardcodedSubs *bool `json:"allowHardcodedSubs,omitempty"`

	// whitelistedHardcodedSubs is a comma-separated list of subtitle languages to
	// allow when hardcoded. An empty string means none.
	// +optional
	WhitelistedHardcodedSubs *string `json:"whitelistedHardcodedSubs,omitempty"`
}

// RadarrDownloadClientConfig configures global download client behavior.
type RadarrDownloadClientConfig struct {
	// enableCompletedDownloadHandling auto-imports completed downloads.
	// +optional
	EnableCompletedDownloadHandling *bool `json:"enableCompletedDownloadHandling,omitempty"`

	// autoRedownloadFailed automatically searches when a download fails.
	// +optional
	AutoRedownloadFailed *bool `json:"autoRedownloadFailed,omitempty"`

	// autoRedownloadFailedFromInteractiveSearch auto-searches failed interactive searches.
	// +optional
	AutoRedownloadFailedFromInteractiveSearch *bool `json:"autoRedownloadFailedFromInteractiveSearch,omitempty"`

	// checkForFinishedDownloadInterval is the interval in minutes to check for finished downloads.
	// +optional
	CheckForFinishedDownloadInterval *int32 `json:"checkForFinishedDownloadInterval,omitempty"`

	// downloadClientWorkingFolders lists, separated by |, the folders download
	// clients unpack and fail into, which imports skip. The app's default is
	// _UNPACK_|_FAILED_.
	// +optional
	// +kubebuilder:validation:MinLength=1
	DownloadClientWorkingFolders string `json:"downloadClientWorkingFolders,omitempty"`
}

// RadarrUI configures UI display settings.
type RadarrUI struct {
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

	// movieRuntimeFormat controls how movie runtimes are displayed.
	// +optional
	// +kubebuilder:validation:Enum=hoursMinutes;minutes
	MovieRuntimeFormat string `json:"movieRuntimeFormat,omitempty"`

	// movieInfoLanguage is the language ID for movie information. -2=Original,
	// which needs Radarr 7.1.1 or later.
	// +optional
	MovieInfoLanguage *int32 `json:"movieInfoLanguage,omitempty"`
}

// RadarrImportListConfig configures Radarr's import list sync.
type RadarrImportListConfig struct {
	// listSyncLevel is what Radarr does with a movie no import list has any
	// more: disabled, logOnly, keepAndUnmonitor, removeAndKeep to remove it and
	// keep its files, or removeAndDelete to remove it and delete its files.
	// +required
	// +kubebuilder:validation:Enum=disabled;logOnly;keepAndUnmonitor;removeAndKeep;removeAndDelete
	ListSyncLevel string `json:"listSyncLevel,omitempty"`
}

// RadarrMetadataConfig configures Radarr's metadata options.
type RadarrMetadataConfig struct {
	// certificationCountry is the country whose movie certifications (age
	// ratings) Radarr uses.
	// +required
	// +kubebuilder:validation:Enum=au;br;ca;fr;de;gb;in;ie;it;nz;ro;es;us
	CertificationCountry string `json:"certificationCountry,omitempty"`
}

// RadarrStatus defines the observed state of Radarr.
// +kubebuilder:validation:MinProperties=1
type RadarrStatus struct {
	commonv1alpha1.ConfigStatus `json:",inline"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:categories=arrchitect
// +kubebuilder:printcolumn:name="Ready",type="string",JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Reason",type="string",JSONPath=`.status.conditions[?(@.type=="Ready")].reason`
// +kubebuilder:printcolumn:name="Last Sync",type="date",JSONPath=`.status.lastSyncTime`
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=`.metadata.creationTimestamp`

// Radarr configures a Radarr instance the operator connects to.
type Radarr struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is the standard object metadata.
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec is the desired state of the Radarr.
	// +required
	Spec RadarrSpec `json:"spec,omitzero"`

	// status is the observed state of the Radarr.
	// +optional
	Status RadarrStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// RadarrList contains a list of Radarr.
type RadarrList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []Radarr `json:"items"`
}

func (c *Radarr) GetConfigStatus() *commonv1alpha1.ConfigStatus       { return &c.Status.ConfigStatus }
func (c *Radarr) GetReconcileConfig() *commonv1alpha1.ReconcileConfig { return c.Spec.Reconcile }
