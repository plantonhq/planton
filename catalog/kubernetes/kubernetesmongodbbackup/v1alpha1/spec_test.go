package kubernetesmongodbbackupv1alpha1

import (
	"errors"
	"testing"

	"buf.build/go/protovalidate"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	"google.golang.org/protobuf/encoding/protojson"
	"sigs.k8s.io/yaml"
)

func TestKubernetesMongodbBackup(t *testing.T) {
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "KubernetesMongodbBackup Suite")
}

// validate decodes a spec written in YAML, as a manifest is, and validates it.
func validate(doc string) error {
	raw, err := yaml.YAMLToJSON([]byte(doc))
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	spec := &KubernetesMongodbBackupSpec{}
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

var _ = ginkgo.Describe("KubernetesMongodbBackup validation", func() {
	ginkgo.It("accepts a logical backup to a named storage", func() {
		gomega.Expect(validate(target + "storageName: gcs\n")).To(gomega.Succeed())
	})
	ginkgo.It("accepts a physical backup deleted from storage with the resource", func() {
		gomega.Expect(validate(target + "storageName: gcs\ntype: physical\ncompressionType: zstd\nfinalizers: [percona.com/delete-backup]\n")).To(gomega.Succeed())
	})
	ginkgo.It("accepts an external backup with its snapshot class and no storage", func() {
		gomega.Expect(validate(target + "type: external\nvolumeSnapshotClass: csi-snapclass\n")).To(gomega.Succeed())
	})
	ginkgo.It("requires the cluster", func() {
		gomega.Expect(validate("namespace: {value: mongo}\nstorageName: gcs\n")).NotTo(gomega.Succeed())
	})
	ginkgo.It("requires the namespace", func() {
		gomega.Expect(validate("clusterName: {value: orders}\nstorageName: gcs\n")).NotTo(gomega.Succeed())
	})
	ginkgo.It("refuses a backup that names no storage", func() {
		expectViolation(validate(target), "backup.storage_named")
	})
	ginkgo.It("refuses an external backup without a snapshot class", func() {
		expectViolation(validate(target+"type: external\n"), "backup.external_needs_snapshot_class")
	})
	ginkgo.It("refuses a snapshot class on a backup that is not external", func() {
		expectViolation(validate(target+"storageName: gcs\ntype: physical\nvolumeSnapshotClass: csi-snapclass\n"), "backup.snapshot_class_needs_external")
	})
	ginkgo.It("refuses the delete finalizer on an incremental backup the operator never deletes", func() {
		expectViolation(validate(target+"storageName: gcs\ntype: incremental\nfinalizers: [percona.com/delete-backup]\n"), "backup.incremental_never_deleted")
	})
	ginkgo.It("accepts the delete finalizer on an incremental base", func() {
		gomega.Expect(validate(target + "storageName: gcs\ntype: incremental-base\nfinalizers: [percona.com/delete-backup]\n")).To(gomega.Succeed())
	})
	ginkgo.It("refuses a finalizer the operator does not know", func() {
		gomega.Expect(validate(target + "storageName: gcs\nfinalizers: [delete-backup]\n")).NotTo(gomega.Succeed())
	})
	ginkgo.It("refuses an unknown type and an unknown compression", func() {
		gomega.Expect(validate(target + "storageName: gcs\ntype: snapshot\n")).NotTo(gomega.Succeed())
		gomega.Expect(validate(target + "storageName: gcs\ncompressionType: brotli\n")).NotTo(gomega.Succeed())
	})
	ginkgo.It("refuses a starting deadline below one second", func() {
		gomega.Expect(validate(target + "storageName: gcs\nstartingDeadlineSeconds: 0\n")).NotTo(gomega.Succeed())
	})
})
