package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"

	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
)

// MaintainerrSpec defines the desired state of Maintainerr.
type MaintainerrSpec struct {
	// connection defines how to connect to the Maintainerr instance.
	// +required
	Connection MaintainerrConnection `json:"connection,omitzero"`

	// reconcile configures reconciliation behavior (e.g., sync interval).
	// +optional
	Reconcile *commonv1alpha1.ReconcileConfig `json:"reconcile,omitempty"`

	// mediaServer connects Maintainerr to Plex or Jellyfin. The operator sets the
	// media server on a fresh Maintainerr only: switching an existing one deletes
	// every collection, so a different server already in use is reported as an
	// error instead.
	// +optional
	MediaServer *MaintainerrMediaServer `json:"mediaServer,omitempty"`

	// sonarr lists the Sonarr servers rule groups can act through.
	// +optional
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:XValidation:rule="self.all(s, !has(s.appRef) || s.appRef.kind == 'Sonarr')",message="a sonarr server refers to a Sonarr"
	Sonarr []MaintainerrArrServer `json:"sonarr,omitempty"`

	// radarr lists the Radarr servers rule groups can act through.
	// +optional
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:XValidation:rule="self.all(s, !has(s.appRef) || s.appRef.kind == 'Radarr')",message="a radarr server refers to a Radarr"
	Radarr []MaintainerrArrServer `json:"radarr,omitempty"`

	// seerr connects Maintainerr to Seerr (or Overseerr or Jellyseerr), which
	// rules can read and which Maintainerr clears requests in.
	// +optional
	Seerr MaintainerrSeerrConnection `json:"seerr,omitzero"`

	// tautulli connects Maintainerr to Tautulli. Rules can read it only when
	// Plex is the media server.
	// +optional
	Tautulli MaintainerrServiceConnection `json:"tautulli,omitzero"`

	// jobs sets when Maintainerr runs its rules and acts on its collections.
	// +optional
	Jobs *MaintainerrJobs `json:"jobs,omitempty"`

	// ruleGroups are the rules that put media into a collection and the action
	// Maintainerr takes on it. Each group is matched by name.
	// +optional
	// +listType=map
	// +listMapKey=name
	RuleGroups []MaintainerrRuleGroup `json:"ruleGroups,omitempty"`

	// notifications defines where Maintainerr sends notifications, matched by
	// name. A notification reports only on the rule groups that name it.
	// +optional
	// +listType=map
	// +listMapKey=name
	Notifications []MaintainerrNotification `json:"notifications,omitempty"`
}

// MaintainerrNotification is one place Maintainerr sends notifications to.
type MaintainerrNotification struct {
	// name identifies the notification.
	// +required
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name,omitempty"`

	// agent is the service notifications go to.
	// +required
	// +kubebuilder:validation:Enum=discord;email;gotify;ntfy;pushbullet;pushover;slack;telegram;webhook;lunasea
	Agent string `json:"agent,omitempty"`

	// enabled turns the notification on. A new one is on unless this says otherwise.
	// +optional
	Enabled *bool `json:"enabled,omitempty"`

	// types are the events that send a notification. ruleRunFinished needs
	// Maintainerr 3.36.0 or later.
	// +optional
	// +kubebuilder:validation:items:Enum=mediaAddedToCollection;mediaRemovedFromCollection;mediaAboutToBeHandled;mediaHandled;ruleHandlingFailed;collectionHandlingFailed;overlayApplied;overlayReverted;updateAvailable;ruleRunFinished
	// +listType=set
	Types []string `json:"types,omitempty"`

	// aboutScale is how many days before media is handled mediaAboutToBeHandled
	// is sent.
	// +optional
	// +kubebuilder:validation:Minimum=1
	AboutScale int32 `json:"aboutScale,omitempty"`

	// options are the agent's settings, such as botUsername or jsonPayload,
	// each a value or read from a Secret, such as webhookUrl or authPass.
	// Values keep their type.
	// +optional
	// +listType=map
	// +listMapKey=name
	Options []commonv1alpha1.ConfigField `json:"options,omitempty"`
}

// MaintainerrConnection defines how the operator reaches Maintainerr. Maintainerr
// has no API authentication; restrict access to it at the network level.
type MaintainerrConnection struct {
	// url is the base URL of Maintainerr, including any BASE_PATH
	// (e.g., http://maintainerr.media.svc.cluster.local:6246).
	// +required
	// +kubebuilder:validation:Pattern=`^https?://`
	// +kubebuilder:validation:MinLength=1
	URL string `json:"url,omitempty"`

	// tls configures TLS settings for the connection.
	// Only needed when Maintainerr uses HTTPS with self-signed or private CA certificates.
	// +optional
	TLS *commonv1alpha1.TLSConfig `json:"tls,omitempty"`
}

