package module

import (
	"github.com/pkg/errors"
	cloudflarezerotrustmcpportalv1alpha1 "github.com/plantonhq/planton/catalog/cloudflare/cloudflarezerotrustmcpportal/v1alpha1"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk"
	"github.com/plantonhq/planton/pkg/cloudflare/cloudflaresdk/zerotrustaccessaicontrolsmcpportal"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// mcpPortal publishes the MCP portal. The portal's id is user-supplied and
// forces replacement; hostname and name update in place. The servers rows
// are an ordered list at the provider: they are sent in declaration order,
// and reordering spec rows is an in-place update.
func mcpPortal(
	ctx *pulumi.Context,
	locals *Locals,
	cloudflareProvider *cloudflaresdk.Provider,
) error {
	spec := locals.CloudflareZeroTrustMcpPortal.Spec

	args := &zerotrustaccessaicontrolsmcpportal.ZeroTrustAccessAiControlsMcpPortalArgs{
		AccountId:                            pulumi.String(spec.AccountId),
		ZeroTrustAccessAiControlsMcpPortalId: pulumi.String(spec.PortalId),
		Hostname:                             pulumi.String(spec.Hostname),
		Name:                                 pulumi.String(spec.Name),
	}

	if spec.Description != "" {
		args.Description = pulumi.String(spec.Description)
	}
	// code_mode is sent only when declared: a new portal then starts at
	// opt_in, and an existing portal keeps the policy it holds.
	if spec.CodeMode != nil {
		args.CodeMode = pulumi.StringPtr(spec.GetCodeMode())
	}
	if spec.SecureWebGateway != nil {
		args.SecureWebGateway = pulumi.BoolPtr(spec.GetSecureWebGateway())
	}

	if len(spec.Servers) > 0 {
		servers := zerotrustaccessaicontrolsmcpportal.ZeroTrustAccessAiControlsMcpPortalServerArray{}
		for _, server := range spec.Servers {
			servers = append(servers, buildServerRow(server))
		}
		args.Servers = servers
	}

	createdPortal, err := zerotrustaccessaicontrolsmcpportal.NewZeroTrustAccessAiControlsMcpPortal(
		ctx,
		"mcp_portal",
		args,
		pulumi.Provider(cloudflareProvider),
	)
	if err != nil {
		return errors.Wrap(err, "failed to create mcp portal")
	}

	ctx.Export(OpPortalId, createdPortal.ZeroTrustAccessAiControlsMcpPortalId)
	ctx.Export(OpHostname, createdPortal.Hostname)

	return nil
}

// buildServerRow maps one published-server row. Omitted booleans are not
// sent -- Cloudflare's defaults keep the server enabled with on-behalf
// authentication.
func buildServerRow(server *cloudflarezerotrustmcpportalv1alpha1.CloudflareZeroTrustMcpPortalServer) zerotrustaccessaicontrolsmcpportal.ZeroTrustAccessAiControlsMcpPortalServerArgs {
	row := zerotrustaccessaicontrolsmcpportal.ZeroTrustAccessAiControlsMcpPortalServerArgs{
		ServerId: pulumi.String(server.ServerId.GetValue()),
	}
	if server.DefaultDisabled != nil {
		row.DefaultDisabled = pulumi.BoolPtr(server.GetDefaultDisabled())
	}
	if server.OnBehalf != nil {
		row.OnBehalf = pulumi.BoolPtr(server.GetOnBehalf())
	}

	if len(server.UpdatedPrompts) > 0 {
		prompts := zerotrustaccessaicontrolsmcpportal.ZeroTrustAccessAiControlsMcpPortalServerUpdatedPromptArray{}
		for _, override := range server.UpdatedPrompts {
			prompt := zerotrustaccessaicontrolsmcpportal.ZeroTrustAccessAiControlsMcpPortalServerUpdatedPromptArgs{
				Name: pulumi.String(override.Name),
			}
			if override.Alias != "" {
				prompt.Alias = pulumi.String(override.Alias)
			}
			if override.Description != "" {
				prompt.Description = pulumi.String(override.Description)
			}
			if override.Enabled != nil {
				prompt.Enabled = pulumi.BoolPtr(override.GetEnabled())
			}
			prompts = append(prompts, prompt)
		}
		row.UpdatedPrompts = prompts
	}

	if len(server.UpdatedTools) > 0 {
		tools := zerotrustaccessaicontrolsmcpportal.ZeroTrustAccessAiControlsMcpPortalServerUpdatedToolArray{}
		for _, override := range server.UpdatedTools {
			tool := zerotrustaccessaicontrolsmcpportal.ZeroTrustAccessAiControlsMcpPortalServerUpdatedToolArgs{
				Name: pulumi.String(override.Name),
			}
			if override.Alias != "" {
				tool.Alias = pulumi.String(override.Alias)
			}
			if override.Description != "" {
				tool.Description = pulumi.String(override.Description)
			}
			if override.Enabled != nil {
				tool.Enabled = pulumi.BoolPtr(override.GetEnabled())
			}
			tools = append(tools, tool)
		}
		row.UpdatedTools = tools
	}

	return row
}
