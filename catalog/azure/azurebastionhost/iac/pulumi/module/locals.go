package module

import (
	"strings"

	azurebastionhostv1alpha1 "github.com/plantonhq/planton/catalog/azure/azurebastionhost/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/azure/azuretagkeys"
	"github.com/plantonhq/planton/shared/catalogkind"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Locals struct {
	AzureBastionHost *azurebastionhostv1alpha1.AzureBastionHost

	// ResourceGroupName is a StringValueOrRef field; the platform middleware
	// resolves valueFrom references before IaC modules run, so GetValue()
	// always returns the resolved literal name.
	ResourceGroupName string

	// SkuWireValue is the ARM wire value for the spec's SKU enum.
	// Unspecified deploys "Basic", the provider's own default, kept
	// explicit so both engines send identical wire shapes.
	SkuWireValue string

	// AzureTags is the spec's user tags with Planton's identity tags laid over
	// them (an identity key always wins), mirroring the Terraform module's merge
	// order.
	AzureTags map[string]string
}

// skuWire maps the spec's SKU enum NAME to the ARM wire value.
var skuWire = map[azurebastionhostv1alpha1.AzureBastionHostSku]string{
	azurebastionhostv1alpha1.AzureBastionHostSku_DEVELOPER: "Developer",
	azurebastionhostv1alpha1.AzureBastionHostSku_BASIC:     "Basic",
	azurebastionhostv1alpha1.AzureBastionHostSku_STANDARD:  "Standard",
	azurebastionhostv1alpha1.AzureBastionHostSku_PREMIUM:   "Premium",
}

func initializeLocals(ctx *pulumi.Context, iacInput *azurebastionhostv1alpha1.AzureBastionHostIacInput) *Locals {
	locals := &Locals{}

	locals.AzureBastionHost = iacInput.Target
	target := iacInput.Target

	locals.ResourceGroupName = target.Spec.ResourceGroup.GetValue()

	locals.SkuWireValue = "Basic"
	if wire, ok := skuWire[target.Spec.Sku]; ok {
		locals.SkuWireValue = wire
	}

	// The user's spec tags first, then Planton's identity tags over them: the
	// identity keys always win, since Planton finds and attributes the resource
	// by them. Every other key (cost center, owner) is the user's.
	locals.AzureTags = map[string]string{}
	for k, v := range target.Spec.Tags {
		locals.AzureTags[k] = v
	}
	locals.AzureTags[azuretagkeys.ResourceName] = target.Metadata.Name
	locals.AzureTags[azuretagkeys.ResourceKind] = strings.ToLower(catalogkind.CatalogKind_AzureBastionHost.String())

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