// MaintainerrMediaServer selects the media server Maintainerr manages.
// +kubebuilder:validation:XValidation:rule="has(self.plex) != has(self.jellyfin)",message="set exactly one of plex or jellyfin"
type MaintainerrMediaServer struct {
	// plex connects Maintainerr to a Plex server.
	// +optional
	Plex MaintainerrPlex `json:"plex,omitzero"`

	// jellyfin connects Maintainerr to a Jellyfin server. Maintainerr tests the
	// connection before saving it, so Jellyfin must be reachable from Maintainerr.
	// +optional
	Jellyfin MaintainerrJellyfin `json:"jellyfin,omitzero"`
}

// MaintainerrPlex connects Maintainerr to a Plex server. The operator turns on
// Maintainerr's manual mode, so Maintainerr does not replace these values with
// another address it discovers through plex.tv.
// +kubebuilder:validation:MinProperties=1
// +kubebuilder:validation:XValidation:rule="has(self.appRef) ? !has(self.host) && !has(self.port) && !has(self.ssl) && !has(self.tokenSecretRef) : has(self.host) && has(self.tokenSecretRef)",message="set appRef, or host and tokenSecretRef, not both"
type MaintainerrPlex struct {
	// appRef names the Plex resource whose connection URL and token are used in
	// place of host, port, ssl and tokenSecretRef.
	// +optional
	// +kubebuilder:validation:XValidation:rule="self.kind == 'Plex'",message="plex refers to a Plex"
	AppRef *commonv1alpha1.AppRef `json:"appRef,omitempty"`

	// host is the Plex host as Maintainerr reaches it, without a scheme
	// (e.g., plex.media.svc.cluster.local).
	// +optional
	// +kubebuilder:validation:MinLength=1
	Host string `json:"host,omitempty"`

	// port is the Plex port. Defaults to 32400.
	// +optional
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=65535
	Port int32 `json:"port,omitempty"`

	// ssl connects to Plex over HTTPS.
	// +optional
	SSL *bool `json:"ssl,omitempty"`

	// tokenSecretRef references a Secret containing a Plex token for an account
	// with access to the server.
	// +optional
	TokenSecretRef *commonv1alpha1.SecretKeyRef `json:"tokenSecretRef,omitempty"`
}

// MaintainerrJellyfin connects Maintainerr to a Jellyfin server.
// +kubebuilder:validation:MinProperties=1
// +kubebuilder:validation:XValidation:rule="has(self.appRef) ? !has(self.url) && !has(self.apiKeySecretRef) : has(self.url) && has(self.apiKeySecretRef)",message="set appRef, or url and apiKeySecretRef, not both"
type MaintainerrJellyfin struct {
	// appRef names the Jellyfin resource whose connection URL and API key are
	// used in place of url and apiKeySecretRef. That resource must set its
	// connection's apiKeySecretRef.
	// +optional
	// +kubebuilder:validation:XValidation:rule="self.kind == 'Jellyfin'",message="jellyfin refers to a Jellyfin"
	AppRef *commonv1alpha1.AppRef `json:"appRef,omitempty"`

	// url is the Jellyfin URL as Maintainerr reaches it (e.g., http://jellyfin.media.svc.cluster.local:8096).
	// +optional
	// +kubebuilder:validation:Pattern=`^https?://`
	// +kubebuilder:validation:MinLength=1
	URL string `json:"url,omitempty"`

	// apiKeySecretRef references a Secret containing a Jellyfin API key.
	// +optional
	APIKeySecretRef *commonv1alpha1.SecretKeyRef `json:"apiKeySecretRef,omitempty"`

	// userId is the Jellyfin administrator Maintainerr acts as. Maintainerr
	// picks the first administrator when it is unset.
	// +optional
	// +kubebuilder:validation:MinLength=1
	UserID string `json:"userId,omitempty"`
}

