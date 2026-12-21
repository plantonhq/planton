package kubernetesdeploymentv1alpha1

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
			Repo: "ghcr.io/acme/api",
			Tag:  "v1.0.0",
		},
	}
}

// exactPod is a pod written as Kubernetes writes it: required and preferred
// node affinity, pod anti-affinity, a toleration, topology spread, a
// hardened security context, DNS settings and a native sidecar.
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
				PreferredDuringSchedulingIgnoredDuringExecution: []*kubernetes.KubernetesCoreV1ApiPreferredSchedulingTerm{{
					Weight: proto.Int32(50),
					Preference: &kubernetes.KubernetesCoreV1ApiNodeSelectorTerm{
						MatchExpressions: []*kubernetes.KubernetesCoreV1ApiNodeSelectorRequirement{
							{Key: "node-pool", Operator: "Exists"},
						},
					},
				}},
			},
			PodAntiAffinity: &kubernetes.KubernetesCoreV1ApiPodAntiAffinity{
				PreferredDuringSchedulingIgnoredDuringExecution: []*kubernetes.KubernetesCoreV1ApiWeightedPodAffinityTerm{{
					Weight: proto.Int32(100),
					PodAffinityTerm: &kubernetes.KubernetesCoreV1ApiPodAffinityTerm{
						LabelSelector: &kubernetes.KubernetesCoreV1ApiLabelSelector{MatchLabels: map[string]string{"app": "checkout"}},
						TopologyKey:   "kubernetes.io/hostname",
					},
				}},
			},
		},
		Tolerations: []*kubernetes.KubernetesCoreV1ApiToleration{
			{Key: "node-role.kubernetes.io/control-plane", Operator: proto.String("Exists"), Effect: proto.String("NoSchedule")},
		},
		TopologySpreadConstraints: []*kubernetes.KubernetesCoreV1ApiTopologySpreadConstraint{{
			MaxSkew:           proto.Int32(1),
			TopologyKey:       "topology.kubernetes.io/zone",
			WhenUnsatisfiable: "DoNotSchedule",
			LabelSelector:     &kubernetes.KubernetesCoreV1ApiLabelSelector{MatchLabels: map[string]string{"app": "checkout"}},
		}},
		SecurityContext: &kubernetes.KubernetesCoreV1ApiPodSecurityContext{
			RunAsNonRoot:   proto.Bool(true),
			RunAsUser:      proto.Int64(10001),
			FsGroup:        proto.Int64(10001),
			SeccompProfile: &kubernetes.KubernetesCoreV1ApiSeccompProfile{Type: "RuntimeDefault"},
		},
		DnsPolicy: proto.String("ClusterFirst"),
		DnsConfig: &kubernetes.KubernetesCoreV1ApiPodDNSConfig{
			Options: []*kubernetes.KubernetesCoreV1ApiPodDNSConfigOption{{Name: "ndots", Value: proto.String("2")}},
		},
		InitContainers: []*kubernetes.WorkloadContainer{nativeSidecar()},
	}
}

// nativeSidecar is an init container with restartPolicy Always: Kubernetes
// starts it before the app container and keeps it running beside it.
func nativeSidecar() *kubernetes.WorkloadContainer {
	return &kubernetes.WorkloadContainer{
		Name:          "proxy",
		Image:         &kubernetes.WorkloadContainerImage{Repo: "ghcr.io/acme/proxy", Tag: "1.0.0"},
		RestartPolicy: proto.String("Always"),
	}
}

// exactApp is an app container whose probes, lifecycle hook, resources and
// security context are Kubernetes' own.
func exactApp() *kubernetes.WorkloadContainer {
	app := validContainer()
	app.Ports = []*kubernetes.WorkloadContainerPort{
		{Name: "http", ContainerPort: 8080, Protocol: proto.String("TCP"), ServicePort: 80},
	}
	app.Resources = &kubernetes.KubernetesCoreV1ApiResourceRequirements{
		Requests: map[string]string{"cpu": "100m", "memory": "128Mi"},
		Limits:   map[string]string{"memory": "256Mi"},
	}
	app.ReadinessProbe = &kubernetes.KubernetesCoreV1ApiProbe{
		HttpGet:       &kubernetes.KubernetesCoreV1ApiHTTPGetAction{Path: "/healthz", Port: "http"},
		PeriodSeconds: 5,
	}
	app.LivenessProbe = &kubernetes.KubernetesCoreV1ApiProbe{
		TcpSocket: &kubernetes.KubernetesCoreV1ApiTCPSocketAction{Port: "8080"},
	}
	app.Lifecycle = &kubernetes.KubernetesCoreV1ApiLifecycle{
		PreStop: &kubernetes.KubernetesCoreV1ApiLifecycleHandler{Sleep: &kubernetes.KubernetesCoreV1ApiSleepAction{Seconds: proto.Int64(10)}},
	}
	app.SecurityContext = &kubernetes.KubernetesCoreV1ApiSecurityContext{
		AllowPrivilegeEscalation: proto.Bool(false),
		ReadOnlyRootFilesystem:   proto.Bool(true),
		Capabilities:             &kubernetes.KubernetesCoreV1ApiCapabilities{Drop: []string{"ALL"}},
	}
	return app
}

