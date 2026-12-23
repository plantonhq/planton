package openfgaauthorizationmodelv1alpha1

import (
	"testing"

	"buf.build/go/protovalidate"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	"github.com/plantonhq/planton/shared"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
)

func TestOpenFgaAuthorizationModel(t *testing.T) {
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "OpenFgaAuthorizationModel Suite")
}

func model(dsl, json string) *OpenFgaAuthorizationModel {
	return &OpenFgaAuthorizationModel{
		ApiVersion: "openfga.planton.dev/v1alpha1",
		Kind:       "OpenFgaAuthorizationModel",
		Metadata:   &shared.CatalogObjectMetadata{Name: "documents"},
		Spec: &OpenFgaAuthorizationModelSpec{
			StoreId: &foreignkeyv1.StringValueOrRef{
				LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: "01HXYZABCDEF"},
			},
			ModelDsl:  dsl,
			ModelJson: json,
		},
	}
}

var _ = ginkgo.Describe("OpenFgaAuthorizationModel validation", func() {
	const (
		dsl  = "model\n  schema 1.1\n\ntype user\n"
		json = `{"schema_version":"1.1","type_definitions":[{"type":"user"}]}`
	)

	ginkgo.It("accepts a model in the OpenFGA language", func() {
		gomega.Expect(protovalidate.Validate(model(dsl, ""))).To(gomega.Succeed())
	})

	ginkgo.It("accepts a model in JSON", func() {
		gomega.Expect(protovalidate.Validate(model("", json))).To(gomega.Succeed())
	})

	ginkgo.It("refuses a spec with no model", func() {
		gomega.Expect(protovalidate.Validate(model("", ""))).To(gomega.MatchError(gomega.ContainSubstring("exactly one of")))
	})

	ginkgo.It("refuses both formats at once", func() {
		gomega.Expect(protovalidate.Validate(model(dsl, json))).To(gomega.MatchError(gomega.ContainSubstring("exactly one of")))
	})
})
