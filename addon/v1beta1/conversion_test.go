// Copyright Contributors to the Open Cluster Management project
package v1beta1

import (
	"reflect"
	"testing"

	certificates "k8s.io/api/certificates/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/conversion"
	"open-cluster-management.io/api/addon/v1alpha1"
)

func TestConvert_v1alpha1_ClusterManagementAddOn_To_v1beta1_ClusterManagementAddOn(t *testing.T) {
	tests := []struct {
		name    string
		in      *v1alpha1.ClusterManagementAddOn
		want    *ClusterManagementAddOn
		wantErr bool
	}{
		{
			name: "basic conversion with default config",
			in: &v1alpha1.ClusterManagementAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name: "test-addon",
				},
				Spec: v1alpha1.ClusterManagementAddOnSpec{
					AddOnMeta: v1alpha1.AddOnMeta{
						DisplayName: "Test Addon",
						Description: "Test Description",
					},
					// nolint:staticcheck
					SupportedConfigs: []v1alpha1.ConfigMeta{
						{
							ConfigGroupResource: v1alpha1.ConfigGroupResource{
								Group:    "test.group",
								Resource: "testconfigs",
							},
							DefaultConfig: &v1alpha1.ConfigReferent{
								Name:      "test-config",
								Namespace: "test-namespace",
							},
						},
					},
					InstallStrategy: v1alpha1.InstallStrategy{
						Type: v1alpha1.AddonInstallStrategyManual,
					},
				},
			},
			want: &ClusterManagementAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name: "test-addon",
				},
				Spec: ClusterManagementAddOnSpec{
					AddOnMeta: AddOnMeta{
						DisplayName: "Test Addon",
						Description: "Test Description",
					},
					DefaultConfigs: []AddOnConfig{
						{
							ConfigGroupResource: ConfigGroupResource{
								Group:    "test.group",
								Resource: "testconfigs",
							},
							ConfigReferent: ConfigReferent{
								Name:      "test-config",
								Namespace: "test-namespace",
							},
						},
					},
					InstallStrategy: InstallStrategy{
						Type: AddonInstallStrategyManual,
					},
				},
			},
			wantErr: false,
		},
		{
			name: "conversion with nil default config",
			in: &v1alpha1.ClusterManagementAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name: "test-addon",
				},
				Spec: v1alpha1.ClusterManagementAddOnSpec{
					// nolint:staticcheck
					SupportedConfigs: []v1alpha1.ConfigMeta{
						{
							ConfigGroupResource: v1alpha1.ConfigGroupResource{
								Group:    "test.group",
								Resource: "testconfigs",
							},
							DefaultConfig: nil,
						},
					},
				},
			},
			want: &ClusterManagementAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name: "test-addon",
				},
				Spec: ClusterManagementAddOnSpec{
					DefaultConfigs: []AddOnConfig{
						{
							ConfigGroupResource: ConfigGroupResource{
								Group:    "test.group",
								Resource: "testconfigs",
							},
							ConfigReferent: ConfigReferent{
								Name: ReservedNoDefaultConfigName,
							},
						},
					},
				},
			},
			wantErr: false,
		},
		{
			name: "conversion with empty supported configs",
			in: &v1alpha1.ClusterManagementAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name: "test-addon",
				},
				Spec: v1alpha1.ClusterManagementAddOnSpec{
					// nolint:staticcheck
					SupportedConfigs: []v1alpha1.ConfigMeta{},
				},
			},
			want: &ClusterManagementAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name: "test-addon",
				},
				Spec: ClusterManagementAddOnSpec{
					DefaultConfigs: []AddOnConfig{},
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := &ClusterManagementAddOn{}
			err := Convert_v1alpha1_ClusterManagementAddOn_To_v1beta1_ClusterManagementAddOn(tt.in, got, conversion.Scope(nil))
			if (err != nil) != tt.wantErr {
				t.Errorf("Convert_v1alpha1_ClusterManagementAddOn_To_v1beta1_ClusterManagementAddOn() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if got.Name != tt.want.Name {
					t.Errorf("Name = %v, want %v", got.Name, tt.want.Name)
				}
				if got.Spec.AddOnMeta.DisplayName != tt.want.Spec.AddOnMeta.DisplayName {
					t.Errorf("DisplayName = %v, want %v", got.Spec.AddOnMeta.DisplayName, tt.want.Spec.AddOnMeta.DisplayName)
				}
				if len(got.Spec.DefaultConfigs) != len(tt.want.Spec.DefaultConfigs) {
					t.Errorf("DefaultConfigs length = %v, want %v", len(got.Spec.DefaultConfigs), len(tt.want.Spec.DefaultConfigs))
				}
				for i := range got.Spec.DefaultConfigs {
					if got.Spec.DefaultConfigs[i].Name != tt.want.Spec.DefaultConfigs[i].Name {
						t.Errorf("DefaultConfigs[%d].Name = %v, want %v", i, got.Spec.DefaultConfigs[i].Name, tt.want.Spec.DefaultConfigs[i].Name)
					}
					if got.Spec.DefaultConfigs[i].Namespace != tt.want.Spec.DefaultConfigs[i].Namespace {
						t.Errorf("DefaultConfigs[%d].Namespace = %v, want %v", i, got.Spec.DefaultConfigs[i].Namespace, tt.want.Spec.DefaultConfigs[i].Namespace)
					}
					if got.Spec.DefaultConfigs[i].Resource != tt.want.Spec.DefaultConfigs[i].Resource {
						t.Errorf("DefaultConfigs[%d].Resource = %v, want %v", i, got.Spec.DefaultConfigs[i].Resource, tt.want.Spec.DefaultConfigs[i].Resource)
					}
				}
			}
		})
	}
}

