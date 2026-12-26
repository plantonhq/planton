package kubernetesplantonrunnerv1alpha1

import (
	"testing"

	"buf.build/go/protovalidate"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	kubernetes "github.com/plantonhq/planton/catalog/kubernetes"
	"github.com/plantonhq/planton/shared"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
	"google.golang.org/protobuf/proto"
)

func TestKubernetesPlantonRunnerSpec(t *testing.T) {
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "KubernetesPlantonRunnerSpec Validation Tests")
}

func literalRef(value string) *foreignkeyv1.StringValueOrRef {
	return &foreignkeyv1.StringValueOrRef{
		LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: value},
	}
}

func stringPtr(v string) *string { return &v }

// minimalValidRunner is the common case: a runner in a namespace with its
// runner token supplied (in real deployments the token arrives as a
// managed-secret reference; validation sees the resolved value).
func minimalValidRunner() *KubernetesPlantonRunner {
	return &KubernetesPlantonRunner{
		ApiVersion: "kubernetes.planton.dev/v1alpha1",
		Kind:       "KubernetesPlantonRunner",
		Metadata: &shared.CatalogObjectMetadata{
			Name: "cluster-runner",
		},
		Spec: &KubernetesPlantonRunnerSpec{
			Namespace:       literalRef("planton-runner"),
			CreateNamespace: true,
			Token:           "prt_FAKE_PLACEHOLDER_VALUE",
		},
	}
}

