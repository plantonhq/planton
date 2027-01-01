// oci_package_test.go: the shape rules of OciPackage, checked on the message
// itself. A kind that embeds it inherits the same rules, so these are the one
// place they are proven.
package ocipackagev1

import (
	"testing"

	"buf.build/go/protovalidate"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

func TestOciPackage(t *testing.T) {
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "OciPackage Suite")
}

const digest = "sha256:9f2c6b0e8d1a4f3e7b5c2a9d8e6f4a1b3c5d7e9f0a2b4c6d8e0f1a3b5c7d9e1f"

var _ = ginkgo.Describe("OciPackage", func() {
	ginkgo.DescribeTable("accepts a registry repository and a sha256 digest",
		func(repository string) {
			gomega.Expect(protovalidate.Validate(&OciPackage{Repository: repository, Digest: digest})).To(gomega.Succeed())
		},
		ginkgo.Entry("ECR", "123456789012.dkr.ecr.us-east-1.amazonaws.com/quote-pricer"),
		ginkgo.Entry("GHCR with an owner", "ghcr.io/acme/quote-pricer"),
		ginkgo.Entry("a registry on a port", "localhost:5000/quote-pricer"),
		ginkgo.Entry("Artifact Registry", "us-docker.pkg.dev/acme-prod/functions/quote-pricer"),
	)

	ginkgo.DescribeTable("refuses a repository that carries a tag or digest, or names no registry",
		func(repository string) {
			err := protovalidate.Validate(&OciPackage{Repository: repository, Digest: digest})
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("repository must be a registry host"))
		},
		ginkgo.Entry("a tag", "ghcr.io/acme/quote-pricer:1.4.0"),
		ginkgo.Entry("a digest", "ghcr.io/acme/quote-pricer@"+digest),
		ginkgo.Entry("no registry host", "quote-pricer"),
		ginkgo.Entry("a scheme", "https://ghcr.io/acme/quote-pricer"),
		ginkgo.Entry("whitespace", "ghcr.io/acme/quote pricer"),
	)

	ginkgo.DescribeTable("refuses a digest that is not sha256 and 64 lowercase hex",
		func(d string) {
			err := protovalidate.Validate(&OciPackage{Repository: "ghcr.io/acme/quote-pricer", Digest: d})
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("digest must be sha256:"))
		},
		ginkgo.Entry("a tag in its place", "1.4.0"),
		ginkgo.Entry("no algorithm", digest[len("sha256:"):]),
		ginkgo.Entry("uppercase hex", "sha256:9F2C6B0E8D1A4F3E7B5C2A9D8E6F4A1B3C5D7E9F0A2B4C6D8E0F1A3B5C7D9E1F"),
		ginkgo.Entry("short", "sha256:9f2c"),
	)

	ginkgo.It("requires both fields", func() {
		gomega.Expect(protovalidate.Validate(&OciPackage{})).To(gomega.HaveOccurred())
	})
})