func validSpec() *KubernetesDeploymentSpec {
	return &KubernetesDeploymentSpec{
		Namespace: literal("prod"),
		Container: &KubernetesDeploymentContainer{
			App: validContainer(),
		},
	}
}

func TestKubernetesDeploymentSpec(t *testing.T) {
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "KubernetesDeploymentSpec Validation Suite")
}

var _ = ginkgo.Describe("KubernetesDeploymentSpec validations", func() {

	ginkgo.Context("When valid specs are provided", func() {

		ginkgo.It("accepts a minimal spec with namespace and app container", func() {
			err := protovalidate.Validate(validSpec())
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts a full-featured spec with sidecars, init containers, scheduling, and availability", func() {
			app := validContainer()
			app.Name = "app"
			app.Ports = []*kubernetes.WorkloadContainerPort{
				{Name: "http", ContainerPort: 8080, ServicePort: 80},
			}
			spec := &KubernetesDeploymentSpec{
				Namespace:       literal("prod"),
				CreateNamespace: true,
				Version:         proto.String("review-42"),
				Container: &KubernetesDeploymentContainer{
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
					ServiceAccount: literal("checkout-identity"),
					InitContainers: []*kubernetes.WorkloadContainer{
						{
							Name: "init-migrate",
							Image: &kubernetes.WorkloadContainerImage{
								Repo: "ghcr.io/acme/migrator",
								Tag:  "v1.0.0",
							},
						},
					},
					NodeSelector: map[string]string{"workload-tier": "general"},
					Tolerations: []*kubernetes.KubernetesCoreV1ApiToleration{
						{Key: "dedicated", Operator: proto.String("Equal"), Value: "checkout", Effect: proto.String("NoSchedule")},
					},
					TopologySpreadConstraints: []*kubernetes.KubernetesCoreV1ApiTopologySpreadConstraint{
						{
							MaxSkew:           proto.Int32(1),
							TopologyKey:       "topology.kubernetes.io/zone",
							WhenUnsatisfiable: "ScheduleAnyway",
							LabelSelector:     &kubernetes.KubernetesCoreV1ApiLabelSelector{MatchLabels: map[string]string{"app": "checkout"}},
						},
					},
					SecurityContext: &kubernetes.KubernetesCoreV1ApiPodSecurityContext{
						RunAsNonRoot: proto.Bool(true),
						FsGroup:      proto.Int64(2000),
					},
					TerminationGracePeriodSeconds: proto.Int64(60),
				},
				Availability: &KubernetesDeploymentAvailability{
					Replicas: proto.Int32(3),
					HorizontalPodAutoscaling: &KubernetesDeploymentHpa{
						Enabled:                     true,
						MaxReplicas:                 10,
						TargetCpuUtilizationPercent: proto.Int32(60),
					},
					Strategy: &KubernetesDeploymentStrategy{
						Type:           "RollingUpdate",
						MaxUnavailable: "0",
						MaxSurge:       "1",
					},
					PodDisruptionBudget: &KubernetesDeploymentPodDisruptionBudget{
						Enabled:      true,
						MinAvailable: "2",
					},
					MinReadySeconds:         proto.Int32(15),
					RevisionHistoryLimit:    proto.Int32(5),
					ProgressDeadlineSeconds: proto.Int32(600),
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts version \"main\" and a single-character version", func() {
			spec := validSpec()
			spec.Version = proto.String("main")
			gomega.Expect(protovalidate.Validate(spec)).To(gomega.BeNil())

			spec.Version = proto.String("a")
			gomega.Expect(protovalidate.Validate(spec)).To(gomega.BeNil())
		})

		ginkgo.It("accepts HPA enabled with only a memory target", func() {
			spec := validSpec()
			spec.Availability = &KubernetesDeploymentAvailability{
				HorizontalPodAutoscaling: &KubernetesDeploymentHpa{
					Enabled:                 true,
					MaxReplicas:             5,
					TargetMemoryUtilization: "1Gi",
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts the Recreate strategy", func() {
			spec := validSpec()
			spec.Availability = &KubernetesDeploymentAvailability{
				Strategy: &KubernetesDeploymentStrategy{Type: "Recreate"},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts a PDB bounded only by max_unavailable", func() {
			spec := validSpec()
			spec.Availability = &KubernetesDeploymentAvailability{
				PodDisruptionBudget: &KubernetesDeploymentPodDisruptionBudget{
					Enabled:        true,
					MaxUnavailable: "25%",
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).To(gomega.BeNil())
		})

		ginkgo.It("accepts a disabled PDB even when both bounds are set", func() {
			spec := validSpec()
			spec.Availability = &KubernetesDeploymentAvailability{
				PodDisruptionBudget: &KubernetesDeploymentPodDisruptionBudget{
					Enabled:        false,
					MinAvailable:   "1",
					MaxUnavailable: "1",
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
			gomega.Expect(protovalidate.Validate(spec)).To(gomega.Succeed())
		})

		ginkgo.It("accepts a disabled HPA with no metrics", func() {
			spec := validSpec()
			spec.Availability = &KubernetesDeploymentAvailability{
				HorizontalPodAutoscaling: &KubernetesDeploymentHpa{Enabled: false},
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
			spec.Container = &KubernetesDeploymentContainer{}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an app container without an image", func() {
			spec := validSpec()
			spec.Container.App = &kubernetes.WorkloadContainer{}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an image without a repo", func() {
			spec := validSpec()
			spec.Container.App.Image = &kubernetes.WorkloadContainerImage{Tag: "v1.0.0"}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an image with neither a tag nor a digest", func() {
			spec := validSpec()
			spec.Container.App.Image = &kubernetes.WorkloadContainerImage{Repo: "ghcr.io/acme/api"}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("accepts an image pinned by digest, with or without its tag", func() {
			const digest = "sha256:b5e2a1c0d9f8e7a6b5c4d3e2f1a0b9c8d7e6f5a4b3c2d1e0f9a8b7c6d5e4f3a2"
			for _, image := range []*kubernetes.WorkloadContainerImage{
				{Repo: "ghcr.io/acme/api", Tag: "a743940", Digest: digest},
				{Repo: "ghcr.io/acme/api", Digest: digest},
			} {
				spec := validSpec()
				spec.Container.App.Image = image
				gomega.Expect(protovalidate.Validate(spec)).To(gomega.Succeed())
			}
		})

		ginkgo.It("rejects a digest that is not sha256 and 64 lowercase hex characters", func() {
			for _, digest := range []string{"sha256:abc", "b5e2a1c0d9f8e7a6b5c4d3e2f1a0b9c8d7e6f5a4b3c2d1e0f9a8b7c6d5e4f3a2",
				"sha256:B5E2A1C0D9F8E7A6B5C4D3E2F1A0B9C8D7E6F5A4B3C2D1E0F9A8B7C6D5E4F3A2"} {
				spec := validSpec()
				spec.Container.App.Image = &kubernetes.WorkloadContainerImage{Repo: "ghcr.io/acme/api", Tag: "a743940", Digest: digest}
				gomega.Expect(protovalidate.Validate(spec)).ToNot(gomega.Succeed(), digest)
			}
		})

		ginkgo.It("rejects a version with uppercase characters", func() {
			spec := validSpec()
			spec.Version = proto.String("Main")
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a version ending with a hyphen", func() {
			spec := validSpec()
			spec.Version = proto.String("review-")
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a version longer than 30 characters", func() {
			spec := validSpec()
			spec.Version = proto.String("a-very-long-version-name-over-30-chars")
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an unnamed sidecar", func() {
			spec := validSpec()
			spec.Container.Sidecars = []*kubernetes.WorkloadContainer{
				{
					Image: &kubernetes.WorkloadContainerImage{Repo: "ghcr.io/acme/proxy", Tag: "1.0"},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a container name that is not a lowercase DNS label", func() {
			spec := validSpec()
			spec.Container.Sidecars = []*kubernetes.WorkloadContainer{
				{
					Name:  "Log_Shipper",
					Image: &kubernetes.WorkloadContainerImage{Repo: "ghcr.io/acme/proxy", Tag: "1.0"},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an enabled HPA with no target metric", func() {
			spec := validSpec()
			spec.Availability = &KubernetesDeploymentAvailability{
				HorizontalPodAutoscaling: &KubernetesDeploymentHpa{
					Enabled:     true,
					MaxReplicas: 5,
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an enabled HPA without max_replicas", func() {
			spec := validSpec()
			spec.Availability = &KubernetesDeploymentAvailability{
				HorizontalPodAutoscaling: &KubernetesDeploymentHpa{
					Enabled:                     true,
					TargetCpuUtilizationPercent: proto.Int32(60),
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a CPU utilization target outside 1-100", func() {
			spec := validSpec()
			spec.Availability = &KubernetesDeploymentAvailability{
				HorizontalPodAutoscaling: &KubernetesDeploymentHpa{
					Enabled:                     true,
					MaxReplicas:                 5,
					TargetCpuUtilizationPercent: proto.Int32(101),
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a memory utilization target that is not a Kubernetes quantity", func() {
			spec := validSpec()
			spec.Availability = &KubernetesDeploymentAvailability{
				HorizontalPodAutoscaling: &KubernetesDeploymentHpa{
					Enabled:                 true,
					MaxReplicas:             5,
					TargetMemoryUtilization: "10gigs",
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an unknown strategy type", func() {
			spec := validSpec()
			spec.Availability = &KubernetesDeploymentAvailability{
				Strategy: &KubernetesDeploymentStrategy{Type: "BlueGreen"},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a strategy with both max_unavailable and max_surge at zero", func() {
			spec := validSpec()
			spec.Availability = &KubernetesDeploymentAvailability{
				Strategy: &KubernetesDeploymentStrategy{
					Type:           "RollingUpdate",
					MaxUnavailable: "0",
					MaxSurge:       "0%",
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects an enabled PDB with both min_available and max_unavailable", func() {
			spec := validSpec()
			spec.Availability = &KubernetesDeploymentAvailability{
				PodDisruptionBudget: &KubernetesDeploymentPodDisruptionBudget{
					Enabled:        true,
					MinAvailable:   "1",
					MaxUnavailable: "1",
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a negative replica count", func() {
			spec := validSpec()
			spec.Availability = &KubernetesDeploymentAvailability{
				Replicas: proto.Int32(-1),
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a progress deadline below 1 second", func() {
			spec := validSpec()
			spec.Availability = &KubernetesDeploymentAvailability{
				ProgressDeadlineSeconds: proto.Int32(0),
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects what Kubernetes rejects in its own types", func() {
			for _, mutate := range []func(*KubernetesDeploymentSpec){
				func(s *KubernetesDeploymentSpec) {
					s.Pod.Tolerations[0].Value = "yes" // Exists takes no value
				},
				func(s *KubernetesDeploymentSpec) {
					s.Pod.TopologySpreadConstraints[0].WhenUnsatisfiable = "Sometimes"
				},
				func(s *KubernetesDeploymentSpec) {
					s.Container.App.ReadinessProbe.HttpGet.Port = "70000"
				},
				func(s *KubernetesDeploymentSpec) {
					s.Container.App.ReadinessProbe.TcpSocket = &kubernetes.KubernetesCoreV1ApiTCPSocketAction{Port: "8080"} // two handlers
				},
				func(s *KubernetesDeploymentSpec) {
					s.Pod.InitContainers[0].RestartPolicy = proto.String("Sometimes")
				},
				func(s *KubernetesDeploymentSpec) {
					s.Container.App.Ports[0].Protocol = proto.String("HTTP")
				},
			} {
				spec := validSpec()
				spec.Container.App = exactApp()
				spec.Pod = exactPod()
				mutate(spec)
				gomega.Expect(protovalidate.Validate(spec)).ToNot(gomega.Succeed())
			}
		})

		ginkgo.It("rejects a port name that is not a lowercase DNS label", func() {
			spec := validSpec()
			spec.Container.App.Ports = []*kubernetes.WorkloadContainerPort{
				{Name: "Http", ContainerPort: 8080},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a container port outside 1-65535", func() {
			spec := validSpec()
			spec.Container.App.Ports = []*kubernetes.WorkloadContainerPort{
				{Name: "http", ContainerPort: 70000},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a service port outside 1-65535", func() {
			spec := validSpec()
			spec.Container.App.Ports = []*kubernetes.WorkloadContainerPort{
				{Name: "http", ContainerPort: 8080, ServicePort: 70000},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
		})
	})

	// The pull login declared on the workload itself: each entry needs a server,
	// a username, and a password (a $secret/ reference in a real manifest), and a
	// server may appear only once — every entry lands in the same docker-config.
	ginkgo.Context("When image registries are declared on the pod", func() {

		ginkgo.It("accepts one login per private registry", func() {
			spec := validSpec()
			spec.Pod = &kubernetes.WorkloadPod{
				ImageRegistries: []*kubernetes.WorkloadImageRegistry{
					{Server: "ghcr.io", Username: "acme-pull-bot", Password: "$secret/ghcr-pull-token"},
					{Server: "quay.io", Username: "acme+robot", Password: "$secret/quay-robot-token", Email: "ops@acme.io"},
				},
			}
			gomega.Expect(protovalidate.Validate(spec)).To(gomega.BeNil())
		})

		ginkgo.It("rejects two entries naming the same registry server, saying so", func() {
			spec := validSpec()
			spec.Pod = &kubernetes.WorkloadPod{
				ImageRegistries: []*kubernetes.WorkloadImageRegistry{
					{Server: "ghcr.io", Username: "a", Password: "$secret/a"},
					{Server: "ghcr.io", Username: "b", Password: "$secret/b"},
				},
			}
			err := protovalidate.Validate(spec)
			gomega.Expect(err).ToNot(gomega.BeNil())
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("one login per registry"))
		})

		ginkgo.It("rejects an entry without a server, a username, or a password", func() {
			for _, entry := range []*kubernetes.WorkloadImageRegistry{
				{Username: "a", Password: "$secret/a"},
				{Server: "ghcr.io", Password: "$secret/a"},
				{Server: "ghcr.io", Username: "a"},
			} {
				spec := validSpec()
				spec.Pod = &kubernetes.WorkloadPod{ImageRegistries: []*kubernetes.WorkloadImageRegistry{entry}}
				gomega.Expect(protovalidate.Validate(spec)).ToNot(gomega.BeNil())
			}
		})
	})

	ginkgo.Context("When volume mounts project CA bundles and pod certificates", func() {

		withMounts := func(mounts ...*kubernetes.VolumeMount) *KubernetesDeploymentSpec {
			spec := validSpec()
			spec.Container.App.VolumeMounts = mounts
			return spec
		}

		ginkgo.It("accepts the Agent Substrate client wiring: token, trust bundle and pod certificate", func() {
			spec := withMounts(
				&kubernetes.VolumeMount{
					Name: "substrate-token", MountPath: "/var/run/substrate/token",
					ServiceAccountToken: &kubernetes.ServiceAccountTokenVolumeSource{Audience: "api.ate-system.svc"},
				},
				&kubernetes.VolumeMount{
					Name: "substrate-ca", MountPath: "/var/run/substrate/ca",
					ClusterTrustBundle: &kubernetes.ClusterTrustBundleVolumeSource{
						Name: literal("servicedns.podcert.ate.dev:identity:primary-bundle"),
					},
				},
				&kubernetes.VolumeMount{
					Name: "router-identity", MountPath: "/var/run/podidentity",
					PodCertificate: &kubernetes.PodCertificateVolumeSource{
						SignerName: "podidentity.podcert.ate.dev/identity",
						KeyType:    "ECDSAP256",
					},
				},
			)
			gomega.Expect(protovalidate.Validate(spec)).To(gomega.BeNil())
		})

		ginkgo.It("accepts a trust bundle selected by signer and label selector", func() {
			spec := withMounts(&kubernetes.VolumeMount{
				Name: "ca", MountPath: "/etc/ca",
				ClusterTrustBundle: &kubernetes.ClusterTrustBundleVolumeSource{
					SignerName:    "servicedns.podcert.ate.dev/identity",
					LabelSelector: &kubernetes.KubernetesCoreV1ApiLabelSelector{MatchLabels: map[string]string{"podcert.ate.dev/canarying": "live"}},
				},
			})
			gomega.Expect(protovalidate.Validate(spec)).To(gomega.BeNil())
		})

		ginkgo.It("accepts a mount with no source, which names a volume defined elsewhere", func() {
			spec := withMounts(&kubernetes.VolumeMount{Name: "shared", MountPath: "/data"})
			gomega.Expect(protovalidate.Validate(spec)).To(gomega.BeNil())
		})

		ginkgo.It("rejects a mount carrying two sources", func() {
			spec := withMounts(&kubernetes.VolumeMount{
				Name: "both", MountPath: "/x",
				EmptyDir: &kubernetes.EmptyDirVolumeSource{},
				ClusterTrustBundle: &kubernetes.ClusterTrustBundleVolumeSource{
					Name: literal("bundle"),
				},
			})
			gomega.Expect(protovalidate.Validate(spec)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a trust bundle naming both a bundle and a signer, or neither", func() {
			for _, source := range []*kubernetes.ClusterTrustBundleVolumeSource{
				{Name: literal("bundle"), SignerName: "example.com/signer"},
				{},
			} {
				spec := withMounts(&kubernetes.VolumeMount{Name: "ca", MountPath: "/etc/ca", ClusterTrustBundle: source})
				gomega.Expect(protovalidate.Validate(spec)).ToNot(gomega.BeNil())
			}
		})

		ginkgo.It("rejects a label selector without a signer", func() {
			spec := withMounts(&kubernetes.VolumeMount{
				Name: "ca", MountPath: "/etc/ca",
				ClusterTrustBundle: &kubernetes.ClusterTrustBundleVolumeSource{
					Name:          literal("bundle"),
					LabelSelector: &kubernetes.KubernetesCoreV1ApiLabelSelector{},
				},
			})
			gomega.Expect(protovalidate.Validate(spec)).ToNot(gomega.BeNil())
		})

		ginkgo.It("rejects a pod certificate with an unknown key type, a short lifetime, or a key path without its chain", func() {
			for _, source := range []*kubernetes.PodCertificateVolumeSource{
				{SignerName: "example.com/signer", KeyType: "DSA1024"},
				{SignerName: "example.com/signer", KeyType: "ED25519", MaxExpirationSeconds: proto.Int32(600)},
				{SignerName: "example.com/signer", KeyType: "ED25519", KeyPath: "tls.key"},
				{KeyType: "ED25519"},
			} {
				spec := withMounts(&kubernetes.VolumeMount{Name: "id", MountPath: "/id", PodCertificate: source})
				gomega.Expect(protovalidate.Validate(spec)).ToNot(gomega.BeNil())
			}
		})
	})

	ginkgo.Context("When availability leaves replicas unset", func() {
		// Unset replicas means Kubernetes or an external autoscaler owns the size,
		// so no default may fill it in: a filled-in 1 would make every apply reset
		// the size the autoscaler chose.
		ginkgo.It("keeps replicas unset through the manifest defaults", func() {
			spec := validSpec()
			spec.Availability = &KubernetesDeploymentAvailability{MinReadySeconds: proto.Int32(10)}
			gomega.Expect(protodefaults.ApplyDefaults(spec)).To(gomega.Succeed())
			gomega.Expect(spec.GetAvailability().Replicas).To(gomega.BeNil())
			gomega.Expect(protovalidate.Validate(spec)).To(gomega.BeNil())
		})
	})
})

// Secrets reach the pod one way for the whole workload: through external-secrets
// every secret names where it lives, and as a Kubernetes Secret none does.
var _ = ginkgo.Describe("KubernetesDeploymentSpec secret delivery", func() {
	external := func() *kubernetes.WorkloadPod {
		return &kubernetes.WorkloadPod{SecretDelivery: &kubernetes.WorkloadSecretDelivery{
			Method: &kubernetes.WorkloadSecretDelivery_ExternalSecret{ExternalSecret: &kubernetes.WorkloadSecretDeliveryExternalSecret{
				Store: &kubernetes.KubernetesExternalSecretStoreRef{StoreType: &kubernetes.KubernetesExternalSecretStoreRef_ClusterSecretStore{
					ClusterSecretStore: &kubernetes.KubernetesExternalSecretClusterSecretStoreRef{Name: literal("vault")},
				}},
			}},
		}}
	}
	withSecret := func(pod *kubernetes.WorkloadPod, secret *kubernetes.SecretEnvVar) *KubernetesDeploymentSpec {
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
