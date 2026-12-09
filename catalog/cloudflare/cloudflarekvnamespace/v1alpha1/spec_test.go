package cloudflarekvnamespacev1alpha1

import (
	"testing"

	"buf.build/go/protovalidate"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	"github.com/plantonhq/planton/shared"
)

func TestCloudflareKvNamespaceSpec(t *testing.T) {
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "CloudflareKvNamespaceSpec Custom Validation Tests")
}

var _ = ginkgo.Describe("CloudflareKvNamespaceSpec Custom Validation Tests", func() {

	ginkgo.Describe("When valid input is passed", func() {
		ginkgo.Context("cloudflare_kv_namespace", func() {

			ginkgo.It("should not return a validation error for minimal valid fields", func() {
				input := &CloudflareKvNamespace{
					ApiVersion: "cloudflare.planton.dev/v1alpha1",
					Kind:       "CloudflareKvNamespace",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "test-kv-namespace",
					},
					Spec: &CloudflareKvNamespaceSpec{
						NamespaceName: "test-namespace",
						AccountId:     "0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d",
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).To(gomega.BeNil())
			})
		})
	})

	ginkgo.Describe("Create-time jurisdiction and mode", func() {
		valid := func() *CloudflareKvNamespace {
			return &CloudflareKvNamespace{
				ApiVersion: "cloudflare.planton.dev/v1alpha1",
				Kind:       "CloudflareKvNamespace",
				Metadata:   &shared.CatalogObjectMetadata{Name: "test-kv-namespace"},
				Spec: &CloudflareKvNamespaceSpec{
					NamespaceName: "test-namespace",
					AccountId:     "0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d",
				},
			}
		}

		ginkgo.It("accepts every jurisdiction", func() {
			for _, j := range []string{"eu", "us", "fedramp"} {
				in := valid()
				in.Spec.Jurisdiction = j
				gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
			}
		})

		ginkgo.It("rejects an unknown jurisdiction", func() {
			in := valid()
			in.Spec.Jurisdiction = "apac"
			gomega.Expect(protovalidate.Validate(in)).NotTo(gomega.BeNil())
		})

		ginkgo.It("accepts the instant mode, alone or with a jurisdiction", func() {
			in := valid()
			in.Spec.Mode = "instant"
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
			in.Spec.Jurisdiction = "eu"
			gomega.Expect(protovalidate.Validate(in)).To(gomega.BeNil())
		})

		ginkgo.It("rejects an unknown mode", func() {
			in := valid()
			in.Spec.Mode = "classic"
			gomega.Expect(protovalidate.Validate(in)).NotTo(gomega.BeNil())
		})
	})

	ginkgo.Describe("When invalid input is passed", func() {
		ginkgo.Context("cloudflare_kv_namespace", func() {

			ginkgo.It("should return a validation error when account_id is missing", func() {
				input := &CloudflareKvNamespace{
					ApiVersion: "cloudflare.planton.dev/v1alpha1",
					Kind:       "CloudflareKvNamespace",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "test-kv-namespace",
					},
					Spec: &CloudflareKvNamespaceSpec{
						NamespaceName: "test-namespace",
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})

			ginkgo.It("should return a validation error when account_id is not 32 hex characters", func() {
				input := &CloudflareKvNamespace{
					ApiVersion: "cloudflare.planton.dev/v1alpha1",
					Kind:       "CloudflareKvNamespace",
					Metadata: &shared.CatalogObjectMetadata{
						Name: "test-kv-namespace",
					},
					Spec: &CloudflareKvNamespaceSpec{
						NamespaceName: "test-namespace",
						AccountId:     "not-a-valid-account-id",
					},
				}
				err := protovalidate.Validate(input)
				gomega.Expect(err).NotTo(gomega.BeNil())
			})
		})
	})
})