var _ = ginkgo.Describe("KubernetesPlantonRunnerSpec Validation Tests", func() {

	ginkgo.Describe("When valid input is passed", func() {
		ginkgo.Context("kubernetes_planton_runner", func() {

			ginkgo.It("should not return a validation error for a minimal runner", func() {
				err := protovalidate.Validate(minimalValidRunner())
				gomega.Expect(err).To(gomega.BeNil())
			})

			ginkgo.It("should accept an explicit runner name", func() {
				input := minimalValidRunner()
				input.Spec.RunnerName = "prod-cluster-runner"
				err := protovalidate.Validate(input)
				gomega.Expect(err).To(gomega.BeNil())
			})

			ginkgo.It("should accept a self-hosted control plane endpoint", func() {
				input := minimalValidRunner()
				input.Spec.ControlPlaneEndpoint = "planton.example.com:443"
				err := protovalidate.Validate(input)
				gomega.Expect(err).To(gomega.BeNil())
			})

			ginkgo.It("should accept an exact chart version pin", func() {
				input := minimalValidRunner()
				input.Spec.ChartVersion = "0.4.0"
				err := protovalidate.Validate(input)
				gomega.Expect(err).To(gomega.BeNil())
			})

			ginkgo.It("should accept a mirrored chart repository", func() {
				input := minimalValidRunner()
				input.Spec.ChartRepository = stringPtr("oci://us-central1-docker.pkg.dev/plantonhq/charts")
				err := protovalidate.Validate(input)
				gomega.Expect(err).To(gomega.BeNil())
			})

			ginkgo.It("should accept container sizing overrides", func() {
				input := minimalValidRunner()
				input.Spec.Resources = &kubernetes.KubernetesCoreV1ApiResourceRequirements{
					Requests: map[string]string{"cpu": "250m", "memory": "512Mi"},
					Limits:   map[string]string{"cpu": "2", "memory": "2Gi"},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).To(gomega.BeNil())
			})

			ginkgo.It("should accept the build worker with a Tekton namespace", func() {
				input := minimalValidRunner()
				input.Spec.Build = &KubernetesPlantonRunnerBuild{
					Enabled:         true,
					TektonNamespace: "tekton-pipelines",
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).To(gomega.BeNil())
			})

			ginkgo.It("should accept build pods kept on a tainted build pool", func() {
				input := minimalValidRunner()
				input.Spec.Build = &KubernetesPlantonRunnerBuild{
					Enabled: true,
					Scheduling: &KubernetesPlantonRunnerBuildScheduling{
						NodeSelector: map[string]string{"planton.dev/workload": "build"},
						Tolerations: []*kubernetes.KubernetesCoreV1ApiToleration{{
							Key: "planton.dev/workload", Operator: proto.String("Equal"), Value: "build", Effect: proto.String("NoSchedule"),
						}},
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).To(gomega.BeNil())
			})

			ginkgo.It("should accept every ladder size as the largest build size", func() {
				for _, size := range []string{"small", "medium", "large", "xlarge"} {
					input := minimalValidRunner()
					input.Spec.Build = &KubernetesPlantonRunnerBuild{Enabled: true, LargestSize: size}
					gomega.Expect(protovalidate.Validate(input)).To(gomega.BeNil(), size)
				}
			})

			ginkgo.It("should accept privileged build steps on a build cluster that allows them", func() {
				input := minimalValidRunner()
				input.Spec.Build = &KubernetesPlantonRunnerBuild{
					Enabled:              true,
					AllowPrivilegedSteps: true,
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).To(gomega.BeNil())
			})

			ginkgo.It("should accept a pinned runner version and a mirrored repository", func() {
				input := minimalValidRunner()
				input.Spec.RunnerVersion = stringPtr("v0.3.5")
				input.Spec.ImageRepository = stringPtr("mirror.example.com/planton/runner")
				err := protovalidate.Validate(input)
				gomega.Expect(err).To(gomega.BeNil())
			})
		})
	})

	ginkgo.Describe("When invalid input is passed", func() {
		ginkgo.Context("kubernetes_planton_runner", func() {

			ginkgo.It("should return an error when the namespace is missing", func() {
				input := minimalValidRunner()
				input.Spec.Namespace = nil
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})

			ginkgo.It("should return an error when the token is missing", func() {
				input := minimalValidRunner()
				input.Spec.Token = ""
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})

			ginkgo.It("should reject an uppercase runner name", func() {
				input := minimalValidRunner()
				input.Spec.RunnerName = "Prod-Runner"
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})

			ginkgo.It("should reject a chart repository that is not an oci:// path", func() {
				for _, repo := range []string{"ghcr.io/plantonhq/charts", "oci://ghcr.io/plantonhq/charts/"} {
					input := minimalValidRunner()
					input.Spec.ChartRepository = stringPtr(repo)
					gomega.Expect(protovalidate.Validate(input)).NotTo(gomega.BeNil(), repo)
				}
			})

			ginkgo.It("should reject a chart version range", func() {
				input := minimalValidRunner()
				input.Spec.ChartVersion = ">=0.4.0"
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})

			ginkgo.It("should reject an invalid Tekton namespace", func() {
				input := minimalValidRunner()
				input.Spec.Build = &KubernetesPlantonRunnerBuild{
					Enabled:         true,
					TektonNamespace: "Tekton_Pipelines",
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})

			ginkgo.It("should reject build scheduling on a runner without builds", func() {
				input := minimalValidRunner()
				input.Spec.Build = &KubernetesPlantonRunnerBuild{
					Scheduling: &KubernetesPlantonRunnerBuildScheduling{
						NodeSelector: map[string]string{"planton.dev/workload": "build"},
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
				gomega.Expect(err.Error()).To(gomega.ContainSubstring("needs build.enabled: true"))
			})

			ginkgo.It("should reject a largest build size that is not on the ladder", func() {
				input := minimalValidRunner()
				input.Spec.Build = &KubernetesPlantonRunnerBuild{Enabled: true, LargestSize: "huge"}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
				gomega.Expect(err.Error()).To(gomega.ContainSubstring("largest_size"))
			})

			ginkgo.It("should reject a largest build size on a runner without builds", func() {
				input := minimalValidRunner()
				input.Spec.Build = &KubernetesPlantonRunnerBuild{LargestSize: "medium"}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
				gomega.Expect(err.Error()).To(gomega.ContainSubstring("build.largest_size"))
			})

			ginkgo.It("should reject privileged build steps on a runner without builds", func() {
				input := minimalValidRunner()
				input.Spec.Build = &KubernetesPlantonRunnerBuild{AllowPrivilegedSteps: true}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
				gomega.Expect(err.Error()).To(gomega.ContainSubstring("build.allow_privileged_steps"))
			})

			ginkgo.It("should reject a build toleration with an unknown effect", func() {
				input := minimalValidRunner()
				input.Spec.Build = &KubernetesPlantonRunnerBuild{
					Enabled: true,
					Scheduling: &KubernetesPlantonRunnerBuildScheduling{
						Tolerations: []*kubernetes.KubernetesCoreV1ApiToleration{{Key: "planton.dev/workload", Effect: proto.String("NoSchedul")}},
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})

			ginkgo.It("should reject a control plane endpoint carrying a scheme prefix", func() {
				input := minimalValidRunner()
				input.Spec.ControlPlaneEndpoint = "https://planton.example.com:443"
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})

			ginkgo.It("should reject a control plane endpoint without a port", func() {
				input := minimalValidRunner()
				input.Spec.ControlPlaneEndpoint = "planton.example.com"
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})
		})
	})
})
