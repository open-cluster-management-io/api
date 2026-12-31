// Copyright Contributors to the Open Cluster Management project
package api

import (
	"context"
	"fmt"
	"strings"

	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/rand"
	clusterv1 "open-cluster-management.io/api/cluster/v1"
	clusterv1beta1 "open-cluster-management.io/api/cluster/v1beta1"
)

var _ = ginkgo.Describe("Placement API test", func() {
	var placementName string

	ginkgo.BeforeEach(func() {
		suffix := rand.String(5)
		placementName = fmt.Sprintf("placement-%s", suffix)
	})

	ginkgo.AfterEach(func() {
		err := hubClusterClient.ClusterV1beta1().Placements(testNamespace).Delete(context.TODO(), placementName, metav1.DeleteOptions{})
		if err != nil {
			// Ignore not found errors during cleanup
			gomega.Expect(err).ToNot(gomega.HaveOccurred())
		}
	})

	ginkgo.Context("Placement creation and validation", func() {
		ginkgo.It("should create placement with empty spec", func() {
			placement := &clusterv1beta1.Placement{
				ObjectMeta: metav1.ObjectMeta{
					Name:      placementName,
					Namespace: testNamespace,
				},
				Spec: clusterv1beta1.PlacementSpec{},
			}

			createdPlacement, err := hubClusterClient.ClusterV1beta1().Placements(testNamespace).Create(context.TODO(), placement, metav1.CreateOptions{})
			gomega.Expect(err).ToNot(gomega.HaveOccurred())
			gomega.Expect(createdPlacement.Name).Should(gomega.Equal(placementName))
			gomega.Expect(createdPlacement.Namespace).Should(gomega.Equal(testNamespace))
		})

		ginkgo.It("should create placement with cluster sets", func() {
			placement := &clusterv1beta1.Placement{
				ObjectMeta: metav1.ObjectMeta{
					Name:      placementName,
					Namespace: testNamespace,
				},
				Spec: clusterv1beta1.PlacementSpec{
					ClusterSets: []string{"clusterset1", "clusterset2"},
				},
			}

			createdPlacement, err := hubClusterClient.ClusterV1beta1().Placements(testNamespace).Create(context.TODO(), placement, metav1.CreateOptions{})
			gomega.Expect(err).ToNot(gomega.HaveOccurred())
			gomega.Expect(createdPlacement.Spec.ClusterSets).Should(gomega.Equal([]string{"clusterset1", "clusterset2"}))
		})

		ginkgo.It("should create placement with number of clusters", func() {
			numberOfClusters := int32(3)
			placement := &clusterv1beta1.Placement{
				ObjectMeta: metav1.ObjectMeta{
					Name:      placementName,
					Namespace: testNamespace,
				},
				Spec: clusterv1beta1.PlacementSpec{
					NumberOfClusters: &numberOfClusters,
				},
			}

			createdPlacement, err := hubClusterClient.ClusterV1beta1().Placements(testNamespace).Create(context.TODO(), placement, metav1.CreateOptions{})
			gomega.Expect(err).ToNot(gomega.HaveOccurred())
			gomega.Expect(*createdPlacement.Spec.NumberOfClusters).Should(gomega.Equal(int32(3)))
		})

		ginkgo.It("should create placement with label selector predicate", func() {
			placement := &clusterv1beta1.Placement{
				ObjectMeta: metav1.ObjectMeta{
					Name:      placementName,
					Namespace: testNamespace,
				},
				Spec: clusterv1beta1.PlacementSpec{
					Predicates: []clusterv1beta1.ClusterPredicate{
						{
							RequiredClusterSelector: clusterv1beta1.ClusterSelector{
								LabelSelector: metav1.LabelSelector{
									MatchLabels: map[string]string{
										"environment": "production",
									},
								},
							},
						},
					},
				},
			}

			createdPlacement, err := hubClusterClient.ClusterV1beta1().Placements(testNamespace).Create(context.TODO(), placement, metav1.CreateOptions{})
			gomega.Expect(err).ToNot(gomega.HaveOccurred())
			gomega.Expect(len(createdPlacement.Spec.Predicates)).Should(gomega.Equal(1))
			gomega.Expect(createdPlacement.Spec.Predicates[0].RequiredClusterSelector.LabelSelector.MatchLabels["environment"]).Should(gomega.Equal("production"))
		})

		ginkgo.It("should create placement with tolerations", func() {
			placement := &clusterv1beta1.Placement{
				ObjectMeta: metav1.ObjectMeta{
					Name:      placementName,
					Namespace: testNamespace,
				},
				Spec: clusterv1beta1.PlacementSpec{
					Tolerations: []clusterv1beta1.Toleration{
						{
							Key:      "node.kubernetes.io/unreachable",
							Operator: clusterv1beta1.TolerationOpExists,
							Effect:   clusterv1.TaintEffectNoSelect,
						},
					},
				},
			}

			createdPlacement, err := hubClusterClient.ClusterV1beta1().Placements(testNamespace).Create(context.TODO(), placement, metav1.CreateOptions{})
			gomega.Expect(err).ToNot(gomega.HaveOccurred())
			gomega.Expect(len(createdPlacement.Spec.Tolerations)).Should(gomega.Equal(1))
			gomega.Expect(createdPlacement.Spec.Tolerations[0].Key).Should(gomega.Equal("node.kubernetes.io/unreachable"))
		})
	})

	ginkgo.Context("Placement validation", func() {
		ginkgo.It("should accept valid cluster predicate", func() {
			placement := &clusterv1beta1.Placement{
				ObjectMeta: metav1.ObjectMeta{
					Name:      placementName,
					Namespace: testNamespace,
				},
				Spec: clusterv1beta1.PlacementSpec{
					Predicates: []clusterv1beta1.ClusterPredicate{
						{
							RequiredClusterSelector: clusterv1beta1.ClusterSelector{
								LabelSelector: metav1.LabelSelector{
									MatchLabels: map[string]string{
										"app": "test",
									},
								},
							},
						},
					},
				},
			}

			createdPlacement, err := hubClusterClient.ClusterV1beta1().Placements(testNamespace).Create(context.TODO(), placement, metav1.CreateOptions{})
			gomega.Expect(err).ToNot(gomega.HaveOccurred())
			gomega.Expect(createdPlacement.Spec.Predicates[0].RequiredClusterSelector.LabelSelector.MatchLabels["app"]).Should(gomega.Equal("test"))
		})

		ginkgo.It("should accept positive number of clusters", func() {
			numberOfClusters := int32(5)
			placement := &clusterv1beta1.Placement{
				ObjectMeta: metav1.ObjectMeta{
					Name:      placementName,
					Namespace: testNamespace,
				},
				Spec: clusterv1beta1.PlacementSpec{
					NumberOfClusters: &numberOfClusters,
				},
			}

			createdPlacement, err := hubClusterClient.ClusterV1beta1().Placements(testNamespace).Create(context.TODO(), placement, metav1.CreateOptions{})
			gomega.Expect(err).ToNot(gomega.HaveOccurred())
			gomega.Expect(*createdPlacement.Spec.NumberOfClusters).Should(gomega.Equal(int32(5)))
		})
	})

	ginkgo.Context("Placement updates", func() {
		var createdPlacement *clusterv1beta1.Placement

		ginkgo.BeforeEach(func() {
			placement := &clusterv1beta1.Placement{
				ObjectMeta: metav1.ObjectMeta{
					Name:      placementName,
					Namespace: testNamespace,
				},
				Spec: clusterv1beta1.PlacementSpec{},
			}

			var err error
			createdPlacement, err = hubClusterClient.ClusterV1beta1().Placements(testNamespace).Create(context.TODO(), placement, metav1.CreateOptions{})
			gomega.Expect(err).ToNot(gomega.HaveOccurred())
		})

		ginkgo.It("should update placement spec", func() {
			createdPlacement.Spec.ClusterSets = []string{"updated-clusterset"}
			numberOfClusters := int32(5)
			createdPlacement.Spec.NumberOfClusters = &numberOfClusters

			updatedPlacement, err := hubClusterClient.ClusterV1beta1().Placements(testNamespace).Update(context.TODO(), createdPlacement, metav1.UpdateOptions{})
			gomega.Expect(err).ToNot(gomega.HaveOccurred())
			gomega.Expect(updatedPlacement.Spec.ClusterSets).Should(gomega.Equal([]string{"updated-clusterset"}))
			gomega.Expect(*updatedPlacement.Spec.NumberOfClusters).Should(gomega.Equal(int32(5)))
		})
	})
})