// MaintainerrArrServer is a Sonarr or Radarr server in Maintainerr.
// +kubebuilder:validation:XValidation:rule="has(self.appRef) ? !has(self.url) && !has(self.apiKeySecretRef) : has(self.url) && has(self.apiKeySecretRef)",message="set appRef, or url and apiKeySecretRef, not both"
type MaintainerrArrServer struct {
	// name identifies the server here and in ruleGroups[].sonarrServerName and
	// ruleGroups[].radarrServerName. It is the server name Maintainerr shows.
	// +required
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name,omitempty"`

	// appRef names the server's resource, a Sonarr in sonarr or a Radarr in
	// radarr, whose connection is used in place of url and apiKeySecretRef.
	// +optional
	AppRef *commonv1alpha1.AppRef `json:"appRef,omitempty"`

	// url is the server URL as Maintainerr reaches it (e.g., http://radarr.media.svc.cluster.local:7878).
	// +optional
	// +kubebuilder:validation:Pattern=`^https?://`
	// +kubebuilder:validation:MinLength=1
	URL string `json:"url,omitempty"`

	// apiKeySecretRef references a Secret containing the server's API key.
	// +optional
	APIKeySecretRef *commonv1alpha1.SecretKeyRef `json:"apiKeySecretRef,omitempty"`

	// tagExclusions excludes media carrying exclusionTag in this server from
	// every rule group.
	// +optional
	TagExclusions *bool `json:"tagExclusions,omitempty"`

	// exclusionTag is the tag tagExclusions looks for. Maintainerr uses "dnd"
	// when it is unset.
	// +optional
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:Pattern=`^[a-zA-Z0-9-]+$`
	ExclusionTag string `json:"exclusionTag,omitempty"`

	// untagOnUnexclude removes exclusionTag from media when it is no longer
	// excluded in Maintainerr.
	// +optional
	UntagOnUnexclude *bool `json:"untagOnUnexclude,omitempty"`
}

// MaintainerrSeerrConnection connects Maintainerr to Seerr.
// +kubebuilder:validation:MinProperties=1
// +kubebuilder:validation:XValidation:rule="has(self.appRef) ? !has(self.url) && !has(self.apiKeySecretRef) : has(self.url) && has(self.apiKeySecretRef)",message="set appRef, or url and apiKeySecretRef, not both"
type MaintainerrSeerrConnection struct {
	// appRef names the Seerr resource whose connection URL and API key are used
	// in place of url and apiKeySecretRef. That resource must set its
	// connection's apiKeySecretRef.
	// +optional
	// +kubebuilder:validation:XValidation:rule="self.kind == 'Seerr'",message="seerr refers to a Seerr"
	AppRef *commonv1alpha1.AppRef `json:"appRef,omitempty"`

	// url is Seerr's URL as Maintainerr reaches it.
	// +optional
	// +kubebuilder:validation:Pattern=`^https?://`
	// +kubebuilder:validation:MinLength=1
	URL string `json:"url,omitempty"`

	// apiKeySecretRef references a Secret containing Seerr's API key.
	// +optional
	APIKeySecretRef *commonv1alpha1.SecretKeyRef `json:"apiKeySecretRef,omitempty"`
}

// MaintainerrServiceConnection connects Maintainerr to a service by URL and API key.
type MaintainerrServiceConnection struct {
	// url is the service URL as Maintainerr reaches it.
	// +required
	// +kubebuilder:validation:Pattern=`^https?://`
	// +kubebuilder:validation:MinLength=1
	URL string `json:"url,omitempty"`

	// apiKeySecretRef references a Secret containing the service's API key.
	// +required
	APIKeySecretRef commonv1alpha1.SecretKeyRef `json:"apiKeySecretRef,omitempty"`
}

// MaintainerrJobs sets Maintainerr's job schedules as cron expressions.
type MaintainerrJobs struct {
	// rules is when Maintainerr evaluates rule groups (e.g., "0 0-23/8 * * *").
	// +optional
	// +kubebuilder:validation:MinLength=1
	Rules string `json:"rules,omitempty"`

	// collections is when Maintainerr acts on media whose time in a collection
	// has run out (e.g., "0 0-23/12 * * *").
	// +optional
	// +kubebuilder:validation:MinLength=1
	Collections string `json:"collections,omitempty"`
}

