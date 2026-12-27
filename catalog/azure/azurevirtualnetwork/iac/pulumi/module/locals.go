package module

import (
	"strings"

	azurevirtualnetworkv1alpha1 "github.com/plantonhq/planton/catalog/azure/azurevirtualnetwork/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/azure/azuretagkeys"
	"github.com/plantonhq/planton/shared/catalogkind"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Locals struct {
	AzureVirtualNetwork *azurevirtualnetworkv1alpha1.AzureVirtualNetwork

	// ResourceGroupName is a StringValueOrRef field; the platform middleware
	// resolves valueFrom references before IaC modules run, so GetValue()
	// always returns the resolved literal.
	ResourceGroupName string

	// EncryptionEnforcement is the ARM string for the spec's enum
	// ("AllowUnencrypted"/"DropUnencrypted"), or empty when unspecified so
	// no encryption block is sent (ARM's default: encryption off).
	EncryptionEnforcement string

	// PrivateEndpointVnetPolicies is the ARM string for the spec's enum
	// ("Basic"), or empty when unspecified so the provider applies ARM's
	// default ("Disabled").
	PrivateEndpointVnetPolicies string

	// AzureTags is the spec's user tags with Planton's identity tags laid over
	// them (an identity key always wins), mirroring the Terraform module's merge
	// order.
	AzureTags map[string]string
}

func initializeLocals(ctx *pulumi.Context, iacInput *azurevirtualnetworkv1alpha1.AzureVirtualNetworkIacInput) *Locals {
	locals := &Locals{}

	locals.AzureVirtualNetwork = iacInput.Target
	target := iacInput.Target

	locals.ResourceGroupName = target.Spec.ResourceGroup.GetValue()

	switch target.Spec.Encryption {
	case azurevirtualnetworkv1alpha1.AzureVirtualNetworkEncryptionEnforcement_ALLOW_UNENCRYPTED:
		locals.EncryptionEnforcement = "AllowUnencrypted"
	case azurevirtualnetworkv1alpha1.AzureVirtualNetworkEncryptionEnforcement_DROP_UNENCRYPTED:
		locals.EncryptionEnforcement = "DropUnencrypted"
	}

	if target.Spec.PrivateEndpointVnetPolicies == azurevirtualnetworkv1alpha1.AzureVirtualNetworkPrivateEndpointVnetPolicies_BASIC {
		locals.PrivateEndpointVnetPolicies = "Basic"
	}

	// The user's spec tags first, then Planton's identity tags over them: the
	// identity keys always win, since Planton finds and attributes the resource
	// by them. Every other key (cost center, owner) is the user's.
	locals.AzureTags = map[string]string{}
	for k, v := range target.Spec.Tags {
		locals.AzureTags[k] = v
	}
	locals.AzureTags[azuretagkeys.ResourceName] = target.Metadata.Name
	locals.AzureTags[azuretagkeys.ResourceKind] = strings.ToLower(catalogkind.CatalogKind_AzureVirtualNetwork.String())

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
