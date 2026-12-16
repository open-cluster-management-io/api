// Copyright Contributors to the Open Cluster Management project

package v1alpha1

import (
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	work "open-cluster-management.io/api/work/v1"
)

// +genclient
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
// +kubebuilder:object:root=true
// +kubebuilder:resource:path=manifestoverridepolicies,scope=Namespaced
// +kubebuilder:storageversion

// ManifestOverridePolicy defines patches applied to the manifests distributed by the
// ManifestWorkReplicaSets that list it in spec.overridePolicies, for the clusters it selects.
// It applies only to ManifestWorkReplicaSets in the same namespace.
type ManifestOverridePolicy struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// spec selects manifests and clusters, and the patches to apply where both match.
	// +kubebuilder:validation:Required
	// +required
	Spec ManifestOverridePolicySpec `json:"spec"`
}

// ManifestOverridePolicySpec selects manifests and clusters, and the patches to apply where
// both match.
type ManifestOverridePolicySpec struct {
	// resourceSelectors selects the manifests this policy patches. A manifest is selected if it
	// matches any selector. Name and namespace accept "*" to match any value. The namespace is
	// compared as written in the template, so a manifest with no namespace matches an empty
	// namespace or "*".
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=32
	// +listType=atomic
	// +required
	ResourceSelectors []work.ResourceIdentifier `json:"resourceSelectors"`

	// overrides are evaluated in list order. Every override whose clusterSelector matches the
	// cluster contributes its patches, in order.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=32
	// +listType=atomic
	// +required
	Overrides []Override `json:"overrides"`
}

// Override applies a list of patches on the clusters matched by its clusterSelector.
type Override struct {
	// clusterSelector selects clusters by ManagedCluster labels. An omitted selector and an
	// empty selector both match every cluster selected by the ManifestWorkReplicaSet placements.
	// +optional
	ClusterSelector *metav1.LabelSelector `json:"clusterSelector,omitempty"`

	// patches are applied in list order to each selected manifest.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=32
	// +listType=atomic
	// +required
	Patches []Patch `json:"patches"`
}

// Patch is a single patch applied to a selected manifest.
type Patch struct {
	// type is the patch format.
	// +kubebuilder:validation:Required
	// +required
	Type PatchType `json:"type"`

	// patch is the patch body, written as an object or array so it stays readable in the
	// resource. A JSONPatch body is an array of RFC 6902 operations. A JSONMergePatch or
	// StrategicMergePatch body is an object.
	// +kubebuilder:validation:Required
	// +kubebuilder:pruning:PreserveUnknownFields
	// +required
	Patch apiextensionsv1.JSON `json:"patch"`
}

// PatchType is the format of a Patch body.
// +kubebuilder:validation:Enum=JSONPatch;JSONMergePatch;StrategicMergePatch
type PatchType string

const (
	// PatchTypeJSONPatch is an RFC 6902 JSON Patch.
	PatchTypeJSONPatch PatchType = "JSONPatch"

	// PatchTypeJSONMergePatch is an RFC 7396 JSON Merge Patch.
	PatchTypeJSONMergePatch PatchType = "JSONMergePatch"

	// PatchTypeStrategicMergePatch is a Kubernetes strategic merge patch.
	PatchTypeStrategicMergePatch PatchType = "StrategicMergePatch"
)

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
// +kubebuilder:object:root=true

// ManifestOverridePolicyList is a list of ManifestOverridePolicy.
type ManifestOverridePolicyList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`

	Items []ManifestOverridePolicy `json:"items"`
}
