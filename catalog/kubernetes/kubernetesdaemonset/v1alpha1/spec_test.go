package kubernetesdaemonsetv1alpha1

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
			Repo: "ghcr.io/acme/node-agent",
			Tag:  "v2.1.0",
		},
	}
}

// requiredNodeAffinity is a pod that runs only on nodes matching one node
// selector term, in Kubernetes' own shape.
func requiredNodeAffinity(reqs ...*kubernetes.KubernetesCoreV1ApiNodeSelectorRequirement) *kubernetes.WorkloadPod {
	return &kubernetes.WorkloadPod{Affinity: &kubernetes.KubernetesCoreV1ApiAffinity{
		NodeAffinity: &kubernetes.KubernetesCoreV1ApiNodeAffinity{
			RequiredDuringSchedulingIgnoredDuringExecution: &kubernetes.KubernetesCoreV1ApiNodeSelector{
				NodeSelectorTerms: []*kubernetes.KubernetesCoreV1ApiNodeSelectorTerm{{MatchExpressions: reqs}},
			},
		},
	}}
}

// preferredNodeAffinity is a pod that prefers nodes matching one weighted
// node selector term, in Kubernetes' own shape.
func preferredNodeAffinity(weight *int32, reqs ...*kubernetes.KubernetesCoreV1ApiNodeSelectorRequirement) *kubernetes.WorkloadPod {
	return &kubernetes.WorkloadPod{Affinity: &kubernetes.KubernetesCoreV1ApiAffinity{
		NodeAffinity: &kubernetes.KubernetesCoreV1ApiNodeAffinity{
			PreferredDuringSchedulingIgnoredDuringExecution: []*kubernetes.KubernetesCoreV1ApiPreferredSchedulingTerm{{
				Weight:     weight,
				Preference: &kubernetes.KubernetesCoreV1ApiNodeSelectorTerm{MatchExpressions: reqs},
			}},
		},
	}}
}

// nativeSidecar is an init container with restartPolicy Always: Kubernetes
// starts it before the agent container and keeps it running beside it.
func nativeSidecar() *kubernetes.WorkloadContainer {
	return &kubernetes.WorkloadContainer{
		Name:          "log-forwarder",
		Image:         &kubernetes.WorkloadContainerImage{Repo: "ghcr.io/acme/forwarder", Tag: "1.0.0"},
		RestartPolicy: proto.String("Always"),
	}
}

func validSpec() *KubernetesDaemonSetSpec {
	return &KubernetesDaemonSetSpec{
		Namespace: literal("kube-system"),
		Container: &KubernetesDaemonSetContainer{
			App: validContainer(),
		},
	}
}

func TestKubernetesDaemonSetSpec(t *testing.T) {
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "KubernetesDaemonSetSpec Validation Suite")
}