// MaintainerrRuleGroup is a set of rules, the collection the matching media goes
// into and what Maintainerr does with it.
// +kubebuilder:validation:XValidation:rule="has(self.radarrServerName) || has(self.sonarrServerName) || self.arrAction in ['delete', 'doNothing']",message="without radarrServerName or sonarrServerName, arrAction must be delete or doNothing"
// +kubebuilder:validation:XValidation:rule="!has(self.dataType) || self.dataType != 'movie' || has(self.radarrServerName) || !has(self.sonarrServerName)",message="movies need radarrServerName, since Sonarr can't act on them"
// +kubebuilder:validation:XValidation:rule="!has(self.dataType) || self.dataType == 'movie' || has(self.sonarrServerName) || !has(self.radarrServerName)",message="shows, seasons and episodes need sonarrServerName, since Radarr can't act on them"
// +kubebuilder:validation:XValidation:rule="!has(self.dataType) || self.dataType != 'movie' || !has(self.radarrServerName) || self.arrAction in ['delete', 'unmonitorDeleteAll', 'unmonitor', 'doNothing', 'changeQualityProfile']",message="through Radarr, movies take arrAction delete, unmonitorDeleteAll, unmonitor, doNothing or changeQualityProfile"
// +kubebuilder:validation:XValidation:rule="!has(self.dataType) || self.dataType != 'show' || !has(self.sonarrServerName) || self.arrAction in ['delete', 'unmonitorDeleteAll', 'unmonitorDeleteExisting', 'unmonitor', 'doNothing', 'changeQualityProfile']",message="through Sonarr, shows take arrAction delete, unmonitorDeleteAll, unmonitorDeleteExisting, unmonitor, doNothing or changeQualityProfile"
// +kubebuilder:validation:XValidation:rule="!has(self.dataType) || self.dataType != 'season' || !has(self.sonarrServerName) || self.arrAction in ['delete', 'deleteShowIfEmpty', 'unmonitorDeleteExisting', 'unmonitor', 'unmonitorShowIfEmpty', 'doNothing']",message="through Sonarr, seasons take arrAction delete, deleteShowIfEmpty, unmonitorDeleteExisting, unmonitor, unmonitorShowIfEmpty or doNothing"
// +kubebuilder:validation:XValidation:rule="!has(self.dataType) || self.dataType != 'episode' || !has(self.sonarrServerName) || self.arrAction in ['delete', 'unmonitor', 'doNothing']",message="through Sonarr, episodes take arrAction delete, unmonitor or doNothing"
// +kubebuilder:validation:XValidation:rule="has(self.qualityProfileName) == (self.arrAction == 'changeQualityProfile')",message="set qualityProfileName with arrAction changeQualityProfile, and only then"
// +kubebuilder:validation:XValidation:rule="!has(self.cleanupLeftoverFolders) || !self.cleanupLeftoverFolders || (has(self.dataType) ? (self.arrAction == 'unmonitorDeleteAll' && self.dataType in ['movie', 'show']) || (self.arrAction == 'unmonitorDeleteExisting' && self.dataType in ['show', 'season']) || (self.arrAction in ['delete', 'deleteShowIfEmpty'] && self.dataType == 'season') : self.arrAction in ['unmonitorDeleteAll', 'unmonitorDeleteExisting'])",message="Maintainerr cleans up leftover folders only for unmonitorDeleteAll on movies and shows, unmonitorDeleteExisting on shows and seasons, and delete or deleteShowIfEmpty on seasons"
// +kubebuilder:validation:XValidation:rule="!has(self.forceSeerr) || !self.forceSeerr || !has(self.dataType) || self.dataType != 'episode'",message="Maintainerr doesn't support forceSeerr for episodes"
type MaintainerrRuleGroup struct {
	// name identifies the rule group and names its collection.
	// +required
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name,omitempty"`

	// description is shown on the collection. An empty string means none.
	// +optional
	Description *string `json:"description,omitempty"`

	// libraryName is the title of the media server library the rules run
	// against.
	// +required
	// +kubebuilder:validation:MinLength=1
	LibraryName string `json:"libraryName,omitempty"`

	// dataType is what a show library's rules match: whole shows, seasons or
	// episodes. Movie libraries always match movies. Changing it empties the
	// collection.
	// +optional
	// +kubebuilder:validation:Enum=movie;show;season;episode
	DataType string `json:"dataType,omitempty"`

	// active runs the rule group. Inactive groups keep their collection but are
	// not evaluated or acted on. A new group is active unless this is false.
	// +optional
	Active *bool `json:"active,omitempty"`

	// arrAction is what Maintainerr does with media once actionAfterDays have
	// passed. It runs through radarrServerName for movies and sonarrServerName for shows,
	// seasons and episodes. Without either, the media server acts and only delete
	// and doNothing apply. Through Radarr, movies take delete,
	// unmonitorDeleteAll, unmonitor, doNothing or changeQualityProfile. Through
	// Sonarr, shows take the same and unmonitorDeleteExisting; seasons take
	// delete, deleteShowIfEmpty, unmonitorDeleteExisting, unmonitor,
	// unmonitorShowIfEmpty or doNothing; episodes take delete, unmonitor or
	// doNothing. changeQualityProfile needs qualityProfileName.
	// +required
	// +kubebuilder:validation:Enum=delete;unmonitorDeleteAll;unmonitorDeleteExisting;unmonitor;doNothing;deleteShowIfEmpty;unmonitorShowIfEmpty;changeQualityProfile
	ArrAction string `json:"arrAction,omitempty"`

	// actionAfterDays is how long media stays in the collection before arrAction
	// runs. A new group without it fills its collection but never acts. Removing
	// it later leaves Maintainerr's value in place: Maintainerr cannot clear it.
	// +optional
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=36500
	ActionAfterDays *int32 `json:"actionAfterDays,omitempty"`

	// radarrServerName names the spec.radarr server to act through. Required when a
	// rule reads Radarr.
	// +optional
	// +kubebuilder:validation:MinLength=1
	RadarrServerName string `json:"radarrServerName,omitempty"`

	// sonarrServerName names the spec.sonarr server to act through. Required when a
	// rule reads Sonarr.
	// +optional
	// +kubebuilder:validation:MinLength=1
	SonarrServerName string `json:"sonarrServerName,omitempty"`

	// qualityProfileName is the name of the Sonarr or Radarr quality profile
	// that
	// changeQualityProfile switches media to.
	// +optional
	// +kubebuilder:validation:MinLength=1
	QualityProfileName string `json:"qualityProfileName,omitempty"`

	// listExclusions adds deleted media to the Sonarr or Radarr import list
	// exclusions, so lists do not add it again.
	// +optional
	ListExclusions *bool `json:"listExclusions,omitempty"`

	// cleanupLeftoverFolders deletes folders a deleting action leaves behind.
	// Maintainerr supports it for unmonitorDeleteAll on movies and shows,
	// unmonitorDeleteExisting on shows and seasons, and delete or
	// deleteShowIfEmpty on seasons.
	// +optional
	CleanupLeftoverFolders *bool `json:"cleanupLeftoverFolders,omitempty"`

	// forceSeerr removes the media's requests from Seerr when it is acted on,
	// even if Seerr is not otherwise involved. Not supported for episodes.
	// +optional
	ForceSeerr *bool `json:"forceSeerr,omitempty"`

	// tagInArr tags collection members in Sonarr or Radarr.
	// +optional
	TagInArr *bool `json:"tagInArr,omitempty"`

	// keepInMaintainerrOnly keeps the collection in Maintainerr without creating
	// it on the media server.
	// +optional
	KeepInMaintainerrOnly *bool `json:"keepInMaintainerrOnly,omitempty"`

	// visibleOnHome shows the collection on the media server's home screen.
	// +optional
	VisibleOnHome *bool `json:"visibleOnHome,omitempty"`

	// visibleOnRecommended shows the collection in the library's recommendations.
	// +optional
	VisibleOnRecommended *bool `json:"visibleOnRecommended,omitempty"`

	// schedule is a cron expression for this group's rule runs. An empty string
	// runs the group on spec.jobs.rules, as a new group does.
	// +optional
	Schedule *string `json:"schedule,omitempty"`

	// notificationNames names the spec.notifications, or notifications made
	// in Maintainerr, that report on this group. Unset, the group keeps the
	// ones it has.
	// +optional
	// +listType=set
	NotificationNames []string `json:"notificationNames,omitempty"`

	// sections are evaluated in order. Rules within a section combine with each
	// other first; each section then combines with the result of the ones before
	// it.
	// +required
	// +kubebuilder:validation:MinItems=1
	// +listType=atomic
	Sections []MaintainerrRuleSection `json:"sections,omitempty"`
}