// nolint:staticcheck
func TestConvert_v1beta1_ClusterManagementAddOn_To_v1alpha1_ClusterManagementAddOn(t *testing.T) {
	tests := []struct {
		name    string
		in      *ClusterManagementAddOn
		want    *v1alpha1.ClusterManagementAddOn
		wantErr bool
	}{
		{
			name: "basic conversion with default config",
			in: &ClusterManagementAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name: "test-addon",
				},
				Spec: ClusterManagementAddOnSpec{
					AddOnMeta: AddOnMeta{
						DisplayName: "Test Addon",
						Description: "Test Description",
					},
					DefaultConfigs: []AddOnConfig{
						{
							ConfigGroupResource: ConfigGroupResource{
								Group:    "test.group",
								Resource: "testconfigs",
							},
							ConfigReferent: ConfigReferent{
								Name:      "test-config",
								Namespace: "test-namespace",
							},
						},
					},
					InstallStrategy: InstallStrategy{
						Type: AddonInstallStrategyManual,
					},
				},
			},
			want: &v1alpha1.ClusterManagementAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name: "test-addon",
				},
				Spec: v1alpha1.ClusterManagementAddOnSpec{
					AddOnMeta: v1alpha1.AddOnMeta{
						DisplayName: "Test Addon",
						Description: "Test Description",
					},
					SupportedConfigs: []v1alpha1.ConfigMeta{
						{
							ConfigGroupResource: v1alpha1.ConfigGroupResource{
								Group:    "test.group",
								Resource: "testconfigs",
							},
							DefaultConfig: &v1alpha1.ConfigReferent{
								Name:      "test-config",
								Namespace: "test-namespace",
							},
						},
					},
					InstallStrategy: v1alpha1.InstallStrategy{
						Type: v1alpha1.AddonInstallStrategyManual,
					},
				},
			},
			wantErr: false,
		},
		{
			name: "conversion with reserved sentinel value",
			in: &ClusterManagementAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name: "test-addon",
				},
				Spec: ClusterManagementAddOnSpec{
					DefaultConfigs: []AddOnConfig{
						{
							ConfigGroupResource: ConfigGroupResource{
								Group:    "test.group",
								Resource: "testconfigs",
							},
							ConfigReferent: ConfigReferent{
								Name: ReservedNoDefaultConfigName,
							},
						},
					},
				},
			},
			want: &v1alpha1.ClusterManagementAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name: "test-addon",
				},
				Spec: v1alpha1.ClusterManagementAddOnSpec{
					SupportedConfigs: []v1alpha1.ConfigMeta{
						{
							ConfigGroupResource: v1alpha1.ConfigGroupResource{
								Group:    "test.group",
								Resource: "testconfigs",
							},
							DefaultConfig: nil,
						},
					},
				},
			},
			wantErr: false,
		},
		{
			name: "conversion with empty default configs",
			in: &ClusterManagementAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name: "test-addon",
				},
				Spec: ClusterManagementAddOnSpec{
					DefaultConfigs: []AddOnConfig{},
				},
			},
			want: &v1alpha1.ClusterManagementAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name: "test-addon",
				},
				Spec: v1alpha1.ClusterManagementAddOnSpec{
					SupportedConfigs: []v1alpha1.ConfigMeta{},
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := &v1alpha1.ClusterManagementAddOn{}
			err := Convert_v1beta1_ClusterManagementAddOn_To_v1alpha1_ClusterManagementAddOn(tt.in, got, conversion.Scope(nil))
			if (err != nil) != tt.wantErr {
				t.Errorf("Convert_v1beta1_ClusterManagementAddOn_To_v1alpha1_ClusterManagementAddOn() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if got.Name != tt.want.Name {
					t.Errorf("Name = %v, want %v", got.Name, tt.want.Name)
				}
				if got.Spec.AddOnMeta.DisplayName != tt.want.Spec.AddOnMeta.DisplayName {
					t.Errorf("DisplayName = %v, want %v", got.Spec.AddOnMeta.DisplayName, tt.want.Spec.AddOnMeta.DisplayName)
				}
				if len(got.Spec.SupportedConfigs) != len(tt.want.Spec.SupportedConfigs) {
					t.Errorf("SupportedConfigs length = %v, want %v", len(got.Spec.SupportedConfigs), len(tt.want.Spec.SupportedConfigs))
				}
				for i := range got.Spec.SupportedConfigs {
					if tt.want.Spec.SupportedConfigs[i].DefaultConfig == nil {
						if got.Spec.SupportedConfigs[i].DefaultConfig != nil {
							t.Errorf("SupportedConfigs[%d].DefaultConfig = %v, want nil", i, got.Spec.SupportedConfigs[i].DefaultConfig)
						}
					} else {
						if got.Spec.SupportedConfigs[i].DefaultConfig == nil {
							t.Errorf("SupportedConfigs[%d].DefaultConfig = nil, want non-nil", i)
						} else {
							if got.Spec.SupportedConfigs[i].DefaultConfig.Name != tt.want.Spec.SupportedConfigs[i].DefaultConfig.Name {
								t.Errorf("SupportedConfigs[%d].DefaultConfig.Name = %v, want %v", i, got.Spec.SupportedConfigs[i].DefaultConfig.Name, tt.want.Spec.SupportedConfigs[i].DefaultConfig.Name)
							}
							if got.Spec.SupportedConfigs[i].DefaultConfig.Namespace != tt.want.Spec.SupportedConfigs[i].DefaultConfig.Namespace {
								t.Errorf("SupportedConfigs[%d].DefaultConfig.Namespace = %v, want %v", i, got.Spec.SupportedConfigs[i].DefaultConfig.Namespace, tt.want.Spec.SupportedConfigs[i].DefaultConfig.Namespace)
							}
						}
					}
					if got.Spec.SupportedConfigs[i].Resource != tt.want.Spec.SupportedConfigs[i].Resource {
						t.Errorf("SupportedConfigs[%d].Resource = %v, want %v", i, got.Spec.SupportedConfigs[i].Resource, tt.want.Spec.SupportedConfigs[i].Resource)
					}
				}
			}
		})
	}
}

