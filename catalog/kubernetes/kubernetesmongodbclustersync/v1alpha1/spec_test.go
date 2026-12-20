package kubernetesmongodbclustersyncv1alpha1

import (
	"errors"
	"testing"

	"buf.build/go/protovalidate"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	"google.golang.org/protobuf/encoding/protojson"
	"sigs.k8s.io/yaml"
)

func TestKubernetesMongodbClusterSync(t *testing.T) {
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "KubernetesMongodbClusterSync Suite")
}

// validate decodes a spec written in YAML, as a manifest is, and validates it.
func validate(doc string) error {
	raw, err := yaml.YAMLToJSON([]byte(doc))
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	spec := &KubernetesMongodbClusterSyncSpec{}
	gomega.Expect(protojson.Unmarshal(raw, spec)).To(gomega.Succeed())
	return protovalidate.Validate(spec)
}

func expectViolation(err error, ruleID string) {
	gomega.Expect(err).NotTo(gomega.BeNil())
	var validationErr *protovalidate.ValidationError
	gomega.Expect(errors.As(err, &validationErr)).To(gomega.BeTrue(), "not a validation error: %v", err)
	var ids []string
	for _, violation := range validationErr.Violations {
		ids = append(ids, violation.Proto.GetRuleId())
	}
	gomega.Expect(ids).To(gomega.ContainElement(ruleID), "violations: %v", err)
}

const clusterSync = `namespace: {value: mongo}
clusterName: {value: orders}
source:
  uri: {value: "mongodb://legacy:27017/?replicaSet=rs0"}
  credentialsSecret: {value: legacy-user}
`

var _ = ginkgo.Describe("KubernetesMongodbClusterSync validation", func() {
	ginkgo.It("accepts a sync with the image left to its default", func() {
		gomega.Expect(validate(clusterSync)).To(gomega.Succeed())
	})
	ginkgo.It("requires the source", func() {
		gomega.Expect(validate("namespace: {value: mongo}\nclusterName: {value: orders}\n")).NotTo(gomega.Succeed())
	})
	ginkgo.It("refuses a mode the operator does not know", func() {
		gomega.Expect(validate(clusterSync + "mode: stopped\n")).NotTo(gomega.Succeed())
	})
	ginkgo.It("accepts finalized", func() {
		gomega.Expect(validate(clusterSync + "mode: finalized\n")).To(gomega.Succeed())
	})
	ginkgo.It("refuses a disruption budget with both bounds", func() {
		expectViolation(validate(clusterSync+"podDisruptionBudget: {minAvailable: \"1\", maxUnavailable: \"1\"}\n"), "pdb.one_bound")
	})
})