// MaintainerrRuleSection is a group of rules evaluated together.
type MaintainerrRuleSection struct {
	// operator combines this section with the sections before it. Required on
	// every section but the first, and not allowed on the first.
	// +optional
	// +kubebuilder:validation:Enum=AND;OR
	Operator string `json:"operator,omitempty"`

	// rules are combined in order, each with the result of the ones before it.
	// +required
	// +kubebuilder:validation:MinItems=1
	// +listType=atomic
	Rules []MaintainerrRule `json:"rules,omitempty"`
}

// MaintainerrRule compares a property of the media with a value or with another
// property. It uses the names Maintainerr's rule YAML export uses.
// +kubebuilder:validation:AtMostOneOf=lastValue;customValue
type MaintainerrRule struct {
	// operator combines this rule with the rules before it in the section.
	// Required on every rule but a section's first, and not allowed on the first.
	// +optional
	// +kubebuilder:validation:Enum=AND;OR
	Operator string `json:"operator,omitempty"`

	// firstValue is the property compared, as Application.property (e.g.,
	// Plex.addDate, Jellyfin.viewCount, Radarr.fileSize). Plex and Jellyfin
	// properties must belong to the configured media server. A name Maintainerr
	// lists twice resolves to the one not marked deprecated.
	// +required
	// +kubebuilder:validation:Pattern=`^[A-Za-z]+\.[A-Za-z0-9_]+$`
	// +kubebuilder:validation:MinLength=1
	FirstValue string `json:"firstValue,omitempty"`

	// action is the comparison.
	// +required
	// +kubebuilder:validation:Enum=BIGGER;SMALLER;EQUALS;NOT_EQUALS;CONTAINS;BEFORE;AFTER;IN_LAST;IN_NEXT;NOT_CONTAINS;CONTAINS_PARTIAL;NOT_CONTAINS_PARTIAL;CONTAINS_ALL;NOT_CONTAINS_ALL;COUNT_EQUALS;COUNT_NOT_EQUALS;COUNT_BIGGER;COUNT_SMALLER;EXISTS;NOT_EXISTS
	Action string `json:"action,omitempty"`

	// lastValue is a second property to compare against, as Application.property.
	// Set lastValue or customValue, not both.
	// +optional
	// +kubebuilder:validation:Pattern=`^[A-Za-z]+\.[A-Za-z0-9_]+$`
	// +kubebuilder:validation:MinLength=1
	LastValue string `json:"lastValue,omitempty"`

	// customValue is a literal value to compare against.
	// +optional
	CustomValue MaintainerrCustomValue `json:"customValue,omitzero"`

	// arrDiskPath limits disk-space properties to one Sonarr or Radarr root folder.
	// +optional
	// +kubebuilder:validation:MinLength=1
	ArrDiskPath string `json:"arrDiskPath,omitempty"`

	// username is the media server user that per-user properties (viewCountByUser,
	// watchTimeByUser, lastViewedAtByUser) are read for. Required by those
	// properties and not allowed on others.
	// +optional
	// +kubebuilder:validation:MinLength=1
	Username string `json:"username,omitempty"`
}

