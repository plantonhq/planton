package kubernetesstatefulsetv1alpha1

import (
	"testing"

	"buf.build/go/protovalidate"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	kubernetes "github.com/plantonhq/planton/catalog/kubernetes"
	"github.com/plantonhq/planton/internal/manifest/protodefaults"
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
			Repo: "docker.io/library/postgres",
			Tag:  "16.2",
		},
	}
}

func validSpec() *KubernetesStatefulSetSpec {
	return &KubernetesStatefulSetSpec{
		Namespace: literal("prod"),
		Container: &KubernetesStatefulSetContainer{
			App: validContainer(),
		},
	}
}

func validVolumeClaimTemplate() *KubernetesStatefulSetVolumeClaimTemplate {
	return &KubernetesStatefulSetVolumeClaimTemplate{
		Metadata: &KubernetesStatefulSetVolumeClaimTemplateMetadata{Name: "data"},
		Spec: &kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimSpec{
			AccessModes: []string{"ReadWriteOnce"},
			Resources: &kubernetes.KubernetesCoreV1ApiVolumeResourceRequirements{
				Requests: map[string]string{"storage": "10Gi"},
			},
		},
	}
}

// exactPod is a pod written as Kubernetes writes it: required node affinity,
// required pod anti-affinity, a toleration, topology spread, a hardened
// security context and a native sidecar.
func exactPod() *kubernetes.WorkloadPod {
	return &kubernetes.WorkloadPod{
		Affinity: &kubernetes.KubernetesCoreV1ApiAffinity{
			NodeAffinity: &kubernetes.KubernetesCoreV1ApiNodeAffinity{
				RequiredDuringSchedulingIgnoredDuringExecution: &kubernetes.KubernetesCoreV1ApiNodeSelector{
					NodeSelectorTerms: []*kubernetes.KubernetesCoreV1ApiNodeSelectorTerm{{
						MatchExpressions: []*kubernetes.KubernetesCoreV1ApiNodeSelectorRequirement{
							{Key: "kubernetes.io/arch", Operator: "In", Values: []string{"amd64", "arm64"}},
						},
					}},
				},
			},
			PodAntiAffinity: &kubernetes.KubernetesCoreV1ApiPodAntiAffinity{
				RequiredDuringSchedulingIgnoredDuringExecution: []*kubernetes.KubernetesCoreV1ApiPodAffinityTerm{{
					LabelSelector: &kubernetes.KubernetesCoreV1ApiLabelSelector{MatchLabels: map[string]string{"app": "db"}},
					TopologyKey:   "kubernetes.io/hostname",
				}},
			},
		},
		Tolerations: []*kubernetes.KubernetesCoreV1ApiToleration{
			{Key: "dedicated", Operator: proto.String("Equal"), Value: "database", Effect: proto.String("NoSchedule")},
		},
		TopologySpreadConstraints: []*kubernetes.KubernetesCoreV1ApiTopologySpreadConstraint{{
			MaxSkew:           proto.Int32(1),
			TopologyKey:       "topology.kubernetes.io/zone",
			WhenUnsatisfiable: "ScheduleAnyway",
			LabelSelector:     &kubernetes.KubernetesCoreV1ApiLabelSelector{MatchLabels: map[string]string{"app": "db"}},
		}},
		SecurityContext: &kubernetes.KubernetesCoreV1ApiPodSecurityContext{
			RunAsNonRoot:        proto.Bool(true),
			FsGroup:             proto.Int64(999),
			FsGroupChangePolicy: proto.String("OnRootMismatch"),
		},
		InitContainers: []*kubernetes.WorkloadContainer{nativeSidecar()},
	}
}

// nativeSidecar is an init container with restartPolicy Always: Kubernetes
// starts it before the app container and keeps it running beside it.
func nativeSidecar() *kubernetes.WorkloadContainer {
	return &kubernetes.WorkloadContainer{
		Name:          "backup-agent",
		Image:         &kubernetes.WorkloadContainerImage{Repo: "ghcr.io/acme/backup-agent", Tag: "1.0.0"},
		RestartPolicy: proto.String("Always"),
	}
}

