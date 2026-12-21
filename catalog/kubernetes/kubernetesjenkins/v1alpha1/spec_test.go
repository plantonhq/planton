package kubernetesjenkinsv1alpha1

import (
	"testing"

	"buf.build/go/protovalidate"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	"github.com/plantonhq/planton/catalog/kubernetes"
	"github.com/plantonhq/planton/shared"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
)

func TestKubernetesJenkins(t *testing.T) {
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "KubernetesJenkins Suite")
}

var _ = ginkgo.Describe("KubernetesJenkins Custom Validation Tests", func() {
	var input *KubernetesJenkins

	ginkgo.BeforeEach(func() {
		input = &KubernetesJenkins{
			ApiVersion: "kubernetes.planton.dev/v1alpha1",
			Kind:       "KubernetesJenkins",
			Metadata: &shared.CatalogObjectMetadata{
				Name: "test-jenkins",
			},
			Spec: &KubernetesJenkinsSpec{
				Namespace: &foreignkeyv1.StringValueOrRef{
					LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{
						Value: "jenkins",
					},
				},
				ContainerResources: &kubernetes.KubernetesCoreV1ApiResourceRequirements{
					Limits:   map[string]string{"cpu": "1000m", "memory": "1Gi"},
					Requests: map[string]string{"cpu": "50m", "memory": "100Mi", "ephemeral-storage": "1Gi"},
				},
				Ingress: &KubernetesJenkinsIngress{
					Enabled:  true,
					Hostname: "jenkins.example.com",
				},
			},
		}
	})

	ginkgo.Describe("When valid input is passed", func() {
		ginkgo.Context("jenkins_kubernetes", func() {
			ginkgo.It("should not return a validation error", func() {
				err := protovalidate.Validate(input)
				gomega.Expect(err).To(gomega.BeNil())
			})
		})
	})

	ginkgo.Describe("Ingress validation", func() {
		ginkgo.Context("When ingress is enabled without hostname", func() {
			ginkgo.It("should return a validation error", func() {
				input.Spec.Ingress.Hostname = ""
				err := protovalidate.Validate(input)
				gomega.Expect(err).ToNot(gomega.BeNil())
			})
		})

		ginkgo.Context("When ingress is disabled", func() {
			ginkgo.It("should not require hostname", func() {
				input.Spec.Ingress.Enabled = false
				input.Spec.Ingress.Hostname = ""
				err := protovalidate.Validate(input)
				gomega.Expect(err).To(gomega.BeNil())
			})
		})
	})
})