// MaintainerrCustomValue is a literal rule value.
type MaintainerrCustomValue struct {
	// type is how value is read. custom_days is a number of days, which date
	// properties compare relative to now. date takes an ISO date. boolean takes
	// "true" or "false". text_list takes a JSON array or a single value.
	// +required
	// +kubebuilder:validation:Enum=number;custom_days;date;text;text_list;boolean
	Type string `json:"type,omitempty"`

	// value is the literal. Quote booleans: value: "true".
	// +required
	Value *intstr.IntOrString `json:"value,omitempty"`
}

// MaintainerrStatus defines the observed state of Maintainerr.
// +kubebuilder:validation:MinProperties=1
type MaintainerrStatus struct {
	commonv1alpha1.ConfigStatus `json:",inline"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:categories=arrchitect
// +kubebuilder:printcolumn:name="Ready",type="string",JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Reason",type="string",JSONPath=`.status.conditions[?(@.type=="Ready")].reason`
// +kubebuilder:printcolumn:name="Last Sync",type="date",JSONPath=`.status.lastSyncTime`
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=`.metadata.creationTimestamp`

// Maintainerr configures a Maintainerr instance the operator connects to.
type Maintainerr struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is the standard object metadata.
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec is the desired state of the Maintainerr.
	// +required
	Spec MaintainerrSpec `json:"spec,omitzero"`

	// status is the observed state of the Maintainerr.
	// +optional
	Status MaintainerrStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// MaintainerrList contains a list of Maintainerr.
type MaintainerrList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []Maintainerr `json:"items"`
}

func (c *Maintainerr) GetConfigStatus() *commonv1alpha1.ConfigStatus { return &c.Status.ConfigStatus }
func (c *Maintainerr) GetReconcileConfig() *commonv1alpha1.ReconcileConfig {
	return c.Spec.Reconcile
}
