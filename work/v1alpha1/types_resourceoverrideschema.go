// Copyright Contributors to the Open Cluster Management project

package v1alpha1

import (
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// +genclient
// +genclient:nonNamespaced
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
// +kubebuilder:object:root=true
// +kubebuilder:resource:path=resourceoverrideschemas,scope=Cluster
// +kubebuilder:storageversion
// +kubebuilder:subresource:status

// ResourceOverrideSchema supplies the resource mapping and list-merge metadata for a resource
// type, so that ManifestOverridePolicy can select the type and strategic merge patches can merge
// its lists instead of replacing them. It is used when the hub does not serve the type, or to
// overlay merge markers on a hub CRD schema. It affects override rendering only: it does not
// modify any CRD or API server validation.
type ResourceOverrideSchema struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// spec names a resource type and describes how its lists merge.
	// +kubebuilder:validation:Required
	// +required
	Spec ResourceOverrideSchemaSpec `json:"spec"`

	// status is the observed state of the schema registration.
	// +optional
	Status ResourceOverrideSchemaStatus `json:"status,omitempty"`
}

// ResourceOverrideSchemaSpec names a resource type and describes how its lists merge.
// The tuple (target.group, target.resource, version) identifies a registration. Two
// registrations with the same tuple conflict, whatever they are named.
type ResourceOverrideSchemaSpec struct {
	// target is the resource type this schema describes, using the same group and resource
	// identity as ManifestOverridePolicy resourceSelectors.
	// +kubebuilder:validation:Required
	// +required
	Target ResourceTypeIdentifier `json:"target"`

	// kind is the manifest kind served for target. With version, it gives the hub the
	// kind-to-resource mapping for a type that is installed only on managed clusters.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	// +required
	Kind string `json:"kind"`

	// version is the served version this schema describes.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	// +required
	Version string `json:"version"`

	// openAPIV3Schema describes strategic merge for a custom resource, using the structural
	// markers x-kubernetes-list-type and x-kubernetes-list-map-keys. It overlays the hub CRD
	// schema when the hub has one, and is the full schema otherwise. A registration used only
	// to map a type can supply {type: object}.
	// +kubebuilder:validation:Required
	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:Type=object
	// +required
	OpenAPIV3Schema apiextensionsv1.JSON `json:"openAPIV3Schema"`
}

// ResourceTypeIdentifier names a resource type by group and resource.
type ResourceTypeIdentifier struct {
	// group is the API group of the resource. Empty means the core group.
	// +optional
	Group string `json:"group,omitempty"`

	// resource is the plural resource name, for example "services".
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	// +required
	Resource string `json:"resource"`
}

// ResourceOverrideSchemaStatus is the observed state of a ResourceOverrideSchema.
type ResourceOverrideSchemaStatus struct {
	// observedGeneration is the generation of the schema that conditions describe.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// conditions describe the state of the schema. The known type is Conflicting.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

const (
	// ResourceOverrideSchemaConditionConflicting is True when this registration's mapping
	// conflicts with a hub mapping or with another registration. The message identifies the
	// conflict.
	ResourceOverrideSchemaConditionConflicting string = "Conflicting"
)

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
// +kubebuilder:object:root=true

// ResourceOverrideSchemaList is a list of ResourceOverrideSchema.
type ResourceOverrideSchemaList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`

	Items []ResourceOverrideSchema `json:"items"`
}
