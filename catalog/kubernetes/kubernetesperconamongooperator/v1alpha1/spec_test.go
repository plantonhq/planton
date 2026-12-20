package kubernetesperconamongooperatorv1alpha1

import (
	"testing"

	"buf.build/go/protovalidate"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	kubernetes "github.com/plantonhq/planton/catalog/kubernetes"
	"github.com/plantonhq/planton/shared"
	"github.com/plantonhq/planton/shared/catalogkind"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
)

func TestKubernetesPerconaMongoOperator(t *testing.T) {
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "KubernetesPerconaMongoOperator Suite")
}

func int32Ptr(i int32) *int32    { return &i }
func int64Ptr(i int64) *int64    { return &i }
func boolPtr(b bool) *bool       { return &b }
func stringPtr(s string) *string { return &s }

func literal(value string) *foreignkeyv1.StringValueOrRef {
	return &foreignkeyv1.StringValueOrRef{
		LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: value},
	}
}

func valueFrom(kind catalogkind.CatalogKind, name, fieldPath string) *foreignkeyv1.StringValueOrRef {
	return &foreignkeyv1.StringValueOrRef{
		LiteralOrRef: &foreignkeyv1.StringValueOrRef_ValueFrom{
			ValueFrom: &foreignkeyv1.ValueFromRef{
				Kind:      kind,
				Name:      name,
				FieldPath: fieldPath,
			},
		},
	}
}

