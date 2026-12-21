package kubernetesmongodbv1alpha1

import (
	"errors"
	"testing"

	"buf.build/go/protovalidate"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	"google.golang.org/protobuf/encoding/protojson"
	"sigs.k8s.io/yaml"
)

// The spec is Percona's PerconaServerMongoDB, so the cases are written as the
// YAML a person writes from Percona's documentation and decoded the way a
// manifest is. Each rule is proven by a manifest it accepts and one it
// refuses, by the rule's id.

func TestKubernetesMongodb(t *testing.T) {
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "KubernetesMongodb Suite")
}

// specFrom decodes a spec written in YAML.
func specFrom(doc string) *KubernetesMongodbSpec {
	raw, err := yaml.YAMLToJSON([]byte(doc))
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	spec := &KubernetesMongodbSpec{}
	gomega.Expect(protojson.Unmarshal(raw, spec)).To(gomega.Succeed())
	return spec
}

func validate(doc string) error {
	return protovalidate.Validate(specFrom(doc))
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

// cluster renders a spec around one replica set entry and extra top-level
// YAML.
func cluster(replset, extra string) string {
	return `
namespace: {value: mongo}
crVersion: 1.24.0
image: percona/percona-server-mongodb:8.3.17-5
replsets:
- name: rs0
  volumeSpec:
    persistentVolumeClaim:
      resources:
        requests:
          storage: 10Gi
` + replset + extra
}

const three = "  size: 3\n"

var _ = ginkgo.Describe("KubernetesMongodb validation", func() {
	ginkgo.It("accepts a three-member replica set", func() {
		gomega.Expect(validate(cluster(three, ""))).To(gomega.Succeed())
	})

	ginkgo.It("requires the namespace", func() {
		gomega.Expect(validate("replsets: [{name: rs0, size: 3, volumeSpec: {}}]\nimage: x")).NotTo(gomega.Succeed())
	})

	ginkgo.Describe("replica set size", func() {
		ginkgo.It("refuses an even set without an arbiter", func() {
			expectViolation(validate(cluster("  size: 2\n", "")), "spec.replset_size_is_safe")
		})
		ginkgo.It("refuses a single member", func() {
			expectViolation(validate(cluster("  size: 1\n", "")), "spec.replset_size_is_safe")
		})
		ginkgo.It("accepts four members with one arbiter", func() {
			gomega.Expect(validate(cluster("  size: 4\n  arbiter: {enabled: true, size: 1}\n", ""))).To(gomega.Succeed())
		})
		ginkgo.It("refuses an odd set with an arbiter", func() {
			expectViolation(validate(cluster("  size: 3\n  arbiter: {enabled: true, size: 1}\n", "")), "spec.replset_size_is_safe")
		})
		ginkgo.It("accepts a single member with unsafeFlags.replsetSize", func() {
			gomega.Expect(validate(cluster("  size: 1\n", "unsafeFlags: {replsetSize: true}\n"))).To(gomega.Succeed())
		})
		ginkgo.It("refuses an even config server set", func() {
			expectViolation(validate(cluster(three, `sharding:
  enabled: true
  configsvrReplSet: {size: 2, volumeSpec: {}}
  mongos: {size: 2}
`)), "spec.replset_size_is_safe")
		})
	})

	ginkgo.It("refuses two replica sets with one name", func() {
		expectViolation(validate(cluster(three, "- {name: rs0, size: 3, volumeSpec: {}}\n")), "spec.replset_names_unique")
	})

	ginkgo.Describe("TLS", func() {
		ginkgo.It("refuses disabled without unsafeFlags.tls", func() {
			expectViolation(validate(cluster(three, "tls: {mode: disabled}\n")), "spec.tls_disabled_is_unsafe")
		})
		ginkgo.It("accepts disabled with unsafeFlags.tls", func() {
			gomega.Expect(validate(cluster(three, "tls: {mode: disabled}\nunsafeFlags: {tls: true}\n"))).To(gomega.Succeed())
		})
	})

	ginkgo.It("refuses sharding without mongos", func() {
		expectViolation(validate(cluster(three, `sharding:
  enabled: true
  configsvrReplSet: {size: 3, volumeSpec: {}}
`)), "spec.sharding_needs_config_servers_and_mongos")
	})

	ginkgo.It("refuses PMM's mongolog source without the log collector", func() {
		expectViolation(validate(cluster(three, "pmm: {enabled: true, serverHost: pmm, querySource: mongolog}\n")), "spec.pmm_mongolog_needs_logcollector")
	})

	ginkgo.Describe("backups", func() {
		ginkgo.It("refuses two storages with no main", func() {
			expectViolation(validate(cluster(three, `backup:
  enabled: true
  storages:
    a: {type: s3, s3: {bucket: a, region: us-east-1, keyless: true}}
    b: {type: s3, s3: {bucket: b, region: us-east-1, keyless: true}}
`)), "spec.backup_one_main_storage")
		})
		ginkgo.It("refuses a task on an undeclared storage", func() {
			expectViolation(validate(cluster(three, `backup:
  enabled: true
  storages:
    a: {type: s3, s3: {bucket: a, region: us-east-1, credentialsSecret: {value: keys}}}
  tasks:
  - {name: nightly, enabled: true, schedule: "0 3 * * *", storageName: b}
`)), "spec.backup_task_storage_declared")
		})
		ginkgo.It("refuses a storage whose type names another block", func() {
			expectViolation(validate(cluster(three, `backup:
  enabled: true
  storages:
    a: {type: gcs, s3: {bucket: a, region: us-east-1, keyless: true}}
`)), "storage.type_matches_block")
		})
		ginkgo.It("refuses s3 on storage.googleapis.com", func() {
			expectViolation(validate(cluster(three, `backup:
  enabled: true
  storages:
    a: {type: s3, s3: {bucket: a, region: us, endpointUrl: "https://storage.googleapis.com", credentialsSecret: {value: hmac}}}
`)), "storage.no_s3_on_gcs")
		})
		ginkgo.It("refuses a gcs storage with neither keyless nor a Secret", func() {
			expectViolation(validate(cluster(three, `backup:
  enabled: true
  storages:
    a: {type: gcs, gcs: {bucket: {value: a}}}
`)), "gcs.keyless_or_secret")
		})
		ginkgo.It("refuses a gcs storage with both keyless and a Secret", func() {
			expectViolation(validate(cluster(three, `backup:
  enabled: true
  storages:
    a: {type: gcs, gcs: {bucket: {value: a}, keyless: true, credentialsSecret: {value: key}}}
`)), "gcs.keyless_or_secret")
		})
		ginkgo.It("accepts a gcs bucket by reference to a GcpGcsBucket", func() {
			gomega.Expect(validate(cluster(three+"  serviceAccountName: {value: mongo}\n", `backup:
  enabled: true
  storages:
    a: {type: gcs, main: true, gcs: {bucket: {valueFrom: {kind: GcpGcsBucket, name: mongo-backups, fieldPath: status.outputs.bucket_name}}, keyless: true}}
`))).To(gomega.Succeed())
		})
		ginkgo.It("refuses a gcs storage that names no bucket", func() {
			expectViolation(validate(cluster(three+"  serviceAccountName: {value: mongo}\n", `backup:
  enabled: true
  storages:
    a: {type: gcs, gcs: {prefix: mongo, keyless: true}}
`)), "required")
		})
		ginkgo.It("refuses keyless storage when a pod group has no ServiceAccount", func() {
			expectViolation(validate(cluster(three, `backup:
  enabled: true
  storages:
    a: {type: gcs, gcs: {bucket: {value: a}, keyless: true}}
`)), "spec.keyless_storage_needs_service_accounts")
		})
		ginkgo.It("refuses keyless storage when the hidden members have no ServiceAccount", func() {
			expectViolation(validate(cluster(three+"  serviceAccountName: {value: mongo}\n  hidden: {enabled: true, size: 1}\n", `backup:
  enabled: true
  storages:
    a: {type: gcs, gcs: {bucket: {value: a}, keyless: true}}
`)), "spec.keyless_storage_needs_service_accounts")
		})
		ginkgo.It("accepts keyless storage when every agent-running group has a ServiceAccount", func() {
			gomega.Expect(validate(cluster(three+"  serviceAccountName: {value: mongo}\n", `backup:
  enabled: true
  storages:
    a: {type: gcs, main: true, gcs: {bucket: {value: a}, keyless: true}}
  pitr: {enabled: true}
  tasks:
  - {name: nightly, enabled: true, schedule: "0 3 * * *", storageName: a, type: logical}
`))).To(gomega.Succeed())
		})
		ginkgo.It("refuses OKE workload identity storage without ServiceAccounts", func() {
			expectViolation(validate(cluster(three, `backup:
  enabled: true
  storages:
    a: {type: oci, oci: {region: us-ashburn-1, namespace: ns, bucket: a, credentials: {type: okeWorkloadIdentity}}}
`)), "spec.keyless_storage_needs_service_accounts")
		})
		ginkgo.It("refuses an OCI user principal without its Secret", func() {
			expectViolation(validate(cluster(three, `backup:
  enabled: true
  storages:
    a: {type: oci, oci: {region: us-ashburn-1, namespace: ns, bucket: a, credentials: {type: userPrincipal}}}
`)), "oci.user_principal_needs_secret")
		})
	})

	ginkgo.It("refuses an unknown anti-affinity topology key", func() {
		expectViolation(validate(cluster(three+"  affinity: {antiAffinityTopologyKey: rack}\n", "")), "affinity.topology_key_known")
	})

	ginkgo.It("refuses a disruption budget with both bounds", func() {
		expectViolation(validate(cluster(three+"  podDisruptionBudget: {minAvailable: \"1\", maxUnavailable: \"1\"}\n", "")), "pdb.one_bound")
	})

	ginkgo.It("refuses a dedicated journal volume with no size", func() {
		expectViolation(validate(cluster(three+"  journalStorage: {persistentVolumeClaim: {storageClassName: {value: ssd}}}\n", "")), "storage.claim_has_size")
	})

	ginkgo.It("refuses storage autoscaling without volume scaling", func() {
		expectViolation(validate(cluster(three, "storageScaling: {autoscaling: {enabled: true}}\n")), "storage_scaling.autoscaling_needs_volume_scaling")
	})

	ginkgo.It("refuses a finalizer the operator does not know", func() {
		gomega.Expect(validate(cluster(three, "finalizers: [percona.com/delete-everything]\n"))).NotTo(gomega.Succeed())
	})

	ginkgo.It("refuses a Vault endpoint that is not a URL", func() {
		expectViolation(validate(cluster(three, "vault: {endpointURL: {value: \"not a url\"}}\n")), "vault.endpoint_is_url")
	})
})
