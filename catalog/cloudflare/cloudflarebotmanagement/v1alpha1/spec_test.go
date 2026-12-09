package cloudflarebotmanagementv1alpha1

import (
	"testing"

	"buf.build/go/protovalidate"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	"github.com/plantonhq/planton/shared"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
	"google.golang.org/protobuf/proto"
)

func TestCloudflareBotManagementSpec(t *testing.T) {
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "CloudflareBotManagementSpec Custom Validation Tests")
}

func zoneRef() *foreignkeyv1.StringValueOrRef {
	return &foreignkeyv1.StringValueOrRef{
		LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: "0da42c8d2132a9ddaf714f9e7c920711"},
	}
}

func validBotManagement(spec *CloudflareBotManagementSpec) *CloudflareBotManagement {
	return &CloudflareBotManagement{
		ApiVersion: "cloudflare.planton.dev/v1alpha1",
		Kind:       "CloudflareBotManagement",
		Metadata: &shared.CatalogObjectMetadata{
			Name: "test-bot-management",
		},
		Spec: spec,
	}
}

var _ = ginkgo.Describe("CloudflareBotManagementSpec Custom Validation Tests", func() {

	ginkgo.Describe("When valid input is passed", func() {

		ginkgo.It("should accept a free-plan fight-mode toggle", func() {
			input := validBotManagement(&CloudflareBotManagementSpec{
				ZoneId:    zoneRef(),
				FightMode: proto.Bool(true),
			})
			gomega.Expect(protovalidate.Validate(input)).To(gomega.BeNil())
		})

		ginkgo.It("should accept an SBFM configuration", func() {
			input := validBotManagement(&CloudflareBotManagementSpec{
				ZoneId:                       zoneRef(),
				SbfmDefinitelyAutomated:      proto.String("managed_challenge"),
				SbfmLikelyAutomated:          proto.String("allow"),
				SbfmVerifiedBots:             proto.String("allow"),
				SbfmStaticResourceProtection: proto.Bool(false),
				OptimizeWordpress:            proto.Bool(true),
			})
			gomega.Expect(protovalidate.Validate(input)).To(gomega.BeNil())
		})

		ginkgo.It("should accept AI-crawler controls", func() {
			input := validBotManagement(&CloudflareBotManagementSpec{
				ZoneId:             zoneRef(),
				AiBotsProtection:   proto.String("only_on_ad_pages"),
				CrawlerProtection:  proto.String("enabled"),
				CfRobotsVariant:    proto.String("policy_only"),
				IsRobotsTxtManaged: true,
			})
			gomega.Expect(protovalidate.Validate(input)).To(gomega.BeNil())
		})

		ginkgo.It("should accept a managed robots.txt alone", func() {
			input := validBotManagement(&CloudflareBotManagementSpec{
				ZoneId:             zoneRef(),
				IsRobotsTxtManaged: true,
			})
			gomega.Expect(protovalidate.Validate(input)).To(gomega.BeNil())
		})

		ginkgo.It("should accept the per-category AI crawler policies and personal-agent actions", func() {
			input := validBotManagement(&CloudflareBotManagementSpec{
				ZoneId:                   zoneRef(),
				AiTraining:               proto.String("disallow"),
				AiUser:                   proto.String("only_on_ad_pages"),
				Aisearch:                 proto.String("block"),
				BotPreferenceSyncEnabled: proto.Bool(true),
				AiAgents: &CloudflareBotManagementAiAgents{
					AnthropicAgent: proto.String("disabled"),
					GoogleAgent:    proto.String("block"),
					Instinct:       proto.String("only_on_ad_pages"),
					Muse:           proto.String("block"),
					OpenaiAgent:    proto.String("disabled"),
				},
			})
			gomega.Expect(protovalidate.Validate(input)).To(gomega.BeNil())
		})

		ginkgo.It("should accept ai_training beside ai_bots_protection disabled", func() {
			input := validBotManagement(&CloudflareBotManagementSpec{
				ZoneId:           zoneRef(),
				AiBotsProtection: proto.String("disabled"),
				AiTraining:       proto.String("block"),
			})
			gomega.Expect(protovalidate.Validate(input)).To(gomega.BeNil())
		})

		ginkgo.It("should accept JS detection API results alone", func() {
			input := validBotManagement(&CloudflareBotManagementSpec{
				ZoneId:               zoneRef(),
				JsdApiResultsEnabled: proto.Bool(false),
			})
			gomega.Expect(protovalidate.Validate(input)).To(gomega.BeNil())
		})

		ginkgo.It("should accept the AI-bot migration opt-out alone", func() {
			input := validBotManagement(&CloudflareBotManagementSpec{
				ZoneId:                zoneRef(),
				AiBotsMigrationOptOut: true,
			})
			gomega.Expect(protovalidate.Validate(input)).To(gomega.BeNil())
		})
	})

	ginkgo.Describe("When invalid input is passed", func() {

		ginkgo.It("should reject a spec that manages nothing", func() {
			input := validBotManagement(&CloudflareBotManagementSpec{
				ZoneId: zoneRef(),
			})
			gomega.Expect(protovalidate.Validate(input)).NotTo(gomega.BeNil())
		})

		ginkgo.It("should reject a missing zone_id", func() {
			input := validBotManagement(&CloudflareBotManagementSpec{
				FightMode: proto.Bool(true),
			})
			gomega.Expect(protovalidate.Validate(input)).NotTo(gomega.BeNil())
		})

		ginkgo.It("should reject an unknown SBFM action", func() {
			input := validBotManagement(&CloudflareBotManagementSpec{
				ZoneId:                  zoneRef(),
				SbfmDefinitelyAutomated: proto.String("challenge"),
			})
			gomega.Expect(protovalidate.Validate(input)).NotTo(gomega.BeNil())
		})

		ginkgo.It("should reject managed_challenge on verified bots (allow|block only)", func() {
			input := validBotManagement(&CloudflareBotManagementSpec{
				ZoneId:           zoneRef(),
				SbfmVerifiedBots: proto.String("managed_challenge"),
			})
			gomega.Expect(protovalidate.Validate(input)).NotTo(gomega.BeNil())
		})

		ginkgo.It("should reject an unknown ai_bots_protection value", func() {
			input := validBotManagement(&CloudflareBotManagementSpec{
				ZoneId:           zoneRef(),
				AiBotsProtection: proto.String("enabled"),
			})
			gomega.Expect(protovalidate.Validate(input)).NotTo(gomega.BeNil())
		})

		ginkgo.It("should reject a spec whose only settings are the two default-false flags left false", func() {
			input := validBotManagement(&CloudflareBotManagementSpec{
				ZoneId:                zoneRef(),
				IsRobotsTxtManaged:    false,
				AiBotsMigrationOptOut: false,
			})
			gomega.Expect(protovalidate.Validate(input)).NotTo(gomega.BeNil())
		})

		ginkgo.It("should reject ai_training with ai_bots_protection blocking", func() {
			for _, protection := range []string{"block", "only_on_ad_pages"} {
				input := validBotManagement(&CloudflareBotManagementSpec{
					ZoneId:           zoneRef(),
					AiBotsProtection: proto.String(protection),
					AiTraining:       proto.String("disallow"),
				})
				gomega.Expect(protovalidate.Validate(input)).NotTo(gomega.BeNil())
			}
		})

		ginkgo.It("should reject disallow for ai_user and aisearch (training-only value)", func() {
			gomega.Expect(protovalidate.Validate(validBotManagement(&CloudflareBotManagementSpec{
				ZoneId: zoneRef(),
				AiUser: proto.String("disallow"),
			}))).NotTo(gomega.BeNil())
			gomega.Expect(protovalidate.Validate(validBotManagement(&CloudflareBotManagementSpec{
				ZoneId:   zoneRef(),
				Aisearch: proto.String("disallow"),
			}))).NotTo(gomega.BeNil())
		})

		ginkgo.It("should reject an unknown ai_training value", func() {
			input := validBotManagement(&CloudflareBotManagementSpec{
				ZoneId:     zoneRef(),
				AiTraining: proto.String("allow"),
			})
			gomega.Expect(protovalidate.Validate(input)).NotTo(gomega.BeNil())
		})

		ginkgo.It("should reject an empty ai_agents block", func() {
			input := validBotManagement(&CloudflareBotManagementSpec{
				ZoneId:   zoneRef(),
				AiAgents: &CloudflareBotManagementAiAgents{},
			})
			gomega.Expect(protovalidate.Validate(input)).NotTo(gomega.BeNil())
		})

		ginkgo.It("should reject an unknown personal-agent action", func() {
			input := validBotManagement(&CloudflareBotManagementSpec{
				ZoneId:   zoneRef(),
				AiAgents: &CloudflareBotManagementAiAgents{OpenaiAgent: proto.String("challenge")},
			})
			gomega.Expect(protovalidate.Validate(input)).NotTo(gomega.BeNil())
		})
	})
})
