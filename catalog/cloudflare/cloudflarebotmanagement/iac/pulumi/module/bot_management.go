package module

import (
	"github.com/pkg/errors"
	cloudflarebotmanagementv1alpha1 "github.com/plantonhq/planton/catalog/cloudflare/cloudflarebotmanagement/v1alpha1"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/botmanagement"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// botManagement applies the zone's Bot Management configuration. The surface is
// a zone SINGLETON: create adopts whatever configuration the zone already
// carries (the API's create is a PUT), unset spec fields are never sent (the
// zone keeps its current values) except is_robots_txt_managed and
// ai_bots_migration_opt_out, which the provider defaults to false and which
// are always sent, and destroy is a NO-OP at Cloudflare -- the last-applied
// configuration stays live. Retire a setting by applying its off
// value BEFORE destroying.
//
// Plan gates are Cloudflare's, enforced at the API: setting a field the zone's
// plan does not include fails at apply, and on non-entitled zones the API omits
// those fields from responses (the provider's own issue tracker records refresh
// drift for that case). Manage only what the plan includes.
func botManagement(
	ctx *pulumi.Context,
	locals *Locals,
	cloudflareProvider *cloudflaresdk.Provider,
) error {
	spec := locals.CloudflareBotManagement.Spec

	args := &botmanagement.BotManagementArgs{
		ZoneId: pulumi.String(spec.ZoneId.GetValue()),
	}

	if spec.FightMode != nil {
		args.FightMode = pulumi.BoolPtr(spec.GetFightMode())
	}
	if spec.SbfmDefinitelyAutomated != nil {
		args.SbfmDefinitelyAutomated = pulumi.StringPtr(spec.GetSbfmDefinitelyAutomated())
	}
	if spec.SbfmLikelyAutomated != nil {
		args.SbfmLikelyAutomated = pulumi.StringPtr(spec.GetSbfmLikelyAutomated())
	}
	if spec.SbfmVerifiedBots != nil {
		args.SbfmVerifiedBots = pulumi.StringPtr(spec.GetSbfmVerifiedBots())
	}
	if spec.SbfmStaticResourceProtection != nil {
		args.SbfmStaticResourceProtection = pulumi.BoolPtr(spec.GetSbfmStaticResourceProtection())
	}
	if spec.OptimizeWordpress != nil {
		args.OptimizeWordpress = pulumi.BoolPtr(spec.GetOptimizeWordpress())
	}
	if spec.AutoUpdateModel != nil {
		args.AutoUpdateModel = pulumi.BoolPtr(spec.GetAutoUpdateModel())
	}
	if spec.SuppressSessionScore != nil {
		args.SuppressSessionScore = pulumi.BoolPtr(spec.GetSuppressSessionScore())
	}
	if spec.EnableJs != nil {
		args.EnableJs = pulumi.BoolPtr(spec.GetEnableJs())
	}
	if spec.BmCookieEnabled != nil {
		args.BmCookieEnabled = pulumi.BoolPtr(spec.GetBmCookieEnabled())
	}
	if spec.AiBotsProtection != nil {
		args.AiBotsProtection = pulumi.StringPtr(spec.GetAiBotsProtection())
	}
	if spec.CrawlerProtection != nil {
		args.CrawlerProtection = pulumi.StringPtr(spec.GetCrawlerProtection())
	}
	if spec.ContentBotsProtection != nil {
		args.ContentBotsProtection = pulumi.StringPtr(spec.GetContentBotsProtection())
	}
	if spec.CfRobotsVariant != nil {
		args.CfRobotsVariant = pulumi.StringPtr(spec.GetCfRobotsVariant())
	}
	// The provider defaults both to false and sends that when they are left
	// out, so they are always sent: false unless the manifest says true.
	args.IsRobotsTxtManaged = pulumi.BoolPtr(spec.GetIsRobotsTxtManaged())
	args.AiBotsMigrationOptOut = pulumi.BoolPtr(spec.GetAiBotsMigrationOptOut())

	if spec.AiAgents != nil {
		args.AiAgents = buildAiAgents(spec.AiAgents)
	}
	if spec.AiTraining != nil {
		args.AiTraining = pulumi.StringPtr(spec.GetAiTraining())
	}
	if spec.AiUser != nil {
		args.AiUser = pulumi.StringPtr(spec.GetAiUser())
	}
	if spec.Aisearch != nil {
		args.Aisearch = pulumi.StringPtr(spec.GetAisearch())
	}
	if spec.BotPreferenceSyncEnabled != nil {
		args.BotPreferenceSyncEnabled = pulumi.BoolPtr(spec.GetBotPreferenceSyncEnabled())
	}
	if spec.JsdApiResultsEnabled != nil {
		args.JsdApiResultsEnabled = pulumi.BoolPtr(spec.GetJsdApiResultsEnabled())
	}

	_, err := botmanagement.NewBotManagement(
		ctx,
		"bot_management",
		args,
		pulumi.Provider(cloudflareProvider),
	)
	if err != nil {
		return errors.Wrap(err, "failed to apply bot management configuration")
	}

	ctx.Export(OpZoneId, pulumi.String(spec.ZoneId.GetValue()))

	return nil
}

// buildAiAgents maps the per-agent actions; an agent left unset stays nil so
// the zone keeps its current action for it.
func buildAiAgents(agents *cloudflarebotmanagementv1alpha1.CloudflareBotManagementAiAgents) botmanagement.BotManagementAiAgentsPtrInput {
	args := botmanagement.BotManagementAiAgentsArgs{}
	if agents.AnthropicAgent != nil {
		args.AnthropicAgent = pulumi.StringPtr(agents.GetAnthropicAgent())
	}
	if agents.GoogleAgent != nil {
		args.GoogleAgent = pulumi.StringPtr(agents.GetGoogleAgent())
	}
	if agents.Instinct != nil {
		args.Instinct = pulumi.StringPtr(agents.GetInstinct())
	}
	if agents.Muse != nil {
		args.Muse = pulumi.StringPtr(agents.GetMuse())
	}
	if agents.OpenaiAgent != nil {
		args.OpenaiAgent = pulumi.StringPtr(agents.GetOpenaiAgent())
	}
	return args
}