func TestHostedModeAutoDiscoveryConversionRoundTrip(t *testing.T) {
	in := &ClusterManagementAddOn{
		ObjectMeta: metav1.ObjectMeta{
			Name: "test-addon",
			Annotations: map[string]string{
				"example.com/owner": "test-team",
			},
		},
		Spec: ClusterManagementAddOnSpec{
			HostedModeAutoDiscovery: &HostedModeAutoDiscoveryConfig{
				Mode: HostedModeAutoDiscoveryModeDisable,
			},
		},
	}

	stored := &v1alpha1.ClusterManagementAddOn{}
	if err := Convert_v1beta1_ClusterManagementAddOn_To_v1alpha1_ClusterManagementAddOn(
		in, stored, conversion.Scope(nil),
	); err != nil {
		t.Fatalf("converting to v1alpha1: %v", err)
	}
	if got := stored.Annotations[hostedModeAutoDiscoveryAnnotation]; got != string(HostedModeAutoDiscoveryModeDisable) {
		t.Fatalf("stored hosted mode auto-discovery annotation = %q, want %q", got, HostedModeAutoDiscoveryModeDisable)
	}

	got := &ClusterManagementAddOn{}
	if err := Convert_v1alpha1_ClusterManagementAddOn_To_v1beta1_ClusterManagementAddOn(
		stored, got, conversion.Scope(nil),
	); err != nil {
		t.Fatalf("converting back to v1beta1: %v", err)
	}
	if got.Spec.HostedModeAutoDiscovery == nil {
		t.Fatal("hosted mode auto-discovery config was lost during conversion")
	}
	if got.Spec.HostedModeAutoDiscovery.Mode != HostedModeAutoDiscoveryModeDisable {
		t.Errorf("hosted mode auto-discovery mode = %q, want %q", got.Spec.HostedModeAutoDiscovery.Mode, HostedModeAutoDiscoveryModeDisable)
	}
	if _, ok := got.Annotations[hostedModeAutoDiscoveryAnnotation]; ok {
		t.Errorf("internal annotation %q was exposed after conversion", hostedModeAutoDiscoveryAnnotation)
	}
	if got.Annotations["example.com/owner"] != "test-team" {
		t.Error("user annotation was lost during conversion")
	}
}

func TestDependenciesConversionRoundTrip(t *testing.T) {
	dependencies := []AddOnDependency{
		{Name: "managed-serviceaccount", Type: AddOnDependencyTypeRequired},
		{Name: "cluster-proxy", Type: AddOnDependencyTypeOptional, Message: "Token-based access is unavailable"},
	}
	in := &ClusterManagementAddOn{
		ObjectMeta: metav1.ObjectMeta{
			Name:        "test-addon",
			Annotations: map[string]string{"example.com/owner": "test-team"},
		},
		Spec: ClusterManagementAddOnSpec{
			HostedModeAutoDiscovery: &HostedModeAutoDiscoveryConfig{Mode: HostedModeAutoDiscoveryModeEnable},
			Dependencies:            dependencies,
		},
	}

	stored := &v1alpha1.ClusterManagementAddOn{}
	if err := Convert_v1beta1_ClusterManagementAddOn_To_v1alpha1_ClusterManagementAddOn(
		in, stored, conversion.Scope(nil),
	); err != nil {
		t.Fatalf("converting to v1alpha1: %v", err)
	}
	if _, ok := stored.Annotations[dependenciesAnnotation]; !ok {
		t.Fatalf("stored object has no %q annotation", dependenciesAnnotation)
	}
	if got := stored.Annotations[hostedModeAutoDiscoveryAnnotation]; got != string(HostedModeAutoDiscoveryModeEnable) {
		t.Errorf("stored hosted mode auto-discovery annotation = %q, want %q", got, HostedModeAutoDiscoveryModeEnable)
	}
	if _, ok := in.Annotations[dependenciesAnnotation]; ok {
		t.Error("conversion modified the annotations of the input object")
	}

	got := &ClusterManagementAddOn{}
	if err := Convert_v1alpha1_ClusterManagementAddOn_To_v1beta1_ClusterManagementAddOn(
		stored, got, conversion.Scope(nil),
	); err != nil {
		t.Fatalf("converting back to v1beta1: %v", err)
	}
	if !reflect.DeepEqual(got.Spec.Dependencies, dependencies) {
		t.Errorf("dependencies = %#v, want %#v", got.Spec.Dependencies, dependencies)
	}
	if got.Spec.HostedModeAutoDiscovery == nil || got.Spec.HostedModeAutoDiscovery.Mode != HostedModeAutoDiscoveryModeEnable {
		t.Errorf("hosted mode auto-discovery = %#v, want mode %q", got.Spec.HostedModeAutoDiscovery, HostedModeAutoDiscoveryModeEnable)
	}
	if !reflect.DeepEqual(got.Annotations, map[string]string{"example.com/owner": "test-team"}) {
		t.Errorf("annotations = %v, want only the user annotation", got.Annotations)
	}
}

func TestDependenciesConversionAnnotation(t *testing.T) {
	cases := []struct {
		name               string
		annotations        map[string]string
		dependencies       []AddOnDependency
		wantAnnotation     bool
		wantNilAnnotations bool
	}{
		{
			name:               "no dependencies adds no annotation",
			wantNilAnnotations: true,
		},
		{
			name:               "stale annotation is dropped when spec has no dependencies",
			annotations:        map[string]string{dependenciesAnnotation: `[{"name":"old"}]`},
			wantNilAnnotations: true,
		},
		{
			name:           "stale annotation is replaced by spec",
			annotations:    map[string]string{dependenciesAnnotation: `[{"name":"old"}]`},
			dependencies:   []AddOnDependency{{Name: "new", Type: AddOnDependencyTypeRequired}},
			wantAnnotation: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := &ClusterManagementAddOn{
				ObjectMeta: metav1.ObjectMeta{Name: "test-addon", Annotations: c.annotations},
				Spec:       ClusterManagementAddOnSpec{Dependencies: c.dependencies},
			}
			stored := &v1alpha1.ClusterManagementAddOn{}
			if err := Convert_v1beta1_ClusterManagementAddOn_To_v1alpha1_ClusterManagementAddOn(
				in, stored, conversion.Scope(nil),
			); err != nil {
				t.Fatalf("converting to v1alpha1: %v", err)
			}
			if c.wantNilAnnotations && stored.Annotations != nil {
				t.Errorf("annotations = %v, want nil", stored.Annotations)
			}
			_, ok := stored.Annotations[dependenciesAnnotation]
			if ok != c.wantAnnotation {
				t.Fatalf("annotation present = %v, want %v", ok, c.wantAnnotation)
			}
			if c.wantAnnotation && stored.Annotations[dependenciesAnnotation] != `[{"name":"new","type":"Required"}]` {
				t.Errorf("annotation = %q", stored.Annotations[dependenciesAnnotation])
			}
		})
	}
}