// exactApp is an app container whose probes, lifecycle hook, resources and
// security context are Kubernetes' own.
func exactApp() *kubernetes.WorkloadContainer {
	app := validContainer()
	app.Ports = []*kubernetes.WorkloadContainerPort{
		{Name: "pg", ContainerPort: 5432, Protocol: proto.String("TCP"), ServicePort: 5432},
	}
	app.Resources = &kubernetes.KubernetesCoreV1ApiResourceRequirements{
		Requests: map[string]string{"cpu": "250m", "memory": "512Mi"},
		Limits:   map[string]string{"memory": "1Gi"},
	}
	app.ReadinessProbe = &kubernetes.KubernetesCoreV1ApiProbe{
		TcpSocket:     &kubernetes.KubernetesCoreV1ApiTCPSocketAction{Port: "pg"},
		PeriodSeconds: 5,
	}
	app.LivenessProbe = &kubernetes.KubernetesCoreV1ApiProbe{
		Exec: &kubernetes.KubernetesCoreV1ApiExecAction{Command: []string{"pg_isready"}},
	}
	app.Lifecycle = &kubernetes.KubernetesCoreV1ApiLifecycle{
		PreStop: &kubernetes.KubernetesCoreV1ApiLifecycleHandler{
			Exec: &kubernetes.KubernetesCoreV1ApiExecAction{Command: []string{"pg_ctl", "stop", "-m", "fast"}},
		},
	}
	app.SecurityContext = &kubernetes.KubernetesCoreV1ApiSecurityContext{
		AllowPrivilegeEscalation: proto.Bool(false),
		Capabilities:             &kubernetes.KubernetesCoreV1ApiCapabilities{Drop: []string{"ALL"}},
	}
	return app
}

func TestKubernetesStatefulSetSpec(t *testing.T) {
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "KubernetesStatefulSetSpec Validation Suite")
}

