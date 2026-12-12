// Copyright Contributors to the Open Cluster Management project
package api

import (
	"context"
	"fmt"

	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/rand"
	workv1 "open-cluster-management.io/api/work/v1"
	workv1alpha1 "open-cluster-management.io/api/work/v1alpha1"
)

func newOverridePolicy(name string, patches ...workv1alpha1.Patch) *workv1alpha1.ManifestOverridePolicy {
	return &workv1alpha1.ManifestOverridePolicy{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Spec: workv1alpha1.ManifestOverridePolicySpec{
			ResourceSelectors: []workv1.ResourceIdentifier{
				{Group: "apps", Resource: "deployments", Name: "*", Namespace: "*"},
			},
			Overrides: []workv1alpha1.Override{
				{
					ClusterSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"env": "prod"}},
					Patches:         patches,
				},
			},
		},
	}
}

var _ = ginkgo.Describe("ManifestOverridePolicy API test", func() {
	var policyName string

	ginkgo.BeforeEach(func() {
		policyName = fmt.Sprintf("override-policy-%s", rand.String(5))
	})

	ginkgo.It("keeps a JSON Patch array and a merge patch object as written", func() {
		jsonPatch := `[{"op":"replace","path":"/spec/replicas","value":5}]`
		mergePatch := `{"spec":{"template":{"spec":{"nodeSelector":{"pool":null}}}}}`
		policy := newOverridePolicy(policyName,
			workv1alpha1.Patch{Type: workv1alpha1.PatchTypeJSONPatch, Patch: apiextensionsv1.JSON{Raw: []byte(jsonPatch)}},
			workv1alpha1.Patch{Type: workv1alpha1.PatchTypeJSONMergePatch, Patch: apiextensionsv1.JSON{Raw: []byte(mergePatch)}},
		)
		created, err := hubWorkClient.WorkV1alpha1().ManifestOverridePolicies(testNamespace).
			Create(context.TODO(), policy, metav1.CreateOptions{})
		gomega.Expect(err).ToNot(gomega.HaveOccurred())

		patches := created.Spec.Overrides[0].Patches
		gomega.Expect(patches[0].Patch.Raw).To(gomega.MatchJSON(jsonPatch))
		gomega.Expect(patches[1].Patch.Raw).To(gomega.MatchJSON(mergePatch))
	})

	ginkgo.It("accepts an override without a clusterSelector", func() {
		policy := newOverridePolicy(policyName, workv1alpha1.Patch{
			Type:  workv1alpha1.PatchTypeStrategicMergePatch,
			Patch: apiextensionsv1.JSON{Raw: []byte(`{"spec":{"replicas":3}}`)},
		})
		policy.Spec.Overrides[0].ClusterSelector = nil
		_, err := hubWorkClient.WorkV1alpha1().ManifestOverridePolicies(testNamespace).
			Create(context.TODO(), policy, metav1.CreateOptions{})
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("rejects an unknown patch type", func() {
		policy := newOverridePolicy(policyName, workv1alpha1.Patch{
			Type:  "ApplyPatch",
			Patch: apiextensionsv1.JSON{Raw: []byte(`{}`)},
		})
		_, err := hubWorkClient.WorkV1alpha1().ManifestOverridePolicies(testNamespace).
			Create(context.TODO(), policy, metav1.CreateOptions{})
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("rejects empty resourceSelectors, overrides and patches", func() {
		valid := workv1alpha1.Patch{
			Type:  workv1alpha1.PatchTypeJSONMergePatch,
			Patch: apiextensionsv1.JSON{Raw: []byte(`{}`)},
		}

		noSelectors := newOverridePolicy(policyName, valid)
		noSelectors.Spec.ResourceSelectors = []workv1.ResourceIdentifier{}
		noOverrides := newOverridePolicy(policyName, valid)
		noOverrides.Spec.Overrides = []workv1alpha1.Override{}
		noPatches := newOverridePolicy(policyName)

		for _, policy := range []*workv1alpha1.ManifestOverridePolicy{noSelectors, noOverrides, noPatches} {
			_, err := hubWorkClient.WorkV1alpha1().ManifestOverridePolicies(testNamespace).
				Create(context.TODO(), policy, metav1.CreateOptions{})
			gomega.Expect(err).To(gomega.HaveOccurred())
		}
	})

	ginkgo.It("rejects more than 32 patches in one override", func() {
		patches := make([]workv1alpha1.Patch, 33)
		for i := range patches {
			patches[i] = workv1alpha1.Patch{
				Type:  workv1alpha1.PatchTypeJSONMergePatch,
				Patch: apiextensionsv1.JSON{Raw: []byte(`{}`)},
			}
		}
		_, err := hubWorkClient.WorkV1alpha1().ManifestOverridePolicies(testNamespace).
			Create(context.TODO(), newOverridePolicy(policyName, patches...), metav1.CreateOptions{})
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
})

var _ = ginkgo.Describe("ManifestWorkReplicaSet overridePolicies API test", func() {
	var workSetName string

	ginkgo.BeforeEach(func() {
		workSetName = fmt.Sprintf("manifestworkset-%s", rand.String(5))
	})

	newWorkSet := func(refs []workv1alpha1.LocalOverridePolicyReference) *workv1alpha1.ManifestWorkReplicaSet {
		return &workv1alpha1.ManifestWorkReplicaSet{
			ObjectMeta: metav1.ObjectMeta{Name: workSetName},
			Spec: workv1alpha1.ManifestWorkReplicaSetSpec{
				PlacementRefs:    []workv1alpha1.LocalPlacementReference{{Name: "placement"}},
				OverridePolicies: refs,
			},
		}
	}

	ginkgo.It("keeps the policy references in order", func() {
		refs := []workv1alpha1.LocalOverridePolicyReference{{Name: "prod"}, {Name: "base"}}
		created, err := hubWorkClient.WorkV1alpha1().ManifestWorkReplicaSets(testNamespace).
			Create(context.TODO(), newWorkSet(refs), metav1.CreateOptions{})
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
		gomega.Expect(created.Spec.OverridePolicies).To(gomega.Equal(refs))
	})

	ginkgo.It("rejects a reference with an empty name", func() {
		refs := []workv1alpha1.LocalOverridePolicyReference{{Name: ""}}
		_, err := hubWorkClient.WorkV1alpha1().ManifestWorkReplicaSets(testNamespace).
			Create(context.TODO(), newWorkSet(refs), metav1.CreateOptions{})
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("rejects more than 16 references", func() {
		refs := make([]workv1alpha1.LocalOverridePolicyReference, 17)
		for i := range refs {
			refs[i].Name = fmt.Sprintf("policy-%d", i)
		}
		_, err := hubWorkClient.WorkV1alpha1().ManifestWorkReplicaSets(testNamespace).
			Create(context.TODO(), newWorkSet(refs), metav1.CreateOptions{})
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
})

var _ = ginkgo.Describe("ResourceOverrideSchema API test", func() {
	var schemaName string

	ginkgo.BeforeEach(func() {
		schemaName = fmt.Sprintf("override-schema-%s", rand.String(5))
	})

	ginkgo.AfterEach(func() {
		_ = hubWorkClient.WorkV1alpha1().ResourceOverrideSchemas().
			Delete(context.TODO(), schemaName, metav1.DeleteOptions{})
	})

	newSchema := func() *workv1alpha1.ResourceOverrideSchema {
		return &workv1alpha1.ResourceOverrideSchema{
			ObjectMeta: metav1.ObjectMeta{Name: schemaName},
			Spec: workv1alpha1.ResourceOverrideSchemaSpec{
				Target:  workv1alpha1.ResourceTypeIdentifier{Group: "serving.knative.dev", Resource: "services"},
				Kind:    "Service",
				Version: "v1",
				OpenAPIV3Schema: apiextensionsv1.JSON{Raw: []byte(
					`{"type":"object","properties":{"spec":{"type":"object","properties":{"containers":` +
						`{"type":"array","x-kubernetes-list-type":"map","x-kubernetes-list-map-keys":["name"],` +
						`"items":{"type":"object","properties":{"name":{"type":"string"}}}}}}}}`)},
			},
		}
	}

	ginkgo.It("keeps the schema fragment as written", func() {
		schema := newSchema()
		created, err := hubWorkClient.WorkV1alpha1().ResourceOverrideSchemas().
			Create(context.TODO(), schema, metav1.CreateOptions{})
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
		gomega.Expect(created.Spec.OpenAPIV3Schema.Raw).To(gomega.MatchJSON(schema.Spec.OpenAPIV3Schema.Raw))
	})

	ginkgo.It("rejects a schema without kind, version or target resource", func() {
		noKind := newSchema()
		noKind.Spec.Kind = ""
		noVersion := newSchema()
		noVersion.Spec.Version = ""
		noResource := newSchema()
		noResource.Spec.Target.Resource = ""

		for _, schema := range []*workv1alpha1.ResourceOverrideSchema{noKind, noVersion, noResource} {
			_, err := hubWorkClient.WorkV1alpha1().ResourceOverrideSchemas().
				Create(context.TODO(), schema, metav1.CreateOptions{})
			gomega.Expect(err).To(gomega.HaveOccurred())
		}
	})

	ginkgo.It("rejects a schema fragment that is not an object", func() {
		schema := newSchema()
		schema.Spec.OpenAPIV3Schema = apiextensionsv1.JSON{Raw: []byte(`["not","an","object"]`)}
		_, err := hubWorkClient.WorkV1alpha1().ResourceOverrideSchemas().
			Create(context.TODO(), schema, metav1.CreateOptions{})
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
})