func TestDependenciesConversionMalformedAnnotation(t *testing.T) {
	stored := &v1alpha1.ClusterManagementAddOn{
		ObjectMeta: metav1.ObjectMeta{
			Name:        "test-addon",
			Annotations: map[string]string{dependenciesAnnotation: "not-json"},
		},
	}
	got := &ClusterManagementAddOn{}
	if err := Convert_v1alpha1_ClusterManagementAddOn_To_v1beta1_ClusterManagementAddOn(
		stored, got, conversion.Scope(nil),
	); err != nil {
		t.Fatalf("malformed annotation must not fail the conversion: %v", err)
	}
	if got.Spec.Dependencies != nil {
		t.Errorf("dependencies = %#v, want nil", got.Spec.Dependencies)
	}
	if got.Annotations[dependenciesAnnotation] != "not-json" {
		t.Error("malformed annotation should be left in place")
	}
}

func TestConvert_v1alpha1_ManagedClusterAddOn_To_v1beta1_ManagedClusterAddOn(t *testing.T) {
	tests := []struct {
		name    string
		in      *v1alpha1.ManagedClusterAddOn
		want    *ManagedClusterAddOn
		wantErr bool
	}{
		{
			name: "basic conversion with configs",
			in: &v1alpha1.ManagedClusterAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-addon",
					Namespace: "test-cluster",
				},
				Spec: v1alpha1.ManagedClusterAddOnSpec{
					// nolint:staticcheck
					InstallNamespace: "test-install-ns",
					Configs: []v1alpha1.AddOnConfig{
						{
							ConfigGroupResource: v1alpha1.ConfigGroupResource{
								Group:    "test.group",
								Resource: "testconfigs",
							},
							ConfigReferent: v1alpha1.ConfigReferent{
								Name:      "test-config",
								Namespace: "test-namespace",
							},
						},
					},
				},
				Status: v1alpha1.ManagedClusterAddOnStatus{
					Namespace: "test-ns",
					Registrations: []v1alpha1.RegistrationConfig{
						{
							SignerName: certificates.KubeAPIServerClientSignerName,
							Subject: v1alpha1.Subject{
								User:   "test-user",
								Groups: []string{"test-group"},
							},
						},
					},
				},
			},
			want: &ManagedClusterAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-addon",
					Namespace: "test-cluster",
				},
				Spec: ManagedClusterAddOnSpec{
					Configs: []AddOnConfig{
						{
							ConfigGroupResource: ConfigGroupResource{
								Group:    "test.group",
								Resource: "testconfigs",
							},
							ConfigReferent: ConfigReferent{
								Name:      "test-config",
								Namespace: "test-namespace",
							},
						},
					},
				},
				Status: ManagedClusterAddOnStatus{
					Namespace: "test-ns",
					Registrations: []RegistrationConfig{
						{
							Type: KubeClient,
							KubeClient: &KubeClientConfig{
								Subject: KubeClientSubject{
									BaseSubject: BaseSubject{
										User:   "test-user",
										Groups: []string{"test-group"},
									},
								},
								Driver: "csr",
							},
						},
					},
				},
			},
			wantErr: false,
		},
		{
			name: "conversion with CSR registration",
			in: &v1alpha1.ManagedClusterAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-addon",
					Namespace: "test-cluster",
				},
				Spec: v1alpha1.ManagedClusterAddOnSpec{
					Configs: []v1alpha1.AddOnConfig{},
				},
				Status: v1alpha1.ManagedClusterAddOnStatus{
					Registrations: []v1alpha1.RegistrationConfig{
						{
							SignerName: "custom.signer.io/custom",
							Subject: v1alpha1.Subject{
								User:              "test-user",
								Groups:            []string{"test-group"},
								OrganizationUnits: []string{"test-ou"},
							},
						},
					},
				},
			},
			want: &ManagedClusterAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-addon",
					Namespace: "test-cluster",
				},
				Spec: ManagedClusterAddOnSpec{
					Configs: []AddOnConfig{},
				},
				Status: ManagedClusterAddOnStatus{
					Registrations: []RegistrationConfig{
						{
							Type: CustomSigner,
							CustomSigner: &CustomSignerConfig{
								SignerName: "custom.signer.io/custom",
								Subject: Subject{
									BaseSubject: BaseSubject{
										User:   "test-user",
										Groups: []string{"test-group"},
									},
									OrganizationUnits: []string{"test-ou"},
								},
							},
						},
					},
				},
			},
			wantErr: false,
		},
		{
			name: "conversion with KubeClient registration and csr driver",
			in: &v1alpha1.ManagedClusterAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-addon",
					Namespace: "test-cluster",
				},
				Spec: v1alpha1.ManagedClusterAddOnSpec{
					Configs: []v1alpha1.AddOnConfig{},
				},
				Status: v1alpha1.ManagedClusterAddOnStatus{
					Registrations: []v1alpha1.RegistrationConfig{
						{
							SignerName: certificates.KubeAPIServerClientSignerName,
							Subject: v1alpha1.Subject{
								User:   "test-user",
								Groups: []string{"test-group"},
							},
						},
					},
					KubeClientDriver: "csr",
				},
			},
			want: &ManagedClusterAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-addon",
					Namespace: "test-cluster",
				},
				Spec: ManagedClusterAddOnSpec{
					Configs: []AddOnConfig{},
				},
				Status: ManagedClusterAddOnStatus{
					Registrations: []RegistrationConfig{
						{
							Type: KubeClient,
							KubeClient: &KubeClientConfig{
								Subject: KubeClientSubject{
									BaseSubject: BaseSubject{
										User:   "test-user",
										Groups: []string{"test-group"},
									},
								},
								Driver: "csr",
							},
						},
					},
				},
			},
			wantErr: false,
		},
		{
			name: "conversion with KubeClient registration and token driver",
			in: &v1alpha1.ManagedClusterAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-addon",
					Namespace: "test-cluster",
				},
				Spec: v1alpha1.ManagedClusterAddOnSpec{
					Configs: []v1alpha1.AddOnConfig{},
				},
				Status: v1alpha1.ManagedClusterAddOnStatus{
					Registrations: []v1alpha1.RegistrationConfig{
						{
							SignerName: certificates.KubeAPIServerClientSignerName,
							Subject: v1alpha1.Subject{
								User:   "test-user",
								Groups: []string{"test-group"},
							},
						},
					},
					KubeClientDriver: "token",
				},
			},
			want: &ManagedClusterAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-addon",
					Namespace: "test-cluster",
				},
				Spec: ManagedClusterAddOnSpec{
					Configs: []AddOnConfig{},
				},
				Status: ManagedClusterAddOnStatus{
					Registrations: []RegistrationConfig{
						{
							Type: KubeClient,
							KubeClient: &KubeClientConfig{
								Subject: KubeClientSubject{
									BaseSubject: BaseSubject{
										User:   "test-user",
										Groups: []string{"test-group"},
									},
								},
								Driver: "token",
							},
						},
					},
				},
			},
			wantErr: false,
		},
		{
			name: "conversion with empty configs",
			in: &v1alpha1.ManagedClusterAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-addon",
					Namespace: "test-cluster",
				},
				Spec: v1alpha1.ManagedClusterAddOnSpec{
					Configs: []v1alpha1.AddOnConfig{},
				},
			},
			want: &ManagedClusterAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-addon",
					Namespace: "test-cluster",
				},
				Spec: ManagedClusterAddOnSpec{
					Configs: []AddOnConfig{},
				},
			},
			wantErr: false,
		},
		{
			name: "conversion with mixed registration types (KubeClient + CustomSigner)",
			in: &v1alpha1.ManagedClusterAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-addon",
					Namespace: "test-cluster",
				},
				Spec: v1alpha1.ManagedClusterAddOnSpec{
					Configs: []v1alpha1.AddOnConfig{},
				},
				Status: v1alpha1.ManagedClusterAddOnStatus{
					Registrations: []v1alpha1.RegistrationConfig{
						{
							SignerName: certificates.KubeAPIServerClientSignerName,
							Subject: v1alpha1.Subject{
								User:   "kube-user",
								Groups: []string{"kube-group"},
							},
						},
						{
							SignerName: "custom.signer.io/custom",
							Subject: v1alpha1.Subject{
								User:   "custom-user",
								Groups: []string{"custom-group"},
							},
						},
					},
					KubeClientDriver: "token",
				},
			},
			want: &ManagedClusterAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-addon",
					Namespace: "test-cluster",
				},
				Spec: ManagedClusterAddOnSpec{
					Configs: []AddOnConfig{},
				},
				Status: ManagedClusterAddOnStatus{
					Registrations: []RegistrationConfig{
						{
							Type: KubeClient,
							KubeClient: &KubeClientConfig{
								Subject: KubeClientSubject{
									BaseSubject: BaseSubject{
										User:   "kube-user",
										Groups: []string{"kube-group"},
									},
								},
								Driver: "token",
							},
						},
						{
							Type: CustomSigner,
							CustomSigner: &CustomSignerConfig{
								SignerName: "custom.signer.io/custom",
								Subject: Subject{
									BaseSubject: BaseSubject{
										User:   "custom-user",
										Groups: []string{"custom-group"},
									},
								},
							},
						},
					},
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := &ManagedClusterAddOn{}
			err := Convert_v1alpha1_ManagedClusterAddOn_To_v1beta1_ManagedClusterAddOn(tt.in, got, conversion.Scope(nil))
			if (err != nil) != tt.wantErr {
				t.Errorf("Convert_v1alpha1_ManagedClusterAddOn_To_v1beta1_ManagedClusterAddOn() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if got.Name != tt.want.Name {
					t.Errorf("Name = %v, want %v", got.Name, tt.want.Name)
				}
				if got.Namespace != tt.want.Namespace {
					t.Errorf("Namespace = %v, want %v", got.Namespace, tt.want.Namespace)
				}
				if len(got.Spec.Configs) != len(tt.want.Spec.Configs) {
					t.Errorf("Configs length = %v, want %v", len(got.Spec.Configs), len(tt.want.Spec.Configs))
				}
				for i := range got.Spec.Configs {
					if got.Spec.Configs[i].Name != tt.want.Spec.Configs[i].Name {
						t.Errorf("Configs[%d].Name = %v, want %v", i, got.Spec.Configs[i].Name, tt.want.Spec.Configs[i].Name)
					}
				}
				if len(got.Status.Registrations) != len(tt.want.Status.Registrations) {
					t.Errorf("Registrations length = %v, want %v", len(got.Status.Registrations), len(tt.want.Status.Registrations))
				}
				for i := range got.Status.Registrations {
					if got.Status.Registrations[i].Type != tt.want.Status.Registrations[i].Type {
						t.Errorf("Registrations[%d].Type = %v, want %v", i, got.Status.Registrations[i].Type, tt.want.Status.Registrations[i].Type)
					}
					if got.Status.Registrations[i].Type == KubeClient {
						if got.Status.Registrations[i].KubeClient == nil {
							t.Errorf("Registrations[%d].KubeClient is nil", i)
						} else {
							if got.Status.Registrations[i].KubeClient.Subject.User != tt.want.Status.Registrations[i].KubeClient.Subject.User {
								t.Errorf("Registrations[%d].KubeClient.Subject.User = %v, want %v", i, got.Status.Registrations[i].KubeClient.Subject.User, tt.want.Status.Registrations[i].KubeClient.Subject.User)
							}
							// Verify Driver field
							wantDriver := ""
							if tt.want.Status.Registrations[i].KubeClient != nil {
								wantDriver = tt.want.Status.Registrations[i].KubeClient.Driver
							}
							if got.Status.Registrations[i].KubeClient.Driver != wantDriver {
								t.Errorf("Registrations[%d].KubeClient.Driver = %v, want %v", i, got.Status.Registrations[i].KubeClient.Driver, wantDriver)
							}
						}
					}
					if got.Status.Registrations[i].Type == CustomSigner {
						if got.Status.Registrations[i].CustomSigner == nil {
							t.Errorf("Registrations[%d].CustomSigner is nil", i)
						} else {
							if got.Status.Registrations[i].CustomSigner.SignerName != tt.want.Status.Registrations[i].CustomSigner.SignerName {
								t.Errorf("Registrations[%d].CustomSigner.SignerName = %v, want %v", i, got.Status.Registrations[i].CustomSigner.SignerName, tt.want.Status.Registrations[i].CustomSigner.SignerName)
							}
							if got.Status.Registrations[i].CustomSigner.Subject.User != tt.want.Status.Registrations[i].CustomSigner.Subject.User {
								t.Errorf("Registrations[%d].CustomSigner.Subject.User = %v, want %v", i, got.Status.Registrations[i].CustomSigner.Subject.User, tt.want.Status.Registrations[i].CustomSigner.Subject.User)
							}
						}
					}
				}
			}
		})
	}
}