var _ = ginkgo.Describe("KubernetesStatefulSetSpec validations", func() {

	ginkgo.Context("When valid specs are provided", func() {

		ginkgo.It("accepts a minimal spec with namespace and app container", func() {
			err := protovalidate.Validate(validSpec())
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts a full-featured spec with sidecars, storage, scheduling, and availability", func() {
			app := validContainer()
			app.Name = "postgres"
			app.Ports = []*kubernetes.WorkloadContainerPort{
				{Name: "pg", ContainerPort: 5432, ServicePort: 5432},
			}
			spec := &KubernetesStatefulSetSpec{
				Namespace:       literal("prod"),
				CreateNamespace: true,
				Container: &KubernetesStatefulSetContainer{
					App: app,
					Sidecars: []*kubernetes.WorkloadContainer{
						{
							Name: "metrics-exporter",
							Image: &kubernetes.WorkloadContainerImage{
								Repo: "quay.io/prometheuscommunity/postgres-exporter",
								Tag:  "v0.15.0",
							},
						},
					},
				},
				Pod: &kubernetes.WorkloadPod{
					ServiceAccount: literal("db-identity"),
					InitContainers: []*kubernetes.WorkloadContainer{
						{
							Name: "init-permissions",
							Image: &kubernetes.WorkloadContainerImage{
								Repo: "busybox",
								Tag:  "1.36",
							},
						},
					},
					Tolerations: []*kubernetes.KubernetesCoreV1ApiToleration{
						{Key: "dedicated", Operator: proto.String("Equal"), Value: "database", Effect: proto.String("NoSchedule")},
					},
					SecurityContext: &kubernetes.KubernetesCoreV1ApiPodSecurityContext{
						RunAsNonRoot: proto.Bool(true),
						FsGroup:      proto.Int64(999),
						SeccompProfile: &kubernetes.KubernetesCoreV1ApiSeccompProfile{
							Type: "RuntimeDefault",
						},
					},
					TerminationGracePeriodSeconds: proto.Int64(120),
				},
				Availability: &KubernetesStatefulSetAvailability{
					Replicas: proto.Int32(3),
					PodDisruptionBudget: &KubernetesStatefulSetPodDisruptionBudget{
						Enabled:      true,
						MinAvailable: "2",
					},
					MinReadySeconds:      proto.Int32(10),
					RevisionHistoryLimit: proto.Int32(5),
				},
				VolumeClaimTemplates: []*KubernetesStatefulSetVolumeClaimTemplate{
					{
						Metadata: &KubernetesStatefulSetVolumeClaimTemplateMetadata{
							Name:   "data",
							Labels: map[string]string{"backup": "nightly"},
						},
						Spec: &kubernetes.KubernetesCoreV1ApiPersistentVolumeClaimSpec{
							AccessModes:      []string{"ReadWriteOnce"},
							StorageClassName: literal("ssd-expandable"),
							Resources: &kubernetes.KubernetesCoreV1ApiVolumeResourceRequirements{
								Requests: map[string]string{"storage": "100Gi"},
							},
							VolumeMode: proto.String("Filesystem"),
						},
					},
				},
				UpdateStrategy: &KubernetesStatefulSetUpdateStrategy{
					Type:      "RollingUpdate",
					Partition: proto.Int32(2),
				},
				PodManagementPolicy: "OrderedReady",
				PvcRetentionPolicy: &KubernetesStatefulSetPvcRetentionPolicy{
					WhenDeleted: "Retain",
					WhenScaled:  "Delete",
				},
				Ordinals: &KubernetesStatefulSetOrdinals{
					Start: proto.Int32(1),
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts the Parallel pod management policy", func() {
			spec := validSpec()
			spec.PodManagementPolicy = "Parallel"
			err := protovalidate.Validate(spec)
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts the OnDelete update strategy", func() {
			spec := validSpec()
			spec.UpdateStrategy = &KubernetesStatefulSetUpdateStrategy{Type: "OnDelete"}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts a volume claim template with a Block volume mode", func() {
			spec := validSpec()
			vct := validVolumeClaimTemplate()
			vct.Spec.VolumeMode = proto.String("Block")
			spec.VolumeClaimTemplates = []*KubernetesStatefulSetVolumeClaimTemplate{vct}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts a PDB bounded only by max_unavailable", func() {
			spec := validSpec()
			spec.Availability = &KubernetesStatefulSetAvailability{
				PodDisruptionBudget: &KubernetesStatefulSetPodDisruptionBudget{
					Enabled:        true,
					MaxUnavailable: "1",
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts a container-level seccomp profile of type Localhost with a profile path", func() {
			spec := validSpec()
			spec.Container.App.SecurityContext = &kubernetes.KubernetesCoreV1ApiSecurityContext{
				SeccompProfile: &kubernetes.KubernetesCoreV1ApiSeccompProfile{
					Type:             "Localhost",
					LocalhostProfile: proto.String("profiles/audit.json"),
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts a toleration with the Exists operator and no value", func() {
			spec := validSpec()
			spec.Pod = &kubernetes.WorkloadPod{
				Tolerations: []*kubernetes.KubernetesCoreV1ApiToleration{
					{Key: "dedicated", Operator: proto.String("Exists"), Effect: proto.String("NoExecute")},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts an init container with restartPolicy Always (a native sidecar)", func() {
			spec := validSpec()
			spec.Pod = &kubernetes.WorkloadPod{InitContainers: []*kubernetes.WorkloadContainer{nativeSidecar()}}
			gomega.Expect(protovalidate.Validate(spec)).To(gomega.Succeed())
		})

		ginkgo.It("accepts a pod and container written in Kubernetes' own shape", func() {
			spec := validSpec()
			spec.Container.App = exactApp()
			spec.Pod = exactPod()
			spec.VolumeClaimTemplates = []*KubernetesStatefulSetVolumeClaimTemplate{validVolumeClaimTemplate()}
			gomega.Expect(protovalidate.Validate(spec)).To(gomega.Succeed())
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
			spec.Container = &KubernetesStatefulSetContainer{}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an app image without a tag", func() {
			spec := validSpec()
			spec.Container.App.Image = &kubernetes.WorkloadContainerImage{Repo: "postgres"}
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

		ginkgo.It("rejects an unknown pod management policy", func() {
			spec := validSpec()
			spec.PodManagementPolicy = "Sequential"
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an unknown update strategy type", func() {
			spec := validSpec()
			spec.UpdateStrategy = &KubernetesStatefulSetUpdateStrategy{Type: "Recreate"}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a negative update strategy partition", func() {
			spec := validSpec()
			spec.UpdateStrategy = &KubernetesStatefulSetUpdateStrategy{
				Type:      "RollingUpdate",
				Partition: proto.Int32(-1),
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an unknown when_deleted retention policy", func() {
			spec := validSpec()
			spec.PvcRetentionPolicy = &KubernetesStatefulSetPvcRetentionPolicy{
				WhenDeleted: "Remove",
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an unknown when_scaled retention policy", func() {
			spec := validSpec()
			spec.PvcRetentionPolicy = &KubernetesStatefulSetPvcRetentionPolicy{
				WhenScaled: "Keep",
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a volume claim template without a name", func() {
			spec := validSpec()
			vct := validVolumeClaimTemplate()
			vct.Metadata.Name = ""
			spec.VolumeClaimTemplates = []*KubernetesStatefulSetVolumeClaimTemplate{vct}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a volume claim template name that is not a lowercase DNS label", func() {
			spec := validSpec()
			vct := validVolumeClaimTemplate()
			vct.Metadata.Name = "Data_Volume"
			spec.VolumeClaimTemplates = []*KubernetesStatefulSetVolumeClaimTemplate{vct}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a volume claim template without metadata or a spec", func() {
			for _, vct := range []*KubernetesStatefulSetVolumeClaimTemplate{
				{Spec: validVolumeClaimTemplate().Spec},
				{Metadata: validVolumeClaimTemplate().Metadata},
			} {
				spec := validSpec()
				spec.VolumeClaimTemplates = []*KubernetesStatefulSetVolumeClaimTemplate{vct}
				gomega.Expect(protovalidate.Validate(spec)).ToNot(gomega.Succeed())
			}
		})

		ginkgo.It("rejects a storage request that is not a Kubernetes quantity", func() {
			spec := validSpec()
			vct := validVolumeClaimTemplate()
			vct.Spec.Resources.Requests["storage"] = "ten-gigs"
			spec.VolumeClaimTemplates = []*KubernetesStatefulSetVolumeClaimTemplate{vct}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an unknown access mode", func() {
			spec := validSpec()
			vct := validVolumeClaimTemplate()
			vct.Spec.AccessModes = []string{"ReadWriteEverywhere"}
			spec.VolumeClaimTemplates = []*KubernetesStatefulSetVolumeClaimTemplate{vct}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an unknown volume mode", func() {
			spec := validSpec()
			vct := validVolumeClaimTemplate()
			vct.Spec.VolumeMode = proto.String("Raw")
			spec.VolumeClaimTemplates = []*KubernetesStatefulSetVolumeClaimTemplate{vct}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an enabled PDB with both min_available and max_unavailable", func() {
			spec := validSpec()
			spec.Availability = &KubernetesStatefulSetAvailability{
				PodDisruptionBudget: &KubernetesStatefulSetPodDisruptionBudget{
					Enabled:        true,
					MinAvailable:   "2",
					MaxUnavailable: "1",
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a negative replica count", func() {
			spec := validSpec()
			spec.Availability = &KubernetesStatefulSetAvailability{
				Replicas: proto.Int32(-1),
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a negative ordinals start", func() {
			spec := validSpec()
			spec.Ordinals = &KubernetesStatefulSetOrdinals{Start: proto.Int32(-1)}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an unknown seccomp profile type", func() {
			spec := validSpec()
			spec.Container.App.SecurityContext = &kubernetes.KubernetesCoreV1ApiSecurityContext{
				SeccompProfile: &kubernetes.KubernetesCoreV1ApiSeccompProfile{
					Type: "Strict",
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects what Kubernetes rejects in its own types", func() {
			for _, mutate := range []func(*KubernetesStatefulSetSpec){
				func(s *KubernetesStatefulSetSpec) {
					s.Pod.Affinity.PodAntiAffinity.RequiredDuringSchedulingIgnoredDuringExecution[0].TopologyKey = ""
				},
				func(s *KubernetesStatefulSetSpec) {
					s.Pod.Affinity.NodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution.NodeSelectorTerms[0].MatchExpressions[0].Operator = "Like"
				},
				func(s *KubernetesStatefulSetSpec) {
					s.Container.App.ReadinessProbe.TcpSocket.Port = "0"
				},
				func(s *KubernetesStatefulSetSpec) {
					s.Pod.SecurityContext.FsGroupChangePolicy = proto.String("Sometimes")
				},
				func(s *KubernetesStatefulSetSpec) {
					s.Pod.InitContainers[0].RestartPolicy = proto.String("Sometimes")
				},
			} {
				spec := validSpec()
				spec.Container.App = exactApp()
				spec.Pod = exactPod()
				mutate(spec)
				gomega.Expect(protovalidate.Validate(spec)).ToNot(gomega.Succeed())
			}
		})

		ginkgo.It("rejects an unknown toleration operator", func() {
			spec := validSpec()
			spec.Pod = &kubernetes.WorkloadPod{
				Tolerations: []*kubernetes.KubernetesCoreV1ApiToleration{
					{Key: "dedicated", Operator: proto.String("Matches"), Value: "database"},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an unknown toleration effect", func() {
			spec := validSpec()
			spec.Pod = &kubernetes.WorkloadPod{
				Tolerations: []*kubernetes.KubernetesCoreV1ApiToleration{
					{Key: "dedicated", Operator: proto.String("Exists"), Effect: proto.String("Evict")},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})
	})

	ginkgo.Context("When availability leaves replicas unset", func() {
		// Unset replicas means Kubernetes or an external autoscaler owns the size,
		// so no default may fill it in: a filled-in 1 would make every apply reset
		// the size the autoscaler chose.
		ginkgo.It("keeps replicas unset through the manifest defaults", func() {
			spec := validSpec()
			spec.Availability = &KubernetesStatefulSetAvailability{MinReadySeconds: proto.Int32(10)}
			gomega.Expect(protodefaults.ApplyDefaults(spec)).To(gomega.Succeed())
			gomega.Expect(spec.GetAvailability().Replicas).To(gomega.BeNil())
			gomega.Expect(protovalidate.Validate(spec)).To(gomega.BeNil())
		})
	})
})

// Secrets reach the pod one way for the whole workload: through external-secrets
// every secret names where it lives, and as a Kubernetes Secret none does.
var _ = ginkgo.Describe("KubernetesStatefulSetSpec secret delivery", func() {
	external := func() *kubernetes.WorkloadPod {
		return &kubernetes.WorkloadPod{SecretDelivery: &kubernetes.WorkloadSecretDelivery{
			Method: &kubernetes.WorkloadSecretDelivery_ExternalSecret{ExternalSecret: &kubernetes.WorkloadSecretDeliveryExternalSecret{
				Store: &kubernetes.KubernetesExternalSecretStoreRef{StoreType: &kubernetes.KubernetesExternalSecretStoreRef_ClusterSecretStore{
					ClusterSecretStore: &kubernetes.KubernetesExternalSecretClusterSecretStoreRef{Name: literal("vault")},
				}},
			}},
		}}
	}
	withSecret := func(pod *kubernetes.WorkloadPod, secret *kubernetes.SecretEnvVar) *KubernetesStatefulSetSpec {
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
