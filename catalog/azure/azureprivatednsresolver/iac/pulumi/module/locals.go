package module

import (
	"strings"

	azureprivatednsresolverv1alpha1 "github.com/plantonhq/planton/catalog/azure/azureprivatednsresolver/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/azure/azuretagkeys"
	"github.com/plantonhq/planton/shared/catalogkind"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Locals struct {
	AzurePrivateDnsResolver *azureprivatednsresolverv1alpha1.AzurePrivateDnsResolver

	// ResourceGroupName is a StringValueOrRef field; the platform middleware
	// resolves valueFrom references before IaC modules run, so GetValue()
	// always returns the resolved literal name.
	ResourceGroupName string

	// AzureTags is the spec's user tags with Planton's identity tags laid over
	// them (an identity key always wins), mirroring the Terraform module's merge
	// order. Applied to the resolver AND its endpoints.
	AzureTags map[string]string
}

// allocationMethodWire maps the spec's allocation-method enum to the ARM
// wire value. Unspecified applies "Dynamic", the provider's own default,
// kept explicit so both engines send identical wire shapes.
var allocationMethodWire = map[azureprivatednsresolverv1alpha1.AzurePrivateDnsResolverIpAllocationMethod]string{
	azureprivatednsresolverv1alpha1.AzurePrivateDnsResolverIpAllocationMethod_DYNAMIC: "Dynamic",
	azureprivatednsresolverv1alpha1.AzurePrivateDnsResolverIpAllocationMethod_STATIC:  "Static",
}

func initializeLocals(ctx *pulumi.Context, iacInput *azureprivatednsresolverv1alpha1.AzurePrivateDnsResolverIacInput) *Locals {
	locals := &Locals{}

	locals.AzurePrivateDnsResolver = iacInput.Target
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
	locals.AzureTags[azuretagkeys.ResourceKind] = strings.ToLower(catalogkind.CatalogKind_AzurePrivateDnsResolver.String())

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
