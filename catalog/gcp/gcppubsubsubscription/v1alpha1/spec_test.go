package gcppubsubsubscriptionv1alpha1

import (
	"strings"
	"testing"

	"buf.build/go/protovalidate"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	"github.com/plantonhq/planton/shared"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
)

func TestSuite(t *testing.T) {
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "GcpPubSubSubscriptionSpec Suite")
}

var _ = ginkgo.Describe("GcpPubSubSubscriptionSpec", func() {
	var validator protovalidate.Validator

	ginkgo.BeforeEach(func() {
		var err error
		validator, err = protovalidate.New()
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	// Helper for StringValueOrRef with a literal value.
	svr := func(v string) *foreignkeyv1.StringValueOrRef {
		return &foreignkeyv1.StringValueOrRef{
			LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: v},
		}
	}

	// Helper to build a minimal valid GcpPubSubSubscription.
	minimal := func() *GcpPubSubSubscription {
		return &GcpPubSubSubscription{
			ApiVersion: "gcp.planton.dev/v1alpha1",
			Kind:       "GcpPubSubSubscription",
			Metadata: &shared.CatalogObjectMetadata{
				Name: "test-pubsub-subscription",
			},
			Spec: &GcpPubSubSubscriptionSpec{
				ProjectId: &foreignkeyv1.StringValueOrRef{
					LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{
						Value: "my-gcp-project",
					},
				},
				SubscriptionName: "my-test-subscription",
				Topic: &foreignkeyv1.StringValueOrRef{
					LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{
						Value: "projects/my-gcp-project/topics/my-topic",
					},
				},
			},
		}
	}

	// ──────────────── Positive Cases ────────────────

	ginkgo.It("should accept a minimal valid spec (project_id + subscription_name + topic)", func() {
		msg := minimal()
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept subscription_name at minimum boundary (3 chars)", func() {
		msg := minimal()
		msg.Spec.SubscriptionName = "abc"
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept subscription_name at maximum boundary (255 chars)", func() {
		msg := minimal()
		msg.Spec.SubscriptionName = "a" + strings.Repeat("b", 254)
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept subscription_name with hyphens, underscores, dots, tildes", func() {
		msg := minimal()
		msg.Spec.SubscriptionName = "events.v2~staging-sub_01"
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept spec with ack_deadline_seconds at minimum (10)", func() {
		msg := minimal()
		msg.Spec.AckDeadlineSeconds = 10
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept spec with ack_deadline_seconds at maximum (600)", func() {
		msg := minimal()
		msg.Spec.AckDeadlineSeconds = 600
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept spec with ack_deadline_seconds at zero (default)", func() {
		msg := minimal()
		msg.Spec.AckDeadlineSeconds = 0
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept spec with message_retention_duration", func() {
		msg := minimal()
		msg.Spec.MessageRetentionDuration = "604800s"
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept spec with retain_acked_messages", func() {
		msg := minimal()
		msg.Spec.RetainAckedMessages = true
		msg.Spec.MessageRetentionDuration = "604800s"
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept spec with expiration_policy (finite TTL)", func() {
		msg := minimal()
		msg.Spec.ExpirationPolicy = &GcpPubSubSubscriptionExpirationPolicy{
			Ttl: "2592000s",
		}
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept spec with expiration_policy (never expires)", func() {
		msg := minimal()
		msg.Spec.ExpirationPolicy = &GcpPubSubSubscriptionExpirationPolicy{
			Ttl: "",
		}
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept spec with filter", func() {
		msg := minimal()
		msg.Spec.Filter = `attributes.type = "important"`
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept spec with enable_message_ordering", func() {
		msg := minimal()
		msg.Spec.EnableMessageOrdering = true
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept spec with enable_exactly_once_delivery", func() {
		msg := minimal()
		msg.Spec.EnableExactlyOnceDelivery = true
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept spec with push_config and OIDC token", func() {
		msg := minimal()
		msg.Spec.PushConfig = &GcpPubSubSubscriptionPushConfig{
			PushEndpoint: svr("https://example.com/push"),
			OidcToken: &GcpPubSubSubscriptionPushConfigOidcToken{
				ServiceAccountEmail: svr("push-sa@my-gcp-project.iam.gserviceaccount.com"),
				Audience:            "https://example.com",
			},
		}
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept spec with push_config endpoint as a reference", func() {
		msg := minimal()
		msg.Spec.PushConfig = &GcpPubSubSubscriptionPushConfig{
			PushEndpoint: &foreignkeyv1.StringValueOrRef{
				LiteralOrRef: &foreignkeyv1.StringValueOrRef_ValueFrom{
					ValueFrom: &foreignkeyv1.ValueFromRef{Name: "consumer-service"},
				},
			},
		}
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept the explicit default arms (pubsub_wrapper and text_config)", func() {
		msg := minimal()
		msg.Spec.PushConfig = &GcpPubSubSubscriptionPushConfig{
			PushEndpoint: svr("https://example.com/webhook"),
			Wrapper:      &GcpPubSubSubscriptionPushConfig_PubsubWrapper{PubsubWrapper: &GcpPubSubSubscriptionPushConfigPubsubWrapper{}},
		}
		gomega.Expect(validator.Validate(msg)).To(gomega.Succeed())

		msg = minimal()
		msg.Spec.CloudStorageConfig = &GcpPubSubSubscriptionCloudStorageConfig{
			Bucket:       svr("my-text-bucket"),
			OutputFormat: &GcpPubSubSubscriptionCloudStorageConfig_TextConfig{TextConfig: &GcpPubSubSubscriptionCloudStorageConfigTextConfig{}},
		}
		gomega.Expect(validator.Validate(msg)).To(gomega.Succeed())
	})

	ginkgo.It("should accept a push to a Cloud Run function with the topic in the path", func() {
		msg := minimal()
		msg.Spec.PushConfig = &GcpPubSubSubscriptionPushConfig{
			PushEndpoint:       svr("https://reminders-abc123-ew.a.run.app"),
			IncludeTopicInPath: true,
			OidcToken: &GcpPubSubSubscriptionPushConfigOidcToken{
				ServiceAccountEmail: svr("reminders-trigger@my-gcp-project.iam.gserviceaccount.com"),
			},
		}
		gomega.Expect(validator.Validate(msg)).To(gomega.Succeed())
	})

	ginkgo.It("should accept spec with push_config and no_wrapper", func() {
		msg := minimal()
		msg.Spec.PushConfig = &GcpPubSubSubscriptionPushConfig{
			PushEndpoint: svr("https://example.com/webhook"),
			Wrapper: &GcpPubSubSubscriptionPushConfig_NoWrapper{
				NoWrapper: &GcpPubSubSubscriptionPushConfigNoWrapper{
					WriteMetadata: true,
				},
			},
		}
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept spec with bigquery_config using topic schema", func() {
		msg := minimal()
		msg.Spec.BigqueryConfig = &GcpPubSubSubscriptionBigQueryConfig{
			Table:          svr("my-project.my_dataset.my_table"),
			UseTopicSchema: true,
			WriteMetadata:  true,
		}
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept spec with bigquery_config using table schema", func() {
		msg := minimal()
		msg.Spec.BigqueryConfig = &GcpPubSubSubscriptionBigQueryConfig{
			Table:             svr("my-project.my_dataset.my_table"),
			UseTableSchema:    true,
			DropUnknownFields: true,
		}
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept spec with cloud_storage_config", func() {
		msg := minimal()
		msg.Spec.CloudStorageConfig = &GcpPubSubSubscriptionCloudStorageConfig{
			Bucket: &foreignkeyv1.StringValueOrRef{
				LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{
					Value: "my-archive-bucket",
				},
			},
			FilenamePrefix: "pubsub/",
			FilenameSuffix: ".json",
			MaxBytes:       10485760,
			MaxDuration:    "300s",
		}
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept spec with cloud_storage_config and avro_config", func() {
		msg := minimal()
		msg.Spec.CloudStorageConfig = &GcpPubSubSubscriptionCloudStorageConfig{
			Bucket: &foreignkeyv1.StringValueOrRef{
				LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{
					Value: "my-avro-bucket",
				},
			},
			OutputFormat: &GcpPubSubSubscriptionCloudStorageConfig_AvroConfig{
				AvroConfig: &GcpPubSubSubscriptionCloudStorageConfigAvroConfig{
					UseTopicSchema: true,
					WriteMetadata:  true,
				},
			},
		}
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept spec with dead_letter_policy", func() {
		msg := minimal()
		msg.Spec.DeadLetterPolicy = &GcpPubSubSubscriptionDeadLetterPolicy{
			DeadLetterTopic: &foreignkeyv1.StringValueOrRef{
				LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{
					Value: "projects/my-gcp-project/topics/my-dead-letter-topic",
				},
			},
			MaxDeliveryAttempts: 10,
		}
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept spec with dead_letter_policy at min attempts (5)", func() {
		msg := minimal()
		msg.Spec.DeadLetterPolicy = &GcpPubSubSubscriptionDeadLetterPolicy{
			DeadLetterTopic: &foreignkeyv1.StringValueOrRef{
				LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{
					Value: "projects/my-gcp-project/topics/dlq",
				},
			},
			MaxDeliveryAttempts: 5,
		}
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept spec with dead_letter_policy at max attempts (100)", func() {
		msg := minimal()
		msg.Spec.DeadLetterPolicy = &GcpPubSubSubscriptionDeadLetterPolicy{
			DeadLetterTopic: &foreignkeyv1.StringValueOrRef{
				LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{
					Value: "projects/my-gcp-project/topics/dlq",
				},
			},
			MaxDeliveryAttempts: 100,
		}
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept spec with retry_policy", func() {
		msg := minimal()
		msg.Spec.RetryPolicy = &GcpPubSubSubscriptionRetryPolicy{
			MinimumBackoff: "10s",
			MaximumBackoff: "600s",
		}
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept a fully-loaded pull subscription", func() {
		msg := minimal()
		msg.Spec.AckDeadlineSeconds = 60
		msg.Spec.MessageRetentionDuration = "1209600s"
		msg.Spec.RetainAckedMessages = true
		msg.Spec.ExpirationPolicy = &GcpPubSubSubscriptionExpirationPolicy{Ttl: ""}
		msg.Spec.Filter = `attributes.priority = "high"`
		msg.Spec.EnableMessageOrdering = true
		msg.Spec.EnableExactlyOnceDelivery = true
		msg.Spec.DeadLetterPolicy = &GcpPubSubSubscriptionDeadLetterPolicy{
			DeadLetterTopic: &foreignkeyv1.StringValueOrRef{
				LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{
					Value: "projects/p/topics/dlq",
				},
			},
			MaxDeliveryAttempts: 20,
		}
		msg.Spec.RetryPolicy = &GcpPubSubSubscriptionRetryPolicy{
			MinimumBackoff: "30s",
			MaximumBackoff: "300s",
		}
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept user labels", func() {
		msg := minimal()
		msg.Spec.Labels = map[string]string{
			"team":        "payments",
			"cost-center": "cc-1234",
		}
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept a subscription name containing goog when not a prefix", func() {
		msg := minimal()
		msg.Spec.SubscriptionName = "my-google-events-sub"
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept a message transform (javascript udf)", func() {
		msg := minimal()
		msg.Spec.MessageTransforms = []*GcpPubSubSubscriptionMessageTransform{
			{
				JavascriptUdf: &GcpPubSubSubscriptionMessageTransformJavascriptUdf{
					FunctionName: "reshapeForConsumer",
					Code:         "function reshapeForConsumer(message, metadata) { return message; }",
				},
			},
		}
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept a disabled message transform", func() {
		msg := minimal()
		msg.Spec.MessageTransforms = []*GcpPubSubSubscriptionMessageTransform{
			{
				JavascriptUdf: &GcpPubSubSubscriptionMessageTransformJavascriptUdf{
					FunctionName: "normalize",
					Code:         "function normalize(message, metadata) { return message; }",
				},
				Disabled: true,
			},
		}
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	// ──────────────── Negative Cases ────────────────

	ginkgo.It("should accept an omitted project_id (ambient project)", func() {
		msg := minimal()
		msg.Spec.ProjectId = nil
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should reject a subscription name with the reserved goog prefix", func() {
		msg := minimal()
		msg.Spec.SubscriptionName = "goog-events-sub"
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("should reject a message transform missing function_name", func() {
		msg := minimal()
		msg.Spec.MessageTransforms = []*GcpPubSubSubscriptionMessageTransform{
			{
				JavascriptUdf: &GcpPubSubSubscriptionMessageTransformJavascriptUdf{
					Code: "function f(message, metadata) { return message; }",
				},
			},
		}
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("should reject a message transform with no transform arm", func() {
		msg := minimal()
		msg.Spec.MessageTransforms = []*GcpPubSubSubscriptionMessageTransform{
			{Disabled: true},
		}
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("should accept an ai_inference message transform", func() {
		msg := minimal()
		msg.Spec.MessageTransforms = []*GcpPubSubSubscriptionMessageTransform{
			{
				AiInference: &GcpPubSubSubscriptionMessageTransformAiInference{
					Endpoint:            svr("projects/my-project/locations/us-central1/endpoints/1234567890"),
					ServiceAccountEmail: svr("sa@project.iam.gserviceaccount.com"),
					UnstructuredInference: &GcpPubSubSubscriptionMessageTransformAiInferenceUnstructuredInference{
						Parameters: map[string]string{"temperature": "0.2"},
					},
				},
			},
		}
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should reject a message transform with both javascript_udf and ai_inference", func() {
		msg := minimal()
		msg.Spec.MessageTransforms = []*GcpPubSubSubscriptionMessageTransform{
			{
				JavascriptUdf: &GcpPubSubSubscriptionMessageTransformJavascriptUdf{
					FunctionName: "f",
					Code:         "function f(message, metadata) { return message; }",
				},
				AiInference: &GcpPubSubSubscriptionMessageTransformAiInference{
					Endpoint: svr("projects/my-project/locations/us-central1/endpoints/1234567890"),
				},
			},
		}
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("should reject an ai_inference transform missing endpoint", func() {
		msg := minimal()
		msg.Spec.MessageTransforms = []*GcpPubSubSubscriptionMessageTransform{
			{
				AiInference: &GcpPubSubSubscriptionMessageTransformAiInference{
					ServiceAccountEmail: svr("sa@project.iam.gserviceaccount.com"),
				},
			},
		}
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("should accept resource manager tags", func() {
		msg := minimal()
		msg.Spec.ResourceManagerTags = map[string]string{
			"tagKeys/123456789": "tagValues/987654321",
		}
		err := validator.Validate(msg)
		gomega.Expect(err).ToNot(gomega.HaveOccurred())
	})

	ginkgo.It("should accept each valid deletion_policy value", func() {
		for _, policy := range []string{"", "DELETE", "PREVENT", "ABANDON"} {
			msg := minimal()
			msg.Spec.DeletionPolicy = policy
			err := validator.Validate(msg)
			gomega.Expect(err).ToNot(gomega.HaveOccurred(), "deletion_policy %q should be accepted", policy)
		}
	})

	ginkgo.It("should reject an invalid deletion_policy value", func() {
		msg := minimal()
		msg.Spec.DeletionPolicy = "KEEP"
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("should reject when subscription_name is empty", func() {
		msg := minimal()
		msg.Spec.SubscriptionName = ""
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("should reject subscription_name shorter than 3 characters", func() {
		msg := minimal()
		msg.Spec.SubscriptionName = "ab"
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("should reject subscription_name longer than 255 characters", func() {
		msg := minimal()
		msg.Spec.SubscriptionName = "a" + strings.Repeat("b", 255)
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("should reject subscription_name starting with a digit", func() {
		msg := minimal()
		msg.Spec.SubscriptionName = "1my-sub"
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("should reject subscription_name starting with a hyphen", func() {
		msg := minimal()
		msg.Spec.SubscriptionName = "-my-sub"
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("should reject subscription_name with spaces", func() {
		msg := minimal()
		msg.Spec.SubscriptionName = "my invalid sub"
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("should reject subscription_name with special characters (hash)", func() {
		msg := minimal()
		msg.Spec.SubscriptionName = "my#sub"
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("should reject when topic is missing", func() {
		msg := minimal()
		msg.Spec.Topic = nil
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("should reject ack_deadline_seconds below minimum (9)", func() {
		msg := minimal()
		msg.Spec.AckDeadlineSeconds = 9
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("should reject ack_deadline_seconds above maximum (601)", func() {
		msg := minimal()
		msg.Spec.AckDeadlineSeconds = 601
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("should reject filter longer than 256 bytes", func() {
		msg := minimal()
		msg.Spec.Filter = strings.Repeat("a", 257)
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("should reject max_delivery_attempts below minimum (4)", func() {
		msg := minimal()
		msg.Spec.DeadLetterPolicy = &GcpPubSubSubscriptionDeadLetterPolicy{
			DeadLetterTopic: &foreignkeyv1.StringValueOrRef{
				LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{
					Value: "projects/p/topics/dlq",
				},
			},
			MaxDeliveryAttempts: 4,
		}
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("should reject max_delivery_attempts above maximum (101)", func() {
		msg := minimal()
		msg.Spec.DeadLetterPolicy = &GcpPubSubSubscriptionDeadLetterPolicy{
			DeadLetterTopic: &foreignkeyv1.StringValueOrRef{
				LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{
					Value: "projects/p/topics/dlq",
				},
			},
			MaxDeliveryAttempts: 101,
		}
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("should reject push_config without push_endpoint", func() {
		msg := minimal()
		msg.Spec.PushConfig = &GcpPubSubSubscriptionPushConfig{}
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("should reject push_config with OIDC token missing service_account_email", func() {
		msg := minimal()
		msg.Spec.PushConfig = &GcpPubSubSubscriptionPushConfig{
			PushEndpoint: svr("https://example.com/push"),
			OidcToken: &GcpPubSubSubscriptionPushConfigOidcToken{
				Audience: "https://example.com",
			},
		}
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("should reject bigquery_config without table", func() {
		msg := minimal()
		msg.Spec.BigqueryConfig = &GcpPubSubSubscriptionBigQueryConfig{
			UseTopicSchema: true,
		}
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("should reject bigquery_config with both use_topic_schema and use_table_schema", func() {
		msg := minimal()
		msg.Spec.BigqueryConfig = &GcpPubSubSubscriptionBigQueryConfig{
			Table:          svr("my-project.dataset.table"),
			UseTopicSchema: true,
			UseTableSchema: true,
		}
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("should reject cloud_storage_config without bucket", func() {
		msg := minimal()
		msg.Spec.CloudStorageConfig = &GcpPubSubSubscriptionCloudStorageConfig{
			FilenamePrefix: "prefix/",
		}
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("should reject push_config and bigquery_config both set (mutual exclusion)", func() {
		msg := minimal()
		msg.Spec.PushConfig = &GcpPubSubSubscriptionPushConfig{
			PushEndpoint: svr("https://example.com/push"),
		}
		msg.Spec.BigqueryConfig = &GcpPubSubSubscriptionBigQueryConfig{
			Table: svr("project.dataset.table"),
		}
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("should reject push_config and cloud_storage_config both set (mutual exclusion)", func() {
		msg := minimal()
		msg.Spec.PushConfig = &GcpPubSubSubscriptionPushConfig{
			PushEndpoint: svr("https://example.com/push"),
		}
		msg.Spec.CloudStorageConfig = &GcpPubSubSubscriptionCloudStorageConfig{
			Bucket: &foreignkeyv1.StringValueOrRef{
				LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{
					Value: "my-bucket",
				},
			},
		}
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("should reject bigquery_config and cloud_storage_config both set (mutual exclusion)", func() {
		msg := minimal()
		msg.Spec.BigqueryConfig = &GcpPubSubSubscriptionBigQueryConfig{
			Table: svr("project.dataset.table"),
		}
		msg.Spec.CloudStorageConfig = &GcpPubSubSubscriptionCloudStorageConfig{
			Bucket: &foreignkeyv1.StringValueOrRef{
				LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{
					Value: "my-bucket",
				},
			},
		}
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("should reject when metadata is missing", func() {
		msg := minimal()
		msg.Metadata = nil
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})

	ginkgo.It("should reject when spec is missing", func() {
		msg := minimal()
		msg.Spec = nil
		err := validator.Validate(msg)
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
})
