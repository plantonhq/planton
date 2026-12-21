package kubernetesmongodbrestorev1alpha1

import (
	"errors"
	"testing"

	"buf.build/go/protovalidate"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	"google.golang.org/protobuf/encoding/protojson"
	"sigs.k8s.io/yaml"
)

func TestKubernetesMongodbRestore(t *testing.T) {
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "KubernetesMongodbRestore Suite")
}

// validate decodes a spec written in YAML, as a manifest is, and validates it.
func validate(doc string) error {
	raw, err := yaml.YAMLToJSON([]byte(doc))
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	spec := &KubernetesMongodbRestoreSpec{}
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

const target = "namespace: {value: mongo}\nclusterName: {value: orders}\n"

var _ = ginkgo.Describe("KubernetesMongodbRestore validation", func() {
	ginkgo.It("accepts a named backup", func() {
		gomega.Expect(validate(target + "backupName: {value: orders-nightly}\n")).To(gomega.Succeed())
	})
	ginkgo.It("accepts a backup by reference to a KubernetesMongodbBackup", func() {
		gomega.Expect(validate(target + "backupName: {valueFrom: {kind: KubernetesMongodbBackup, name: before-schema-v2, fieldPath: status.outputs.backup_name}}\n")).To(gomega.Succeed())
	})
	ginkgo.It("accepts a backup located in storage, rolled forward to the latest chunk", func() {
		gomega.Expect(validate(target + "storageName: gcs\nbackupSource: {type: logical, destination: \"gs://b/p/2026-12-20T03:00:00Z\"}\npitr: {type: latest}\n")).To(gomega.Succeed())
	})
	ginkgo.It("requires the target cluster", func() {
		gomega.Expect(validate("namespace: {value: mongo}\nbackupName: {value: b}\n")).NotTo(gomega.Succeed())
	})
	ginkgo.It("refuses a restore that names no backup", func() {
		expectViolation(validate(target), "restore.source")
	})
	ginkgo.It("refuses a point in time in the wrong format", func() {
		expectViolation(validate(target+"backupName: {value: b}\npitr: {type: date, date: \"2026-12-20T23:45:00Z\"}\n"), "pitr.date_format")
	})
	ginkgo.It("accepts a point in time", func() {
		gomega.Expect(validate(target + "backupName: {value: b}\npitr: {type: date, date: \"2026-12-20 23:45:00\"}\n")).To(gomega.Succeed())
	})
	ginkgo.It("refuses latest with a date", func() {
		expectViolation(validate(target+"backupName: {value: b}\npitr: {type: latest, date: \"2026-12-20 23:45:00\"}\n"), "pitr.latest_has_no_date")
	})
	ginkgo.It("refuses a rename with only one side", func() {
		expectViolation(validate(target+"backupName: {value: b}\nselective: {nsFrom: app.orders}\n"), "selective.rename_pair")
	})
})