var _ = ginkgo.Describe("KubernetesDaemonSetSpec validations", func() {

	ginkgo.Context("When valid specs are provided", func() {

		ginkgo.It("accepts a minimal spec with namespace and app container", func() {
			err := protovalidate.Validate(validSpec())
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts a full-featured node agent with host access, sidecars, and scheduling", func() {
			app := validContainer()
			app.Name = "agent"
			app.ImagePullPolicy = proto.String("IfNotPresent")
			app.Ports = []*kubernetes.WorkloadContainerPort{
				{Name: "metrics", ContainerPort: 9100, HostPort: 9100},
			}
			app.SecurityContext = &kubernetes.KubernetesCoreV1ApiSecurityContext{
				Privileged: proto.Bool(true),
			}
			app.ReadinessProbe = &kubernetes.KubernetesCoreV1ApiProbe{
				HttpGet: &kubernetes.KubernetesCoreV1ApiHTTPGetAction{Path: "/healthz", Port: "metrics"},
			}
			app.Resources = &kubernetes.KubernetesCoreV1ApiResourceRequirements{
				Requests: map[string]string{"cpu": "50m", "memory": "64Mi"},
			}
			spec := &KubernetesDaemonSetSpec{
				Namespace:       literal("monitoring"),
				CreateNamespace: true,
				Container: &KubernetesDaemonSetContainer{
					App: app,
					Sidecars: []*kubernetes.WorkloadContainer{
						{
							Name: "config-reloader",
							Image: &kubernetes.WorkloadContainerImage{
								Repo: "ghcr.io/acme/reloader",
								Tag:  "v0.5.0",
							},
						},
					},
				},
				Pod: &kubernetes.WorkloadPod{
					ServiceAccount: literal("node-agent-identity"),
					HostNetwork:    true,
					HostPid:        true,
					DnsPolicy:      proto.String("ClusterFirstWithHostNet"),
					Tolerations: []*kubernetes.KubernetesCoreV1ApiToleration{
						{Key: "node-role.kubernetes.io/control-plane", Operator: proto.String("Exists"), Effect: proto.String("NoSchedule")},
					},
					Affinity: &kubernetes.KubernetesCoreV1ApiAffinity{
						NodeAffinity: &kubernetes.KubernetesCoreV1ApiNodeAffinity{
							RequiredDuringSchedulingIgnoredDuringExecution: &kubernetes.KubernetesCoreV1ApiNodeSelector{
								NodeSelectorTerms: []*kubernetes.KubernetesCoreV1ApiNodeSelectorTerm{{
									MatchExpressions: []*kubernetes.KubernetesCoreV1ApiNodeSelectorRequirement{
										{Key: "kubernetes.io/os", Operator: "In", Values: []string{"linux"}},
									},
								}},
							},
						},
					},
					InitContainers:    []*kubernetes.WorkloadContainer{nativeSidecar()},
					PriorityClassName: literal("system-node-critical"),
				},
				UpdateStrategy: &KubernetesDaemonSetUpdateStrategy{
					Type:           "RollingUpdate",
					MaxUnavailable: "10%",
				},
				MinReadySeconds:      proto.Int32(15),
				RevisionHistoryLimit: proto.Int32(5),
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts the OnDelete update strategy", func() {
			spec := validSpec()
			spec.UpdateStrategy = &KubernetesDaemonSetUpdateStrategy{Type: "OnDelete"}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts a surging rolling update with max_unavailable 0", func() {
			spec := validSpec()
			spec.UpdateStrategy = &KubernetesDaemonSetUpdateStrategy{
				Type:           "RollingUpdate",
				MaxUnavailable: "0",
				MaxSurge:       "1",
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts a node affinity requirement using Exists with no values", func() {
			spec := validSpec()
			spec.Pod = requiredNodeAffinity(&kubernetes.KubernetesCoreV1ApiNodeSelectorRequirement{Key: "node.kubernetes.io/gpu", Operator: "Exists"})
			err := protovalidate.Validate(spec)
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts a Gt node affinity requirement with exactly one value", func() {
			spec := validSpec()
			spec.Pod = preferredNodeAffinity(proto.Int32(50), &kubernetes.KubernetesCoreV1ApiNodeSelectorRequirement{Key: "acme.io/cpu-count", Operator: "Gt", Values: []string{"8"}})
			err := protovalidate.Validate(spec)
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts an init container with restartPolicy Always (a native sidecar)", func() {
			spec := validSpec()
			spec.Pod = &kubernetes.WorkloadPod{InitContainers: []*kubernetes.WorkloadContainer{nativeSidecar()}}
			gomega.Expect(protovalidate.Validate(spec)).To(gomega.Succeed())
		})

		ginkgo.It("accepts a host alias with a valid IP and hostnames", func() {
			spec := validSpec()
			spec.Pod = &kubernetes.WorkloadPod{
				HostAliases: []*kubernetes.KubernetesCoreV1ApiHostAlias{
					{Ip: "10.0.0.5", Hostnames: []string{"registry.internal"}},
				},
			}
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
			spec.Container = &KubernetesDaemonSetContainer{}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an app image without a repo", func() {
			spec := validSpec()
			spec.Container.App.Image = &kubernetes.WorkloadContainerImage{Tag: "v2.1.0"}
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

		ginkgo.It("rejects an unknown update strategy type", func() {
			spec := validSpec()
			spec.UpdateStrategy = &KubernetesDaemonSetUpdateStrategy{Type: "Recreate"}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an update strategy with both max_unavailable and max_surge at zero", func() {
			spec := validSpec()
			spec.UpdateStrategy = &KubernetesDaemonSetUpdateStrategy{
				Type:           "RollingUpdate",
				MaxUnavailable: "0%",
				MaxSurge:       "0",
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a negative min_ready_seconds", func() {
			spec := validSpec()
			spec.MinReadySeconds = proto.Int32(-1)
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a negative revision_history_limit", func() {
			spec := validSpec()
			spec.RevisionHistoryLimit = proto.Int32(-1)
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an unknown image pull policy", func() {
			spec := validSpec()
			spec.Container.App.ImagePullPolicy = proto.String("Sometimes")
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a host port outside 1-65535", func() {
			spec := validSpec()
			spec.Container.App.Ports = []*kubernetes.WorkloadContainerPort{
				{Name: "metrics", ContainerPort: 9100, HostPort: 70000},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a port without a name", func() {
			spec := validSpec()
			spec.Container.App.Ports = []*kubernetes.WorkloadContainerPort{
				{ContainerPort: 9100},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an In node affinity requirement with no values", func() {
			spec := validSpec()
			spec.Pod = requiredNodeAffinity(&kubernetes.KubernetesCoreV1ApiNodeSelectorRequirement{Key: "kubernetes.io/os", Operator: "In"})
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an Exists node affinity requirement carrying values", func() {
			spec := validSpec()
			spec.Pod = requiredNodeAffinity(&kubernetes.KubernetesCoreV1ApiNodeSelectorRequirement{Key: "node.kubernetes.io/gpu", Operator: "Exists", Values: []string{"true"}})
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a Gt node affinity requirement with two values", func() {
			spec := validSpec()
			spec.Pod = requiredNodeAffinity(&kubernetes.KubernetesCoreV1ApiNodeSelectorRequirement{Key: "acme.io/cpu-count", Operator: "Gt", Values: []string{"4", "8"}})
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an unknown node affinity operator", func() {
			spec := validSpec()
			spec.Pod = requiredNodeAffinity(&kubernetes.KubernetesCoreV1ApiNodeSelectorRequirement{Key: "kubernetes.io/os", Operator: "Equals", Values: []string{"linux"}})
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a preferred node affinity term without a weight", func() {
			spec := validSpec()
			spec.Pod = preferredNodeAffinity(nil, &kubernetes.KubernetesCoreV1ApiNodeSelectorRequirement{Key: "kubernetes.io/os", Operator: "Exists"})
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a host alias without an IP", func() {
			spec := validSpec()
			spec.Pod = &kubernetes.WorkloadPod{
				HostAliases: []*kubernetes.KubernetesCoreV1ApiHostAlias{
					{Hostnames: []string{"registry.internal"}},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an unknown DNS policy", func() {
			spec := validSpec()
			spec.Pod = &kubernetes.WorkloadPod{DnsPolicy: proto.String("NodeFirst")}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})
	})
})

// Secrets reach the pod one way for the whole workload: through external-secrets
// every secret names where it lives, and as a Kubernetes Secret none does.
var _ = ginkgo.Describe("KubernetesDaemonSetSpec secret delivery", func() {
	external := func() *kubernetes.WorkloadPod {
		return &kubernetes.WorkloadPod{SecretDelivery: &kubernetes.WorkloadSecretDelivery{
			Method: &kubernetes.WorkloadSecretDelivery_ExternalSecret{ExternalSecret: &kubernetes.WorkloadSecretDeliveryExternalSecret{
				Store: &kubernetes.KubernetesExternalSecretStoreRef{StoreType: &kubernetes.KubernetesExternalSecretStoreRef_ClusterSecretStore{
					ClusterSecretStore: &kubernetes.KubernetesExternalSecretClusterSecretStoreRef{Name: literal("vault")},
				}},
			}},
		}}
	}
	withSecret := func(pod *kubernetes.WorkloadPod, secret *kubernetes.SecretEnvVar) *KubernetesDaemonSetSpec {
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
