package kubernetesjobv1alpha1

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
			Repo: "ghcr.io/acme/migrator",
			Tag:  "v3.0.1",
		},
	}
}

func validSpec() *KubernetesJobSpec {
	return &KubernetesJobSpec{
		Namespace: literal("batch"),
		Container: &KubernetesJobContainer{
			App: validContainer(),
		},
	}
}

func TestKubernetesJobSpec(t *testing.T) {
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "KubernetesJobSpec Validation Suite")
}

var _ = ginkgo.Describe("KubernetesJobSpec validations", func() {

	ginkgo.Context("When valid specs are provided", func() {

		ginkgo.It("accepts a minimal spec with namespace and app container", func() {
			err := protovalidate.Validate(validSpec())
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts a full-featured indexed batch job with policies, sidecars, and scheduling", func() {
			app := validContainer()
			app.Name = "worker"
			spec := &KubernetesJobSpec{
				Namespace:       literal("batch"),
				CreateNamespace: true,
				Container: &KubernetesJobContainer{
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
					ServiceAccount: literal("batch-identity"),
					NodeSelector:   map[string]string{"workload-tier": "batch"},
				},
				Parallelism:             proto.Int32(4),
				Completions:             proto.Int32(8),
				CompletionMode:          proto.String("Indexed"),
				BackoffLimit:            proto.Int32(3),
				BackoffLimitPerIndex:    proto.Uint32(2),
				MaxFailedIndexes:        proto.Uint32(1),
				ActiveDeadlineSeconds:   proto.Int64(3600),
				TtlSecondsAfterFinished: proto.Int32(86400),
				RestartPolicy:           proto.String("Never"),
				PodFailurePolicy: &KubernetesJobPodFailurePolicy{
					Rules: []*KubernetesJobPodFailurePolicyRule{
						{
							Action: "FailJob",
							OnExitCodes: &KubernetesJobPodFailurePolicyOnExitCodes{
								ContainerName: "worker",
								Operator:      "In",
								Values:        []int32{42},
							},
						},
						{
							Action: "Ignore",
							OnPodConditions: []*KubernetesJobPodFailurePolicyOnPodCondition{
								{Type: "DisruptionTarget", Status: proto.String("True")},
							},
						},
					},
				},
				SuccessPolicy: &KubernetesJobSuccessPolicy{
					Rules: []*KubernetesJobSuccessPolicyRule{
						{
							SucceededIndexes: "0-2,4",
							SucceededCount:   proto.Int32(3),
						},
					},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts an init container with restartPolicy Always (a native sidecar)", func() {
			spec := validSpec()
			spec.Pod = &kubernetes.WorkloadPod{InitContainers: []*kubernetes.WorkloadContainer{{
				Name:          "proxy",
				Image:         &kubernetes.WorkloadContainerImage{Repo: "ghcr.io/acme/proxy", Tag: "1.0.0"},
				RestartPolicy: proto.String("Always"),
			}}}
			gomega.Expect(protovalidate.Validate(spec)).To(gomega.Succeed())
		})

		ginkgo.It("accepts the OnFailure restart policy", func() {
			spec := validSpec()
			spec.RestartPolicy = proto.String("OnFailure")
			err := protovalidate.Validate(spec)
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts the NonIndexed completion mode", func() {
			spec := validSpec()
			spec.CompletionMode = proto.String("NonIndexed")
			err := protovalidate.Validate(spec)
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts a pod failure policy rule with the NotIn exit-code operator", func() {
			spec := validSpec()
			spec.PodFailurePolicy = &KubernetesJobPodFailurePolicy{
				Rules: []*KubernetesJobPodFailurePolicyRule{
					{
						Action: "Count",
						OnExitCodes: &KubernetesJobPodFailurePolicyOnExitCodes{
							Operator: "NotIn",
							Values:   []int32{143},
						},
					},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts a success policy rule with only a succeeded count", func() {
			spec := validSpec()
			spec.SuccessPolicy = &KubernetesJobSuccessPolicy{
				Rules: []*KubernetesJobSuccessPolicyRule{
					{SucceededCount: proto.Int32(1)},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts a success policy rule with only a single succeeded index", func() {
			spec := validSpec()
			spec.SuccessPolicy = &KubernetesJobSuccessPolicy{
				Rules: []*KubernetesJobSuccessPolicyRule{
					{SucceededIndexes: "0"},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts a suspended job", func() {
			spec := validSpec()
			spec.Suspend = true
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

		ginkgo.It("rejects a spec without a container", func() {
			spec := validSpec()
			spec.Container = nil
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a container group without an app container", func() {
			spec := validSpec()
			spec.Container = &KubernetesJobContainer{}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an app image without a repo", func() {
			spec := validSpec()
			spec.Container.App.Image = &kubernetes.WorkloadContainerImage{Tag: "v3.0.1"}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an unnamed sidecar", func() {
			spec := validSpec()
			spec.Container.Sidecars = []*kubernetes.WorkloadContainer{
				{
					Image: &kubernetes.WorkloadContainerImage{Repo: "busybox", Tag: "1.36"},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an unknown completion mode", func() {
			spec := validSpec()
			spec.CompletionMode = proto.String("Partitioned")
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects the Always restart policy", func() {
			spec := validSpec()
			spec.RestartPolicy = proto.String("Always")
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a negative parallelism", func() {
			spec := validSpec()
			spec.Parallelism = proto.Int32(-1)
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a negative backoff limit", func() {
			spec := validSpec()
			spec.BackoffLimit = proto.Int32(-1)
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an active deadline below 1 second", func() {
			spec := validSpec()
			spec.ActiveDeadlineSeconds = proto.Int64(0)
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a negative ttl_seconds_after_finished", func() {
			spec := validSpec()
			spec.TtlSecondsAfterFinished = proto.Int32(-1)
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a pod failure policy with no rules", func() {
			spec := validSpec()
			spec.PodFailurePolicy = &KubernetesJobPodFailurePolicy{}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a pod failure policy rule with an unknown action", func() {
			spec := validSpec()
			spec.PodFailurePolicy = &KubernetesJobPodFailurePolicy{
				Rules: []*KubernetesJobPodFailurePolicyRule{
					{
						Action: "Retry",
						OnExitCodes: &KubernetesJobPodFailurePolicyOnExitCodes{
							Operator: "In",
							Values:   []int32{42},
						},
					},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a pod failure policy rule with no trigger", func() {
			spec := validSpec()
			spec.PodFailurePolicy = &KubernetesJobPodFailurePolicy{
				Rules: []*KubernetesJobPodFailurePolicyRule{
					{Action: "FailJob"},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a pod failure policy rule with both triggers set", func() {
			spec := validSpec()
			spec.PodFailurePolicy = &KubernetesJobPodFailurePolicy{
				Rules: []*KubernetesJobPodFailurePolicyRule{
					{
						Action: "FailJob",
						OnExitCodes: &KubernetesJobPodFailurePolicyOnExitCodes{
							Operator: "In",
							Values:   []int32{42},
						},
						OnPodConditions: []*KubernetesJobPodFailurePolicyOnPodCondition{
							{Type: "DisruptionTarget"},
						},
					},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an on_exit_codes trigger with an unknown operator", func() {
			spec := validSpec()
			spec.PodFailurePolicy = &KubernetesJobPodFailurePolicy{
				Rules: []*KubernetesJobPodFailurePolicyRule{
					{
						Action: "FailJob",
						OnExitCodes: &KubernetesJobPodFailurePolicyOnExitCodes{
							Operator: "Equals",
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
			spec.PodFailurePolicy = &KubernetesJobPodFailurePolicy{
				Rules: []*KubernetesJobPodFailurePolicyRule{
					{
						Action: "FailJob",
						OnExitCodes: &KubernetesJobPodFailurePolicyOnExitCodes{
							Operator: "In",
						},
					},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an on_pod_conditions pattern with an unknown status", func() {
			spec := validSpec()
			spec.PodFailurePolicy = &KubernetesJobPodFailurePolicy{
				Rules: []*KubernetesJobPodFailurePolicyRule{
					{
						Action: "Ignore",
						OnPodConditions: []*KubernetesJobPodFailurePolicyOnPodCondition{
							{Type: "DisruptionTarget", Status: proto.String("Maybe")},
						},
					},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an on_pod_conditions pattern without a type", func() {
			spec := validSpec()
			spec.PodFailurePolicy = &KubernetesJobPodFailurePolicy{
				Rules: []*KubernetesJobPodFailurePolicyRule{
					{
						Action: "Ignore",
						OnPodConditions: []*KubernetesJobPodFailurePolicyOnPodCondition{
							{Status: proto.String("True")},
						},
					},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a success policy with no rules", func() {
			spec := validSpec()
			spec.SuccessPolicy = &KubernetesJobSuccessPolicy{}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a success policy rule with neither criterion", func() {
			spec := validSpec()
			spec.SuccessPolicy = &KubernetesJobSuccessPolicy{
				Rules: []*KubernetesJobSuccessPolicyRule{
					{},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects malformed succeeded_indexes", func() {
			spec := validSpec()
			spec.SuccessPolicy = &KubernetesJobSuccessPolicy{
				Rules: []*KubernetesJobSuccessPolicyRule{
					{SucceededIndexes: "0-2,"},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a succeeded count below 1", func() {
			spec := validSpec()
			spec.SuccessPolicy = &KubernetesJobSuccessPolicy{
				Rules: []*KubernetesJobSuccessPolicyRule{
					{SucceededCount: proto.Int32(0)},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})
	})
})

// Secrets reach the pod one way for the whole workload: through external-secrets
// every secret names where it lives, and as a Kubernetes Secret none does.
var _ = ginkgo.Describe("KubernetesJobSpec secret delivery", func() {
	external := func() *kubernetes.WorkloadPod {
		return &kubernetes.WorkloadPod{SecretDelivery: &kubernetes.WorkloadSecretDelivery{
			Method: &kubernetes.WorkloadSecretDelivery_ExternalSecret{ExternalSecret: &kubernetes.WorkloadSecretDeliveryExternalSecret{
				Store: &kubernetes.KubernetesExternalSecretStoreRef{StoreType: &kubernetes.KubernetesExternalSecretStoreRef_ClusterSecretStore{
					ClusterSecretStore: &kubernetes.KubernetesExternalSecretClusterSecretStoreRef{Name: literal("vault")},
				}},
			}},
		}}
	}
	withSecret := func(pod *kubernetes.WorkloadPod, secret *kubernetes.SecretEnvVar) *KubernetesJobSpec {
		spec := validSpec()
		spec.Pod = pod
		spec.Container.App.Env = &kubernetes.ContainerEnv{Secrets: []*kubernetes.SecretEnvVar{secret}}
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
