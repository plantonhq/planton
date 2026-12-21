package kubernetescronjobv1alpha1

import (
	"testing"

	"buf.build/go/protovalidate"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	kubernetes "github.com/plantonhq/planton/catalog/kubernetes"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
	"google.golang.org/protobuf/proto"
)

func literal(value string) *foreignkeyv1.StringValueOrRef {
	return &foreignkeyv1.StringValueOrRef{
		LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: value},
	}
}

func validContainer() *kubernetes.WorkloadContainer {
	return &kubernetes.WorkloadContainer{
		Image: &kubernetes.WorkloadContainerImage{
			Repo: "ghcr.io/acme/backup",
			Tag:  "v1.2.0",
		},
	}
}

func validJobTemplate() *KubernetesCronJobJobTemplate {
	return &KubernetesCronJobJobTemplate{
		Container: &KubernetesCronJobContainer{
			App: validContainer(),
		},
	}
}

func validSpec() *KubernetesCronJobSpec {
	return &KubernetesCronJobSpec{
		Namespace:   literal("ops"),
		Schedule:    "0 3 * * *",
		JobTemplate: validJobTemplate(),
	}
}

func TestKubernetesCronJobSpec(t *testing.T) {
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "KubernetesCronJobSpec Validation Suite")
}

var _ = ginkgo.Describe("KubernetesCronJobSpec validations", func() {

	ginkgo.Context("When valid specs are provided", func() {

		ginkgo.It("accepts a minimal spec with namespace, schedule, and job template", func() {
			err := protovalidate.Validate(validSpec())
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts a full-featured scheduled backup with policies, sidecars, and scheduling", func() {
			app := validContainer()
			app.Name = "backup"
			spec := &KubernetesCronJobSpec{
				Namespace:                  literal("ops"),
				CreateNamespace:            true,
				Schedule:                   "0 9 * * 1-5",
				TimeZone:                   proto.String("America/New_York"),
				StartingDeadlineSeconds:    proto.Int64(300),
				ConcurrencyPolicy:          proto.String("Forbid"),
				SuccessfulJobsHistoryLimit: proto.Int32(3),
				FailedJobsHistoryLimit:     proto.Int32(1),
				JobTemplate: &KubernetesCronJobJobTemplate{
					Container: &KubernetesCronJobContainer{
						App: app,
						Sidecars: []*kubernetes.WorkloadContainer{
							{
								Name: "log-shipper",
								Image: &kubernetes.WorkloadContainerImage{
									Repo: "ghcr.io/acme/fluent-bit",
									Tag:  "2.2.0",
								},
							},
						},
					},
					Pod: &kubernetes.WorkloadPod{
						ServiceAccount: literal("backup-identity"),
						NodeSelector:   map[string]string{"workload-tier": "batch"},
						TopologySpreadConstraints: []*kubernetes.KubernetesCoreV1ApiTopologySpreadConstraint{
							{
								MaxSkew:           proto.Int32(1),
								TopologyKey:       "topology.kubernetes.io/zone",
								WhenUnsatisfiable: "DoNotSchedule",
								LabelSelector:     &kubernetes.KubernetesCoreV1ApiLabelSelector{MatchLabels: map[string]string{"app": "nightly-backup"}},
							},
						},
					},
					Parallelism:             proto.Int32(2),
					Completions:             proto.Int32(4),
					CompletionMode:          proto.String("Indexed"),
					BackoffLimit:            proto.Int32(3),
					ActiveDeadlineSeconds:   proto.Int64(1800),
					TtlSecondsAfterFinished: proto.Int32(3600),
					RestartPolicy:           proto.String("Never"),
					PodFailurePolicy: &KubernetesCronJobPodFailurePolicy{
						Rules: []*KubernetesCronJobPodFailurePolicyRule{
							{
								Action: "FailJob",
								OnExitCodes: &KubernetesCronJobPodFailurePolicyOnExitCodes{
									Operator: "In",
									Values:   []int32{42},
								},
							},
						},
					},
					SuccessPolicy: &KubernetesCronJobSuccessPolicy{
						Rules: []*KubernetesCronJobSuccessPolicyRule{
							{SucceededIndexes: "0"},
						},
					},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts a step-interval schedule", func() {
			spec := validSpec()
			spec.Schedule = "*/15 * * * *"
			err := protovalidate.Validate(spec)
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts the Allow and Replace concurrency policies", func() {
			spec := validSpec()
			spec.ConcurrencyPolicy = proto.String("Allow")
			gomega.Expect(protovalidate.Validate(spec)).To(gomega.BeNil())

			spec.ConcurrencyPolicy = proto.String("Replace")
			gomega.Expect(protovalidate.Validate(spec)).To(gomega.BeNil())
		})

		ginkgo.It("accepts zero history limits", func() {
			spec := validSpec()
			spec.SuccessfulJobsHistoryLimit = proto.Int32(0)
			spec.FailedJobsHistoryLimit = proto.Int32(0)
			err := protovalidate.Validate(spec)
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts a suspended cron job", func() {
			spec := validSpec()
			spec.Suspend = true
			err := protovalidate.Validate(spec)
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts an init container with restartPolicy Always (a native sidecar)", func() {
			spec := validSpec()
			spec.JobTemplate.Pod = &kubernetes.WorkloadPod{InitContainers: []*kubernetes.WorkloadContainer{{
				Name:          "proxy",
				Image:         &kubernetes.WorkloadContainerImage{Repo: "ghcr.io/acme/proxy", Tag: "1.0.0"},
				RestartPolicy: proto.String("Always"),
			}}}
			gomega.Expect(protovalidate.Validate(spec)).To(gomega.Succeed())
		})

		ginkgo.It("accepts the OnFailure restart policy in the job template", func() {
			spec := validSpec()
			spec.JobTemplate.RestartPolicy = proto.String("OnFailure")
			err := protovalidate.Validate(spec)
			gomega.Expect(err).To(gomega.BeNil())
		})
	})

	ginkgo.Context("When invalid specs are provided", func() {

		ginkgo.It("rejects a spec without a namespace", func() {
			spec := validSpec()
			spec.Namespace = nil
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a spec without a schedule", func() {
			spec := validSpec()
			spec.Schedule = ""
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a schedule that is not a cron expression", func() {
			spec := validSpec()
			spec.Schedule = "not-a-cron"
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a 4-field cron schedule", func() {
			spec := validSpec()
			spec.Schedule = "0 3 * *"
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a spec without a job template", func() {
			spec := validSpec()
			spec.JobTemplate = nil
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a job template without a container", func() {
			spec := validSpec()
			spec.JobTemplate = &KubernetesCronJobJobTemplate{}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a container group without an app container", func() {
			spec := validSpec()
			spec.JobTemplate.Container = &KubernetesCronJobContainer{}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an app image without a tag", func() {
			spec := validSpec()
			spec.JobTemplate.Container.App.Image = &kubernetes.WorkloadContainerImage{Repo: "ghcr.io/acme/backup"}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an unnamed sidecar in the job template", func() {
			spec := validSpec()
			spec.JobTemplate.Container.Sidecars = []*kubernetes.WorkloadContainer{
				{
					Image: &kubernetes.WorkloadContainerImage{Repo: "busybox", Tag: "1.36"},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an unknown concurrency policy", func() {
			spec := validSpec()
			spec.ConcurrencyPolicy = proto.String("Queue")
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a negative successful jobs history limit", func() {
			spec := validSpec()
			spec.SuccessfulJobsHistoryLimit = proto.Int32(-1)
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a negative failed jobs history limit", func() {
			spec := validSpec()
			spec.FailedJobsHistoryLimit = proto.Int32(-1)
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a starting deadline below 1 second", func() {
			spec := validSpec()
			spec.StartingDeadlineSeconds = proto.Int64(0)
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an unknown completion mode in the job template", func() {
			spec := validSpec()
			spec.JobTemplate.CompletionMode = proto.String("Partitioned")
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects the Always restart policy in the job template", func() {
			spec := validSpec()
			spec.JobTemplate.RestartPolicy = proto.String("Always")
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a job template active deadline below 1 second", func() {
			spec := validSpec()
			spec.JobTemplate.ActiveDeadlineSeconds = proto.Int64(0)
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a pod failure policy rule with both triggers set", func() {
			spec := validSpec()
			spec.JobTemplate.PodFailurePolicy = &KubernetesCronJobPodFailurePolicy{
				Rules: []*KubernetesCronJobPodFailurePolicyRule{
					{
						Action: "FailJob",
						OnExitCodes: &KubernetesCronJobPodFailurePolicyOnExitCodes{
							Operator: "In",
							Values:   []int32{42},
						},
						OnPodConditions: []*KubernetesCronJobPodFailurePolicyOnPodCondition{
							{Type: "DisruptionTarget"},
						},
					},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a pod failure policy rule with an unknown action", func() {
			spec := validSpec()
			spec.JobTemplate.PodFailurePolicy = &KubernetesCronJobPodFailurePolicy{
				Rules: []*KubernetesCronJobPodFailurePolicyRule{
					{
						Action: "Retry",
						OnExitCodes: &KubernetesCronJobPodFailurePolicyOnExitCodes{
							Operator: "In",
							Values:   []int32{42},
						},
					},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an on_exit_codes trigger with no values", func() {
			spec := validSpec()
			spec.JobTemplate.PodFailurePolicy = &KubernetesCronJobPodFailurePolicy{
				Rules: []*KubernetesCronJobPodFailurePolicyRule{
					{
						Action: "FailJob",
						OnExitCodes: &KubernetesCronJobPodFailurePolicyOnExitCodes{
							Operator: "In",
						},
					},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a success policy rule with neither criterion", func() {
			spec := validSpec()
			spec.JobTemplate.SuccessPolicy = &KubernetesCronJobSuccessPolicy{
				Rules: []*KubernetesCronJobSuccessPolicyRule{
					{},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects malformed succeeded_indexes in the job template", func() {
			spec := validSpec()
			spec.JobTemplate.SuccessPolicy = &KubernetesCronJobSuccessPolicy{
				Rules: []*KubernetesCronJobSuccessPolicyRule{
					{SucceededIndexes: "a-b"},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a topology spread constraint with an unknown whenUnsatisfiable", func() {
			spec := validSpec()
			spec.JobTemplate.Pod = &kubernetes.WorkloadPod{
				TopologySpreadConstraints: []*kubernetes.KubernetesCoreV1ApiTopologySpreadConstraint{
					{MaxSkew: proto.Int32(1), TopologyKey: "topology.kubernetes.io/zone", WhenUnsatisfiable: "Ignore"},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a topology spread constraint without max_skew", func() {
			spec := validSpec()
			spec.JobTemplate.Pod = &kubernetes.WorkloadPod{
				TopologySpreadConstraints: []*kubernetes.KubernetesCoreV1ApiTopologySpreadConstraint{
					{TopologyKey: "topology.kubernetes.io/zone", WhenUnsatisfiable: "DoNotSchedule"},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})
	})
})

// Secrets reach the pod one way for the whole workload: through external-secrets
// every secret names where it lives, and as a Kubernetes Secret none does.
var _ = ginkgo.Describe("KubernetesCronJobSpec secret delivery", func() {
	external := func() *kubernetes.WorkloadPod {
		return &kubernetes.WorkloadPod{SecretDelivery: &kubernetes.WorkloadSecretDelivery{
			Method: &kubernetes.WorkloadSecretDelivery_ExternalSecret{ExternalSecret: &kubernetes.WorkloadSecretDeliveryExternalSecret{
				Store: &kubernetes.KubernetesExternalSecretStoreRef{StoreType: &kubernetes.KubernetesExternalSecretStoreRef_ClusterSecretStore{
					ClusterSecretStore: &kubernetes.KubernetesExternalSecretClusterSecretStoreRef{Name: literal("vault")},
				}},
			}},
		}}
	}
	withSecret := func(pod *kubernetes.WorkloadPod, secret *kubernetes.SecretEnvVar) *KubernetesCronJobSpec {
		spec := validSpec()
		spec.JobTemplate.Pod = pod
		spec.JobTemplate.Container.App.Env = &kubernetes.ContainerEnv{Secrets: []*kubernetes.SecretEnvVar{secret}}
		return spec
	}
	located := &kubernetes.SecretEnvVar{Name: "API_KEY", Source: &kubernetes.SecretEnvVar_RemoteRef{RemoteRef: &kubernetes.SecretEnvRemoteRef{Key: "planton--acme--api-key"}}}
	reference := &kubernetes.SecretEnvVar{Name: "API_KEY", Source: &kubernetes.SecretEnvVar_Value{Value: "$secret/@prod/api-key"}}
	literalValue := &kubernetes.SecretEnvVar{Name: "API_KEY", Source: &kubernetes.SecretEnvVar_Value{Value: "s3cr3t"}}
	output := &kubernetes.SecretEnvVar{Name: "API_KEY", Source: &kubernetes.SecretEnvVar_ValueFrom{ValueFrom: &foreignkeyv1.ValueFromRef{Kind: 0, Name: "db", FieldPath: "status.outputs.password"}}}

	ginkgo.It("accepts a located secret and a $secret/ reference through external-secrets", func() {
		gomega.Expect(protovalidate.Validate(withSecret(external(), located))).To(gomega.Succeed())
		gomega.Expect(protovalidate.Validate(withSecret(external(), reference))).To(gomega.Succeed())
	})

	ginkgo.It("refuses a literal or another resource's output through external-secrets", func() {
		gomega.Expect(protovalidate.Validate(withSecret(external(), literalValue))).To(gomega.MatchError(gomega.ContainSubstring("would land in the ExternalSecret in plain text")))
		gomega.Expect(protovalidate.Validate(withSecret(external(), output))).To(gomega.MatchError(gomega.ContainSubstring("would land in the ExternalSecret in plain text")))
	})

	ginkgo.It("refuses a located secret when the module writes the Secret", func() {
		gomega.Expect(protovalidate.Validate(withSecret(nil, located))).To(gomega.MatchError(gomega.ContainSubstring("needs pod.secretDelivery.externalSecret")))
	})

	ginkgo.It("needs the store external-secrets reads from", func() {
		pod := external()
		pod.SecretDelivery.GetExternalSecret().Store = nil
		gomega.Expect(protovalidate.Validate(withSecret(pod, located))).NotTo(gomega.Succeed())
	})
})
