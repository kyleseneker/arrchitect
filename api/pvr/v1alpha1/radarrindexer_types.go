package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
)

// RadarrIndexerSpec is one indexer in a Radarr instance.
type RadarrIndexerSpec struct {
	// radarrRef names the Radarr this indexer belongs to, in the same namespace.
	// +required
	RadarrRef commonv1alpha1.LocalObjectReference `json:"radarrRef,omitempty"`

	// deletionPolicy controls what deleting this resource does in Radarr:
	// "Delete" removes the indexer, "Orphan" leaves it. One that existed before
	// the operator adopted it is never deleted. The lowercase spellings from
	// before 0.12 are still accepted.
	// +optional
	// +kubebuilder:default=Delete
	// +kubebuilder:validation:Enum=Delete;Orphan;delete;orphan
	DeletionPolicy string `json:"deletionPolicy,omitempty"`

	commonv1alpha1.Indexer `json:",inline"`
}

// RadarrIndexerStatus is the observed state of a RadarrIndexer.
// +kubebuilder:validation:MinProperties=1
type RadarrIndexerStatus struct {
	commonv1alpha1.ConfigStatus `json:",inline"`

	// id is the indexer's ID in Radarr.
	// +optional
	// +kubebuilder:validation:Minimum=1
	ID int32 `json:"id,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:categories=arrchitect
// +kubebuilder:printcolumn:name="Ready",type="string",JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Reason",type="string",JSONPath=`.status.conditions[?(@.type=="Ready")].reason`
// +kubebuilder:printcolumn:name="ID",type="integer",JSONPath=`.status.id`
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=`.metadata.creationTimestamp`

// RadarrIndexer is one indexer in a Radarr instance.
type RadarrIndexer struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is the standard object metadata.
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec is the desired state of the RadarrIndexer.
	// +required
	Spec RadarrIndexerSpec `json:"spec,omitzero"`

	// status is the observed state of the RadarrIndexer.
	// +optional
	Status RadarrIndexerStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// RadarrIndexerList contains a list of RadarrIndexer.
type RadarrIndexerList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []RadarrIndexer `json:"items"`
}

// GetReconcileConfig carries only the deletion policy: the interval and drift
// policy come from the Radarr the indexer belongs to.
func (c *RadarrIndexer) GetConfigStatus() *commonv1alpha1.ConfigStatus { return &c.Status.ConfigStatus }
func (c *RadarrIndexer) GetReconcileConfig() *commonv1alpha1.ReconcileConfig {
	return &commonv1alpha1.ReconcileConfig{DeletionPolicy: c.Spec.DeletionPolicy}
}

// InstanceName names the Radarr the indexer belongs to.
func (c *RadarrIndexer) InstanceName() string { return c.Spec.RadarrRef.Name }

// ItemName is the indexer's name in Radarr.
func (c *RadarrIndexer) ItemName() string { return c.Spec.Name }

// ItemID is the indexer's ID in Radarr as last recorded, or 0.
func (c *RadarrIndexer) ItemID() int32 { return c.Status.ID }

// SetItemID records the indexer's ID in Radarr.
func (c *RadarrIndexer) SetItemID(id int32) { c.Status.ID = id }

// Item is the indexer as Radarr stores it.
func (c *RadarrIndexer) Item() commonv1alpha1.Indexer { return c.Spec.Indexer }