var _ = ginkgo.Describe("KubernetesPerconaMongoOperator Validation Tests", func() {
	var input *KubernetesPerconaMongoOperator

	ginkgo.BeforeEach(func() {
		input = &KubernetesPerconaMongoOperator{
			ApiVersion: "kubernetes.planton.dev/v1alpha1",
			Kind:       "KubernetesPerconaMongoOperator",
			Metadata: &shared.CatalogObjectMetadata{
				Name: "test-psmdb-operator",
			},
			Spec: &KubernetesPerconaMongoOperatorSpec{
				Namespace: literal("mongodb-operator"),
			},
		}
	})

	ginkgo.Describe("When valid input is passed", func() {
		ginkgo.It("minimal spec should not return a validation error (every optional block omitted)", func() {
			gomega.Expect(protovalidate.Validate(input)).To(gomega.BeNil())
		})

		ginkgo.It("namespace as a reference should be valid", func() {
			input.Spec.Namespace = valueFrom(catalogkind.CatalogKind_KubernetesNamespace, "mongodb-operator", "spec.name")
			gomega.Expect(protovalidate.Validate(input)).To(gomega.BeNil())
		})

		ginkgo.It("one replica should be valid (gte 1 boundary)", func() {
			input.Spec.Replicas = int32Ptr(1)
			gomega.Expect(protovalidate.Validate(input)).To(gomega.BeNil())
		})

		ginkgo.It("cluster-wide watch without namespaces should be valid (cluster_wide_xor_namespaces)", func() {
			input.Spec.Watch = &KubernetesPerconaMongoOperatorWatch{ClusterWide: true}
			gomega.Expect(protovalidate.Validate(input)).To(gomega.BeNil())
		})

		ginkgo.It("a fenced namespace list without cluster_wide should be valid (cluster_wide_xor_namespaces)", func() {
			input.Spec.Watch = &KubernetesPerconaMongoOperatorWatch{
				Namespaces: []*foreignkeyv1.StringValueOrRef{
					literal("databases"),
					valueFrom(catalogkind.CatalogKind_KubernetesNamespace, "staging", "spec.name"),
				},
			}
			gomega.Expect(protovalidate.Validate(input)).To(gomega.BeNil())
		})

		ginkgo.It("an empty watch block should be valid (own-namespace posture)", func() {
			input.Spec.Watch = &KubernetesPerconaMongoOperatorWatch{}
			gomega.Expect(protovalidate.Validate(input)).To(gomega.BeNil())
		})

		ginkgo.It("each allowed log level should be valid (level_enum)", func() {
			for _, level := range []string{"DEBUG", "INFO", "ERROR"} {
				input.Spec.Log = &KubernetesPerconaMongoOperatorLog{
					Structured: true,
					Level:      stringPtr(level),
				}
				gomega.Expect(protovalidate.Validate(input)).To(gomega.BeNil())
			}
		})

		ginkgo.It("full-surface spec with every block populated should be valid", func() {
			input.Spec = &KubernetesPerconaMongoOperatorSpec{
				Namespace:               literal("mongodb-operator"),
				CreateNamespace:         true,
				ChartVersion:            stringPtr("1.24.0"),
				Replicas:                int32Ptr(2),
				Watch:                   &KubernetesPerconaMongoOperatorWatch{ClusterWide: true},
				MaxConcurrentReconciles: int32Ptr(4),
				Log: &KubernetesPerconaMongoOperatorLog{
					Structured: true,
					Level:      stringPtr("INFO"),
				},
				DisableTelemetry: true,
				Resources: &kubernetes.KubernetesCoreV1ApiResourceRequirements{
					Requests: map[string]string{"cpu": "100m", "memory": "128Mi"},
					Limits:   map[string]string{"cpu": "500m", "memory": "512Mi"},
				},
				NodeSelector: map[string]string{"workload": "operators"},
				Tolerations: []*kubernetes.KubernetesCoreV1ApiToleration{
					{Key: "dedicated", Operator: stringPtr("Equal"), Value: "operators", Effect: stringPtr("NoSchedule")},
				},
				ImagePullSecrets: []*kubernetes.KubernetesCoreV1ApiLocalObjectReference{{Name: literal("registry-pull")}},
				Image: &KubernetesPerconaMongoOperatorImage{
					Repository: "my-mirror.example.com/percona-server-mongodb-operator",
					Tag:        "1.24.0",
					PullPolicy: "IfNotPresent",
				},
				Crds: &KubernetesPerconaMongoOperatorCrds{Install: boolPtr(true), KeepOnUninstall: boolPtr(true)},
				WorkloadIdentity: &kubernetes.KubernetesWorkloadIdentity{
					Provider: &kubernetes.KubernetesWorkloadIdentity_Gke{Gke: &kubernetes.KubernetesWorkloadIdentityGke{
						ServiceAccountEmail: literal("psmdb-operator@acme.iam.gserviceaccount.com"),
					}},
				},
				ServiceAccount: &KubernetesPerconaMongoOperatorServiceAccount{Create: boolPtr(true), Annotations: map[string]string{"team": "data"}},
				Rbac:           &KubernetesPerconaMongoOperatorRbac{Create: boolPtr(true)},
				Annotations:    map[string]string{"team": "data"},
				Labels:         map[string]string{"tier": "operators"},
				PodAnnotations: map[string]string{"team": "data"},
				PodLabels:      map[string]string{"tier": "operators"},
				PodSecurityContext: &kubernetes.KubernetesCoreV1ApiPodSecurityContext{
					RunAsNonRoot:   boolPtr(true),
					RunAsUser:      int64Ptr(1001),
					FsGroup:        int64Ptr(1001),
					SeccompProfile: &kubernetes.KubernetesCoreV1ApiSeccompProfile{Type: "RuntimeDefault"},
				},
				SecurityContext: &kubernetes.KubernetesCoreV1ApiSecurityContext{
					AllowPrivilegeEscalation: boolPtr(false),
					ReadOnlyRootFilesystem:   boolPtr(true),
					Capabilities:             &kubernetes.KubernetesCoreV1ApiCapabilities{Drop: []string{"ALL"}},
				},
				Affinity: &kubernetes.KubernetesCoreV1ApiAffinity{
					PodAntiAffinity: &kubernetes.KubernetesCoreV1ApiPodAntiAffinity{
						PreferredDuringSchedulingIgnoredDuringExecution: []*kubernetes.KubernetesCoreV1ApiWeightedPodAffinityTerm{{
							Weight: int32Ptr(100),
							PodAffinityTerm: &kubernetes.KubernetesCoreV1ApiPodAffinityTerm{
								TopologyKey:   "kubernetes.io/hostname",
								LabelSelector: &kubernetes.KubernetesCoreV1ApiLabelSelector{MatchLabels: map[string]string{"app.kubernetes.io/name": "psmdb-operator"}},
							},
						}},
					},
				},
				HostAliases: []*kubernetes.KubernetesCoreV1ApiHostAlias{{Ip: "10.10.0.2", Hostnames: []string{"minio.internal"}}},
				LivenessProbe: &KubernetesPerconaMongoOperatorProbe{
					InitialDelaySeconds: int32Ptr(10), PeriodSeconds: int32Ptr(20), TimeoutSeconds: int32Ptr(5),
					SuccessThreshold: int32Ptr(1), FailureThreshold: int32Ptr(6), TerminationGracePeriodSeconds: int64Ptr(30),
				},
				ReadinessProbe: &KubernetesPerconaMongoOperatorProbe{PeriodSeconds: int32Ptr(10), FailureThreshold: int32Ptr(3)},
				Env: &KubernetesPerconaMongoOperatorEnv{
					ResyncPeriod: "10s", ReconcileInterval: "5s", BackupReconcileInterval: "1m30s", RestoreReconcileInterval: "500ms",
				},
				PodDisruptionBudget:  &KubernetesPerconaMongoOperatorPodDisruptionBudget{Enabled: true, MaxUnavailable: "1"},
				RevisionHistoryLimit: int32Ptr(5),
				HelmValues:           "podAnnotations:\n  owner: platform\n",
			}
			gomega.Expect(protovalidate.Validate(input)).To(gomega.BeNil())
		})

		ginkgo.It("cert_manager_namespace on a namespace-scoped operator should be valid", func() {
			input.Spec.Watch = &KubernetesPerconaMongoOperatorWatch{Namespaces: []*foreignkeyv1.StringValueOrRef{literal("databases")}}
			input.Spec.CertManagerNamespace = stringPtr("cert-manager")
			gomega.Expect(protovalidate.Validate(input)).To(gomega.BeNil())
		})

		ginkgo.It("a percentage disruption budget should be valid (min_available_form)", func() {
			input.Spec.PodDisruptionBudget = &KubernetesPerconaMongoOperatorPodDisruptionBudget{Enabled: true, MinAvailable: "50%"}
			gomega.Expect(protovalidate.Validate(input)).To(gomega.BeNil())
		})

		ginkgo.It("a brought ServiceAccount without an identity should be valid", func() {
			input.Spec.ServiceAccount = &KubernetesPerconaMongoOperatorServiceAccount{Create: boolPtr(false)}
			gomega.Expect(protovalidate.Validate(input)).To(gomega.BeNil())
		})
	})

	ginkgo.Describe("When invalid input is passed", func() {
		ginkgo.It("missing namespace should fail (required)", func() {
			input.Spec.Namespace = nil
			gomega.Expect(protovalidate.Validate(input)).ToNot(gomega.BeNil())
		})

		ginkgo.It("zero replicas should fail (gte 1)", func() {
			input.Spec.Replicas = int32Ptr(0)
			gomega.Expect(protovalidate.Validate(input)).ToNot(gomega.BeNil())
		})

		ginkgo.It("zero max_concurrent_reconciles should fail (gte 1)", func() {
			input.Spec.MaxConcurrentReconciles = int32Ptr(0)
			gomega.Expect(protovalidate.Validate(input)).ToNot(gomega.BeNil())
		})

		ginkgo.It("cluster_wide combined with namespaces should fail (cluster_wide_xor_namespaces)", func() {
			input.Spec.Watch = &KubernetesPerconaMongoOperatorWatch{
				ClusterWide: true,
				Namespaces:  []*foreignkeyv1.StringValueOrRef{literal("databases")},
			}
			gomega.Expect(protovalidate.Validate(input)).ToNot(gomega.BeNil())
		})

		ginkgo.It("unknown log level should fail (level_enum)", func() {
			input.Spec.Log = &KubernetesPerconaMongoOperatorLog{Level: stringPtr("WARN")}
			gomega.Expect(protovalidate.Validate(input)).ToNot(gomega.BeNil())
		})

		ginkgo.It("cert_manager_namespace beside a cluster-wide watch should fail with the remedy", func() {
			input.Spec.Watch = &KubernetesPerconaMongoOperatorWatch{ClusterWide: true}
			input.Spec.CertManagerNamespace = stringPtr("cert-manager")
			err := protovalidate.Validate(input)
			gomega.Expect(err).ToNot(gomega.BeNil())
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("has no effect on a cluster-wide operator"))
		})

		ginkgo.It("workload_identity on a brought ServiceAccount should fail and name the KubernetesServiceAccount route", func() {
			input.Spec.ServiceAccount = &KubernetesPerconaMongoOperatorServiceAccount{Create: boolPtr(false)}
			input.Spec.WorkloadIdentity = &kubernetes.KubernetesWorkloadIdentity{
				Provider: &kubernetes.KubernetesWorkloadIdentity_Gke{Gke: &kubernetes.KubernetesWorkloadIdentityGke{
					ServiceAccountEmail: literal("psmdb-operator@acme.iam.gserviceaccount.com"),
				}},
			}
			err := protovalidate.Validate(input)
			gomega.Expect(err).ToNot(gomega.BeNil())
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("KubernetesServiceAccount"))
		})

		ginkgo.It("an unknown pull policy should fail (pull_policy_enum)", func() {
			input.Spec.Image = &KubernetesPerconaMongoOperatorImage{PullPolicy: "Sometimes"}
			gomega.Expect(protovalidate.Validate(input)).ToNot(gomega.BeNil())
		})

		ginkgo.It("a reconcile interval that is not a Go duration should fail", func() {
			for _, env := range []*KubernetesPerconaMongoOperatorEnv{
				{ResyncPeriod: "5"},
				{ReconcileInterval: "five seconds"},
				{BackupReconcileInterval: "1d"},
				{RestoreReconcileInterval: "-5s"},
			} {
				input.Spec.Env = env
				gomega.Expect(protovalidate.Validate(input)).ToNot(gomega.BeNil())
			}
		})

		ginkgo.It("a disruption budget with both bounds should fail (one_bound)", func() {
			input.Spec.PodDisruptionBudget = &KubernetesPerconaMongoOperatorPodDisruptionBudget{Enabled: true, MinAvailable: "1", MaxUnavailable: "1"}
			err := protovalidate.Validate(input)
			gomega.Expect(err).ToNot(gomega.BeNil())
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("not both"))
		})

		ginkgo.It("a disruption bound that is neither a count nor a percentage should fail", func() {
			input.Spec.PodDisruptionBudget = &KubernetesPerconaMongoOperatorPodDisruptionBudget{Enabled: true, MaxUnavailable: "half"}
			gomega.Expect(protovalidate.Validate(input)).ToNot(gomega.BeNil())
		})

		ginkgo.It("a probe period of zero should fail (gte 1)", func() {
			input.Spec.LivenessProbe = &KubernetesPerconaMongoOperatorProbe{PeriodSeconds: int32Ptr(0)}
			gomega.Expect(protovalidate.Validate(input)).ToNot(gomega.BeNil())
		})

		ginkgo.It("a negative revision history limit should fail (gte 0)", func() {
			input.Spec.RevisionHistoryLimit = int32Ptr(-1)
			gomega.Expect(protovalidate.Validate(input)).ToNot(gomega.BeNil())
		})

		ginkgo.It("an image pull secret without a name should fail (required)", func() {
			input.Spec.ImagePullSecrets = []*kubernetes.KubernetesCoreV1ApiLocalObjectReference{{}}
			gomega.Expect(protovalidate.Validate(input)).ToNot(gomega.BeNil())
		})
	})
})