func TestConvert_v1alpha1_ManagedClusterAddOnStatus_To_v1beta1_ManagedClusterAddOnStatus(t *testing.T) {
	tests := []struct {
		name    string
		in      *v1alpha1.ManagedClusterAddOnStatus
		want    *ManagedClusterAddOnStatus
		wantErr bool
	}{
		{
			name: "empty KubeClientDriver defaults to csr",
			in: &v1alpha1.ManagedClusterAddOnStatus{
				KubeClientDriver: "",
				Registrations: []v1alpha1.RegistrationConfig{
					{
						SignerName: certificates.KubeAPIServerClientSignerName,
						Subject: v1alpha1.Subject{
							User: "test-user",
						},
					},
				},
			},
			want: &ManagedClusterAddOnStatus{
				Registrations: []RegistrationConfig{
					{
						Type: KubeClient,
						KubeClient: &KubeClientConfig{
							Driver: "csr",
						},
					},
				},
			},
		},
		{
			name: "non-empty KubeClientDriver is used as-is",
			in: &v1alpha1.ManagedClusterAddOnStatus{
				KubeClientDriver: "token",
				Registrations: []v1alpha1.RegistrationConfig{
					{
						SignerName: certificates.KubeAPIServerClientSignerName,
						Subject: v1alpha1.Subject{
							User: "test-user",
						},
					},
				},
			},
			want: &ManagedClusterAddOnStatus{
				Registrations: []RegistrationConfig{
					{
						Type: KubeClient,
						KubeClient: &KubeClientConfig{
							Driver: "token",
						},
					},
				},
			},
		},
		{
			name: "non-KubeClient registrations are not affected",
			in: &v1alpha1.ManagedClusterAddOnStatus{
				KubeClientDriver: "token",
				Registrations: []v1alpha1.RegistrationConfig{
					{
						SignerName: "custom.signer.io/custom",
						Subject: v1alpha1.Subject{
							User: "test-user",
						},
					},
				},
			},
			want: &ManagedClusterAddOnStatus{
				Registrations: []RegistrationConfig{
					{
						Type: CustomSigner,
						CustomSigner: &CustomSignerConfig{
							SignerName: "custom.signer.io/custom",
						},
					},
				},
			},
		},
		{
			name: "no registrations with empty KubeClientDriver produces no output",
			in: &v1alpha1.ManagedClusterAddOnStatus{
				KubeClientDriver: "",
			},
			want: &ManagedClusterAddOnStatus{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := &ManagedClusterAddOnStatus{}
			err := Convert_v1alpha1_ManagedClusterAddOnStatus_To_v1beta1_ManagedClusterAddOnStatus(tt.in, got, conversion.Scope(nil))
			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				return
			}
			if len(got.Registrations) != len(tt.want.Registrations) {
				t.Fatalf("Registrations length = %v, want %v", len(got.Registrations), len(tt.want.Registrations))
			}
			for i := range got.Registrations {
				if got.Registrations[i].Type != tt.want.Registrations[i].Type {
					t.Errorf("Registrations[%d].Type = %v, want %v", i, got.Registrations[i].Type, tt.want.Registrations[i].Type)
				}
				if got.Registrations[i].Type == KubeClient {
					if got.Registrations[i].KubeClient == nil {
						t.Errorf("Registrations[%d].KubeClient is nil", i)
					} else if got.Registrations[i].KubeClient.Driver != tt.want.Registrations[i].KubeClient.Driver {
						t.Errorf("Registrations[%d].KubeClient.Driver = %q, want %q", i,
							got.Registrations[i].KubeClient.Driver, tt.want.Registrations[i].KubeClient.Driver)
					}
				}
				if got.Registrations[i].Type == CustomSigner {
					if got.Registrations[i].CustomSigner == nil {
						t.Errorf("Registrations[%d].CustomSigner is nil", i)
					} else if got.Registrations[i].CustomSigner.SignerName != tt.want.Registrations[i].CustomSigner.SignerName {
						t.Errorf("Registrations[%d].CustomSigner.SignerName = %v, want %v", i,
							got.Registrations[i].CustomSigner.SignerName, tt.want.Registrations[i].CustomSigner.SignerName)
					}
				}
			}
		})
	}
}

