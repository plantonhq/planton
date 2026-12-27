package module

import (
	"strings"

	azurepointtositevpngatewayv1alpha1 "github.com/plantonhq/planton/catalog/azure/azurepointtositevpngateway/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/azure/azuretagkeys"
	"github.com/plantonhq/planton/shared/catalogkind"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Locals struct {
	AzurePointToSiteVpnGateway *azurepointtositevpngatewayv1alpha1.AzurePointToSiteVpnGateway

	// ResourceGroupName is a StringValueOrRef field; the platform middleware
	// resolves valueFrom references before IaC modules run, so GetValue()
	// always returns the resolved literal name.
	ResourceGroupName string

	// AzureTags is the spec's user tags with Planton's identity tags laid over
	// them (an identity key always wins), mirroring the Terraform module's merge
	// order.
	AzureTags map[string]string
}

func initializeLocals(ctx *pulumi.Context, iacInput *azurepointtositevpngatewayv1alpha1.AzurePointToSiteVpnGatewayIacInput) *Locals {
	locals := &Locals{}

	locals.AzurePointToSiteVpnGateway = iacInput.Target
	target := iacInput.Target

	locals.ResourceGroupName = target.Spec.ResourceGroup.GetValue()

	// The user's spec tags first, then Planton's identity tags over them: the
	// identity keys always win, since Planton finds and attributes the resource
	// by them. Every other key (cost center, owner) is the user's.
	locals.AzureTags = map[string]string{}
	for k, v := range target.Spec.Tags {
		locals.AzureTags[k] = v
	}
	locals.AzureTags[azuretagkeys.ResourceName] = target.Metadata.Name
	locals.AzureTags[azuretagkeys.ResourceKind] = strings.ToLower(catalogkind.CatalogKind_AzurePointToSiteVpnGateway.String())

	if target.Metadata.Id != "" {
		locals.AzureTags[azuretagkeys.ResourceId] = target.Metadata.Id
	}

	if target.Metadata.Org != "" {
		locals.AzureTags[azuretagkeys.Organization] = target.Metadata.Org
	}

	if target.Metadata.Env != "" {
		locals.AzureTags[azuretagkeys.Environment] = target.Metadata.Env
	}

	return locals
}

// optionalInt32 returns the pointed-to value, or the default when the
// optional field is unset -- mirroring the Terraform variable default.
func optionalInt32(value *int32, defaultValue int32) int32 {
	if value == nil {
		return defaultValue
	}
	return *value
}