var _ = ginkgo.Describe("Placement prioritizerPolicy.clusterOrder", func() {
	var placementName string

	ginkgo.BeforeEach(func() {
		placementName = fmt.Sprintf("placement-%s", rand.String(5))
	})

	// Rejected creates leave nothing behind, so NotFound is expected here.
	ginkgo.AfterEach(func() {
		err := hubClusterClient.ClusterV1beta1().Placements(testNamespace).Delete(context.TODO(), placementName, metav1.DeleteOptions{})
		if err != nil && !errors.IsNotFound(err) {
			gomega.Expect(err).ToNot(gomega.HaveOccurred())
		}
	})

	newPlacement := func(order *clusterv1beta1.ClusterOrder) *clusterv1beta1.Placement {
		return &clusterv1beta1.Placement{
			ObjectMeta: metav1.ObjectMeta{
				Name:      placementName,
				Namespace: testNamespace,
			},
			Spec: clusterv1beta1.PlacementSpec{
				PrioritizerPolicy: clusterv1beta1.PrioritizerPolicy{
					Mode:         clusterv1beta1.PrioritizerPolicyModeExact,
					ClusterOrder: order,
				},
			},
		}
	}

	create := func(order *clusterv1beta1.ClusterOrder) (*clusterv1beta1.Placement, error) {
		return hubClusterClient.ClusterV1beta1().Placements(testNamespace).Create(
			context.TODO(), newPlacement(order), metav1.CreateOptions{})
	}

	ginkgo.It("should leave clusterOrder unset by default", func() {
		created, err := create(nil)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
		gomega.Expect(created.Spec.PrioritizerPolicy.ClusterOrder).To(gomega.BeNil())
	})

	ginkgo.It("should default type to Alphabetical", func() {
		created, err := create(&clusterv1beta1.ClusterOrder{})
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
		gomega.Expect(created.Spec.PrioritizerPolicy.ClusterOrder.Type).To(gomega.Equal(clusterv1beta1.ClusterOrderAlphabetical))
	})

	ginkgo.It("should accept type Hash", func() {
		created, err := create(&clusterv1beta1.ClusterOrder{Type: clusterv1beta1.ClusterOrderHash})
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
		gomega.Expect(created.Spec.PrioritizerPolicy.ClusterOrder.Type).To(gomega.Equal(clusterv1beta1.ClusterOrderHash))
	})

	ginkgo.It("should accept type Hash with a seed", func() {
		created, err := create(&clusterv1beta1.ClusterOrder{Type: clusterv1beta1.ClusterOrderHash, Seed: "release-2026-12"})
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
		gomega.Expect(created.Spec.PrioritizerPolicy.ClusterOrder.Seed).To(gomega.Equal("release-2026-12"))
	})

	ginkgo.It("should reject a seed with type Alphabetical", func() {
		_, err := create(&clusterv1beta1.ClusterOrder{Type: clusterv1beta1.ClusterOrderAlphabetical, Seed: "x"})
		gomega.Expect(err).To(gomega.HaveOccurred())
		gomega.Expect(err.Error()).To(gomega.ContainSubstring("seed can only be set when type is Hash"))
	})

	ginkgo.It("should reject a seed when type is defaulted", func() {
		_, err := create(&clusterv1beta1.ClusterOrder{Seed: "x"})
		gomega.Expect(err).To(gomega.HaveOccurred())
		gomega.Expect(err.Error()).To(gomega.ContainSubstring("seed can only be set when type is Hash"))
	})

	ginkgo.It("should reject an unknown type", func() {
		_, err := create(&clusterv1beta1.ClusterOrder{Type: "Random"})
		gomega.Expect(err).To(gomega.HaveOccurred())
		gomega.Expect(err.Error()).To(gomega.ContainSubstring("Unsupported value"))
	})

	ginkgo.It("should reject a seed longer than 63 characters", func() {
		_, err := create(&clusterv1beta1.ClusterOrder{Type: clusterv1beta1.ClusterOrderHash, Seed: strings.Repeat("a", 64)})
		gomega.Expect(err).To(gomega.HaveOccurred())
		gomega.Expect(err.Error()).To(gomega.ContainSubstring("Too long"))
	})
})