// nolint:staticcheck
func TestConvert_v1beta1_ManagedClusterAddOn_To_v1alpha1_ManagedClusterAddOn(t *testing.T) {
	tests := []struct {
		name    string
		in      *ManagedClusterAddOn
		want    *v1alpha1.ManagedClusterAddOn
		wantErr bool
	}{
		{
			name: "basic conversion with KubeClient registration",
			in: &ManagedClusterAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-addon",
					Namespace: "test-cluster",
				},
				Spec: ManagedClusterAddOnSpec{
					Configs: []AddOnConfig{
						{
							ConfigGroupResource: ConfigGroupResource{
								Group:    "test.group",
								Resource: "testconfigs",
							},
							ConfigReferent: ConfigReferent{
								Name:      "test-config",
								Namespace: "test-namespace",
							},
						},
					},
				},
				Status: ManagedClusterAddOnStatus{
					Namespace: "test-ns",
					Registrations: []RegistrationConfig{
						{
							Type: KubeClient,
							KubeClient: &KubeClientConfig{
								Subject: KubeClientSubject{
									BaseSubject: BaseSubject{
										User:   "test-user",
										Groups: []string{"test-group"},
									},
								},
							},
						},
					},
				},
			},
			want: &v1alpha1.ManagedClusterAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-addon",
					Namespace: "test-cluster",
				},
				Spec: v1alpha1.ManagedClusterAddOnSpec{
					Configs: []v1alpha1.AddOnConfig{
						{
							ConfigGroupResource: v1alpha1.ConfigGroupResource{
								Group:    "test.group",
								Resource: "testconfigs",
							},
							ConfigReferent: v1alpha1.ConfigReferent{
								Name:      "test-config",
								Namespace: "test-namespace",
							},
						},
					},
				},
				Status: v1alpha1.ManagedClusterAddOnStatus{
					Namespace: "test-ns",
					Registrations: []v1alpha1.RegistrationConfig{
						{
							SignerName: certificates.KubeAPIServerClientSignerName,
							Subject: v1alpha1.Subject{
								User:   "test-user",
								Groups: []string{"test-group"},
							},
						},
					},
				},
			},
			wantErr: false,
		},
		{
			name: "conversion with CSR registration",
			in: &ManagedClusterAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-addon",
					Namespace: "test-cluster",
				},
				Spec: ManagedClusterAddOnSpec{
					Configs: []AddOnConfig{},
				},
				Status: ManagedClusterAddOnStatus{
					Registrations: []RegistrationConfig{
						{
							Type: CustomSigner,
							CustomSigner: &CustomSignerConfig{
								SignerName: "custom.signer.io/custom",
								Subject: Subject{
									BaseSubject: BaseSubject{
										User:   "test-user",
										Groups: []string{"test-group"},
									},
									OrganizationUnits: []string{"test-ou"},
								},
							},
						},
					},
				},
			},
			want: &v1alpha1.ManagedClusterAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-addon",
					Namespace: "test-cluster",
				},
				Spec: v1alpha1.ManagedClusterAddOnSpec{
					Configs: []v1alpha1.AddOnConfig{},
				},
				Status: v1alpha1.ManagedClusterAddOnStatus{
					Registrations: []v1alpha1.RegistrationConfig{
						{
							SignerName: "custom.signer.io/custom",
							Subject: v1alpha1.Subject{
								User:              "test-user",
								Groups:            []string{"test-group"},
								OrganizationUnits: []string{"test-ou"},
							},
						},
					},
				},
			},
			wantErr: false,
		},
		{
			name: "conversion with KubeClient registration and csr driver",
			in: &ManagedClusterAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-addon",
					Namespace: "test-cluster",
				},
				Spec: ManagedClusterAddOnSpec{
					Configs: []AddOnConfig{},
				},
				Status: ManagedClusterAddOnStatus{
					Registrations: []RegistrationConfig{
						{
							Type: KubeClient,
							KubeClient: &KubeClientConfig{
								Subject: KubeClientSubject{
									BaseSubject: BaseSubject{
										User:   "test-user",
										Groups: []string{"test-group"},
									},
								},
								Driver: "csr",
							},
						},
					},
				},
			},
			want: &v1alpha1.ManagedClusterAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-addon",
					Namespace: "test-cluster",
				},
				Spec: v1alpha1.ManagedClusterAddOnSpec{
					Configs: []v1alpha1.AddOnConfig{},
				},
				Status: v1alpha1.ManagedClusterAddOnStatus{
					Registrations: []v1alpha1.RegistrationConfig{
						{
							SignerName: certificates.KubeAPIServerClientSignerName,
							Subject: v1alpha1.Subject{
								User:   "test-user",
								Groups: []string{"test-group"},
							},
						},
					},
					KubeClientDriver: "csr",
				},
			},
			wantErr: false,
		},
		{
			name: "conversion with KubeClient registration and token driver",
			in: &ManagedClusterAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-addon",
					Namespace: "test-cluster",
				},
				Spec: ManagedClusterAddOnSpec{
					Configs: []AddOnConfig{},
				},
				Status: ManagedClusterAddOnStatus{
					Registrations: []RegistrationConfig{
						{
							Type: KubeClient,
							KubeClient: &KubeClientConfig{
								Subject: KubeClientSubject{
									BaseSubject: BaseSubject{
										User:   "test-user",
										Groups: []string{"test-group"},
									},
								},
								Driver: "token",
							},
						},
					},
				},
			},
			want: &v1alpha1.ManagedClusterAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-addon",
					Namespace: "test-cluster",
				},
				Spec: v1alpha1.ManagedClusterAddOnSpec{
					Configs: []v1alpha1.AddOnConfig{},
				},
				Status: v1alpha1.ManagedClusterAddOnStatus{
					Registrations: []v1alpha1.RegistrationConfig{
						{
							SignerName: certificates.KubeAPIServerClientSignerName,
							Subject: v1alpha1.Subject{
								User:   "test-user",
								Groups: []string{"test-group"},
							},
						},
					},
					KubeClientDriver: "token",
				},
			},
			wantErr: false,
		},
		{
			name: "conversion with empty configs",
			in: &ManagedClusterAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-addon",
					Namespace: "test-cluster",
				},
				Spec: ManagedClusterAddOnSpec{
					Configs: []AddOnConfig{},
				},
			},
			want: &v1alpha1.ManagedClusterAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-addon",
					Namespace: "test-cluster",
				},
				Spec: v1alpha1.ManagedClusterAddOnSpec{
					Configs: []v1alpha1.AddOnConfig{},
				},
			},
			wantErr: false,
		},
		{
			name: "conversion with mixed registration types (KubeClient + CustomSigner)",
			in: &ManagedClusterAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-addon",
					Namespace: "test-cluster",
				},
				Spec: ManagedClusterAddOnSpec{
					Configs: []AddOnConfig{},
				},
				Status: ManagedClusterAddOnStatus{
					Registrations: []RegistrationConfig{
						{
							Type: KubeClient,
							KubeClient: &KubeClientConfig{
								Subject: KubeClientSubject{
									BaseSubject: BaseSubject{
										User:   "kube-user",
										Groups: []string{"kube-group"},
									},
								},
								Driver: "csr",
							},
						},
						{
							Type: CustomSigner,
							CustomSigner: &CustomSignerConfig{
								SignerName: "custom.signer.io/custom",
								Subject: Subject{
									BaseSubject: BaseSubject{
										User:   "custom-user",
										Groups: []string{"custom-group"},
									},
								},
							},
						},
					},
				},
			},
			want: &v1alpha1.ManagedClusterAddOn{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-addon",
					Namespace: "test-cluster",
				},
				Spec: v1alpha1.ManagedClusterAddOnSpec{
					Configs: []v1alpha1.AddOnConfig{},
				},
				Status: v1alpha1.ManagedClusterAddOnStatus{
					Registrations: []v1alpha1.RegistrationConfig{
						{
							SignerName: certificates.KubeAPIServerClientSignerName,
							Subject: v1alpha1.Subject{
								User:   "kube-user",
								Groups: []string{"kube-group"},
							},
						},
						{
							SignerName: "custom.signer.io/custom",
							Subject: v1alpha1.Subject{
								User:   "custom-user",
								Groups: []string{"custom-group"},
							},
						},
					},
					KubeClientDriver: "csr",
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := &v1alpha1.ManagedClusterAddOn{}
			err := Convert_v1beta1_ManagedClusterAddOn_To_v1alpha1_ManagedClusterAddOn(tt.in, got, conversion.Scope(nil))
			if (err != nil) != tt.wantErr {
				t.Errorf("Convert_v1beta1_ManagedClusterAddOn_To_v1alpha1_ManagedClusterAddOn() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if got.Name != tt.want.Name {
					t.Errorf("Name = %v, want %v", got.Name, tt.want.Name)
				}
				if got.Namespace != tt.want.Namespace {
					t.Errorf("Namespace = %v, want %v", got.Namespace, tt.want.Namespace)
				}
				if len(got.Spec.Configs) != len(tt.want.Spec.Configs) {
					t.Errorf("Configs length = %v, want %v", len(got.Spec.Configs), len(tt.want.Spec.Configs))
				}
				for i := range got.Spec.Configs {
					if got.Spec.Configs[i].Name != tt.want.Spec.Configs[i].Name {
						t.Errorf("Configs[%d].Name = %v, want %v", i, got.Spec.Configs[i].Name, tt.want.Spec.Configs[i].Name)
					}
				}
				if len(got.Status.Registrations) != len(tt.want.Status.Registrations) {
					t.Errorf("Registrations length = %v, want %v", len(got.Status.Registrations), len(tt.want.Status.Registrations))
				}
				for i := range got.Status.Registrations {
					if got.Status.Registrations[i].SignerName != tt.want.Status.Registrations[i].SignerName {
						t.Errorf("Registrations[%d].SignerName = %v, want %v", i, got.Status.Registrations[i].SignerName, tt.want.Status.Registrations[i].SignerName)
					}
					if got.Status.Registrations[i].Subject.User != tt.want.Status.Registrations[i].Subject.User {
						t.Errorf("Registrations[%d].Subject.User = %v, want %v", i, got.Status.Registrations[i].Subject.User, tt.want.Status.Registrations[i].Subject.User)
					}
					if len(got.Status.Registrations[i].Subject.OrganizationUnits) != len(tt.want.Status.Registrations[i].Subject.OrganizationUnits) {
						t.Errorf("Registrations[%d].Subject.OrganizationUnits length = %v, want %v", i, len(got.Status.Registrations[i].Subject.OrganizationUnits), len(tt.want.Status.Registrations[i].Subject.OrganizationUnits))
					}
				}
				// Check KubeClientDriver at status level instead of in RegistrationConfig
				if got.Status.KubeClientDriver != tt.want.Status.KubeClientDriver {
					t.Errorf("Status.KubeClientDriver = %v, want %v", got.Status.KubeClientDriver, tt.want.Status.KubeClientDriver)
				}
			}
		})
	}
}

