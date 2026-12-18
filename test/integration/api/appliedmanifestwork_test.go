// Copyright Contributors to the Open Cluster Management project
package api

import (
	"context"
	"fmt"

	"k8s.io/apimachinery/pkg/api/errors"

	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/rand"
	workv1 "open-cluster-management.io/api/work/v1"
)

var _ = ginkgo.Describe("AppliedManifestWork v1 API test", func() {
	var appliedManifestWorkName string

	ginkgo.BeforeEach(func() {
		suffix := rand.String(5)
		appliedManifestWorkName = fmt.Sprintf("appliedmanifestwork-%s", suffix)
	})

	ginkgo.AfterEach(func() {
		err := hubWorkClient.WorkV1().AppliedManifestWorks().Delete(context.TODO(), appliedManifestWorkName, metav1.DeleteOptions{})
		if !errors.IsNotFound(err) {
			gomega.Expect(err).ToNot(gomega.HaveOccurred())
		}
	})

	ginkgo.Context("AppliedManifestWork creation and validation", func() {
		ginkgo.It("should create AppliedManifestWork with basic spec", func() {
			appliedWork := &workv1.AppliedManifestWork{
				ObjectMeta: metav1.ObjectMeta{
					Name: appliedManifestWorkName,
				},
				Spec: workv1.AppliedManifestWorkSpec{
					HubHash:          "test-hub-hash",
					AgentID:          "test-agent",
					ManifestWorkName: "test-manifestwork",
				},
			}

			_, err := hubWorkClient.WorkV1().AppliedManifestWorks().Create(context.TODO(), appliedWork, metav1.CreateOptions{})
			gomega.Expect(err).ToNot(gomega.HaveOccurred())
		})

		ginkgo.It("should handle AppliedManifestWork with applied resources", func() {
			appliedWork := &workv1.AppliedManifestWork{
				ObjectMeta: metav1.ObjectMeta{
					Name: appliedManifestWorkName,
				},
				Spec: workv1.AppliedManifestWorkSpec{
					HubHash:          "test-hub-hash",
					AgentID:          "test-agent",
					ManifestWorkName: "test-manifestwork",
				},
			}

			_, err := hubWorkClient.WorkV1().AppliedManifestWorks().Create(context.TODO(), appliedWork, metav1.CreateOptions{})
			gomega.Expect(err).ToNot(gomega.HaveOccurred())
		})
	})

	ginkgo.Context("AppliedManifestWork status validation", func() {
		ginkgo.It("should allow status updates with applied resource status", func() {
			appliedWork := &workv1.AppliedManifestWork{
				ObjectMeta: metav1.ObjectMeta{
					Name: appliedManifestWorkName,
				},
				Spec: workv1.AppliedManifestWorkSpec{
					HubHash:          "test-hub-hash",
					AgentID:          "test-agent",
					ManifestWorkName: "test-manifestwork",
				},
			}

			appliedManifestWork, err := hubWorkClient.WorkV1().AppliedManifestWorks().Create(context.TODO(), appliedWork, metav1.CreateOptions{})
			gomega.Expect(err).ToNot(gomega.HaveOccurred())

			// Update status
			appliedManifestWork.Status = workv1.AppliedManifestWorkStatus{
				AppliedResources: []workv1.AppliedManifestResourceMeta{
					{
						ResourceIdentifier: workv1.ResourceIdentifier{
							Group:     "",
							Resource:  "configmaps",
							Name:      "test-configmap",
							Namespace: "default",
						},
						Version: "v1",
						UID:     "test-uid-123",
					},
				},
			}

			_, err = hubWorkClient.WorkV1().AppliedManifestWorks().UpdateStatus(context.TODO(), appliedManifestWork, metav1.UpdateOptions{})
			gomega.Expect(err).ToNot(gomega.HaveOccurred())
		})

		ginkgo.It("should keep expectedOwner on applied resources", func() {
			appliedWork := &workv1.AppliedManifestWork{
				ObjectMeta: metav1.ObjectMeta{
					Name: appliedManifestWorkName,
				},
				Spec: workv1.AppliedManifestWorkSpec{
					HubHash:          "test-hub-hash",
					AgentID:          "test-agent",
					ManifestWorkName: "test-manifestwork",
				},
			}

			appliedManifestWork, err := hubWorkClient.WorkV1().AppliedManifestWorks().Create(context.TODO(), appliedWork, metav1.CreateOptions{})
			gomega.Expect(err).ToNot(gomega.HaveOccurred())

			owner := &workv1.ExpectedOwner{
				AnnotationKey:  "addon.open-cluster-management.io/hosting-addon",
				Value:          "cluster1/example-addon",
				AdoptionPolicy: workv1.ExpectedOwnerAdoptionPolicyNone,
			}
			appliedManifestWork.Status = workv1.AppliedManifestWorkStatus{
				AppliedResources: []workv1.AppliedManifestResourceMeta{
					{
						ResourceIdentifier: workv1.ResourceIdentifier{
							Group:    "rbac.authorization.k8s.io",
							Resource: "clusterroles",
							Name:     "example-addon",
						},
						Version:       "v1",
						UID:           "clusterrole-uid-123",
						ExpectedOwner: owner,
					},
				},
			}

			updated, err := hubWorkClient.WorkV1().AppliedManifestWorks().UpdateStatus(context.TODO(), appliedManifestWork, metav1.UpdateOptions{})
			gomega.Expect(err).ToNot(gomega.HaveOccurred())
			gomega.Expect(updated.Status.AppliedResources[0].ExpectedOwner).To(gomega.Equal(owner))
		})

		ginkgo.It("should allow AdoptIfUnannotated on applied resources only for namespaces", func() {
			appliedWork := &workv1.AppliedManifestWork{
				ObjectMeta: metav1.ObjectMeta{
					Name: appliedManifestWorkName,
				},
				Spec: workv1.AppliedManifestWorkSpec{
					HubHash:          "test-hub-hash",
					AgentID:          "test-agent",
					ManifestWorkName: "test-manifestwork",
				},
			}

			appliedManifestWork, err := hubWorkClient.WorkV1().AppliedManifestWorks().Create(context.TODO(), appliedWork, metav1.CreateOptions{})
			gomega.Expect(err).ToNot(gomega.HaveOccurred())

			owner := &workv1.ExpectedOwner{
				AnnotationKey:  "addon.open-cluster-management.io/hosting-addon",
				Value:          "cluster1/example-addon",
				AdoptionPolicy: workv1.ExpectedOwnerAdoptionPolicyAdoptIfUnannotated,
			}
			appliedManifestWork.Status = workv1.AppliedManifestWorkStatus{
				AppliedResources: []workv1.AppliedManifestResourceMeta{
					{
						ResourceIdentifier: workv1.ResourceIdentifier{
							Group:    "rbac.authorization.k8s.io",
							Resource: "clusterroles",
							Name:     "example-addon",
						},
						Version:       "v1",
						UID:           "clusterrole-uid-123",
						ExpectedOwner: owner,
					},
				},
			}

			_, err = hubWorkClient.WorkV1().AppliedManifestWorks().UpdateStatus(context.TODO(), appliedManifestWork, metav1.UpdateOptions{})
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("adoptionPolicy AdoptIfUnannotated is only allowed for namespaces"))

			appliedManifestWork.Status.AppliedResources[0].ResourceIdentifier = workv1.ResourceIdentifier{
				Resource: "namespaces",
				Name:     "example-ns",
			}
			_, err = hubWorkClient.WorkV1().AppliedManifestWorks().UpdateStatus(context.TODO(), appliedManifestWork, metav1.UpdateOptions{})
			gomega.Expect(err).ToNot(gomega.HaveOccurred())
		})

		ginkgo.It("should handle complex status with multiple resources", func() {
			appliedWork := &workv1.AppliedManifestWork{
				ObjectMeta: metav1.ObjectMeta{
					Name: appliedManifestWorkName,
				},
				Spec: workv1.AppliedManifestWorkSpec{
					HubHash:          "test-hub-hash",
					AgentID:          "test-agent",
					ManifestWorkName: "test-manifestwork",
				},
			}

			appliedManifestWork, err := hubWorkClient.WorkV1().AppliedManifestWorks().Create(context.TODO(), appliedWork, metav1.CreateOptions{})
			gomega.Expect(err).ToNot(gomega.HaveOccurred())

			// Update with complex status
			appliedManifestWork.Status = workv1.AppliedManifestWorkStatus{
				AppliedResources: []workv1.AppliedManifestResourceMeta{
					{
						ResourceIdentifier: workv1.ResourceIdentifier{
							Group:     "",
							Resource:  "configmaps",
							Name:      "test-configmap",
							Namespace: "default",
						},
						Version: "v1",
						UID:     "configmap-uid-123",
					},
					{
						ResourceIdentifier: workv1.ResourceIdentifier{
							Group:     "apps",
							Resource:  "deployments",
							Name:      "test-deployment",
							Namespace: "default",
						},
						Version: "v1",
						UID:     "deployment-uid-456",
					},
				},
			}

			updatedWork, err := hubWorkClient.WorkV1().AppliedManifestWorks().UpdateStatus(context.TODO(), appliedManifestWork, metav1.UpdateOptions{})
			gomega.Expect(err).ToNot(gomega.HaveOccurred())
			gomega.Expect(len(updatedWork.Status.AppliedResources)).Should(gomega.Equal(2))
		})
	})

	ginkgo.Context("AppliedManifestWork validation edge cases", func() {
		ginkgo.It("should create with required fields", func() {
			appliedWork := &workv1.AppliedManifestWork{
				ObjectMeta: metav1.ObjectMeta{
					Name: appliedManifestWorkName,
				},
				Spec: workv1.AppliedManifestWorkSpec{
					HubHash:          "test-hub-hash",
					AgentID:          "test-agent",
					ManifestWorkName: "test-manifestwork",
				},
			}

			createdAppliedWork, err := hubWorkClient.WorkV1().AppliedManifestWorks().Create(context.TODO(), appliedWork, metav1.CreateOptions{})
			gomega.Expect(err).ToNot(gomega.HaveOccurred())
			gomega.Expect(createdAppliedWork.Spec.HubHash).Should(gomega.Equal("test-hub-hash"))
			gomega.Expect(createdAppliedWork.Spec.AgentID).Should(gomega.Equal("test-agent"))
		})

		ginkgo.It("should handle empty applied resources list", func() {
			appliedWork := &workv1.AppliedManifestWork{
				ObjectMeta: metav1.ObjectMeta{
					Name: appliedManifestWorkName,
				},
				Spec: workv1.AppliedManifestWorkSpec{
					HubHash:          "test-hub-hash",
					AgentID:          "test-agent",
					ManifestWorkName: "test-manifestwork",
				},
			}

			appliedManifestWork, err := hubWorkClient.WorkV1().AppliedManifestWorks().Create(context.TODO(), appliedWork, metav1.CreateOptions{})
			gomega.Expect(err).ToNot(gomega.HaveOccurred())
			gomega.Expect(appliedManifestWork.Spec.HubHash).Should(gomega.Equal("test-hub-hash"))
		})
	})

	ginkgo.Context("AppliedManifestWork expectedOwner validation", func() {
		owner := func(policy workv1.ExpectedOwnerAdoptionPolicy) *workv1.ExpectedOwner {
			return &workv1.ExpectedOwner{
				AnnotationKey:  "addon.open-cluster-management.io/hosting-addon",
				Value:          "cluster1/example-addon",
				AdoptionPolicy: policy,
			}
		}
		updateStatus := func(resources ...workv1.AppliedManifestResourceMeta) error {
			created, err := hubWorkClient.WorkV1().AppliedManifestWorks().Create(context.TODO(), &workv1.AppliedManifestWork{
				ObjectMeta: metav1.ObjectMeta{Name: appliedManifestWorkName + "-" + rand.String(3)},
				Spec: workv1.AppliedManifestWorkSpec{
					HubHash: "test-hub-hash", AgentID: "test-agent", ManifestWorkName: "test-manifestwork",
				},
			}, metav1.CreateOptions{})
			gomega.Expect(err).ToNot(gomega.HaveOccurred())
			created.Status.AppliedResources = resources
			_, err = hubWorkClient.WorkV1().AppliedManifestWorks().UpdateStatus(context.TODO(), created, metav1.UpdateOptions{})
			return err
		}
		namespaceID := workv1.ResourceIdentifier{Resource: "namespaces", Name: "example-ns"}
		roleID := workv1.ResourceIdentifier{Group: "rbac.authorization.k8s.io", Resource: "clusterroles", Name: "example-addon"}

		ginkgo.It("should keep accepting applied resources without expectedOwner and uid", func() {
			gomega.Expect(updateStatus(workv1.AppliedManifestResourceMeta{ResourceIdentifier: roleID, Version: "v1"})).To(gomega.Succeed())
		})

		// uid is omitempty, so an empty uid is sent as an omitted one.
		ginkgo.It("should require a uid with expectedOwner", func() {
			err := updateStatus(workv1.AppliedManifestResourceMeta{
				ResourceIdentifier: roleID, Version: "v1",
				ExpectedOwner: owner(workv1.ExpectedOwnerAdoptionPolicyNone),
			})
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("expectedOwner requires a uid"))
		})

		ginkgo.It("should reject an empty or \"*\" resource or name with expectedOwner", func() {
			for _, id := range []workv1.ResourceIdentifier{
				{Group: "rbac.authorization.k8s.io", Resource: "clusterroles", Name: "*"},
				{Group: "rbac.authorization.k8s.io", Resource: "*", Name: "example-addon"},
				{Group: "rbac.authorization.k8s.io", Resource: "clusterroles", Name: ""},
			} {
				err := updateStatus(workv1.AppliedManifestResourceMeta{
					ResourceIdentifier: id, Version: "v1", UID: "uid-1",
					ExpectedOwner: owner(workv1.ExpectedOwnerAdoptionPolicyNone),
				})
				gomega.Expect(err).To(gomega.HaveOccurred(), "identifier %+v", id)
				gomega.Expect(err.Error()).To(gomega.ContainSubstring("expectedOwner requires a resource and a name"), "identifier %+v", id)
			}
		})

		ginkgo.It("should limit the annotationKey prefix to 253 characters", func() {
			for _, c := range []struct {
				prefix, name int
				valid        bool
			}{
				{0, 63, true}, {253, 1, true}, {253, 63, true}, {254, 1, false}, {254, 62, false}, {255, 1, false},
			} {
				o := owner(workv1.ExpectedOwnerAdoptionPolicyNone)
				o.AnnotationKey = annotationKeyOfLength(c.prefix, c.name)
				err := updateStatus(workv1.AppliedManifestResourceMeta{
					ResourceIdentifier: roleID, Version: "v1", UID: "uid-1", ExpectedOwner: o,
				})
				if c.valid {
					gomega.Expect(err).ToNot(gomega.HaveOccurred(), "prefix %d, name %d", c.prefix, c.name)
					continue
				}
				gomega.Expect(err).To(gomega.HaveOccurred(), "prefix %d, name %d", c.prefix, c.name)
				gomega.Expect(err.Error()).To(gomega.ContainSubstring("expectedOwner.annotationKey: Invalid value"),
					"prefix %d, name %d", c.prefix, c.name)
			}
		})

		ginkgo.It("should allow AdoptIfUnannotated only for core v1 namespaces without a namespace field", func() {
			adopt := owner(workv1.ExpectedOwnerAdoptionPolicyAdoptIfUnannotated)
			withNamespace := namespaceID
			withNamespace.Namespace = "team1"
			for _, r := range []workv1.AppliedManifestResourceMeta{
				{ResourceIdentifier: namespaceID, Version: "v2", UID: "uid-1", ExpectedOwner: adopt},
				{ResourceIdentifier: withNamespace, Version: "v1", UID: "uid-1", ExpectedOwner: adopt},
			} {
				err := updateStatus(r)
				gomega.Expect(err).To(gomega.HaveOccurred(), "resource %+v", r)
				gomega.Expect(err.Error()).To(gomega.ContainSubstring(
					"adoptionPolicy AdoptIfUnannotated is only allowed for namespaces"), "resource %+v", r)
			}
			gomega.Expect(updateStatus(workv1.AppliedManifestResourceMeta{
				ResourceIdentifier: namespaceID, Version: "v1", UID: "uid-1", ExpectedOwner: adopt,
			})).To(gomega.Succeed())
		})
	})
})
