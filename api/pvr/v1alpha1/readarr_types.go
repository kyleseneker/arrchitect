package v1alpha1

import (
	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ReadarrMetadataProfile defines a Readarr metadata profile. A setting left
// out keeps what the profile has, or Readarr's default for a new profile.
type ReadarrMetadataProfile struct {
	// name identifies the profile.
	// +required
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name,omitempty"`

	// minPopularity skips books whose popularity, ratings times rating count,
	// is below it. Readarr's own None profile sets 10000000000.
	// +optional
	// +kubebuilder:validation:Minimum=0
	MinPopularity *int64 `json:"minPopularity,omitempty"`

	// skipMissingDate skips books without a release date.
	// +optional
	SkipMissingDate *bool `json:"skipMissingDate,omitempty"`

	// skipMissingIsbn skips books without an ISBN or ASIN.
	// +optional
	SkipMissingIsbn *bool `json:"skipMissingIsbn,omitempty"`

	// skipPartsAndSets skips books that are parts of a book or sets of books.
	// +optional
	SkipPartsAndSets *bool `json:"skipPartsAndSets,omitempty"`

	// skipSeriesSecondary skips secondary books in a series, such as companions.
	// +optional
	SkipSeriesSecondary *bool `json:"skipSeriesSecondary,omitempty"`

	// allowedLanguages are the ISO 639-3 codes of the editions to allow, such
	// as eng; "null" allows editions without a language. An empty list allows
	// every language.
	// +optional
	// +listType=set
	// +kubebuilder:validation:items:MinLength=1
	AllowedLanguages []string `json:"allowedLanguages,omitempty"`

	// minPages skips editions with fewer pages.
	// +optional
	// +kubebuilder:validation:Minimum=0
	MinPages *int32 `json:"minPages,omitempty"`

	// ignored are terms that skip a book whose title contains one.
	// +optional
	// +listType=set
	// +kubebuilder:validation:items:MinLength=1
	Ignored []string `json:"ignored,omitempty"`
}

// ReadarrSpec is a Readarr instance's connection and app-wide settings. Indexers
// and download clients are resources of their own that refer to it.
type ReadarrSpec struct {
	// connection defines how to connect to the Readarr instance.
	// +required
	Connection commonv1alpha1.AppConnection `json:"connection,omitempty"`

	// reconcile configures reconciliation behavior (e.g., sync interval).
	// +optional
	Reconcile *commonv1alpha1.ReconcileConfig `json:"reconcile,omitempty"`

	// mediaManagement configures media management settings.
	// +optional
	MediaManagement *ReadarrMediaManagement `json:"mediaManagement,omitempty"`

	// naming configures author and book naming formats.
	// +optional
	Naming *ReadarrNaming `json:"naming,omitempty"`

	// indexerConfig configures global indexer settings.
	// +optional
	IndexerConfig *ReadarrIndexerConfig `json:"indexerConfig,omitempty"`

	// downloadClientConfig configures global download client behavior.
	// +optional
	DownloadClientConfig *ReadarrDownloadClientConfig `json:"downloadClientConfig,omitempty"`

	// ui configures UI display settings.
	// +optional
	UI *ReadarrUI `json:"ui,omitempty"`

	// metadataProvider configures the metadata Readarr sends to Calibre and
	// writes into audio files.
	// +optional
	MetadataProvider *ReadarrMetadataProvider `json:"metadataProvider,omitempty"`

	// development holds the settings on Readarr's hidden development page.
	// +optional
	Development ReadarrDevelopment `json:"development,omitzero"`

	// rootFolders defines book library root folder paths.
	// +optional
	// +listType=map
	// +listMapKey=path
	RootFolders []ReadarrRootFolder `json:"rootFolders,omitempty"`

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

	// delayProfiles defines delay profiles. The app checks tagged profiles in
	// the order listed, and the default profile, the one without tags, last.
	// Only operator-created profiles can be pruned, so the default never is.
	// +optional
	// +kubebuilder:validation:MaxItems=50
	// +kubebuilder:validation:XValidation:rule="self.filter(p, !has(p.tagLabels) || size(p.tagLabels) == 0).size() <= 1",message="only one delay profile can be without tags"
	// +listType=atomic
	DelayProfiles []commonv1alpha1.DelayProfile `json:"delayProfiles,omitempty"`

	// metadataProfiles defines metadata profiles, matched by name: which books
	// Readarr considers for an author. Root folders and import lists can name a
	// profile declared here.
	// +optional
	// +listType=map
	// +listMapKey=name
	MetadataProfiles []ReadarrMetadataProfile `json:"metadataProfiles,omitempty"`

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
	Notifications []ReadarrNotification `json:"notifications,omitempty"`

	// importLists defines import list configurations for automatic content addition.
	// +optional
	// +listType=map
	// +listMapKey=name
	ImportLists []ReadarrImportList `json:"importLists,omitempty"`
}

// ReadarrRootFolder is a root folder in Readarr, with the settings for what is added to
// it.
type ReadarrRootFolder struct {
	commonv1alpha1.RootFolder `json:",inline"`

	// name labels the root folder. A new folder is named after the last element
	// of path unless this is set.
	// +optional
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name,omitempty"`

	// defaultQualityProfileName is the quality profile for authors added to this
	// folder, resolved against the app on each reconciliation after declared
	// quality profiles are applied.
	// +required
	// +kubebuilder:validation:MinLength=1
	DefaultQualityProfileName string `json:"defaultQualityProfileName,omitempty"`

	// defaultMetadataProfileName is the metadata profile for authors added to
	// this folder, resolved against the app on each reconciliation.
	// +required
	// +kubebuilder:validation:MinLength=1
	DefaultMetadataProfileName string `json:"defaultMetadataProfileName,omitempty"`

	// defaultMonitorOption is what to monitor of an author added to this folder.
	// +optional
	// +kubebuilder:validation:Enum=all;future;missing;existing;latest;first;none
	DefaultMonitorOption string `json:"defaultMonitorOption,omitempty"`

	// defaultNewItemMonitorOption is whether books released later are monitored:
	// all, none or new.
	// +optional
	// +kubebuilder:validation:Enum=all;none;new
	DefaultNewItemMonitorOption string `json:"defaultNewItemMonitorOption,omitempty"`

	// defaultTagLabels tags authors added to this folder, by label. An empty list
	// clears the tags.
	// +optional
	// +listType=set
	// +kubebuilder:validation:items:MinLength=1
	// +kubebuilder:validation:items:Pattern=`^[a-zA-Z0-9-]+$`
	DefaultTagLabels []string `json:"defaultTagLabels,omitempty"`
}

// ReadarrNotification is a notification (a "Connect" entry) in Readarr.
// +kubebuilder:validation:XValidation:rule="has(self.appRef) ? !has(self.implementation) && !has(self.configContract) : has(self.implementation)",message="set appRef, or implementation, not both"
type ReadarrNotification struct {
	commonv1alpha1.Notification `json:",inline"`

	// appRef names the Plex resource whose connection is used in place of
	// implementation, configContract and the host, port, useSsl, urlBase and
	// authToken fields.
	// +optional
	// +kubebuilder:validation:XValidation:rule="self.kind == 'Plex'",message="Readarr notifications refer to a Plex; Readarr has no Jellyfin notification"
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

	// onAuthorAdded fires when an author is added.
	// +optional
	OnAuthorAdded *bool `json:"onAuthorAdded,omitempty"`

	// onAuthorDelete fires when an author is deleted.
	// +optional
	OnAuthorDelete *bool `json:"onAuthorDelete,omitempty"`

	// onBookDelete fires when a book is deleted.
	// +optional
	OnBookDelete *bool `json:"onBookDelete,omitempty"`

	// onBookFileDelete fires when a book file is deleted.
	// +optional
	OnBookFileDelete *bool `json:"onBookFileDelete,omitempty"`

	// onBookFileDeleteForUpgrade fires when a book file is deleted for an upgrade.
	// +optional
	OnBookFileDeleteForUpgrade *bool `json:"onBookFileDeleteForUpgrade,omitempty"`

	// onBookRetag fires when book file tags are rewritten.
	// +optional
	OnBookRetag *bool `json:"onBookRetag,omitempty"`

	// onDownloadFailure fires when a download fails.
	// +optional
	OnDownloadFailure *bool `json:"onDownloadFailure,omitempty"`

	// onImportFailure fires when an import fails.
	// +optional
	OnImportFailure *bool `json:"onImportFailure,omitempty"`
}

// ReadarrImportList is an import list that adds authors and books to Readarr.
type ReadarrImportList struct {
	commonv1alpha1.ImportList `json:",inline"`

	// enableAutomaticAdd adds authors and books from this list automatically. Readarr can't
	// turn a list off, so set this to false to keep one from adding anything.
	// +optional
	EnableAutomaticAdd *bool `json:"enableAutomaticAdd,omitempty"`

	// shouldSearch searches for what this list adds.
	// +optional
	ShouldSearch *bool `json:"shouldSearch,omitempty"`

	// shouldMonitor controls how imported authors are monitored.
	// +optional
	// +kubebuilder:validation:Enum=entireAuthor;specificBook;none
	ShouldMonitor string `json:"shouldMonitor,omitempty"`

	// monitorNewItems monitors books added later to imported authors: all, none or
	// new.
	// +optional
	// +kubebuilder:validation:Enum=all;none;new
	MonitorNewItems string `json:"monitorNewItems,omitempty"`

	// shouldMonitorExisting also applies shouldMonitor to authors already in the
	// library.
	// +optional
	ShouldMonitorExisting *bool `json:"shouldMonitorExisting,omitempty"`

	// metadataProfileName is the metadata profile for imported authors, resolved
	// against the app on each reconciliation.
	// +optional
	// +kubebuilder:validation:MinLength=1
	MetadataProfileName string `json:"metadataProfileName,omitempty"`
}

// ReadarrMediaManagement configures how Readarr handles media files.
type ReadarrMediaManagement struct {
	// copyUsingHardlinks uses hardlinks instead of copies when importing.
	// +optional
	CopyUsingHardlinks *bool `json:"copyUsingHardlinks,omitempty"`

	// deleteEmptyFolders removes empty author folders after cleanup.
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

	// rescanAfterRefresh controls when to rescan author folders.
	// +optional
	// +kubebuilder:validation:Enum=always;afterManual;never
	RescanAfterRefresh string `json:"rescanAfterRefresh,omitempty"`

	// setPermissionsLinux enables setting file permissions on import.
	// +optional
	SetPermissionsLinux *bool `json:"setPermissionsLinux,omitempty"`

	// createEmptyAuthorFolders creates folders for authors with no files.
	// +optional
	CreateEmptyAuthorFolders *bool `json:"createEmptyAuthorFolders,omitempty"`

	// fileDate sets an imported file's modified date: none keeps it,
	// bookReleaseDate uses the book's release date.
	// +optional
	// +kubebuilder:validation:Enum=none;bookReleaseDate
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

	// autoUnmonitorPreviouslyDownloadedBooks unmonitors books deleted from
	// disk.
	// +optional
	AutoUnmonitorPreviouslyDownloadedBooks *bool `json:"autoUnmonitorPreviouslyDownloadedBooks,omitempty"`

	// watchLibraryForChanges rescans when files in a root folder change.
	// +optional
	WatchLibraryForChanges *bool `json:"watchLibraryForChanges,omitempty"`

	// allowFingerprinting matches books by fingerprint: never, for new
	// files, or for all files.
	// +optional
	// +kubebuilder:validation:Enum=never;newFiles;allFiles
	AllowFingerprinting string `json:"allowFingerprinting,omitempty"`

	// skipFreeSpaceCheckWhenImporting skips free space check during import.
	// +optional
	SkipFreeSpaceCheckWhenImporting *bool `json:"skipFreeSpaceCheckWhenImporting,omitempty"`
}

// ReadarrNaming configures author and book naming conventions.
type ReadarrNaming struct {
	// renameBooks enables automatic book file renaming.
	// +optional
	RenameBooks *bool `json:"renameBooks,omitempty"`

	// replaceIllegalCharacters replaces illegal characters in filenames.
	// +optional
	ReplaceIllegalCharacters *bool `json:"replaceIllegalCharacters,omitempty"`

	// standardBookFormat is the naming format for book files.
	// +optional
	// +kubebuilder:validation:MinLength=1
	StandardBookFormat string `json:"standardBookFormat,omitempty"`

	// authorFolderFormat is the naming format for author folders.
	// +optional
	// +kubebuilder:validation:MinLength=1
	AuthorFolderFormat string `json:"authorFolderFormat,omitempty"`

	// colonReplacementFormat defines how colons are replaced in filenames.
	// +optional
	// +kubebuilder:validation:Enum=delete;dash;spaceDash;spaceDashSpace;smart
	ColonReplacementFormat string `json:"colonReplacementFormat,omitempty"`
}

// ReadarrIndexerConfig configures global indexer settings.
type ReadarrIndexerConfig struct {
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

// ReadarrDownloadClientConfig configures global download client behavior.
type ReadarrDownloadClientConfig struct {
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

// ReadarrUI configures UI display settings.
type ReadarrUI struct {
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

// ReadarrMetadataProvider configures Readarr's metadata settings.
type ReadarrMetadataProvider struct {
	// writeBookTags is when Readarr sends metadata to Calibre: newFiles for new
	// downloads only, allFiles when files are first imported (altering existing
	// files), or sync to keep every file in sync.
	// +optional
	// +kubebuilder:validation:Enum=newFiles;allFiles;sync
	WriteBookTags string `json:"writeBookTags,omitempty"`

	// updateCovers sets book covers in Calibre to match Readarr's.
	// +optional
	UpdateCovers *bool `json:"updateCovers,omitempty"`

	// embedMetadata has Calibre write metadata into the book files themselves.
	// +optional
	EmbedMetadata *bool `json:"embedMetadata,omitempty"`

	// writeAudioTags is when Readarr tags audiobook files with metadata: no,
	// newFiles for new downloads only, allFiles when files are first imported
	// (altering existing files), or sync to keep every file in sync.
	// +optional
	// +kubebuilder:validation:Enum=no;newFiles;allFiles;sync
	WriteAudioTags string `json:"writeAudioTags,omitempty"`

	// scrubAudioTags removes existing tags from audiobook files, leaving only
	// those Readarr adds.
	// +optional
	ScrubAudioTags *bool `json:"scrubAudioTags,omitempty"`
}

// ReadarrDevelopment configures the settings on Readarr's hidden development
// page.
type ReadarrDevelopment struct {
	// metadataSource is the URL of a metadata server Readarr uses in place of
	// its own, such as a replacement for the retired official one.
	// +required
	// +kubebuilder:validation:Pattern=`^https?://`
	// +kubebuilder:validation:MinLength=1
	MetadataSource string `json:"metadataSource,omitempty"`
}

// ReadarrStatus defines the observed state of Readarr.
// +kubebuilder:validation:MinProperties=1
type ReadarrStatus struct {
	commonv1alpha1.ConfigStatus `json:",inline"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:categories=arrchitect
// +kubebuilder:printcolumn:name="Ready",type="string",JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Reason",type="string",JSONPath=`.status.conditions[?(@.type=="Ready")].reason`
// +kubebuilder:printcolumn:name="Last Sync",type="date",JSONPath=`.status.lastSyncTime`
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=`.metadata.creationTimestamp`

// Readarr configures a Readarr instance the operator connects to.
type Readarr struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is the standard object metadata.
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec is the desired state of the Readarr.
	// +required
	Spec ReadarrSpec `json:"spec,omitzero"`

	// status is the observed state of the Readarr.
	// +optional
	Status ReadarrStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// ReadarrList contains a list of Readarr.
type ReadarrList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []Readarr `json:"items"`
}

func (c *Readarr) GetConfigStatus() *commonv1alpha1.ConfigStatus       { return &c.Status.ConfigStatus }
func (c *Readarr) GetReconcileConfig() *commonv1alpha1.ReconcileConfig { return c.Spec.Reconcile }
