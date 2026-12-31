package gcpfirestorefieldv1alpha1

import (
	"errors"
	"strings"
	"testing"

	"buf.build/go/protovalidate"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	"github.com/plantonhq/planton/shared"
	"github.com/plantonhq/planton/shared/catalogkind"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
	"google.golang.org/protobuf/proto"
)

func TestSuite(t *testing.T) {
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "GcpFirestoreFieldSpec Suite")
}

func litRef(v string) *foreignkeyv1.StringValueOrRef {
	return &foreignkeyv1.StringValueOrRef{
		LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: v},
	}
}

func dbRef() *foreignkeyv1.StringValueOrRef {
	return &foreignkeyv1.StringValueOrRef{
		LiteralOrRef: &foreignkeyv1.StringValueOrRef_ValueFrom{
			ValueFrom: &foreignkeyv1.ValueFromRef{
				Kind:      catalogkind.CatalogKind_GcpFirestoreDatabase,
				Name:      "app-db",
				FieldPath: "status.outputs.database_name",
			},
		},
	}
}

var _ = ginkgo.Describe("GcpFirestoreFieldSpec", func() {
	var validator protovalidate.Validator

	ginkgo.BeforeEach(func() {
		var err error
		validator, err = protovalidate.New()
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	// A TTL field: the shape most fields are declared for.
	minimal := func() *GcpFirestoreField {
		return &GcpFirestoreField{
			ApiVersion: "gcp.planton.dev/v1alpha1",
			Kind:       "GcpFirestoreField",
			Metadata: &shared.CatalogObjectMetadata{
				Name: "sessions-expires-at",
			},
			Spec: &GcpFirestoreFieldSpec{
				Collection: "sessions",
				Field:      "expiresAt",
				TtlConfig:  &GcpFirestoreFieldTtlConfig{},
			},
		}
	}

	// expectViolation asserts the manifest fails on exactly the named rule,
	// so a test never passes on some other rule's refusal.
	expectViolation := func(msg *GcpFirestoreField, ruleID string) {
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
		var valErr *protovalidate.ValidationError
		gomega.Expect(errors.As(err, &valErr)).To(gomega.BeTrue(), err.Error())
		ruleIDs := []string{}
		for _, v := range valErr.Violations {
			ruleIDs = append(ruleIDs, v.Proto.GetRuleId())
		}
		gomega.Expect(ruleIDs).To(gomega.ContainElement(ruleID), err.Error())
	}

	// ──────────────── Envelope ────────────────

	ginkgo.Describe("envelope", func() {
		ginkgo.It("accepts the minimal TTL field", func() {
			gomega.Expect(validator.Validate(minimal())).To(gomega.Succeed())
		})

		ginkgo.It("rejects a wrong api_version", func() {
			msg := minimal()
			msg.ApiVersion = "gcp.planton.dev/v1"
			gomega.Expect(validator.Validate(msg)).ToNot(gomega.Succeed())
		})

		ginkgo.It("rejects a wrong kind", func() {
			msg := minimal()
			msg.Kind = "GcpFirestoreIndex"
			gomega.Expect(validator.Validate(msg)).ToNot(gomega.Succeed())
		})

		ginkgo.It("rejects a missing metadata", func() {
			msg := minimal()
			msg.Metadata = nil
			gomega.Expect(validator.Validate(msg)).ToNot(gomega.Succeed())
		})

		ginkgo.It("rejects a missing spec", func() {
			msg := minimal()
			msg.Spec = nil
			gomega.Expect(validator.Validate(msg)).ToNot(gomega.Succeed())
		})
	})

	// ──────────────── Identity ────────────────

	ginkgo.Describe("project, database, collection and field", func() {
		ginkgo.It("accepts literal project and database values", func() {
			msg := minimal()
			msg.Spec.ProjectId = litRef("my-gcp-project")
			msg.Spec.Database = litRef("app-db")
			gomega.Expect(validator.Validate(msg)).To(gomega.Succeed())
		})

		ginkgo.It("accepts a database reference", func() {
			msg := minimal()
			msg.Spec.Database = dbRef()
			gomega.Expect(validator.Validate(msg)).To(gomega.Succeed())
		})

		ginkgo.It("accepts an omitted database (the project's default database)", func() {
			msg := minimal()
			msg.Spec.Database = nil
			gomega.Expect(validator.Validate(msg)).To(gomega.Succeed())
		})

		ginkgo.It("requires collection", func() {
			msg := minimal()
			msg.Spec.Collection = ""
			gomega.Expect(validator.Validate(msg)).ToNot(gomega.Succeed())
		})

		ginkgo.It("rejects a collection path instead of a collection group ID", func() {
			msg := minimal()
			msg.Spec.Collection = "users/alice/sessions"
			expectViolation(msg, "collection_is_one_id")
		})

		ginkgo.It("requires field", func() {
			msg := minimal()
			msg.Spec.Field = ""
			gomega.Expect(validator.Validate(msg)).ToNot(gomega.Succeed())
		})

		ginkgo.It("accepts a nested and a backtick-quoted field path", func() {
			msg := minimal()
			msg.Spec.Field = "audit.`updated-at`"
			gomega.Expect(validator.Validate(msg)).To(gomega.Succeed())
		})
	})

	// ──────────────── index_config ────────────────

	ginkgo.Describe("index_config", func() {
		ginkgo.It("accepts an exemption with no TTL policy", func() {
			msg := minimal()
			msg.Spec.TtlConfig = nil
			msg.Spec.IndexConfig = &GcpFirestoreFieldIndexConfig{Exempt: proto.Bool(true)}
			gomega.Expect(validator.Validate(msg)).To(gomega.Succeed())
		})

		ginkgo.It("accepts a TTL field that is also exempt from indexing", func() {
			msg := minimal()
			msg.Spec.IndexConfig = &GcpFirestoreFieldIndexConfig{Exempt: proto.Bool(true)}
			gomega.Expect(validator.Validate(msg)).To(gomega.Succeed())
		})

		ginkgo.It("accepts an explicit list of indexes at both scopes", func() {
			msg := minimal()
			msg.Spec.TtlConfig = nil
			msg.Spec.IndexConfig = &GcpFirestoreFieldIndexConfig{
				Indexes: []*GcpFirestoreFieldIndex{
					{Order: "ASCENDING"},
					{Order: "ASCENDING", QueryScope: "COLLECTION_GROUP"},
					{Order: "DESCENDING", QueryScope: "COLLECTION"},
					{ArrayConfig: "CONTAINS"},
				},
			}
			gomega.Expect(validator.Validate(msg)).To(gomega.Succeed())
		})

		ginkgo.It("rejects an index_config that names neither indexes nor exempt", func() {
			msg := minimal()
			msg.Spec.IndexConfig = &GcpFirestoreFieldIndexConfig{}
			expectViolation(msg, "index_config_says_which_indexes")
		})

		ginkgo.It("rejects exempt: false with no indexes", func() {
			msg := minimal()
			msg.Spec.IndexConfig = &GcpFirestoreFieldIndexConfig{Exempt: proto.Bool(false)}
			expectViolation(msg, "index_config_says_which_indexes")
		})

		ginkgo.It("accepts exempt: false beside indexes", func() {
			msg := minimal()
			msg.Spec.IndexConfig = &GcpFirestoreFieldIndexConfig{
				Exempt:  proto.Bool(false),
				Indexes: []*GcpFirestoreFieldIndex{{Order: "ASCENDING"}},
			}
			gomega.Expect(validator.Validate(msg)).To(gomega.Succeed())
		})

		ginkgo.It("rejects exempt: true beside indexes", func() {
			msg := minimal()
			msg.Spec.IndexConfig = &GcpFirestoreFieldIndexConfig{
				Exempt:  proto.Bool(true),
				Indexes: []*GcpFirestoreFieldIndex{{Order: "ASCENDING"}},
			}
			expectViolation(msg, "exempt_forbids_indexes")
		})

		ginkgo.It("rejects the same index listed twice", func() {
			msg := minimal()
			msg.Spec.IndexConfig = &GcpFirestoreFieldIndexConfig{
				Indexes: []*GcpFirestoreFieldIndex{
					{Order: "ASCENDING"},
					{Order: "ASCENDING"},
				},
			}
			expectViolation(msg, "indexes_unique")
		})

		ginkgo.It("treats an empty query_scope as COLLECTION when checking for repeats", func() {
			msg := minimal()
			msg.Spec.IndexConfig = &GcpFirestoreFieldIndexConfig{
				Indexes: []*GcpFirestoreFieldIndex{
					{ArrayConfig: "CONTAINS"},
					{ArrayConfig: "CONTAINS", QueryScope: "COLLECTION"},
				},
			}
			expectViolation(msg, "indexes_unique")
		})

		ginkgo.It("rejects an index with neither order nor array_config", func() {
			msg := minimal()
			msg.Spec.IndexConfig = &GcpFirestoreFieldIndexConfig{
				Indexes: []*GcpFirestoreFieldIndex{{QueryScope: "COLLECTION_GROUP"}},
			}
			expectViolation(msg, "exactly_one_index_kind")
		})

		ginkgo.It("rejects an index with both order and array_config", func() {
			msg := minimal()
			msg.Spec.IndexConfig = &GcpFirestoreFieldIndexConfig{
				Indexes: []*GcpFirestoreFieldIndex{{Order: "ASCENDING", ArrayConfig: "CONTAINS"}},
			}
			expectViolation(msg, "exactly_one_index_kind")
		})

		ginkgo.It("rejects an unknown order", func() {
			msg := minimal()
			msg.Spec.IndexConfig = &GcpFirestoreFieldIndexConfig{
				Indexes: []*GcpFirestoreFieldIndex{{Order: "ASC"}},
			}
			expectViolation(msg, "order_valid_value")
		})

		ginkgo.It("rejects an unknown array_config", func() {
			msg := minimal()
			msg.Spec.IndexConfig = &GcpFirestoreFieldIndexConfig{
				Indexes: []*GcpFirestoreFieldIndex{{ArrayConfig: "CONTAINS_ANY"}},
			}
			expectViolation(msg, "array_config_valid_value")
		})

		ginkgo.It("rejects an unknown query_scope", func() {
			msg := minimal()
			msg.Spec.IndexConfig = &GcpFirestoreFieldIndexConfig{
				Indexes: []*GcpFirestoreFieldIndex{{Order: "ASCENDING", QueryScope: "COLLECTION_RECURSIVE"}},
			}
			expectViolation(msg, "query_scope_valid_value")
		})

		ginkgo.It("accepts default indexes on the wildcard field", func() {
			msg := minimal()
			msg.Spec.Field = "*"
			msg.Spec.TtlConfig = nil
			msg.Spec.IndexConfig = &GcpFirestoreFieldIndexConfig{
				Indexes: []*GcpFirestoreFieldIndex{{Order: "ASCENDING"}},
			}
			gomega.Expect(validator.Validate(msg)).To(gomega.Succeed())
		})
	})

	// ──────────────── ttl_config ────────────────

	ginkgo.Describe("ttl_config", func() {
		ginkgo.It("accepts an expiration offset", func() {
			msg := minimal()
			msg.Spec.TtlConfig.ExpirationOffset = "2592000s"
			gomega.Expect(validator.Validate(msg)).To(gomega.Succeed())
		})

		ginkgo.It("accepts the smallest and largest offsets", func() {
			for _, offset := range []string{"1s", "2147483647s"} {
				msg := minimal()
				msg.Spec.TtlConfig.ExpirationOffset = offset
				gomega.Expect(validator.Validate(msg)).To(gomega.Succeed(), offset)
			}
		})

		ginkgo.It("rejects offsets outside the range or not in whole seconds", func() {
			for _, offset := range []string{"0s", "2147483648s", "30d", "1.5s", "60", "-60s", strings.Repeat("9", 11) + "s"} {
				msg := minimal()
				msg.Spec.TtlConfig.ExpirationOffset = offset
				expectViolation(msg, "expiration_offset_valid")
			}
		})

		ginkgo.It("accepts enabled: true stated explicitly beside an offset", func() {
			msg := minimal()
			msg.Spec.TtlConfig.Enabled = proto.Bool(true)
			msg.Spec.TtlConfig.ExpirationOffset = "3600s"
			gomega.Expect(validator.Validate(msg)).To(gomega.Succeed())
		})

		ginkgo.It("accepts enabled: false with no offset (the block kept, TTL off)", func() {
			msg := minimal()
			msg.Spec.TtlConfig.Enabled = proto.Bool(false)
			gomega.Expect(validator.Validate(msg)).To(gomega.Succeed())
		})

		ginkgo.It("rejects an offset while TTL is off", func() {
			msg := minimal()
			msg.Spec.TtlConfig.Enabled = proto.Bool(false)
			msg.Spec.TtlConfig.ExpirationOffset = "3600s"
			expectViolation(msg, "expiration_offset_requires_ttl_on")
		})

		ginkgo.It("rejects a TTL policy on the wildcard field", func() {
			msg := minimal()
			msg.Spec.Field = "*"
			expectViolation(msg, "wildcard_field_has_no_ttl")
		})

		ginkgo.It("rejects a TTL policy stated on explicitly on the wildcard field", func() {
			msg := minimal()
			msg.Spec.Field = "*"
			msg.Spec.TtlConfig.Enabled = proto.Bool(true)
			expectViolation(msg, "wildcard_field_has_no_ttl")
		})

		ginkgo.It("accepts a TTL block switched off on the wildcard field", func() {
			msg := minimal()
			msg.Spec.Field = "*"
			msg.Spec.TtlConfig.Enabled = proto.Bool(false)
			msg.Spec.IndexConfig = &GcpFirestoreFieldIndexConfig{
				Indexes: []*GcpFirestoreFieldIndex{{Order: "ASCENDING"}},
			}
			gomega.Expect(validator.Validate(msg)).To(gomega.Succeed())
		})
	})

	// ──────────────── Lifecycle ────────────────

	ginkgo.Describe("deletion_policy and skip_wait", func() {
		ginkgo.It("accepts every deletion policy", func() {
			for _, policy := range []string{"", "DELETE", "PREVENT", "ABANDON"} {
				msg := minimal()
				msg.Spec.DeletionPolicy = policy
				gomega.Expect(validator.Validate(msg)).To(gomega.Succeed(), policy)
			}
		})

		ginkgo.It("rejects an unknown deletion policy", func() {
			msg := minimal()
			msg.Spec.DeletionPolicy = "RETAIN"
			expectViolation(msg, "valid_deletion_policy")
		})

		ginkgo.It("accepts skip_wait", func() {
			msg := minimal()
			msg.Spec.SkipWait = true
			gomega.Expect(validator.Validate(msg)).To(gomega.Succeed())
		})
	})
})