// TestNodePlacementConversionRoundTrip guards against node placement being dropped on the way
// through v1alpha1, which is the stored version of addondeploymentconfigs and has no conversion
// webhook: a field that only exists in v1beta1 is silently pruned on write.
func TestNodePlacementConversionRoundTrip(t *testing.T) {
	in := &AddOnDeploymentConfig{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "infra-prefer-config",
			Namespace: "cluster1",
		},
		Spec: AddOnDeploymentConfigSpec{
			NodePlacement: &NodePlacement{
				NodeSelector: map[string]string{"kubernetes.io/os": "linux"},
				Tolerations: []corev1.Toleration{
					{
						Key:      "node-role.kubernetes.io/infra",
						Operator: corev1.TolerationOpExists,
						Effect:   corev1.TaintEffectNoSchedule,
					},
				},
				Affinity: &corev1.Affinity{
					NodeAffinity: &corev1.NodeAffinity{
						PreferredDuringSchedulingIgnoredDuringExecution: []corev1.PreferredSchedulingTerm{
							{
								Weight: 80,
								Preference: corev1.NodeSelectorTerm{
									MatchExpressions: []corev1.NodeSelectorRequirement{
										{
											Key:      "node-role.kubernetes.io/infra",
											Operator: corev1.NodeSelectorOpExists,
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}

	stored := &v1alpha1.AddOnDeploymentConfig{}
	if err := Convert_v1beta1_AddOnDeploymentConfig_To_v1alpha1_AddOnDeploymentConfig(
		in, stored, conversion.Scope(nil),
	); err != nil {
		t.Fatalf("converting to v1alpha1: %v", err)
	}
	if stored.Spec.NodePlacement.Affinity == nil {
		t.Fatal("affinity was lost converting to v1alpha1")
	}

	got := &AddOnDeploymentConfig{}
	if err := Convert_v1alpha1_AddOnDeploymentConfig_To_v1beta1_AddOnDeploymentConfig(
		stored, got, conversion.Scope(nil),
	); err != nil {
		t.Fatalf("converting back to v1beta1: %v", err)
	}
	if !reflect.DeepEqual(got.Spec.NodePlacement, in.Spec.NodePlacement) {
		t.Errorf("node placement after round trip = %+v, want %+v", got.Spec.NodePlacement, in.Spec.NodePlacement)
	}
}
